package p86

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p76"
	"math"
	"unsafe"
)

func Fn503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, di, dj, dk, dl, dm, i, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, aE, aq, G, bK, bL, ad, ag, Y, a5, ah, ai int32
	var H, aj, f, dB, dC, dD, dE, dF, dG, dH, B, dI, dJ, a6, ak, g int32
	var dK, bM, bN, bO, dL, dM, bP, bQ, a7, d, dN, dO, bR, dP, al, bS int32
	var dQ, aF, dR, dS, dT, dU, bT, Z, dV, bU, aa, a8, dW, dX, aG, dY int32
	var aH, aI, a9, dZ, d0, d1, ba, d2, bV, bW, d3, bb, d4, bX, d5, bc int32
	var ar, bY, bZ, b0, b1, bd, aJ, b2, b3, b4, b5, b6, b7, as, be, b8 int32
	var d6, b9, ca, d7, d8, C, t, aK, l, at, au, j, ab, d9, av, ea int32
	var eb, ec, ed, ee, aw, ef, eg, eh, ei, ej, am, cb, bf, cc, an, ek int32
	var el, em, en, eo, ep, eq, ax, er, es, cd, ce, aL, ae, et, cf, eu int32
	var ev, p, ew, ao, ex, ey, cg, ch, bg, ay, az, ez, aM, bh, bi, eA int32
	var ci, eB, eC, cj, eD, eE, bj, eF, ck, eG, bk, cl, cm, eH, eI, eJ int32
	var aN, aO, aP, eK, eL, eM, aQ, aR, aS, aT, aU, eN, eO, eP, eQ, eR int32
	var eS, aA, eT, eU, eV, cn, eW, e, eX, aB, eY, eZ, co, cp, bl, u int32
	var n, r, e0, aC, cq, bm, bn, bo, e1, e2, e3, cr, cs, e4, ct, e5 int32
	var c, cu, e6, q, bp, ac, cv, cw, cx, cy, e7, cz, e8, e9, cA, bq int32
	var aD, cB, br, aV, cC, cD, fa, cE, fb, cF, aW, bs, cG, bt, cH, bu int32
	var cI, cJ, cK, cL, cM, bv, bw, aX, cN, bx, cO, by, cP, cQ, aY, cR int32
	var cS, cT, bz, aZ, a0, a1, a2, a3, fc, fd, fe, cU, cV, cW, bA, cX int32
	var cY, cZ, c0, ff, c1, c2, c3, c4, c5, c6, c7, bB, bC, bD, fg, c8 int32
	var D, E, h, v, w, x, F, y, s, z, A, fh, bE, c9, bF, da int32
	var fi, db, bG, bH, bI, fj, fk, fl, dc, fm, a4, fn, fo, fp, dd, de int32
	var fq, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, fr int32
	var fs, ft, fu, fv, fw, k, fx, fy, fz int32
	var fA, ap, df, bJ, dg, fB, dh, af, fC, X int64
	o = 0
	di = m.G1
	if di == 2 {
		goto k
	}
	aE = l0
	aq = l1
	G = o
	bK = o
	bL = o
	ad = o
	ag = o
	Y = o
	a5 = o
	ah = o
	ai = o
	H = o
	aj = o
	f = o
	ap = 0
l:
	dB = m.G1
	if dB == 2 {
		goto m
	}
	B = o
n:
	dI = m.G1
	if dI == 0 {
		goto o
	}
	ak = bK
	g = bL
p:
	dK = m.G1
	bM = 0
	if base.B2i32(dK == bM)|base.B2i32(B == bM) != 0 {
		goto q
	}
r:
	dM = m.G1
	if dM == 0 {
		goto s
	}
	a7 = aE
	d = a5
t:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(B == 1) != 0 {
		goto u
	}
	al = a7
v:
	bS = 1
	dQ = m.G1
	if dQ != 0 {
		goto w
	}
	aF = base.B2i32(al&bS == 0)
x:
	dR = m.G1
	if aF|dR == 0 {
		Z = al >> (uint(bS) % 32)
		goto y
	}
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(B == 2) != 0 {
		goto z
	}
	bT = aF
A:
	Z = bT
y:
	dV = m.G1
	if dV == 0 {
		goto B
	}
	aa = al
	a8 = ak
C:
	dW = m.G1
	if dW == 0 {
		goto D
	}
	aI = aa
	a9 = a8
	bJ = ap
E:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(B == 3) != 0 {
		goto F
	}
	ba = aI
G:
	d2 = m.G1
	if d2 == 0 {
		de = ba
		goto H
	}
	bV = ba
	bW = a9
	dg = bJ
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	C = bV
	t = Z
	aK = bW
	l = ag
	at = Y
	au = ah
	j = ai
	ab = aj
	af = dg
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(B == 4) != 0 {
		goto L
	}
	e = ad
M:
	eX = m.G1
	if eX != 0 {
		goto N
	}
	aB = e & 3
O:
	eY = m.G1
	if eY == 0 {
		goto P
	}
	bl = G
	u = aB
	n = at
	r = au
Q:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	bn = bl
	bo = H
S:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(B == 5) != 0 {
		goto T
	}
U:
	e3 = m.G1
	if e3 == 0 {
		goto V
	}
	cr = bn
	cs = bo
W:
	e4 = m.G1
	if e4 == 0 {
		goto X
	}
	aZ = cr
	a0 = u
	a1 = n
	a2 = r
	a3 = cs
f:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(B == 6) != 0 {
		goto Y
	}
Z:
	fe = m.G1
	if fe == 0 {
		goto aa
	}
	cU = aZ
	cV = a0
	cW = e
	bA = l
	cX = a1
	cY = a2
	cZ = a3
	c0 = f
ab:
	ff = m.G1
	if ff != 0 {
		goto ac
	}
	c1 = C * bA
ad:
	c2 = cU
	c3 = cV
	c4 = cW
	c5 = bA
	c6 = cX
	c7 = cY
	bB = cZ
	bC = c0
	bD = c1
ae:
	fg = m.G1
	if fg == 0 {
		goto af
	}
	c8 = j
ag:
	D = bD
	E = t
	h = c2
	v = c3
	w = c4
	x = c5
	F = c6
	y = c7
	s = c8
	z = bB
	A = bC
a:
	fh = m.G1
	if fh == 0 {
		goto ah
	}
	bG = D
	bH = E
	bI = F
ai:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(B == 7) != 0 {
		goto aj
	}
	dc = bG
ak:
	fm = m.G1
	if fm == 0 {
		goto al
	}
	a4 = dc
am:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(B == 8) != 0 {
		goto an
	}
	dd = a4
ao:
	de = dd
H:
	fq = m.G1
	if fq == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + -64
	dm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	do = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+28))
	du = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+44))
	fA = *(*int64)(unsafe.Add(a, uint32(i)+48))
	dy = *(*int32)(unsafe.Add(a, uint32(i)+56))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = dn
	aq = dA
	G = do
	bK = dp
	bL = dq
	ad = dr
	ag = ds
	Y = dt
	a5 = du
	ah = dv
	ai = dw
	H = dx
	aj = dy
	f = dz
	ap = fA
	goto l
b:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = W
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = V
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - -64
	m.StepsLeft = b
	return 0
m:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	B = dH
	goto n
o:
	dJ = m.G0
	a6 = dJ - 48
	m.G0 = a6
	ak = a6 + 40
	g = a6
	goto p
q:
	bN = 0
	bO = 1
	m.StepsLeft = b - 1
	Fn514(m, ak, aE, bN, bO)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bO {
		I = aE
		J = aq
		K = G
		L = ak
		N = ad
		O = ag
		P = Y
		Q = a5
		R = ah
		S = ai
		T = H
		U = aj
		V = f
		X = ap
		W = bN
		goto b
	}
	goto r
s:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bQ
	a7 = bQ
	d = bP
	goto t
u:
	m.StepsLeft = b - 1
	dO = Fn6091(m, aq)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dP = m.G1
	if dP == bR {
		I = a7
		J = aq
		K = G
		L = ak
		N = ad
		O = ag
		P = Y
		Q = d
		R = ah
		S = ai
		T = H
		U = aj
		V = f
		X = ap
		W = bR
		goto b
	}
	al = dO
	goto v
w:
	aF = aq
	goto x
z:
	m.StepsLeft = b - 1
	dT = Fn5894(m, al)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		I = al
		J = aF
		K = G
		L = ak
		N = ad
		O = ag
		P = Y
		Q = d
		R = ah
		S = ai
		T = H
		U = aj
		V = f
		X = ap
		W = 2
		goto b
	}
	bT = dT
	goto A
B:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	aa = bU
	a8 = base.B2i32(3 < uint32(bU))
	goto C
D:
	if a8 == 0 {
		goto aq
	}
ar:
	aG = base.B2i32(aa == 65535)
	if aa == 65535 {
		aH = aG
		goto d
	}
	dY = base.B2i32(aa == 65533)
	if aa == 65533 {
		aH = aG
		goto d
	}
	if Z != 0 {
		bV = dY
		bW = aG
		dg = ap
		goto I
	}
	aH = aG
d:
	df = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = df
	aI = g + 8
	a9 = aH
	bJ = df
	goto E
aq:
	dX = base.B2i32(aa != 2)
	if aa != 2 {
		aH = dX
		goto d
	}
	goto ar
F:
	m.StepsLeft = b - 1
	d0 = Fn511(m, aI)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		I = aI
		J = Z
		K = G
		L = a9
		N = ad
		O = ag
		P = Y
		Q = d
		R = ah
		S = ai
		T = H
		U = aj
		V = f
		X = bJ
		W = 3
		goto b
	}
	ba = d0
	goto G
J:
	bb = 1
	if 0 < Z {
		goto as
	}
	bX = -1
	d5 = base.I32_div_u_s(Z^bX, int32(9))
	bc = d5 ^ bX
at:
	ar = bc*-9 + Z
	if ar <= 0 {
		as = bb
		be = Y
		goto g
	}
	bY = 7
	bZ = ar & bY
	if uint32(bY) <= uint32(ar-1) {
		goto au
	}
	b2 = bb
	b3 = Y
av:
	b4 = b2
	b5 = bZ
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = b4 * 10
	b7 = b5 - 1
	if b7 != 0 {
		b4 = b6
		b5 = b7
		goto aw
	}
	as = b6
	be = b3
g:
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	dh = fB * base.I64_extend_i32_u(as)
	b8 = base.B2i32(999999999 < uint64(dh))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = b8 + d6
	ca = 9
	d7 = base.I32_div_u_s(b9*ca+8, ca)
	d8 = base.I32_div_u_s(int32(1000000000), as)
	C = as
	t = d8
	aK = d7
	l = ar
	at = be
	au = b8
	j = bc
	ab = b9
	af = dh
	goto K
as:
	d4 = base.I32_div_u_s(Z, int32(9))
	bc = d4
	goto at
au:
	b0 = bb
	b1 = ar & 2147483640
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = b0 * 100000000
	aJ = b1 - 8
	if aJ != 0 {
		b0 = bd
		b1 = aJ
		goto ax
	}
	if bZ == 0 {
		as = bd
		be = aJ
		goto g
	}
	b2 = bd
	b3 = aJ
	goto av
L:
	av = 0
	ea = m.G1
	if ea == 2 {
		goto ay
	}
	am = aK
	cb = av
	bf = av
	cc = av
	an = av
az:
	ek = m.G1
	if ek == 2 {
		goto aA
	}
	ax = av
aB:
	er = m.G1
	if er == 0 {
		goto aC
	}
	aL = cb
	ae = cc
aD:
	et = m.G1
	cf = 0
	if base.B2i32(et == cf)|base.B2i32(ax == cf) != 0 {
		goto aE
	}
	p = bf
aF:
	ew = m.G1
	if ew != 0 {
		goto aG
	}
	ao = base.B2i32(p == 0)
aH:
	ex = m.G1
	if ex == 0 {
		goto aI
	}
	bg = ao
	ay = ae
	az = an
aJ:
	ez = m.G1
	if ez == 0 {
		goto aK
	}
	bi = bg
aL:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(ax == 1) != 0 {
		goto aM
	}
aN:
	eC = m.G1
	if eC == 0 {
		goto aO
	}
	cj = bi
aP:
	eD = m.G1
	eE = m.G1
	if eE != 0 {
		goto aQ
	}
	bj = p + 20
	if az&1 != 0 {
		goto aR
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bj)))
	ck = eF
aS:
	*(*int32)(unsafe.Add(a, uint32(ck))) = am
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bk = bj
	cl = eG & 8
aT:
	if cl != 0 {
		goto aU
	}
	cm = 1
aV:
	if cm != 0 {
		goto aW
	}
aX:
	eJ = m.G1
	if eJ == 0 {
		goto aY
	}
	aN = bk
	aO = ay
	aP = az
e:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ax == 3) != 0 {
		goto aZ
	}
a0:
	eM = m.G1
	if eM == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eW = m.G1
	if eW == 1 {
		I = C
		J = t
		K = G
		L = aK
		N = ad
		O = l
		P = at
		Q = d
		R = au
		S = j
		T = H
		U = ab
		V = f
		X = af
		W = 4
		goto b
	}
	e = cn
	goto M
ay:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(aw)))
	eg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	am = ef
	cb = eg
	bf = ej
	cc = eh
	an = ei
	goto az
c:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = aU
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = am
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = aT
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	cn = 0
	goto h
aA:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ax = eq
	goto aB
aC:
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = 1
	if uint32(am) <= uint32(cd) {
		goto a2
	}
	ce = am
a3:
	aL = es
	ae = ce<<2 + 16
	goto aD
a2:
	ce = cd
	goto a3
aE:
	m.StepsLeft = b - 1
	eu = Fn4466(m, aL, ae, 17211488)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		aQ = aL
		aR = bf
		aS = ae
		aT = an
		aU = 0
		goto c
	}
	p = eu
	goto aF
aG:
	ao = aL
	goto aH
aI:
	if ao != 0 {
		aN = ao
		aO = ae
		aP = an
		goto e
	}
	if p&3 != 0 {
		aN = ao
		aO = ae
		aP = an
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(p)))
	if ey&31 != 12 {
		aN = ao
		aO = ae
		aP = an
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ch = cg & -2
	bg = ch
	ay = ch
	az = cg
	goto aJ
aK:
	aM = bg
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 17211488 {
		cj = aM
		goto aP
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aM)+52))
	if bh != 0 {
		aM = bh
		goto a4
	}
	bi = bh
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4012(m, ay, 17211488)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eB = m.G1
	if eB == ci {
		aQ = bi
		aR = p
		aS = ay
		aT = az
		aU = ci
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bk = cj
	cl = am
	goto aT
aR:
	ck = bj
	goto aS
aU:
	cm = eD
	goto aV
aW:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(ax == 2) != 0 {
		goto a5
	}
a6:
	goto aX
a5:
	m.StepsLeft = b - 1
	Fn8424(m, p)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		aQ = bk
		aR = p
		aS = ay
		aT = az
		aU = 2
		goto c
	}
	goto a6
aY:
	cn = p
	goto h
aZ:
	m.StepsLeft = b - 1
	Fn4013(m, p, 16851929)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		aQ = aN
		aR = p
		aS = aO
		aT = aP
		aU = 3
		goto c
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aB = aK
	goto O
P:
	if aB != 0 {
		aZ = G
		a0 = aB
		a1 = at
		a2 = au
		a3 = H
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if eZ&31 != 12 {
		aZ = G
		a0 = aB
		a1 = at
		a2 = au
		a3 = H
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cp = co & -2
	bl = cp
	u = cp
	n = d + 16
	r = co
	goto Q
R:
	aC = bl
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = base.B2i32(aC == 17211488)
	if aC == 17211488 {
		cr = aC
		cs = cq
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	if bm != 0 {
		aC = bm
		goto a7
	}
	bn = bm
	bo = cq
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, u, 17211488)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		I = C
		J = t
		K = bn
		L = u
		N = e
		O = l
		P = n
		Q = d
		R = r
		S = j
		T = bo
		U = ab
		V = f
		X = af
		W = 5
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ct = e + 20
	if r&1 == 0 {
		goto a8
	}
	c = ct
a9:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cu
	e6 = 1
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(e6)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = e
	q = c + 16
	if l == cu {
		goto ba
	}
	if 1000000000 <= uint64(af) {
		goto bb
	}
	bw = 0
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX-1 < bw {
		D = C
		E = t
		h = c
		v = u
		w = e
		x = aX
		F = n
		y = bw
		s = j
		z = q
		A = f
		goto a
	}
	cN = aX<<2 + 12
	bx = cN + d
	cO = aX
	by = cN + c
	cP = bw
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	aY = base.I32_div_u_s(cQ, t)
	*(*int32)(unsafe.Add(a, uint32(by))) = (cQ-aY*t)*C + cP
	cR = 4
	cS = by - cR
	cT = bx - cR
	bz = cO - 1
	if bz != 0 {
		bx = cT
		cO = bz
		by = cS
		cP = aY
		goto bc
	}
	D = C
	E = t
	h = c
	v = aY
	w = cT
	x = bz
	F = cS
	y = aY
	s = j
	z = q
	A = f
	goto a
a8:
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	c = e5
	goto a9
ba:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	ac = base.I32_extend16_s(bp)
	switch bp {
	case 0:
		goto bd
	case 1:
		goto i
	case 2:
		goto be
	case 3:
		goto j
	default:
	}
	switch bp - 65533 {
	case 0:
		goto j
	default:
	case 2:
		goto i
	}
be:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e9
	if 0 < ac {
		goto bf
	}
	cA = -2
bg:
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(cA)
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = base.B2i32(uint32(bq) < uint32(aD))
	if uint32(bq) < uint32(aD) {
		goto bh
	}
	br = aD
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	aV = br << 2
	if aV == 0 {
		D = aV
		E = aD
		h = c
		v = cB
		w = e
		x = l
		F = n
		y = r
		s = j
		z = q
		A = f
		goto a
	}
	base.MemoryCopy(m, q, n, aV)
	D = aV
	E = aD
	h = c
	v = cB
	w = e
	x = l
	F = n
	y = r
	s = j
	z = q
	A = f
	goto a
i:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cC
	if cC < ac {
		goto bj
	}
	cE = c + 12
	fb = 65535
	*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(fb)
	D = cE
	E = ac
	h = c
	v = u
	w = e
	x = l
	F = n
	y = r
	s = j
	z = q
	A = f
	goto a
j:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cx
	if cx < ac {
		goto bk
	}
	cz = c + 12
	e8 = 65533
	*(*uint16)(unsafe.Add(a, uint32(cz))) = uint16(e8)
	D = cz
	E = ac
	h = c
	v = u
	w = e
	x = l
	F = n
	y = r
	s = j
	z = q
	A = f
	goto a
bd:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	cw = c + 12
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(cv)
	D = cw
	E = ac
	h = c
	v = u
	w = e
	x = l
	F = n
	y = r
	s = j
	z = q
	A = f
	goto a
bk:
	cy = c + 12
	e7 = 3
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(e7)
	D = cy
	E = ac
	h = c
	v = u
	w = e
	x = l
	F = n
	y = r
	s = j
	z = q
	A = f
	goto a
bf:
	cA = 2
	goto bg
bh:
	br = bq
	goto bi
bj:
	cD = c + 12
	fa = 1
	*(*uint16)(unsafe.Add(a, uint32(cD))) = uint16(fa)
	D = cD
	E = ac
	h = c
	v = u
	w = e
	x = l
	F = n
	y = r
	s = j
	z = q
	A = f
	goto a
bb:
	cF = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aW == cF {
		c2 = c
		c3 = u
		c4 = e
		c5 = l
		c6 = n
		c7 = r
		bB = q
		bC = aW
		bD = cF
		goto ae
	}
	bs = q
	cG = 0
	bt = n
	cH = aW
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	cI = base.I32_div_u_s(bu, t)
	*(*int32)(unsafe.Add(a, uint32(bs))) = C*cG + cI
	cJ = 4
	cK = bs + cJ
	cL = bt + cJ
	cM = bu - t*cI
	bv = cH - 1
	if bv != 0 {
		bs = cK
		cG = cM
		bt = cL
		cH = bv
		goto bl
	}
	cU = c
	cV = bu
	cW = cK
	bA = cM
	cX = cL
	cY = bv
	cZ = q
	c0 = aW
	goto ab
Y:
	m.StepsLeft = b - 1
	Fn4013(m, e, 16851929)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		I = C
		J = t
		K = aZ
		L = a0
		N = e
		O = l
		P = a1
		Q = d
		R = a2
		S = j
		T = a3
		U = ab
		V = f
		X = af
		W = 6
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	c1 = C
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(bB+bC<<2))) = bD
	c8 = j + 1
	goto ag
ah:
	bE = h + ab<<2 + 12
	c9 = ab + 1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = c9 - 1
	da = *(*int32)(unsafe.Add(a, uint32(bE)))
	if da == 0 {
		bE = bE - 4
		c9 = bF
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bF
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(fi)
	db = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = db
	bG = db
	bH = bF
	bI = da
	goto ai
aj:
	m.StepsLeft = b - 1
	fk = Fn525(m, h, s)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		I = bG
		J = bH
		K = h
		L = v
		N = w
		O = x
		P = bI
		Q = d
		R = y
		S = s
		T = z
		U = ab
		V = A
		X = af
		W = 7
		goto b
	}
	dc = fk
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = g + 32
	fC = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fC
	a4 = g + 16
	goto am
an:
	m.StepsLeft = b - 1
	fo = Fn511(m, a4)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		I = a4
		J = bH
		K = h
		L = v
		N = w
		O = x
		P = bI
		Q = d
		R = y
		S = s
		T = z
		U = ab
		V = A
		X = af
		W = 8
		goto b
	}
	dd = fo
	goto ao
ap:
	m.G0 = g + 48
	m.StepsLeft = b
	return de
}
func Fn656(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, hS, hT, hU, hV, hW, eI, hX, hY, hZ, eJ, fQ, i, h0, h1, h2 int32
	var h3, h4, h5, h6, d, h7, h8, a7, h9, fR, eK, ia, ib, ic, id, ie int32
	var eL, ig, ih, ii, a8, fS, fT, ij, ik, il, im, in, io, ip, fU, iq int32
	var ir, is, eM, eN, it, fV, fW, iu, iv, fX, iw, ix, iy, iz, iA, iB int32
	var iC, eO, iD, iE, iF, fY, iG, j, iH, iI, iJ, iK, iL, iM, fZ, iN int32
	var iO, dv, eP, iP, iQ, iR, iS, iT, iU, iV, iW, f0, eQ, f1, iX, iY int32
	var f2, iZ, i0, i1, i2, i3, i4, i5, f3, i6, i7, i8, f4, f5, i9, c int32
	var ja, f6, jb, jc, jd, je, jf, a9, jg, jh, ji, jj, jk, N, p, dw int32
	var dx, eR, jl, jm, jn, jo, jp, jq, jr, ak, js, f7, jt, ju, al, jv int32
	var f8, jw, jx, jy, jz, dy, jA, jB, jC, eS, jD, f9, jE, ba, bb, bc int32
	var bd, jF, jG, jH, jI, jJ, jK, be, jL, jM, jN, jO, jP, ga, jQ, jR int32
	var jS, jT, jU, bf, jV, jW, jX, jY, jZ, O, q, dz, dA, eT, j0, j1 int32
	var j2, j3, j4, j5, j6, am, j7, gb, j8, j9, an, ka, gc, kb, kc, kd int32
	var ke, dB, kf, kg, kh, eU, ki, gd, kj, bg, bh, bi, bj, kk, kl, km int32
	var kn, ko, kp, bk, kq, kr, ks, kt, ku, ge, kv, kw, kx, ky, kz, bl int32
	var kA, kB, kC, kD, kE, P, r, dC, dD, eV, kF, kG, kH, kI, kJ, kK int32
	var kL, ao, kM, gf, kN, kO, ap, kP, gg, kQ, kR, kS, kT, dE, kU, kV int32
	var kW, eW, kX, gh, kY, bm, bn, bo, bp, kZ, k0, k1, k2, k3, k4, bq int32
	var k5, k6, k7, k8, k9, gi, la, lb, lc, ld, le, br, lf, lg, lh, li int32
	var lj, Q, s, dF, dG, eX, lk, ll, lm, ln, lo, lp, lq, aq, lr, gj int32
	var ls, lt, ar, lu, gk, lv, lw, lx, ly, dH, lz, lA, lB, eY, lC, gl int32
	var lD, bs, bt, bu, bv, lE, lF, lG, lH, lI, lJ, bw, lK, lL, lM, lN int32
	var lO, gm, lP, lQ, lR, lS, lT, bx, lU, lV, lW, lX, lY, R, t, dI int32
	var dJ, eZ, lZ, l0, l1, l2, l3, l4, l5, as, l6, gn, l7, l8, at, l9 int32
	var gp, ma, mb, mc, md, dK, me, mf, mg, e0, mh, gq, mi, by, bz, bA int32
	var bB, mj, mk, ml, mm, mn, mo, bC, mp, mq, mr, ms, mt, gr, mu, mv int32
	var mw, mx, my, bD, mz, mA, mB, mC, mD, S, u, dL, dM, e1, mE, mF int32
	var mG, mH, mI, mJ, mK, au, mL, gs, mM, mN, av, mO, gt, mP, mQ, mR int32
	var mS, dN, mT, mU, mV, e2, mW, gu, mX, bE, bF, bG, bH, mY, mZ, m0 int32
	var m1, m2, m3, bI, m4, m5, m6, m7, m8, gv, m9, na, nb, nc, nd, bJ int32
	var ne, nf, ng, nh, ni, T, v, dO, dP, e3, nj, nk, nl, nm, nn, no int32
	var np, aw, nq, gw, nr, ns, ax, nt, gx, nu, nv, nw, nx, dQ, ny, nz int32
	var nA, e4, nB, gy, nC, bK, bL, bM, bN, nD, nE, nF, nG, nH, nI, bO int32
	var nJ, nK, nL, nM, nN, e5, nO, nP, nQ, nR, nS, bP, nT, nU, nV, nW int32
	var nX, U, w, dR, dS, e6, nY, nZ, n0, n1, n2, n3, n4, ay, n5, gz int32
	var n6, n7, az, n8, gA, n9, oa, ob, oc, dT, od, oe, of, e7, og, gB int32
	var oh, bQ, bR, bS, bT, oi, oj, ok, ol, om, on, bU, oo, op, oq, or int32
	var os, gC, ot, ou, ov, ow, ox, bV, oy, oz, oA, oB, oC, V, x, dU int32
	var dV, e8, oD, oE, oF, oG, oH, oI, oJ, aA, oK, gD, oL, oM, aB, oN int32
	var gE, oO, oP, oQ, oR, dW, oS, oT, oU, e9, oV, gF, oW, bW, bX, bY int32
	var bZ, oX, oY, oZ, o0, o1, o2, b0, o3, o4, o5, o6, o7, gG, o8, o9 int32
	var pa, pb, pc, b1, pd, pe, pf, pg, ph, W, y, dX, dY, fa, pi, pj int32
	var pk, pl, pm, pn, po, aC, pp, gH, pq, pr, aD, ps, gI, pt, pu, pv int32
	var pw, dZ, px, py, pz, fb, pA, gJ, pB, b2, b3, b4, b5, pC, pD, pE int32
	var pF, pG, pH, b6, pI, pJ, pK, pL, pM, pN, pO, d0, pP, pQ, aE, pR int32
	var pS, pT, pU, pV, pW, fc, pX, pY, pZ, fd, fe, d1, p0, p1, p2, p3 int32
	var p4, p5, p6, ff, p7, gK, p8, p9, d2, qa, gL, qb, qc, gM, gN, qd int32
	var qe, qf, qg, qh, qi, fg, qj, qk, ql, gO, qm, b7, qn, qo, gP, qp int32
	var qq, qr, qs, qt, qu, qv, l, qw, qx, qy, qz, qA, qB, qC, fh, qD int32
	var gQ, qE, qF, qG, b8, gR, d3, gS, qH, gT, qI, qJ, qK, gU, qL, qM int32
	var gV, qN, qO, qP, qQ, qR, gW, qS, qT, qU, qV, qW, qX, qY, qZ, b9 int32
	var q0, q1, q2, ca, q3, q4, q5, q6, cb, q7, q8, q9, cc, ra, rb, rc int32
	var rd, aF, re, rf, rg, cd, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq int32
	var k, rr, rs, rt, ru, rv, rw, rx, n, ry, gX, fi, rz, rA, rB, rC int32
	var rD, ce, rE, rF, rG, rH, rI, X, z, d4, d5, fj, rJ, rK, rL, rM int32
	var rN, rO, rP, aG, rQ, gY, rR, rS, aH, rT, gZ, rU, rV, rW, rX, d6 int32
	var rY, rZ, r0, fk, r1, g0, r2, cf, cg, ch, ci, r3, r4, r5, r6, r7 int32
	var r8, cj, r9, sa, sb, sc, sd, fl, se, sf, sg, sh, si, ck, sj, sk int32
	var sl, sm, sn, Y, A, d7, d8, fm, so, sp, sq, sr, ss, st, su, aI int32
	var sv, g1, sw, sx, aJ, sy, g2, sz, sA, sB, sC, d9, sD, sE, sF, fn int32
	var sG, g3, sH, cl, cm, cn, co, sI, sJ, sK, sL, sM, sN, cp, sO, sP int32
	var sQ, g4, sR, sS, fo, sT, sU, sV, sW, sX, cq, sY, sZ, s0, s1, s2 int32
	var Z, B, ea, eb, fp, s3, s4, s5, s6, s7, s8, s9, aK, ta, g5, tb int32
	var tc, aL, td, g6, te, tf, tg, th, ec, ti, tj, tk, fq, tl, g7, tm int32
	var cr, cs, ct, cu, tn, to, tp, tq, tr, ts, cv, tt, tu, tv, tw, tx int32
	var fr, ty, tz, tA, tB, tC, cw, tD, tE, tF, tG, tH, aa, C, ed, ee int32
	var fs, tI, tJ, tK, tL, tM, tN, tO, aM, tP, g8, tQ, tR, aN, tS, g9 int32
	var tT, tU, tV, tW, ef, tX, tY, tZ, ft, t0, ha, t1, cx, cy, cz, cA int32
	var t2, t3, t4, t5, t6, t7, cB, t8, t9, ua, ub, uc, fu, ud, ue, uf int32
	var ug, uh, cC, ui, uj, uk, ul, um, ab, D, eg, eh, fv, un, uo, up int32
	var uq, ur, us, ut, aO, uu, hb, uv, uw, aP, ux, hc, uy, uz, uA, uB int32
	var ei, uC, uD, uE, fw, uF, hd, uG, cD, cE, cF, cG, uH, uI, uJ, uK int32
	var uL, uM, cH, uN, uO, uP, uQ, uR, he, uS, uT, uU, uV, uW, cI, uX int32
	var uY, uZ, u0, u1, ac, E, ej, ek, fx, u2, u3, u4, u5, u6, u7, u8 int32
	var aQ, u9, hf, va, vb, aR, vc, hg, vd, ve, vf, vg, el, vh, vi, vj int32
	var fy, vk, hh, vl, cJ, cK, cL, cM, vm, vn, vo, vp, vq, vr, cN, vs int32
	var vt, vu, vv, vw, hi, vx, vy, vz, vA, vB, cO, vC, vD, vE, vF, vG int32
	var ad, F, em, en, fz, vH, vI, vJ, vK, vL, vM, vN, aS, vO, hj, vP int32
	var vQ, aT, vR, hk, vS, vT, vU, vV, eo, vW, vX, vY, fA, vZ, hl, v0 int32
	var cP, cQ, cR, cS, v1, v2, v3, v4, v5, v6, cT, v7, v8, v9, wa, wb int32
	var hm, wc, wd, we, wf, wg, cU, wh, wi, wj, wk, wl, ae, G, ep, eq int32
	var fB, wm, wn, wo, wp, wq, wr, ws, aU, wt, hn, wu, wv, aV, ww, ho int32
	var wx, wy, wz, wA, er, wB, wC, wD, fC, wE, hp, wF, cV, cW, cX, cY int32
	var wG, wH, wI, wJ, wK, wL, cZ, wM, wN, wO, wP, wQ, hq, wR, wS, wT int32
	var wU, wV, c0, wW, wX, wY, wZ, w0, af, H, es, et, fD, w1, w2, w3 int32
	var w4, w5, w6, w7, aW, w8, hr, w9, xa, aX, xb, hs, xc, xd, xe, xf int32
	var eu, xg, xh, xi, fE, xj, ht, xk, c1, c2, c3, c4, xl, xm, xn, xo int32
	var xp, xq, c5, xr, xs, xt, xu, xv, hu, xw, xx, xy, xz, xA, c6, xB int32
	var xC, xD, xE, xF, ag, I, ev, ew, fF, xG, xH, xI, xJ, xK, xL, xM int32
	var aY, xN, hv, xO, xP, aZ, xQ, hw, xR, xS, xT, xU, ex, xV, xW, xX int32
	var fG, xY, hx, xZ, c7, c8, c9, da, x0, x1, x2, x3, x4, x5, db, x6 int32
	var x7, x8, x9, o, ya, yb, yc, yd, ye, hy, yf, yg, yh, yi, yj, yk int32
	var yl, ym, yn, yo, yp, yq, yr, ys, dc, yt, yu, yv, yw, yx, yy, yz int32
	var ey, yA, yB, yC, hz, fH, hA, yD, yE, hB, hC, hD, yF, yG, yH, yI int32
	var yJ, dd, yK, yL, yM, yN, yO, ah, J, ez, eA, fI, yP, yQ, yR, yS int32
	var yT, yU, yV, a0, yW, hE, yX, yY, a1, yZ, hF, y0, y1, y2, y3, eB int32
	var y4, y5, y6, fJ, y7, hG, y8, de, df, dg, dh, y9, za, zb, zc, zd int32
	var ze, di, zf, zg, zh, zi, zj, hH, zk, zl, zm, zn, zo, dj, zp, zq int32
	var zr, zs, zt, ai, K, eC, eD, fK, zu, zv, zw, zx, zy, zz, zA, a2 int32
	var zB, hI, zC, zD, a3, zE, hJ, zF, zG, zH, zI, eE, zJ, zK, zL, fL int32
	var zM, hK, zN, dk, dl, dm, dn, zO, zP, zQ, zR, zS, zT, do, zU, zV int32
	var zW, hL, zX, zY, hM, hN, zZ, z0, z1, z2, z3, dp, z4, z5, z6, z7 int32
	var z8, aj, L, eF, eG, fM, z9, Aa, Ab, Ac, Ad, Ae, Af, a4, Ag, hO int32
	var Ah, Ai, a5, Aj, hP, Ak, Al, Am, An, eH, Ao, Ap, Aq, fN, Ar, hQ int32
	var As, dq, dr, ds, dt, At, Au, Av, Aw, Ax, Ay, du, Az, AA, AB, AC int32
	var fO, AD, AE, AF, AG, AH, hR, AI, AJ, AK, AL, AM, AN, e, f, g int32
	var h, AO, AP, AQ, AR, AS, AT, fP, AU, AV, AW int32
	a6 = 0
	hS = m.G1
	if hS == 2 {
		goto ag
	}
	eJ = a6
	fQ = a6
	i = a6
ah:
	h0 = m.G1
	if h0 == 2 {
		goto ai
	}
	d = a6
aj:
	h7 = m.G1
	if h7 == 0 {
		goto ak
	}
	a7 = fQ
al:
	h9 = m.G1
	fR = 0
	if base.B2i32(h9 == fR)|base.B2i32(d == fR) != 0 {
		goto am
	}
	j = eJ
an:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 1) != 0 {
		goto ao
	}
	c = a7
ap:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
ar:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(d == 3) != 0 {
		goto as
	}
at:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
av:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(d == 5) != 0 {
		goto aw
	}
ax:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(d == 6) != 0 {
		goto ay
	}
az:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
aB:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(d == 8) != 0 {
		goto aC
	}
aD:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
aF:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
aH:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(d == 11) != 0 {
		goto aI
	}
aJ:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	d0 = j
aL:
	pP = m.G1
	if pP == 0 {
		goto aM
	}
	aE = i
aN:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(d == 13) != 0 {
		goto aO
	}
	b7 = d0
aP:
	qn = m.G1
	if qn == 0 {
		goto aQ
	}
aR:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(d == 14) != 0 {
		goto aS
	}
aT:
	qY = m.G1
	if qY == 0 {
		goto aU
	}
	b9 = b7
aV:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(d == 15) != 0 {
		goto aW
	}
	ca = aE
aX:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(d == 16) != 0 {
		goto aY
	}
aZ:
	q5 = m.G1
	if q5 == 0 {
		goto a0
	}
	cb = b9
a1:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(d == 17) != 0 {
		goto a2
	}
	cc = ca
a3:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(d == 18) != 0 {
		goto a4
	}
a5:
	rc = m.G1
	if rc == 0 {
		goto a6
	}
	aF = cb
a7:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(d == 19) != 0 {
		goto a8
	}
	cd = cc
a9:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(d == 20) != 0 {
		goto ba
	}
bb:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(d == 21) != 0 {
		goto bc
	}
bd:
	yl = m.G1
	if base.B2i32(yl == 0)|base.B2i32(d == 22) != 0 {
		goto be
	}
bf:
	m.StepsLeft = b
	return
ag:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 12
	hW = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(eI)))
	hY = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	eJ = hY
	fQ = hX
	i = hZ
	goto ah
a:
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = h
	AQ = m.G2
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = AS + 4
	AT = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = f
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(fP)+8)) = g
	AU = m.G2
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AU))) = AW + 12
	m.StepsLeft = b
	return
ai:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	d = h6
	goto aj
ak:
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = h8
	goto al
am:
	eK = 0
	ia = m.G1
	if ia == 2 {
		goto bg
	}
	a8 = 16890659
	fS = eK
	fT = eK
bh:
	ij = m.G1
	if ij == 2 {
		goto bi
	}
	fU = eK
bj:
	iq = m.G1
	if iq == 0 {
		goto bk
	}
	eM = fS
	eN = fT
bl:
	it = m.G1
	fV = 0
	if base.B2i32(it == fV)|base.B2i32(fU == fV) != 0 {
		goto bm
	}
	fX = a8
bn:
	iw = m.G1
	if iw == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	iG = m.G1
	if iG == 1 {
		e = eJ
		f = a7
		g = i
		h = 0
		goto a
	}
	j = fY
	goto an
bg:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 12
	ie = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(eL)))
	ih = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	a8 = ig
	fS = ii
	fT = ih
	goto bh
bp:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = fW
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = a8
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = eM
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 12
	fY = 0
	goto C
bi:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	fU = ip
	goto bj
bk:
	m.StepsLeft = b - 1
	ir = Fn9833(m, a8)
	a = m.M
	b = m.StepsLeft
	is = *(*int32)(unsafe.Add(a, _consts[2]))
	eM = ir
	eN = is
	goto bl
bm:
	fW = 0
	m.StepsLeft = b - 1
	iu = Fn7931(m, a8, eM, eN, fW)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto bp
	}
	fX = iu
	goto bn
bo:
	fY = fX
	goto C
ao:
	iI = m.G1
	if iI == 2 {
		goto bq
	}
	dv = a7
	eP = j
br:
	iP = m.G1
	iQ = m.G1
	if iQ == 2 {
		goto bs
	}
	f0 = 0
bt:
	if base.B2i32(iP == 0)|base.B2i32(f0 == 0) != 0 {
		goto bu
	}
	f2 = dv
bv:
	iZ = m.G1
	if iZ == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	f5 = 1
	i9 = m.G1
	if i9 == f5 {
		e = j
		f = a7
		g = i
		h = f5
		goto a
	}
	c = f4
	goto ap
bq:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 8
	iM = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(fZ)))
	iO = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	dv = iN
	eP = iO
	goto br
bx:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = eQ
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = dv
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = eP
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 8
	f4 = 0
	goto D
bs:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	f0 = iW
	goto bt
bu:
	eQ = 0
	f1 = 1
	m.StepsLeft = b - 1
	iX = Fn8531(m, dv, eP, eQ, f1, eQ)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == f1 {
		goto bx
	}
	f2 = iX
	goto bv
bw:
	f4 = f2
	goto D
aq:
	f6 = 0
	jb = m.G1
	if jb == 2 {
		goto by
	}
	N = c
	p = 16862967
	dw = 474
	dx = 1
	eR = f6
bz:
	jl = m.G1
	if jl == 2 {
		goto bA
	}
	ak = f6
bB:
	js = m.G1
	f7 = 0
	if base.B2i32(js == f7)|base.B2i32(ak == f7) != 0 {
		goto bC
	}
	al = eR
bD:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(ak == 1) != 0 {
		goto bE
	}
bF:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(ak == 2) != 0 {
		goto bG
	}
	dy = N
bH:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(ak == 3) != 0 {
		goto bI
	}
	eS = p
bJ:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(ak == 4) != 0 {
		goto bK
	}
E:
	jO = m.G1
	if jO == 1 {
		e = j
		f = c
		g = i
		h = 2
		goto a
	}
	goto ar
by:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 20
	jf = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(a9)))
	jh = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	jk = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	N = jg
	p = jk
	dw = jh
	dx = ji
	eR = jj
	goto bz
c:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = bd
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ba
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = bc
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 20
	goto E
bA:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	ak = jr
	goto bB
bC:
	m.StepsLeft = b - 1
	jt = Fn7933(m, p)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		ba = N
		bb = p
		bc = eR
		bd = 0
		goto c
	}
	al = jt
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn8675(m, N, al, dw, dx, 2)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	jw = m.G1
	if jw == f8 {
		ba = N
		bb = p
		bc = al
		bd = f8
		goto c
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	jy = Fn3426(m, N, 0, 10)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		ba = N
		bb = p
		bc = al
		bd = 2
		goto c
	}
	dy = jy
	goto bH
bI:
	m.StepsLeft = b - 1
	jB = Fn7933(m, p)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		ba = dy
		bb = p
		bc = al
		bd = 3
		goto c
	}
	eS = jB
	goto bJ
bK:
	f9 = 1
	m.StepsLeft = b - 1
	Fn8675(m, dy, eS, dw, dx, f9)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == f9 {
		ba = dy
		bb = eS
		bc = al
		bd = 4
		goto c
	}
	goto E
as:
	ga = 0
	jQ = m.G1
	if jQ == 2 {
		goto bL
	}
	O = c
	q = 16849566
	dz = 475
	dA = -1
	eT = ga
bM:
	j0 = m.G1
	if j0 == 2 {
		goto bN
	}
	am = ga
bO:
	j7 = m.G1
	gb = 0
	if base.B2i32(j7 == gb)|base.B2i32(am == gb) != 0 {
		goto bP
	}
	an = eT
bQ:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(am == 1) != 0 {
		goto bR
	}
bS:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(am == 2) != 0 {
		goto bT
	}
	dB = O
bU:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(am == 3) != 0 {
		goto bV
	}
	eU = q
bW:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(am == 4) != 0 {
		goto bX
	}
F:
	kt = m.G1
	if kt == 1 {
		e = j
		f = c
		g = i
		h = 3
		goto a
	}
	goto at
bL:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 20
	jU = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(bf)))
	jW = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	O = jV
	q = jZ
	dz = jW
	dA = jX
	eT = jY
	goto bM
d:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = bj
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = bi
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 20
	goto F
bN:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	am = j6
	goto bO
bP:
	m.StepsLeft = b - 1
	j8 = Fn7933(m, q)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		bg = O
		bh = q
		bi = eT
		bj = 0
		goto d
	}
	an = j8
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn8675(m, O, an, dz, dA, 2)
	a = m.M
	b = m.StepsLeft
	gc = 1
	kb = m.G1
	if kb == gc {
		bg = O
		bh = q
		bi = an
		bj = gc
		goto d
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	kd = Fn3426(m, O, 0, 10)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		bg = O
		bh = q
		bi = an
		bj = 2
		goto d
	}
	dB = kd
	goto bU
bV:
	m.StepsLeft = b - 1
	kg = Fn7933(m, q)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		bg = dB
		bh = q
		bi = an
		bj = 3
		goto d
	}
	eU = kg
	goto bW
bX:
	gd = 1
	m.StepsLeft = b - 1
	Fn8675(m, dB, eU, dz, dA, gd)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == gd {
		bg = dB
		bh = eU
		bi = an
		bj = 4
		goto d
	}
	goto F
au:
	ge = 0
	kv = m.G1
	if kv == 2 {
		goto bY
	}
	P = c
	r = 16863767
	dC = 476
	dD = -1
	eV = ge
bZ:
	kF = m.G1
	if kF == 2 {
		goto b0
	}
	ao = ge
b1:
	kM = m.G1
	gf = 0
	if base.B2i32(kM == gf)|base.B2i32(ao == gf) != 0 {
		goto b2
	}
	ap = eV
b3:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(ao == 1) != 0 {
		goto b4
	}
b5:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(ao == 2) != 0 {
		goto b6
	}
	dE = P
b7:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(ao == 3) != 0 {
		goto b8
	}
	eW = r
b9:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(ao == 4) != 0 {
		goto ca
	}
G:
	k8 = m.G1
	if k8 == 1 {
		e = j
		f = c
		g = i
		h = 4
		goto a
	}
	goto av
bY:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 20
	kz = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(bl)))
	kB = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	P = kA
	r = kE
	dC = kB
	dD = kC
	eV = kD
	goto bZ
e:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = bp
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = bo
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 20
	goto G
b0:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	ao = kL
	goto b1
b2:
	m.StepsLeft = b - 1
	kN = Fn7933(m, r)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		bm = P
		bn = r
		bo = eV
		bp = 0
		goto e
	}
	ap = kN
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn8675(m, P, ap, dC, dD, 2)
	a = m.M
	b = m.StepsLeft
	gg = 1
	kQ = m.G1
	if kQ == gg {
		bm = P
		bn = r
		bo = ap
		bp = gg
		goto e
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	kS = Fn3426(m, P, 0, 10)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		bm = P
		bn = r
		bo = ap
		bp = 2
		goto e
	}
	dE = kS
	goto b7
b8:
	m.StepsLeft = b - 1
	kV = Fn7933(m, r)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		bm = dE
		bn = r
		bo = ap
		bp = 3
		goto e
	}
	eW = kV
	goto b9
ca:
	gh = 1
	m.StepsLeft = b - 1
	Fn8675(m, dE, eW, dC, dD, gh)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == gh {
		bm = dE
		bn = eW
		bo = ap
		bp = 4
		goto e
	}
	goto G
aw:
	gi = 0
	la = m.G1
	if la == 2 {
		goto cb
	}
	Q = c
	s = 16807118
	dF = 477
	dG = -1
	eX = gi
cc:
	lk = m.G1
	if lk == 2 {
		goto cd
	}
	aq = gi
ce:
	lr = m.G1
	gj = 0
	if base.B2i32(lr == gj)|base.B2i32(aq == gj) != 0 {
		goto cf
	}
	ar = eX
cg:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(aq == 1) != 0 {
		goto ch
	}
ci:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(aq == 2) != 0 {
		goto cj
	}
	dH = Q
ck:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(aq == 3) != 0 {
		goto cl
	}
	eY = s
cm:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(aq == 4) != 0 {
		goto cn
	}
H:
	lN = m.G1
	if lN == 1 {
		e = j
		f = c
		g = i
		h = 5
		goto a
	}
	goto ax
cb:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 20
	le = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(br)))
	lg = *(*int32)(unsafe.Add(a, uint32(br)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(br)+12))
	li = *(*int32)(unsafe.Add(a, uint32(br)+16))
	lj = *(*int32)(unsafe.Add(a, uint32(br)+4))
	Q = lf
	s = lj
	dF = lg
	dG = lh
	eX = li
	goto cc
f:
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = bv
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 4
	lJ = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = bu
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 20
	goto H
cd:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	aq = lq
	goto ce
cf:
	m.StepsLeft = b - 1
	ls = Fn7933(m, s)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		bs = Q
		bt = s
		bu = eX
		bv = 0
		goto f
	}
	ar = ls
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn8675(m, Q, ar, dF, dG, 2)
	a = m.M
	b = m.StepsLeft
	gk = 1
	lv = m.G1
	if lv == gk {
		bs = Q
		bt = s
		bu = ar
		bv = gk
		goto f
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	lx = Fn3426(m, Q, 0, 10)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		bs = Q
		bt = s
		bu = ar
		bv = 2
		goto f
	}
	dH = lx
	goto ck
cl:
	m.StepsLeft = b - 1
	lA = Fn7933(m, s)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		bs = dH
		bt = s
		bu = ar
		bv = 3
		goto f
	}
	eY = lA
	goto cm
cn:
	gl = 1
	m.StepsLeft = b - 1
	Fn8675(m, dH, eY, dF, dG, gl)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == gl {
		bs = dH
		bt = eY
		bu = ar
		bv = 4
		goto f
	}
	goto H
ay:
	gm = 0
	lP = m.G1
	if lP == 2 {
		goto co
	}
	R = c
	t = 16802107
	dI = 478
	dJ = -1
	eZ = gm
cp:
	lZ = m.G1
	if lZ == 2 {
		goto cq
	}
	as = gm
cr:
	l6 = m.G1
	gn = 0
	if base.B2i32(l6 == gn)|base.B2i32(as == gn) != 0 {
		goto cs
	}
	at = eZ
ct:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(as == 1) != 0 {
		goto cu
	}
cv:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(as == 2) != 0 {
		goto cw
	}
	dK = R
cx:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(as == 3) != 0 {
		goto cy
	}
	e0 = t
cz:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(as == 4) != 0 {
		goto cA
	}
I:
	ms = m.G1
	if ms == 1 {
		e = j
		f = c
		g = i
		h = 6
		goto a
	}
	goto az
co:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 20
	lT = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(bx)))
	lV = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	lY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	R = lU
	t = lY
	dI = lV
	dJ = lW
	eZ = lX
	goto cp
g:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = bB
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = by
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = bA
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 20
	goto I
cq:
	l0 = m.G2
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	as = l5
	goto cr
cs:
	m.StepsLeft = b - 1
	l7 = Fn7933(m, t)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		by = R
		bz = t
		bA = eZ
		bB = 0
		goto g
	}
	at = l7
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn8675(m, R, at, dI, dJ, 2)
	a = m.M
	b = m.StepsLeft
	gp = 1
	ma = m.G1
	if ma == gp {
		by = R
		bz = t
		bA = at
		bB = gp
		goto g
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	mc = Fn3426(m, R, 0, 10)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		by = R
		bz = t
		bA = at
		bB = 2
		goto g
	}
	dK = mc
	goto cx
cy:
	m.StepsLeft = b - 1
	mf = Fn7933(m, t)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		by = dK
		bz = t
		bA = at
		bB = 3
		goto g
	}
	e0 = mf
	goto cz
cA:
	gq = 1
	m.StepsLeft = b - 1
	Fn8675(m, dK, e0, dI, dJ, gq)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == gq {
		by = dK
		bz = e0
		bA = at
		bB = 4
		goto g
	}
	goto I
aA:
	gr = 0
	mu = m.G1
	if mu == 2 {
		goto cB
	}
	S = c
	u = 16801920
	dL = 479
	dM = -1
	e1 = gr
cC:
	mE = m.G1
	if mE == 2 {
		goto cD
	}
	au = gr
cE:
	mL = m.G1
	gs = 0
	if base.B2i32(mL == gs)|base.B2i32(au == gs) != 0 {
		goto cF
	}
	av = e1
cG:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(au == 1) != 0 {
		goto cH
	}
cI:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(au == 2) != 0 {
		goto cJ
	}
	dN = S
cK:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(au == 3) != 0 {
		goto cL
	}
	e2 = u
cM:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(au == 4) != 0 {
		goto cN
	}
J:
	m7 = m.G1
	if m7 == 1 {
		e = j
		f = c
		g = i
		h = 7
		goto a
	}
	goto aB
cB:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 20
	my = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(bD)))
	mA = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	mC = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	mD = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	S = mz
	u = mD
	dL = mA
	dM = mB
	e1 = mC
	goto cC
h:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = bH
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bE
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = bG
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 20
	goto J
cD:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 4
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	au = mK
	goto cE
cF:
	m.StepsLeft = b - 1
	mM = Fn7933(m, u)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		bE = S
		bF = u
		bG = e1
		bH = 0
		goto h
	}
	av = mM
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn8675(m, S, av, dL, dM, 2)
	a = m.M
	b = m.StepsLeft
	gt = 1
	mP = m.G1
	if mP == gt {
		bE = S
		bF = u
		bG = av
		bH = gt
		goto h
	}
	goto cI
cJ:
	m.StepsLeft = b - 1
	mR = Fn3426(m, S, 0, 10)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		bE = S
		bF = u
		bG = av
		bH = 2
		goto h
	}
	dN = mR
	goto cK
cL:
	m.StepsLeft = b - 1
	mU = Fn7933(m, u)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		bE = dN
		bF = u
		bG = av
		bH = 3
		goto h
	}
	e2 = mU
	goto cM
cN:
	gu = 1
	m.StepsLeft = b - 1
	Fn8675(m, dN, e2, dL, dM, gu)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == gu {
		bE = dN
		bF = e2
		bG = av
		bH = 4
		goto h
	}
	goto J
aC:
	gv = 0
	m9 = m.G1
	if m9 == 2 {
		goto cO
	}
	T = c
	v = 16847689
	dO = 480
	dP = 1
	e3 = gv
cP:
	nj = m.G1
	if nj == 2 {
		goto cQ
	}
	aw = gv
cR:
	nq = m.G1
	gw = 0
	if base.B2i32(nq == gw)|base.B2i32(aw == gw) != 0 {
		goto cS
	}
	ax = e3
cT:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(aw == 1) != 0 {
		goto cU
	}
cV:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(aw == 2) != 0 {
		goto cW
	}
	dQ = T
cX:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(aw == 3) != 0 {
		goto cY
	}
	e4 = v
cZ:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(aw == 4) != 0 {
		goto c0
	}
K:
	nM = m.G1
	if nM == 1 {
		e = j
		f = c
		g = i
		h = 8
		goto a
	}
	goto aD
cO:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 20
	nd = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = *(*int32)(unsafe.Add(a, uint32(bJ)))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	nh = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	T = ne
	v = ni
	dO = nf
	dP = ng
	e3 = nh
	goto cP
i:
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = bN
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 4
	nI = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bK
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = bM
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 20
	goto K
cQ:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	aw = np
	goto cR
cS:
	m.StepsLeft = b - 1
	nr = Fn7933(m, v)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		bK = T
		bL = v
		bM = e3
		bN = 0
		goto i
	}
	ax = nr
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn8675(m, T, ax, dO, dP, 2)
	a = m.M
	b = m.StepsLeft
	gx = 1
	nu = m.G1
	if nu == gx {
		bK = T
		bL = v
		bM = ax
		bN = gx
		goto i
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	nw = Fn3426(m, T, 0, 10)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		bK = T
		bL = v
		bM = ax
		bN = 2
		goto i
	}
	dQ = nw
	goto cX
cY:
	m.StepsLeft = b - 1
	nz = Fn7933(m, v)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		bK = dQ
		bL = v
		bM = ax
		bN = 3
		goto i
	}
	e4 = nz
	goto cZ
c0:
	gy = 1
	m.StepsLeft = b - 1
	Fn8675(m, dQ, e4, dO, dP, gy)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == gy {
		bK = dQ
		bL = e4
		bM = ax
		bN = 4
		goto i
	}
	goto K
aE:
	e5 = 0
	nO = m.G1
	if nO == 2 {
		goto c1
	}
	U = c
	w = 16788460
	dR = 481
	dS = e5
	e6 = e5
c2:
	nY = m.G1
	if nY == 2 {
		goto c3
	}
	ay = e5
c4:
	n5 = m.G1
	gz = 0
	if base.B2i32(n5 == gz)|base.B2i32(ay == gz) != 0 {
		goto c5
	}
	az = e6
c6:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(ay == 1) != 0 {
		goto c7
	}
c8:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(ay == 2) != 0 {
		goto c9
	}
	dT = U
da:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(ay == 3) != 0 {
		goto db
	}
	e7 = w
dc:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(ay == 4) != 0 {
		goto dd
	}
L:
	or = m.G1
	if or == 1 {
		e = j
		f = c
		g = i
		h = 9
		goto a
	}
	goto aF
c1:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 20
	nS = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(nS)))
	nT = *(*int32)(unsafe.Add(a, uint32(bP)))
	nU = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	U = nT
	w = nX
	dR = nU
	dS = nV
	e6 = nW
	goto c2
j:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = bT
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 4
	on = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = bS
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 20
	goto L
c3:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	ay = n4
	goto c4
c5:
	m.StepsLeft = b - 1
	n6 = Fn7933(m, w)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		bQ = U
		bR = w
		bS = e6
		bT = 0
		goto j
	}
	az = n6
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn8675(m, U, az, dR, dS, 2)
	a = m.M
	b = m.StepsLeft
	gA = 1
	n9 = m.G1
	if n9 == gA {
		bQ = U
		bR = w
		bS = az
		bT = gA
		goto j
	}
	goto c8
c9:
	m.StepsLeft = b - 1
	ob = Fn3426(m, U, 0, 10)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		bQ = U
		bR = w
		bS = az
		bT = 2
		goto j
	}
	dT = ob
	goto da
db:
	m.StepsLeft = b - 1
	oe = Fn7933(m, w)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		bQ = dT
		bR = w
		bS = az
		bT = 3
		goto j
	}
	e7 = oe
	goto dc
dd:
	gB = 1
	m.StepsLeft = b - 1
	Fn8675(m, dT, e7, dR, dS, gB)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == gB {
		bQ = dT
		bR = e7
		bS = az
		bT = 4
		goto j
	}
	goto L
aG:
	gC = 0
	ot = m.G1
	if ot == 2 {
		goto de
	}
	V = c
	x = 16862922
	dU = 482
	dV = 1
	e8 = gC
df:
	oD = m.G1
	if oD == 2 {
		goto dg
	}
	aA = gC
dh:
	oK = m.G1
	gD = 0
	if base.B2i32(oK == gD)|base.B2i32(aA == gD) != 0 {
		goto di
	}
	aB = e8
dj:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(aA == 1) != 0 {
		goto dk
	}
dl:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(aA == 2) != 0 {
		goto dm
	}
	dW = V
dn:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(aA == 3) != 0 {
		goto do
	}
	e9 = x
dp:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(aA == 4) != 0 {
		goto dq
	}
M:
	o6 = m.G1
	if o6 == 1 {
		e = j
		f = c
		g = i
		h = 10
		goto a
	}
	goto aH
de:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 20
	ox = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ox)))
	oy = *(*int32)(unsafe.Add(a, uint32(bV)))
	oz = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	oA = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	oB = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	oC = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	V = oy
	x = oC
	dU = oz
	dV = oA
	e8 = oB
	goto df
k:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = bZ
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bW
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = bY
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 20
	goto M
dg:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	aA = oJ
	goto dh
di:
	m.StepsLeft = b - 1
	oL = Fn7933(m, x)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		bW = V
		bX = x
		bY = e8
		bZ = 0
		goto k
	}
	aB = oL
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn8675(m, V, aB, dU, dV, 2)
	a = m.M
	b = m.StepsLeft
	gE = 1
	oO = m.G1
	if oO == gE {
		bW = V
		bX = x
		bY = aB
		bZ = gE
		goto k
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	oQ = Fn3426(m, V, 0, 10)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		bW = V
		bX = x
		bY = aB
		bZ = 2
		goto k
	}
	dW = oQ
	goto dn
do:
	m.StepsLeft = b - 1
	oT = Fn7933(m, x)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		bW = dW
		bX = x
		bY = aB
		bZ = 3
		goto k
	}
	e9 = oT
	goto dp
dq:
	gF = 1
	m.StepsLeft = b - 1
	Fn8675(m, dW, e9, dU, dV, gF)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == gF {
		bW = dW
		bX = e9
		bY = aB
		bZ = 4
		goto k
	}
	goto M
aI:
	gG = 0
	o8 = m.G1
	if o8 == 2 {
		goto dr
	}
	W = c
	y = 16862949
	dX = 483
	dY = 1
	fa = gG
ds:
	pi = m.G1
	if pi == 2 {
		goto dt
	}
	aC = gG
du:
	pp = m.G1
	gH = 0
	if base.B2i32(pp == gH)|base.B2i32(aC == gH) != 0 {
		goto dv
	}
	aD = fa
dw:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(aC == 1) != 0 {
		goto dx
	}
dy:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(aC == 2) != 0 {
		goto dz
	}
	dZ = W
dA:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(aC == 3) != 0 {
		goto dB
	}
	fb = y
dC:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(aC == 4) != 0 {
		goto dD
	}
N:
	pL = m.G1
	if pL == 1 {
		e = j
		f = c
		g = i
		h = 11
		goto a
	}
	goto aJ
dr:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 20
	pc = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(pc)))
	pd = *(*int32)(unsafe.Add(a, uint32(b1)))
	pe = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	pf = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	pg = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	ph = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	W = pd
	y = ph
	dX = pe
	dY = pf
	fa = pg
	goto ds
l:
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = b5
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 4
	pH = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b2
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dY
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = b4
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 20
	goto N
dt:
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl - 4
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	aC = po
	goto du
dv:
	m.StepsLeft = b - 1
	pq = Fn7933(m, y)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		b2 = W
		b3 = y
		b4 = fa
		b5 = 0
		goto l
	}
	aD = pq
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn8675(m, W, aD, dX, dY, 2)
	a = m.M
	b = m.StepsLeft
	gI = 1
	pt = m.G1
	if pt == gI {
		b2 = W
		b3 = y
		b4 = aD
		b5 = gI
		goto l
	}
	goto dy
dz:
	m.StepsLeft = b - 1
	pv = Fn3426(m, W, 0, 10)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		b2 = W
		b3 = y
		b4 = aD
		b5 = 2
		goto l
	}
	dZ = pv
	goto dA
dB:
	m.StepsLeft = b - 1
	py = Fn7933(m, y)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		b2 = dZ
		b3 = y
		b4 = aD
		b5 = 3
		goto l
	}
	fb = py
	goto dC
dD:
	gJ = 1
	m.StepsLeft = b - 1
	Fn8675(m, dZ, fb, dX, dY, gJ)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == gJ {
		b2 = dZ
		b3 = fb
		b4 = aD
		b5 = 4
		goto l
	}
	goto N
aK:
	m.StepsLeft = b - 1
	pN = Fn7932(m, 16828215, 21)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		e = j
		f = c
		g = i
		h = 12
		goto a
	}
	d0 = pN
	goto aL
aM:
	pQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = pQ
	goto aN
aO:
	pS = m.G1
	if pS == 2 {
		goto dE
	}
	fd = c
	fe = d0
	d1 = aE
dF:
	p0 = m.G1
	if p0 == 2 {
		goto dG
	}
	ff = 0
dH:
	p7 = m.G1
	gK = 0
	if base.B2i32(p7 == gK)|base.B2i32(ff == gK) != 0 {
		goto dI
	}
	d2 = d1
dJ:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(ff == 1) != 0 {
		goto dK
	}
dL:
	qc = m.G1
	if qc == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	qm = m.G1
	if qm == 1 {
		e = d0
		f = c
		g = aE
		h = 13
		goto a
	}
	b7 = gO
	goto aP
dE:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 12
	pW = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(pW)))
	pX = *(*int32)(unsafe.Add(a, uint32(fc)))
	pY = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	fd = pX
	fe = pY
	d1 = pZ
	goto dF
P:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = gN
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fd
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(fg)+8)) = gM
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 12
	gO = 0
	goto O
dG:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	ff = p6
	goto dH
dI:
	m.StepsLeft = b - 1
	p8 = Fn3416(m, fd, fe, d1)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		gM = d1
		gN = 0
		goto P
	}
	d2 = p8
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn8799(m, d2)
	a = m.M
	b = m.StepsLeft
	gL = 1
	qb = m.G1
	if qb == gL {
		gM = d2
		gN = gL
		goto P
	}
	goto dL
dM:
	gO = d2
	goto O
aQ:
	*(*int32)(unsafe.Add(a, _consts[3])) = b7
	goto aR
aS:
	gP = 0
	qp = m.G1
	if qp == 2 {
		goto dN
	}
	l = b7
dO:
	qw = m.G1
	if qw == 2 {
		goto dP
	}
	fh = gP
dQ:
	qD = m.G1
	if qD != 0 {
		goto dR
	}
	gQ = base.B2i32(l == 0)
dS:
	qE = m.G1
	if qE == 0 {
		goto dT
	}
dU:
	qH = m.G1
	gT = 0
	if base.B2i32(qH == gT)|base.B2i32(fh == gT) != 0 {
		goto dV
	}
dW:
	qJ = m.G1
	if qJ == 0 {
		goto Q
	}
z:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(fh == 1) != 0 {
		goto dX
	}
dY:
	qM = m.G1
	if qM == 0 {
		goto dZ
	}
Q:
	qX = m.G1
	if qX == 1 {
		e = b7
		f = c
		g = aE
		h = 14
		goto a
	}
	goto aT
dN:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 4
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	l = qv
	goto dO
R:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = gV
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	gW = 4
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + gW
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = l
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + gW
	goto Q
dP:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	fh = qC
	goto dQ
dR:
	gQ = gP
	goto dS
dT:
	if gQ != 0 {
		goto z
	}
	if l&3 != 0 {
		goto z
	}
	qF = *(*int32)(unsafe.Add(a, uint32(l)))
	if qF&31 != 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l+68))) = -1
	qG = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = qG
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = b8 | 131072
	if b8 != gR {
		goto d1
	}
d2:
	goto dU
d1:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b8 == d3 {
		goto d3
	}
	gS = d3
d4:
	*(*int32)(unsafe.Add(a, uint32(l))) = gS
	if b8 != d3 {
		b8 = d3
		goto d0
	}
	goto d2
d3:
	gS = gR
	goto d4
dV:
	m.StepsLeft = b - 1
	Fn3392(m, l, 4714, -1)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		gV = 0
		goto R
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn3989(m, l, 2)
	a = m.M
	b = m.StepsLeft
	gU = 1
	qL = m.G1
	if qL == gU {
		gV = gU
		goto R
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	qZ = *(*int32)(unsafe.Add(a, _consts[3]))
	b9 = qZ
	goto aV
aW:
	m.StepsLeft = b - 1
	q1 = Fn7932(m, 16875157, 4)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		e = b9
		f = c
		g = aE
		h = 15
		goto a
	}
	ca = q1
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3461(m, b9, ca, 484, 0)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		e = b9
		f = c
		g = ca
		h = 16
		goto a
	}
	goto aZ
a0:
	q6 = *(*int32)(unsafe.Add(a, _consts[3]))
	cb = q6
	goto a1
a2:
	m.StepsLeft = b - 1
	q8 = Fn7932(m, 16797385, 7)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		e = cb
		f = c
		g = ca
		h = 17
		goto a
	}
	cc = q8
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3461(m, cb, cc, 485, 0)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		e = cb
		f = c
		g = cc
		h = 18
		goto a
	}
	goto a5
a6:
	rd = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = rd
	goto a7
a8:
	m.StepsLeft = b - 1
	rf = Fn7932(m, 16895077, 18)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == 1 {
		e = aF
		f = c
		g = cc
		h = 19
		goto a
	}
	cd = rf
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn3461(m, aF, cd, 486, 0)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		e = aF
		f = c
		g = cd
		h = 20
		goto a
	}
	goto bb
bc:
	rk = m.G1
	if rk == 2 {
		goto d5
	}
	k = c
d6:
	rr = m.G1
	if rr == 2 {
		goto d7
	}
	n = a6
d8:
	ry = m.G1
	gX = 0
	if base.B2i32(ry == gX)|base.B2i32(n == gX) != 0 {
		goto d9
	}
ea:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(n == 1) != 0 {
		goto eb
	}
ec:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(n == 2) != 0 {
		goto ed
	}
ee:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(n == 3) != 0 {
		goto ef
	}
eg:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(n == 4) != 0 {
		goto eh
	}
ei:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(n == 5) != 0 {
		goto ej
	}
ek:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(n == 6) != 0 {
		goto el
	}
em:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(n == 7) != 0 {
		goto en
	}
eo:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(n == 8) != 0 {
		goto ep
	}
eq:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(n == 9) != 0 {
		goto er
	}
S:
	yk = m.G1
	if yk == 1 {
		e = aF
		f = c
		g = cd
		h = 21
		goto a
	}
	goto bd
d5:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 4
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	k = rq
	goto d6
b:
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(yb))) = o
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	hy = 4
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye + hy
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = k
	yh = m.G2
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = yj + hy
	goto S
d7:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 4
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	n = rx
	goto d8
d9:
	fi = 0
	rz = m.G1
	if rz == 2 {
		goto es
	}
	X = k
	z = 16806017
	d4 = 451
	d5 = fi
	fj = fi
et:
	rJ = m.G1
	if rJ == 2 {
		goto eu
	}
	aG = fi
ev:
	rQ = m.G1
	gY = 0
	if base.B2i32(rQ == gY)|base.B2i32(aG == gY) != 0 {
		goto ew
	}
	aH = fj
ex:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(aG == 1) != 0 {
		goto ey
	}
ez:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(aG == 2) != 0 {
		goto eA
	}
	d6 = X
eB:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(aG == 3) != 0 {
		goto eC
	}
	fk = z
eD:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(aG == 4) != 0 {
		goto eE
	}
T:
	sc = m.G1
	if sc == 1 {
		o = 0
		goto b
	}
	goto ea
es:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 20
	rD = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(rD)))
	rE = *(*int32)(unsafe.Add(a, uint32(ce)))
	rF = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	rG = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	rH = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	rI = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	X = rE
	z = rI
	d4 = rF
	d5 = rG
	fj = rH
	goto et
m:
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = ci
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 4
	r8 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cf
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = d5
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = ch
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb + 20
	goto T
eu:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 4
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	aG = rP
	goto ev
ew:
	m.StepsLeft = b - 1
	rR = Fn7933(m, z)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		cf = X
		cg = z
		ch = fj
		ci = 0
		goto m
	}
	aH = rR
	goto ex
ey:
	m.StepsLeft = b - 1
	Fn8675(m, X, aH, d4, d5, 2)
	a = m.M
	b = m.StepsLeft
	gZ = 1
	rU = m.G1
	if rU == gZ {
		cf = X
		cg = z
		ch = aH
		ci = gZ
		goto m
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	rW = Fn3426(m, X, 0, 10)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == 1 {
		cf = X
		cg = z
		ch = aH
		ci = 2
		goto m
	}
	d6 = rW
	goto eB
eC:
	m.StepsLeft = b - 1
	rZ = Fn7933(m, z)
	a = m.M
	b = m.StepsLeft
	r0 = m.G1
	if r0 == 1 {
		cf = d6
		cg = z
		ch = aH
		ci = 3
		goto m
	}
	fk = rZ
	goto eD
eE:
	g0 = 1
	m.StepsLeft = b - 1
	Fn8675(m, d6, fk, d4, d5, g0)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == g0 {
		cf = d6
		cg = fk
		ch = aH
		ci = 4
		goto m
	}
	goto T
eb:
	fl = 0
	se = m.G1
	if se == 2 {
		goto eF
	}
	Y = k
	A = 16788019
	d7 = 452
	d8 = fl
	fm = fl
eG:
	so = m.G1
	if so == 2 {
		goto eH
	}
	aI = fl
eI:
	sv = m.G1
	g1 = 0
	if base.B2i32(sv == g1)|base.B2i32(aI == g1) != 0 {
		goto eJ
	}
	aJ = fm
eK:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(aI == 1) != 0 {
		goto eL
	}
eM:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(aI == 2) != 0 {
		goto eN
	}
	d9 = Y
eO:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(aI == 3) != 0 {
		goto eP
	}
	fn = A
eQ:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(aI == 4) != 0 {
		goto eR
	}
U:
	g4 = 1
	sR = m.G1
	if sR == g4 {
		o = g4
		goto b
	}
	goto ec
eF:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 20
	si = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = *(*int32)(unsafe.Add(a, uint32(ck)))
	sk = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	sl = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	sm = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	sn = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	Y = sj
	A = sn
	d7 = sk
	d8 = sl
	fm = sm
	goto eG
n:
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = co
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM + 4
	sN = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cl
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(cp)+16)) = cn
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ + 20
	goto U
eH:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 4
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	aI = su
	goto eI
eJ:
	m.StepsLeft = b - 1
	sw = Fn7933(m, A)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		cl = Y
		cm = A
		cn = fm
		co = 0
		goto n
	}
	aJ = sw
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn8675(m, Y, aJ, d7, d8, 2)
	a = m.M
	b = m.StepsLeft
	g2 = 1
	sz = m.G1
	if sz == g2 {
		cl = Y
		cm = A
		cn = aJ
		co = g2
		goto n
	}
	goto eM
eN:
	m.StepsLeft = b - 1
	sB = Fn3426(m, Y, 0, 10)
	a = m.M
	b = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		cl = Y
		cm = A
		cn = aJ
		co = 2
		goto n
	}
	d9 = sB
	goto eO
eP:
	m.StepsLeft = b - 1
	sE = Fn7933(m, A)
	a = m.M
	b = m.StepsLeft
	sF = m.G1
	if sF == 1 {
		cl = d9
		cm = A
		cn = aJ
		co = 3
		goto n
	}
	fn = sE
	goto eQ
eR:
	g3 = 1
	m.StepsLeft = b - 1
	Fn8675(m, d9, fn, d7, d8, g3)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == g3 {
		cl = d9
		cm = fn
		cn = aJ
		co = 4
		goto n
	}
	goto U
ed:
	fo = 0
	sT = m.G1
	if sT == 2 {
		goto eS
	}
	Z = k
	B = 16832748
	ea = 453
	eb = fo
	fp = fo
eT:
	s3 = m.G1
	if s3 == 2 {
		goto eU
	}
	aK = fo
eV:
	ta = m.G1
	g5 = 0
	if base.B2i32(ta == g5)|base.B2i32(aK == g5) != 0 {
		goto eW
	}
	aL = fp
eX:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(aK == 1) != 0 {
		goto eY
	}
eZ:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(aK == 2) != 0 {
		goto e0
	}
	ec = Z
e1:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(aK == 3) != 0 {
		goto e2
	}
	fq = B
e3:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(aK == 4) != 0 {
		goto e4
	}
V:
	tw = m.G1
	if tw == 1 {
		o = 2
		goto b
	}
	goto ee
eS:
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW - 20
	sX = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(sX)))
	sY = *(*int32)(unsafe.Add(a, uint32(cq)))
	sZ = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	s0 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	s1 = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	s2 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	Z = sY
	B = s2
	ea = sZ
	eb = s0
	fp = s1
	goto eT
o:
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(to))) = cu
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 4
	ts = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cr
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = ct
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 20
	goto V
eU:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 4
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	aK = s9
	goto eV
eW:
	m.StepsLeft = b - 1
	tb = Fn7933(m, B)
	a = m.M
	b = m.StepsLeft
	tc = m.G1
	if tc == 1 {
		cr = Z
		cs = B
		ct = fp
		cu = 0
		goto o
	}
	aL = tb
	goto eX
eY:
	m.StepsLeft = b - 1
	Fn8675(m, Z, aL, ea, eb, 2)
	a = m.M
	b = m.StepsLeft
	g6 = 1
	te = m.G1
	if te == g6 {
		cr = Z
		cs = B
		ct = aL
		cu = g6
		goto o
	}
	goto eZ
e0:
	m.StepsLeft = b - 1
	tg = Fn3426(m, Z, 0, 10)
	a = m.M
	b = m.StepsLeft
	th = m.G1
	if th == 1 {
		cr = Z
		cs = B
		ct = aL
		cu = 2
		goto o
	}
	ec = tg
	goto e1
e2:
	m.StepsLeft = b - 1
	tj = Fn7933(m, B)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		cr = ec
		cs = B
		ct = aL
		cu = 3
		goto o
	}
	fq = tj
	goto e3
e4:
	g7 = 1
	m.StepsLeft = b - 1
	Fn8675(m, ec, fq, ea, eb, g7)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == g7 {
		cr = ec
		cs = fq
		ct = aL
		cu = 4
		goto o
	}
	goto V
ef:
	fr = 0
	ty = m.G1
	if ty == 2 {
		goto e5
	}
	aa = k
	C = 16831862
	ed = 454
	ee = fr
	fs = fr
e6:
	tI = m.G1
	if tI == 2 {
		goto e7
	}
	aM = fr
e8:
	tP = m.G1
	g8 = 0
	if base.B2i32(tP == g8)|base.B2i32(aM == g8) != 0 {
		goto e9
	}
	aN = fs
fa:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(aM == 1) != 0 {
		goto fb
	}
fc:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(aM == 2) != 0 {
		goto fd
	}
	ef = aa
fe:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(aM == 3) != 0 {
		goto ff
	}
	ft = C
fg:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(aM == 4) != 0 {
		goto fh
	}
W:
	ub = m.G1
	if ub == 1 {
		o = 3
		goto b
	}
	goto eg
e5:
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB - 20
	tC = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(tC)))
	tD = *(*int32)(unsafe.Add(a, uint32(cw)))
	tE = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	tF = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	tG = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	tH = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aa = tD
	C = tH
	ed = tE
	ee = tF
	fs = tG
	goto e6
p:
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = cA
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 4
	t7 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cx
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = cz
	t8 = m.G2
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = ua + 20
	goto W
e7:
	tJ = m.G2
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tL - 4
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	aM = tO
	goto e8
e9:
	m.StepsLeft = b - 1
	tQ = Fn7933(m, C)
	a = m.M
	b = m.StepsLeft
	tR = m.G1
	if tR == 1 {
		cx = aa
		cy = C
		cz = fs
		cA = 0
		goto p
	}
	aN = tQ
	goto fa
fb:
	m.StepsLeft = b - 1
	Fn8675(m, aa, aN, ed, ee, 2)
	a = m.M
	b = m.StepsLeft
	g9 = 1
	tT = m.G1
	if tT == g9 {
		cx = aa
		cy = C
		cz = aN
		cA = g9
		goto p
	}
	goto fc
fd:
	m.StepsLeft = b - 1
	tV = Fn3426(m, aa, 0, 10)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		cx = aa
		cy = C
		cz = aN
		cA = 2
		goto p
	}
	ef = tV
	goto fe
ff:
	m.StepsLeft = b - 1
	tY = Fn7933(m, C)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		cx = ef
		cy = C
		cz = aN
		cA = 3
		goto p
	}
	ft = tY
	goto fg
fh:
	ha = 1
	m.StepsLeft = b - 1
	Fn8675(m, ef, ft, ed, ee, ha)
	a = m.M
	b = m.StepsLeft
	t1 = m.G1
	if t1 == ha {
		cx = ef
		cy = ft
		cz = aN
		cA = 4
		goto p
	}
	goto W
eh:
	fu = 0
	ud = m.G1
	if ud == 2 {
		goto fi
	}
	ab = k
	D = 16788062
	eg = 455
	eh = fu
	fv = fu
fj:
	un = m.G1
	if un == 2 {
		goto fk
	}
	aO = fu
fl:
	uu = m.G1
	hb = 0
	if base.B2i32(uu == hb)|base.B2i32(aO == hb) != 0 {
		goto fm
	}
	aP = fv
fn:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(aO == 1) != 0 {
		goto fo
	}
fp:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(aO == 2) != 0 {
		goto fq
	}
	ei = ab
fr:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(aO == 3) != 0 {
		goto fs
	}
	fw = D
ft:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(aO == 4) != 0 {
		goto fu
	}
X:
	uQ = m.G1
	if uQ == 1 {
		o = 4
		goto b
	}
	goto ei
fi:
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug - 20
	uh = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(uh)))
	ui = *(*int32)(unsafe.Add(a, uint32(cC)))
	uj = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	uk = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	ul = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	um = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ab = ui
	D = um
	eg = uj
	eh = uk
	fv = ul
	goto fj
q:
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = cG
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 4
	uM = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cD
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = cF
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 20
	goto X
fk:
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq - 4
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	aO = ut
	goto fl
fm:
	m.StepsLeft = b - 1
	uv = Fn7933(m, D)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		cD = ab
		cE = D
		cF = fv
		cG = 0
		goto q
	}
	aP = uv
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn8675(m, ab, aP, eg, eh, 2)
	a = m.M
	b = m.StepsLeft
	hc = 1
	uy = m.G1
	if uy == hc {
		cD = ab
		cE = D
		cF = aP
		cG = hc
		goto q
	}
	goto fp
fq:
	m.StepsLeft = b - 1
	uA = Fn3426(m, ab, 0, 10)
	a = m.M
	b = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		cD = ab
		cE = D
		cF = aP
		cG = 2
		goto q
	}
	ei = uA
	goto fr
fs:
	m.StepsLeft = b - 1
	uD = Fn7933(m, D)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		cD = ei
		cE = D
		cF = aP
		cG = 3
		goto q
	}
	fw = uD
	goto ft
fu:
	hd = 1
	m.StepsLeft = b - 1
	Fn8675(m, ei, fw, eg, eh, hd)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == hd {
		cD = ei
		cE = fw
		cF = aP
		cG = 4
		goto q
	}
	goto X
ej:
	he = 0
	uS = m.G1
	if uS == 2 {
		goto fv
	}
	ac = k
	E = 16879085
	ej = 456
	ek = 1
	fx = he
fw:
	u2 = m.G1
	if u2 == 2 {
		goto fx
	}
	aQ = he
fy:
	u9 = m.G1
	hf = 0
	if base.B2i32(u9 == hf)|base.B2i32(aQ == hf) != 0 {
		goto fz
	}
	aR = fx
fA:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(aQ == 1) != 0 {
		goto fB
	}
fC:
	ve = m.G1
	if base.B2i32(ve == 0)|base.B2i32(aQ == 2) != 0 {
		goto fD
	}
	el = ac
fE:
	vh = m.G1
	if base.B2i32(vh == 0)|base.B2i32(aQ == 3) != 0 {
		goto fF
	}
	fy = E
fG:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(aQ == 4) != 0 {
		goto fH
	}
Y:
	vv = m.G1
	if vv == 1 {
		o = 5
		goto b
	}
	goto ek
fv:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 20
	uW = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(uW)))
	uX = *(*int32)(unsafe.Add(a, uint32(cI)))
	uY = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	u0 = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	u1 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	ac = uX
	E = u1
	ej = uY
	ek = uZ
	fx = u0
	goto fw
r:
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = cM
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq + 4
	vr = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = cL
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu + 20
	goto Y
fx:
	u3 = m.G2
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = u5 - 4
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	aQ = u8
	goto fy
fz:
	m.StepsLeft = b - 1
	va = Fn7933(m, E)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == 1 {
		cJ = ac
		cK = E
		cL = fx
		cM = 0
		goto r
	}
	aR = va
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn8675(m, ac, aR, ej, ek, 2)
	a = m.M
	b = m.StepsLeft
	hg = 1
	vd = m.G1
	if vd == hg {
		cJ = ac
		cK = E
		cL = aR
		cM = hg
		goto r
	}
	goto fC
fD:
	m.StepsLeft = b - 1
	vf = Fn3426(m, ac, 0, 10)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		cJ = ac
		cK = E
		cL = aR
		cM = 2
		goto r
	}
	el = vf
	goto fE
fF:
	m.StepsLeft = b - 1
	vi = Fn7933(m, E)
	a = m.M
	b = m.StepsLeft
	vj = m.G1
	if vj == 1 {
		cJ = el
		cK = E
		cL = aR
		cM = 3
		goto r
	}
	fy = vi
	goto fG
fH:
	hh = 1
	m.StepsLeft = b - 1
	Fn8675(m, el, fy, ej, ek, hh)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == hh {
		cJ = el
		cK = fy
		cL = aR
		cM = 4
		goto r
	}
	goto Y
el:
	hi = 0
	vx = m.G1
	if vx == 2 {
		goto fI
	}
	ad = k
	F = 16876117
	em = 457
	en = 1
	fz = hi
fJ:
	vH = m.G1
	if vH == 2 {
		goto fK
	}
	aS = hi
fL:
	vO = m.G1
	hj = 0
	if base.B2i32(vO == hj)|base.B2i32(aS == hj) != 0 {
		goto fM
	}
	aT = fz
fN:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(aS == 1) != 0 {
		goto fO
	}
fP:
	vT = m.G1
	if base.B2i32(vT == 0)|base.B2i32(aS == 2) != 0 {
		goto fQ
	}
	eo = ad
fR:
	vW = m.G1
	if base.B2i32(vW == 0)|base.B2i32(aS == 3) != 0 {
		goto fS
	}
	fA = F
fT:
	vZ = m.G1
	if base.B2i32(vZ == 0)|base.B2i32(aS == 4) != 0 {
		goto fU
	}
Z:
	wa = m.G1
	if wa == 1 {
		o = 6
		goto b
	}
	goto em
fI:
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA - 20
	vB = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(vB)))
	vC = *(*int32)(unsafe.Add(a, uint32(cO)))
	vD = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	vE = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	vF = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	vG = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	ad = vC
	F = vG
	em = vD
	en = vE
	fz = vF
	goto fJ
s:
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = cS
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 + 4
	v6 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cP
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = cR
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 20
	goto Z
fK:
	vI = m.G2
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = vK - 4
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	aS = vN
	goto fL
fM:
	m.StepsLeft = b - 1
	vP = Fn7933(m, F)
	a = m.M
	b = m.StepsLeft
	vQ = m.G1
	if vQ == 1 {
		cP = ad
		cQ = F
		cR = fz
		cS = 0
		goto s
	}
	aT = vP
	goto fN
fO:
	m.StepsLeft = b - 1
	Fn8675(m, ad, aT, em, en, 2)
	a = m.M
	b = m.StepsLeft
	hk = 1
	vS = m.G1
	if vS == hk {
		cP = ad
		cQ = F
		cR = aT
		cS = hk
		goto s
	}
	goto fP
fQ:
	m.StepsLeft = b - 1
	vU = Fn3426(m, ad, 0, 10)
	a = m.M
	b = m.StepsLeft
	vV = m.G1
	if vV == 1 {
		cP = ad
		cQ = F
		cR = aT
		cS = 2
		goto s
	}
	eo = vU
	goto fR
fS:
	m.StepsLeft = b - 1
	vX = Fn7933(m, F)
	a = m.M
	b = m.StepsLeft
	vY = m.G1
	if vY == 1 {
		cP = eo
		cQ = F
		cR = aT
		cS = 3
		goto s
	}
	fA = vX
	goto fT
fU:
	hl = 1
	m.StepsLeft = b - 1
	Fn8675(m, eo, fA, em, en, hl)
	a = m.M
	b = m.StepsLeft
	v0 = m.G1
	if v0 == hl {
		cP = eo
		cQ = fA
		cR = aT
		cS = 4
		goto s
	}
	goto Z
en:
	hm = 0
	wc = m.G1
	if wc == 2 {
		goto fV
	}
	ae = k
	G = 16856332
	ep = 458
	eq = 1
	fB = hm
fW:
	wm = m.G1
	if wm == 2 {
		goto fX
	}
	aU = hm
fY:
	wt = m.G1
	hn = 0
	if base.B2i32(wt == hn)|base.B2i32(aU == hn) != 0 {
		goto fZ
	}
	aV = fB
f0:
	ww = m.G1
	if base.B2i32(ww == 0)|base.B2i32(aU == 1) != 0 {
		goto f1
	}
f2:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(aU == 2) != 0 {
		goto f3
	}
	er = ae
f4:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(aU == 3) != 0 {
		goto f5
	}
	fC = G
f6:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(aU == 4) != 0 {
		goto f7
	}
aa:
	wP = m.G1
	if wP == 1 {
		o = 7
		goto b
	}
	goto eo
fV:
	wd = m.G2
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = wf - 20
	wg = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(wg)))
	wh = *(*int32)(unsafe.Add(a, uint32(cU)))
	wi = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	wj = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	wk = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	wl = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ae = wh
	G = wl
	ep = wi
	eq = wj
	fB = wk
	goto fW
t:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = cY
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cV
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = cX
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 20
	goto aa
fX:
	wn = m.G2
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wp - 4
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	aU = ws
	goto fY
fZ:
	m.StepsLeft = b - 1
	wu = Fn7933(m, G)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		cV = ae
		cW = G
		cX = fB
		cY = 0
		goto t
	}
	aV = wu
	goto f0
f1:
	m.StepsLeft = b - 1
	Fn8675(m, ae, aV, ep, eq, 2)
	a = m.M
	b = m.StepsLeft
	ho = 1
	wx = m.G1
	if wx == ho {
		cV = ae
		cW = G
		cX = aV
		cY = ho
		goto t
	}
	goto f2
f3:
	m.StepsLeft = b - 1
	wz = Fn3426(m, ae, 0, 10)
	a = m.M
	b = m.StepsLeft
	wA = m.G1
	if wA == 1 {
		cV = ae
		cW = G
		cX = aV
		cY = 2
		goto t
	}
	er = wz
	goto f4
f5:
	m.StepsLeft = b - 1
	wC = Fn7933(m, G)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		cV = er
		cW = G
		cX = aV
		cY = 3
		goto t
	}
	fC = wC
	goto f6
f7:
	hp = 1
	m.StepsLeft = b - 1
	Fn8675(m, er, fC, ep, eq, hp)
	a = m.M
	b = m.StepsLeft
	wF = m.G1
	if wF == hp {
		cV = er
		cW = fC
		cX = aV
		cY = 4
		goto t
	}
	goto aa
ep:
	hq = 0
	wR = m.G1
	if wR == 2 {
		goto f8
	}
	af = k
	H = 16895253
	es = 459
	et = 1
	fD = hq
f9:
	w1 = m.G1
	if w1 == 2 {
		goto ga
	}
	aW = hq
gb:
	w8 = m.G1
	hr = 0
	if base.B2i32(w8 == hr)|base.B2i32(aW == hr) != 0 {
		goto gc
	}
	aX = fD
gd:
	xb = m.G1
	if base.B2i32(xb == 0)|base.B2i32(aW == 1) != 0 {
		goto ge
	}
gf:
	xd = m.G1
	if base.B2i32(xd == 0)|base.B2i32(aW == 2) != 0 {
		goto gg
	}
	eu = af
gh:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(aW == 3) != 0 {
		goto gi
	}
	fE = H
gj:
	xj = m.G1
	if base.B2i32(xj == 0)|base.B2i32(aW == 4) != 0 {
		goto gk
	}
ab:
	xu = m.G1
	if xu == 1 {
		o = 8
		goto b
	}
	goto eq
f8:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 20
	wV = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = *(*int32)(unsafe.Add(a, uint32(c0)))
	wX = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	w0 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	af = wW
	H = w0
	es = wX
	et = wY
	fD = wZ
	goto f9
u:
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = c4
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 4
	xq = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c1
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = c3
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 20
	goto ab
ga:
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 - 4
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	aW = w7
	goto gb
gc:
	m.StepsLeft = b - 1
	w9 = Fn7933(m, H)
	a = m.M
	b = m.StepsLeft
	xa = m.G1
	if xa == 1 {
		c1 = af
		c2 = H
		c3 = fD
		c4 = 0
		goto u
	}
	aX = w9
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn8675(m, af, aX, es, et, 2)
	a = m.M
	b = m.StepsLeft
	hs = 1
	xc = m.G1
	if xc == hs {
		c1 = af
		c2 = H
		c3 = aX
		c4 = hs
		goto u
	}
	goto gf
gg:
	m.StepsLeft = b - 1
	xe = Fn3426(m, af, 0, 10)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		c1 = af
		c2 = H
		c3 = aX
		c4 = 2
		goto u
	}
	eu = xe
	goto gh
gi:
	m.StepsLeft = b - 1
	xh = Fn7933(m, H)
	a = m.M
	b = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		c1 = eu
		c2 = H
		c3 = aX
		c4 = 3
		goto u
	}
	fE = xh
	goto gj
gk:
	ht = 1
	m.StepsLeft = b - 1
	Fn8675(m, eu, fE, es, et, ht)
	a = m.M
	b = m.StepsLeft
	xk = m.G1
	if xk == ht {
		c1 = eu
		c2 = fE
		c3 = aX
		c4 = 4
		goto u
	}
	goto ab
er:
	hu = 0
	xw = m.G1
	if xw == 2 {
		goto gl
	}
	ag = k
	I = 16841793
	ev = 460
	ew = 1
	fF = hu
gm:
	xG = m.G1
	if xG == 2 {
		goto gn
	}
	aY = hu
gp:
	xN = m.G1
	hv = 0
	if base.B2i32(xN == hv)|base.B2i32(aY == hv) != 0 {
		goto gq
	}
	aZ = fF
gr:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(aY == 1) != 0 {
		goto gs
	}
gt:
	xS = m.G1
	if base.B2i32(xS == 0)|base.B2i32(aY == 2) != 0 {
		goto gu
	}
	ex = ag
gv:
	xV = m.G1
	if base.B2i32(xV == 0)|base.B2i32(aY == 3) != 0 {
		goto gw
	}
	fG = I
gx:
	xY = m.G1
	if base.B2i32(xY == 0)|base.B2i32(aY == 4) != 0 {
		goto gy
	}
ac:
	x9 = m.G1
	if x9 == 1 {
		o = 9
		goto b
	}
	goto S
gl:
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz - 20
	xA = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(xA)))
	xB = *(*int32)(unsafe.Add(a, uint32(c6)))
	xC = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	xD = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	xE = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	xF = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	ag = xB
	I = xF
	ev = xC
	ew = xD
	fF = xE
	goto gm
v:
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = da
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 + 4
	x5 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(db))) = c7
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = ew
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = c9
	x6 = m.G2
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(x6))) = x8 + 20
	goto ac
gn:
	xH = m.G2
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = xJ - 4
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	aY = xM
	goto gp
gq:
	m.StepsLeft = b - 1
	xO = Fn7933(m, I)
	a = m.M
	b = m.StepsLeft
	xP = m.G1
	if xP == 1 {
		c7 = ag
		c8 = I
		c9 = fF
		da = 0
		goto v
	}
	aZ = xO
	goto gr
gs:
	m.StepsLeft = b - 1
	Fn8675(m, ag, aZ, ev, ew, 2)
	a = m.M
	b = m.StepsLeft
	hw = 1
	xR = m.G1
	if xR == hw {
		c7 = ag
		c8 = I
		c9 = aZ
		da = hw
		goto v
	}
	goto gt
gu:
	m.StepsLeft = b - 1
	xT = Fn3426(m, ag, 0, 10)
	a = m.M
	b = m.StepsLeft
	xU = m.G1
	if xU == 1 {
		c7 = ag
		c8 = I
		c9 = aZ
		da = 2
		goto v
	}
	ex = xT
	goto gv
gw:
	m.StepsLeft = b - 1
	xW = Fn7933(m, I)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		c7 = ex
		c8 = I
		c9 = aZ
		da = 3
		goto v
	}
	fG = xW
	goto gx
gy:
	hx = 1
	m.StepsLeft = b - 1
	Fn8675(m, ex, fG, ev, ew, hx)
	a = m.M
	b = m.StepsLeft
	xZ = m.G1
	if xZ == hx {
		c7 = ex
		c8 = fG
		c9 = aZ
		da = 4
		goto v
	}
	goto ac
be:
	ym = m.G1
	if ym == 2 {
		goto gz
	}
	dc = c
gA:
	yt = m.G1
	if yt == 2 {
		goto gB
	}
	ey = 0
gC:
	yA = m.G1
	if yA == 0 {
		goto gD
	}
gE:
	yE = m.G1
	hB = 0
	if base.B2i32(yE == hB)|base.B2i32(ey == hB) != 0 {
		goto gF
	}
gG:
	zj = m.G1
	if base.B2i32(zj == 0)|base.B2i32(ey == 1) != 0 {
		goto gH
	}
gI:
	zY = m.G1
	if base.B2i32(zY == 0)|base.B2i32(ey == 2) != 0 {
		goto gJ
	}
ad:
	AN = m.G1
	if AN == 1 {
		e = aF
		f = c
		g = cd
		h = 22
		goto a
	}
	goto bf
gz:
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp - 4
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	dc = ys
	goto gA
A:
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = fO
	AF = m.G2
	AG = m.G2
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	hR = 4
	*(*int32)(unsafe.Add(a, uint32(AF))) = AH + hR
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = dc
	AK = m.G2
	AL = m.G2
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	*(*int32)(unsafe.Add(a, uint32(AK))) = AM + hR
	goto ad
gB:
	yu = m.G2
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yu))) = yw - 4
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	ey = yz
	goto gC
gD:
	yB = 1
	yC = m.G0
	hz = 16
	fH = yC - hz
	m.G0 = fH
	hA = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = hA
	yD = *(*int32)(unsafe.Add(a, uint32(hA+28)))
	*(*uint8)(unsafe.Add(a, uint32(yD+260))) = uint8(yB)
	m.G0 = fH + hz
	goto gE
gF:
	hC = 2
	hD = 0
	yF = m.G1
	if yF == hC {
		goto gK
	}
	ah = dc
	J = 16833225
	ez = 500
	eA = hC
	fI = hD
gL:
	yP = m.G1
	if yP == 2 {
		goto gM
	}
	a0 = hD
gN:
	yW = m.G1
	hE = 0
	if base.B2i32(yW == hE)|base.B2i32(a0 == hE) != 0 {
		goto gO
	}
	a1 = fI
gP:
	yZ = m.G1
	if base.B2i32(yZ == 0)|base.B2i32(a0 == 1) != 0 {
		goto gQ
	}
gR:
	y1 = m.G1
	if base.B2i32(y1 == 0)|base.B2i32(a0 == 2) != 0 {
		goto gS
	}
	eB = ah
gT:
	y4 = m.G1
	if base.B2i32(y4 == 0)|base.B2i32(a0 == 3) != 0 {
		goto gU
	}
	fJ = J
gV:
	y7 = m.G1
	if base.B2i32(y7 == 0)|base.B2i32(a0 == 4) != 0 {
		goto gW
	}
ae:
	zi = m.G1
	if zi == 1 {
		fO = 0
		goto A
	}
	goto gG
gK:
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI - 20
	yJ = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yK = *(*int32)(unsafe.Add(a, uint32(dd)))
	yL = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	yM = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	yN = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	yO = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	ah = yK
	J = yO
	ez = yL
	eA = yM
	fI = yN
	goto gL
w:
	y9 = m.G2
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	*(*int32)(unsafe.Add(a, uint32(za))) = dh
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd + 4
	ze = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(di))) = de
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(di)+16)) = dg
	zf = m.G2
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = zh + 20
	goto ae
gM:
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS - 4
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	a0 = yV
	goto gN
gO:
	m.StepsLeft = b - 1
	yX = Fn7933(m, J)
	a = m.M
	b = m.StepsLeft
	yY = m.G1
	if yY == 1 {
		de = ah
		df = J
		dg = fI
		dh = 0
		goto w
	}
	a1 = yX
	goto gP
gQ:
	m.StepsLeft = b - 1
	Fn8675(m, ah, a1, ez, eA, 2)
	a = m.M
	b = m.StepsLeft
	hF = 1
	y0 = m.G1
	if y0 == hF {
		de = ah
		df = J
		dg = a1
		dh = hF
		goto w
	}
	goto gR
gS:
	m.StepsLeft = b - 1
	y2 = Fn3426(m, ah, 0, 10)
	a = m.M
	b = m.StepsLeft
	y3 = m.G1
	if y3 == 1 {
		de = ah
		df = J
		dg = a1
		dh = 2
		goto w
	}
	eB = y2
	goto gT
gU:
	m.StepsLeft = b - 1
	y5 = Fn7933(m, J)
	a = m.M
	b = m.StepsLeft
	y6 = m.G1
	if y6 == 1 {
		de = eB
		df = J
		dg = a1
		dh = 3
		goto w
	}
	fJ = y5
	goto gV
gW:
	hG = 1
	m.StepsLeft = b - 1
	Fn8675(m, eB, fJ, ez, eA, hG)
	a = m.M
	b = m.StepsLeft
	y8 = m.G1
	if y8 == hG {
		de = eB
		df = fJ
		dg = a1
		dh = 4
		goto w
	}
	goto ae
gH:
	hH = 0
	zk = m.G1
	if zk == 2 {
		goto gX
	}
	ai = dc
	K = 16849547
	eC = 501
	eD = 4
	fK = hH
gY:
	zu = m.G1
	if zu == 2 {
		goto gZ
	}
	a2 = hH
g0:
	zB = m.G1
	hI = 0
	if base.B2i32(zB == hI)|base.B2i32(a2 == hI) != 0 {
		goto g1
	}
	a3 = fK
g2:
	zE = m.G1
	if base.B2i32(zE == 0)|base.B2i32(a2 == 1) != 0 {
		goto g3
	}
g4:
	zG = m.G1
	if base.B2i32(zG == 0)|base.B2i32(a2 == 2) != 0 {
		goto g5
	}
	eE = ai
g6:
	zJ = m.G1
	if base.B2i32(zJ == 0)|base.B2i32(a2 == 3) != 0 {
		goto g7
	}
	fL = K
g8:
	zM = m.G1
	if base.B2i32(zM == 0)|base.B2i32(a2 == 4) != 0 {
		goto g9
	}
af:
	hL = 1
	zX = m.G1
	if zX == hL {
		fO = hL
		goto A
	}
	goto gI
gX:
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn - 20
	zo = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(zo)))
	zp = *(*int32)(unsafe.Add(a, uint32(dj)))
	zq = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	zr = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	zs = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	zt = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	ai = zp
	K = zt
	eC = zq
	eD = zr
	fK = zs
	goto gY
x:
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zP))) = dn
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 4
	zT = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dk
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(do)+16)) = dm
	zU = m.G2
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = zW + 20
	goto af
gZ:
	zv = m.G2
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zv))) = zx - 4
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	a2 = zA
	goto g0
g1:
	m.StepsLeft = b - 1
	zC = Fn7933(m, K)
	a = m.M
	b = m.StepsLeft
	zD = m.G1
	if zD == 1 {
		dk = ai
		dl = K
		dm = fK
		dn = 0
		goto x
	}
	a3 = zC
	goto g2
g3:
	m.StepsLeft = b - 1
	Fn8675(m, ai, a3, eC, eD, 2)
	a = m.M
	b = m.StepsLeft
	hJ = 1
	zF = m.G1
	if zF == hJ {
		dk = ai
		dl = K
		dm = a3
		dn = hJ
		goto x
	}
	goto g4
g5:
	m.StepsLeft = b - 1
	zH = Fn3426(m, ai, 0, 10)
	a = m.M
	b = m.StepsLeft
	zI = m.G1
	if zI == 1 {
		dk = ai
		dl = K
		dm = a3
		dn = 2
		goto x
	}
	eE = zH
	goto g6
g7:
	m.StepsLeft = b - 1
	zK = Fn7933(m, K)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == 1 {
		dk = eE
		dl = K
		dm = a3
		dn = 3
		goto x
	}
	fL = zK
	goto g8
g9:
	hK = 1
	m.StepsLeft = b - 1
	Fn8675(m, eE, fL, eC, eD, hK)
	a = m.M
	b = m.StepsLeft
	zN = m.G1
	if zN == hK {
		dk = eE
		dl = fL
		dm = a3
		dn = 4
		goto x
	}
	goto af
gJ:
	hM = 2
	hN = 0
	zZ = m.G1
	if zZ == hM {
		goto ha
	}
	aj = dc
	L = 16808862
	eF = 502
	eG = hM
	fM = hN
hb:
	z9 = m.G1
	if z9 == 2 {
		goto hc
	}
	a4 = hN
hd:
	Ag = m.G1
	hO = 0
	if base.B2i32(Ag == hO)|base.B2i32(a4 == hO) != 0 {
		goto he
	}
	a5 = fM
hf:
	Aj = m.G1
	if base.B2i32(Aj == 0)|base.B2i32(a4 == 1) != 0 {
		goto hg
	}
hh:
	Al = m.G1
	if base.B2i32(Al == 0)|base.B2i32(a4 == 2) != 0 {
		goto hi
	}
	eH = aj
hj:
	Ao = m.G1
	if base.B2i32(Ao == 0)|base.B2i32(a4 == 3) != 0 {
		goto hk
	}
	fN = L
hl:
	Ar = m.G1
	if base.B2i32(Ar == 0)|base.B2i32(a4 == 4) != 0 {
		goto hm
	}
B:
	AC = m.G1
	if AC == 1 {
		fO = 2
		goto A
	}
	goto ad
ha:
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 - 20
	z3 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(z3)))
	z4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	z5 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	z6 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	z7 = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	z8 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	aj = z4
	L = z8
	eF = z5
	eG = z6
	fM = z7
	goto hb
y:
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = dt
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + 4
	Ay = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dq
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(du)+16)) = ds
	Az = m.G2
	AA = m.G2
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AB + 20
	goto B
hc:
	Aa = m.G2
	Ab = m.G2
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = Ac - 4
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	a4 = Af
	goto hd
he:
	m.StepsLeft = b - 1
	Ah = Fn7933(m, L)
	a = m.M
	b = m.StepsLeft
	Ai = m.G1
	if Ai == 1 {
		dq = aj
		dr = L
		ds = fM
		dt = 0
		goto y
	}
	a5 = Ah
	goto hf
hg:
	m.StepsLeft = b - 1
	Fn8675(m, aj, a5, eF, eG, 2)
	a = m.M
	b = m.StepsLeft
	hP = 1
	Ak = m.G1
	if Ak == hP {
		dq = aj
		dr = L
		ds = a5
		dt = hP
		goto y
	}
	goto hh
hi:
	m.StepsLeft = b - 1
	Am = Fn3426(m, aj, 0, 10)
	a = m.M
	b = m.StepsLeft
	An = m.G1
	if An == 1 {
		dq = aj
		dr = L
		ds = a5
		dt = 2
		goto y
	}
	eH = Am
	goto hj
hk:
	m.StepsLeft = b - 1
	Ap = Fn7933(m, L)
	a = m.M
	b = m.StepsLeft
	Aq = m.G1
	if Aq == 1 {
		dq = eH
		dr = L
		ds = a5
		dt = 3
		goto y
	}
	fN = Ap
	goto hl
hm:
	hQ = 1
	m.StepsLeft = b - 1
	Fn8675(m, eH, fN, eF, eG, hQ)
	a = m.M
	b = m.StepsLeft
	As = m.G1
	if As == hQ {
		dq = eH
		dr = fN
		ds = a5
		dt = 4
		goto y
	}
	goto B
	goto B
}
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, eC, eD, eE, eF, eG, B, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, C, c, y, P, cj, ck, cl, aq, ar, a5, eR, eS, eT, eU, eV int32
	var eW, eX, h, eY, eZ, cm, a6, f, e0, a7, e1, e2, cn, a8, co, e3 int32
	var a9, as, cp, cq, at, au, ba, e4, cr, bb, e5, e6, e7, e8, e9, cs int32
	var fa, fb, X, ct, fc, fd, fe, ff, fg, fh, fi, bc, fj, cu, av, cv int32
	var fk, aw, fl, cw, fm, fn, bd, fo, ac, cx, fp, fq, be, fr, fs, cy int32
	var ft, cz, fu, cA, cB, cC, fv, fw, fx, fy, fz, fA, cD, fB, fC, fD int32
	var bf, fE, bg, fF, cE, cF, cG, bh, cH, bi, bj, fG, bk, bl, bm, bn int32
	var fH, fI, cI, cJ, ax, Q, R, bo, fJ, cK, fK, bp, bq, ad, cL, cM int32
	var cN, cO, cP, cQ, ay, br, bs, bt, bu, bv, bw, fL, cR, fM, fN, d int32
	var cS, Y, S, v, Z, i, fO, az, fP, aA, fQ, bx, cT, fR, cU, cV int32
	var cW, by, aB, bz, fS, cX, fT, fU, fV, fW, fX, fY, fZ, H, f0, f1 int32
	var f2, f3, f4, f5, f6, cY, f7, cZ, f8, f9, ga, c0, gb, gc, c1, c2 int32
	var gd, ge, gf, gg, gh, gi, c3, gj, gk, gl, gm, gn, c4, gp, ae, gq int32
	var af, gr, aC, gs, gt, gu, gv, c5, c6, gw, gx, c7, bA, aD, gy, c8 int32
	var T, U, gz, aE, gA, aF, gB, bB, gC, gD, gE, gF, gG, c9, gH, gI int32
	var aG, da, gJ, gK, gL, gM, gN, gO, gP, db, gQ, dc, V, dd, gR, gS int32
	var gT, de, gU, gV, bC, gW, df, gX, gY, gZ, g0, g1, g2, g3, dg, g4 int32
	var g5, g6, dh, g7, di, bD, g8, dj, bE, dk, dl, bF, aH, aI, g9, ha int32
	var hb, bG, hc, dm, dn, do, dp, dq, hd, dr, ds, dt, du, I, e, J int32
	var K, g, he, dv, hf, hg, hh, hi, hj, dw, hk, hl, w, dx, hm, hn int32
	var ho, hp, hq, hr, hs, aa, ht, ag, hu, bH, ah, hv, dy, bI, hw, dz int32
	var hx, hy, hz, dA, hA, W, hB, hC, hD, dB, hE, ai, hF, hG, hH, bJ int32
	var hI, hJ, aJ, hK, hL, hM, bK, bL, hN, hO, bM, hP, hQ, hR, aj, ak int32
	var al, hS, hT, hU, hV, hW, hX, dC, hY, hZ, h0, dD, h1, x, h2, h3 int32
	var h4, aK, E, h5, aL, dE, aM, aN, h6, dF, h7, h8, h9, ia, ib, dG int32
	var ic, id, aO, dH, ie, bN, ig, ih, ii, ij, ik, il, im, in, dI, io int32
	var ip, bO, iq, dJ, ir, is, bP, it, iu, iv, iw, ix, iy, dK, iz, iA int32
	var iB, dL, iC, z, iD, iE, aP, iF, dM, aQ, dN, bQ, aR, bR, iG, dO int32
	var iH, iI, iJ, iK, iL, dP, iM, iN, aS, dQ, iO, bS, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, dR, iX, iY, bT, iZ, dS, i0, i1, bU, i2, i3, i4 int32
	var i5, i6, i7, dT, i8, i9, ja, dU, jb, dV, bV, bW, j, jc, bX, jd int32
	var je, am, an, jf, dW, jg, aT, jh, ji, jj, jk, jl, aU, jm, jn, jo int32
	var jp, F, dX, dY, bY, jq, jr, js, jt, ju, jv, jw, bZ, jx, jy, dZ int32
	var d0, aV, b0, jz, d1, b1, jA, d2, jB, jC, b2, jD, d3, jE, jF, jG int32
	var jH, d4, aW, b3, b4, jI, jJ, d5, jK, b5, jL, jM, d6, d7, d8, d9 int32
	var jN, jO, jP, jQ, jR, jS, aX, jT, jU, jV, ea, jW, eb, jX, jY, ec int32
	var b6, G, jZ, ed, j0, j1, ee, j2, ef, eg, aY, j3, aZ, j4, j5, j6 int32
	var j7, j8, a0, j9, ka, kb, kc, a1, b7, b8, eh, kd, ke, kf, kg, kh int32
	var ki, kj, ei, kk, kl, km, b9, ca, kn, ej, ko, kp, ek, kq, kr, ks int32
	var kt, ku, kv, kw, a2, kx, ky, kz, el, kA, ao, kB, kC, kD, kE, em int32
	var kF, kG, en, ab, A, L, N, kH, kI, kJ, a3, kK, kL, ap, kM, eo int32
	var kN, kO, kP, cb, kQ, ep, kR, a4, kS, eq, kT, kU, er, kV, kW, cc int32
	var es, kX, et, eu, ev, ew, cd, ce, cf, kY, ex, ey, ez, cg, ch, kZ int32
	var eA, k0, k1, ci, eB, k2, k3, k4, k, l, n, o, p, q, r, s int32
	var t, u, k5, k6, k7, k8, k9, la, D, lb, lc, ld int32
	O = 0
	eC = m.G1
	if eC == 2 {
		goto z
	}
	C = l0
	c = l1
	y = l2
	P = l3
	cj = O
	ck = O
	cl = O
	aq = O
	ar = O
	a5 = O
A:
	eR = m.G1
	if eR == 2 {
		goto B
	}
	h = O
C:
	eY = m.G1
	if eY == 0 {
		goto D
	}
	a6 = cj
	f = cl
E:
	e0 = m.G1
	if e0 == 0 {
		goto F
	}
	at = a6
	au = ck
	ba = a5
G:
	e4 = m.G1
	cr = 0
	if base.B2i32(e4 == cr)|base.B2i32(h == cr) != 0 {
		goto H
	}
	bg = ba
I:
	fF = m.G1
	if fF != 0 {
		goto J
	}
	cE = y - 1
	if cE != 0 {
		bk = y
		bl = cE
		bm = au
		bn = bg
		goto h
	}
	cF = 0
	cG = 2
K:
	bh = cF
	cH = au
	bi = bg
	bj = cG
L:
	fG = m.G1
	if fG == 0 {
		goto M
	}
	bk = bj
	bl = bh
	bm = cH
	bn = bi
h:
	fH = m.G1
	if fH == 0 {
		goto N
	}
	cI = bk
	cJ = bm
O:
	ax = cI
	Q = bl
	R = cJ
	bo = bn
P:
	fJ = m.G1
	if fJ == 0 {
		goto Q
	}
	cM = ax
	cN = P
	cO = R
	cP = aq
	cQ = ar
R:
	ay = cM
	br = cN
	bs = Q
	bt = cO
	bu = cP
	bv = cQ
	bw = bo
S:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
U:
	fN = m.G1
	if fN == 0 {
		goto V
	}
	d = ay
	cS = br
	Y = bs
	S = bt
	v = bu
	Z = bv
	i = bw
W:
	fO = m.G1
	if fO != 0 {
		goto X
	}
	az = base.B2i32(Y == 0)
Y:
	fP = m.G1
	if fP == 0 {
		goto Z
	}
	aA = az
aa:
	fQ = m.G1
	if fQ == 0 {
		goto ab
	}
	aB = aA
	bz = Y
ac:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(h == 2) != 0 {
		goto ad
	}
	ae = bz
ae:
	gq = m.G1
	if gq != 0 {
		goto af
	}
	af = base.B2i32(ae != 2)
ag:
	gr = m.G1
	if gr == 0 {
		goto ah
	}
	aC = aB
ai:
	gs = m.G1
	if gs|aC != 0 {
		goto aj
	}
	c6 = d >> 1
ak:
	gw = m.G1
	if gw == 0 {
		goto al
	}
	c7 = ae
am:
	bA = c6
	aD = c7
an:
	gy = m.G1
	if gy == 0 {
		goto ao
	}
	c8 = bA
	T = aD
	U = af
ap:
	gz = m.G1
	if gz != 0 {
		goto aq
	}
	aE = base.B2i32(d == 2)
ar:
	gA = m.G1
	if gA == 0 {
		goto as
	}
	aF = aE
at:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(h == 4) != 0 {
		goto au
	}
	di = aF
av:
	bD = di
aw:
	g8 = m.G1
	if g8 == 0 {
		goto ax
	}
	aH = d
	aI = Z
ay:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(h == 5) != 0 {
		goto az
	}
	bG = bD
aA:
	hc = m.G1
	if hc == 0 {
		I = aH
		e = bG
		J = T
		K = U
		g = aI
		goto b
	}
	dm = aH
	dn = bG
	do = T
	dp = U
	dq = aI
aB:
	hd = m.G1
	if hd == 0 {
		goto aC
	}
	ds = dm
	dt = dn
	du = dq
aD:
	I = ds
	e = dt
	J = do
	K = dp
	g = du
b:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(h == 6) != 0 {
		goto aE
	}
	x = J
aF:
	h2 = m.G1
	if h2 == 0 {
		goto aG
	}
	aK = C
	E = K
aH:
	h5 = m.G1
	if h5 == 0 {
		goto aI
	}
	aM = aK
	aN = I
aJ:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(h == 7) != 0 {
		goto aK
	}
	z = v
aL:
	iD = m.G1
	if iD == 0 {
		goto aM
	}
	aP = E
aN:
	iF = m.G1
	if iF == 0 {
		goto aO
	}
	bQ = aM
	aR = aN
	bR = aP
aP:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(h == 8) != 0 {
		goto aQ
	}
	dV = bR
aR:
	bV = bQ
	bW = aR
	j = dV
i:
	jc = m.G1
	if jc == 0 {
		goto aS
	}
	am = bV
	an = bW
aT:
	jf = m.G1
	if am != 0 {
		goto aU
	}
	dW = 1
aV:
	if dW != 0 {
		goto aW
	}
	b6 = am
	G = an
aX:
	jZ = m.G1
	if jZ == 0 {
		goto aY
	}
	aY = b6
aZ:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(h == 10) != 0 {
		goto a0
	}
	ao = G
a1:
	kB = m.G1
	if kB == 0 {
		goto a2
	}
a3:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(h == 11) != 0 {
		goto a4
	}
	em = aY
a5:
	kF = m.G1
	if kF == 0 {
		goto a6
	}
	en = ao
a7:
	ab = em
	A = en
	L = j
	N = z
c:
	kH = m.G1
	if kH == 0 {
		goto a8
	}
	a3 = ab
a9:
	kK = m.G1
	if kK == 0 {
		goto ba
	}
	ap = a3
bb:
	kM = m.G1
	if ap != 0 {
		goto bc
	}
	eo = 1
bd:
	if eo != 0 {
		goto be
	}
	ep = ap
bf:
	kR = m.G1
	if kR != 0 {
		goto bg
	}
	a4 = f + 8
bh:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(h == 13) != 0 {
		goto bi
	}
	er = a4
bj:
	kV = m.G1
	if kV == 0 {
		goto bk
	}
	eu = er
	ev = A
	ew = e
bl:
	cd = eu
	ce = ev
	cf = ew
j:
	kY = m.G1
	if kY == 0 {
		goto bm
	}
	ex = cd
	ey = ce
	ez = cf
	cg = L
	ch = N
bn:
	kZ = m.G1
	if kZ == 0 {
		goto bo
	}
	ci = ex
	eB = c
bp:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(h == 14) != 0 {
		goto bq
	}
br:
	k4 = m.G1
	if k4 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 40
	eG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	eI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(B)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(B)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(B)+32))
	eP = *(*int32)(unsafe.Add(a, uint32(B)+36))
	eQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = eH
	c = eQ
	y = eI
	P = eJ
	cj = eK
	ck = eL
	cl = eM
	aq = eN
	ar = eO
	a5 = eP
	goto A
a:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = u
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = t
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 40
	m.StepsLeft = b
	return 0
B:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	h = eX
	goto C
D:
	eZ = m.G0
	cm = eZ - 16
	m.G0 = cm
	a6 = base.B2i32(y <= 0)
	f = cm
	goto E
F:
	if a6 == 0 {
		goto bt
	}
	as = 0
	cp = base.B2i32(y < as)
	if y < as {
		ay = y
		br = P
		bs = as
		bt = cp
		bu = aq
		bv = ar
		bw = a5
		goto S
	}
	cq = 2
	bh = as
	cH = cp
	bi = cq
	bj = cq
	goto L
bu:
	at = e1
	au = a9
	ba = a7
	goto G
bt:
	a7 = 2
	e1 = *(*int32)(unsafe.Add(a, uint32(y<<(uint(a7)%32)+P-4)))
	e2 = m.G0
	cn = 16
	a8 = e2 - cn
	m.G0 = a8
	co = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = co
	e3 = *(*int32)(unsafe.Add(a, uint32(co+8)))
	m.StepsLeft = b - 1
	a9 = Fn8580(m, e3)
	a = m.M
	b = m.StepsLeft
	m.G0 = a8 + cn
	if a9 != 0 {
		goto bu
	}
	bk = y
	bl = y
	bm = a9
	bn = a7
	goto h
H:
	bb = 0
	e5 = m.G1
	if e5 == 2 {
		goto bv
	}
	X = at
	ct = bb
bw:
	fc = m.G1
	if fc == 2 {
		goto bx
	}
	bc = bb
by:
	fj = m.G1
	if fj == 0 {
		goto bz
	}
	av = ct
	cv = bb
bA:
	fk = m.G1
	if fk == 0 {
		goto bB
	}
	aw = av
bC:
	fl = m.G1
	cw = 0
	if base.B2i32(fl == cw)|base.B2i32(bc == cw) != 0 {
		goto bD
	}
	bd = X
bE:
	fo = m.G1
	if fo == 0 {
		goto bF
	}
	ac = bd
	cx = aw
bG:
	fp = m.G1
	if fp == 0 {
		goto bH
	}
	be = cx
bI:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bc == 1) != 0 {
		goto bJ
	}
	cz = ac
bK:
	fu = m.G1
	if fu == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fE = m.G1
	if fE == 1 {
		k = C
		l = c
		n = y
		o = P
		p = at
		q = au
		r = aq
		s = ar
		t = ba
		u = 0
		goto a
	}
	bg = bf
	goto I
bv:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(cs)))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	X = fa
	ct = fb
	goto bw
k:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cC
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cA
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cB
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 8
	bf = 0
	goto e
bx:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bc = fi
	goto by
bz:
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	av = cu
	cv = cu & 32768
	goto bA
bB:
	if cv != 0 {
		ac = X
		cx = av
		goto bG
	}
	aw = int32(uint32(av)>>16) & 15
	goto bC
bD:
	m.StepsLeft = b - 1
	fm = Fn4738(m, X, aw)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		cA = X
		cB = aw
		cC = 0
		goto k
	}
	bd = fm
	goto bE
bF:
	bf = bd
	goto e
bH:
	fq = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	be = fq
	goto bI
bJ:
	m.StepsLeft = b - 1
	fs = Fn4738(m, ac, be)
	a = m.M
	b = m.StepsLeft
	cy = 1
	ft = m.G1
	if ft == cy {
		cA = ac
		cB = be
		cC = cy
		goto k
	}
	cz = fs
	goto bK
bL:
	bf = cz
	goto e
J:
	cF = at
	cG = y
	goto K
M:
	ax = bj
	Q = bh
	R = 0
	bo = bi
	goto P
N:
	fI = *(*int32)(unsafe.Add(a, uint32(P)))
	cI = fI
	cJ = 1
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	if uint32(Q) <= uint32(R) {
		goto bM
	}
	cK = R << 2
	fK = *(*int32)(unsafe.Add(a, uint32(cK+P)))
	bp = cK
	bq = fK
	ad = R + 1
bN:
	cL = base.B2i32(Q == ad)
	if Q == ad {
		d = ax
		cS = cL
		Y = Q
		S = bp
		v = bq
		Z = ad
		i = bo
		goto W
	}
	cM = Q
	cN = cL
	cO = bp
	cP = bq
	cQ = ad
	goto R
bM:
	bp = R
	bq = 2
	ad = R
	goto bN
T:
	m.StepsLeft = b - 1
	Fn8594(m, ay, 0, 2)
	a = m.M
	b = m.StepsLeft
	cR = 1
	fM = m.G1
	if fM == cR {
		k = C
		l = c
		n = ay
		o = br
		p = bs
		q = bt
		r = bu
		s = bv
		t = bw
		u = cR
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	az = cS
	goto Y
Z:
	if az != 0 {
		dm = d
		dn = az
		do = Y
		dp = S
		dq = Z
		goto aB
	}
	aA = base.B2i32(Y == 2)
	goto aa
ab:
	if aA != 0 {
		c8 = aA
		T = Y
		U = S
		goto ap
	}
	bx = -1
	cT = base.B2i32(d != 2)
	if cT == 0 {
		goto bO
	}
	fR = base.B2i32(d == 0)
	if d == 0 {
		by = fR
		goto f
	}
	cU = d & 3
	if cU != 0 {
		by = cU
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = base.B2i32(cV&31 != 5)
	if cV&31 != 5 {
		by = cW
		goto f
	}
	I = d
	e = bx
	J = cW
	K = S
	g = 1
	goto b
bO:
	I = d
	e = bx
	J = cT
	K = S
	g = 0
	goto b
f:
	aB = bx
	bz = by
	goto ac
ad:
	cX = 0
	fT = m.G1
	if fT == 2 {
		goto bP
	}
	H = d
bQ:
	f0 = m.G1
	if f0 == 2 {
		goto bR
	}
	cY = cX
bS:
	f7 = m.G1
	if f7 != 0 {
		goto bT
	}
	cZ = base.B2i32(H == 0)
bU:
	f8 = m.G1
	if f8 == 0 {
		goto bV
	}
bW:
	ga = m.G1
	c0 = 0
	if base.B2i32(ga == c0)|base.B2i32(cY == c0) != 0 {
		goto bX
	}
	c1 = H
bY:
	c2 = c1
bZ:
	gd = m.G1
	if gd == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gp = m.G1
	if gp == 1 {
		k = C
		l = c
		n = d
		o = aB
		p = bz
		q = S
		r = v
		s = Z
		t = i
		u = 2
		goto a
	}
	ae = c4
	goto ae
bP:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	H = fZ
	goto bQ
b1:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + c3
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = H
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + c3
	c4 = 0
	goto l
bR:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cY = f6
	goto bS
bT:
	cZ = cX
	goto bU
bV:
	if cZ != 0 {
		goto m
	}
	if H&3 != 0 {
		goto m
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if f9&31 == 5 {
		c2 = H
		goto bZ
	}
m:
	goto bW
bX:
	m.StepsLeft = b - 1
	gb = Fn6089(m, H, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto b1
	}
	c1 = gb
	goto bY
b0:
	c4 = c2
	goto l
af:
	af = S
	goto ag
ah:
	if af != 0 {
		bA = aB
		aD = ae
		goto an
	}
	aC = base.B2i32(d&1 == 0)
	goto ai
aj:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(h == 3) != 0 {
		goto b2
	}
	c5 = aC
b3:
	c6 = c5
	goto ak
b2:
	m.StepsLeft = b - 1
	gu = Fn5894(m, d)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		k = C
		l = c
		n = d
		o = aC
		p = ae
		q = af
		r = v
		s = Z
		t = i
		u = 3
		goto a
	}
	c5 = gu
	goto b3
al:
	gx = *(*int32)(unsafe.Add(a, _consts[5]))
	c7 = gx
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	I = d
	e = bA
	J = aD
	K = af
	g = 1
	goto b
aq:
	aE = c8
	goto ar
as:
	if aE != 0 {
		bD = aE
		goto aw
	}
	aF = f + 12
	goto at
au:
	bB = 0
	gC = m.G1
	if gC == 2 {
		goto b4
	}
	aG = aF
	da = bB
b5:
	gJ = m.G1
	if gJ == 2 {
		goto b6
	}
	db = bB
b7:
	gQ = m.G1
	if gQ == 0 {
		goto b8
	}
	V = da
	dd = bB
b9:
	gR = m.G1
	if gR == 0 {
		goto ca
	}
cb:
	gT = m.G1
	de = 0
	if base.B2i32(gT == de)|base.B2i32(db == de) != 0 {
		goto cc
	}
	bC = V
cd:
	gW = m.G1
	if gW == 0 {
		goto ce
	}
cf:
	df = bC
cg:
	gX = m.G1
	if gX == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g7 = m.G1
	if g7 == 1 {
		k = C
		l = c
		n = d
		o = aF
		p = T
		q = U
		r = v
		s = Z
		t = i
		u = 4
		goto a
	}
	di = dh
	goto av
b4:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 8
	gG = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(c9)))
	gI = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aG = gH
	da = gI
	goto b5
ci:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aG
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = V
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 8
	dh = 0
	goto n
b6:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	db = gP
	goto b7
b8:
	dc = *(*int32)(unsafe.Add(a, uint32(aG)))
	V = dc
	dd = base.B2i32(dc == 0)
	goto b9
ca:
	if dd != 0 {
		goto o
	}
	if V&3 != 0 {
		goto o
	}
	gS = *(*int32)(unsafe.Add(a, uint32(V)))
	if gS&31 == 5 {
		df = V
		goto cg
	}
o:
	goto cb
cc:
	m.StepsLeft = b - 1
	gU = Fn6087(m, V, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto ci
	}
	bC = gU
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC
	goto cf
ch:
	dh = df
	goto n
ax:
	dj = 2
	bE = base.B2i32(d != dj)
	dk = base.B2i32(v != dj)
	if dk == 0 {
		goto cj
	}
	dl = 0
	bF = base.B2i32(v&1 == dl)
	if bF == dl {
		goto ck
	}
	aH = bF
	aI = bE
	goto ay
cj:
	I = dk
	e = -1
	J = T
	K = U
	g = bE
	goto b
ck:
	I = bF
	e = v >> 1
	J = T
	K = U
	g = bE
	goto b
az:
	m.StepsLeft = b - 1
	ha = Fn5894(m, v)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		k = C
		l = c
		n = aH
		o = bD
		p = T
		q = U
		r = v
		s = aI
		t = i
		u = 5
		goto a
	}
	bG = ha
	goto aA
aC:
	dr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dr
	ds = dr
	dt = -1
	du = 1
	goto aD
aE:
	dv = 0
	hf = m.G1
	if hf == 2 {
		goto cl
	}
	w = C
	dx = dv
cm:
	hm = m.G1
	if hm == 2 {
		goto cn
	}
	aa = dv
co:
	ht = m.G1
	if ht != 0 {
		goto cp
	}
	ag = base.B2i32(w == 0)
cq:
	hu = m.G1
	if hu == 0 {
		goto cr
	}
	ah = ag
cs:
	hv = m.G1
	if ah != 0 {
		goto ct
	}
	dy = 1
cu:
	bI = 0
	hw = m.G1
	if base.B2i32(hw == bI)|base.B2i32(aa == bI) != 0 {
		goto cv
	}
	dz = bI
cw:
	if dz != 0 {
		goto cx
	}
cy:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(aa == 1) != 0 {
		goto cz
	}
	W = ah
cA:
	hB = m.G1
	if hB == 0 {
		goto cB
	}
	ai = W
g:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(aa == 2) != 0 {
		goto cC
	}
cD:
	hH = m.G1
	if hH == 0 {
		goto cE
	}
	bJ = ai
cF:
	hI = m.G1
	if hI == 0 {
		goto cG
	}
	aJ = w
cH:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(aa == 3) != 0 {
		goto cI
	}
cJ:
	hM = m.G1
	if hM == 0 {
		goto cK
	}
	bK = aJ
	bL = bJ
p:
	hN = m.G1
	if hN == 0 {
		goto cL
	}
	bM = bK
cM:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(aa == 4) != 0 {
		goto cN
	}
cO:
	hR = m.G1
	if hR == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h1 = m.G1
	if h1 == 1 {
		k = C
		l = c
		n = I
		o = e
		p = J
		q = K
		r = v
		s = g
		t = i
		u = 6
		goto a
	}
	x = dD
	goto aF
cl:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 8
	hj = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(dw)))
	hl = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	w = hk
	dx = hl
	goto cm
d:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = al
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aj
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ak
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	dD = 0
	goto q
cn:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	aa = hs
	goto co
cp:
	ag = dx
	goto cq
cr:
	if ag != 0 {
		ai = ag
		goto g
	}
	if w&3 != 0 {
		ai = ag
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if bH&2048 != 0 {
		ai = bH
		goto g
	}
	ah = base.B2i32(bH&16415 != 16389)
	goto cs
ct:
	dy = hv
	goto cu
cv:
	dz = dy
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn7557(m, w)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		aj = w
		ak = ah
		al = 0
		goto d
	}
	goto cy
cz:
	m.StepsLeft = b - 1
	hz = Fn4014(m, w, 17315980)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hA = m.G1
	if hA == dA {
		aj = w
		ak = ah
		al = dA
		goto d
	}
	W = hz
	goto cA
cB:
	if W == 0 {
		bJ = W
		goto cF
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if hC&1 == 0 {
		bK = w
		bL = W
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+16)))
	hE = base.B2i32(dB&1 == 0)
	if dB&1 == 0 {
		bK = hE
		bL = W
		goto p
	}
	dD = W
	goto q
cC:
	m.StepsLeft = b - 1
	Fn4096(m, w)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aj = w
		ak = ai
		al = 2
		goto d
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	hJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = hJ
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn3986(m, aJ, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		aj = aJ
		ak = bJ
		al = 3
		goto d
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	hO = *(*int32)(unsafe.Add(a, _consts[6]))
	bM = hO
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn3986(m, bM, 16862078, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		aj = bM
		ak = bL
		al = 4
		goto d
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = base.B2i32(h4 != 2)
	E = h3
	goto aH
aI:
	if aK == 0 {
		goto cQ
	}
	aL = 2
	dE = base.B2i32(E == aL)
	if E == aL {
		ab = dE
		A = aL
		L = E
		N = v
		goto c
	}
	aM = dE
	aN = aL
	goto aJ
cQ:
	ab = aK
	A = E
	L = E
	N = v
	goto c
aK:
	dF = 0
	h7 = m.G1
	if h7 == 2 {
		goto cR
	}
	aO = E
	dH = dF
cS:
	ie = m.G1
	if ie != 0 {
		goto cT
	}
	bN = 0
cU:
	ig = m.G1
	ih = m.G1
	if ih == 2 {
		goto cV
	}
	dI = dF
cW:
	if base.B2i32(ig == 0)|base.B2i32(dI == 0) != 0 {
		goto cX
	}
	bO = aO
cY:
	iq = m.G1
	if iq == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iC = m.G1
	if iC == 1 {
		k = aM
		l = c
		n = aN
		o = e
		p = x
		q = E
		r = v
		s = g
		t = i
		u = 7
		goto a
	}
	z = dL
	goto aL
c0:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aO
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = bN
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 8
	dL = 0
	goto r
cR:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 8
	ib = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(dG)))
	id = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	aO = ic
	dH = id
	goto cS
cT:
	bN = dH
	goto cU
cV:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	dI = in
	goto cW
cX:
	m.StepsLeft = b - 1
	io = Fn3561(m, aO)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		goto c0
	}
	bO = io
	goto cY
cZ:
	if bO < 0 {
		bP = bN
		goto s
	}
	dJ = bO & 16777215
	ir = *(*int32)(unsafe.Add(a, _consts[7]))
	if ir <= dJ {
		bP = 0
		goto s
	}
	is = *(*int32)(unsafe.Add(a, uint32(dJ<<4)+uint32(_consts[8])))
	bP = is
s:
	dL = bP
	goto r
aM:
	iE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aP = iE
	goto aN
aO:
	if aP != 0 {
		bV = aM
		bW = aN
		j = aP
		goto i
	}
	dM = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	dN = base.B2i32(aQ == 2)
	if aQ == 2 {
		bV = dN
		bW = aQ
		j = dM
		goto i
	}
	bQ = dN
	aR = aQ
	bR = dM
	goto aP
aQ:
	dO = 0
	iH = m.G1
	if iH == 2 {
		goto c1
	}
	aS = aR
	dQ = dO
c2:
	iO = m.G1
	if iO != 0 {
		goto c3
	}
	bS = 0
c4:
	iP = m.G1
	iQ = m.G1
	if iQ == 2 {
		goto c5
	}
	dR = dO
c6:
	if base.B2i32(iP == 0)|base.B2i32(dR == 0) != 0 {
		goto c7
	}
	bT = aS
c8:
	iZ = m.G1
	if iZ == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jb = m.G1
	if jb == 1 {
		k = bQ
		l = c
		n = aR
		o = e
		p = x
		q = bR
		r = z
		s = g
		t = i
		u = 8
		goto a
	}
	dV = dU
	goto aR
da:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = 0
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aS
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = bS
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 8
	dU = 0
	goto t
c1:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 8
	iL = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(dP)))
	iN = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	aS = iM
	dQ = iN
	goto c2
c3:
	bS = dQ
	goto c4
c5:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	dR = iW
	goto c6
c7:
	m.StepsLeft = b - 1
	iX = Fn3561(m, aS)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		goto da
	}
	bT = iX
	goto c8
c9:
	if bT < 0 {
		bU = bS
		goto u
	}
	dS = bT & 16777215
	i0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if i0 <= dS {
		bU = 0
		goto u
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(dS<<4)+uint32(_consts[8])))
	bU = i1
u:
	dU = bU
	goto t
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	jd = base.B2i32(j == z)
	if j == z {
		ab = jd
		A = bX
		L = j
		N = z
		goto c
	}
	je = *(*int32)(unsafe.Add(a, uint32(bX)))
	am = je & 3145728
	an = bX
	goto aT
aU:
	dW = jf
	goto aV
aW:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(h == 9) != 0 {
		goto db
	}
	eb = am
dc:
	jX = m.G1
	if jX != 0 {
		goto dd
	}
	jY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ec = jY
de:
	b6 = eb
	G = ec
	goto aX
db:
	aT = 0
	jh = m.G1
	if jh == 2 {
		goto df
	}
	F = an
	dX = aT
	dY = aT
	bY = aT
dg:
	jq = m.G1
	if jq == 2 {
		goto dh
	}
	bZ = aT
di:
	jx = m.G1
	if jx == 0 {
		goto dj
	}
	aV = dX
	b0 = dY
dk:
	jz = m.G1
	if aV != 0 {
		goto dl
	}
	d1 = 1
dm:
	b1 = 0
	jA = m.G1
	if base.B2i32(jA == b1)|base.B2i32(bZ == b1) != 0 {
		goto dn
	}
	d2 = b1
do:
	if d2 != 0 {
		goto dp
	}
	b2 = b0
dq:
	jD = m.G1
	if jD == 0 {
		goto dr
	}
	aW = aV
	b3 = b2
	b4 = bY
ds:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(bZ == 1) != 0 {
		goto dt
	}
	b5 = aW
du:
	jL = m.G1
	if jL == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jW = m.G1
	if jW == 1 {
		k = am
		l = c
		n = an
		o = e
		p = x
		q = j
		r = z
		s = g
		t = i
		u = 9
		goto a
	}
	eb = ea
	goto dc
df:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 16
	jl = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(aU)))
	jn = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	F = jm
	dX = jp
	dY = jn
	bY = jo
	goto dg
w:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = d9
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = F
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = d8
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 16
	ea = 0
	goto v
dh:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	bZ = jw
	goto di
dj:
	jy = *(*int32)(unsafe.Add(a, uint32(F)))
	dZ = 127
	d0 = int32(uint32(jy)>>22) & dZ
	aV = base.B2i32(d0 != dZ)
	b0 = d0
	goto dk
dl:
	d1 = jz
	goto dm
dn:
	d2 = d1
	goto do
dp:
	m.StepsLeft = b - 1
	jB = Fn3561(m, F)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		d6 = aV
		d7 = b0
		d8 = bY
		d9 = 0
		goto w
	}
	b2 = jB
	goto dq
dr:
	d3 = F + 16
	m.StepsLeft = b - 1
	jE = Fn3568(m, b2)
	a = m.M
	b = m.StepsLeft
	jF = *(*int32)(unsafe.Add(a, uint32(F+12)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if jG&32 != 0 {
		goto dw
	}
	d4 = d3
dx:
	aW = d4
	b3 = jE
	b4 = jF
	goto ds
dw:
	jH = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = jH
	goto dx
dt:
	m.StepsLeft = b - 1
	jJ = Fn7533(m, aW, b4, b3)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	jK = m.G1
	if jK == d5 {
		d6 = aW
		d7 = b3
		d8 = b4
		d9 = d5
		goto w
	}
	b5 = jJ
	goto du
dv:
	jM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = jM&-3145729 | b5
	ea = b5
	goto v
dd:
	ec = an
	goto de
aY:
	if b6 != 1048576 {
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(G)+12))
	j0 = base.B2i32(ed <= 0)
	if ed <= 0 {
		ab = j0
		A = G
		L = j
		N = z
		goto c
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if j1 != 1 {
		goto x
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(j+71))))
	j2 = base.B2i32(ee&1 == 0)
	if ee&1 == 0 {
		ab = j2
		A = G
		L = j
		N = z
		goto c
	}
x:
	ef = *(*int32)(unsafe.Add(a, _consts[5]))
	eg = base.B2i32(G != ef)
	if G != ef {
		ex = eg
		ey = G
		ez = e
		cg = j
		ch = z
		goto bn
	}
	aY = eg
	goto aZ
a0:
	aZ = 0
	j4 = m.G1
	if j4 == 2 {
		goto dy
	}
	a1 = aZ
	b7 = aZ
	b8 = j
	eh = aZ
dz:
	kd = m.G1
	if kd == 2 {
		goto dA
	}
	ei = aZ
dB:
	kk = m.G1
	if kk == 0 {
		goto dC
	}
	b9 = b8
	ca = eh
dD:
	kn = m.G1
	ej = 0
	if base.B2i32(kn == ej)|base.B2i32(ei == ej) != 0 {
		goto dE
	}
	ek = a1
dF:
	kq = m.G1
	if kq == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kA = m.G1
	if kA == 1 {
		k = aY
		l = c
		n = G
		o = e
		p = x
		q = j
		r = z
		s = g
		t = i
		u = 10
		goto a
	}
	ao = el
	goto a1
dy:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 16
	j8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ka = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = j9
	b7 = ka
	b8 = kb
	eh = kc
	goto dz
dH:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = 0
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = ca
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 16
	el = 0
	goto y
dA:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	ei = kj
	goto dB
dC:
	kl = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	km = Fn3557(m, b8)
	a = m.M
	b = m.StepsLeft
	b9 = km
	ca = kl
	goto dD
dE:
	m.StepsLeft = b - 1
	ko = Fn7545(m, ca, a1, b7, b9)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		goto dH
	}
	ek = ko
	goto dF
dG:
	el = ek
	goto y
a2:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	goto a3
a4:
	m.StepsLeft = b - 1
	kD = Fn7625(m, ao, 17012650)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		k = aY
		l = c
		n = ao
		o = e
		p = x
		q = j
		r = z
		s = g
		t = i
		u = 11
		goto a
	}
	em = kD
	goto a5
a6:
	kG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	en = kG
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	kJ = kI & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(kJ)
	a3 = base.B2i32(i == 2)
	goto a9
ba:
	if a3 != 0 {
		cd = a3
		ce = A
		cf = e
		goto j
	}
	kL = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = kL
	goto bb
bc:
	eo = kM
	goto bd
be:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(h == 12) != 0 {
		goto dI
	}
	cb = ap
dJ:
	kQ = m.G1
	if kQ == 0 {
		goto dK
	}
dL:
	ep = cb
	goto bf
dI:
	m.StepsLeft = b - 1
	kO = Fn7932(m, 16833489, 5)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		k = ap
		l = c
		n = A
		o = e
		p = x
		q = L
		r = N
		s = g
		t = i
		u = 12
		goto a
	}
	cb = kO
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, _consts[10])) = cb
	goto dL
bg:
	a4 = ep
	goto bh
bi:
	eq = 1
	m.StepsLeft = b - 1
	kT = Fn3470(m, i, 18697368, eq, a4)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == eq {
		k = a4
		l = c
		n = A
		o = e
		p = x
		q = L
		r = N
		s = g
		t = i
		u = 13
		goto a
	}
	er = kT
	goto bj
bk:
	kW = base.B2i32(g == 0)
	if g == 0 {
		cd = kW
		ce = A
		cf = e
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	es = base.B2i32(cc != 10)
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	et = kX&254 | es&base.B2i32(cc&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(et)
	eu = et
	ev = cc
	ew = es
	goto bl
bm:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
bo:
	eA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = k0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eA
	k1 = *(*int32)(unsafe.Add(a, _consts[11]))
	ci = k1
	eB = eA
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn3986(m, ci, 16917866, f)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		k = ci
		l = eB
		n = ey
		o = ez
		p = x
		q = cg
		r = ch
		s = g
		t = i
		u = 14
		goto a
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, et, eu, ev, ew, ex, p, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, ac, aK, bt, ct, bu, bv, cu, bw, bx, by, eI, eJ, eK, eL, eM int32
	var eN, eO, d, eP, eQ, cv, aL, B, eR, eS, cw, c, cx, bz, v, w int32
	var x, eT, eU, ad, eV, cy, eW, cz, eX, eY, bA, eZ, aM, e0, e1, cA int32
	var bB, cB, e2, e3, aN, e4, aO, e5, e6, e7, e8, e9, C, fa, fb, fc int32
	var fd, fe, ff, fg, fh, bC, bD, bE, bF, bG, cC, cD, cE, fi, fj, fk int32
	var fl, fm, fn, fo, cF, fp, fq, bH, bI, fr, fs, cG, aP, bJ, bK, bL int32
	var ft, cH, fu, fv, cI, fw, fx, fy, fz, fA, fB, fC, D, fD, fE, fF int32
	var cJ, cK, fG, n, fH, fI, cL, bM, cM, fJ, fK, ae, fL, cN, fM, af int32
	var fN, fO, fP, fQ, fR, ag, fS, fT, fU, fV, fW, ah, J, K, cO, bN int32
	var fX, fY, fZ, f0, f1, f2, f3, L, f4, f5, aQ, f6, f7, f8, aR, f9 int32
	var cP, cQ, ga, gb, bO, gc, E, aS, gd, cR, ge, gf, gg, gh, bP, gi int32
	var gj, cS, aT, gk, gl, gm, bQ, gn, gp, gq, bR, gr, gs, ai, aj, ak int32
	var gt, gu, gv, gw, gx, gy, al, gz, gA, gB, bS, gC, bT, gD, aU, gE int32
	var cT, gF, aV, gG, gH, gI, gJ, gK, bU, gL, gM, gN, aW, bV, cU, gO int32
	var gP, gQ, gR, gS, gT, gU, cV, gV, gW, bW, gX, cW, cX, gY, gZ, cY int32
	var g0, g1, g2, g3, g4, g5, g6, bX, g7, g8, g9, cZ, ha, c0, N, hb int32
	var aX, hc, hd, he, hf, hg, bY, hh, hi, hj, q, am, c1, hk, hl, hm int32
	var hn, ho, hp, hq, an, hr, O, hs, ht, c2, c3, c4, P, Q, hu, bZ int32
	var c5, hv, c6, hw, hx, hy, c7, hz, ao, c8, ap, aq, hA, c9, hB, hC int32
	var da, b0, b1, hD, hE, aY, hF, hG, hH, db, dc, dd, hI, hJ, b2, hK int32
	var hL, hM, aZ, a0, a1, a2, hN, hO, hP, hQ, hR, hS, b3, hT, hU, hV int32
	var de, hW, a3, hX, hY, hZ, R, h0, df, h1, dg, dh, h2, di, h3, a4 int32
	var a5, b4, h4, h5, h6, dj, h7, dk, h8, dl, b5, S, l, y, h9, a6 int32
	var ia, ib, ic, id, ie, b6, ig, ih, ii, r, ar, dm, ij, ik, il, im int32
	var in, io, ip, as, iq, T, ir, is, dn, do, dp, U, V, it, b7, dq int32
	var iu, dr, iv, iw, ix, ds, iy, at, dt, au, av, iz, du, iA, iB, dv int32
	var b8, b9, iC, iD, a7, iE, iF, iG, dw, dx, dy, iH, iI, ca, iJ, iK int32
	var iL, a8, a9, ba, bb, iM, iN, iO, iP, iQ, iR, cb, iS, iT, iU, dz int32
	var iV, bc, iW, iX, iY, dA, iZ, i0, aw, i1, dB, i2, i3, i4, cc, i5 int32
	var bd, i6, dC, i7, i8, W, dD, i9, ax, ja, jb, jc, jd, dE, s, je int32
	var jf, jg, z, jh, be, ji, jj, jk, jl, jm, cd, jn, jo, jp, t, ay int32
	var dF, jq, jr, js, jt, ju, jv, jw, az, jx, X, jy, jz, dG, dH, dI int32
	var Y, Z, jA, ce, dJ, jB, dK, jC, jD, jE, dL, jF, aA, dM, aB, aC int32
	var jG, dN, jH, jI, dO, cf, cg, jJ, jK, bf, jL, jM, jN, dP, dQ, dR int32
	var jO, jP, ch, jQ, jR, jS, bg, bh, bi, bj, jT, jU, jV, jW, jX, jY int32
	var ci, jZ, j0, j1, dS, j2, H, j3, j4, o, j5, j6, j7, dT, bk, j8 int32
	var j9, aD, ka, dU, kb, kc, kd, cj, ke, bl, kf, dV, kg, kh, aa, dW int32
	var ki, aE, kj, kk, kl, km, dX, ck, kn, ko, aF, F, kp, dY, kq, kr int32
	var ks, cl, kt, aG, ku, bm, kv, kw, cm, kx, ky, kz, kA, kB, cn, kC int32
	var kD, kE, aH, dZ, d0, kF, kG, kH, kI, kJ, kK, kL, d1, kM, d2, kN int32
	var bn, bo, kO, d3, co, kP, kQ, I, kR, cp, d4, kS, d5, d6, kT, kU int32
	var kV, kW, kX, kY, cq, kZ, k0, k1, d7, k2, d8, d9, bp, k3, k4, ea int32
	var k5, k6, eb, ec, G, bq, k7, k8, aI, k9, ed, la, lb, lc, cr, ld int32
	var br, le, ee, lf, lg, ab, ef, lh, aJ, li, lj, lk, ll, eg, bs, lm int32
	var eh, ei, ln, lo, ej, cs, ek, lp, lq, el, em, en, eo, ep, eq, er int32
	var lr, es, ls, lt, e, f, g, h, i, j, k, lu, lv, lw, lx, ly int32
	var lz, u, lA, lB, lC int32
	A = 0
	et = m.G1
	if et == 2 {
		goto p
	}
	ac = l0
	aK = l1
	bt = l2
	ct = A
	bu = A
	bv = A
	cu = A
	bw = A
	bx = A
	by = A
q:
	eI = m.G1
	if eI == 2 {
		goto r
	}
	d = A
s:
	eP = m.G1
	if eP == 0 {
		goto t
	}
	aL = ct
	B = cu
u:
	eR = m.G1
	if eR == 0 {
		goto v
	}
	cw = bw
	c = bx
w:
	cx = aL
	bz = bu
	v = bv
	w = cw
	x = by
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = m.G1
	if eT == 0 {
		goto y
	}
	ad = cx
z:
	eV = m.G1
	if ad != 0 {
		goto A
	}
	cy = 1
B:
	if cy != 0 {
		goto C
	}
	aM = ad
D:
	e0 = m.G1
	if e0 == 0 {
		goto E
	}
	aN = bz
F:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
	n = aM
H:
	fH = m.G1
	if fH == 0 {
		goto I
	}
	ae = aN
J:
	fL = m.G1
	if ae != 0 {
		goto K
	}
	cN = 1
L:
	if cN != 0 {
		goto M
	}
	aU = ae
N:
	gE = m.G1
	if w != 0 {
		goto O
	}
	cT = 1
P:
	if cT != 0 {
		goto Q
	}
	N = w
R:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	a3 = aU
T:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	R = a3
V:
	h0 = m.G1
	if h0 == 0 {
		goto W
	}
	a4 = R
	a5 = v
	b4 = x
X:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
	dj = a4
Z:
	h7 = m.G1
	if h7 == 0 {
		goto aa
	}
	dl = dj
ab:
	b5 = dl
	S = a5
	l = N
	y = b4
ac:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
	bc = b5
ae:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 8) != 0 {
		goto af
	}
	dA = bc
ag:
	iZ = m.G1
	if iZ == 0 {
		goto ah
	}
	aw = dA
ai:
	i1 = m.G1
	if aw != 0 {
		goto aj
	}
	dB = 1
ak:
	if dB != 0 {
		goto al
	}
	bd = aw
am:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(d == 10) != 0 {
		goto an
	}
	W = bd
ao:
	dD = 1
	i9 = m.G1
	if i9 != 0 {
		goto ap
	}
	ax = base.B2i32(W&dD == 0)
aq:
	ja = m.G1
	if ax|ja == 0 {
		s = W >> (uint(dD) % 32)
		goto ar
	}
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(d == 11) != 0 {
		goto as
	}
	dE = W
at:
	s = dE
ar:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(d == 12) != 0 {
		goto au
	}
	z = ax
av:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 13) != 0 {
		goto aw
	}
	H = n
ax:
	j3 = m.G1
	if j3 == 0 {
		goto ay
	}
	o = y
az:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(d == 14) != 0 {
		goto aA
	}
aB:
	j7 = m.G1
	if j7 == 0 {
		goto aC
	}
	bk = H
aD:
	j8 = m.G1
	if j8 == 0 {
		goto aE
	}
	aD = bk
aF:
	ka = m.G1
	if aD != 0 {
		goto aG
	}
	dU = 1
aH:
	if dU != 0 {
		goto aI
	}
	bl = aD
aJ:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 16) != 0 {
		goto aK
	}
	aa = bl
aL:
	dW = 1
	ki = m.G1
	if ki != 0 {
		goto aM
	}
	aE = base.B2i32(aa&dW == 0)
aN:
	kj = m.G1
	if aE|kj == 0 {
		ck = aa >> (uint(dW) % 32)
		goto aO
	}
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 17) != 0 {
		goto aP
	}
	dX = aa
aQ:
	ck = dX
aO:
	kn = m.G1
	if kn == 0 {
		goto aR
	}
	aF = ck
	F = s
aS:
	kp = m.G1
	if aF != 0 {
		goto aT
	}
	dY = 1
aU:
	if dY != 0 {
		goto aV
	}
	aG = aF
aW:
	ku = m.G1
	if ku != 0 {
		goto aX
	}
	bm = base.B2i32(F+1073741824 < 0)
aY:
	kv = m.G1
	if bm|kv != 0 {
		goto aZ
	}
	d9 = 1
	bp = F<<(uint(d9)%32) | d9
a0:
	k3 = m.G1
	if k3 == 0 {
		goto a1
	}
a2:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(d == 20) != 0 {
		goto a3
	}
	eb = aG
a4:
	ec = eb
	G = F
	bq = bp
a5:
	k7 = m.G1
	if k7 == 0 {
		goto a6
	}
	aI = ec
a7:
	k9 = m.G1
	if aI != 0 {
		goto a8
	}
	ed = 1
a9:
	if ed != 0 {
		goto ba
	}
	br = aI
bb:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(d == 22) != 0 {
		goto bc
	}
	ab = br
bd:
	ef = 1
	lh = m.G1
	if lh != 0 {
		goto be
	}
	aJ = base.B2i32(ab&ef == 0)
bf:
	li = m.G1
	if aJ|li == 0 {
		bs = ab >> (uint(ef) % 32)
		goto bg
	}
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 23) != 0 {
		goto bh
	}
	eg = ab
bi:
	bs = eg
bg:
	lm = m.G1
	if lm == 0 {
		goto bj
	}
	ei = bs
bk:
	ln = m.G1
	if ln == 0 {
		goto bl
	}
	em = ei
	en = G
	eo = aJ
	ep = l
	eq = c
	er = o
bm:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 24) != 0 {
		goto bn
	}
bo:
	lt = m.G1
	if lt == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 40
	ex = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(p)))
	ez = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(p)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(p)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+32))
	eG = *(*int32)(unsafe.Add(a, uint32(p)+36))
	eH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ac = ey
	aK = eH
	bt = ez
	ct = eA
	bu = eB
	bv = eC
	cu = eD
	bw = eE
	bx = eF
	by = eG
	goto q
a:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = k
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = j
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 40
	m.StepsLeft = b
	return 0
r:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	d = eO
	goto s
t:
	eQ = m.G0
	cv = eQ - 16
	m.G0 = cv
	aL = base.B2i32(uint32(ac-3) <= 4294967293)
	B = cv
	goto u
v:
	if aL != 0 {
		em = aL
		en = bu
		eo = bv
		ep = bw
		eq = bx
		er = by
		goto bm
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	cw = 0
	c = eS
	goto w
y:
	eU = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = eU
	goto z
A:
	cy = eV
	goto B
C:
	eW = m.G1
	cz = 0
	if base.B2i32(eW == cz)|base.B2i32(d == cz) != 0 {
		goto bq
	}
	bA = ad
br:
	eZ = m.G1
	if eZ == 0 {
		goto bs
	}
bt:
	aM = bA
	goto D
bq:
	m.StepsLeft = b - 1
	eX = Fn7932(m, 16783770, 3)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		e = ad
		f = bz
		g = v
		h = w
		i = c
		j = x
		k = 0
		goto a
	}
	bA = eX
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[12])) = bA
	goto bt
E:
	e1 = m.G0
	cA = 16
	bB = e1 - cA
	m.G0 = bB
	cB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = cB
	e2 = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	m.StepsLeft = b - 1
	e3 = Fn8580(m, e2)
	a = m.M
	b = m.StepsLeft
	m.G0 = bB + cA
	aN = base.B2i32(e3 != 0)
	goto F
G:
	aO = 0
	e5 = m.G1
	if e5 == 2 {
		goto bu
	}
	bC = bt
	bD = aM
	bE = ac
	bF = aK
	bG = aN
	cC = aO
	cD = aO
	cE = aO
bv:
	fi = m.G1
	if fi == 2 {
		goto bw
	}
	cF = aO
bx:
	fp = m.G1
	if fp == 0 {
		goto by
	}
	aP = bG
	bJ = cC
	bK = cD
	bL = cE
bz:
	ft = m.G1
	cH = 0
	if base.B2i32(ft == cH)|base.B2i32(cF == cH) != 0 {
		goto bA
	}
	cI = aP
bB:
	fw = m.G1
	if fw == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cK = 1
	fG = m.G1
	if fG == cK {
		e = aM
		f = aN
		g = v
		h = w
		i = c
		j = x
		k = cK
		goto a
	}
	n = cJ
	goto H
bu:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 32
	e9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(C)))
	fb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bC = fa
	bD = fb
	bE = fc
	bF = fd
	bG = fe
	cC = fh
	cD = ff
	cE = fg
	goto bv
bD:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bK
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bL
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bJ
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 32
	cJ = 0
	goto j
bw:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	cF = fo
	goto bx
by:
	fq = m.G0
	bH = fq - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bI
	fr = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+12)))
	if bG != 0 {
		goto bE
	}
	cG = 1
bF:
	aP = cG
	bJ = fs
	bK = bH
	bL = bI
	goto bz
bE:
	cG = 4
	goto bF
bA:
	m.StepsLeft = b - 1
	fu = Fn8761(m, bL, bC, bD, bE, bF, aP, bJ)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bD
	}
	cI = fu
	goto bB
bC:
	m.G0 = bK + 16
	cJ = cI
	goto j
I:
	fI = m.G0
	cL = 16
	bM = fI - cL
	m.G0 = bM
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = cM
	fJ = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	m.StepsLeft = b - 1
	fK = Fn8581(m, fJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = bM + cL
	ae = base.B2i32(base.B2i32(fK != 0) == 0)
	goto J
K:
	cN = fL
	goto L
M:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 2) != 0 {
		goto bG
	}
	bT = ae
bH:
	gD = m.G1
	if gD == 0 {
		b5 = bT
		S = v
		l = w
		y = x
		goto ac
	}
	aU = bT
	goto N
bG:
	af = 0
	fN = m.G1
	if fN == 2 {
		goto bI
	}
	ah = af
	J = af
	K = n
	cO = af
	bN = af
bJ:
	fX = m.G1
	if fX == 2 {
		goto bK
	}
	L = af
bL:
	f4 = m.G1
	if f4 == 0 {
		goto bM
	}
	aQ = cO
bN:
	f6 = m.G1
	if f6 == 0 {
		goto bO
	}
	aR = aQ
bP:
	f9 = m.G1
	cP = 0
	if base.B2i32(f9 == cP)|base.B2i32(L == cP) != 0 {
		goto bQ
	}
	bO = ah
bR:
	gc = m.G1
	if gc == 0 {
		goto bS
	}
	E = bO
	aS = aR
bT:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(L == 1) != 0 {
		goto bU
	}
bV:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(L == 2) != 0 {
		goto bW
	}
	bP = aS
bX:
	gi = m.G1
	gj = m.G1
	if gj != 0 {
		goto bY
	}
	cS = base.B2i32(bP == 2)
bZ:
	if base.B2i32(gi == 0)&cS == 0 {
		goto b0
	}
b1:
	gs = m.G1
	if gs == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gC = m.G1
	if gC == 1 {
		e = n
		f = ae
		g = v
		h = w
		i = c
		j = x
		k = 2
		goto a
	}
	bT = bS
	goto bH
bI:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 20
	fR = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	fT = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = fS
	J = fW
	K = fT
	cO = fU
	bN = fV
	goto bJ
b:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = ak
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bN
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 20
	bS = 0
	goto f
bK:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	L = f3
	goto bL
bM:
	m.StepsLeft = b - 1
	f5 = Fn4136(m)
	a = m.M
	b = m.StepsLeft
	aQ = f5
	goto bN
bO:
	if aQ != 0 {
		E = ah
		aS = aQ
		goto bT
	}
	m.StepsLeft = b - 1
	f7 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f8 = Fn7938(m, f7)
	a = m.M
	b = m.StepsLeft
	aR = f8
	goto bP
bQ:
	cQ = 0
	m.StepsLeft = b - 1
	ga = Fn3837(m, K, aR, ah, J, cQ)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		ai = ah
		aj = aR
		ak = cQ
		goto b
	}
	bO = ga
	goto bR
bS:
	bS = bO
	goto f
bU:
	m.StepsLeft = b - 1
	Fn1377(m, E, J, 16876216)
	a = m.M
	b = m.StepsLeft
	cR = 1
	ge = m.G1
	if ge == cR {
		ai = E
		aj = aS
		ak = cR
		goto b
	}
	goto bV
bW:
	m.StepsLeft = b - 1
	gg = Fn1376(m, E, J, K)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		ai = E
		aj = aS
		ak = 2
		goto b
	}
	bP = gg
	goto bX
bY:
	cS = bN
	goto bZ
b0:
	aT = bP
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(L == 3) != 0 {
		goto b4
	}
	bQ = aT
b5:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(L == 4) != 0 {
		goto b6
	}
	bR = bQ
b7:
	gr = m.G1
	if base.B2i32(gr == 0)&base.B2i32(bR != 2) != 0 {
		aT = bR
		goto b3
	}
	goto b1
b4:
	m.StepsLeft = b - 1
	gl = Fn8770(m, aT)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		ai = E
		aj = aT
		ak = 3
		goto b
	}
	bQ = gl
	goto b5
b6:
	m.StepsLeft = b - 1
	gp = Fn1376(m, E, J, K)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		ai = E
		aj = bQ
		ak = 4
		goto b
	}
	bR = gp
	goto b7
b2:
	bS = K
	goto f
O:
	cT = gE
	goto P
Q:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 3) != 0 {
		goto b8
	}
	c0 = w
b9:
	N = c0
	goto R
b8:
	aV = 0
	gG = m.G1
	if gG == 2 {
		goto ca
	}
	aW = aV
	bV = aV
	cU = aV
cb:
	gO = m.G1
	if gO == 2 {
		goto cc
	}
	cV = aV
cd:
	gV = m.G1
	if gV == 0 {
		goto ce
	}
	bW = cU
cf:
	gX = m.G1
	cW = 0
	if base.B2i32(gX == cW)|base.B2i32(cV == cW) != 0 {
		goto cg
	}
	cY = aW
ch:
	g0 = m.G1
	if g0 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ha = m.G1
	if ha == 1 {
		e = n
		f = aU
		g = v
		h = w
		i = c
		j = x
		k = 3
		goto a
	}
	c0 = cZ
	goto b9
ca:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(bU)))
	gM = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	aW = gL
	bV = gM
	cU = gN
	goto cb
cj:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = cX
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aW
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bW
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 12
	cZ = 0
	goto k
cc:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cV = gU
	goto cd
ce:
	gW = *(*int32)(unsafe.Add(a, _consts[9]))
	bW = gW
	goto cf
cg:
	cX = 0
	m.StepsLeft = b - 1
	gY = Fn7545(m, bW, aW, bV, cX)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto cj
	}
	cY = gY
	goto ch
ci:
	cZ = cY
	goto k
S:
	aX = 0
	hc = m.G1
	if hc == 2 {
		goto ck
	}
	q = n
	am = aX
	c1 = aX
cl:
	hk = m.G1
	if hk == 2 {
		goto cm
	}
	an = aX
cn:
	hr = m.G1
	if hr != 0 {
		goto co
	}
	O = base.B2i32(q == 0)
cp:
	hs = m.G1
	if hs == 0 {
		goto cq
	}
	c4 = aX
	P = am
	Q = O
cr:
	hu = m.G1
	if hu == 0 {
		goto cs
	}
ct:
	hv = m.G1
	c6 = 0
	if base.B2i32(hv == c6)|base.B2i32(an == c6) != 0 {
		goto cu
	}
cv:
	hx = m.G1
	if hx == 0 {
		goto cw
	}
cx:
	hy = m.G1
	if hy == 0 {
		goto cy
	}
	ap = P
	aq = Q
g:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(an == 1) != 0 {
		goto cz
	}
cA:
	hC = m.G1
	if hC == 0 {
		goto cB
	}
	da = q
	b0 = ap
	b1 = aq
cC:
	hD = m.G1
	if hD == 0 {
		goto cD
	}
	aY = da
cE:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(an == 2) != 0 {
		goto cF
	}
cG:
	hH = m.G1
	if hH == 0 {
		goto cH
	}
	db = aY
	dc = b0
	dd = b1
cI:
	hI = m.G1
	if hI == 0 {
		goto cJ
	}
	b2 = db
cK:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(an == 3) != 0 {
		goto cL
	}
cM:
	hM = m.G1
	if hM == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hW = m.G1
	if hW == 1 {
		e = n
		f = aU
		g = v
		h = N
		i = c
		j = x
		k = 4
		goto a
	}
	a3 = de
	goto T
ck:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 12
	hg = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	hi = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	q = hh
	am = hj
	c1 = hi
	goto cl
c:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = a2
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = a0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	de = 0
	goto l
cm:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	an = hq
	goto cn
co:
	O = c1
	goto cp
cq:
	if O != 0 {
		ap = am
		aq = O
		goto g
	}
	if q&3 != 0 {
		ap = am
		aq = O
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(q)))
	if ht&31 != 12 {
		ap = am
		aq = O
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c3 = c2 & -2
	c4 = c3
	P = c2
	Q = c3
	goto cr
cs:
	bZ = c4
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 17923296 {
		goto cx
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bZ)+52))
	if c5 != 0 {
		bZ = c5
		goto cO
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn4012(m, Q, 17923296)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		aZ = q
		a0 = P
		a1 = Q
		a2 = 0
		goto c
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	c7 = q + 20
	if P&1 == 0 {
		goto cP
	}
	ao = c7
cQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c8&1 == 0 {
		da = ao
		b0 = P
		b1 = Q
		goto cC
	}
	if c8&64 != 0 {
		db = ao
		dc = P
		dd = Q
		goto cI
	}
	de = ao
	goto l
cP:
	hz = *(*int32)(unsafe.Add(a, uint32(c7)))
	ao = hz
	goto cQ
cz:
	m.StepsLeft = b - 1
	Fn4013(m, q, 16879057)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	hB = m.G1
	if hB == c9 {
		aZ = q
		a0 = ap
		a1 = aq
		a2 = c9
		goto c
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	hE = *(*int32)(unsafe.Add(a, _consts[13]))
	aY = hE
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn3986(m, aY, 16848222, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aZ = aY
		a0 = b0
		a1 = b1
		a2 = 2
		goto c
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	hJ = *(*int32)(unsafe.Add(a, _consts[14]))
	b2 = hJ
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn3986(m, b2, 16802556, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		aZ = b2
		a0 = dc
		a1 = dd
		a2 = 3
		goto c
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	hY = Fn1368(m, a3, 2)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		e = n
		f = a3
		g = v
		h = N
		i = c
		j = x
		k = 5
		goto a
	}
	R = hY
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	df = R + 16
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	dg = 0
	dh = base.B2i32(h1&32 == dg)
	if dh == dg {
		goto cR
	}
	di = df
cS:
	h3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a4 = h3
	a5 = di
	b4 = dh
	goto X
cR:
	h2 = *(*int32)(unsafe.Add(a, uint32(df)))
	di = h2
	goto cS
Y:
	m.StepsLeft = b - 1
	h5 = Fn7558(m, N, a5, a4)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		e = n
		f = a4
		g = a5
		h = N
		i = c
		j = b4
		k = 6
		goto a
	}
	dj = h5
	goto Z
aa:
	dk = B + 12
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dk
	h8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = h8
	goto ab
ad:
	a6 = 0
	ia = m.G1
	if ia == 2 {
		goto cT
	}
	r = n
	ar = a6
	dm = a6
cU:
	ij = m.G1
	if ij == 2 {
		goto cV
	}
	as = a6
cW:
	iq = m.G1
	if iq != 0 {
		goto cX
	}
	T = base.B2i32(r == 0)
cY:
	ir = m.G1
	if ir == 0 {
		goto cZ
	}
	dp = a6
	U = ar
	V = T
c0:
	it = m.G1
	if it == 0 {
		goto c1
	}
c2:
	iu = m.G1
	dr = 0
	if base.B2i32(iu == dr)|base.B2i32(as == dr) != 0 {
		goto c3
	}
c4:
	iw = m.G1
	if iw == 0 {
		goto c5
	}
c6:
	ix = m.G1
	if ix == 0 {
		goto c7
	}
	au = U
	av = V
h:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(as == 1) != 0 {
		goto c8
	}
c9:
	iB = m.G1
	if iB == 0 {
		goto da
	}
	dv = r
	b8 = au
	b9 = av
db:
	iC = m.G1
	if iC == 0 {
		goto dc
	}
	a7 = dv
dd:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(as == 2) != 0 {
		goto de
	}
df:
	iG = m.G1
	if iG == 0 {
		goto dg
	}
	dw = a7
	dx = b8
	dy = b9
dh:
	iH = m.G1
	if iH == 0 {
		goto di
	}
	ca = dw
dj:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(as == 3) != 0 {
		goto dk
	}
dl:
	iL = m.G1
	if iL == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iV = m.G1
	if iV == 1 {
		e = n
		f = b5
		g = S
		h = l
		i = c
		j = y
		k = 7
		goto a
	}
	bc = dz
	goto ae
cT:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 12
	ie = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(b6)))
	ih = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	r = ig
	ar = ii
	dm = ih
	goto cU
d:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bb
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = a8
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = a9
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 12
	dz = 0
	goto m
cV:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	as = ip
	goto cW
cX:
	T = dm
	goto cY
cZ:
	if T != 0 {
		au = ar
		av = T
		goto h
	}
	if r&3 != 0 {
		au = ar
		av = T
		goto h
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if is&31 != 12 {
		au = ar
		av = T
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	do = dn & -2
	dp = do
	U = dn
	V = do
	goto c0
c1:
	b7 = dp
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7 == 17923296 {
		goto c6
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b7)+52))
	if dq != 0 {
		b7 = dq
		goto dn
	}
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn4012(m, V, 17923296)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		a8 = r
		a9 = U
		ba = V
		bb = 0
		goto d
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	ds = r + 20
	if U&1 == 0 {
		goto do
	}
	at = ds
dp:
	dt = *(*int32)(unsafe.Add(a, uint32(at)))
	if dt&1 == 0 {
		dv = at
		b8 = U
		b9 = V
		goto db
	}
	if dt&64 != 0 {
		dw = at
		dx = U
		dy = V
		goto dh
	}
	dz = at
	goto m
do:
	iy = *(*int32)(unsafe.Add(a, uint32(ds)))
	at = iy
	goto dp
c8:
	m.StepsLeft = b - 1
	Fn4013(m, r, 16879057)
	a = m.M
	b = m.StepsLeft
	du = 1
	iA = m.G1
	if iA == du {
		a8 = r
		a9 = au
		ba = av
		bb = du
		goto d
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	iD = *(*int32)(unsafe.Add(a, _consts[13]))
	a7 = iD
	goto dd
de:
	m.StepsLeft = b - 1
	Fn3986(m, a7, 16848222, 0)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		a8 = a7
		a9 = b8
		ba = b9
		bb = 2
		goto d
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	iI = *(*int32)(unsafe.Add(a, _consts[14]))
	ca = iI
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3986(m, ca, 16802556, 0)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		a8 = ca
		a9 = dx
		ba = dy
		bb = 3
		goto d
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	iX = Fn1368(m, bc, 2)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e = n
		f = bc
		g = S
		h = l
		i = c
		j = y
		k = 8
		goto a
	}
	dA = iX
	goto ag
ah:
	i0 = *(*int32)(unsafe.Add(a, _consts[15]))
	aw = i0
	goto ai
aj:
	dB = i1
	goto ak
al:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 9) != 0 {
		goto dq
	}
	cc = aw
dr:
	i5 = m.G1
	if i5 == 0 {
		goto ds
	}
dt:
	bd = cc
	goto am
dq:
	m.StepsLeft = b - 1
	i3 = Fn7932(m, 16805505, 3)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e = n
		f = aw
		g = S
		h = l
		i = c
		j = y
		k = 9
		goto a
	}
	cc = i3
	goto dr
ds:
	*(*int32)(unsafe.Add(a, _consts[15])) = cc
	goto dt
an:
	dC = 0
	m.StepsLeft = b - 1
	i7 = Fn8618(m, c, bd, dC, dC)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		e = n
		f = bd
		g = S
		h = l
		i = c
		j = y
		k = 10
		goto a
	}
	W = i7
	goto ao
ap:
	ax = S
	goto aq
as:
	m.StepsLeft = b - 1
	jc = Fn5894(m, W)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		e = n
		f = W
		g = ax
		h = l
		i = c
		j = y
		k = 11
		goto a
	}
	dE = jc
	goto at
au:
	m.StepsLeft = b - 1
	jf = Fn1324(m, n)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		e = n
		f = s
		g = ax
		h = l
		i = c
		j = y
		k = 12
		goto a
	}
	z = jf
	goto av
aw:
	be = 0
	ji = m.G1
	if ji == 2 {
		goto du
	}
	t = n
	ay = be
	dF = be
dv:
	jq = m.G1
	if jq == 2 {
		goto dw
	}
	az = be
dx:
	jx = m.G1
	if jx != 0 {
		goto dy
	}
	X = base.B2i32(t == 0)
dz:
	jy = m.G1
	if jy == 0 {
		goto dA
	}
	dI = be
	Y = ay
	Z = X
dB:
	jA = m.G1
	if jA == 0 {
		goto dC
	}
dD:
	jB = m.G1
	dK = 0
	if base.B2i32(jB == dK)|base.B2i32(az == dK) != 0 {
		goto dE
	}
dF:
	jD = m.G1
	if jD == 0 {
		goto dG
	}
dH:
	jE = m.G1
	if jE == 0 {
		goto dI
	}
	aB = Y
	aC = Z
i:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(az == 1) != 0 {
		goto dJ
	}
dK:
	jI = m.G1
	if jI == 0 {
		goto dL
	}
	dO = t
	cf = aB
	cg = aC
dM:
	jJ = m.G1
	if jJ == 0 {
		goto dN
	}
	bf = dO
dO:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(az == 2) != 0 {
		goto dP
	}
dQ:
	jN = m.G1
	if jN == 0 {
		goto dR
	}
	dP = bf
	dQ = cf
	dR = cg
dS:
	jO = m.G1
	if jO == 0 {
		goto dT
	}
	ch = dP
dU:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(az == 3) != 0 {
		goto dV
	}
dW:
	jS = m.G1
	if jS == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j2 = m.G1
	if j2 == 1 {
		e = n
		f = s
		g = z
		h = l
		i = c
		j = y
		k = 13
		goto a
	}
	H = dS
	goto ax
du:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 12
	jm = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(cd)))
	jo = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	t = jn
	ay = jp
	dF = jo
	goto dv
e:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = bj
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bg
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = bh
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 12
	dS = 0
	goto n
dw:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	az = jw
	goto dx
dy:
	X = dF
	goto dz
dA:
	if X != 0 {
		aB = ay
		aC = X
		goto i
	}
	if t&3 != 0 {
		aB = ay
		aC = X
		goto i
	}
	jz = *(*int32)(unsafe.Add(a, uint32(t)))
	if jz&31 != 12 {
		aB = ay
		aC = X
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dH = dG & -2
	dI = dH
	Y = dG
	Z = dH
	goto dB
dC:
	ce = dI
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 17923296 {
		goto dH
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	if dJ != 0 {
		ce = dJ
		goto dY
	}
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn4012(m, Z, 17923296)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		bg = t
		bh = Y
		bi = Z
		bj = 0
		goto e
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	dL = t + 20
	if Y&1 == 0 {
		goto dZ
	}
	aA = dL
d0:
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dM&1 == 0 {
		dO = aA
		cf = Y
		cg = Z
		goto dM
	}
	if dM&64 != 0 {
		dP = aA
		dQ = Y
		dR = Z
		goto dS
	}
	dS = aA
	goto n
dZ:
	jF = *(*int32)(unsafe.Add(a, uint32(dL)))
	aA = jF
	goto d0
dJ:
	m.StepsLeft = b - 1
	Fn4013(m, t, 16879057)
	a = m.M
	b = m.StepsLeft
	dN = 1
	jH = m.G1
	if jH == dN {
		bg = t
		bh = aB
		bi = aC
		bj = dN
		goto e
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	jK = *(*int32)(unsafe.Add(a, _consts[13]))
	bf = jK
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn3986(m, bf, 16848222, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		bg = bf
		bh = cf
		bi = cg
		bj = 2
		goto e
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	jP = *(*int32)(unsafe.Add(a, _consts[14]))
	ch = jP
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn3986(m, ch, 16802556, 0)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		bg = ch
		bh = dQ
		bi = dR
		bj = 3
		goto e
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	j4 = *(*int32)(unsafe.Add(a, uint32(H)+128))
	o = j4
	goto az
aA:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		e = H
		f = s
		g = z
		h = l
		i = c
		j = o
		k = 14
		goto a
	}
	goto aB
aC:
	*(*int64)(unsafe.Add(a, uint32(H)+104)) = 8589934594
	dT = 2
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = dT
	bk = base.B2i32(z == dT)
	goto aD
aE:
	if bk != 0 {
		ec = bk
		G = s
		bq = z
		goto a5
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[16]))
	aD = j9
	goto aF
aG:
	dU = ka
	goto aH
aI:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(d == 15) != 0 {
		goto d1
	}
	cj = aD
d2:
	ke = m.G1
	if ke == 0 {
		goto d3
	}
d4:
	bl = cj
	goto aJ
d1:
	m.StepsLeft = b - 1
	kc = Fn7932(m, 16856109, 6)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		e = aD
		f = s
		g = z
		h = l
		i = c
		j = o
		k = 15
		goto a
	}
	cj = kc
	goto d2
d3:
	*(*int32)(unsafe.Add(a, _consts[16])) = cj
	goto d4
aK:
	dV = 0
	m.StepsLeft = b - 1
	kg = Fn8618(m, z, bl, dV, dV)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		e = bl
		f = s
		g = z
		h = l
		i = c
		j = o
		k = 16
		goto a
	}
	aa = kg
	goto aL
aM:
	aE = z
	goto aN
aP:
	m.StepsLeft = b - 1
	kl = Fn5894(m, aa)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		e = aa
		f = s
		g = aE
		h = l
		i = c
		j = o
		k = 17
		goto a
	}
	dX = kl
	goto aQ
aR:
	ko = *(*int32)(unsafe.Add(a, _consts[17]))
	aF = ko
	F = s - ck
	goto aS
aT:
	dY = kp
	goto aU
aV:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(d == 18) != 0 {
		goto d5
	}
	cl = aF
d6:
	kt = m.G1
	if kt == 0 {
		goto d7
	}
d8:
	aG = cl
	goto aW
d5:
	m.StepsLeft = b - 1
	kr = Fn7932(m, 16940975, 4)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		e = aF
		f = F
		g = aE
		h = l
		i = c
		j = o
		k = 18
		goto a
	}
	cl = kr
	goto d6
d7:
	*(*int32)(unsafe.Add(a, _consts[17])) = cl
	goto d8
aX:
	bm = aE
	goto aY
aZ:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(d == 19) != 0 {
		goto d9
	}
	d8 = bm
ea:
	bp = d8
	goto a0
d9:
	cm = 0
	kx = m.G1
	if kx == 2 {
		goto eb
	}
	aH = F
	dZ = cm
	d0 = cm
ec:
	kF = m.G1
	if kF == 2 {
		goto ed
	}
	d1 = cm
ee:
	kM = m.G1
	if kM == 0 {
		goto ef
	}
	bn = dZ
	bo = d0
eg:
	kO = m.G1
	d3 = 0
	if base.B2i32(kO == d3)|base.B2i32(d1 == d3) != 0 {
		goto eh
	}
	I = bn
ei:
	kR = m.G1
	if kR == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k2 = m.G1
	if k2 == 1 {
		e = aG
		f = F
		g = bm
		h = l
		i = c
		j = o
		k = 19
		goto a
	}
	d8 = d7
	goto ea
eb:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 12
	kB = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = *(*int32)(unsafe.Add(a, uint32(cn)))
	kD = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	aH = kC
	dZ = kD
	d0 = kE
	goto ec
ek:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = 0
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aH
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = bo
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 12
	d7 = 0
	goto o
ed:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	d1 = kL
	goto ee
ef:
	d2 = aH >> 31
	kN = *(*int32)(unsafe.Add(a, _consts[18]))
	bn = kN
	bo = d2 ^ aH - d2
	goto eg
eh:
	co = 1
	m.StepsLeft = b - 1
	kP = Fn3245(m, bn, co, co)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == co {
		goto ek
	}
	I = kP
	goto ei
ej:
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if cp&16384 != 0 {
		goto el
	}
	kS = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = bo
	d5 = cp
	d6 = 1
em:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = d6
	if aH < 0 {
		goto en
	}
eo:
	d7 = I
	goto o
el:
	d4 = cp&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	d5 = d4
	d6 = bo
	goto em
en:
	*(*int32)(unsafe.Add(a, uint32(I))) = d5 & -8193
	goto eo
a1:
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	goto a2
a3:
	ea = 1
	m.StepsLeft = b - 1
	k5 = Fn8618(m, c, aG, ea, B)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == ea {
		e = aG
		f = F
		g = bp
		h = l
		i = c
		j = o
		k = 20
		goto a
	}
	eb = k5
	goto a4
a6:
	k8 = *(*int32)(unsafe.Add(a, _consts[19]))
	aI = k8
	goto a7
a8:
	ed = k9
	goto a9
ba:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(d == 21) != 0 {
		goto ep
	}
	cr = aI
eq:
	ld = m.G1
	if ld == 0 {
		goto er
	}
es:
	br = cr
	goto bb
ep:
	m.StepsLeft = b - 1
	lb = Fn7932(m, 16864419, 4)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		e = aI
		f = G
		g = bq
		h = l
		i = c
		j = o
		k = 21
		goto a
	}
	cr = lb
	goto eq
er:
	*(*int32)(unsafe.Add(a, _consts[19])) = cr
	goto es
bc:
	ee = 0
	m.StepsLeft = b - 1
	lf = Fn8618(m, c, br, ee, ee)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		e = br
		f = G
		g = bq
		h = l
		i = c
		j = o
		k = 22
		goto a
	}
	ab = lf
	goto bd
be:
	aJ = bq
	goto bf
bh:
	m.StepsLeft = b - 1
	lk = Fn5894(m, ab)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		e = ab
		f = G
		g = aJ
		h = l
		i = c
		j = o
		k = 23
		goto a
	}
	eg = lk
	goto bi
bj:
	eh = base.B2i32(G < bs)
	if G < bs {
		cx = eh
		bz = G
		v = aJ
		w = l
		x = o
		goto x
	}
	ei = eh
	goto bk
bl:
	lo = m.G0
	ej = 16
	cs = lo - ej
	m.G0 = cs
	ek = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = ek
	lp = *(*int32)(unsafe.Add(a, uint32(ek+8)))
	m.StepsLeft = b - 1
	lq = Fn8581(m, lp)
	a = m.M
	b = m.StepsLeft
	m.G0 = cs + ej
	m.G0 = B + 16
	if lq != 0 {
		goto et
	}
	el = l
eu:
	m.StepsLeft = b
	return el
et:
	el = 2
	goto eu
bn:
	es = 1
	m.StepsLeft = b - 1
	Fn8594(m, ac, es, 2)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == es {
		e = em
		f = en
		g = eo
		h = ep
		i = eq
		j = er
		k = 24
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1684(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bZ, b0, b1, b2, b3, i, b4, b5, b6, b7, b8, g, j, k, aj int32
	var A, b9, ca, cb, cc, cd, ce, cf, t, cg, ch, l, ci, ak, cj, al int32
	var ck, cl, u, cm, am, an, cn, B, ao, ap, aq, co, ar, cp, cq, C int32
	var cr, cs, ct, n, cu, as, cv, cw, at, cx, v, cy, au, w, cz, D int32
	var av, E, aw, cA, ax, h, ay, cB, az, cC, F, cD, cE, cF, cG, cH int32
	var aA, G, H, cI, I, aB, J, cJ, K, L, x, N, aC, aD, y, O int32
	var cK, cL, P, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, Q, R, S, aU, aV, aW, aX, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, c, a7, a8, d, a9, ba, e, bb, bc, f, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, U, V, W, bA, bB, bC, bD, bE, bF, bG, bH int32
	var X, Y, Z, bI, bJ, bK, bL, bM, bN, bO, aa, ab, ac, bP, bQ, bR int32
	var bS, bT, bU, ad, ae, af, bV, bW, z, o, bX, bY, cM, cN, cO, ag int32
	var ah, ai, cP, cQ, cR, cS, cT, cU, p, cV, cW, cX int32
	var cY, cZ, c0, c1, q, r int64
	_, _, _ = cE, cK, cM
	s = 0
	bZ = m.G1
	if bZ == 2 {
		goto d
	}
	g = l0
	j = l1
	k = s
	aj = s
	A = s
e:
	b9 = m.G1
	if b9 == 2 {
		goto f
	}
	t = s
g:
	cg = m.G1
	if cg == 0 {
		goto h
	}
	l = aj
i:
	ci = m.G1
	if l != 0 {
		goto j
	}
	ak = 1
k:
	if ak != 0 {
		goto l
	}
	an = l
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	ap = an
o:
	aq = ap
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	ar = aq
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	C = ar
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	n = C
v:
	cu = m.G1
	if n != 0 {
		goto w
	}
	as = 1
x:
	if as == 0 {
		w = n
		goto b
	}
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
	v = n
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	w = v
b:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	av = k
C:
	E = av
	aw = w
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	h = E
	ay = aw
F:
	cB = m.G1
	if cB == 0 {
		goto G
	}
	F = ay
H:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(t == 2) != 0 {
		goto I
	}
J:
	cG = m.G1
	if cG != 0 {
		goto K
	}
	cH = *(*int32)(unsafe.Add(a, _consts[23]))
	aA = cH
L:
	G = h
	H = aA
c:
	cI = m.G1
	if cI != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = H
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(I)
	*(*int32)(unsafe.Add(a, _consts[23])) = I
	aB = I
N:
	J = aB
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
d:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = b4
	j = b8
	k = b5
	aj = b6
	A = b7
	goto e
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ai
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = A
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 20
	m.StepsLeft = b
	return
f:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	t = cf
	goto g
h:
	ch = *(*int32)(unsafe.Add(a, _consts[20]))
	l = ch
	goto i
j:
	ak = ci
	goto k
l:
	cj = m.G1
	al = 0
	if base.B2i32(cj == al)|base.B2i32(t == al) != 0 {
		goto R
	}
	u = l
S:
	cm = m.G1
	if u != 0 {
		goto T
	}
	am = 1
U:
	if am == 0 {
		aq = u
		goto p
	}
	an = u
	goto m
R:
	m.StepsLeft = b - 1
	ck = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ag = k
		ah = l
		ai = 0
		goto a
	}
	u = ck
	goto S
T:
	am = cm
	goto U
n:
	B = base.B2i32(g <= 0)
	if j != 0 {
		goto V
	}
	ao = 1
W:
	if ao == 0 {
		ar = B
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	ap = B
	goto o
V:
	ao = B
	goto W
q:
	m.StepsLeft = b
	return
s:
	cq = *(*int32)(unsafe.Add(a, _consts[21]))
	C = base.B2i32(cq == 0)
	goto t
u:
	if C != 0 {
		ct = *(*int32)(unsafe.Add(a, _consts[20]))
		n = ct
		goto v
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	J = cs
	goto O
w:
	as = cu
	goto x
y:
	m.StepsLeft = b - 1
	cw = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	at = 1
	cx = m.G1
	if cx == at {
		ag = k
		ah = n
		ai = at
		goto a
	}
	v = cw
	goto z
A:
	au = base.B2i32(v == 0)
	if v == 0 {
		w = au
		goto b
	}
	cY = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[31])) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[21])) = cZ
	E = k
	aw = au
	goto D
B:
	c0 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[21])) = c0
	c1 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[31])) = c1
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	if D != 0 {
		h = D
		ay = w
		goto F
	}
	av = D
	goto C
E:
	q = 0
	*(*int64)(unsafe.Add(a, _consts[23])) = q
	*(*int64)(unsafe.Add(a, _consts[33])) = q
	*(*int64)(unsafe.Add(a, _consts[25])) = q
	*(*int64)(unsafe.Add(a, _consts[30])) = q
	*(*int64)(unsafe.Add(a, _consts[24])) = q
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ax
	G = E
	H = ax
	goto c
G:
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	if az == 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(h)+56))
		F = cC
		goto H
	}
	r = 0
	*(*int64)(unsafe.Add(a, _consts[28])) = r
	*(*int64)(unsafe.Add(a, _consts[37])) = r
	*(*int64)(unsafe.Add(a, _consts[29])) = r
	*(*int64)(unsafe.Add(a, _consts[34])) = r
	*(*int64)(unsafe.Add(a, _consts[26])) = r
	*(*int32)(unsafe.Add(a, _consts[24])) = az
	G = h
	H = 0
	goto c
I:
	m.StepsLeft = b - 1
	cE = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, h, 44, 18698060)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ag = h
		ah = F
		ai = 2
		goto a
	}
	goto J
K:
	aA = A
	goto L
M:
	aB = G
	goto N
P:
	K = J & 255
	if uint32(K) < uint32(g) {
		goto X
	}
	o = g
	bX = j
	bY = K
Y:
	if o != 0 {
		goto Z
	}
aa:
	cM = 18698172
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	cO = cN - o
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(cO)
	goto Q
X:
	L = g
	x = j
	N = K
	aC = base.B2i32(J&255 == 0)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC&1 == 0 {
		goto ac
	}
	y = L
	O = x
ad:
	cK = 18698092
	cL = *(*int32)(unsafe.Add(a, _consts[23]))
	P = cL + 1
	*(*int32)(unsafe.Add(a, _consts[23])) = P
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
	aG = *(*int32)(unsafe.Add(a, _consts[25]))
	aH = *(*int32)(unsafe.Add(a, _consts[26]))
	aI = *(*int32)(unsafe.Add(a, _consts[27]))
	aJ = *(*int32)(unsafe.Add(a, _consts[28]))
	aK = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = *(*int32)(unsafe.Add(a, _consts[30]))
	aM = *(*int32)(unsafe.Add(a, _consts[31]))
	aN = *(*int32)(unsafe.Add(a, _consts[32]))
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	aR = *(*int32)(unsafe.Add(a, _consts[36]))
	aS = *(*int32)(unsafe.Add(a, _consts[37]))
	aT = P
	Q = aE
	R = aH
	S = aL
	aU = aO
	aV = aS
	aW = aF
	aX = aG
	T = aP
	aY = aI
	aZ = aJ
	a0 = aK
	a1 = aM
	a2 = aR
	a3 = aN
	a4 = aQ
	a5 = 10
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = Q + aW
	c = 16
	a7 = base.I32_rotl(a6^aT, c)
	a8 = aX + a7
	d = 12
	a9 = base.I32_rotl(a8^Q, d)
	ba = a9 + a6
	e = 8
	bb = base.I32_rotl(a7^ba, e)
	bc = a8 + bb
	f = 7
	bd = base.I32_rotl(bc^a9, f)
	be = T + a4
	bf = base.I32_rotl(be^a2, c)
	bg = aV + bf
	bh = base.I32_rotl(bg^T, d)
	bi = bh + be
	bj = bd + bi
	bk = S + a1
	bl = base.I32_rotl(bk^a3, c)
	bm = aU + bl
	bn = base.I32_rotl(bm^S, d)
	bo = bn + bk
	bp = base.I32_rotl(bo^bl, e)
	bq = base.I32_rotl(bj^bp, c)
	br = R + aY
	bs = base.I32_rotl(br^aZ, c)
	bt = a0 + bs
	bu = base.I32_rotl(bt^R, d)
	bv = bu + br
	bw = base.I32_rotl(bv^bs, e)
	bx = bw + bt
	by = bq + bx
	bz = base.I32_rotl(bd^by, d)
	U = bj + bz
	V = base.I32_rotl(U^bq, e)
	W = by + V
	bA = base.I32_rotl(bz^W, f)
	bB = base.I32_rotl(bf^bi, e)
	bC = bg + bB
	bD = base.I32_rotl(bC^bh, f)
	bE = bo + bD
	bF = base.I32_rotl(bE^bw, c)
	bG = bc + bF
	bH = base.I32_rotl(bG^bD, d)
	X = bE + bH
	Y = base.I32_rotl(X^bF, e)
	Z = bG + Y
	bI = base.I32_rotl(Z^bH, f)
	bJ = bm + bp
	bK = base.I32_rotl(bJ^bn, f)
	bL = bv + bK
	bM = base.I32_rotl(bL^bb, c)
	bN = bC + bM
	bO = base.I32_rotl(bK^bN, d)
	aa = bL + bO
	ab = base.I32_rotl(aa^bM, e)
	ac = bN + ab
	bP = base.I32_rotl(bO^ac, f)
	bQ = base.I32_rotl(bu^bx, f)
	bR = ba + bQ
	bS = base.I32_rotl(bR^bB, c)
	bT = bJ + bS
	bU = base.I32_rotl(bQ^bT, d)
	ad = bR + bU
	ae = base.I32_rotl(ad^bS, e)
	af = bT + ae
	bV = base.I32_rotl(bU^af, f)
	bW = a5 - 1
	if bW != 0 {
		aT = ab
		Q = bA
		R = bV
		S = bP
		aU = af
		aV = ac
		aW = ad
		aX = Z
		T = bI
		aY = aa
		aZ = Y
		a0 = W
		a1 = X
		a2 = ae
		a3 = V
		a4 = U
		a5 = bW
		goto ae
	}
	z = 64
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(z)
	*(*int32)(unsafe.Add(a, _consts[38])) = ae + aR
	*(*int32)(unsafe.Add(a, _consts[39])) = V + aN
	*(*int32)(unsafe.Add(a, _consts[40])) = Y + aJ
	*(*int32)(unsafe.Add(a, _consts[41])) = ab + P
	*(*int32)(unsafe.Add(a, _consts[42])) = aS + ac
	*(*int32)(unsafe.Add(a, _consts[43])) = af + aO
	*(*int32)(unsafe.Add(a, _consts[44])) = W + aK
	*(*int32)(unsafe.Add(a, _consts[45])) = Z + aG
	*(*int32)(unsafe.Add(a, _consts[46])) = bI + aP
	*(*int32)(unsafe.Add(a, _consts[47])) = bP + aL
	*(*int32)(unsafe.Add(a, _consts[48])) = bV + aH
	*(*int32)(unsafe.Add(a, _consts[49])) = bA + aE
	*(*int32)(unsafe.Add(a, _consts[50])) = U + aQ
	*(*int32)(unsafe.Add(a, _consts[51])) = X + aM
	*(*int32)(unsafe.Add(a, _consts[52])) = aa + aI
	*(*int32)(unsafe.Add(a, _consts[53])) = ad + aF
	if z < y {
		L = y
		x = O
		N = z
		aC = 0
		goto ab
	}
	o = y
	bX = O
	bY = z
	goto Y
ac:
	if N != 0 {
		goto af
	}
ag:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	y = L - aD
	O = aD + x
	goto ad
af:
	base.MemoryCopy(m, x, int32(18698108), N)
	goto ag
Z:
	base.MemoryCopy(m, bX, bY-o+18698108, o)
	goto aa
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dm, dn, do, dp, dq, p, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, d, S, ap, bz, b9, ca, aM, aN, aO, aP, aQ, aR, dD int32
	var dE, dF, dG, dH, dI, dJ, f, dK, dL, cb, aq, c, dM, aS, cc, cd int32
	var ce, cf, cg, ch, ci, g, bA, aT, cj, ck, e, bB, l, bC, bD, dN int32
	var cl, bE, aU, dO, cm, q, ar, H, as, cn, co, cp, dP, cq, cr, j int32
	var n, k, dQ, cs, ct, bF, dR, dS, aV, F, dT, aW, dU, cu, cv, dV int32
	var cw, dW, aX, dX, dY, cx, dZ, aY, d0, d1, d2, d3, aZ, I, d4, d5 int32
	var d6, o, d7, d8, cy, d9, cz, ea, cA, bG, bH, bI, eb, a0, cB, cC int32
	var cD, cE, bJ, bK, bL, bM, bN, ec, cF, at, T, bO, a1, a2, a3, au int32
	var ed, av, bP, cG, cH, bQ, cI, ee, bR, bS, bT, cJ, cK, cL, bU, bV int32
	var bW, bX, bY, bZ, ef, cM, a4, K, a5, a6, a7, a8, a9, ba, eg, cN int32
	var eh, cO, b0, U, L, V, W, X, Y, Z, aa, ei, cP, cQ, bb, ej int32
	var ek, el, aw, ax, N, ay, az, aA, aB, aC, aD, em, en, bc, eo, ep int32
	var bd, eq, er, es, b1, et, eu, ev, ew, ex, cR, cS, cT, b2, ey, ez int32
	var be, eA, eB, aE, ab, ac, O, ad, P, ae, af, ag, ah, eC, bf, eD int32
	var eE, eF, h, Q, cU, cV, J, ai, aj, ak, al, am, eG, cW, bg, i int32
	var eH, bh, eI, eJ, eK, cX, eL, cY, cZ, c0, bi, eM, eN, eO, aF, eP int32
	var eQ, bj, eR, eS, bk, eT, eU, eV, b3, eW, eX, eY, eZ, e0, c1, c2 int32
	var c3, b4, e1, e2, bl, e3, e4, aG, an, ao, e5, bm, e6, e7, e8, e9 int32
	var c4, c5, c6, b5, c7, b6, c8, bn, c9, da, db, b7, dc, fa, dd, aH int32
	var bo, aI, aJ, bp, R, bq, aK, br, bs, bt, aL, bu, fb, fc, de, fd int32
	var df, b8, dg, dh, di, fe, bv, bw, bx, by, ff, fg, dj, dk, dl, fh int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, fi, fj, fk int32
	var fl, fm, fn, E, fo, fp, fq int32
	_, _, _, _ = eu, ew, eX, eZ
	G = 0
	dm = m.G1
	if dm == 2 {
		goto k
	}
	d = l0
	S = l1
	ap = l2
	bz = G
	b9 = G
	ca = G
	aM = G
	aN = G
	aO = G
	aP = G
	aQ = G
	aR = G
l:
	dD = m.G1
	if dD == 2 {
		goto m
	}
	f = G
n:
	dK = m.G1
	if dK == 0 {
		goto o
	}
	aq = b9
	c = ca
p:
	dM = m.G1
	if dM == 0 {
		goto q
	}
	cf = bz
	cg = aq
	ch = aM
	ci = aO
	g = aQ
r:
	bA = S
	aT = ap
	cj = cf
	ck = cg
	e = ch
	bB = aN
	l = ci
	bC = aP
	bD = aR
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto t
	}
	bE = cj
	aU = ck
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	cm = aU
w:
	q = bA
	ar = aT
	H = bE
	as = cm
	cn = bB
	co = bC
	cp = bD
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto y
	}
	j = cn
	n = co
	k = cp
z:
	dQ = m.G1
	if dQ == 0 {
		goto A
	}
	aV = ar
	F = as
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	aW = aV
D:
	dU = m.G1
	cu = 0
	if base.B2i32(dU == cu)|base.B2i32(f == cu) != 0 {
		goto E
	}
F:
	cw = aW
G:
	dW = m.G1
	if dW != 0 {
		goto H
	}
	aX = c + 32
I:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
	aY = aX
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	aZ = q
	I = aY
M:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
O:
	d6 = m.G1
	if d6 == 0 {
		goto P
	}
	bG = aZ
	bH = I
	bI = F
Q:
	eb = m.G1
	if eb == 0 {
		goto R
	}
	cD = j
	cE = n
S:
	bJ = bG
	bK = bH
	bL = bI
	bM = cD
	bN = cE
T:
	ec = m.G1
	if ec == 0 {
		goto U
	}
	at = bJ
	T = bK
	bO = H
	a1 = bL
	a2 = bM
	a3 = bN
	au = k
f:
	ed = m.G1
	if ed == 0 {
		goto V
	}
	bU = bO
	bV = a1
	bW = e
	bX = a2
	bY = l
	bZ = a3
W:
	ef = m.G1
	if ef == 0 {
		aH = d
		bo = at
		aI = T
		aJ = bU
		bp = bV
		R = c
		bq = f
		aK = bW
		br = bX
		bs = bY
		bt = bZ
		aL = g
		bu = au
		goto d
	}
	cM = at
	a4 = T
	K = bU
	a5 = bV
	a6 = bW
	a7 = bX
	a8 = bY
	a9 = bZ
	ba = au
X:
	eg = m.G1
	if eg == 0 {
		goto Y
	}
	b0 = cM
	U = a4
	L = K
	V = a5
	W = a6
	X = a7
	Y = a8
	Z = a9
	aa = ba
g:
	ei = m.G1
	if ei == 0 {
		goto Z
	}
	bb = b0
aa:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	el = m.G1
	if el == 0 {
		aE = d
		ab = bb
		ac = U
		O = L
		ad = V
		P = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		goto b
	}
	aw = bb
	ax = U
	N = L
	ay = V
	az = W
	aA = X
	aB = Y
	aC = Z
	aD = aa
h:
	em = m.G1
	if em == 0 {
		goto ad
	}
	bc = d
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	bd = bc
ag:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
	b1 = ay
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	cS = bd
ak:
	cT = cS
	b2 = b1
al:
	ey = m.G1
	if ey == 0 {
		goto am
	}
	be = cT
an:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 5) != 0 {
		goto ao
	}
ap:
	aE = be
	ab = aw
	ac = ax
	O = N
	ad = b2
	P = az
	ae = aA
	af = aB
	ag = aC
	ah = aD
b:
	eC = m.G1
	if eC != 0 {
		goto aq
	}
	bf = c + 32
ar:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 6) != 0 {
		goto as
	}
at:
	eF = m.G1
	if eF == 0 {
		df = O
		b8 = c
		dg = P
		dh = g
		goto au
	}
	h = bf
	Q = ab
	cU = ac
	cV = O
	J = ad
	ai = P
	aj = ae
	ak = af
	al = ag
	am = ah
av:
	eG = m.G1
	if eG == 0 {
		goto aw
	}
	bg = cU
	i = cV
ax:
	eH = m.G1
	if eH == 0 {
		goto ay
	}
	bh = bg
az:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	bi = bh
aB:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 7) != 0 {
		goto aC
	}
aD:
	eO = m.G1
	if eO == 0 {
		aG = h
		an = bi
		ao = J
		goto c
	}
	aF = bi
i:
	eP = m.G1
	if eP == 0 {
		goto aE
	}
	bj = h
aF:
	eR = m.G1
	if eR == 0 {
		goto aG
	}
	bk = bj
aH:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 8) != 0 {
		goto aI
	}
	b3 = J
aJ:
	eW = m.G1
	if eW == 0 {
		goto aK
	}
	c2 = bk
aL:
	c3 = c2
	b4 = b3
aM:
	e1 = m.G1
	if e1 == 0 {
		goto aN
	}
	bl = c3
aO:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 9) != 0 {
		goto aP
	}
aQ:
	aG = bl
	an = aF
	ao = b4
c:
	e5 = m.G1
	if e5 != 0 {
		goto aR
	}
	bm = c + 32
aS:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 10) != 0 {
		goto aT
	}
aU:
	e8 = m.G1
	if e8 == 0 {
		goto aV
	}
	c4 = bm
	c5 = Q
	c6 = an
	b5 = i
	c7 = ao
	b6 = c
	c8 = f
	bn = ai
	c9 = aj
	da = ak
	db = al
	b7 = g
	dc = am
aW:
	fa = m.G1
	dd = 0
	if base.B2i32(fa == dd)&base.B2i32(dd <= bn) != 0 {
		bv = b5
		bw = b6
		bx = bn
		by = b7
		goto e
	}
	aH = c4
	bo = c5
	aI = c6
	aJ = b5
	bp = c7
	R = b6
	bq = c8
	aK = bn
	br = c9
	bs = da
	bt = db
	aL = b7
	bu = dc
d:
	fb = m.G1
	if fb == 0 {
		goto aX
	}
aY:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(bq == 11) != 0 {
		goto aZ
	}
a0:
	df = aJ
	b8 = R
	dg = aK
	dh = aL
au:
	di = 0
	fe = m.G1
	if fe == di {
		dk = b8
		dl = di
		goto a1
	}
	bv = df
	bw = b8
	bx = dg
	by = dh
e:
	ff = m.G1
	if ff != 0 {
		goto a2
	}
	fg = *(*int32)(unsafe.Add(a, uint32(by+bx<<4)+4))
	dj = fg
a3:
	dk = bw
	dl = dj
a1:
	fh = m.G1
	if fh == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 48
	dq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	du = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+36))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+40))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+44))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = dr
	S = dC
	ap = ds
	bz = dt
	b9 = du
	ca = dv
	aM = dw
	aN = dx
	aO = dy
	aP = dz
	aQ = dA
	aR = dB
	goto l
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = D
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = C
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 48
	m.StepsLeft = b
	return 0
m:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	f = dJ
	goto n
o:
	dL = m.G0
	cb = dL - 336
	m.G0 = cb
	aq = base.B2i32(ap == 0)
	c = cb
	goto p
q:
	if aq != 0 {
		aH = d
		bo = S
		aI = ap
		aJ = bz
		bp = aq
		R = c
		bq = f
		aK = aM
		br = aN
		bs = aO
		bt = aP
		aL = aQ
		bu = aR
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aS <= 0 {
		aH = d
		bo = S
		aI = ap
		aJ = aS
		bp = aq
		R = c
		bq = f
		aK = aM
		br = aN
		bs = aO
		bt = aP
		aL = aQ
		bu = aR
		goto d
	}
	cc = aS - 1
	cd = cc << 4
	ce = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cf = aS
	cg = cd
	ch = cc
	ci = cd + ce
	g = ce
	goto r
t:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = cl
	aU = base.B2i32(cl == 0)
	goto u
v:
	if aU != 0 {
		at = bA
		T = aT
		bO = bE
		a1 = aU
		a2 = bB
		a3 = bC
		au = bD
		goto f
	}
	cm = aT
	goto w
y:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	j = cq
	n = cr
	k = base.B2i32(cq != cr)
	goto z
A:
	if k != 0 {
		bG = q
		bH = ar
		bI = as
		goto Q
	}
	if j != 0 {
		bJ = q
		bK = ar
		bL = as
		bM = j
		bN = n
		goto T
	}
	cs = base.B2i32(e != 1)
	if e != 1 {
		c4 = d
		c5 = q
		c6 = ar
		b5 = H
		c7 = cs
		b6 = c
		c8 = f
		bn = e
		c9 = j
		da = l
		db = n
		b7 = g
		dc = k
		goto aW
	}
	ct = c + 32
	bF = 0
	base.MemoryFill(m, ct|4, bF, int32(128))
	base.MemoryFill(m, c+236, bF, int32(100))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	dR = *(*int32)(unsafe.Add(a, uint32(q)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = dR
	*(*int32)(unsafe.Add(a, uint32(q)+288)) = ct
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	aV = base.B2i32(dS == bF)
	F = cs
	goto B
C:
	if aV != 0 {
		cw = aV
		goto G
	}
	aW = c + 32
	goto D
E:
	cv = 0
	m.StepsLeft = b - 1
	Fn1718(m, aW, 16779118, cv)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		r = d
		s = q
		t = aW
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = cv
		goto a
	}
	goto F
H:
	aX = cw
	goto I
J:
	m.StepsLeft = b - 1
	dY = Fn1735(m, aX)
	a = m.M
	b = m.StepsLeft
	cx = 1
	dZ = m.G1
	if dZ == cx {
		r = d
		s = q
		t = aX
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = cx
		goto a
	}
	aY = dY
	goto K
L:
	d1 = base.B2i32(aY == 0)
	if aY == 0 {
		h = d
		Q = q
		cU = d1
		cV = H
		J = F
		ai = e
		aj = j
		ak = l
		al = n
		am = k
		goto av
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = d3
	I = c + 16
	goto M
N:
	m.StepsLeft = b - 1
	Fn1730(m, d, aZ, 16819530, I)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		r = d
		s = aZ
		t = I
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = 2
		goto a
	}
	goto O
P:
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d7 = base.B2i32(o == 0)
	if o == 0 {
		aE = d
		ab = d7
		ac = I
		O = o
		ad = F
		P = e
		ae = j
		af = l
		ag = n
		ah = k
		goto b
	}
	d8 = base.B2i32(d == 0)
	if d == 0 {
		aw = d8
		ax = I
		N = o
		ay = F
		az = e
		aA = j
		aB = l
		aC = n
		aD = k
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+380))
	d9 = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		b0 = d9
		U = I
		L = o
		V = F
		W = e
		X = j
		Y = l
		Z = n
		aa = k
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+372))
	ea = base.B2i32(uint32(o) < uint32(cz))
	if uint32(o) < uint32(cz) {
		cM = ea
		a4 = I
		K = o
		a5 = F
		a6 = e
		a7 = j
		a8 = l
		a9 = n
		ba = k
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = o
	aE = d
	ab = cA
	ac = I
	O = o
	ad = F
	P = e
	ae = j
	af = l
	ag = n
	ah = k
	goto b
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[58]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))))
	cC = base.B2i32(a0 != cB)
	if a0 != cB {
		at = bG
		T = bH
		bO = H
		a1 = bI
		a2 = cC
		a3 = a0
		au = k
		goto f
	}
	cD = cC
	cE = a0
	goto S
U:
	cF = 1
	q = bJ
	ar = bK
	H = H + cF
	as = bL + cF
	cn = bM
	co = bN
	cp = k
	goto x
V:
	if e != 0 {
		bR = a1
		bS = a2
		bT = a3
		goto j
	}
	av = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[59]))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(T+av))))
	cH = base.B2i32(bP != cG)
	if cH == 0 {
		goto a6
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[58]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[58]))))
	ee = base.B2i32(bQ != cI)
	if bQ != cI {
		bR = ee
		bS = bQ
		bT = cH
		goto j
	}
a7:
	av = av + 1
	goto a5
j:
	cJ = l - 16
	cK = base.B2i32(0 < e)
	cL = e - 1
	if 0 < e {
		bA = at
		aT = T
		cj = cK
		ck = bR
		e = cL
		bB = bS
		l = cJ
		bC = bT
		bD = au
		goto s
	}
	bU = cK
	bV = bR
	bW = cL
	bX = bS
	bY = cJ
	bZ = bT
	goto W
a6:
	if bP != 0 {
		goto a7
	}
	bv = av
	bw = c
	bx = 0
	by = g
	goto e
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+376))
	eh = base.B2i32(uint32(K) < uint32(cN))
	if uint32(K) < uint32(cN) {
		b0 = eh
		U = a4
		L = K
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = K
	aE = d
	ab = cO
	ac = a4
	O = K
	ad = a5
	P = a6
	ae = a7
	af = a8
	ag = a9
	ah = ba
	goto b
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+552))
	cQ = base.B2i32(cP == 0)
	if cP == 0 {
		aw = cQ
		ax = U
		N = L
		ay = V
		az = W
		aA = X
		aB = Y
		aC = Z
		aD = aa
		goto h
	}
	bb = cQ
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1656(m, d, L)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		r = d
		s = bb
		t = U
		u = L
		v = V
		w = c
		x = W
		y = X
		z = Y
		A = Z
		B = g
		C = aa
		D = 3
		goto a
	}
	goto ac
ad:
	en = *(*int32)(unsafe.Add(a, _consts[60]))
	bc = base.B2i32(en == 0)
	goto ae
af:
	if bc != 0 {
		cT = bc
		b2 = ay
		goto al
	}
	ep = *(*int32)(unsafe.Add(a, _consts[61]))
	bd = ep
	goto ag
ah:
	m.StepsLeft = b - 1
	er = m.T0[bd].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		r = bd
		s = aw
		t = ax
		u = N
		v = ay
		w = c
		x = az
		y = aA
		z = aB
		A = aC
		B = g
		C = aD
		D = 4
		goto a
	}
	b1 = er
	goto ai
aj:
	eu = 18697960
	ev = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ev - b1
	ew = 18697996
	ex = *(*int32)(unsafe.Add(a, _consts[63]))
	cR = ex - 1
	*(*int32)(unsafe.Add(a, _consts[63])) = cR
	cS = cR
	goto ak
am:
	ez = *(*int32)(unsafe.Add(a, _consts[64]))
	be = ez
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		r = be
		s = aw
		t = ax
		u = N
		v = b2
		w = c
		x = az
		y = aA
		z = aB
		A = aC
		B = g
		C = aD
		D = 5
		goto a
	}
	goto ap
aq:
	bf = aE
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1736(m, bf)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		r = bf
		s = ab
		t = ac
		u = O
		v = ad
		w = c
		x = P
		y = ae
		z = af
		A = ag
		B = g
		C = ah
		D = 6
		goto a
	}
	goto at
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = base.B2i32(cW == 0)
	i = cW
	goto ax
ay:
	if bg != 0 {
		aG = h
		an = bg
		ao = J
		goto c
	}
	bh = base.B2i32(h == 0)
	goto az
aA:
	if bh != 0 {
		aF = bh
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(eJ) <= uint32(i) {
		goto a8
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(eK) <= uint32(i) {
		goto a9
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(i) < uint32(eL)) {
		cY = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(i))) = cY
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = i
		aG = h
		an = cY
		ao = J
		goto c
	}
a8:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+552))
	c0 = base.B2i32(cZ == 0)
	if cZ == 0 {
		aF = c0
		goto i
	}
	bi = c0
	goto aB
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = i
	aG = h
	an = cX
	ao = J
	goto c
aC:
	m.StepsLeft = b - 1
	Fn1656(m, h, i)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		r = h
		s = Q
		t = bi
		u = i
		v = J
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 7
		goto a
	}
	goto aD
aE:
	eQ = *(*int32)(unsafe.Add(a, _consts[60]))
	bj = base.B2i32(eQ == 0)
	goto aF
aG:
	if bj != 0 {
		c3 = bj
		b4 = J
		goto aM
	}
	eS = *(*int32)(unsafe.Add(a, _consts[61]))
	bk = eS
	goto aH
aI:
	m.StepsLeft = b - 1
	eU = m.T0[bk].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		r = bk
		s = Q
		t = aF
		u = i
		v = J
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 8
		goto a
	}
	b3 = eU
	goto aJ
aK:
	eX = 18697960
	eY = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = eY - b3
	eZ = 18697996
	e0 = *(*int32)(unsafe.Add(a, _consts[63]))
	c1 = e0 - 1
	*(*int32)(unsafe.Add(a, _consts[63])) = c1
	c2 = c1
	goto aL
aN:
	e2 = *(*int32)(unsafe.Add(a, _consts[64]))
	bl = e2
	goto aO
aP:
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		r = bl
		s = Q
		t = aF
		u = i
		v = b4
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 9
		goto a
	}
	goto aQ
aR:
	bm = aG
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1736(m, bm)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		r = bm
		s = Q
		t = an
		u = i
		v = ao
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 10
		goto a
	}
	goto aU
aV:
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bv = i
	bw = c
	bx = 1
	by = e9
	goto e
aX:
	*(*int32)(unsafe.Add(a, uint32(R))) = aI
	goto aY
aZ:
	de = 1
	m.StepsLeft = b - 1
	Fn1730(m, aH, de, 16814054, R)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == de {
		r = aH
		s = bo
		t = aI
		u = aJ
		v = bp
		w = R
		x = aK
		y = br
		z = bs
		A = bt
		B = aL
		C = bu
		D = 11
		goto a
	}
	goto a0
a2:
	dj = bv
	goto a3
a4:
	m.G0 = dk + 336
	m.StepsLeft = b
	return dl
}
func Fn1842(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bH, bI, bJ, bK, bL, d, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, b, i, am, an, ao, ap, aq, ar, as, at, au, av, bY int32
	var bZ, b0, b1, b2, b3, b4, X, b5, b6, E, b7, aw, b8, b9, ca, cb int32
	var cc, cd, ce, cf, F, f, G, u, H, k, I, J, K, L, cg, ax int32
	var ch, ci, Y, ay, az, Z, cj, ck, aa, ab, N, cl, aA, aB, aC, cm int32
	var cn, aD, aE, ac, aF, co, aG, cp, aH, cq, cr, aI, aJ, cs, aK, O int32
	var aL, l, aM, P, aN, aO, ct, aP, cu, cv, aQ, cw, v, cx, cy, aR int32
	var ad, aS, ae, aT, af, aU, ag, cz, cA, cB, cC, cD, aV, aW, A, aX int32
	var aY, aZ, a0, a1, a2, g, a3, Q, R, a4, a5, a6, a7, B, a8, a9 int32
	var ba, bb, bc, bd, h, be, n, bf, bg, cE, cF, bh, cG, cH, bi, bj int32
	var bk, bl, bm, bn, bo, bp, cI, cJ, cK, cL, cM, cN, e, cO, cP, cQ int32
	var C, cR, cS, cT, cU, cV, ah, ai, aj, ak, al, cW, w, o, bq, p int64
	var q, br, r, s, bs, D, x, bt, bu, bv, bw, bx, t, S, T, U int64
	var V, by, y, bz, z, bA, W, bB, bC, bD, bE, bF, bG int64
	_ = co
	j = 0
	C = 0
	bH = m.G1
	if bH == 2 {
		goto l
	}
	b = l0
	i = l1
	am = j
	an = j
	ao = j
	ap = j
	aq = j
	ar = j
	as = j
	at = j
	au = j
	av = j
	ah = C
	ai = C
	aj = C
	ak = C
	al = C
m:
	bY = m.G1
	if bY == 2 {
		goto n
	}
	X = j
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	F = am
	f = an
	G = ao
	u = ap
	H = aq
	k = ar
	I = as
	J = at
	K = au
	L = av
q:
	cg = m.G1
	ax = 0
	if base.B2i32(cg == ax)|base.B2i32(X == ax) != 0 {
		goto r
	}
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	O = i
	aL = F
	l = G
	aM = H
	P = I
	aN = K
	aO = L
	t = ah
	S = ai
	T = aj
	U = ak
	V = al
u:
	ct = m.G1
	if O != 0 {
		goto v
	}
	aP = 1
w:
	if aP != 0 {
		goto x
	}
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
b:
	cB = m.G1
	if cB == 0 {
		goto A
	}
c:
	cD = m.G1
	if cD == 0 {
		goto B
	}
a:
	cF = m.G1
	if cF == 0 {
		goto C
	}
D:
	m.StepsLeft = c
	return
l:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 88
	bL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	cT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cU = *(*int64)(unsafe.Add(a, uint32(d)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cV = *(*int64)(unsafe.Add(a, uint32(d)+76))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+84))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = bM
	i = bX
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	ar = bS
	as = bT
	at = bU
	au = bV
	av = bW
	ah = cR
	ai = cS
	aj = cT
	ak = cU
	al = cV
	goto m
d:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bD
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bm
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = bG
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = bo
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 88
	m.StepsLeft = c
	return
n:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	X = b4
	goto o
p:
	b6 = m.G0
	E = b6 - 16
	m.G0 = E
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(i)+256)) = aw
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+96))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(i)+220)))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+44))
	F = cb
	f = b9
	G = cd
	u = cf
	H = aw
	k = ca
	I = ce
	J = E
	K = cc
	L = E + 12
	goto q
r:
	m.StepsLeft = c - 1
	Fn1856(m, b, L)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		bi = i
		bj = F
		bk = G
		bl = H
		bm = I
		bn = K
		bo = L
		bC = ah
		bD = ai
		bE = aj
		bF = ak
		bG = al
		bp = 0
		goto d
	}
	goto s
t:
	Y = 0
	ay = u + I
	az = -8
	Z = (G*20 + 7) & az
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if cj == Y {
		aa = H
		goto e
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if ck&2 != 0 {
		aa = 8
		goto e
	}
	cW = *(*int64)(unsafe.Add(a, uint32(f)+120))
	aa = base.I32_wrap_i64(int64(uint64(cW)>>30)) & 8
e:
	ab = base.B2i32(u == Y)&base.B2i32(Y < ay) + ay
	N = K + Z
	w = base.I64_extend_i32_s((F - Z) & az)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	aA = cl&-9 | aa
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+241)))
	if aB != 0 {
		goto E
	}
	ac = ab
F:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(aF)
	o = base.I64_extend_i32_u(ac * 40)
	bq = w - o
	co = base.B2i32(w < o)
	if w < o {
		goto G
	}
	aG = N + base.I32_wrap_i64(bq)
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	if w < o {
		goto I
	}
	p = bq
J:
	q = base.I64_extend_i32_u(k * 40)
	br = p - q
	cp = base.B2i32(p < q)
	if p < q {
		goto K
	}
	aH = base.I32_wrap_i64(br) + N
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	if p < q {
		goto M
	}
	r = br
N:
	cq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = (base.I64_extend_i32_u(cq<<2) + 7) & 8589934584
	bs = r - s
	cr = base.B2i32(r < s)
	if r < s {
		goto O
	}
	aI = base.I32_wrap_i64(bs) + N
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	if r < s {
		goto Q
	}
	D = bs
R:
	aJ = u << 2
	x = (base.I64_extend_i32_u(aJ) + 7) & 8589934584
	cs = base.B2i32(D < x)
	if D < x {
		goto S
	}
	aK = base.I32_wrap_i64(D-x) + N
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	if p < q {
		goto U
	}
	bt = 0
V:
	if w < o {
		goto W
	}
	bu = 0
X:
	if r < s {
		goto Y
	}
	bv = 0
Z:
	if D < x {
		goto aa
	}
	bw = 0
ab:
	bx = bt + bu + bv + bw
	O = base.B2i32(bx == 0)
	aL = cs
	l = ac
	aM = cp
	P = aJ
	aN = cr
	aO = Z
	t = bx
	S = s
	T = x
	U = q
	V = o
	goto u
E:
	aC = aB & 3
	cm = aC | aA&252
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(cm)
	cn = aC<<2 ^ 12
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(cn)
	aD = 10
	if ab <= aD {
		goto ac
	}
	aE = ab
ad:
	ac = aE
	goto F
ac:
	aE = aD
	goto ad
G:
	aG = aF
	goto H
I:
	p = w
	goto J
K:
	aH = 0
	goto L
M:
	r = p
	goto N
O:
	aI = 0
	goto P
Q:
	D = r
	goto R
S:
	aK = 0
	goto T
U:
	bt = q
	goto V
W:
	bu = o
	goto X
Y:
	bv = s
	goto Z
aa:
	bw = x
	goto ab
v:
	aP = ct
	goto w
x:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(X == 1) != 0 {
		goto ae
	}
	v = O
af:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	goto y
ae:
	m.StepsLeft = c - 1
	cv = Fn1677(m, f, t)
	a = m.M
	c = m.StepsLeft
	aQ = 1
	cw = m.G1
	if cw == aQ {
		bi = O
		bj = aL
		bk = l
		bl = aM
		bm = P
		bn = aN
		bo = aO
		bC = t
		bD = S
		bE = T
		bF = U
		bG = V
		bp = aQ
		goto d
	}
	v = cv
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if cy != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aR != 0 {
		ad = aR
		y = t
		goto f
	}
	if uint64(t) < uint64(V) {
		ad = 0
		y = t
		goto f
	}
	by = t - V
	ad = base.I32_wrap_i64(by) + v
	y = by
f:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS != 0 {
		ae = aS
		z = y
		goto g
	}
	if uint64(y) < uint64(U) {
		ae = 0
		z = y
		goto g
	}
	bz = y - U
	ae = base.I32_wrap_i64(bz) + v
	z = bz
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT != 0 {
		af = aT
		W = z
		goto h
	}
	if z < S {
		af = 0
		W = z
		goto h
	}
	bA = z - S
	af = base.I32_wrap_i64(bA) + v
	W = bA
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aU != 0 {
		ag = aU
		goto i
	}
	if W < T {
		ag = 0
		goto i
	}
	ag = base.I32_wrap_i64(W-T) + v
i:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	goto c
z:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if cA == 0 {
		goto c
	}
	goto b
A:
	cC = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
B:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if k <= 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k&3 == 0 {
		goto ah
	}
	aW = k & 3
	A = aV
	aX = aW
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(A+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(A+20))) = f
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(A+16))) = uint16(aY)
	aZ = A + 40
	a0 = aX - aY
	if a0 != 0 {
		A = aZ
		aX = a0
		goto ai
	}
	a1 = aZ
	a2 = k - aW
aj:
	if uint32(k) < 4 {
		goto j
	}
	g = a1
	a3 = a2 + 4
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(g+144))) = Q
	*(*int32)(unsafe.Add(a, uint32(g+140))) = f
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(g+136))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(g+104))) = Q
	*(*int32)(unsafe.Add(a, uint32(g+100))) = f
	*(*uint16)(unsafe.Add(a, uint32(g+96))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(g - -64))) = Q
	*(*int32)(unsafe.Add(a, uint32(g+60))) = f
	*(*uint16)(unsafe.Add(a, uint32(g+56))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(g+24))) = Q
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f
	*(*uint16)(unsafe.Add(a, uint32(g+16))) = uint16(R)
	a4 = 4
	a5 = a3 - a4
	if a4 < a5 {
		g = g + 160
		a3 = a5
		goto ak
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l <= 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = l & 3
	if a7 == 0 {
		goto al
	}
	B = a6
	a8 = a7
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(B+24))) = a9
	*(*int32)(unsafe.Add(a, uint32(B+20))) = f
	*(*uint16)(unsafe.Add(a, uint32(B+16))) = uint16(a9)
	ba = B + 40
	bb = a8 - 1
	if bb != 0 {
		B = ba
		a8 = bb
		goto am
	}
	bc = ba
	bd = l & -4
an:
	if uint32(l) < 4 {
		goto k
	}
	h = bc
	be = bd + 4
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h+144))) = n
	*(*int32)(unsafe.Add(a, uint32(h+140))) = f
	*(*uint16)(unsafe.Add(a, uint32(h+136))) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(h+104))) = n
	*(*int32)(unsafe.Add(a, uint32(h+100))) = f
	*(*uint16)(unsafe.Add(a, uint32(h+96))) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = n
	*(*int32)(unsafe.Add(a, uint32(h+60))) = f
	*(*uint16)(unsafe.Add(a, uint32(h+56))) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(h+24))) = n
	*(*int32)(unsafe.Add(a, uint32(h+20))) = f
	*(*uint16)(unsafe.Add(a, uint32(h+16))) = uint16(n)
	bf = 4
	bg = be - bf
	if bf < bg {
		h = h + 160
		be = bg
		goto ao
	}
k:
	if P == 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	base.MemoryFill(m, cE, int32(0), P)
	goto a
ah:
	a1 = aV
	a2 = k
	goto aj
al:
	bc = a6
	bd = l
	goto an
C:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(cG)
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	cH = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(cH)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	m.G0 = J + 16
	goto D
}
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cs, ct, cu, cv, cw, f, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var c, H, t, o, aT, aU, aV, aW, aX, cG, cH, cI, cJ, cK, cL, cM int32
	var p, cN, aY, aZ, a0, a1, a2, ak, P, a3, a4, a5, a6, a7, al, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, am, an, u int32
	var I, J, cO, cP, Q, cQ, R, cR, cS, v, S, cT, cU, T, cV, bm int32
	var cW, cX, ao, cY, cZ, c0, c1, c2, bn, bo, bp, ap, c3, c4, U, c5 int32
	var bq, c6, aq, ar, as, c7, br, bs, V, bt, W, bu, at, bv, bw, au int32
	var bx, av, by, aw, ax, w, e, q, X, c8, c9, ay, da, bz, K, L int32
	var db, bA, dc, dd, de, df, dg, x, dh, bB, Y, Z, di, bC, dj, dk int32
	var dl, dm, aa, dn, do, dp, bD, dq, i, dr, az, bE, k, d, l, bF int32
	var bG, ab, bH, bI, aA, aB, aC, aD, aE, aF, aG, ac, aH, bJ, bK, bL int32
	var ad, aI, bM, aJ, bN, aK, ae, bO, bP, bQ, bR, N, aL, bS, g, bT int32
	var bU, bV, bW, bX, bY, bZ, af, b0, ag, b1, b2, b3, b4, b5, ah, aM int32
	var b6, aN, b7, aO, aP, b8, b9, ca, cb, aQ, cc, cd, aR, aS, ds, O int32
	var ce, cf, cg, ch, ci, dt, cj, ck, du, y, z, A, B, C, D, E int32
	var dv, dw, dx, dy, dz, dA, h, dB, dC, dD int32
	var cl, dE, dF, ai, aj, cm, cn, j, n, co, r, cp, dG, cq, dH, dI int64
	var cr, F, G int64
	_, _ = cZ, c1
	s = 0
	cl = 0
	cs = m.G1
	if cs == 2 {
		goto f
	}
	c = l0
	H = l1
	t = l2
	o = l3
	aT = s
	aU = s
	aV = s
	aW = s
	aX = s
	ai = cl
	aj = cl
g:
	cG = m.G1
	if cG == 2 {
		goto h
	}
	p = s
i:
	cN = m.G1
	if cN == 0 {
		goto j
	}
	am = aT
	an = aU
	u = aV
	I = aW
	J = aX
k:
	cO = m.G1
	if cO == 0 {
		goto l
	}
	Q = am
m:
	cQ = m.G1
	if cQ == 0 {
		goto n
	}
	v = Q
	S = an
o:
	cT = m.G1
	if cT == 0 {
		goto p
	}
	T = S
q:
	cV = m.G1
	bm = 0
	if base.B2i32(cV == bm)|base.B2i32(p == bm) != 0 {
		goto r
	}
	ao = u
s:
	cY = m.G1
	if cY == 0 {
		goto t
	}
	bo = T
u:
	bp = bo
	ap = ao
v:
	c3 = m.G1
	if c3 == 0 {
		goto w
	}
	U = bp
x:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	aq = v
	ar = U
	as = ap
c:
	c7 = m.G1
	if c7 == 0 {
		goto A
	}
	aw = o
	ax = aq
	w = ar
	e = as
	q = I
	X = J
	j = ai
	n = aj
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	ay = aw
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	K = ay
	L = ax
F:
	db = m.G1
	if K != 0 {
		goto G
	}
	bA = 1
H:
	if bA != 0 {
		goto I
	}
J:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
	x = L
L:
	dh = m.G1
	if dh == 0 {
		goto M
	}
	Y = K
	Z = X
N:
	di = m.G1
	if Y != 0 {
		goto O
	}
	bC = 1
P:
	if bC != 0 {
		goto Q
	}
R:
	dl = m.G1
	if dl == 0 {
		goto S
	}
	aa = Y
T:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(p == 5) != 0 {
		goto U
	}
	bD = aa
V:
	dq = m.G1
	if dq != 0 {
		goto W
	}
	co = base.I64_extend_i32_s(bD)
X:
	i = x
	r = co
d:
	dr = m.G1
	if dr == 0 {
		goto Y
	}
	aR = i
	aS = e
e:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
	ce = aR
	cf = aS
aa:
	cg = ce
	ch = cf
	ci = q
ab:
	dt = m.G1
	if dt == 0 {
		goto ac
	}
	cj = ci
ad:
	ck = cj
ae:
	du = m.G1
	if du == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 52
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dE = *(*int64)(unsafe.Add(a, uint32(f)+36))
	dF = *(*int64)(unsafe.Add(a, uint32(f)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cx
	H = cF
	t = cy
	o = cz
	aT = cA
	aU = cB
	aV = cC
	aW = cD
	aX = cE
	ai = dE
	aj = dF
	goto g
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = E
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = G
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 52
	m.StepsLeft = b
	return 0
h:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	p = cM
	goto i
j:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if aY == 0 {
		goto ag
	}
	aZ = aY
	a0 = 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a2 != 0 {
		aZ = a2
		a0 = a1
		goto ah
	}
	ak = a1
ai:
	P = -1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if a3 != 0 {
		goto aj
	}
	al = P
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if a8 != 0 {
		goto al
	}
	bd = P
am:
	be = -1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if bf != 0 {
		goto an
	}
	bk = be
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+340))
	am = base.B2i32(bd+ak+(bk+al)-bl < -1)
	an = bl
	u = al
	I = 5
	J = ak
	goto k
ag:
	ak = 2
	goto ai
aj:
	a4 = a3
	a5 = P
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = a5 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a7 != 0 {
		a4 = a7
		a5 = a6
		goto ap
	}
	al = a6
	goto ak
al:
	a9 = P
	ba = a8
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = a9 + 1
	bc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bc != 0 {
		a9 = bb
		ba = bc
		goto aq
	}
	bd = bb
	goto am
an:
	bg = be
	bh = bf
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bg + 1
	bj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bj != 0 {
		bg = bi
		bh = bj
		goto ar
	}
	bk = bi
	goto ao
l:
	if am != 0 {
		ck = I
		goto ae
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	Q = base.B2i32(cP == 0)
	goto m
n:
	if Q != 0 {
		aq = Q
		ar = an
		as = u
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cR = base.B2i32(R == 0)
	if R == 0 {
		aq = R
		ar = cR
		as = u
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, _consts[60]))
	v = R
	S = base.B2i32(cS == 0)
	goto o
p:
	if S != 0 {
		bp = S
		ap = u
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, _consts[61]))
	T = cU
	goto q
r:
	m.StepsLeft = b - 1
	cW = m.T0[T].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		y = o
		z = v
		A = T
		B = u
		C = I
		D = J
		F = ai
		G = aj
		E = 0
		goto a
	}
	ao = cW
	goto s
t:
	cZ = 18697960
	c0 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = c0 - ao
	c1 = 18697996
	c2 = *(*int32)(unsafe.Add(a, _consts[63]))
	bn = c2 - 1
	*(*int32)(unsafe.Add(a, _consts[63])) = bn
	bo = bn
	goto u
w:
	c4 = *(*int32)(unsafe.Add(a, _consts[64]))
	U = c4
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c6 = m.G1
	if c6 == bq {
		y = o
		z = v
		A = U
		B = ap
		C = I
		D = J
		F = ai
		G = aj
		E = bq
		goto a
	}
	goto z
A:
	br = 7
	if t <= br {
		goto as
	}
	bs = t
at:
	V = bs & 2147483640
	bt = 65528
	if uint32(V) < uint32(bt) {
		goto au
	}
	W = bt
av:
	bu = 0
	if bu < o {
		goto aw
	}
	at = bu
ax:
	bv = 0
	bw = base.B2i32(V == bv)
	if bw == bv {
		goto ay
	}
	av = at
	by = J
az:
	cm = base.I64_extend_i32_u(W)
	cn = cm * base.I64_extend_i32_u(av)
	aw = base.B2i32(cn != 0)
	ax = av
	w = V
	e = W
	q = bw
	X = by
	j = cn
	n = cm
	goto B
as:
	bs = br
	goto at
au:
	W = V
	goto av
aw:
	at = o
	goto ax
ay:
	au = base.I32_div_u_s(int32(2147418112), W)
	if au < o {
		goto aA
	}
	bx = at
aB:
	av = bx
	by = au
	goto az
aA:
	bx = au
	goto aB
C:
	if aw != 0 {
		ay = base.B2i32(H == 0)
		goto D
	}
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+334)) = uint16(c9)
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 0
	aR = ax
	aS = e
	goto e
E:
	if ay != 0 {
		bz = *(*int32)(unsafe.Add(a, _consts[65]))
		K = base.B2i32(bz == 0)
		L = bz
		goto F
	}
	i = H
	r = j
	goto d
G:
	bA = db
	goto H
I:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 2) != 0 {
		goto aC
	}
aD:
	goto J
aC:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		y = K
		z = L
		A = w
		B = e
		C = q
		D = X
		F = j
		G = n
		E = 2
		goto a
	}
	goto aD
K:
	m.StepsLeft = b - 1
	df = Fn1662(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		y = K
		z = L
		A = w
		B = e
		C = q
		D = X
		F = j
		G = n
		E = 3
		goto a
	}
	x = df
	goto L
M:
	bB = *(*int32)(unsafe.Add(a, _consts[66]))
	Y = base.B2i32(bB == 0)
	Z = bB
	goto N
O:
	bC = di
	goto P
Q:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(p == 4) != 0 {
		goto aE
	}
aF:
	goto R
aE:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		y = Y
		z = x
		A = w
		B = e
		C = q
		D = Z
		F = j
		G = n
		E = 4
		goto a
	}
	goto aF
S:
	if x != 0 {
		dm = *(*int32)(unsafe.Add(a, _consts[61]))
		aa = dm
		goto T
	}
	i = 0
	r = j
	goto d
U:
	m.StepsLeft = b - 1
	do = m.T0[aa].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		y = aa
		z = x
		A = w
		B = e
		C = q
		D = Z
		F = j
		G = n
		E = 5
		goto a
	}
	bD = do
	goto V
W:
	co = j
	goto X
Y:
	if 384 <= t {
		goto aG
	}
	if 256 <= t {
		goto aH
	}
	az = 0
	if w == az {
		goto aI
	}
	dI = base.I64_div_s(r, n)
	k = base.I32_wrap_i64(dI)
	d = e
	l = az
b:
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+334)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(d)
	if i == 0 {
		aR = i
		aS = d
		goto e
	}
	if 0 < k {
		goto aJ
	}
	N = i
	aL = q
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = 0
	if 0 < l {
		goto aL
	}
	aQ = N
	cc = aL
aM:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(base.B2i32(H == cd))
	cg = aQ
	ch = k + l
	ci = cc
	goto ab
aG:
	cp = base.I64_div_s(r, base.I64_extend_i32_u(e+384))
	dG = base.I64_div_s(r-n*base.I64_extend32_s(cp), int64(128))
	k = base.I32_wrap_i64(cp)
	d = e
	l = base.I32_wrap_i64(dG)
	goto b
aH:
	cq = base.I64_div_s(r, base.I64_extend_i32_u(e+128))
	dH = base.I64_div_s(r-n*base.I64_extend32_s(cq), int64(128))
	k = base.I32_wrap_i64(cq)
	d = e
	l = base.I32_wrap_i64(dH)
	goto b
aI:
	bE = 0
	k = bE
	d = bE
	l = az
	goto b
aJ:
	bF = k & 7
	bG = 0
	if 8 <= uint32(k) {
		goto aN
	}
	bK = i
	bL = bG
aO:
	aI = bK
	aJ = bL
	aK = bF
	ad = aI
	bM = aJ
	bN = aK
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM
	ae = ad + d
	bO = bN - 1
	if bO != 0 {
		aI = ae
		aJ = ad
		aK = bO
		ad = aI
		bM = aJ
		bN = aK
		goto aP
	}
	bP = ae
	bQ = ae
	bR = ae - d
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bR
	N = bP
	aL = bQ
	goto aK
aN:
	ab = i
	bH = bG
	bI = k & 2147483640
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	aA = ab + d
	*(*int32)(unsafe.Add(a, uint32(aA))) = ab
	aB = aA + d
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	aC = aB + d
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	aD = aC + d
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	aE = aD + d
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	aF = aE + d
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	aG = aF + d
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	ac = aG + d
	aH = bI - 8
	if aH != 0 {
		ab = ac
		bH = aG
		bI = aH
		goto aR
	}
	bJ = ac - d
	if bF == 0 {
		bP = ac
		bQ = aH
		bR = bJ
		goto aQ
	}
	bK = ac
	bL = bJ
	goto aO
aL:
	bS = l & 7
	if 8 <= uint32(l) {
		goto aS
	}
	b3 = N
	b4 = 0
	b5 = aL
aT:
	aM = b3
	aN = bS
	aO = b4
	ah = aM
	b6 = aN
	b7 = aO
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	aP = ah + 128
	b8 = b6 - 1
	if b8 != 0 {
		aM = aP
		aN = b8
		aO = ah
		ah = aM
		b6 = aN
		b7 = aO
		goto aU
	}
	b9 = aP
	ca = b5
	cb = aP - 128
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = cb
	aQ = b9
	cc = ca
	goto aM
aS:
	g = N
	bT = l & 2147483640
	bU = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	bV = g + 896
	bW = g + 768
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	bX = g + 640
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = g + 512
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	bZ = g + 384
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	af = g + 256
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	b0 = g + 128
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	*(*int32)(unsafe.Add(a, uint32(b0))) = g
	ag = g + 1024
	b1 = bT - 8
	if b1 != 0 {
		g = ag
		bT = b1
		bU = bV
		goto aW
	}
	b2 = ag - 128
	if bS == 0 {
		b9 = ag
		ca = af
		cb = b2
		goto aV
	}
	b3 = ag
	b4 = b2
	b5 = af
	goto aT
Z:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = O
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = cr
	*(*int64)(unsafe.Add(a, uint32(c)+372)) = cr
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(O)
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 1
	ce = O
	cf = O
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ch
	cj = 0
	goto ad
af:
	m.StepsLeft = b
	return ck
}
func Fn1963(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b3, b4, b5, b6, b7, v, b8, b9, ca, cb, cc, b, a0, as, F int32
	var f, cd, ce, cf, cg, ch, ci, cj, e, ck, cl, G, cm, a1, cn, co int32
	var at, cp, H, au, cq, a2, w, I, a3, cr, cs, ct, J, cu, a4, cv int32
	var cw, a5, K, a6, a7, a8, a9, ba, bb, bc, bd, cx, cy, be, cz, n int32
	var x, av, cA, L, cB, cC, aw, cD, N, ax, cE, cF, cG, bf, cH, ay int32
	var o, cI, bg, p, O, cJ, cK, P, cL, cM, Q, cN, cO, cP, az, cQ int32
	var cR, bh, cS, cT, bi, bj, bk, bl, aA, cU, cV, R, cW, cX, bm, y int32
	var cY, bn, bo, S, g, cZ, c0, aB, c1, c2, c3, T, U, c4, bp, c5 int32
	var c6, V, W, c7, bq, c8, c9, br, da, db, bs, bt, bu, dc, aC, d int32
	var q, dd, de, X, df, dg, Y, dh, di, Z, dj, bv, dk, dl, aa, ab int32
	var dm, bw, dn, do, bx, by, bz, dp, aD, bA, aE, dq, dr, ac, ds, bB int32
	var dt, du, dv, ad, ae, af, dw, bC, dx, dy, bD, bE, bF, bG, dz, dA int32
	var aF, aG, aH, dB, dC, bH, aI, aJ, r, dD, bI, bJ, bK, z, ag, A int32
	var dE, dF, s, dG, dH, dI, ah, dJ, dK, bL, bM, bN, aK, aL, dL, aM int32
	var ai, bO, dM, B, aj, aN, dN, dO, dP, bP, dQ, aO, aP, aQ, dR, bQ int32
	var dS, C, D, dT, bR, dU, aR, t, dV, dW, ak, dX, dY, dZ, aS, d0 int32
	var bS, al, d1, d2, d3, am, bT, bU, d4, bV, bW, an, ao, ap, d5, d6 int32
	var aT, aU, aV, aW, d7, d8, aX, d9, ea, aq, eb, ec, bX, aY, bY, ed int32
	var ar, aZ, ee, ef, eg, eh, bZ, ei, ej, ek, b0, b1, el, em, en, h int32
	var i, j, k, l, eo, ep, eq, er, es, et, E, eu, ev, ew int32
	var b2 int64
	_, _ = cR, cS
	u = 0
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	b = l0
	a0 = u
	as = u
	F = u
	f = u
j:
	cd = m.G1
	if cd == 2 {
		goto k
	}
	e = u
l:
	ck = m.G1
	if ck == 0 {
		goto m
	}
	G = a0
n:
	cm = m.G1
	a1 = 0
	if base.B2i32(cm == a1)|base.B2i32(e == a1) != 0 {
		goto o
	}
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	H = G
	au = as
r:
	cq = m.G1
	if cq == 0 {
		goto s
	}
	a2 = H
t:
	w = a2
	I = au
	a3 = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = m.G1
	if cr == 0 {
		goto v
	}
	J = a3
w:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	cw = m.G1
	if cw == 0 {
		goto z
	}
	a8 = w
	a9 = I
	ba = J
A:
	bb = a8
	bc = a9
	bd = ba
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	n = bb
	x = bc
	av = bd
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	N = n
	ax = av
F:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	bf = N
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
J:
	ay = bf
	o = ax
c:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	p = ay
	O = x
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	P = O
N:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	Q = P
P:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	az = Q
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	bj = az
	bk = o
T:
	bl = bj
	aA = bk
U:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	R = bl
W:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	bm = R
	y = aA
Z:
	cY = m.G1
	if cY == 0 {
		goto aa
	}
	S = p
	g = bm
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	aB = S
ad:
	c1 = m.G1
	if c1 == 0 {
		goto ae
	}
	T = aB
	U = y
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	V = T
	W = U
ah:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 5) != 0 {
		goto ai
	}
	br = V
aj:
	da = m.G1
	if da == 0 {
		goto ak
	}
	bs = br
al:
	bt = bs
	bu = W
am:
	dc = m.G1
	if dc == 0 {
		goto an
	}
ao:
	d = bt
	q = bu
d:
	dd = m.G1
	if dd == 0 {
		goto ap
	}
	X = g
aq:
	df = m.G1
	if df == 0 {
		goto ar
	}
	Y = X
as:
	dh = m.G1
	if dh == 0 {
		goto at
	}
	Z = Y
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	aa = Z
	ab = q
aw:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
	bx = aa
ay:
	by = bx
	bz = ab
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
aB:
	bA = by
	aE = bz
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
	ac = bA
aE:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
	ad = ac
	ae = aE
	af = f
aG:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 7) != 0 {
		goto aH
	}
	bD = ad
aI:
	bE = bD
	bF = ae
	bG = af
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
aL:
	aF = bE
	aG = bF
	aH = bG
aM:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
	bH = d
	aI = aF
	aJ = aG
	r = aH
aO:
	dD = m.G1
	if dD == 0 {
		goto aP
	}
	z = bH
	ag = aI
	A = aJ
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	s = ag
aS:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 8) != 0 {
		goto aT
	}
	ah = z
aU:
	dJ = m.G1
	if dJ == 0 {
		goto aV
	}
	bN = ah
aW:
	aK = bN
	aL = s
e:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	B = aK
	aj = aL
	aN = A
aY:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 9) != 0 {
		goto aZ
	}
	bP = aj
a0:
	dQ = m.G1
	if dQ == 0 {
		goto a1
	}
a2:
	aO = B
	aP = bP
	aQ = aN
f:
	dR = m.G1
	if dR == 0 {
		goto a3
	}
	C = aP
	D = aQ
a4:
	dT = m.G1
	if dT == 0 {
		goto a5
	}
	aR = aO
	t = r
a6:
	dV = m.G1
	if dV == 0 {
		goto a7
	}
	ak = aR
a8:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 10) != 0 {
		goto a9
	}
	aS = ak
ba:
	d0 = m.G1
	if d0 != 0 {
		goto bb
	}
	bS = base.B2i32(aS == 0)
bc:
	al = bS
bd:
	d1 = m.G1
	if d1 == 0 {
		goto be
	}
	bV = al
	bW = C
bf:
	an = bV
	ao = bW
	ap = t
b:
	d5 = m.G1
	if d5 == 0 {
		goto bg
	}
bh:
	aT = an
	aU = ao
	aV = D
	aW = ap
g:
	d7 = m.G1
	if d7 == 0 {
		goto bi
	}
	aX = aT
bj:
	d9 = m.G1
	if d9 == 0 {
		goto bk
	}
	aq = aX
bl:
	eb = m.G1
	if eb == 0 {
		goto bm
	}
	ar = aq
	aZ = aU
bn:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 11) != 0 {
		goto bo
	}
bp:
	eg = m.G1
	if eg == 0 {
		goto bq
	}
	bZ = ar
br:
	ei = m.G1
	if ei == 0 {
		goto bs
	}
	b0 = bZ
bt:
	b1 = b0
bu:
	el = m.G1
	if el == 0 {
		goto bv
	}
h:
	em = m.G1
	if em == 0 {
		goto bw
	}
bx:
	m.StepsLeft = c
	return
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = b8
	a0 = cc
	as = b9
	F = ca
	f = cb
	goto j
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	m.StepsLeft = c
	return
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	e = cj
	goto l
m:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = cl
	goto n
o:
	m.StepsLeft = c - 1
	Fn1766(m, G)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = G
		i = as
		j = F
		k = f
		l = 0
		goto a
	}
	goto p
q:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	cp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = base.B2i32(cp <= at)
	au = at
	goto r
s:
	if H != 0 {
		bb = H
		bc = au
		bd = F
		goto B
	}
	a2 = 16
	goto t
v:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+w)))
	J = ct
	goto w
x:
	m.StepsLeft = c - 1
	Fn1766(m, J)
	a = m.M
	c = m.StepsLeft
	a4 = 1
	cv = m.G1
	if cv == a4 {
		h = w
		i = I
		j = J
		k = f
		l = a4
		goto a
	}
	goto y
z:
	a5 = w + 48
	K = I + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = base.B2i32(K < a6)
	if K < a6 {
		w = a5
		I = K
		a3 = a7
		goto u
	}
	a8 = a5
	a9 = K
	ba = a7
	goto A
C:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(be)))
	n = cz
	x = be
	av = base.B2i32(cy == 0)
	goto D
E:
	if av == 0 {
		goto by
	}
	cC = base.B2i32(n == 0)
	if n == 0 {
		ay = cC
		o = n
		goto c
	}
	aw = n
bz:
	cD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	N = cD
	ax = aw
	goto F
by:
	L = 17927624
	cB = base.B2i32(n == L)
	if n == L {
		aw = L
		goto bz
	}
	ay = cB
	o = L
	goto c
G:
	m.StepsLeft = c - 1
	cF = m.T0[N].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		h = N
		i = x
		j = ax
		k = f
		l = 2
		goto a
	}
	bf = cF
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = bg
	O = base.B2i32(bg == 0)
	goto L
M:
	if O != 0 {
		bm = O
		y = o
		goto Z
	}
	cK = *(*int32)(unsafe.Add(a, _consts[60]))
	P = base.B2i32(cK == 0)
	goto N
O:
	if P != 0 {
		bl = P
		aA = o
		goto U
	}
	cM = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = cM
	goto P
Q:
	m.StepsLeft = c - 1
	cO = m.T0[Q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		h = p
		i = Q
		j = o
		k = f
		l = 3
		goto a
	}
	az = cO
	goto R
S:
	cR = 18697960
	bh = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = bh - az
	cS = 18697996
	cT = *(*int32)(unsafe.Add(a, _consts[63]))
	bi = cT - 1
	*(*int32)(unsafe.Add(a, _consts[63])) = bi
	bj = bi
	bk = bh
	goto T
V:
	cV = *(*int32)(unsafe.Add(a, _consts[64]))
	R = cV
	goto W
X:
	m.StepsLeft = c - 1
	m.T0[R].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		h = p
		i = R
		j = aA
		k = f
		l = 4
		goto a
	}
	goto Y
aa:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S = base.B2i32(bo == bn)
	g = bo
	goto ab
ac:
	if S != 0 {
		bH = S
		aI = g
		aJ = y
		r = f
		goto aO
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	aB = base.B2i32(c0 == 6)
	goto ad
ae:
	if aB == 0 {
		goto bA
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if c2 == 0 {
		goto bB
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	T = g
	U = c3
	goto af
bA:
	d = g
	q = y
	goto d
bB:
	d = g
	q = y
	goto d
ag:
	if U != 0 {
		bt = T
		bu = U
		goto am
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	V = bp
	W = c6
	goto ah
ai:
	bq = 1
	m.StepsLeft = c - 1
	c8 = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, 0, bq, 9)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == bq {
		h = V
		i = g
		j = W
		k = f
		l = 5
		goto a
	}
	br = c8
	goto aj
ak:
	db = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bs = db
	goto al
an:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = aC
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(aC)
	goto ao
ap:
	de = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	X = base.B2i32(de < 0)
	goto aq
ar:
	if X != 0 {
		aF = X
		aG = q
		aH = f
		goto aM
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	Y = base.B2i32(dg == 0)
	goto as
at:
	if Y != 0 {
		bA = Y
		aE = q
		goto aC
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	Z = di
	goto au
av:
	if Z != 0 {
		by = Z
		bz = q
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bv)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	aa = bv
	ab = dl
	goto aw
ax:
	bw = 1
	m.StepsLeft = c - 1
	dn = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, 0, bw, 9)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == bw {
		h = d
		i = aa
		j = ab
		k = f
		l = 6
		goto a
	}
	bx = dn
	goto ay
aA:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aD
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aD)
	goto aB
aD:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	ac = dr
	goto aE
aF:
	if ac != 0 {
		bE = ac
		bF = aE
		bG = f
		goto aJ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(bB)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+56))
	dv = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	ad = bB
	ae = dv + 3
	af = du
	goto aG
aH:
	bC = 1
	m.StepsLeft = c - 1
	dx = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, ae, bC, 5)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == bC {
		h = d
		i = ad
		j = ae
		k = af
		l = 7
		goto a
	}
	bD = dx
	goto aI
aK:
	dA = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(dA)
	goto aL
aN:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(dC)
	aT = d
	aU = aF
	aV = aG
	aW = aH
	goto g
aP:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bI != 0 {
		aT = bI
		aU = aI
		aV = aJ
		aW = r
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	z = bJ
	ag = bK
	A = base.B2i32(bK == 0)
	goto aQ
aR:
	if A != 0 {
		aK = z
		aL = ag
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	s = dF
	goto aS
aT:
	m.StepsLeft = c - 1
	dH = m.T0[s].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = z
		i = s
		j = A
		k = r
		l = 8
		goto a
	}
	ah = dH
	goto aU
aV:
	dK = base.B2i32(ah&2048 == 0)
	if ah&2048 == 0 {
		aK = dK
		aL = s
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bM = base.B2i32(bL&5 == 1)
	if bL&5 == 1 {
		aO = bM
		aP = s
		aQ = A
		goto f
	}
	bN = bM
	goto aW
aX:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)))
	bO = base.B2i32(ai == 0)
	if ai == 0 {
		aO = aM
		aP = ai
		aQ = bO
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	B = aM
	aj = dM
	aN = bO
	goto aY
aZ:
	m.StepsLeft = c - 1
	dO = m.T0[aj].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = B
		i = aj
		j = aN
		k = r
		l = 9
		goto a
	}
	bP = dO
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto a2
a3:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	C = bQ
	D = dS
	goto a4
a5:
	if D != 0 {
		dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		aR = 1
		t = dU
		goto a6
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bR)
	an = bR
	ao = C
	ap = r
	goto b
a7:
	if t != 0 {
		al = aR
		goto bd
	}
	dW = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ak = dW
	goto a8
a9:
	m.StepsLeft = c - 1
	dY = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		h = ak
		i = C
		j = D
		k = t
		l = 10
		goto a
	}
	aS = dY
	goto ba
bb:
	bS = aS
	goto bc
be:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if d2 != 5 {
		goto bC
	}
bD:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(am)
	if al != 0 {
		an = al
		ao = am
		ap = t
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	bU = base.B2i32(bT != 6)
	if bT != 6 {
		an = bU
		ao = am
		ap = t
		goto b
	}
	d4 = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(d4)
	bV = bU
	bW = am
	goto bf
bC:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(d3)
	goto bD
bg:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(d6)
	goto bh
bi:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aX = base.B2i32(d8 == 0)
	goto bj
bk:
	if aX != 0 {
		goto h
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aq = ea
	goto bl
bm:
	if aq != 0 {
		bZ = aq
		goto br
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ec + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bX != 0 {
		goto bE
	}
bF:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ar = 0
	aZ = ed
	goto bn
bE:
	aY = bX
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = 1
	bY = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if bY != 0 {
		aY = bY
		goto bG
	}
	goto bF
bo:
	m.StepsLeft = c - 1
	Fn1909(m, aZ, 0)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = ar
		i = aZ
		j = aV
		k = aW
		l = 11
		goto a
	}
	goto bp
bq:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(eh)
	b1 = ar
	goto bu
bs:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b0 = base.B2i32(ek == 0)
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 1149
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(b1)
	goto h
bw:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(en)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	goto bx
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, dk, dl, dm, dn, do, J, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, d, bT, e, bU, a8, ap, ag, bV, bW, bX, dz, dA, dB, dC, dD int32
	var dE, dF, i, dG, dH, bY, a9, dI, bZ, ba, c, f, g, dJ, dK, dL int32
	var dM, ah, h, dN, b0, dO, b1, b2, dP, dQ, dR, dS, E, dT, b3, dU int32
	var b4, dV, dW, dX, b5, ai, aP, dY, b6, aQ, aq, dZ, b7, d0, d1, b8 int32
	var bb, F, ar, d2, b9, aR, ca, aS, d3, aT, cb, ad, as, aU, d4, bc int32
	var cc, cd, bd, be, ce, cf, cg, ch, ci, bf, bg, bh, d5, d6, at, au int32
	var av, d7, d8, d9, ea, aV, aW, K, eb, cj, ec, ed, ck, ee, cl, z int32
	var aX, ef, eg, cm, eh, L, ei, ej, cn, ek, el, em, en, eo, co, ep int32
	var eq, A, cp, er, es, et, eu, ev, ew, ex, cq, ey, ez, eA, eB, eC int32
	var cr, eD, cs, bi, eE, ct, cu, eF, eG, cv, cw, aw, eH, cx, eI, eJ int32
	var eK, eL, eM, eN, cy, eO, eP, eQ, eR, eS, eT, cz, bj, eU, eV, eW int32
	var ax, eX, eY, eZ, cA, aY, e0, e1, cB, cC, bk, e2, e3, ae, S, e4 int32
	var e5, aZ, e6, e7, e8, bl, e9, bm, aj, af, ak, fa, a0, cD, bn, bo int32
	var bp, fb, bq, cE, al, ay, am, az, aA, aB, aC, aD, aE, aF, aG, fc int32
	var fd, fe, k, aa, B, l, ab, br, N, an, O, P, G, ff, fg, bs int32
	var cF, cG, fh, aH, cH, cI, a1, fi, bt, bu, bv, cJ, fj, fk, cK, a2 int32
	var bw, cL, fl, fm, cM, cN, bx, cO, cP, cQ, by, cR, fn, fo, cS, cT int32
	var cU, cV, cW, cX, cY, a3, fp, fq, bz, bA, bB, cZ, fr, fs, c0, c1 int32
	var bC, c2, c3, c4, j, ft, c5, fu, fv, fw, fx, bD, bE, a4, bF, T int32
	var aI, H, fy, fz, bG, ao, fA, bH, fB, c6, c7, aJ, aK, aL, fC, c8 int32
	var c9, da, bI, bJ, bK, fD, fE, C, U, V, n, W, X, Y, Z, D int32
	var I, Q, fF, fG, fH, fI, fJ, a5, fK, fL, fM, db, bL, fN, bM, fO int32
	var fP, fQ, fR, fS, a6, fT, fU, fV, fW, bN, bO, aM, dc, fX, fY, fZ int32
	var f0, f1, f2, f3, dd, f4, f5, bP, bQ, f6, de, f7, f8, df, f9, ga int32
	var gb, gc, gd, ge, gf, a7, gg, gh, gi, dg, gj, dh, gk, gl, aN, aO int32
	var gm, o, p, q, r, s, t, u, v, w, x, y, gn, gp, gq, gr int32
	var gs, gt, R, gu, gv, gw int32
	var di, bR, dj, bS int64
	ac = 0
	dk = m.G1
	if dk == 2 {
		goto u
	}
	d = l0
	bT = l1
	e = l2
	bU = l3
	a8 = ac
	ap = ac
	ag = ac
	bV = ac
	bW = ac
	bX = ac
v:
	dz = m.G1
	if dz == 2 {
		goto w
	}
	i = ac
x:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	ba = bT
	c = bU
	f = bV
	g = bW
z:
	dJ = m.G1
	if dJ == 0 {
		goto A
	}
	ah = ba
	h = bX
B:
	dN = m.G1
	if ah != 0 {
		goto C
	}
	b0 = 1
D:
	if b0 != 0 {
		goto E
	}
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	E = a8
H:
	dT = m.G1
	if E != 0 {
		goto I
	}
	b3 = 1
J:
	if b3 != 0 {
		goto K
	}
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	ai = ah
	aP = ap
N:
	dY = m.G1
	if dY == 0 {
		goto O
	}
	aQ = aP
	aq = ag
P:
	dZ = m.G1
	if dZ == 0 {
		goto Q
	}
	bb = ai
	F = aQ
	ar = aq
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	bf = bb
	bg = E
	bh = ar
T:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
V:
	at = bf
	au = bg
	av = bh
e:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	aV = at
	aW = au
	K = av
X:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
	ck = aV
Z:
	ee = m.G1
	if ee == 0 {
		goto aa
	}
	z = ck
	aX = aW
ab:
	ef = m.G1
	if ef == 0 {
		goto ac
	}
	L = aX
ad:
	ei = m.G1
	if ei == 0 {
		goto ae
	}
af:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
ah:
	eS = m.G1
	if eS == 0 {
		ae = z
		S = L
		goto c
	}
ai:
	eT = m.G1
	if eT == 0 {
		goto aj
	}
	bj = z
ak:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(i == 5) != 0 {
		goto al
	}
	ax = bj
am:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 6) != 0 {
		goto an
	}
ao:
	eZ = m.G1
	if eZ == 0 {
		ae = ax
		S = L
		goto c
	}
	cA = ax
	aY = L
ap:
	e0 = m.G1
	if e0 == 0 {
		goto aq
	}
	bk = cA
ar:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
at:
	ae = bk
	S = aY
c:
	e4 = m.G1
	if e4 == 0 {
		goto au
	}
	aZ = ae
av:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
	bl = aZ
ax:
	e9 = m.G1
	if e9 == 0 {
		C = d
		U = bl
		V = e
		n = c
		W = S
		X = F
		Y = i
		Z = K
		D = f
		I = g
		Q = h
		goto b
	}
	bm = bl
	aj = S
	af = F
	ak = K
k:
	fa = m.G1
	if fa == 0 {
		goto ay
	}
	cD = bm
	bn = aj
	bo = af
	bp = ak
az:
	fb = m.G1
	if fb == 0 {
		goto aA
	}
	cE = cD
aB:
	al = d
	ay = cE
	am = e
	az = c
	aA = bn
	aB = bo
	aC = i
	aD = bp
	aE = f
	aF = g
	aG = h
l:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aC == 9) != 0 {
		goto aC
	}
aD:
	fe = m.G1
	if fe == 0 {
		C = al
		U = ay
		V = am
		n = az
		W = aA
		X = aB
		Y = aC
		Z = aD
		D = aE
		I = aF
		Q = aG
		goto b
	}
	k = al
	aa = ay
	B = am
	l = az
	ab = aA
	br = aB
	N = aC
	an = aD
	O = aE
	P = aF
	G = aG
m:
	ff = m.G1
	if ff == 0 {
		goto aE
	}
	j = br
aF:
	ft = m.G1
	if j != 0 {
		goto aG
	}
	c5 = 1
aH:
	if c5 != 0 {
		goto aI
	}
aJ:
	fx = m.G1
	if fx == 0 {
		goto aK
	}
	bI = aa
	bJ = ab
	bK = an
aL:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(N == 11) != 0 {
		goto aM
	}
aN:
	C = k
	U = bI
	V = B
	n = l
	W = bJ
	X = j
	Y = N
	Z = bK
	D = O
	I = P
	Q = G
b:
	fF = m.G1
	if fF == 0 {
		goto aO
	}
	db = V
	bL = I
aP:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(Y == 12) != 0 {
		goto aQ
	}
	dh = n
aR:
	gk = m.G1
	if gk == 0 {
		goto aS
	}
aT:
	aN = D
	aO = bL
f:
	gm = m.G1
	if gm == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 40
	do = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(J)))
	dq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+20))
	du = *(*int32)(unsafe.Add(a, uint32(J)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(J)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dp
	bT = dy
	e = dq
	bU = dr
	a8 = ds
	ap = dt
	ag = du
	bV = dv
	bW = dw
	bX = dx
	goto v
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = y
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = x
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 40
	m.StepsLeft = b
	return 0
w:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	i = dF
	goto x
y:
	dH = m.G0
	bY = dH - 16
	m.G0 = bY
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = dI | 64
	bZ = 0
	ba = base.B2i32(e == bZ)
	c = a9
	f = bY
	g = bZ
	goto z
A:
	if ba != 0 {
		aN = f
		aO = g
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dL + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	ah = base.B2i32(dM == 0)
	h = dK
	goto B
C:
	b0 = dN
	goto D
E:
	dO = m.G1
	b1 = 0
	if base.B2i32(dO == b1)|base.B2i32(i == b1) != 0 {
		goto aV
	}
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	goto F
aV:
	b2 = 0
	m.StepsLeft = b - 1
	Fn2101(m, d, e, b2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = d
		p = ah
		q = e
		r = c
		s = a8
		t = ap
		u = ag
		v = f
		w = g
		x = h
		y = b2
		goto a
	}
	goto aW
aX:
	aN = f
	aO = 1
	goto f
G:
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = dS
	goto H
I:
	b3 = dT
	goto J
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(i == 1) != 0 {
		goto aY
	}
aZ:
	dW = m.G1
	if dW == 0 {
		C = d
		U = ah
		V = e
		n = c
		W = E
		X = ap
		Y = i
		Z = ag
		D = f
		I = g
		Q = h
		goto b
	}
	goto L
aY:
	m.StepsLeft = b - 1
	Fn2101(m, d, e, 0)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	dV = m.G1
	if dV == b4 {
		o = d
		p = ah
		q = e
		r = c
		s = E
		t = ap
		u = ag
		v = f
		w = g
		x = h
		y = b4
		goto a
	}
	goto aZ
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = b5
	aP = base.B2i32(b5 == 0)
	goto N
O:
	if aP != 0 {
		cD = ai
		bn = E
		bo = aP
		bp = ag
		goto az
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aQ = b6
	aq = base.B2i32(b6&223 != 67)
	goto P
Q:
	if aq != 0 {
		bm = ai
		aj = E
		af = aQ
		ak = aq
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	d0 = base.B2i32(b7&223 != 82)
	if b7&223 != 82 {
		bm = d0
		aj = E
		af = aQ
		ak = aq
		goto k
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(h)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bb = b8
	F = d1
	ar = base.B2i32(9 < uint32((b8-48)&255))
	goto R
S:
	if ar != 0 {
		cc = E
		cd = ar
		goto n
	}
	b9 = bb
	aR = E + 1
	ca = ar
	di = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = di*10 + base.I64_extend_i32_u(b9)&255 - 48
	if 4294967295 < uint64(bR) {
		cc = aR
		cd = ca
		goto n
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	d3 = base.B2i32(246 <= uint32((aS-58)&255))
	if 246 <= uint32((aS-58)&255) {
		b9 = aS
		aR = aR + 1
		ca = d3
		di = bR
		goto a0
	}
	aT = base.I32_wrap_i64(bR)
	cb = aS & 255
	if cb != 0 {
		goto a1
	}
	ad = aT
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ad
	if cb != 0 {
		bd = aT
		be = ad
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = base.B2i32(uint32(aT) <= uint32(as))
	if uint32(aT) <= uint32(as) {
		at = as
		au = aU
		av = ad
		goto e
	}
	d4 = base.B2i32(as == 0)
	if as == 0 {
		at = d4
		au = aU
		av = ad
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if bc != 0 {
		cg = bc
		ch = aU
		ci = ad
		goto p
	}
	at = bc
	au = aU
	av = ad
	goto e
p:
	bf = cg
	bg = ch
	bh = ci
	goto T
o:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		at = cf
		au = bd
		av = be
		goto e
	}
	cg = cf
	ch = bd
	ci = be
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	bd = cc
	be = cd
	goto o
a1:
	ad = 0
	goto a2
U:
	m.StepsLeft = b - 1
	Fn2101(m, d, e, 16884496)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = d
		p = bf
		q = e
		r = c
		s = bg
		t = F
		u = bh
		v = f
		w = g
		x = h
		y = 2
		goto a
	}
	goto V
W:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	d9 = d8 & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+202)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = ea
	aW = f + 12
	K = f + 8
	goto X
Y:
	cj = 0
	m.StepsLeft = b - 1
	ec = Fn1865(m, c, aV, -1, cj, cj, aW, K)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = d
		p = aV
		q = e
		r = c
		s = aW
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 3
		goto a
	}
	ck = ec
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(F)
	cl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	z = cl
	aX = base.B2i32(cl == 0)
	goto ab
ac:
	if aX != 0 {
		cA = z
		aY = aX
		goto ap
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	cm = eg & 1
	if cm != 0 {
		ae = z
		S = cm
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eh < z {
		goto a3
	}
a4:
	L = z - 7
	goto ad
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	goto a4
ae:
	switch L {
	case 0:
	default:
		goto ai
	case 2:
		ae = z
		S = L
		goto c
	}
	goto af
ag:
	cn = 0
	ek = m.G1
	if ek == 2 {
		goto a5
	}
	A = c
	cp = cn
a6:
	er = m.G1
	if er == 2 {
		goto a7
	}
	cq = cn
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	bi = cp
ba:
	eE = m.G1
	ct = 0
	if base.B2i32(eE == ct)|base.B2i32(cq == ct) != 0 {
		goto bb
	}
bc:
	eG = m.G1
	if eG == 0 {
		goto bd
	}
d:
	eR = m.G1
	if eR == 1 {
		o = d
		p = z
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 4
		goto a
	}
	goto ah
a5:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(co)))
	eq = *(*int32)(unsafe.Add(a, uint32(co)+4))
	A = ep
	cp = eq
	goto a6
be:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cu
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = A
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bi
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	goto d
a7:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cq = ex
	goto a8
a9:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(A)+83)))
	if ez != 0 {
		goto d
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+84)))
	if eA != 0 {
		goto d
	}
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+83)) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(A)+220))
	if 0 < eC {
		goto bf
	}
bg:
	cr = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+332)) = uint16(cr)
	eD = *(*int32)(unsafe.Add(a, uint32(A)+328))
	*(*int32)(unsafe.Add(a, uint32(A)+328)) = eD + 1
	cs = *(*int32)(unsafe.Add(a, uint32(A)+288))
	if cs == cr {
		goto d
	}
	bi = cs
	goto ba
bf:
	*(*int32)(unsafe.Add(a, uint32(A)+320)) = 1
	goto bg
bb:
	cu = 0
	m.StepsLeft = b - 1
	Fn1718(m, bi, 16779118, cu)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto be
	}
	goto bc
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(A)+288))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = 7
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+164))
	if cw == 0 {
		goto d
	}
	aw = cw
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 7
	eH = *(*int32)(unsafe.Add(a, uint32(aw)+40))
	*(*int32)(unsafe.Add(a, uint32(aw)+40)) = eH + 1
	cx = *(*int32)(unsafe.Add(a, uint32(aw)+164))
	if cx != 0 {
		aw = cx
		goto bh
	}
	goto d
aj:
	cz = base.B2i32(z&255 == 6)
	if z&255 == 6 {
		ae = cz
		S = L
		goto c
	}
	bj = cz
	goto ak
al:
	m.StepsLeft = b - 1
	eV = Fn1728(m, c)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		o = d
		p = bj
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 5
		goto a
	}
	ax = eV
	goto am
an:
	m.StepsLeft = b - 1
	Fn2101(m, d, e, ax)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		o = d
		p = ax
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 6
		goto a
	}
	goto ao
aq:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	cC = base.B2i32(cB == 0)
	if cB == 0 {
		ae = cC
		S = aY
		goto c
	}
	bk = cC
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2101(m, d, e, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		o = d
		p = bk
		q = e
		r = c
		s = aY
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 7
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 18683888
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = e5
	goto av
aw:
	m.StepsLeft = b - 1
	e7 = Fn1713(m, aZ)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		o = d
		p = aZ
		q = e
		r = c
		s = S
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 8
		goto a
	}
	bl = e7
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == 0 {
		al = d
		ay = a0
		am = e
		az = c
		aA = aj
		aB = af
		aC = i
		aD = ak
		aE = f
		aF = g
		aG = h
		goto l
	}
	if af != 0 {
		al = d
		ay = a0
		am = e
		az = c
		aA = aj
		aB = af
		aC = i
		aD = ak
		aE = f
		aF = g
		aG = h
		goto l
	}
	k = d
	aa = a0
	B = e
	l = c
	ab = aj
	br = af
	N = i
	an = ak
	O = f
	P = g
	G = h
	goto m
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bq != 0 {
		k = d
		aa = bq
		B = e
		l = c
		ab = bn
		br = bo
		N = i
		an = bp
		O = f
		P = g
		G = h
		goto m
	}
	cE = bq
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2101(m, al, am, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = al
		p = ay
		q = am
		r = az
		s = aA
		t = aB
		u = aD
		v = aE
		w = aF
		x = aG
		y = 9
		goto a
	}
	goto aD
aE:
	fg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(fg+G<<4)))
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cF < cG {
		goto bi
	}
bj:
	c4 = 0
bk:
	j = c4
	goto aF
bi:
	fh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = cF
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = base.B2i32(uint32(aH) < 2)
	cI = fh + (aH^cH)<<4
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if bs == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cI)))
	bt = fi
	bu = bs
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if bv == cJ {
		goto bn
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[58]))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[58]))))
	if fj != fk {
		goto bo
	}
bp:
	cK = 1
	bt = bt + cK
	bu = bu + cK
	goto bm
i:
	c3 = aH + 1
	if c3 != cG {
		aH = c3
		goto bl
	}
	goto bj
h:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cM == 0 {
		goto bq
	}
	cN = cM
	bx = aa + 1
	cO = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = (cO + cN&223) * -1640531535
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cQ != 0 {
		cN = cQ
		bx = bx + 1
		cO = cP
		goto br
	}
	by = cP
bs:
	cR = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	if cR != 0 {
		goto bt
	}
	cT = a1 + 28
	cU = a1 + 32
bu:
	cV = 18698356
	cW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cW == 0 {
		bC = cV
		goto j
	}
	cX = cU
	cY = cW
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	fp = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if by != fp {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	bz = fq
	bA = aa
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bB == cZ {
		goto bx
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[58]))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[58]))))
	if fr != fs {
		goto q
	}
by:
	c0 = 1
	bz = bz + c0
	bA = bA + c0
	goto bw
bo:
	if cH != aH {
		goto i
	}
	a2 = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[59]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a2+bs))))
	if bw == cL {
		goto bA
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[58]))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[58]))))
	if fl != fm {
		goto i
	}
bB:
	a2 = a2 + 1
	goto bz
bn:
	if bv != 0 {
		goto bp
	}
	goto h
bA:
	if bw != 0 {
		goto bB
	}
	goto h
bq:
	by = 0
	goto bs
bt:
	fn = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	fo = base.I32_rem_u_s(by, fn)
	cS = cR + fo<<3
	cT = cS
	cU = cS + 4
	goto bu
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if c2 != 0 {
		c4 = c2
		goto bk
	}
	goto i
bC:
	bC = cV
	goto j
q:
	c1 = cY - 1
	if c1 != 0 {
		cX = a3
		cY = c1
		goto bv
	}
	goto bC
bx:
	if bB != 0 {
		goto by
	}
	bC = a3
	goto j
aG:
	c5 = ft
	goto aH
aI:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(N == 10) != 0 {
		goto bD
	}
bE:
	fw = m.G1
	if fw == 0 {
		C = k
		U = aa
		V = B
		n = l
		W = ab
		X = j
		Y = N
		Z = an
		D = O
		I = P
		Q = G
		goto b
	}
	goto aJ
bD:
	m.StepsLeft = b - 1
	Fn2101(m, k, B, 16782798)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = k
		p = aa
		q = B
		r = l
		s = ab
		t = j
		u = an
		v = O
		w = P
		x = G
		y = 10
		goto a
	}
	goto bE
aK:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 9 < uint32((bD-48)&255) {
		c6 = bD
		c7 = ab
		goto r
	}
	bE = bD
	a4 = ab + 1
	dj = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = dj*10 + base.I64_extend_i32_u(bE)&255 - 48
	if 4294967295 < uint64(bS) {
		c6 = bE
		c7 = a4
		goto r
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if 246 <= uint32((bF-58)&255) {
		bE = bF
		a4 = a4 + 1
		dj = bS
		goto bF
	}
	T = base.I32_wrap_i64(bS)
	aI = bF & 255
	if aI != 0 {
		goto bG
	}
	H = T
bH:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = H
	if aI != 0 {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	if uint32(H) < 2 {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	fy = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(fy) < uint32(T) {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	if bG == 0 {
		C = k
		U = bG
		V = B
		n = l
		W = H
		X = j
		Y = N
		Z = T
		D = O
		I = P
		Q = G
		goto b
	}
	ao = bG
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != j {
		goto bJ
	}
bK:
	bH = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bH != 0 {
		ao = bH
		goto bI
	}
	C = k
	U = bH
	V = B
	n = l
	W = H
	X = j
	Y = N
	Z = T
	D = O
	I = P
	Q = G
	goto b
s:
	bI = c8
	bJ = c9
	bK = da
	goto aL
g:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if fC == 0 {
		C = k
		U = aJ
		V = B
		n = l
		W = aK
		X = j
		Y = N
		Z = aL
		D = O
		I = P
		Q = G
		goto b
	}
	c8 = aJ
	c9 = aK
	da = aL
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	aJ = c6
	aK = c7
	aL = an
	goto g
bG:
	H = 0
	goto bH
bL:
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if fB != 0 {
		c8 = ao
		c9 = H
		da = T
		goto s
	}
	C = k
	U = ao
	V = B
	n = l
	W = H
	X = j
	Y = N
	Z = T
	D = O
	I = P
	Q = G
	goto b
bJ:
	fA = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	if H == fA {
		goto bL
	}
	goto bK
aM:
	m.StepsLeft = b - 1
	Fn2101(m, k, B, 16884496)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		o = k
		p = bI
		q = B
		r = l
		s = bJ
		t = j
		u = bK
		v = O
		w = P
		x = G
		y = 11
		goto a
	}
	goto aN
aO:
	fG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fH != 0 {
		aN = D
		aO = I
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(n)+180))
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(fJ+Q<<4)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	if uint32(fK+fL+fM) <= uint32(fI) {
		aN = D
		aO = I
		goto f
	}
	db = a5
	bL = 1
	goto aP
aQ:
	bM = 0
	fO = m.G1
	if fO == 2 {
		goto bM
	}
	bN = n
	bO = 16802205
	aM = bM
	dc = bM
bN:
	fX = m.G1
	if fX == 2 {
		goto bO
	}
	dd = bM
bP:
	f4 = m.G1
	if f4 == 0 {
		goto bQ
	}
	bQ = dc
bR:
	f6 = m.G1
	de = 0
	if base.B2i32(f6 == de)|base.B2i32(dd == de) != 0 {
		goto bS
	}
	df = aM
bT:
	f9 = m.G1
	if f9 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gj = m.G1
	if gj == 1 {
		o = C
		p = U
		q = db
		r = n
		s = W
		t = X
		u = Z
		v = D
		w = bL
		x = Q
		y = 12
		goto a
	}
	dh = dg
	goto aR
bM:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 16
	fS = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(a6)))
	fU = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bN = fT
	bO = fU
	aM = fV
	dc = fW
	goto bN
bV:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bN
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bQ
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 16
	dg = 0
	goto t
bO:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	dd = f3
	goto bP
bQ:
	f5 = m.G0
	bP = f5 - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aM
	bQ = bP
	goto bR
bS:
	m.StepsLeft = b - 1
	f7 = Fn1733(m, bN, bO, aM)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bV
	}
	df = f7
	goto bT
bU:
	m.G0 = bQ + 16
	dg = df
	goto t
aS:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1
	gl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(gl))) = dh
	goto aT
aU:
	m.G0 = aN + 16
	m.StepsLeft = b
	return aO
}
func Fn2535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, cZ, c0, c1, c2, c3, d, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, l, a9, ba, g, X, n, bK, bL, bM int32
	var ar, as, bb, bc, at, au, av, dk, dl, dm, dn, do, dp, dq, s, dr int32
	var ds, dt, aw, b, ax, f, du, bN, bO, dv, ay, bd, az, h, dw, bP int32
	var bQ, N, w, x, bR, o, bS, bT, be, bf, bg, dx, dy, O, aA, p int32
	var dz, bU, dA, dB, q, dC, dD, dE, i, aB, P, dF, ae, dG, bV, dH int32
	var dI, bW, dJ, bh, dK, aC, dL, bX, Y, af, bi, dM, dN, ag, bY, dO int32
	var dP, dQ, bj, dR, bk, dS, bZ, Z, b0, b1, aD, ah, aa, dT, dU, dV int32
	var aE, dW, dX, dY, b2, b3, dZ, bl, Q, ai, d0, aj, d1, d2, d3, aF int32
	var d4, b4, d5, b5, b6, b7, aG, aH, ak, d6, aI, b8, d7, d8, bm, b9 int32
	var aJ, ca, cb, cc, cd, ce, cf, bn, bo, bp, ab, bq, br, al, bs, bt int32
	var bu, d9, ea, am, eb, cg, ec, ed, ee, ch, ef, ci, eg, eh, an, j int32
	var cj, t, ck, cl, aK, aL, aM, aN, aO, aP, aQ, ei, cm, ej, cn, co int32
	var ek, cp, cq, el, aR, r, ao, em, cr, en, bv, eo, ep, eq, er, es int32
	var R, et, eu, ev, ew, ex, ey, ez, u, aS, aT, aU, aV, bw, cs, eA int32
	var eB, eC, eD, eE, eF, eG, ct, eH, eI, cu, eJ, aW, cv, cw, eK, cx int32
	var eL, eM, bx, eN, aX, eO, eP, S, by, bz, eQ, eR, eS, eT, cy, eU int32
	var eV, eW, eX, eY, eZ, e0, T, e1, e2, e3, cz, e4, bA, e5, aY, e6 int32
	var cA, ac, cB, cC, cD, aZ, e7, cE, e8, a0, ap, e9, cF, fa, fb, fc int32
	var bB, fd, a1, fe, cG, ad, cH, cI, cJ, bC, ff, fg, cK, fh, a2, cL int32
	var cM, fi, bD, fj, fk, fl, fm, fn, U, fo, fp, fq, fr, fs, ft, fu int32
	var v, a3, a4, a5, a6, bE, cN, fv, fw, fx, fy, fz, fA, fB, cO, fC int32
	var fD, cP, fE, a7, cQ, cR, fF, cS, fG, fH, bF, fI, a8, fJ, fK, V int32
	var bG, bH, fL, fM, fN, fO, cT, fP, fQ, fR, fS, fT, fU, fV, W, fW int32
	var fX, fY, cU, fZ, cV, f0, bI, f1, f2, aq, f3, cW, f4, f5, bJ, f6 int32
	var cX, cY, f7, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, f8, f9, ga, gb, gc, gd, e, ge, gf, gg int32
	k = 0
	cZ = m.G1
	if cZ == 2 {
		goto h
	}
	l = l0
	a9 = l1
	ba = l2
	g = l3
	X = l4
	n = l5
	bK = k
	bL = k
	bM = k
	ar = k
	as = k
	bb = k
	bc = k
	at = k
	au = k
	av = k
i:
	dk = m.G1
	if dk == 2 {
		goto j
	}
	s = k
k:
	dr = m.G1
	if dr == 0 {
		goto l
	}
	aw = a9
	b = bK
	ax = bL
	f = bM
m:
	du = m.G1
	if du == 0 {
		goto n
	}
	ay = aw
	bd = ba
	az = ax
	h = bb
o:
	dw = m.G1
	if dw == 0 {
		goto p
	}
	bP = ay
	bQ = X
	N = bc
	w = au
q:
	x = bP
	bR = bd
	o = bQ
	bS = az
	bT = ar
	be = as
	bf = at
	bg = av
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dx = m.G1
	if dx == 0 {
		goto s
	}
	O = bR
	aA = bS
	p = bT
t:
	dz = m.G1
	bU = 0
	if base.B2i32(dz == bU)|base.B2i32(s == bU) != 0 {
		goto u
	}
	q = bf
v:
	dC = m.G1
	if dC == 0 {
		goto w
	}
	i = aA
	aB = be
	P = bg
x:
	dF = m.G1
	if dF == 0 {
		goto y
	}
	ae = aB
z:
	dG = m.G1
	if ae != 0 {
		goto A
	}
	bV = 1
B:
	if bV != 0 {
		goto C
	}
	aC = O
D:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	af = aC
	bi = ae
F:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto G
	}
	ag = base.B2i32(i < bi)
H:
	if ag != 0 {
		goto I
	}
	bY = 1
J:
	if bY != 0 {
		goto K
	}
	bk = af
L:
	dS = m.G1
	if dS == 0 {
		goto M
	}
	b0 = i
	b1 = ag
N:
	aD = bk
	ah = b0
	aa = b1
b:
	dT = m.G1
	if dT == 0 {
		goto O
	}
	aE = aD
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	bl = aE
	Q = ah
	ai = p
R:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
	aj = bl
T:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(s == 3) != 0 {
		goto U
	}
V:
	d3 = m.G1
	if d3 == 0 {
		aG = aj
		aH = Q
		ak = ai
		goto c
	}
	aF = aj
W:
	d4 = m.G1
	if d4 == 0 {
		goto X
	}
	b6 = aF
	b7 = ai
Y:
	aG = b6
	aH = Q
	ak = b7
c:
	d6 = m.G1
	if d6 == 0 {
		goto Z
	}
	cb = x
	cc = aG
	cd = o
	ce = aH
	cf = ak
aa:
	bn = cb
	bo = cc
	bp = cd
	ab = ce
	bq = cf
	br = aa
	al = N
	bs = q
	bt = w
	bu = P
ab:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	am = l
ad:
	eb = m.G1
	if am != 0 {
		goto ae
	}
	cg = 1
af:
	if cg != 0 {
		goto ag
	}
	ci = am
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	j = ci
	cj = bn
	t = bo
	ck = bp
	cl = ab
	aK = bq
	aL = br
	aM = h
	aN = al
	aO = bs
	aP = bt
	aQ = bu
aj:
	ei = m.G1
	if ei == 0 {
		goto ak
	}
	aR = cj
	r = ck
	ao = cl
al:
	em = m.G1
	if ao != 0 {
		goto am
	}
	cr = 1
an:
	if cr != 0 {
		goto ao
	}
	aY = aR
ap:
	e6 = m.G1
	if e6 == 0 {
		goto aq
	}
	cB = aY
	cC = ao
ar:
	cD = cB
	aZ = cC
as:
	e7 = m.G1
	if e7 == 0 {
		goto at
	}
	a0 = cD
	ap = g
au:
	e9 = m.G1
	if ap != 0 {
		goto av
	}
	cF = 1
aw:
	if cF != 0 {
		goto ax
	}
	a1 = a0
ay:
	fe = m.G1
	if fe == 0 {
		goto az
	}
	cH = a1
	cI = ap
aA:
	cJ = cH
	bC = cI
aB:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto aC
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a2 = cK
	cL = base.B2i32(cK < fh)
aD:
	if cL != 0 {
		goto aE
	}
	cM = 1
aF:
	if cM != 0 {
		goto aG
	}
	bI = a2
aH:
	f1 = m.G1
	if f1 == 0 {
		goto aI
	}
d:
	f3 = m.G1
	if f3 == 0 {
		goto aJ
	}
	cX = aZ
aK:
	cY = cX
aL:
	f7 = m.G1
	if f7 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + -64
	c3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	da = *(*int32)(unsafe.Add(a, uint32(d)+28))
	db = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+40))
	de = *(*int32)(unsafe.Add(a, uint32(d)+44))
	df = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+56))
	di = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = c4
	a9 = dj
	ba = c5
	g = c6
	X = c7
	n = c8
	bK = c9
	bL = da
	bM = db
	ar = dc
	as = dd
	bb = de
	bc = df
	at = dg
	au = dh
	av = di
	goto i
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = L
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = K
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - -64
	m.StepsLeft = c
	return 0
j:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	s = dq
	goto k
l:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	aw = a9 - 1
	b = ds
	ax = 0
	f = dt
	goto m
n:
	switch aw {
	case 0:
		cY = ax
		goto aL
	case 1:
	default:
		j = l
		cj = aw
		t = ba
		ck = X
		cl = ax
		aK = ar
		aL = as
		aM = bb
		aN = bc
		aO = at
		aP = au
		aQ = av
		goto aj
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)+48))
	bO = f + bN
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = bO
	dv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = base.B2i32(0 < f)
	bd = bO
	az = dv
	h = bN + 1
	goto o
p:
	if ay != 0 {
		bP = X + 8
		bQ = 0
		N = f - 1
		w = az + f
		goto q
	}
	bn = ay
	bo = bd
	bp = X
	ab = az
	bq = ar
	br = as
	al = f - 1
	bs = at
	bt = au
	bu = av
	goto ab
s:
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	O = o + h
	aA = dy
	p = o + n
	goto t
u:
	m.StepsLeft = c - 1
	dA = Fn1875(m, l, aA)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		y = l
		z = x
		A = O
		B = g
		C = o
		D = aA
		E = p
		F = be
		G = h
		H = N
		I = bf
		J = w
		K = bg
		L = 0
		goto a
	}
	q = dA
	goto v
w:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = dE
	aB = dD
	P = base.B2i32(N <= o)
	goto x
y:
	if P != 0 {
		af = O
		bi = aB
		goto F
	}
	ae = base.B2i32(i < aB)
	goto z
A:
	bV = dG
	goto B
C:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(s == 1) != 0 {
		goto aN
	}
	bh = O
aO:
	dK = m.G1
	if dK == 0 {
		aD = bh
		ah = i
		aa = ae
		goto b
	}
	aC = bh
	goto D
aN:
	m.StepsLeft = c - 1
	dI = Fn1851(m, b, 53, p, w, O)
	a = m.M
	c = m.StepsLeft
	bW = 1
	dJ = m.G1
	if dJ == bW {
		y = l
		z = x
		A = O
		B = g
		C = o
		D = i
		E = p
		F = ae
		G = h
		H = N
		I = q
		J = w
		K = P
		L = bW
		goto a
	}
	bh = dI
	goto aO
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Y = bX + i*20
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Y))) = 53
	aD = aC
	ah = Y
	aa = bX
	goto b
G:
	ag = bi
	goto H
I:
	bY = dM
	goto J
K:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(s == 2) != 0 {
		goto aP
	}
	bj = af
aQ:
	dR = m.G1
	if dR == 0 {
		aD = bj
		ah = i
		aa = ag
		goto b
	}
	bk = bj
	goto L
aP:
	m.StepsLeft = c - 1
	dP = Fn1851(m, b, 54, p, g, af)
	a = m.M
	c = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		y = l
		z = x
		A = af
		B = g
		C = o
		D = i
		E = p
		F = ag
		G = h
		H = N
		I = q
		J = w
		K = P
		L = 2
		goto a
	}
	bj = dP
	goto aQ
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = bZ + i*20
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Z))) = 54
	b0 = Z
	b1 = bZ
	goto N
O:
	dU = *(*int32)(unsafe.Add(a, uint32(b)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+83)))
	aE = dV
	goto P
Q:
	if aE != 0 {
		aG = aE
		aH = ah
		ak = p
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b2 = dX + dY*20
	b3 = b2 - 19
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	bl = b3
	Q = b2
	ai = base.B2i32(dZ == 0)
	goto R
S:
	if ai != 0 {
		aF = bl
		goto W
	}
	aj = Q - 20
	goto T
U:
	m.StepsLeft = c - 1
	Fn1841(m, b, aj, q, -2)
	a = m.M
	c = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		y = l
		z = x
		A = aj
		B = g
		C = o
		D = Q
		E = ai
		F = aa
		G = h
		H = N
		I = q
		J = w
		K = P
		L = 3
		goto a
	}
	goto V
X:
	b4 = base.B2i32(q == 0)
	if q == 0 {
		aG = aF
		aH = Q
		ak = b4
		goto c
	}
	d5 = 254
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(d5)
	b5 = Q - 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = q
	b6 = b5
	b7 = b4
	goto Y
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < aI {
		goto aR
	}
	bm = ak
aS:
	b9 = x + 16
	aJ = o + 1
	ca = base.B2i32(f != aJ)
	if f != aJ {
		x = b9
		bR = ca
		o = aJ
		bS = aI
		bT = bm
		be = aa
		bf = q
		bg = P
		goto r
	}
	cb = b9
	cc = ca
	cd = aJ
	ce = aI
	cf = bm
	goto aa
aR:
	b8 = aI * 20
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d8 = 128
	*(*uint16)(unsafe.Add(a, uint32(b8+d7-18))) = uint16(d8)
	bm = b8
	goto aS
ac:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+112))
	am = base.B2i32(ab < ea)
	goto ad
ae:
	cg = eb
	goto af
ag:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(s == 4) != 0 {
		goto aT
	}
	ch = am
aU:
	ef = m.G1
	if ef == 0 {
		goto aV
	}
	ci = ch
	goto ah
aT:
	m.StepsLeft = c - 1
	ed = Fn1851(m, b, 81, n, h, al)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		y = am
		z = bn
		A = bo
		B = g
		C = bp
		D = ab
		E = bq
		F = br
		G = h
		H = al
		I = bs
		J = bt
		K = bu
		L = 4
		goto a
	}
	ch = ed
	goto aU
aV:
	m.StepsLeft = c
	return h
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	eh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = eh + ab*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(an))) = 81
	m.StepsLeft = c
	return h
ak:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if cm == 0 {
		goto aW
	}
	co = cm - 1
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(co)
	ek = *(*int32)(unsafe.Add(a, uint32(co&255<<2+j)+132))
	cp = ek
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	el = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aR = cq
	r = cp
	ao = base.B2i32(cq < el)
	goto al
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+48))
	cn = ej + 1
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = cn
	cp = cn
	goto aX
am:
	cr = em
	goto an
ao:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(s == 5) != 0 {
		goto aY
	}
	bA = aR
aZ:
	e5 = m.G1
	if e5 == 0 {
		cD = bA
		aZ = ao
		goto as
	}
	aY = bA
	goto ap
aY:
	bv = 0
	eo = m.G1
	if eo == 2 {
		goto a0
	}
	u = b
	aS = 28
	aT = t
	aU = g
	aV = n
	bw = f
	cs = bv
a1:
	eA = m.G1
	if eA == 2 {
		goto a2
	}
	ct = bv
a3:
	eH = m.G1
	eI = m.G1
	if eI != 0 {
		goto a4
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)+108))
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+112))
	aW = cu
	cv = base.B2i32(cu < eJ)
a5:
	if cv != 0 {
		goto a6
	}
	cw = 1
a7:
	if cw != 0 {
		goto a8
	}
	aX = aW
a9:
	eO = m.G1
	if eO == 0 {
		goto ba
	}
bb:
	bz = aX
bc:
	eQ = m.G1
	if eQ == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e4 = m.G1
	if e4 == 1 {
		y = j
		z = aR
		A = t
		B = g
		C = r
		D = ao
		E = aK
		F = aL
		G = aM
		H = aN
		I = aO
		J = aP
		K = aQ
		L = 5
		goto a
	}
	bA = cz
	goto aZ
a0:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 28
	es = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(R)))
	eu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(R)+24))
	u = et
	aS = eu
	aT = ev
	aU = ew
	aV = ex
	bw = ey
	cs = ez
	goto a1
be:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = aW
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	cz = 0
	goto e
a2:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ct = eG
	goto a3
a4:
	aW = cs
	cv = bv
	goto a5
a6:
	cw = eH
	goto a7
a8:
	eK = m.G1
	cx = 0
	if base.B2i32(eK == cx)|base.B2i32(ct == cx) != 0 {
		goto bf
	}
	bx = aW
bg:
	eN = m.G1
	if eN == 0 {
		bz = bx
		goto bc
	}
	aX = bx
	goto a9
bf:
	m.StepsLeft = c - 1
	eL = Fn1851(m, u, aS, aT, aU, aV)
	a = m.M
	c = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto be
	}
	bx = eL
	goto bg
ba:
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = aX + 1
	eP = *(*int32)(unsafe.Add(a, uint32(u)+104))
	S = eP + aX*20
	by = 0
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aT
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(by)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(by)
	goto bb
bd:
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+83)))
	if eS == 0 {
		goto bh
	}
bi:
	cz = bz
	goto e
bh:
	eT = *(*int32)(unsafe.Add(a, uint32(u)+104))
	cy = eT + bz*20
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = bw
	eU = 253
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(eU)
	goto bi
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = cA + aY*20
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ac))) = 64796
	cB = ac
	cC = cA
	goto ar
at:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a0 = cE
	ap = base.B2i32(cE < e8)
	goto au
av:
	cF = e9
	goto aw
ax:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(s == 6) != 0 {
		goto bj
	}
	bB = a0
bk:
	fd = m.G1
	if fd == 0 {
		cJ = bB
		bC = ap
		goto aB
	}
	a1 = bB
	goto ay
bj:
	m.StepsLeft = c - 1
	fb = Fn1851(m, b, 98, n, f, r)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		y = j
		z = a0
		A = t
		B = ap
		C = r
		D = aZ
		E = aK
		F = aL
		G = aM
		H = aN
		I = aO
		J = aP
		K = aQ
		L = 6
		goto a
	}
	bB = fb
	goto bk
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = cG + a1*20
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ad))) = 98
	cH = ad
	cI = cG
	goto aA
aC:
	a2 = cJ
	cL = bC
	goto aD
aE:
	cM = ff
	goto aF
aG:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(s == 7) != 0 {
		goto bl
	}
	cV = a2
bm:
	f0 = m.G1
	if f0 == 0 {
		goto d
	}
	bI = cV
	goto aH
bl:
	bD = 0
	fj = m.G1
	if fj == 2 {
		goto bn
	}
	v = b
	a3 = 140
	a4 = t
	a5 = r
	a6 = n
	bE = f
	cN = bD
bo:
	fv = m.G1
	if fv == 2 {
		goto bp
	}
	cO = bD
bq:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto br
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+108))
	fE = *(*int32)(unsafe.Add(a, uint32(v)+112))
	a7 = cP
	cQ = base.B2i32(cP < fE)
bs:
	if cQ != 0 {
		goto bt
	}
	cR = 1
bu:
	if cR != 0 {
		goto bv
	}
	a8 = a7
bw:
	fJ = m.G1
	if fJ == 0 {
		goto bx
	}
by:
	bH = a8
bz:
	fL = m.G1
	if fL == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fZ = m.G1
	if fZ == 1 {
		y = j
		z = a2
		A = t
		B = bC
		C = r
		D = aZ
		E = aK
		F = aL
		G = aM
		H = aN
		I = aO
		J = aP
		K = aQ
		L = 7
		goto a
	}
	cV = cU
	goto bm
bn:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 28
	fn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	fp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(U)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(U)+24))
	v = fo
	a3 = fp
	a4 = fq
	a5 = fr
	a6 = fs
	bE = ft
	cN = fu
	goto bo
bB:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = a7
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 28
	cU = 0
	goto f
bp:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cO = fB
	goto bq
br:
	a7 = cN
	cQ = bD
	goto bs
bt:
	cR = fC
	goto bu
bv:
	fF = m.G1
	cS = 0
	if base.B2i32(fF == cS)|base.B2i32(cO == cS) != 0 {
		goto bC
	}
	bF = a7
bD:
	fI = m.G1
	if fI == 0 {
		bH = bF
		goto bz
	}
	a8 = bF
	goto bw
bC:
	m.StepsLeft = c - 1
	fG = Fn1851(m, v, a3, a4, a5, a6)
	a = m.M
	c = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bB
	}
	bF = fG
	goto bD
bx:
	*(*int32)(unsafe.Add(a, uint32(v)+108)) = a8 + 1
	fK = *(*int32)(unsafe.Add(a, uint32(v)+104))
	V = fK + a8*20
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a4
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(bG)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(bG)
	goto by
bA:
	fM = *(*int32)(unsafe.Add(a, uint32(v)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+83)))
	if fN == 0 {
		goto bE
	}
bF:
	cU = bH
	goto f
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(v)+104))
	cT = fO + bH*20
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = bE
	fP = 253
	*(*uint8)(unsafe.Add(a, uint32(cT)+1)) = uint8(fP)
	goto bF
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = f2 + bI*20
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(aq))) = 64908
	goto d
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < cW {
		goto bG
	}
bH:
	if r == 0 {
		goto g
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if 7 < uint32(bJ) {
		goto g
	}
	f6 = bJ + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(bJ<<2+j)+132)) = r
g:
	cX = t
	goto aK
bG:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f5 = 16
	*(*uint16)(unsafe.Add(a, uint32(f4+cW*20-18))) = uint16(f5)
	goto bH
aM:
	m.StepsLeft = c
	return cY
}
func Fn2644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var a7, cu, cv, ar, as, cw, a8, a9, N, at, cx, ba, O, cy, bb, C int64
	var au, cz, j, bc, av, bd, be, bf, D, aw, bg, P, bh, o, cA, bi int64
	var cB, E, Q, R, u, ax, bj, cC, bk, cD, h, bl, cE, cF, cG, bm int64
	var cH, i, S, bn, bo, cI, T, U int64
	var ay, cJ, cK, cL, cM, cN, k, cO, cP, cQ, cR, cS, v, bp, l, bq int32
	var br, cT, cU, cV, cW, cX, cY, cZ, F, c0, c1, bs, bt, c2, e, V int32
	var W, c3, bu, c4, bv, az, c5, c6, c7, c8, c9, X, da, db, dc, dd int32
	var Y, p, bw, bx, de, df, dg, dh, di, dj, dk, aA, dl, dm, Z, g int32
	var dn, do, aa, dp, by, dq, bz, dr, ds, dt, du, dv, bA, aB, dw, dx int32
	var G, dy, bB, dz, dA, bC, dB, bD, dC, dD, bE, dE, bF, bG, aC, dF int32
	var dG, dH, dI, bH, bI, bJ, dJ, dK, dL, dM, dN, dO, ab, dP, dQ, dR int32
	var ac, dS, aD, dT, bK, dU, dV, bL, b, dW, bM, H, w, dX, bN, dY int32
	var bO, dZ, d0, d1, aE, d2, d3, ad, d4, ae, d5, d6, bP, bQ, x, y int32
	var af, d7, bR, ag, aF, aG, aH, d8, d9, ah, ai, ea, bS, bT, bU, I int32
	var bV, bW, eb, q, aI, ec, ed, bX, J, ee, ef, eg, eh, aj, bY, bZ int32
	var ei, r, aJ, ej, ek, b0, K, el, em, en, eo, ep, c, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, eq, ca, cb, cc, z, ak, aK, er, es, et int32
	var eu, cd, ce, cf, aL, ev, s, aM, ew, ex, cg, L, ey, ez, eA, eB int32
	var eC, eD, eE, d, ch, ci, cj, ck, cl, cm, cn, co, cp, eF, al, am int32
	var an, ao, ap, eG, eH, eI, eJ, eK, eL, n, eM, eN, eO int32
	var eP, A, aN, aO, eQ, eR, cq, t, aP, eS, eT, eU, eV, eW, cr, aQ float64
	var aR, aS, aT, aU, eX, eY, eZ, e0, e1, aV, aW, e2, e3, e4, e5, e6 float64
	var aX, aY, e7, e8, e9, fa, fb, fc, fd, cs, B, aZ, fe, ff, fg, fh float64
	var fi, a0, ct, a1, a2, fj, fk, fl, fm, fn, a3, a4, fo, fp, fq, fr float64
	var fs, a5, a6, ft, fu, fv, fw, fx, aq float64
	_, _, _ = eh, eo, eB
	a7 = 0
	ay = 0
	cJ = m.G1
	if cJ == 2 {
		goto n
	}
	v = l0
	bp = l1
	l = l2
	ar = a7
	as = a7
	bq = ay
	br = ay
	A = float64(0)
o:
	cT = m.G1
	if cT == 2 {
		goto p
	}
	F = ay
q:
	c0 = m.G1
	if c0 == 0 {
		goto r
	}
	e = bp
	V = bq
	W = br
s:
	c3 = m.G1
	if W != 0 {
		goto t
	}
	bu = 1
u:
	if bu != 0 {
		goto v
	}
	bK = v
w:
	dU = m.G1
	if dU == 0 {
		goto x
	}
	bL = bK
y:
	b = bL
z:
	dW = m.G1
	if dW == 0 {
		goto A
	}
	N = ar
	at = as
	H = V
	w = W
B:
	dX = m.G1
	if w != 0 {
		goto C
	}
	bN = 1
D:
	if bN != 0 {
		goto E
	}
	O = N
F:
	d1 = m.G1
	if d1 != 0 {
		goto G
	}
	aE = base.B2i32(b == 0)
H:
	d2 = m.G1
	if d2 == 0 {
		goto I
	}
	C = O
	au = at
	ad = aE
J:
	d4 = m.G1
	if d4 == 0 {
		goto K
	}
	j = au
	ae = ad
L:
	d5 = m.G1
	if d5 == 0 {
		goto M
	}
	x = l
	D = C
	aw = j
	y = ae
	af = w
	aO = A
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	aG = y
	aH = af
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(F == 2) != 0 {
		goto Q
	}
	cq = aO
R:
	P = D
	ah = aG
	ai = aH
	t = cq
g:
	ea = m.G1
	if ea == 0 {
		goto S
	}
	I = x
	bh = P
	o = aw
	bV = ah
	bW = ai
	cr = t
T:
	eb = m.G1
	if eb == 0 {
		goto U
	}
	aj = I
	ax = bh
	bj = o
	bY = bV
	bZ = bW
	aR = cr
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
	z = aj
	ak = bY
	aK = bZ
X:
	er = m.G1
	if er == 0 {
		goto Y
	}
Z:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(F == 3) != 0 {
		goto aa
	}
	cs = aR
ab:
	B = cs
h:
	eu = m.G1
	if eu == 0 {
		goto ac
	}
	aL = z
i:
	ev = m.G1
	if ev == 0 {
		goto ad
	}
a:
	eF = m.G1
	if eF == 0 {
		goto ae
	}
af:
	m.StepsLeft = f
	return
n:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 44
	cN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(k)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eP = *(*float64)(unsafe.Add(a, uint32(k)+24))
	cv = *(*int64)(unsafe.Add(a, uint32(k)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = cO
	bp = cS
	l = cP
	ar = cu
	as = cv
	bq = cQ
	br = cR
	A = eP
	goto o
e:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ap
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = an
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ao
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 44
	m.StepsLeft = f
	return
p:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	F = cZ
	goto q
r:
	c1 = m.G0
	bs = c1 - 32
	m.G0 = bs
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(bt)+16)))
	e = bs
	V = bt
	W = base.B2i32(c2 < 0)
	goto s
t:
	bu = c3
	goto u
v:
	c4 = m.G1
	bv = 0
	if base.B2i32(c4 == bv)|base.B2i32(F == bv) != 0 {
		goto ag
	}
	aD = v
ah:
	dT = m.G1
	if dT == 0 {
		b = aD
		goto z
	}
	bK = aD
	goto w
ag:
	az = 0
	c5 = m.G1
	if c5 == 2 {
		goto ai
	}
	Y = v
	p = 40
	bw = az
	bx = az
aj:
	de = m.G1
	if de == 2 {
		goto ak
	}
	aA = az
al:
	dl = m.G1
	if dl == 0 {
		goto am
	}
	Z = bw
	g = bx
an:
	dn = m.G1
	if dn == 0 {
		goto ao
	}
	aa = Y
ap:
	dp = m.G1
	if aa != 0 {
		goto aq
	}
	by = 1
ar:
	if by != 0 {
		goto as
	}
at:
	dt = m.G1
	if dt == 0 {
		goto au
	}
j:
	dv = m.G1
	if dv == 0 {
		goto av
	}
	aB = aa
aw:
	dw = m.G1
	if dw == 0 {
		goto ax
	}
	G = Z
ay:
	dy = m.G1
	if G != 0 {
		goto az
	}
	bB = 1
aA:
	if bB != 0 {
		goto aB
	}
	bE = G
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	bG = bE
aE:
	aC = bG
aF:
	dF = m.G1
	if dF == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dS = m.G1
	if dS == 1 {
		al = v
		am = l
		T = ar
		U = as
		an = V
		ao = W
		aq = A
		ap = 0
		goto e
	}
	aD = ac
	goto ah
ai:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	db = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = da
	p = db
	bw = dd
	bx = dc
	goto aj
k:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bJ
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bI
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	ac = 0
	goto f
ak:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aA = dk
	goto al
am:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(0 < p)
	g = dm
	goto an
ao:
	if Z != 0 {
		aB = Y
		goto aw
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	aa = base.B2i32(do&144 == 0)
	goto ap
aq:
	by = dp
	goto ar
as:
	dq = m.G1
	bz = 0
	if base.B2i32(dq == bz)|base.B2i32(aA == bz) != 0 {
		goto aH
	}
aI:
	ds = m.G1
	if ds == 0 {
		goto j
	}
	goto at
aH:
	m.StepsLeft = f - 1
	Fn1723(m, g)
	a = m.M
	f = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bH = aa
		bI = Z
		bJ = 0
		goto k
	}
	goto aI
au:
	du = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(du)
	goto j
av:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bA
	ac = bA
	goto f
ax:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	G = base.B2i32(p <= dx)
	goto ay
az:
	bB = dy
	goto aA
aB:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aA == 1) != 0 {
		goto aJ
	}
	bD = G
aK:
	dC = m.G1
	if dC == 0 {
		goto aL
	}
	bE = bD
	goto aC
aJ:
	m.StepsLeft = f - 1
	dA = Fn1719(m, g, p, 0)
	a = m.M
	f = m.StepsLeft
	bC = 1
	dB = m.G1
	if dB == bC {
		bH = aB
		bI = G
		bJ = bC
		goto k
	}
	bD = dA
	goto aK
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = dD
	goto aF
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bF
	bG = bF
	goto aE
aG:
	dG = 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if aC == 0 {
		goto aM
	}
	if p != 0 {
		goto aN
	}
aO:
	dI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = dI
	goto f
aM:
	ac = 0
	goto f
aN:
	base.MemoryFill(m, aC, int32(0), p)
	goto aO
x:
	dV = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bL = dV
	goto y
A:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	cw = int64(*(*uint16)(unsafe.Add(a, uint32(bM)+16)))
	a8 = int64(1) << (uint(cw) % 64)
	a9 = a8 & 1125899907104772
	N = a8
	at = a9
	H = bM
	w = base.B2i32(a9 == 0)
	goto B
C:
	bN = dX
	goto D
E:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(F == 1) != 0 {
		goto aP
	}
aQ:
	d0 = m.G1
	if d0 != 0 {
		goto aR
	}
	cx = int64(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	ba = int64(1) << (uint(cx) % 64)
aS:
	O = ba
	goto F
aP:
	m.StepsLeft = f - 1
	Fn1829(m, H, 0)
	a = m.M
	f = m.StepsLeft
	bO = 1
	dZ = m.G1
	if dZ == bO {
		al = b
		am = l
		T = N
		U = at
		an = H
		ao = w
		aq = A
		ap = bO
		goto e
	}
	goto aQ
aR:
	ba = N
	goto aS
G:
	aE = H
	goto H
I:
	if aE != 0 {
		goto a
	}
	if O&6148914691236517205 == 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bb = cy + 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	C = O & 1347440720
	au = bb
	ad = d3
	goto J
K:
	if ad != 0 {
		aj = l
		ax = C
		bj = au
		bY = ad
		bZ = w
		aR = A
		goto V
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j = cz
	ae = base.B2i32(C != 0)
	goto L
M:
	if ae != 0 {
		I = l
		bh = C
		o = j
		bV = ae
		bW = w
		cr = A
		goto T
	}
	bc = j - 4503599627370496
	if uint64(bc) <= 18437736874454810624 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(j)
	be = bc
	bf = j
	aN = float64(0)
aU:
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d6)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aN
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+16)))
	x = bP
	D = be
	aw = bf
	y = bQ
	af = base.B2i32(bQ&8 == 0)
	aO = aN
	goto N
aT:
	av = base.I64_rem_s(j, int64(16384))
	bd = j - av
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(bd)
	be = av
	bf = bd
	aN = base.F64_convert_i64_s(av)
	goto aU
O:
	if af == 0 {
		goto aV
	}
	bR = 0
	ag = base.B2i32(y&36 == bR)
	if ag == bR {
		goto aW
	}
	aF = y & 18
	if aF == 0 {
		P = D
		ah = aF
		ai = ag
		t = float64(0)
		goto g
	}
	aG = aF
	aH = ag
	goto P
aV:
	eQ = *(*float64)(unsafe.Add(a, uint32(x)))
	P = D
	ah = y
	ai = af
	t = eQ
	goto g
aW:
	bg = *(*int64)(unsafe.Add(a, uint32(x)))
	P = bg
	ah = y
	ai = ag
	t = base.F64_convert_i64_s(bg)
	goto g
Q:
	m.StepsLeft = f - 1
	eR = Fn1669(m, x)
	a = m.M
	f = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		al = b
		am = x
		T = D
		U = aw
		an = aG
		ao = aH
		aq = aO
		ap = 2
		goto e
	}
	cq = eR
	goto R
S:
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = t
	aP = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aP
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(aP, t)
	bS = base.F64_gt(base.F64_abs(aP), base.F64_abs(t))
	if bS != 0 {
		goto aX
	}
	bT = e + 24
aY:
	eS = *(*float64)(unsafe.Add(a, uint32(bT)))
	eT = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bS != 0 {
		goto aZ
	}
	bU = e + 16
a0:
	eU = *(*float64)(unsafe.Add(a, uint32(bU)))
	eV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eT, base.F64_add(eU, base.F64_sub(eS, eV)))
	eW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eW
	goto a
aX:
	bT = e + 16
	goto aY
aZ:
	bU = e + 24
	goto a0
U:
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if aI&36 != 0 {
		goto a1
	}
	if aI&8 != 0 {
		goto a2
	}
	bi = 0
	if aI&18 == 0 {
		u = bi
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ec == 0 {
		u = bi
		goto b
	}
	ed = m.G0
	bX = 16
	J = ed - bX
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	m.StepsLeft = f - 1
	eh = Fn1831(m, ee, J+8, ef, eg)
	a = m.M
	f = m.StepsLeft
	cB = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + bX
	E = cB
l:
	if E < 0 {
		R = E
		goto m
	}
	Q = E
a3:
	if o <= 0 {
		u = Q
		goto b
	}
	if uint64(Q) <= uint64(o^9223372036854775807) {
		u = Q
		goto b
	}
	aL = I
	goto i
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u + o
	goto a
m:
	if 0 <= o {
		u = R
		goto b
	}
	if R+1 < -9223372036854775807-o {
		aL = I
		goto i
	}
	u = R
	goto b
a1:
	cA = *(*int64)(unsafe.Add(a, uint32(q)))
	E = cA
	goto l
a2:
	aQ = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(aQ, float64(-9.223372036854775e+18)) != 0 {
		R = int64(-9223372036854775807 - 1)
		goto m
	}
	if base.F64_gt(aQ, float64(9.223372036854775e+18)) != 0 {
		Q = 9223372036854775807
		goto a3
	}
	E = base.I64_trunc_sat_f64_s(aQ)
	goto l
W:
	if ax == 0 {
		ca = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ca)
		cb = *(*int32)(unsafe.Add(a, uint32(aj)))
		cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+16)))
		z = cb
		ak = cc
		aK = base.B2i32(cc&8 == ca)
		goto X
	}
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if aJ&36 != 0 {
		goto a4
	}
	if aJ&8 != 0 {
		goto a5
	}
	bk = 0
	if aJ&18 == 0 {
		h = bk
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ej == 0 {
		h = bk
		goto c
	}
	ek = m.G0
	b0 = 16
	K = ek - b0
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(r)+8))
	em = *(*int32)(unsafe.Add(a, uint32(r)+12))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	m.StepsLeft = f - 1
	eo = Fn1831(m, el, K+8, em, en)
	a = m.M
	f = m.StepsLeft
	cD = *(*int64)(unsafe.Add(a, uint32(K)+8))
	m.G0 = K + b0
	h = cD
c:
	ep = m.G0
	c = ep - 32
	if uint64(h-4503599627370496) <= 18437736874454810624 {
		goto a6
	}
	aX = base.F64_convert_i64_s(h)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aX
	aY = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aY
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aY, aX)
	b7 = base.F64_gt(base.F64_abs(aY), base.F64_abs(aX))
	if b7 != 0 {
		goto a7
	}
	b8 = c + 24
a8:
	e7 = *(*float64)(unsafe.Add(a, uint32(b8)))
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b7 != 0 {
		goto a9
	}
	b9 = c + 16
ba:
	e9 = *(*float64)(unsafe.Add(a, uint32(b9)))
	fa = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(e8, base.F64_add(e9, base.F64_sub(e7, fa)))
	fb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fb
bb:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if eq == 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE + h
	goto a
a4:
	cC = *(*int64)(unsafe.Add(a, uint32(r)))
	h = cC
	goto c
a5:
	aS = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(aS, float64(-9.223372036854775e+18)) != 0 {
		goto bc
	}
	if base.F64_gt(aS, float64(9.223372036854775e+18)) != 0 {
		goto bd
	}
	h = base.I64_trunc_sat_f64_s(aS)
	goto c
bc:
	h = int64(-9223372036854775807 - 1)
	goto c
bd:
	h = 9223372036854775807
	goto c
a6:
	bl = base.I64_rem_s(h, int64(16384))
	aT = base.F64_convert_i64_s(h - bl)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aT
	aU = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aU
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aU, aT)
	b1 = base.F64_gt(base.F64_abs(aU), base.F64_abs(aT))
	if b1 != 0 {
		goto be
	}
	b2 = c + 24
bf:
	eX = *(*float64)(unsafe.Add(a, uint32(b2)))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b1 != 0 {
		goto bg
	}
	b3 = c + 16
bh:
	eZ = *(*float64)(unsafe.Add(a, uint32(b3)))
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eY, base.F64_add(eZ, base.F64_sub(eX, e0)))
	e1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = e1
	aV = base.F64_convert_i64_s(bl)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aV
	aW = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aW
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aW, aV)
	b4 = base.F64_gt(base.F64_abs(aW), base.F64_abs(aV))
	if b4 != 0 {
		goto bi
	}
	b5 = c + 24
bj:
	e2 = *(*float64)(unsafe.Add(a, uint32(b5)))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b4 != 0 {
		goto bk
	}
	b6 = c + 16
bl:
	e4 = *(*float64)(unsafe.Add(a, uint32(b6)))
	e5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(e3, base.F64_add(e4, base.F64_sub(e2, e5)))
	e6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = e6
	goto bb
be:
	b2 = c + 16
	goto bf
bg:
	b3 = c + 24
	goto bh
bi:
	b5 = c + 16
	goto bj
bk:
	b6 = c + 24
	goto bl
a7:
	b8 = c + 16
	goto a8
a9:
	b9 = c + 24
	goto ba
Y:
	if aK == 0 {
		goto bm
	}
	if ak&36 != 0 {
		goto bn
	}
	if ak&18 == 0 {
		B = float64(0)
		goto h
	}
	goto Z
bm:
	fc = *(*float64)(unsafe.Add(a, uint32(z)))
	B = fc
	goto h
bn:
	cF = *(*int64)(unsafe.Add(a, uint32(z)))
	B = base.F64_convert_i64_s(cF)
	goto h
aa:
	m.StepsLeft = f - 1
	fd = Fn1669(m, z)
	a = m.M
	f = m.StepsLeft
	et = m.G1
	if et == 1 {
		al = b
		am = z
		T = ax
		U = bj
		an = ak
		ao = aK
		aq = aR
		ap = 3
		goto e
	}
	cs = fd
	goto ab
ac:
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = B
	aZ = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aZ
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(aZ, B)
	cd = base.F64_gt(base.F64_abs(aZ), base.F64_abs(B))
	if cd != 0 {
		goto bo
	}
	ce = e + 24
bp:
	fe = *(*float64)(unsafe.Add(a, uint32(ce)))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cd != 0 {
		goto bq
	}
	cf = e + 16
br:
	fg = *(*float64)(unsafe.Add(a, uint32(cf)))
	fh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ff, base.F64_add(fg, base.F64_sub(fe, fh)))
	fi = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fi
	goto a
bo:
	ce = e + 16
	goto bp
bq:
	cf = e + 24
	goto br
ad:
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if aM&36 != 0 {
		goto bs
	}
	if aM&8 != 0 {
		goto bt
	}
	bm = 0
	if aM&18 == 0 {
		i = bm
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ew == 0 {
		i = bm
		goto d
	}
	ex = m.G0
	cg = 16
	L = ex - cg
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	m.StepsLeft = f - 1
	eB = Fn1831(m, ey, L+8, ez, eA)
	a = m.M
	f = m.StepsLeft
	cH = *(*int64)(unsafe.Add(a, uint32(L)+8))
	m.G0 = L + cg
	i = cH
d:
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(eC)
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(S-4503599627370496) <= 18437736874454810624 {
		goto bu
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(S)
	ct = float64(0)
bv:
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(eD)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = ct
	eE = m.G0
	d = eE - 32
	if uint64(i-4503599627370496) <= 18437736874454810624 {
		goto bw
	}
	a5 = base.F64_convert_i64_s(i)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a5
	a6 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a6
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a6, a5)
	cn = base.F64_gt(base.F64_abs(a6), base.F64_abs(a5))
	if cn != 0 {
		goto bx
	}
	co = d + 24
by:
	ft = *(*float64)(unsafe.Add(a, uint32(co)))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cn != 0 {
		goto bz
	}
	cp = d + 16
bA:
	fv = *(*float64)(unsafe.Add(a, uint32(cp)))
	fw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fu, base.F64_add(fv, base.F64_sub(ft, fw)))
	fx = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fx
bB:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI + i
	goto a
bs:
	cG = *(*int64)(unsafe.Add(a, uint32(s)))
	i = cG
	goto d
bt:
	a0 = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(a0, float64(-9.223372036854775e+18)) != 0 {
		goto bC
	}
	if base.F64_gt(a0, float64(9.223372036854775e+18)) != 0 {
		goto bD
	}
	i = base.I64_trunc_sat_f64_s(a0)
	goto d
bC:
	i = int64(-9223372036854775807 - 1)
	goto d
bD:
	i = 9223372036854775807
	goto d
bu:
	bn = base.I64_rem_s(S, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(S - bn)
	ct = base.F64_convert_i64_s(bn)
	goto bv
bw:
	bo = base.I64_rem_s(i, int64(16384))
	a1 = base.F64_convert_i64_s(i - bo)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a1
	a2 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a2
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a2, a1)
	ch = base.F64_gt(base.F64_abs(a2), base.F64_abs(a1))
	if ch != 0 {
		goto bE
	}
	ci = d + 24
bF:
	fj = *(*float64)(unsafe.Add(a, uint32(ci)))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ch != 0 {
		goto bG
	}
	cj = d + 16
bH:
	fl = *(*float64)(unsafe.Add(a, uint32(cj)))
	fm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fk, base.F64_add(fl, base.F64_sub(fj, fm)))
	fn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fn
	a3 = base.F64_convert_i64_s(bo)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a3
	a4 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a4
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a4, a3)
	ck = base.F64_gt(base.F64_abs(a4), base.F64_abs(a3))
	if ck != 0 {
		goto bI
	}
	cl = d + 24
bJ:
	fo = *(*float64)(unsafe.Add(a, uint32(cl)))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ck != 0 {
		goto bK
	}
	cm = d + 16
bL:
	fq = *(*float64)(unsafe.Add(a, uint32(cm)))
	fr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fp, base.F64_add(fq, base.F64_sub(fo, fr)))
	fs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fs
	goto bB
bE:
	ci = d + 16
	goto bF
bG:
	cj = d + 24
	goto bH
bI:
	cl = d + 16
	goto bJ
bK:
	cm = d + 24
	goto bL
bx:
	co = d + 16
	goto by
bz:
	cp = d + 24
	goto bA
ae:
	m.G0 = e + 32
	goto af
}
func Fn2827(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dH, dI, dJ, dK, dL, A, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, e, G, bW, bX, bY, U, V, bZ, W, X, Y, dX, dY, dZ int32
	var d0, d1, d2, d3, h, d4, d5, b0, d6, a0, d, d7, d8, d9, ea, O int32
	var Z, c, eb, b1, ec, b2, ed, ee, ao, ef, b3, a1, eg, eh, b4, ei int32
	var B, ej, ek, b5, aa, b6, el, a2, em, b7, a3, ap, en, b8, b9, a4 int32
	var ca, cb, eo, cc, ab, aq, cd, ep, u, P, eq, er, es, ac, ad, a5 int32
	var ar, et, a6, a7, eu, ev, ce, cf, Q, a8, as, cg, ew, ch, ci, ex int32
	var ey, ez, cj, at, ck, cl, a9, ba, cm, eA, bb, cn, bc, J, eB, eC int32
	var eD, eE, eF, eG, eH, eI, co, bd, cp, v, R, cq, cr, cs, eJ, eK int32
	var ae, af, be, au, eL, bf, bg, eM, eN, ct, cu, S, bh, av, cv, eO int32
	var cw, cx, eP, eQ, eR, cy, aw, cz, cA, bi, bj, cB, eS, bk, cC, bl int32
	var K, eT, eU, eV, eW, eX, eY, eZ, e0, cD, ax, bm, bn, w, cE, cF int32
	var cG, cH, cI, e1, ag, ah, bo, ay, e2, bp, bq, e3, e4, cJ, cK, T int32
	var br, az, cL, e5, cM, cN, e6, e7, e8, cO, aA, cP, cQ, bs, bt, cR int32
	var e9, bu, cS, bv, L, fa, fb, fc, fd, fe, ff, fg, fh, cT, bw, bx int32
	var by, cU, cV, cW, cX, cY, bz, bA, cZ, bB, bC, fi, fj, aB, fk, c0 int32
	var z, c1, ai, c2, aj, ak, x, fl, c3, c4, aC, f, fm, fn, fo, fp int32
	var fq, fr, fs, aD, ft, c5, c6, C, c7, E, c8, fu, fv, c9, da, g int32
	var bD, fw, fx, fy, db, bE, fz, fA, fB, dc, bF, fC, fD, fE, aE, fF int32
	var dd, bG, fG, fH, fI, de, bH, fJ, fK, fL, df, bI, fM, fN, fO, dg int32
	var aF, fP, fQ, fR, fS, fT, bJ, fU, dh, aG, di, dj, dk, dl, dm, dn int32
	var bK, bL, bM, fV, aH, do, dp, dq, dr, fW, fX, fY, ds, dt, al, N int32
	var aI, aJ, aK, aL, aM, fZ, f0, f1, f2, aN, f3, f4, aO, f5, f6, f7 int32
	var bN, f8, f9, ga, gb, gc, du, dv, dw, dx, gd, ge, bO, gf, gg, gh int32
	var i, j, k, l, n, o, p, q, r, s, gi, gj, gk, gl, gm, gn int32
	var D, gp, gq, gr int32
	var gs, am, aP, dy, dz, H, bP, dA, I, bQ, dB, y, bR, dC, dD, bS int64
	var dE, gt, aQ, gu, an, dF, gv, aR, gw, aS, gx, aT, dG, bT, gy, aU int64
	var gz, aV, gA, aW, gB, aX, gC, aY, bU, bV, aZ, t int64
	_, _ = f9, gb
	F = 0
	dH = m.G1
	if dH == 2 {
		goto g
	}
	e = l0
	G = l1
	bW = F
	bX = F
	bY = F
	U = F
	V = F
	bZ = F
	W = F
	X = F
	Y = F
	am = 0
h:
	dX = m.G1
	if dX == 2 {
		goto i
	}
	h = F
j:
	d4 = m.G1
	if d4 == 0 {
		goto k
	}
	a0 = bW
	d = bY
l:
	d7 = m.G1
	if d7 == 0 {
		goto m
	}
	O = a0
	Z = bX
	c = bZ
n:
	eb = m.G1
	if Z != 0 {
		goto o
	}
	b1 = 1
p:
	if b1 != 0 {
		goto q
	}
	a1 = Z
r:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	B = a1
t:
	ej = m.G1
	if ej == 0 {
		goto u
	}
	a3 = B
	ap = U
c:
	en = m.G1
	if en == 0 {
		goto v
	}
	b9 = O
	a4 = a3
	ca = ap
	cb = V
	dy = am
w:
	eo = m.G1
	if eo == 0 {
		goto x
	}
y:
	cc = b9
	ab = a4
	aq = ca
	cd = cb
	dz = dy
z:
	ep = m.G1
	if ep == 0 {
		goto A
	}
	cV = cc
	cW = aq
	cX = cd
	cY = X
	dD = dz
B:
	bz = cV
	bA = ab
	cZ = cW
	bB = cX
	bC = cY
	bS = dD
C:
	fi = m.G1
	if fi == 0 {
		goto D
	}
	aB = cZ
E:
	fk = m.G1
	if fk == 0 {
		goto F
	}
	c0 = bC
	z = Y
G:
	c1 = bz
	ai = bA
	c2 = aB
	aj = bB
	ak = W
	x = c0
	dE = bS
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl == 0 {
		goto I
	}
	aC = c1
	f = c2
	aQ = dE
J:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	fo = m.G1
	if fo == 0 {
		goto M
	}
	an = aQ
N:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	aD = aC
R:
	ft = m.G1
	if ft == 0 {
		goto S
	}
	c5 = aD
	c6 = aj
T:
	C = c5
	c7 = ai
	E = c6
	c8 = ak
	dF = an
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = m.G1
	if fu == 0 {
		goto V
	}
	g = c7
	bD = c8
	aR = dF
W:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(h == 4) != 0 {
		goto X
	}
Y:
	fy = m.G1
	if fy == 0 {
		goto Z
	}
	bE = bD
	aS = aR
aa:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	fB = m.G1
	if fB == 0 {
		goto ad
	}
	bF = bE
	aT = aS
ae:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
ag:
	fE = m.G1
	if fE == 0 {
		goto ah
	}
	aE = bF
	bT = aT
ai:
	fF = m.G1
	if fF == 0 {
		goto aj
	}
	bG = aE
	aU = bT
ak:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 7) != 0 {
		goto al
	}
am:
	fI = m.G1
	if fI == 0 {
		goto an
	}
	bH = bG
	aV = aU
ao:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
	bI = bH
	aW = aV
as:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(h == 9) != 0 {
		goto at
	}
au:
	fO = m.G1
	if fO == 0 {
		goto av
	}
	aF = bI
	aX = aW
aw:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 10) != 0 {
		goto ax
	}
ay:
	fR = m.G1
	if fR == 0 {
		goto az
	}
	aY = aX
aA:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(h == 11) != 0 {
		goto aB
	}
aC:
	bJ = aF
	bU = aY
aD:
	fU = m.G1
	if fU == 0 {
		goto aE
	}
	dk = C
	dl = g
	dm = E
aF:
	dn = dk
	bK = dl
	bL = dm
	bM = bJ
	bV = bU
aG:
	fV = m.G1
	if fV == 0 {
		goto aH
	}
	dq = dn
	dr = x
aI:
	fW = m.G1
	if fW == 0 {
		goto aJ
	}
	ds = dq
	dt = bK
aK:
	al = ds
	N = dt
	aI = f
	aJ = bL
	aK = bM
	aL = dr
	aM = z
	aZ = bV
aL:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 12) != 0 {
		goto aM
	}
aN:
	f1 = m.G1
	if f1 == 0 {
		goto aO
	}
	aN = e
aP:
	f3 = m.G1
	if f3 == 0 {
		goto aQ
	}
	aO = aN
aR:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 13) != 0 {
		goto aS
	}
	bN = c
aT:
	f8 = m.G1
	if f8 == 0 {
		goto aU
	}
	dv = aO
aV:
	dw = dv
	dx = bN
aW:
	gd = m.G1
	if gd == 0 {
		goto aX
	}
	bO = dw
aY:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(h == 14) != 0 {
		goto aZ
	}
b:
	gh = m.G1
	if gh == 0 {
		goto a0
	}
a1:
	m.StepsLeft = b
	return
g:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 52
	dL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	dN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(A)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+44))
	dV = *(*int32)(unsafe.Add(a, uint32(A)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = dM
	G = dW
	bW = dN
	bX = dO
	bY = dP
	U = dQ
	V = dR
	bZ = dS
	W = dT
	X = dU
	Y = dV
	am = gs
	goto h
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = s
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = r
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 52
	m.StepsLeft = b
	return
i:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	h = d3
	goto j
k:
	d5 = m.G0
	b0 = d5 - 16
	m.G0 = b0
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a0 = d6
	d = b0
	goto l
m:
	if a0 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ea = *(*int32)(unsafe.Add(a, _consts[20]))
	O = d9
	Z = ea
	c = e + 44
	goto n
o:
	b1 = eb
	goto p
q:
	ec = m.G1
	b2 = 0
	if base.B2i32(ec == b2)|base.B2i32(h == b2) != 0 {
		goto a2
	}
	ao = Z
a3:
	ef = m.G1
	if ao != 0 {
		goto a4
	}
	b3 = 1
a5:
	if b3 == 0 {
		a3 = ao
		ap = U
		goto c
	}
	a1 = ao
	goto r
a2:
	m.StepsLeft = b - 1
	ed = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		i = e
		j = O
		k = Z
		l = U
		n = V
		o = c
		p = W
		q = X
		r = Y
		t = am
		s = 0
		goto a
	}
	ao = ed
	goto a3
a4:
	b3 = ef
	goto a5
s:
	m.StepsLeft = b - 1
	eh = Fn1665(m, 0, 64)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	ei = m.G1
	if ei == b4 {
		i = e
		j = O
		k = a1
		l = U
		n = V
		o = c
		p = W
		q = X
		r = Y
		t = am
		s = b4
		goto a
	}
	B = eh
	goto t
u:
	ek = base.B2i32(B == 0)
	if B == 0 {
		a3 = B
		ap = ek
		goto c
	}
	b5 = 0
	if b5 < O {
		goto a6
	}
	aa = b5
a7:
	*(*uint8)(unsafe.Add(a, uint32(B)+3)) = uint8(aa)
	b6 = 8
	el = int32(uint32(aa) >> (uint(b6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(el)
	a2 = int32(uint32(aa) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(a2)
	em = int32(uint32(aa) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 64
	aP = *(*int64)(unsafe.Add(a, uint32(G)+16))
	b7 = base.B2i32(aP != 0)
	if aP != 0 {
		b9 = b7
		a4 = B
		ca = b6
		cb = a2
		dy = aP
		goto w
	}
	cc = b7
	ab = B
	aq = 4
	cd = a2
	dz = aP
	goto z
a6:
	aa = O
	goto a7
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	b8 = 0
	bz = b8
	bA = b8
	cZ = ap
	bB = V
	bC = X
	bS = am
	goto C
x:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 16777471
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8
	goto y
A:
	u = ab + aq
	P = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if uint32(P) <= 127 {
		goto a8
	}
	if uint32(P) <= 16383 {
		goto a9
	}
	H = base.I64_extend_i32_s(P)
	if uint64(H) <= 72057594037927935 {
		goto ba
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(H)
	bc = base.I32_wrap_i64(H)
	J = 128
	eB = int32(uint32(bc)>>8) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+7)) = uint8(eB)
	eC = int32(uint32(bc)>>15) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+6)) = uint8(eC)
	eD = int32(uint32(bc)>>22) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(eD)
	eE = base.I32_wrap_i64(int64(uint64(H)>>29)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(eE)
	eF = base.I32_wrap_i64(int64(uint64(H)>>36)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(eF)
	eG = base.I32_wrap_i64(int64(uint64(H)>>43)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(eG)
	eH = base.I32_wrap_i64(int64(uint64(H)>>50)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eH)
	eI = base.I32_wrap_i64(int64(uint64(H)>>57)) | J
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(eI)
	co = 9
bb:
	bd = co
d:
	cp = bd + aq
	v = cp + ab
	R = *(*int32)(unsafe.Add(a, uint32(G)+24))
	cq = base.B2i32(127 < uint32(R))
	if cq == 0 {
		goto bc
	}
	cr = base.B2i32(16383 < uint32(R))
	if cr == 0 {
		goto bd
	}
	I = base.I64_extend_i32_s(R)
	if uint64(I) <= 72057594037927935 {
		goto be
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(I)
	bl = base.I32_wrap_i64(I)
	K = 128
	eT = int32(uint32(bl)>>8) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(eT)
	eU = int32(uint32(bl)>>15) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(eU)
	eV = int32(uint32(bl)>>22) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+5)) = uint8(eV)
	eW = base.I32_wrap_i64(int64(uint64(I)>>29)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(eW)
	eX = base.I32_wrap_i64(int64(uint64(I)>>36)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(eX)
	eY = base.I32_wrap_i64(int64(uint64(I)>>43)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(eY)
	eZ = base.I32_wrap_i64(int64(uint64(I)>>50)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(eZ)
	e0 = base.I32_wrap_i64(int64(uint64(I)>>57)) | K
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(e0)
	cD = 9
bf:
	ax = cr
	bm = cD
e:
	bn = bm + cp
	w = bn + ab
	y = *(*int64)(unsafe.Add(a, uint32(G)+8))
	cE = base.B2i32(127 < uint64(y))
	if cE == 0 {
		goto bg
	}
	cF = base.B2i32(16383 < uint64(y))
	if cF == 0 {
		goto bh
	}
	if uint64(y) <= 72057594037927935 {
		goto bi
	}
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(y)
	bv = base.I32_wrap_i64(y)
	L = 128
	fa = int32(uint32(bv)>>8) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+7)) = uint8(fa)
	fb = int32(uint32(bv)>>15) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+6)) = uint8(fb)
	fc = int32(uint32(bv)>>22) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+5)) = uint8(fc)
	fd = base.I32_wrap_i64(int64(uint64(y)>>29)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(fd)
	fe = base.I32_wrap_i64(int64(uint64(y)>>36)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(fe)
	ff = base.I32_wrap_i64(int64(uint64(y)>>43)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(ff)
	fg = base.I32_wrap_i64(int64(uint64(y)>>50)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(fg)
	fh = base.I32_wrap_i64(int64(uint64(y)>>57)) | L
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fh)
	cT = 9
bj:
	bw = cF
	bx = ax
	by = cT
f:
	cU = by + bn
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cU
	cV = cU
	cW = bn
	cX = bw
	cY = bx
	dD = y
	goto B
a8:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(P)
	bd = 1
	goto d
a9:
	eq = P & 127
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eq)
	er = int32(uint32(P)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(er)
	bd = 2
	goto d
ba:
	es = m.G0
	ac = es - 16
	bP = H
	ad = 1
	a5 = ac + 3
	ar = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = base.I32_wrap_i64(bP) | 128
	*(*uint8)(unsafe.Add(a, uint32(ar+(ac+6)))) = uint8(et)
	a6 = 1
	a7 = ar + a6
	dA = int64(uint64(bP) >> 7)
	if dA != 0 {
		bP = dA
		ad = ad + a6
		a5 = a5 + a6
		ar = a7
		goto bk
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	ev = eu & 127
	*(*uint8)(unsafe.Add(a, uint32(ac)+6)) = uint8(ev)
	ce = ad & 3
	cf = 0
	if 4 <= uint32(ad) {
		goto bl
	}
	ck = ar
	cl = cf
bm:
	a9 = u + cl
	ba = ac + 6 + ck
	cm = ce
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(eA)
	bb = 1
	cn = cm - bb
	if cn != 0 {
		a9 = a9 + bb
		ba = ba - bb
		cm = cn
		goto bn
	}
bo:
	co = a7
	goto bb
bl:
	Q = a5
	a8 = cf
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = u + a8
	cg = 3
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cg))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ew)
	ch = 1
	ci = 2
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ci))))
	*(*uint8)(unsafe.Add(a, uint32(as+ch))) = uint8(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ch))))
	*(*uint8)(unsafe.Add(a, uint32(as+ci))) = uint8(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(as+cg))) = uint8(ez)
	cj = 4
	at = a8 + cj
	if ad&-4 != at {
		Q = Q - cj
		a8 = at
		goto bp
	}
	if ce == 0 {
		goto bo
	}
	ck = at ^ -1 + a7
	cl = at
	goto bm
bc:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(R)
	ax = cq
	bm = 1
	goto e
bd:
	cs = R & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cs)
	eJ = int32(uint32(R)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eJ)
	ax = cs
	bm = 2
	goto e
be:
	eK = m.G0
	ae = eK - 16
	bQ = I
	af = 1
	be = ae + 3
	au = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = base.I32_wrap_i64(bQ) | 128
	*(*uint8)(unsafe.Add(a, uint32(au+(ae+6)))) = uint8(eL)
	bf = 1
	bg = au + bf
	dB = int64(uint64(bQ) >> 7)
	if dB != 0 {
		bQ = dB
		af = af + bf
		be = be + bf
		au = bg
		goto bq
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	eN = eM & 127
	*(*uint8)(unsafe.Add(a, uint32(ae)+6)) = uint8(eN)
	ct = af & 3
	cu = 0
	if 4 <= uint32(af) {
		goto br
	}
	cz = au
	cA = cu
bs:
	bi = v + cA
	bj = ae + 6 + cz
	cB = ct
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(eS)
	bk = 1
	cC = cB - bk
	if cC != 0 {
		bi = bi + bk
		bj = bj - bk
		cB = cC
		goto bt
	}
bu:
	cD = bg
	goto bf
br:
	S = be
	bh = cu
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = v + bh
	cv = 3
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(S+cv))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(eO)
	cw = 1
	cx = 2
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(S+cx))))
	*(*uint8)(unsafe.Add(a, uint32(av+cw))) = uint8(eP)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(S+cw))))
	*(*uint8)(unsafe.Add(a, uint32(av+cx))) = uint8(eQ)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(av+cv))) = uint8(eR)
	cy = 4
	aw = bh + cy
	if af&-4 != aw {
		S = S - cy
		bh = aw
		goto bv
	}
	if ct == 0 {
		goto bu
	}
	cz = aw ^ -1 + bg
	cA = aw
	goto bs
bg:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(y)
	bw = cE
	bx = ax
	by = 1
	goto f
bh:
	cG = base.I32_wrap_i64(y)
	cH = cG & 127
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(cH)
	cI = int32(uint32(cG)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cI)
	bw = cI
	bx = cH
	by = 2
	goto f
bi:
	e1 = m.G0
	ag = e1 - 16
	bR = y
	ah = 1
	bo = ag + 3
	ay = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = base.I32_wrap_i64(bR) | 128
	*(*uint8)(unsafe.Add(a, uint32(ay+(ag+6)))) = uint8(e2)
	bp = 1
	bq = ay + bp
	dC = int64(uint64(bR) >> 7)
	if dC != 0 {
		bR = dC
		ah = ah + bp
		bo = bo + bp
		ay = bq
		goto bw
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+6)))
	e4 = e3 & 127
	*(*uint8)(unsafe.Add(a, uint32(ag)+6)) = uint8(e4)
	cJ = ah & 3
	cK = 0
	if 4 <= uint32(ah) {
		goto bx
	}
	cP = ay
	cQ = cK
by:
	bs = w + cQ
	bt = ag + 6 + cP
	cR = cJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(e9)
	bu = 1
	cS = cR - bu
	if cS != 0 {
		bs = bs + bu
		bt = bt - bu
		cR = cS
		goto bz
	}
bA:
	cT = bq
	goto bj
bx:
	T = bo
	br = cK
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = w + br
	cL = 3
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cL))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(e5)
	cM = 1
	cN = 2
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cN))))
	*(*uint8)(unsafe.Add(a, uint32(az+cM))) = uint8(e6)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cM))))
	*(*uint8)(unsafe.Add(a, uint32(az+cN))) = uint8(e7)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(az+cL))) = uint8(e8)
	cO = 4
	aA = br + cO
	if ah&-4 != aA {
		T = T - cO
		br = aA
		goto bB
	}
	if cJ == 0 {
		goto bA
	}
	cP = aA ^ -1 + bq
	cQ = aA
	goto by
D:
	fj = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aB = base.B2i32(fj <= 0)
	goto E
F:
	if aB != 0 {
		al = bz
		N = bA
		aI = aB
		aJ = bB
		aK = W
		aL = bC
		aM = Y
		aZ = bS
		goto aL
	}
	c0 = 0
	z = G + 32
	goto G
I:
	c3 = x * 12
	c4 = z + c3
	gt = int64(*(*int32)(unsafe.Add(a, uint32(c4))))
	aC = c3
	f = c4
	aQ = gt
	goto J
K:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aQ)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		i = e
		j = aC
		k = ai
		l = f
		n = aj
		o = c
		p = ak
		q = x
		r = z
		t = aQ
		s = 2
		goto a
	}
	goto L
M:
	gu = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	an = gu
	goto N
O:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, an)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = e
		j = aC
		k = ai
		l = f
		n = aj
		o = c
		p = ak
		q = x
		r = z
		t = an
		s = 3
		goto a
	}
	goto P
Q:
	fs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = base.B2i32(fs <= 0)
	goto R
S:
	if aD != 0 {
		dn = aD
		bK = ai
		bL = aj
		bM = ak
		bV = an
		goto aG
	}
	c5 = 48
	c6 = 0
	goto T
V:
	fv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = fv + C
	da = c9 - 48
	gv = int64(*(*int32)(unsafe.Add(a, uint32(da))))
	g = c9
	bD = da
	aR = gv
	goto W
X:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aR)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bD
		q = x
		r = z
		t = aR
		s = 4
		goto a
	}
	goto Y
Z:
	db = g - 44
	gw = int64(*(*int32)(unsafe.Add(a, uint32(db))))
	bE = db
	aS = gw
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aS)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bE
		q = x
		r = z
		t = aS
		s = 5
		goto a
	}
	goto ac
ad:
	dc = g - 40
	gx = int64(*(*int32)(unsafe.Add(a, uint32(dc))))
	bF = dc
	aT = gx
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aT)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bF
		q = x
		r = z
		t = aT
		s = 6
		goto a
	}
	goto ag
ah:
	dG = *(*int64)(unsafe.Add(a, uint32(G)+16))
	aE = base.B2i32(dG == 0)
	bT = dG
	goto ai
aj:
	if aE != 0 {
		bJ = aE
		bU = bT
		goto aD
	}
	dd = g - 32
	gy = *(*int64)(unsafe.Add(a, uint32(dd)))
	bG = dd
	aU = gy
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aU)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bG
		q = x
		r = z
		t = aU
		s = 7
		goto a
	}
	goto am
an:
	de = g - 24
	gz = *(*int64)(unsafe.Add(a, uint32(de)))
	bH = de
	aV = gz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aV)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bH
		q = x
		r = z
		t = aV
		s = 8
		goto a
	}
	goto aq
ar:
	df = g - 16
	gA = int64(*(*int32)(unsafe.Add(a, uint32(df))))
	bI = df
	aW = gA
	goto as
at:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aW)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bI
		q = x
		r = z
		t = aW
		s = 9
		goto a
	}
	goto au
av:
	dg = g - 8
	gB = *(*int64)(unsafe.Add(a, uint32(dg)))
	aF = dg
	aX = gB
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aX)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = aF
		q = x
		r = z
		t = aX
		s = 10
		goto a
	}
	goto ay
az:
	gC = *(*int64)(unsafe.Add(a, uint32(g)))
	aY = gC
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2815(m, c, d, aY)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = aF
		q = x
		r = z
		t = aY
		s = 11
		goto a
	}
	goto aC
aE:
	dh = C + 56
	aG = E + 1
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dj = base.B2i32(aG < di)
	if aG < di {
		C = dh
		c7 = dj
		E = aG
		c8 = bJ
		dF = bU
		goto U
	}
	dk = dh
	dl = dj
	dm = aG
	goto aF
aH:
	aH = x + 1
	do = *(*int32)(unsafe.Add(a, uint32(G)+28))
	dp = base.B2i32(aH < do)
	if aH < do {
		c1 = dp
		ai = bK
		c2 = f
		aj = bL
		ak = bM
		x = aH
		dE = bV
		goto H
	}
	dq = dp
	dr = aH
	goto aI
aJ:
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = fX
	dt = fY
	goto aK
aM:
	m.StepsLeft = b - 1
	Fn2865(m, e, 10, N, al)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = e
		j = al
		k = N
		l = aI
		n = aJ
		o = c
		p = aK
		q = aL
		r = aM
		t = aZ
		s = 12
		goto a
	}
	goto aN
aO:
	if N == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[60]))
	aN = base.B2i32(f2 == 0)
	goto aP
aQ:
	if aN != 0 {
		dw = aN
		dx = c
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[61]))
	aO = f4
	goto aR
aS:
	m.StepsLeft = b - 1
	f6 = m.T0[aO].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = aO
		j = al
		k = N
		l = aI
		n = aJ
		o = c
		p = aK
		q = aL
		r = aM
		t = aZ
		s = 13
		goto a
	}
	bN = f6
	goto aT
aU:
	f9 = 18697960
	ga = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ga - bN
	gb = 18697996
	gc = *(*int32)(unsafe.Add(a, _consts[63]))
	du = gc - 1
	*(*int32)(unsafe.Add(a, _consts[63])) = du
	dv = du
	goto aV
aX:
	ge = *(*int32)(unsafe.Add(a, _consts[64]))
	bO = ge
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		i = bO
		j = al
		k = N
		l = aI
		n = aJ
		o = dx
		p = aK
		q = aL
		r = aM
		t = aZ
		s = 14
		goto a
	}
	goto b
a0:
	m.G0 = d + 16
	goto a1
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, bp, c, I, n, aK int32
	var ao, bq, br, bs, bt, bu, bv, bw, f, bx, by, J, bz, bA, bB, B int32
	var e, bC, aL, bD, aM, bE, bF, K, bG, aN, aO, bH, bI, L, bJ, bK int32
	var N, bL, bM, aP, bN, t, bO, bP, bQ, C, bR, bS, bT, o, bU, bV int32
	var O, bW, bX, bY, ap, bZ, b0, b1, aq, b2, b3, b4, P, b5, ar, aQ int32
	var b6, b7, Q, b8, b9, ca, u, cb, aR, aS, aT, d, cc, cd, ce, D int32
	var cf, aU, cg, ch, ci, R, cj, aV, aW, ck, cl, S, cm, cn, T, co int32
	var cp, cq, v, cr, cs, ct, cu, U, cv, cw, cx, l, cy, cz, cA, V int32
	var cB, cC, cD, as, cE, cF, cG, at, cH, cI, cJ, W, cK, aX, au, cL int32
	var cM, X, cN, cO, cP, w, cQ, aY, aZ, av, Y, cR, a0, Z, aa, cS int32
	var a1, ab, cT, cU, ac, cV, cW, ad, cX, cY, cZ, aw, c0, c1, c2, c3 int32
	var c4, a2, a3, a4, ae, c5, c6, E, c7, c8, c9, af, ag, ah, da, ax int32
	var ay, az, db, a5, a6, a7, aA, dc, a8, a9, ba, dd, aB, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, g, h, i, j, do, dp, dq, dr, ds int32
	var dt, q, du, dv, dw int32
	var dx, dy, F, r, aC, bb, x, bc, ai, y, aj, z, aD, aE, aF, s int64
	var aG, ak, A, al, aH, am, G, an, aI, bd, be, bf, aJ, k int64
	_, _, _, _, _, _ = b0, b3, cF, cI, c1, c3
	H = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	c = l0
	I = l1
	F = l2
	n = H
	aK = H
	ao = H
	r = 0
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	f = H
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	J = aK
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	B = J
	e = ao
p:
	bC = m.G1
	if B != 0 {
		goto q
	}
	aL = 1
r:
	if aL != 0 {
		goto s
	}
	aO = B
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	L = aO
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	N = L
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	t = N
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	C = n
	y = r
B:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	o = t
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	O = C
F:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	ap = O
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ar = ap
	aQ = o
	aj = y
J:
	b6 = m.G1
	if b6 == 0 {
		goto K
	}
	Q = aQ
L:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	u = Q
N:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	aS = ar
P:
	aT = aS
	d = u
	z = aj
Q:
	cc = m.G1
	if cc == 0 {
		goto R
	}
	D = aT
S:
	cf = m.G1
	if D != 0 {
		goto T
	}
	aU = 1
U:
	if aU != 0 {
		goto V
	}
	aW = D
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
	S = aW
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	T = S
aa:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	v = e
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	U = T
	A = z
ae:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	l = v
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	V = U
ai:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
	as = V
ak:
	cE = m.G1
	if cE == 0 {
		goto al
	}
	aX = as
	au = l
	al = A
am:
	cL = m.G1
	if cL == 0 {
		goto an
	}
	X = aX
ao:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	w = au
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	aZ = X
as:
	av = aZ
	Y = w
	aH = al
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	Z = av
	aa = Y
	am = aH
b:
	cS = m.G1
	if cS == 0 {
		goto av
	}
aw:
	a1 = Z
	ab = aa
	G = am
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	ac = a1
az:
	cV = m.G1
	if cV == 0 {
		goto aA
	}
	ad = ac
aB:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
	aw = ab
aD:
	c0 = m.G1
	if c0 == 0 {
		goto aE
	}
	a3 = ad
aF:
	a4 = a3
	ae = aw
aG:
	c5 = m.G1
	if c5 == 0 {
		goto aH
	}
	E = a4
aI:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
aK:
	c9 = m.G1
	if c9 == 0 {
		goto aL
	}
	af = E
	ag = d
	ah = ae
	an = G
c:
	da = m.G1
	if da == 0 {
		goto aM
	}
aN:
	ax = af
	ay = ag
	az = ah
	aI = an
f:
	db = m.G1
	if db != 0 {
		goto aO
	}
	a5 = 7
aP:
	a6 = ax
	a7 = az
	bd = aI
	aA = a5
aQ:
	dc = m.G1
	if dc == 0 {
		goto aR
	}
aS:
	a8 = a6
	a9 = aA
	ba = a7
	be = bd
aT:
	dd = m.G1
	if dd == 0 {
		goto aU
	}
	aB = a9
	aJ = be
aV:
	de = m.G1
	if de == 0 {
		goto aW
	}
aX:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 12) != 0 {
		goto aY
	}
g:
	dl = m.G1
	if dl == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 36
	bk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	dx = *(*int64)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dy = *(*int64)(unsafe.Add(a, uint32(p)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bl
	I = bp
	F = dx
	n = bm
	aK = bn
	ao = bo
	r = dy
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = j
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = k
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 36
	m.StepsLeft = b
	return 0
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	f = bw
	goto l
m:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = by
	goto n
o:
	if J != 0 {
		a8 = n
		a9 = J
		ba = ao
		be = r
		goto aT
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, _consts[20]))
	B = bB
	e = bA
	goto p
q:
	aL = bC
	goto r
s:
	bD = m.G1
	aM = 0
	if base.B2i32(bD == aM)|base.B2i32(f == aM) != 0 {
		goto a0
	}
	K = B
a1:
	bG = m.G1
	if K != 0 {
		goto a2
	}
	aN = 1
a3:
	if aN == 0 {
		af = n
		ag = K
		ah = e
		an = r
		goto c
	}
	aO = K
	goto t
a0:
	m.StepsLeft = b - 1
	bE = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = n
		h = B
		i = e
		k = r
		j = 0
		goto a
	}
	K = bE
	goto a1
a2:
	aN = bG
	goto a3
u:
	bI = *(*int32)(unsafe.Add(a, _consts[60]))
	L = base.B2i32(bI == 0)
	goto v
w:
	if L != 0 {
		ar = n
		aQ = L
		aj = r
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, _consts[68]))
	N = bK
	goto x
y:
	m.StepsLeft = b - 1
	bM = m.T0[N].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bN = m.G1
	if bN == aP {
		g = n
		h = N
		i = e
		k = r
		j = aP
		goto a
	}
	t = bM
	goto z
A:
	bP = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(bP) <= 23 {
		goto a4
	}
a5:
	aC = *(*int64)(unsafe.Add(a, _consts[70]))
	if aC <= 0 {
		ai = aC
		goto d
	}
	bb = base.I64_extend_i32_s(t)
	x = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	if aC-bb <= x {
		goto a6
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	ai = x
d:
	bQ = *(*int32)(unsafe.Add(a, _consts[72]))
	C = bQ
	y = ai
	goto B
a4:
	*(*int32)(unsafe.Add(a, _consts[69])) = 24
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[71])) = 1
	bc = *(*int64)(unsafe.Add(a, _consts[73]))
	if bc == 0 {
		ai = x
		goto d
	}
	if x < bc-bb {
		ai = x
		goto d
	}
	af = n
	ag = t
	ah = e
	an = x
	goto c
C:
	m.StepsLeft = b - 1
	bS = m.T0[C].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		g = C
		h = t
		i = e
		k = y
		j = 2
		goto a
	}
	o = bS
	goto D
E:
	if o == 0 {
		af = C
		ag = o
		ah = e
		an = y
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, _consts[61]))
	O = bV
	goto F
G:
	m.StepsLeft = b - 1
	bX = m.T0[O].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = O
		h = o
		i = e
		k = y
		j = 3
		goto a
	}
	ap = bX
	goto H
I:
	b0 = 18697960
	b1 = *(*int32)(unsafe.Add(a, _consts[62]))
	aq = b1 + ap
	*(*int32)(unsafe.Add(a, _consts[62])) = aq
	b2 = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(b2) < uint32(aq) {
		goto a7
	}
a8:
	b3 = 18697996
	b4 = *(*int32)(unsafe.Add(a, _consts[63]))
	P = b4 + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = P
	b5 = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(b5) < uint32(P) {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	aT = P
	d = o
	z = y
	goto Q
a7:
	*(*int32)(unsafe.Add(a, _consts[74])) = aq
	goto a8
a9:
	*(*int32)(unsafe.Add(a, _consts[75])) = P
	goto ba
K:
	b7 = *(*int32)(unsafe.Add(a, _consts[72]))
	Q = b7
	goto L
M:
	m.StepsLeft = b - 1
	b9 = m.T0[Q].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		g = ar
		h = Q
		i = e
		k = aj
		j = 4
		goto a
	}
	u = b9
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	aR = base.B2i32(u == 0)
	if u == 0 {
		ax = aR
		ay = u
		az = e
		aI = aj
		goto f
	}
	aS = aR
	goto P
R:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1024
	cd = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	ce = *(*int32)(unsafe.Add(a, _consts[20]))
	D = ce
	goto S
T:
	aU = cf
	goto U
V:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 5) != 0 {
		goto bb
	}
	R = D
bc:
	cj = m.G1
	if R != 0 {
		goto bd
	}
	aV = 1
be:
	if aV == 0 {
		Z = R
		aa = e
		am = z
		goto b
	}
	aW = R
	goto W
bb:
	m.StepsLeft = b - 1
	ch = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = D
		h = d
		i = e
		k = z
		j = 5
		goto a
	}
	R = ch
	goto bc
bd:
	aV = cj
	goto be
X:
	cl = *(*int32)(unsafe.Add(a, _consts[60]))
	S = base.B2i32(cl == 0)
	goto Y
Z:
	if S != 0 {
		aX = S
		au = e
		al = z
		goto am
	}
	cn = *(*int32)(unsafe.Add(a, _consts[68]))
	T = cn
	goto aa
ab:
	m.StepsLeft = b - 1
	cp = m.T0[T].(func(*base.Module, int32) int32)(m, 4096)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		g = T
		h = d
		i = e
		k = z
		j = 6
		goto a
	}
	v = cp
	goto ac
ad:
	cs = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(cs) <= 4095 {
		goto bf
	}
bg:
	aE = *(*int64)(unsafe.Add(a, _consts[70]))
	if aE <= 0 {
		ak = aE
		goto e
	}
	aF = base.I64_extend_i32_s(v)
	s = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	if aE-aF <= s {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	ak = s
e:
	cu = *(*int32)(unsafe.Add(a, _consts[72]))
	U = cu
	A = ak
	goto ae
bf:
	*(*int32)(unsafe.Add(a, _consts[69])) = 4096
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[71])) = 1
	aG = *(*int64)(unsafe.Add(a, _consts[73]))
	if aG == 0 {
		ak = s
		goto e
	}
	ct = base.B2i32(aG-aF <= s)
	if aG-aF <= s {
		Z = ct
		aa = v
		am = s
		goto b
	}
	ak = s
	goto e
af:
	m.StepsLeft = b - 1
	cw = m.T0[U].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = U
		h = d
		i = v
		k = A
		j = 7
		goto a
	}
	l = cw
	goto ag
ah:
	cz = base.B2i32(l == 0)
	if l == 0 {
		Z = cz
		aa = l
		am = A
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, _consts[61]))
	V = cA
	goto ai
aj:
	m.StepsLeft = b - 1
	cC = m.T0[V].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = V
		h = d
		i = l
		k = A
		j = 8
		goto a
	}
	as = cC
	goto ak
al:
	cF = 18697960
	cG = *(*int32)(unsafe.Add(a, _consts[62]))
	at = cG + as
	*(*int32)(unsafe.Add(a, _consts[62])) = at
	cH = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(cH) < uint32(at) {
		goto bi
	}
bj:
	cI = 18697996
	cJ = *(*int32)(unsafe.Add(a, _consts[63]))
	W = cJ + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = W
	cK = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(cK) < uint32(W) {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	av = W
	Y = l
	aH = A
	goto at
bi:
	*(*int32)(unsafe.Add(a, _consts[74])) = at
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[75])) = W
	goto bl
an:
	cM = *(*int32)(unsafe.Add(a, _consts[72]))
	X = cM
	goto ao
ap:
	m.StepsLeft = b - 1
	cO = m.T0[X].(func(*base.Module, int32) int32)(m, 4096)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = X
		h = d
		i = au
		k = al
		j = 9
		goto a
	}
	w = cO
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	aY = base.B2i32(w == 0)
	if w == 0 {
		a1 = aY
		ab = w
		G = al
		goto ax
	}
	aZ = aY
	goto as
au:
	a0 = 0
	base.MemoryFill(m, Y, a0, int32(4096))
	a6 = av
	a7 = Y
	bd = aH
	aA = a0
	goto aQ
av:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto aw
ay:
	cU = *(*int32)(unsafe.Add(a, _consts[60]))
	ac = base.B2i32(cU == 0)
	goto az
aA:
	if ac != 0 {
		a4 = ac
		ae = ab
		goto aG
	}
	cW = *(*int32)(unsafe.Add(a, _consts[61]))
	ad = cW
	goto aB
aC:
	m.StepsLeft = b - 1
	cY = m.T0[ad].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = ad
		h = d
		i = ab
		k = G
		j = 10
		goto a
	}
	aw = cY
	goto aD
aE:
	c1 = 18697960
	c2 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = c2 - aw
	c3 = 18697996
	c4 = *(*int32)(unsafe.Add(a, _consts[63]))
	a2 = c4 - 1
	*(*int32)(unsafe.Add(a, _consts[63])) = a2
	a3 = a2
	goto aF
aH:
	c6 = *(*int32)(unsafe.Add(a, _consts[64]))
	E = c6
	goto aI
aJ:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = E
		h = d
		i = ae
		k = G
		j = 11
		goto a
	}
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ax = E
	ay = d
	az = ae
	aI = G
	goto f
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto aN
aO:
	a5 = ay
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA
	goto aS
aU:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = base.B2i32(F < bf)
	aJ = bf
	goto aV
aW:
	if aB != 0 {
		goto h
	}
	if F == aJ {
		goto bm
	}
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+140))
	di = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if di <= dh {
		goto g
	}
h:
	goto aX
bm:
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if df == 0 {
		goto h
	}
	goto bn
aY:
	m.StepsLeft = b - 1
	Fn2823(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		g = a8
		h = aB
		i = ba
		k = aJ
		j = 12
		goto a
	}
	goto g
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	if I == 0 {
		goto bo
	}
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return dn
bo:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dm + 1
	goto bp
}
func Fn3130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fo, fp, fq, fr, fs, f, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, d, aL, cS, bR, H, bS, y, z, A, am, cT, B int32
	var C, fG, fH, fI, fJ, fK, fL, fM, i, fN, cU, cV, bT, aM, fO, cW int32
	var fP, fQ, an, fR, fS, cX, cY, cZ, fT, c0, aN, D, S, fU, c1, c2 int32
	var c3, fV, c4, aO, bU, fW, fX, c5, fY, bV, fZ, c6, c, aP, f0, ao int32
	var f1, c7, f2, aQ, f3, f4, f5, f6, f7, T, f8, f9, ga, gb, gc, gd int32
	var U, aR, aS, c8, c9, da, ge, gf, gg, gh, gi, gj, gk, bW, gl, gm int32
	var aT, db, dc, gn, gp, gq, aU, ap, bX, gr, dd, de, gs, gt, I, gu int32
	var gv, df, V, bY, aV, bZ, gw, dg, dh, di, dj, gx, dk, dl, dm, dn int32
	var do, gy, dp, gz, gA, dq, dr, ds, dt, du, gB, gC, gD, gE, gF, gG int32
	var W, gH, gI, gJ, dv, gK, b0, gL, b1, gM, dw, aW, gN, b2, gO, gP int32
	var gQ, gR, gS, X, gT, gU, gV, gW, gX, gY, b3, aX, aY, aZ, dx, dy int32
	var gZ, g0, g1, g2, g3, g4, g5, b4, g6, g7, b5, dz, g8, g9, ha, a0 int32
	var a1, b6, hb, dA, dB, hc, hd, J, he, hf, dC, a2, a3, b7, hg, dD int32
	var dE, dF, hh, dG, dH, dI, dJ, hi, dK, hj, hk, dL, dM, dN, dO, hl int32
	var hm, hn, ho, hp, hq, Y, hr, hs, ht, dP, hu, aq, hv, dQ, dR, a4 int32
	var a5, hw, dS, hx, hy, b8, hz, dT, dU, ar, e, hA, b9, hB, ca, a6 int32
	var cb, a7, hC, N, a8, dV, dW, cc, cd, ce, dX, dY, dZ, d0, d1, O int32
	var Z, as, a9, d2, d3, d4, d5, E, hD, d6, d7, d8, d9, ea, hE, eb int32
	var hF, cf, ec, ed, ee, P, F, aa, ef, eg, hG, eh, cg, ab, hH, ei int32
	var hI, hJ, ej, ek, el, ba, bb, hK, hL, hM, ch, hN, bc, bd, at, hO int32
	var hP, be, bf, bg, hQ, hR, hS, bh, hT, em, en, eo, ci, cj, ck, hU int32
	var hV, ep, cl, eq, er, es, et, eu, ev, ew, hW, ex, ey, ez, cm, eA int32
	var bi, cn, co, cp, eB, au, av, hX, cq, cr, hY, cs, hZ, h0, h1, h2 int32
	var h3, ct, h4, h5, h6, cu, eC, cv, h7, h8, h9, ia, ib, ic, id, cw int32
	var ie, ig, bj, ih, eD, ii, ij, aw, ik, eE, il, im, eF, cx, in, io int32
	var eG, ip, iq, eH, eI, eJ, ir, is, it, iu, iv, iw, cy, ix, iy, iz int32
	var eK, iA, ac, iB, eL, ad, eM, K, ax, bk, eN, eO, ay, Q, iC, eP int32
	var bl, bm, iD, eQ, iE, iF, iG, eR, eS, eT, eU, L, eV, ae, j, eW int32
	var R, eX, cz, iH, bn, iI, iJ, iK, eY, eZ, iL, bo, bp, bq, iM, br int32
	var iN, iO, iP, iQ, iR, bs, iS, iT, iU, iV, k, cA, az, e0, iW, iX int32
	var iY, iZ, i0, i1, i2, bt, i3, af, i4, i5, e1, e2, e3, aA, aB, i6 int32
	var cB, e4, i7, e5, i8, i9, ja, e6, jb, e7, bu, jc, jd, e8, je, cC int32
	var jf, aC, bv, bw, jg, jh, ji, cD, cE, cF, cG, jj, jk, jl, jm, jn int32
	var jo, bx, jp, jq, jr, e9, js, by, jt, cH, fa, cI, ju, ag, jv, jw int32
	var fb, fc, jx, bz, bA, cJ, bB, cK, jy, jz, jA, fd, cL, cM, cN, jB int32
	var bC, bD, aD, cO, aE, bE, bF, jC, jD, bG, jE, bH, jF, jG, jH, jI int32
	var jJ, aF, jK, jL, jM, jN, jO, G, ah, aG, fe, aH, jP, jQ, jR, jS int32
	var jT, jU, jV, aI, jW, ai, jX, jY, ff, fg, cP, aj, ak, jZ, bI, cQ int32
	var cR, j0, fh, j1, j2, fi, j3, fj, j4, fk, bJ, j5, j6, fl, j7, aJ int32
	var j8, j9, ka, kb, bK, bL, bM, kc, kd, ke, bN, bO, bP, bQ, kf, kg int32
	var kh, ki, kj, kk, aK, kl, km, kn, fm, ko, fn, kp, al, kq, l, n int32
	var o, p, q, r, s, t, u, v, w, x, kr, ks, kt, ku, kv, kw int32
	var g, kx, ky, kz int32
	_ = io
	h = 0
	fo = m.G1
	if fo == 2 {
		goto x
	}
	d = l0
	aL = l1
	cS = h
	bR = h
	H = h
	bS = h
	y = h
	z = h
	A = h
	am = h
	cT = h
	B = h
	C = h
y:
	fG = m.G1
	if fG == 2 {
		goto z
	}
	i = h
A:
	fN = m.G1
	if fN == 0 {
		goto B
	}
	bT = cS
	aM = cT
C:
	fO = m.G1
	cW = 0
	if base.B2i32(fO == cW)|base.B2i32(i == cW) != 0 {
		goto D
	}
	an = bT
E:
	fR = m.G1
	if fR == 0 {
		goto F
	}
	aN = aL
	D = bR
	S = bS
G:
	fU = m.G1
	if fU == 0 {
		goto H
	}
	aO = aN
	bU = an
I:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	bV = am
K:
	fZ = m.G1
	if fZ == 0 {
		al = bV
		goto b
	}
	c6 = aO
	c = bU
	aP = bV
L:
	f0 = m.G1
	if f0 == 0 {
		goto M
	}
	ao = c6
N:
	f1 = m.G1
	if ao != 0 {
		goto O
	}
	c7 = 1
P:
	if c7 != 0 {
		goto Q
	}
	b1 = aP
R:
	gM = m.G1
	if gM == 0 {
		goto S
	}
	aW = ao
T:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
	aq = b1
V:
	hv = m.G1
	if hv == 0 {
		goto W
	}
	a4 = aW
	a5 = D
X:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
	b8 = H
Z:
	hz = m.G1
	if hz == 0 {
		goto aa
	}
ab:
	dT = a4
	dU = a5
	ar = b8
	e = aq
ac:
	hA = m.G1
	if hA == 0 {
		goto ad
	}
	a6 = dT
	cb = dU
	a7 = S
ae:
	hC = m.G1
	if hC == 0 {
		goto af
	}
	dY = cb
	dZ = ar
	d0 = a7
	d1 = z
	O = A
	Z = B
	as = C
ag:
	a9 = a6
	d2 = dY
	d3 = dZ
	d4 = d0
	d5 = y
	E = d1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = m.G1
	if hD == 0 {
		goto ai
	}
	ed = a9
	ee = d2
	P = d4
aj:
	F = ed
	aa = ee
	ef = d3
	eg = d5
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = m.G1
	if hG == 0 {
		goto al
	}
	cg = ef
	ab = eg
am:
	hH = m.G1
	if hH == 0 {
		goto an
	}
	ba = cg
	bb = ab
ao:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 5) != 0 {
		goto ap
	}
	ch = F
aq:
	hN = m.G1
	if hN == 0 {
		eo = ch
		ci = aa
		cj = ba
		ck = bb
		goto ar
	}
	bc = ch
	bd = ba
	at = bb
k:
	hO = m.G1
	if hO == 0 {
		goto as
	}
	be = bc
	bf = aa
	bg = bd
at:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(i == 6) != 0 {
		goto au
	}
	bh = bg
av:
	hT = m.G1
	if hT == 0 {
		goto aw
	}
	en = bh
ax:
	eo = be
	ci = bf
	cj = en
	ck = at
ar:
	hU = m.G1
	if hU == 0 {
		goto ay
	}
	ep = eo
	cl = ci
	eq = cj
	er = P
	es = ck
	et = E
	eu = O
	ev = Z
	ew = as
az:
	hW = m.G1
	if hW == 0 {
		goto aA
	}
	ey = ep
	ez = eq
aB:
	cm = ey
	eA = cl
	bi = ez
	cn = er
	co = es
	cp = et
	eB = eu
	au = ev
	av = ew
aC:
	hX = m.G1
	if hX == 0 {
		goto aD
	}
	cq = eA
	cr = eB
aE:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(i == 7) != 0 {
		goto aF
	}
	ac = cm
aG:
	iB = m.G1
	if iB == 0 {
		goto aH
	}
	eL = ac
	ad = bi
	eM = cp
aI:
	K = eL
	ax = c
	bk = cq
	eN = cn
	eO = co
	ay = eM
	Q = cr
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = m.G1
	if iC == 0 {
		goto aK
	}
	bl = eN
	bm = eO
aL:
	iD = m.G1
	if iD == 0 {
		goto aM
	}
	eT = K
	eU = bk
	L = bl
	eV = bm
	ae = ay
aN:
	j = eT
	eW = ax
	R = eU
	eX = eV
	cz = Q
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = m.G1
	if iH == 0 {
		goto aP
	}
	bo = eW
	bp = eX
	bq = cz
aQ:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(i == 8) != 0 {
		goto aR
	}
	by = bo
aS:
	jt = m.G1
	if jt == 0 {
		goto aT
	}
	cJ = by
	bB = bp
	cK = bq
aU:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(i == 9) != 0 {
		goto aV
	}
	fd = cJ
aW:
	cL = fd
	cM = bB
	cN = cK
aX:
	jB = m.G1
	if jB == 0 {
		goto aY
	}
	bC = j
	bD = cL
	aD = R
	cO = L
	aE = cM
	bE = ae
	bF = cN
l:
	jC = m.G1
	if jC == 0 {
		goto aZ
	}
	bG = cO
a0:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(i == 10) != 0 {
		goto a1
	}
	fn = bG
a2:
	kp = m.G1
	if kp == 0 {
		goto a3
	}
	al = e
b:
	kq = m.G1
	if kq == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 52
	fs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ft
	aL = fF
	cS = fu
	bR = fv
	H = fx
	bS = fw
	y = fy
	z = fz
	A = fA
	am = fB
	cT = fC
	B = fD
	C = fE
	goto y
a:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = x
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 52
	m.StepsLeft = b
	return 0
z:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	i = fM
	goto A
B:
	cU = m.G0
	cV = cU - 16
	m.G0 = cV
	bT = cU
	aM = cV
	goto C
D:
	m.StepsLeft = b - 1
	fP = Fn6087(m, aL, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		l = aL
		n = bT
		o = bR
		p = H
		q = bS
		r = y
		s = z
		t = A
		u = am
		v = B
		w = C
		x = 0
		goto a
	}
	an = fP
	goto E
F:
	fS = *(*int32)(unsafe.Add(a, _consts[76]))
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	cY = 0
	cZ = base.B2i32(cX&8192 == cY)
	if cZ == cY {
		goto a5
	}
	fT = *(*int32)(unsafe.Add(a, uint32(an+12)))
	c0 = fT
a6:
	aN = c0
	D = fS
	S = cZ
	goto G
a5:
	c0 = int32(uint32(cX)>>15) & 127
	goto a6
H:
	if aN != 0 {
		c6 = aN
		c = an
		aP = am
		goto L
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	c2 = 0
	c3 = base.B2i32(c1&8192 == c2)
	if c3 == c2 {
		goto a7
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c4 = fV
a8:
	aO = c4
	bU = c3
	goto I
a7:
	c4 = int32(uint32(c1)>>15) & 127
	goto a8
J:
	m.StepsLeft = b - 1
	fX = Fn3082(m, d, D, 0, aO)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fY = m.G1
	if fY == c5 {
		l = aO
		n = bU
		o = D
		p = H
		q = S
		r = y
		s = z
		t = A
		u = am
		v = B
		w = C
		x = c5
		goto a
	}
	bV = fX
	goto K
M:
	ao = 0
	goto N
O:
	c7 = f1
	goto P
Q:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(i == 2) != 0 {
		goto a9
	}
	b0 = aP
ba:
	gL = m.G1
	if gL == 0 {
		dT = ao
		dU = D
		ar = H
		e = b0
		goto ac
	}
	b1 = b0
	goto R
a9:
	aQ = 0
	f3 = m.G1
	if f3 == 2 {
		goto bb
	}
	U = D
	aR = 8199
	aS = 24
	c8 = aQ
	c9 = aQ
	da = aQ
bc:
	ge = m.G1
	if ge == 2 {
		goto bd
	}
	bW = aQ
be:
	gl = m.G1
	if gl == 0 {
		goto bf
	}
	aU = c8
	ap = c9
	bX = da
bg:
	gr = m.G1
	dd = 0
	if base.B2i32(gr == dd)|base.B2i32(bW == dd) != 0 {
		goto bh
	}
	I = aS
bi:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto bj
	}
	df = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if I&3 != 0 {
		bY = U
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if V&31 != 26 {
		bY = V
		goto e
	}
	if V&127002 == 53274 {
		bY = V
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V & -131078
	dh = V
	di = df
	dj = ap
bk:
	gx = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	dk = dh
	dl = di
	dm = dj
	dn = base.B2i32(gx&64 == 0)
bl:
	if dn != 0 {
		goto bm
	}
	do = 1
bn:
	if do != 0 {
		goto bo
	}
bp:
	gA = m.G1
	if gA == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gK = m.G1
	if gK == 1 {
		l = ao
		n = c
		o = D
		p = H
		q = S
		r = y
		s = z
		t = A
		u = aP
		v = B
		w = C
		x = 2
		goto a
	}
	b0 = dv
	goto ba
bb:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(T)))
	f9 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(T)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = f8
	aR = gd
	aS = f9
	c8 = ga
	c9 = gb
	da = gc
	goto bc
n:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = du
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bX
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 24
	dv = 0
	goto m
bd:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bW = gk
	goto be
bf:
	gm = m.G0
	aT = gm - 16
	m.G0 = aT
	db = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = db
	dc = 12
	gn = *(*int32)(unsafe.Add(a, uint32(db+28)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+dc)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+328)))
	aU = aT
	ap = gq
	bX = aT + dc
	goto bg
bh:
	de = 1
	m.StepsLeft = b - 1
	gs = Fn4453(m, ap, U, aR, de, aS, bX)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == de {
		dq = U
		dr = aR
		ds = aS
		dt = ap
		du = 0
		goto n
	}
	I = gs
	goto bi
bj:
	dk = U
	dl = aR
	dm = ap
	dn = U
	goto bl
e:
	aV = int32(uint32(df-12) >> 2)
	bZ = 127
	gw = base.B2i32(uint32(aV) < uint32(bZ))
	if uint32(aV) < uint32(bZ) {
		goto br
	}
	dg = bZ
bs:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = dg<<19 | 1610612736
	dh = bY
	di = aV
	dj = gw
	goto bk
br:
	dg = aV
	goto bs
bm:
	do = gu
	goto bn
bo:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(bW == 1) != 0 {
		goto bt
	}
bu:
	goto bp
bt:
	m.StepsLeft = b - 1
	Fn4454(m, I)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gz = m.G1
	if gz == dp {
		dq = dk
		dr = dl
		ds = I
		dt = dm
		du = dp
		goto n
	}
	goto bu
bq:
	m.G0 = aU + 16
	dv = I
	goto m
S:
	dw = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dw
	aW = dw
	goto T
U:
	b2 = 0
	gO = m.G1
	if gO == 2 {
		goto bv
	}
	b3 = aW
	aX = D
	aY = 7
	aZ = 24
	dx = b2
	dy = b2
bw:
	gZ = m.G1
	if gZ == 2 {
		goto bx
	}
	b4 = b2
by:
	g6 = m.G1
	if g6 == 0 {
		goto bz
	}
	a0 = b3
	a1 = dx
	b6 = dy
bA:
	hb = m.G1
	dA = 0
	if base.B2i32(hb == dA)|base.B2i32(b4 == dA) != 0 {
		goto bB
	}
	J = a0
bC:
	he = m.G1
	hf = m.G1
	if hf != 0 {
		goto bD
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if J&3 != 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2&31 != 26 {
		goto f
	}
	if a2&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a2 & -131078
	dE = a2
	dF = dC
bE:
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	dG = dE
	dH = dF
	dI = base.B2i32(hh&64 == 0)
bF:
	if dI != 0 {
		goto bG
	}
	dJ = 1
bH:
	if dJ != 0 {
		goto bI
	}
bJ:
	hk = m.G1
	if hk == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hu = m.G1
	if hu == 1 {
		l = aW
		n = c
		o = D
		p = H
		q = S
		r = y
		s = z
		t = A
		u = b1
		v = B
		w = C
		x = 3
		goto a
	}
	aq = dP
	goto V
bv:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 24
	gS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(X)))
	gU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(X)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(X)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b3 = gT
	aX = gY
	aY = gU
	aZ = gV
	dx = gW
	dy = gX
	goto bw
p:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = dO
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = b6
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 24
	dP = 0
	goto o
bx:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	b4 = g5
	goto by
bz:
	g7 = m.G0
	b5 = g7 - 16
	m.G0 = b5
	dz = 12
	g8 = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+dz)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+328)))
	a0 = ha
	a1 = b5
	b6 = b5 + dz
	goto bA
bB:
	dB = 1
	m.StepsLeft = b - 1
	hc = Fn4453(m, a0, aX, aY, dB, aZ, b6)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == dB {
		dL = a0
		dM = aY
		dN = aZ
		dO = 0
		goto p
	}
	J = hc
	goto bC
bD:
	dG = aY
	dH = aZ
	dI = aX
	goto bF
f:
	a3 = int32(uint32(dC-12) >> 2)
	b7 = 127
	hg = base.B2i32(uint32(a3) < uint32(b7))
	if uint32(a3) < uint32(b7) {
		goto bL
	}
	dD = b7
bM:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = dD<<19 | 1610612736
	dE = hg
	dF = a3
	goto bE
bL:
	dD = a3
	goto bM
bG:
	dJ = he
	goto bH
bI:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(b4 == 1) != 0 {
		goto bN
	}
bO:
	goto bJ
bN:
	m.StepsLeft = b - 1
	Fn4454(m, J)
	a = m.M
	b = m.StepsLeft
	dK = 1
	hj = m.G1
	if hj == dK {
		dL = J
		dM = dG
		dN = dH
		dO = dK
		goto p
	}
	goto bO
bK:
	m.G0 = a1 + 16
	dP = J
	goto o
W:
	dQ = aq + 20
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = aq + 12
	*(*int64)(unsafe.Add(a, uint32(dR))) = 0
	a4 = dQ
	a5 = dR
	goto X
Y:
	dS = 4
	m.StepsLeft = b - 1
	hx = Fn4530(m, 0, dS)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		l = a4
		n = c
		o = a5
		p = H
		q = S
		r = y
		s = z
		t = A
		u = aq
		v = B
		w = C
		x = dS
		goto a
	}
	b8 = hx
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8
	goto ab
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b9&8192 != 0 {
		goto bP
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ca = hB
bQ:
	a6 = b9
	cb = ca
	a7 = base.B2i32(ca < 17)
	goto ae
bP:
	ca = int32(uint32(b9)>>15) & 127
	goto bQ
af:
	if a7 != 0 {
		cc = cb
		cd = ar
		ce = a7
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&8192 == 0 {
		goto bR
	}
	dW = base.B2i32(557055 < uint32(N&4161536))
	if 557055 < uint32(N&4161536) {
		ep = a6
		cl = N
		eq = ar
		er = dW
		es = y
		et = z
		eu = A
		ev = B
		ew = C
		goto az
	}
	cc = N
	cd = ar
	ce = dW
q:
	dX = 12
	dY = cc
	dZ = cd
	d0 = ce
	d1 = 0
	O = c + dX
	Z = d + dX
	as = d + 20
	goto ag
bR:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dV = base.B2i32(a8 < 17)
	if a8 < 17 {
		cc = N
		cd = a8
		ce = dV
		goto q
	}
	cm = a6
	eA = N
	bi = a8
	cn = dV
	co = y
	cp = z
	eB = A
	au = B
	av = C
	goto aC
ai:
	d6 = a9 & 8192
	if d6 == 0 {
		goto bS
	}
	d8 = int32(uint32(a9)>>15) & 127
	if d8 <= E {
		al = e
		goto b
	}
	d9 = d8
bT:
	ea = 2
	if d9 == 0 {
		cf = ea
		goto r
	}
	if E < 0 {
		cf = ea
		goto r
	}
	if d6 != 0 {
		goto bU
	}
	hE = *(*int32)(unsafe.Add(a, uint32(as)))
	eb = hE
bV:
	hF = *(*int32)(unsafe.Add(a, uint32(eb+E<<2)))
	cf = hF
r:
	ec = 0
	ed = ec
	ee = ec
	P = cf
	goto aj
bS:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d7 <= E {
		al = e
		goto b
	}
	d9 = d7
	goto bT
bU:
	eb = Z
	goto bV
al:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = eh & 8192
	ab = eh
	goto am
an:
	if cg == 0 {
		goto bW
	}
	ej = base.B2i32(uint32(F) < uint32(int32(uint32(ab)>>15)&127))
	if uint32(F) < uint32(int32(uint32(ab)>>15)&127) {
		bc = F
		bd = O
		at = ej
		goto k
	}
	ek = O
	el = ej
bX:
	ba = ek
	bb = el
	goto ao
bW:
	ei = *(*int32)(unsafe.Add(a, uint32(O)))
	hI = base.B2i32(ei <= F)
	if ei <= F {
		ek = hI
		el = ab
		goto bX
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bc = F
	bd = hJ
	at = ab
	goto k
ap:
	m.StepsLeft = b - 1
	hL = Fn3070(m, e, P)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		l = F
		n = c
		o = aa
		p = ba
		q = P
		r = bb
		s = E
		t = O
		u = e
		v = Z
		w = as
		x = 5
		goto a
	}
	ch = hL
	goto aq
as:
	hP = *(*int32)(unsafe.Add(a, uint32(aa+bd)))
	be = bc + 1
	bf = aa + 4
	bg = hP
	goto at
au:
	m.StepsLeft = b - 1
	hR = Fn3131(m, P, bg)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		l = be
		n = c
		o = bf
		p = bg
		q = P
		r = at
		s = E
		t = O
		u = e
		v = Z
		w = as
		x = 6
		goto a
	}
	bh = hR
	goto av
aw:
	em = base.B2i32(bh == 0)
	if bh == 0 {
		F = be
		aa = bf
		ef = em
		eg = at
		goto ak
	}
	en = em
	goto ax
ay:
	hV = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = hV
	d2 = ci
	d3 = cj
	d4 = P
	d5 = ck
	E = E + 1
	goto ah
aA:
	ex = int32(uint32(cl) >> 15)
	ey = ex
	ez = ex & 127
	goto aB
aD:
	cq = 0
	cr = c + 12
	goto aE
aF:
	cs = 0
	hZ = m.G1
	if hZ == 2 {
		goto bY
	}
	cu = bi
	eC = cs
	cv = cs
bZ:
	h7 = m.G1
	if h7 == 2 {
		goto b0
	}
	cw = cs
b1:
	ie = m.G1
	if ie == 0 {
		goto b2
	}
	bj = eC
b3:
	ih = m.G1
	eD = 0
	if base.B2i32(ih == eD)|base.B2i32(cw == eD) != 0 {
		goto b4
	}
	aw = bj
b5:
	ik = m.G1
	if ik == 0 {
		goto b6
	}
	cx = cv
b7:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(cw == 1) != 0 {
		goto b8
	}
b9:
	iq = m.G1
	if iq == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iA = m.G1
	if iA == 1 {
		l = cm
		n = c
		o = cq
		p = bi
		q = cn
		r = co
		s = cp
		t = cr
		u = e
		v = au
		w = av
		x = 7
		goto a
	}
	ac = eK
	goto aG
bY:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 12
	h3 = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	h5 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = h4
	eC = h6
	cv = h5
	goto bZ
t:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = eJ
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cu
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = eI
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 12
	eK = 0
	goto s
b0:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	cw = id
	goto b1
b2:
	ig = *(*int32)(unsafe.Add(a, _consts[78]))
	bj = ig
	goto b3
b4:
	m.StepsLeft = b - 1
	ii = Fn4466(m, bj, 24, 18079884)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		eH = bj
		eI = cv
		eJ = 0
		goto t
	}
	aw = ii
	goto b5
b6:
	eE = aw + 20
	il = int32(*(*uint8)(unsafe.Add(a, uint32(aw+16))))
	if il&1 != 0 {
		goto cb
	}
	im = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = im
cc:
	cx = eF
	goto b7
cb:
	eF = eE
	goto cc
b8:
	m.StepsLeft = b - 1
	io = Fn7485(m, cx, 18079956, cu)
	a = m.M
	b = m.StepsLeft
	eG = 1
	ip = m.G1
	if ip == eG {
		eH = aw
		eI = cx
		eJ = eG
		goto t
	}
	goto b9
ca:
	eK = aw
	goto s
aH:
	if ac == 0 {
		goto u
	}
	if ac&3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 0
u:
	eL = 0
	ad = ac
	eM = c + 20
	goto aI
aK:
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	bl = eP
	bm = eP & 8192
	goto aL
aM:
	if bm == 0 {
		goto cd
	}
	iG = base.B2i32(uint32(K) < uint32(int32(uint32(bl)>>15)&127))
	if uint32(K) < uint32(int32(uint32(bl)>>15)&127) {
		bC = K
		bD = ax
		aD = bk
		cO = iG
		aE = Q
		bE = ay
		bF = Q
		goto l
	}
	eR = Q
ce:
	eS = 0
	eT = eS
	eU = eS
	L = d + 12
	eV = eR
	ae = d + 20
	goto aN
cd:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	iE = base.B2i32(eQ <= K)
	if eQ <= K {
		eR = bm
		goto ce
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ay)))
	bC = K
	bD = ax
	aD = bk
	cO = iE
	aE = iF
	bE = ay
	bF = Q
	goto l
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&8192 == 0 {
		goto cf
	}
	iK = base.B2i32(int32(uint32(bn)>>15)&127 <= j)
	if int32(uint32(bn)>>15)&127 <= j {
		al = e
		goto b
	}
	eY = L
	eZ = iK
cg:
	iL = *(*int32)(unsafe.Add(a, uint32(eY+R)))
	bo = iL
	bp = bn
	bq = eZ
	goto aQ
cf:
	iI = *(*int32)(unsafe.Add(a, uint32(L)))
	if iI <= j {
		al = e
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	eY = iJ
	eZ = cz
	goto cg
aR:
	br = 0
	iN = m.G1
	if iN == 2 {
		goto ch
	}
	k = ad
	cA = bo
	az = br
	e0 = br
ci:
	iW = m.G1
	if iW == 2 {
		goto cj
	}
	bt = br
ck:
	i3 = m.G1
	if i3 != 0 {
		goto cl
	}
	af = base.B2i32(k == 0)
cm:
	i4 = m.G1
	if i4 == 0 {
		goto cn
	}
	e3 = br
	aA = az
	aB = af
co:
	i6 = m.G1
	if i6 == 0 {
		goto cp
	}
cq:
	i7 = m.G1
	e5 = 0
	if base.B2i32(i7 == e5)|base.B2i32(bt == e5) != 0 {
		goto cr
	}
cs:
	i9 = m.G1
	if i9 == 0 {
		goto ct
	}
cu:
	ja = m.G1
	if ja == 0 {
		goto cv
	}
	bu = k
cw:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(bt == 1) != 0 {
		goto cx
	}
	cC = bu
cy:
	jf = m.G1
	if jf == 0 {
		goto cz
	}
	aC = cC
	bv = aA
	bw = aB
g:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(bt == 2) != 0 {
		goto cA
	}
cB:
	ji = m.G1
	if ji == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	js = m.G1
	if js == 1 {
		l = j
		n = bo
		o = R
		p = ad
		q = L
		r = bp
		s = ae
		t = bq
		u = e
		v = au
		w = av
		x = 8
		goto a
	}
	by = e9
	goto aS
ch:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 16
	iR = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(bs)))
	iT = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	k = iS
	cA = iT
	az = iV
	e0 = iU
	goto ci
h:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = cG
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = cD
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cE
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	e9 = 0
	goto v
cj:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	bt = i2
	goto ck
cl:
	af = e0
	goto cm
cn:
	if af != 0 {
		aC = k
		bv = az
		bw = af
		goto g
	}
	if k&3 != 0 {
		aC = k
		bv = az
		bw = af
		goto g
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if i5&31 != 12 {
		aC = k
		bv = az
		bw = af
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	e2 = e1 & -2
	e3 = e2
	aA = e1
	aB = e2
	goto co
cp:
	cB = e3
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cB == 18079884 {
		goto cu
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cB+52)))
	if e4 != 0 {
		cB = e4
		goto cD
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn4012(m, aB, 18079884)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		cD = k
		cE = aA
		cF = aB
		cG = 0
		goto h
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	e6 = k + 20
	if aA&1 != 0 {
		goto cE
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = jb
cF:
	bu = e7
	goto cw
cE:
	e7 = e6
	goto cF
cx:
	m.StepsLeft = b - 1
	jd = Fn7491(m, bu, cA)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	je = m.G1
	if je == e8 {
		cD = bu
		cE = aA
		cF = aB
		cG = e8
		goto h
	}
	cC = jd
	goto cy
cz:
	e9 = base.B2i32(cC != 0)
	goto v
cA:
	m.StepsLeft = b - 1
	Fn4013(m, aC, 16796388)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		cD = aC
		cE = bv
		cF = bw
		cG = 2
		goto h
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if by != 0 {
		cL = by
		cM = bp
		cN = bq
		goto aX
	}
	cH = 2
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = fa & 8192
	if cI != 0 {
		goto cG
	}
	ju = *(*int32)(unsafe.Add(a, uint32(L)))
	ag = ju
cH:
	if ag == 0 {
		bz = ag
		bA = cH
		goto i
	}
	if j < 0 {
		bz = ag
		bA = cH
		goto i
	}
	jv = base.B2i32(ag <= j)
	if ag <= j {
		bz = jv
		bA = cH
		goto i
	}
	if cI != 0 {
		goto cI
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ae)))
	fb = jw
cJ:
	fc = fb + R
	jx = *(*int32)(unsafe.Add(a, uint32(fc)))
	bz = fc
	bA = jx
i:
	cJ = bz
	bB = bA
	cK = cI
	goto aU
cG:
	ag = int32(uint32(fa)>>15) & 127
	goto cH
cI:
	fb = L
	goto cJ
aV:
	m.StepsLeft = b - 1
	jz = Fn3070(m, e, bB)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		l = j
		n = cJ
		o = R
		p = ad
		q = L
		r = bB
		s = ae
		t = cK
		u = e
		v = au
		w = av
		x = 9
		goto a
	}
	fd = jz
	goto aW
aY:
	j = j + 1
	eW = cL
	R = R + 4
	eX = cM
	cz = cN
	goto aO
aZ:
	jD = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	bG = jD
	goto a0
a1:
	bH = 0
	jF = m.G1
	if jF == 2 {
		goto cK
	}
	G = ad
	ah = bG
	aG = bH
	fe = bH
	aH = bH
cL:
	jP = m.G1
	if jP == 2 {
		goto cM
	}
	aI = bH
cN:
	jW = m.G1
	if jW != 0 {
		goto cO
	}
	ai = base.B2i32(G == 0)
cP:
	jX = m.G1
	if jX == 0 {
		goto cQ
	}
	cP = aG
	aj = ai
	ak = aH
cR:
	jZ = m.G1
	if jZ == 0 {
		goto cS
	}
	cR = cP
cT:
	j0 = m.G1
	fh = 0
	if base.B2i32(j0 == fh)|base.B2i32(aI == fh) != 0 {
		goto cU
	}
cV:
	j2 = m.G1
	if j2 == 0 {
		goto cW
	}
	fi = cR
cX:
	j3 = m.G1
	if j3 == 0 {
		goto cY
	}
	bJ = fi
cZ:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(aI == 1) != 0 {
		goto c0
	}
	aJ = bJ
c1:
	j8 = m.G1
	if j8 == 0 {
		goto c2
	}
c3:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(aI == 2) != 0 {
		goto c4
	}
c:
	kb = m.G1
	if kb == 0 {
		goto c5
	}
	bK = aJ
	bL = aj
	bM = ak
j:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aI == 3) != 0 {
		goto c6
	}
c7:
	ke = m.G1
	if ke == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ko = m.G1
	if ko == 1 {
		l = bC
		n = bD
		o = aD
		p = ad
		q = bG
		r = aE
		s = bE
		t = bF
		u = e
		v = au
		w = av
		x = 10
		goto a
	}
	fn = fm
	goto a2
cK:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 20
	jJ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(aF)))
	jL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	G = jK
	ah = jO
	aG = jL
	fe = jM
	aH = jN
	goto cL
d:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = bQ
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = bP
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 20
	fm = 0
	goto w
cM:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	aI = jV
	goto cN
cO:
	ai = fe
	goto cP
cQ:
	if ai != 0 {
		bK = aG
		bL = ai
		bM = aH
		goto j
	}
	if G&3 != 0 {
		bK = aG
		bL = ai
		bM = aH
		goto j
	}
	jY = *(*int32)(unsafe.Add(a, uint32(G)))
	if jY&31 != 12 {
		bK = aG
		bL = ai
		bM = aH
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(G+16)))
	fg = ff & -2
	cP = fg
	aj = fg
	ak = ff
	goto cR
cS:
	bI = cP
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == 18079884 {
		fi = bI
		goto cX
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bI+52)))
	if cQ != 0 {
		bI = cQ
		goto c9
	}
	cR = cQ
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn4012(m, aj, 18079884)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		bN = cR
		bO = aj
		bP = ak
		bQ = 0
		goto d
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	fj = G + 20
	if ak&1 != 0 {
		goto da
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = j4
db:
	bJ = fk
	goto cZ
da:
	fk = fj
	goto db
c0:
	m.StepsLeft = b - 1
	j6 = Fn7493(m, bJ, ah)
	a = m.M
	b = m.StepsLeft
	fl = 1
	j7 = m.G1
	if j7 == fl {
		bN = bJ
		bO = aj
		bP = ak
		bQ = fl
		goto d
	}
	aJ = j6
	goto c1
c2:
	if aJ != 0 {
		goto c
	}
	if ah == 0 {
		goto c
	}
	if ah&3 != 0 {
		goto c
	}
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn4460(m, G, ah)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		bN = aJ
		bO = aj
		bP = ak
		bQ = 2
		goto d
	}
	goto c
c5:
	fm = base.B2i32(aJ == 0)
	goto w
c6:
	m.StepsLeft = b - 1
	Fn4013(m, G, 16796388)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		bN = bK
		bO = bL
		bP = bM
		bQ = 3
		goto d
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	K = bC + 1
	ax = bD
	bk = aD + 4
	eN = fn
	eO = aE
	ay = bE
	Q = bF
	goto aJ
a4:
	m.G0 = aM + 16
	m.StepsLeft = b
	return al
}
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, gs, gt, gu, gv, gw, c, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, g, bq, Q, dz, dA, ag, R int32
	var S, T, U, V, aG, W, cm, X, dB, Y, ah, gP, gQ, gR, gS, gT int32
	var gU, gV, j, gW, gX, cn, aH, br, ai, gY, dC, dD, bs, gZ, dE, aj int32
	var g0, g1, g2, g3, g4, Z, g5, g6, g7, g8, g9, ha, hb, co, aI, cp int32
	var dF, dG, bt, bu, hc, hd, he, hf, hg, hh, hi, bv, hj, hk, dH, bw int32
	var bx, hl, hm, by, hn, dI, dJ, ho, hp, aJ, hq, dK, bz, hr, dL, hs int32
	var dM, ht, ak, hu, dN, hv, dO, cq, cr, hw, hx, hy, cs, hz, ct, cu int32
	var cv, cw, cx, hA, hB, hC, hD, hE, hF, aa, hG, hH, hI, dP, hJ, dQ int32
	var dR, dS, f, hK, hL, ab, aK, hM, dT, hN, bA, hO, hP, hQ, hR, hS int32
	var al, hT, hU, hV, hW, hX, hY, am, bB, bC, dU, dV, dW, hZ, h0, h1 int32
	var h2, h3, h4, h5, cy, h6, h7, bD, dX, dY, h8, h9, ia, bE, aL, cz int32
	var ib, dZ, d0, ic, id, J, ie, ig, d1, an, cA, bF, cB, ih, d2, d3 int32
	var d4, d5, ii, d6, d7, d8, d9, ea, ij, eb, ik, il, ec, ed, ee, ef int32
	var eg, im, in, io, ip, iq, ir, ao, is, it, iu, eh, ei, iv, cC, iw int32
	var cD, ix, ej, aM, iy, cE, iz, iA, iB, iC, iD, ap, iE, iF, iG, iH int32
	var iI, iJ, cF, bG, bH, bI, ek, el, iK, iL, iM, iN, iO, iP, iQ, cG int32
	var iR, iS, cH, em, iT, iU, iV, bJ, bK, cI, iW, en, eo, iX, iY, K int32
	var iZ, i0, ep, bL, bM, cJ, i1, eq, er, es, i2, et, eu, ev, ew, i3 int32
	var ex, i4, i5, ey, ez, eA, eB, i6, i7, i8, i9, ja, jb, aq, jc, jd int32
	var je, eC, jf, aN, jg, eD, eE, bN, bO, jh, ji, jj, cK, jk, eF, eG int32
	var cL, D, jl, cM, eH, eI, jm, eJ, bP, cN, E, jn, eK, ar, eL, bQ int32
	var bR, n, aO, cO, ac, ad, eM, ae, jo, eN, jp, aP, L, jq, jr, js int32
	var k, jt, ju, bS, cP, bT, eO, bU, eP, eQ, eR, eS, bV, cQ, cR, N int32
	var jv, cS, jw, jx, jy, jz, jA, cT, jB, jC, jD, cU, eT, cV, jE, jF int32
	var jG, jH, jI, jJ, jK, cW, jL, jM, bW, jN, eU, jO, jP, aQ, jQ, eV int32
	var jR, jS, eW, cX, jT, jU, eX, jV, jW, eY, eZ, e0, jX, jY, jZ, j0 int32
	var j1, j2, cY, j3, j4, j5, e1, j6, as, j7, e2, aR, at, F, e3, au int32
	var e4, j8, aS, e5, j9, ka, e6, e7, e8, e9, fa, kb, bX, bY, kc, bZ int32
	var kd, ke, kf, kg, kh, aT, ki, kj, kk, kl, km, G, av, aU, fb, aV int32
	var kn, ko, kp, kq, kr, ks, kt, aW, ku, aw, kv, kw, fc, fd, cZ, ax int32
	var ay, kx, b0, c0, c1, ky, fe, kz, kA, ff, kB, fg, kC, fh, b1, kD int32
	var kE, fi, kF, aX, kG, kH, kI, kJ, b2, b3, b4, kK, kL, kM, b5, b6 int32
	var b7, b8, kN, kO, kP, kQ, kR, kS, aY, kT, kU, kV, fj, kW, c2, kX int32
	var fk, fl, fm, fn, fo, fp, fq, kY, fr, kZ, fs, b9, aZ, a0, a1, a2 int32
	var a3, a4, k0, ca, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, k1, fH, az, a5, fI, fJ, fK, h, fL, c3, fM, c4, c5, k2 int32
	var fN, c6, c7, k3, c8, k4, c9, da, fO, k5, k6, k7, fP, fQ, fR, k8 int32
	var db, dc, dd, de, df, dg, O, dh, k9, fS, a6, a7, a8, H, fT, a9 int32
	var la, lb, lc, ba, i, ld, fU, le, cb, lf, lg, lh, li, lj, cc, lk int32
	var ll, lm, ln, l, di, bb, fV, lo, lp, lq, lr, ls, lt, lu, cd, lv int32
	var aA, lw, lx, fW, fX, fY, bc, bd, ly, dj, fZ, lz, f0, lA, lB, lC int32
	var f1, lD, f2, ce, lE, lF, f3, lG, dk, lH, be, cf, cg, lI, lJ, lK int32
	var dl, dm, dn, do, lL, lM, lN, lO, lP, lQ, ch, lR, lS, lT, f4, lU int32
	var bf, lV, f5, lW, f6, f7, f8, I, P, f9, aB, ga, lX, bg, gb, lY int32
	var lZ, gc, l3, bh, ci, bi, bj, l4, l5, l6, bk, l7, cj, aC, aD, aE int32
	var aF, l8, ck, gd, dp, dq, l9, cl, bl, bm, bn, af, bo, bp, ma, ge int32
	var gf, dr, ds, dt, du, dv, dw, dx, mb, mc, md, gg, gh, gi, gj, gk int32
	var gl, gm, gn, me, mf, dy, mg, gp, gq, gr, mh, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, mi, mj, mk, ml, mm, mn int32
	var d, mo, mp, mq int32
	_ = jU
	e = 0
	gs = m.G1
	if gs == 2 {
		goto A
	}
	g = l0
	bq = l1
	Q = l2
	dz = e
	dA = e
	ag = e
	R = e
	S = e
	T = e
	U = e
	V = e
	aG = e
	W = e
	cm = e
	X = e
	dB = e
	Y = e
	ah = e
B:
	gP = m.G1
	if gP == 2 {
		goto C
	}
	j = e
D:
	gW = m.G1
	if gW == 0 {
		goto E
	}
	aH = dz
	br = dA
	ai = dB
F:
	gY = m.G1
	if gY == 0 {
		goto G
	}
	bs = aH
H:
	gZ = m.G1
	dE = 0
	if base.B2i32(gZ == dE)|base.B2i32(j == dE) != 0 {
		goto I
	}
	dQ = cm
J:
	dR = bs
	dS = br
	f = dQ
K:
	hK = m.G1
	if hK == 0 {
		goto L
	}
	ab = dR
	aK = dS
M:
	hM = m.G1
	if aK != 0 {
		goto N
	}
	dT = 1
O:
	if dT != 0 {
		goto P
	}
	cD = aG
Q:
	ix = m.G1
	if ix == 0 {
		goto R
	}
	aM = aK
S:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(j == 2) != 0 {
		goto T
	}
	aN = cD
U:
	jg = m.G1
	if jg == 0 {
		goto V
	}
	bN = ab
	bO = ag
W:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(j == 3) != 0 {
		goto X
	}
	cK = aM
Y:
	jk = m.G1
	if jk == 0 {
		goto Z
	}
aa:
	eF = bN
	eG = cK
	cL = bO
	D = aN
ab:
	jl = m.G1
	if jl == 0 {
		goto ac
	}
	bP = eF
	cN = eG
	E = ah
ad:
	jn = m.G1
	if jn == 0 {
		goto ae
	}
	eK = R
	ar = Y
af:
	eL = bP
	bQ = cN
	bR = cL
	n = eK
	aO = S
	cO = T
	ac = U
	ad = V
	eM = W
	ae = X
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = m.G1
	if jo == 0 {
		goto ah
	}
	aP = eL
	L = eM
ai:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(j == 4) != 0 {
		goto aj
	}
	k = cO
ak:
	jt = m.G1
	if jt == 0 {
		goto al
	}
am:
	ju = m.G1
	if ju == 0 {
		goto an
	}
	bV = aP
	cQ = bQ
	cR = bR
	N = aO
ao:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
	as = bV
aq:
	j7 = m.G1
	if j7 == 0 {
		goto ar
	}
	e2 = as
	aR = ac
	at = ae
as:
	F = e2
	e3 = cQ
	au = cR
	e4 = ad
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = m.G1
	if j8 == 0 {
		goto au
	}
	bX = e3
	bY = e4
av:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(j == 6) != 0 {
		goto aw
	}
	c2 = bX
ax:
	kX = m.G1
	if kX == 0 {
		goto ay
	}
	fk = F
	fl = c2
	fm = au
	fn = N
	fo = aR
	fp = bY
	fq = at
az:
	kY = m.G1
	if kY == 0 {
		goto aA
	}
	fs = fk
aB:
	b9 = fs
	aZ = fl
	a0 = fm
	a1 = fn
	a2 = fo
	a3 = fp
	a4 = fq
d:
	k0 = m.G1
	if k0 == 0 {
		goto aC
	}
	fu = b9
	fv = n
aD:
	fw = fu
	fx = aZ
	fy = a0
	fz = fv
	fA = a1
	fB = k
	fC = a2
	fD = a3
	fE = L
	fF = a4
	fG = ar
aE:
	k1 = m.G1
	if k1 == 0 {
		goto aF
	}
	fH = fz
	az = fE
	a5 = fG
aG:
	fI = fw
	fJ = fx
	fK = fy
	h = fH
	fL = fA
	c3 = fB
	fM = fC
	c4 = fD
	c5 = fF
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = m.G1
	if k2 == 0 {
		goto aI
	}
	de = fI
	df = fJ
	dg = fK
	O = fL
	dh = fM
aJ:
	k9 = m.G1
	if base.B2i32(k9 == 0)&E != 0 {
		cl = de
		bl = df
		bm = dg
		bn = c3
		af = dh
		bo = c4
		bp = c5
		goto e
	}
	fS = de
	a6 = df
	a7 = dg
	a8 = c3
	H = dh
	fT = c4
	a9 = c5
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = m.G1
	if la == 0 {
		goto aL
	}
	ba = fS
	i = fT
aM:
	ld = m.G1
	if ba != 0 {
		goto aN
	}
	fU = 1
aO:
	if fU != 0 {
		goto aP
	}
	f5 = ba
aQ:
	lW = m.G1
	if lW == 0 {
		goto aR
	}
	f7 = f5
	f8 = a7
	I = a9
aS:
	P = f7
	f9 = a6
	aB = f8
	ga = a8
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = m.G1
	if lX == 0 {
		goto aU
	}
	bh = P
	ci = f9
	bi = aB
	bj = ga
aV:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(j == 8) != 0 {
		goto aW
	}
	bk = ci
aX:
	l7 = m.G1
	if l7 == 0 {
		goto aY
	}
	cj = bh
	aC = bk
	aD = bi
	aE = bj
	aF = I
f:
	l8 = m.G1
	if l8 == 0 {
		goto aZ
	}
	dp = cj
	dq = H
a0:
	l9 = m.G1
	if l9 == 0 {
		dr = dp
		ds = aC
		dt = aD
		du = aE
		dv = dq
		dw = i
		dx = aF
		goto a1
	}
	cl = dp
	bl = aC
	bm = aD
	bn = aE
	af = dq
	bo = i
	bp = aF
e:
	ma = m.G1
	if ma == 0 {
		goto a2
	}
	gf = cl
a3:
	dr = gf
	ds = bl
	dt = bm
	du = bn
	dv = af
	dw = bo
	dx = bp
a1:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(j == 9) != 0 {
		goto a4
	}
	gg = dr
a5:
	gh = gg
	gi = ds
	gj = dt
	gk = du
	gl = dv
	gm = dw
	gn = dx
a6:
	me = m.G1
	if me == 0 {
		goto a7
	}
m:
	mf = m.G1
	if mf == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 72
	gw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = gx
	bq = gO
	Q = gy
	dz = gz
	dA = gA
	ag = gB
	R = gC
	S = gD
	T = gE
	U = gF
	V = gG
	aG = gL
	W = gH
	cm = gK
	X = gI
	dB = gJ
	Y = gM
	ah = gN
	goto B
a:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = C
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = B
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 72
	m.StepsLeft = b
	return 0
C:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	j = gV
	goto D
E:
	gX = m.G0
	cn = gX - 16
	m.G0 = cn
	aH = cn
	br = base.B2i32(1023 < uint32(g))
	ai = cn
	goto F
G:
	if br != 0 {
		bs = ai + 8
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	dC = (g + 15) & -16
	dD = aH - dC
	m.G0 = dD
	dR = aH
	dS = dC
	f = dD
	goto K
I:
	aj = 0
	g0 = m.G1
	if g0 == 2 {
		goto a9
	}
	co = bs
	aI = g
	cp = aj
	dF = aj
	dG = aj
	bt = aj
	bu = aj
ba:
	hc = m.G1
	if hc == 2 {
		goto bb
	}
	bv = aj
bc:
	hj = m.G1
	if hj == 0 {
		goto bd
	}
	bw = dF
	bx = dG
be:
	hl = m.G1
	if hl == 0 {
		goto bf
	}
	by = co
bg:
	hn = m.G1
	dI = 0
	if base.B2i32(hn == dI)|base.B2i32(bv == dI) != 0 {
		goto bh
	}
bi:
	hp = m.G1
	if hp == 0 {
		goto bj
	}
	aJ = by
bk:
	hq = m.G1
	if hq == 0 {
		goto bl
	}
	bz = bw
bm:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(bv == 1) != 0 {
		goto bn
	}
	ak = bz
bo:
	hu = m.G1
	if hu == 0 {
		goto bp
	}
	cq = bt
	cr = bu
bq:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bv == 2) != 0 {
		goto br
	}
	cs = aJ
bs:
	hz = m.G1
	if hz == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hJ = m.G1
	if hJ == 1 {
		o = bs
		p = br
		q = ag
		r = R
		s = S
		t = T
		u = U
		v = V
		w = aG
		x = W
		y = cm
		z = X
		A = Y
		B = ah
		C = 0
		goto a
	}
	dQ = dP
	goto J
a9:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 28
	g4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	g6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	ha = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	co = g5
	aI = hb
	cp = g6
	dF = g7
	dG = g8
	bt = g9
	bu = ha
	goto ba
g:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = cx
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = cw
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 28
	dP = 0
	goto n
bb:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	bv = hi
	goto bc
bd:
	hk = m.G0
	dH = hk - 16
	m.G0 = dH
	bw = base.B2i32(0 <= aI)
	bx = dH
	goto be
bf:
	if bw != 0 {
		aJ = co
		goto bk
	}
	hm = *(*int32)(unsafe.Add(a, _consts[11]))
	by = hm
	goto bg
bh:
	dJ = 0
	m.StepsLeft = b - 1
	Fn3986(m, by, 16965297, dJ)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		ct = by
		cu = bw
		cv = bt
		cw = bu
		cx = dJ
		goto g
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	dK = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = dK
	bz = dK
	goto bm
bn:
	dL = 0
	m.StepsLeft = b - 1
	hs = Fn4452(m, bz, dL, 32794, 1610612736, dL, 16)
	a = m.M
	b = m.StepsLeft
	dM = 1
	ht = m.G1
	if ht == dM {
		ct = aJ
		cu = bz
		cv = bt
		cw = bu
		cx = dM
		goto g
	}
	ak = hs
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	dN = ak + 12
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(hv)
	dO = ak + 4
	*(*int64)(unsafe.Add(a, uint32(dO))) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ak
	cq = dN
	cr = dO
	goto bq
br:
	m.StepsLeft = b - 1
	hx = Fn4585(m, aI)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		ct = aJ
		cu = ak
		cv = cq
		cw = cr
		cx = 2
		goto g
	}
	cs = hx
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(cp)
	m.G0 = bx + 16
	dP = cs
	goto n
L:
	hL = *(*int32)(unsafe.Add(a, _consts[76]))
	ab = hL
	aK = 0
	goto M
N:
	dT = hM
	goto O
P:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(j == 1) != 0 {
		goto bu
	}
	cC = aG
bv:
	iw = m.G1
	if iw == 0 {
		eF = ab
		eG = aK
		cL = ag
		D = cC
		goto ab
	}
	cD = cC
	goto Q
bu:
	bA = 0
	hO = m.G1
	if hO == 2 {
		goto bw
	}
	am = ab
	bB = 8199
	bC = 24
	dU = bA
	dV = bA
	dW = bA
bx:
	hZ = m.G1
	if hZ == 2 {
		goto by
	}
	cy = bA
bz:
	h6 = m.G1
	if h6 == 0 {
		goto bA
	}
	bE = dU
	aL = dV
	cz = dW
bB:
	ib = m.G1
	dZ = 0
	if base.B2i32(ib == dZ)|base.B2i32(cy == dZ) != 0 {
		goto bC
	}
	J = bC
bD:
	ie = m.G1
	ig = m.G1
	if ig != 0 {
		goto bE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if J&3 != 0 {
		cA = am
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an&31 != 26 {
		cA = an
		goto h
	}
	if an&127002 == 53274 {
		cA = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an & -131078
	d3 = an
	d4 = d1
	d5 = aL
bF:
	ii = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	d6 = d3
	d7 = d4
	d8 = d5
	d9 = base.B2i32(ii&64 == 0)
bG:
	if d9 != 0 {
		goto bH
	}
	ea = 1
bI:
	if ea != 0 {
		goto bJ
	}
bK:
	il = m.G1
	if il == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ei = 1
	iv = m.G1
	if iv == ei {
		o = ab
		p = aK
		q = ag
		r = R
		s = S
		t = T
		u = U
		v = V
		w = aG
		x = W
		y = f
		z = X
		A = Y
		B = ah
		C = ei
		goto a
	}
	cC = eh
	goto bv
bw:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 24
	hS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(al)))
	hU = *(*int32)(unsafe.Add(a, uint32(al)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(al)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(al)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = hT
	bB = hY
	bC = hU
	dU = hV
	dV = hW
	dW = hX
	goto bx
p:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = eg
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ec
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = cz
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 24
	eh = 0
	goto o
by:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	cy = h5
	goto bz
bA:
	h7 = m.G0
	bD = h7 - 16
	m.G0 = bD
	dX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dX
	dY = 12
	h8 = *(*int32)(unsafe.Add(a, uint32(dX+28)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+dY)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+328)))
	bE = bD
	aL = ia
	cz = bD + dY
	goto bB
bC:
	d0 = 1
	m.StepsLeft = b - 1
	ic = Fn4453(m, aL, am, bB, d0, bC, cz)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == d0 {
		ec = am
		ed = bB
		ee = bC
		ef = aL
		eg = 0
		goto p
	}
	J = ic
	goto bD
bE:
	d6 = am
	d7 = bB
	d8 = aL
	d9 = am
	goto bG
h:
	bF = int32(uint32(d1-12) >> 2)
	cB = 127
	ih = base.B2i32(uint32(bF) < uint32(cB))
	if uint32(bF) < uint32(cB) {
		goto bM
	}
	d2 = cB
bN:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = d2<<19 | 1610612736
	d3 = cA
	d4 = bF
	d5 = ih
	goto bF
bM:
	d2 = bF
	goto bN
bH:
	ea = ie
	goto bI
bJ:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(cy == 1) != 0 {
		goto bO
	}
bP:
	goto bK
bO:
	m.StepsLeft = b - 1
	Fn4454(m, J)
	a = m.M
	b = m.StepsLeft
	eb = 1
	ik = m.G1
	if ik == eb {
		ec = d6
		ed = d7
		ee = J
		ef = d8
		eg = eb
		goto p
	}
	goto bP
bL:
	m.G0 = bE + 16
	eh = J
	goto o
R:
	ej = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ej
	aM = ej
	goto S
T:
	cE = 0
	iz = m.G1
	if iz == 2 {
		goto bQ
	}
	cF = aM
	bG = ab
	bH = 7
	bI = 24
	ek = cE
	el = cE
bR:
	iK = m.G1
	if iK == 2 {
		goto bS
	}
	cG = cE
bT:
	iR = m.G1
	if iR == 0 {
		goto bU
	}
	bJ = cF
	bK = ek
	cI = el
bV:
	iW = m.G1
	en = 0
	if base.B2i32(iW == en)|base.B2i32(cG == en) != 0 {
		goto bW
	}
	K = bJ
bX:
	iZ = m.G1
	i0 = m.G1
	if i0 != 0 {
		goto bY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if K&3 != 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if bL&31 != 26 {
		goto i
	}
	if bL&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL & -131078
	er = bL
	es = ep
bZ:
	i2 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	et = er
	eu = es
	ev = base.B2i32(i2&64 == 0)
b0:
	if ev != 0 {
		goto b1
	}
	ew = 1
b2:
	if ew != 0 {
		goto b3
	}
b4:
	i5 = m.G1
	if i5 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jf = m.G1
	if jf == 1 {
		o = ab
		p = aM
		q = ag
		r = R
		s = S
		t = T
		u = U
		v = V
		w = cD
		x = W
		y = f
		z = X
		A = Y
		B = ah
		C = 2
		goto a
	}
	aN = eC
	goto U
bQ:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 24
	iD = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(ap)))
	iF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cF = iE
	bG = iJ
	bH = iF
	bI = iG
	ek = iH
	el = iI
	goto bR
r:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = eB
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ey
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = cI
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 24
	eC = 0
	goto q
bS:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	cG = iQ
	goto bT
bU:
	iS = m.G0
	cH = iS - 16
	m.G0 = cH
	em = 12
	iT = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT+em)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU+328)))
	bJ = iV
	bK = cH
	cI = cH + em
	goto bV
bW:
	eo = 1
	m.StepsLeft = b - 1
	iX = Fn4453(m, bJ, bG, bH, eo, bI, cI)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == eo {
		ey = bJ
		ez = bH
		eA = bI
		eB = 0
		goto r
	}
	K = iX
	goto bX
bY:
	et = bH
	eu = bI
	ev = bG
	goto b0
i:
	bM = int32(uint32(ep-12) >> 2)
	cJ = 127
	i1 = base.B2i32(uint32(bM) < uint32(cJ))
	if uint32(bM) < uint32(cJ) {
		goto b6
	}
	eq = cJ
b7:
	*(*int32)(unsafe.Add(a, uint32(K+8))) = eq<<19 | 1610612736
	er = i1
	es = bM
	goto bZ
b6:
	eq = bM
	goto b7
b1:
	ew = iZ
	goto b2
b3:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(cG == 1) != 0 {
		goto b8
	}
b9:
	goto b4
b8:
	m.StepsLeft = b - 1
	Fn4454(m, K)
	a = m.M
	b = m.StepsLeft
	ex = 1
	i4 = m.G1
	if i4 == ex {
		ey = K
		ez = et
		eA = eu
		eB = ex
		goto r
	}
	goto b9
b5:
	m.G0 = bK + 16
	eC = K
	goto q
V:
	eD = aN + 20
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = aN + 12
	*(*int64)(unsafe.Add(a, uint32(eE))) = 0
	bN = eD
	bO = eE
	goto W
X:
	m.StepsLeft = b - 1
	ji = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		o = bN
		p = aM
		q = bO
		r = R
		s = S
		t = T
		u = U
		v = V
		w = aN
		x = W
		y = f
		z = X
		A = Y
		B = ah
		C = 3
		goto a
	}
	cK = ji
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = cK
	goto aa
ac:
	cM = 0
	eH = *(*int32)(unsafe.Add(a, uint32(Q)))
	eI = base.B2i32(eH&8192 == cM)
	if eI == cM {
		goto ca
	}
	jm = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	eJ = jm
cb:
	bP = eJ
	cN = eI
	E = base.B2i32(g <= cM)
	goto ad
ca:
	eJ = int32(uint32(eH)>>15) & 127
	goto cb
ae:
	if E != 0 {
		fw = bP
		fx = cN
		fy = cL
		fz = R
		fA = S
		fB = T
		fC = U
		fD = V
		fE = W
		fF = X
		fG = Y
		goto aE
	}
	eK = 0
	ar = base.B2i32(bP < 17)
	goto af
ah:
	eN = n<<2 + bq
	jp = *(*int32)(unsafe.Add(a, uint32(eN)))
	aP = jp
	L = eN
	goto ai
aj:
	m.StepsLeft = b - 1
	jr = Fn6087(m, aP, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		o = aP
		p = bQ
		q = bR
		r = n
		s = aO
		t = cO
		u = ac
		v = ad
		w = D
		x = L
		y = f
		z = ae
		A = ar
		B = E
		C = 4
		goto a
	}
	k = jr
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	goto am
an:
	if ar != 0 {
		fk = aP
		fl = bQ
		fm = bR
		fn = aO
		fo = ac
		fp = ad
		fq = ae
		goto az
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS&8192 == 0 {
		goto cc
	}
	bU = bS & 4161536
	eP = base.B2i32(524288 < uint32(bU))
	*(*uint8)(unsafe.Add(a, uint32(n+f))) = uint8(eP)
	eQ = base.B2i32(uint32(bU) < 524289)
	if uint32(bU) < 524289 {
		b9 = bS
		aZ = eQ
		a0 = bU
		a1 = eP
		a2 = ac
		a3 = ad
		a4 = ae
		goto d
	}
	eR = int32(uint32(bS)>>15) & 127
	eS = eQ
cd:
	bV = eR
	cQ = eS
	cR = 0
	N = k + 12
	goto ao
cc:
	cP = n + f
	bT = *(*int32)(unsafe.Add(a, uint32(k+12)))
	eO = base.B2i32(16 < bT)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(eO)
	if 16 < bT {
		eR = bT
		eS = cP
		goto cd
	}
	b9 = bT
	aZ = cP
	a0 = eO
	a1 = aO
	a2 = ac
	a3 = ad
	a4 = ae
	goto d
ap:
	cS = 0
	jw = m.G1
	if jw == 2 {
		goto ce
	}
	cU = bV
	eT = cS
	cV = cS
cf:
	jE = m.G1
	if jE == 2 {
		goto cg
	}
	cW = cS
ch:
	jL = m.G1
	if jL == 0 {
		goto ci
	}
	bW = eT
cj:
	jN = m.G1
	eU = 0
	if base.B2i32(jN == eU)|base.B2i32(cW == eU) != 0 {
		goto ck
	}
	aQ = bW
cl:
	jQ = m.G1
	if jQ == 0 {
		goto cm
	}
	cX = cV
cn:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(cW == 1) != 0 {
		goto co
	}
cp:
	jW = m.G1
	if jW == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j6 = m.G1
	if j6 == 1 {
		o = bV
		p = cQ
		q = cR
		r = n
		s = N
		t = k
		u = ac
		v = ad
		w = D
		x = L
		y = f
		z = ae
		A = ar
		B = E
		C = 5
		goto a
	}
	as = e1
	goto aq
ce:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 12
	jA = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(cT)))
	jC = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = jB
	eT = jD
	cV = jC
	goto cf
t:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = e0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cU
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = eZ
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 12
	e1 = 0
	goto s
cg:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	cW = jK
	goto ch
ci:
	jM = *(*int32)(unsafe.Add(a, _consts[78]))
	bW = jM
	goto cj
ck:
	m.StepsLeft = b - 1
	jO = Fn4466(m, bW, 24, 18079884)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		eY = bW
		eZ = cV
		e0 = 0
		goto t
	}
	aQ = jO
	goto cl
cm:
	eV = aQ + 20
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if jR&1 != 0 {
		goto cr
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = jS
cs:
	cX = eW
	goto cn
cr:
	eW = eV
	goto cs
co:
	m.StepsLeft = b - 1
	jU = Fn7485(m, cX, 18079956, cU)
	a = m.M
	b = m.StepsLeft
	eX = 1
	jV = m.G1
	if jV == eX {
		eY = aQ
		eZ = cX
		e0 = eX
		goto t
	}
	goto cp
cq:
	e1 = aQ
	goto s
ar:
	if as == 0 {
		goto u
	}
	if as&3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(as+4))) = 0
u:
	e2 = 0
	aR = k + 20
	at = as
	goto as
au:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if aS&8192 == 0 {
		goto ct
	}
	e6 = base.B2i32(uint32(F) < uint32(int32(uint32(aS)>>15)&127))
	if uint32(F) < uint32(int32(uint32(aS)>>15)&127) {
		e9 = N
		fa = e6
		goto v
	}
	e7 = N
	e8 = e6
cu:
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	b9 = F
	aZ = e7
	a0 = au
	a1 = N
	a2 = aR
	a3 = e8
	a4 = at
	goto d
v:
	kb = *(*int32)(unsafe.Add(a, uint32(e9+au)))
	bX = kb
	bY = fa
	goto av
ct:
	e5 = *(*int32)(unsafe.Add(a, uint32(N)))
	j9 = base.B2i32(e5 <= F)
	if e5 <= F {
		e7 = j9
		e8 = aS
		goto cu
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aR)))
	e9 = ka
	fa = aS
	goto v
aw:
	bZ = 0
	kd = m.G1
	if kd == 2 {
		goto cv
	}
	G = at
	av = bX
	aU = bZ
	fb = bZ
	aV = bZ
cw:
	kn = m.G1
	if kn == 2 {
		goto cx
	}
	aW = bZ
cy:
	ku = m.G1
	if ku != 0 {
		goto cz
	}
	aw = base.B2i32(G == 0)
cA:
	kv = m.G1
	if kv == 0 {
		goto cB
	}
	cZ = aU
	ax = aw
	ay = aV
cC:
	kx = m.G1
	if kx == 0 {
		goto cD
	}
	c1 = cZ
cE:
	ky = m.G1
	fe = 0
	if base.B2i32(ky == fe)|base.B2i32(aW == fe) != 0 {
		goto cF
	}
cG:
	kA = m.G1
	if kA == 0 {
		goto cH
	}
	ff = c1
cI:
	kB = m.G1
	if kB == 0 {
		goto cJ
	}
	b1 = ff
cK:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(aW == 1) != 0 {
		goto cL
	}
	aX = b1
cM:
	kG = m.G1
	if kG == 0 {
		goto cN
	}
cO:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(aW == 2) != 0 {
		goto cP
	}
b:
	kJ = m.G1
	if kJ == 0 {
		goto cQ
	}
	b2 = aX
	b3 = ax
	b4 = ay
j:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(aW == 3) != 0 {
		goto cR
	}
cS:
	kM = m.G1
	if kM == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kW = m.G1
	if kW == 1 {
		o = F
		p = bX
		q = au
		r = n
		s = N
		t = k
		u = aR
		v = bY
		w = D
		x = L
		y = f
		z = at
		A = ar
		B = E
		C = 6
		goto a
	}
	c2 = fj
	goto ax
cv:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 20
	kh = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(aT)))
	kj = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	km = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	G = ki
	av = km
	aU = kj
	fb = kk
	aV = kl
	goto cw
c:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = b8
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = G
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = b7
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 20
	fj = 0
	goto w
cx:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	aW = kt
	goto cy
cz:
	aw = fb
	goto cA
cB:
	if aw != 0 {
		b2 = aU
		b3 = aw
		b4 = aV
		goto j
	}
	if G&3 != 0 {
		b2 = aU
		b3 = aw
		b4 = aV
		goto j
	}
	kw = *(*int32)(unsafe.Add(a, uint32(G)))
	if kw&31 != 12 {
		b2 = aU
		b3 = aw
		b4 = aV
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(G+16)))
	fd = fc & -2
	cZ = fd
	ax = fd
	ay = fc
	goto cC
cD:
	b0 = cZ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 18079884 {
		ff = b0
		goto cI
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b0+52)))
	if c0 != 0 {
		b0 = c0
		goto cU
	}
	c1 = c0
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn4012(m, ax, 18079884)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		b5 = c1
		b6 = ax
		b7 = ay
		b8 = 0
		goto c
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	fg = G + 20
	if ay&1 != 0 {
		goto cV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = kC
cW:
	b1 = fh
	goto cK
cV:
	fh = fg
	goto cW
cL:
	m.StepsLeft = b - 1
	kE = Fn7493(m, b1, av)
	a = m.M
	b = m.StepsLeft
	fi = 1
	kF = m.G1
	if kF == fi {
		b5 = b1
		b6 = ax
		b7 = ay
		b8 = fi
		goto c
	}
	aX = kE
	goto cM
cN:
	if aX != 0 {
		goto b
	}
	if av == 0 {
		goto b
	}
	if av&3 != 0 {
		goto b
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4460(m, G, av)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		b5 = aX
		b6 = ax
		b7 = ay
		b8 = 2
		goto c
	}
	goto b
cQ:
	fj = base.B2i32(aX == 0)
	goto w
cR:
	m.StepsLeft = b - 1
	Fn4013(m, G, 16796388)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		b5 = b2
		b6 = b3
		b7 = b4
		b8 = 3
		goto c
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	F = F + 1
	e3 = c2
	au = au + 4
	e4 = bY
	goto at
aA:
	fr = n + f
	kZ = 0
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(kZ)
	fs = fr
	goto aB
aC:
	ca = n + 1
	ft = base.B2i32(ca != g)
	if ca != g {
		eL = ft
		bQ = aZ
		bR = a0
		n = ca
		aO = a1
		cO = k
		ac = a2
		ad = a3
		eM = L
		ae = a4
		goto ag
	}
	fu = ft
	fv = ca
	goto aD
aF:
	fH = 0
	az = Q + 12
	a5 = Q + 20
	goto aG
aI:
	fN = *(*int32)(unsafe.Add(a, uint32(Q)))
	c6 = fN & 8192
	if c6 == 0 {
		goto cX
	}
	c8 = int32(uint32(fN)>>15) & 127
	k4 = base.B2i32(c8 <= h)
	if c8 <= h {
		goto m
	}
	c9 = c8
	da = k4
cY:
	fO = 2
	k5 = base.B2i32(c9 == 0)
	if c9 == 0 {
		db = k5
		dc = da
		dd = fO
		goto x
	}
	k6 = base.B2i32(h < 0)
	if h < 0 {
		db = k6
		dc = da
		dd = fO
		goto x
	}
	if c6 != 0 {
		goto cZ
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	fP = k7
c0:
	fQ = h << 2
	fR = fP + fQ
	k8 = *(*int32)(unsafe.Add(a, uint32(fR)))
	db = fR
	dc = fQ
	dd = k8
x:
	de = db
	df = dc
	dg = c6
	O = dd
	dh = 0
	goto aJ
cX:
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	k3 = base.B2i32(h < c7)
	if h < c7 {
		c9 = c7
		da = k3
		goto cY
	}
	goto m
cZ:
	fP = az
	goto c0
aL:
	lb = *(*int32)(unsafe.Add(a, uint32(H<<2+bq)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(H+f))))
	ba = base.B2i32(lc != 1)
	i = lb
	goto aM
aN:
	fU = ld
	goto aO
aP:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(j == 7) != 0 {
		goto c1
	}
	bf = ba
c2:
	lV = m.G1
	if lV == 0 {
		goto c3
	}
	f5 = bf
	goto aQ
c1:
	cb = 0
	lf = m.G1
	if lf == 2 {
		goto c4
	}
	l = i
	di = O
	bb = cb
	fV = cb
c5:
	lo = m.G1
	if lo == 2 {
		goto c6
	}
	cd = cb
c7:
	lv = m.G1
	if lv != 0 {
		goto c8
	}
	aA = base.B2i32(l == 0)
c9:
	lw = m.G1
	if lw == 0 {
		goto da
	}
	fY = cb
	bc = bb
	bd = aA
db:
	ly = m.G1
	if ly == 0 {
		goto dc
	}
dd:
	lz = m.G1
	f0 = 0
	if base.B2i32(lz == f0)|base.B2i32(cd == f0) != 0 {
		goto de
	}
df:
	lB = m.G1
	if lB == 0 {
		goto dg
	}
dh:
	lC = m.G1
	if lC == 0 {
		goto di
	}
	ce = l
dj:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(cd == 1) != 0 {
		goto dk
	}
	dk = ce
dl:
	lH = m.G1
	if lH == 0 {
		goto dm
	}
	be = dk
	cf = bc
	cg = bd
k:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(cd == 2) != 0 {
		goto dn
	}
do:
	lK = m.G1
	if lK == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lU = m.G1
	if lU == 1 {
		o = ba
		p = a6
		q = a7
		r = h
		s = O
		t = a8
		u = H
		v = i
		w = D
		x = az
		y = f
		z = a9
		A = a5
		B = E
		C = 7
		goto a
	}
	bf = f4
	goto c2
c4:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 16
	lj = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(cc)))
	ll = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	l = lk
	di = ll
	bb = ln
	fV = lm
	goto c5
l:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = do
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dl
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dm
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 16
	f4 = 0
	goto y
c6:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 4
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	cd = lu
	goto c7
c8:
	aA = fV
	goto c9
da:
	if aA != 0 {
		be = l
		cf = bb
		cg = aA
		goto k
	}
	if l&3 != 0 {
		be = l
		cf = bb
		cg = aA
		goto k
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l)))
	if lx&31 != 12 {
		be = l
		cf = bb
		cg = aA
		goto k
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l+16)))
	fX = fW & -2
	fY = fX
	bc = fW
	bd = fX
	goto db
dc:
	dj = fY
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dj == 18079884 {
		goto dh
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(dj+52)))
	if fZ != 0 {
		dj = fZ
		goto dq
	}
	goto dd
de:
	m.StepsLeft = b - 1
	Fn4012(m, bd, 18079884)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		dl = l
		dm = bc
		dn = bd
		do = 0
		goto l
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	f1 = l + 20
	if bc&1 != 0 {
		goto dr
	}
	lD = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = lD
ds:
	ce = f2
	goto dj
dr:
	f2 = f1
	goto ds
dk:
	m.StepsLeft = b - 1
	lF = Fn7491(m, ce, di)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	lG = m.G1
	if lG == f3 {
		dl = ce
		dm = bc
		dn = bd
		do = f3
		goto l
	}
	dk = lF
	goto dl
dm:
	f4 = base.B2i32(dk != 0)
	goto y
dn:
	m.StepsLeft = b - 1
	Fn4013(m, be, 16796388)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		dl = be
		dm = cf
		dn = cg
		do = 2
		goto l
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	if bf != 0 {
		cl = bf
		bl = a6
		bm = a7
		bn = a8
		af = H
		bo = i
		bp = a9
		goto e
	}
	cj = bf
	aC = a6
	aD = a7
	aE = a8
	aF = a9
	goto f
aR:
	f6 = 0
	f7 = f6
	f8 = f6
	I = i + 12
	goto aS
aU:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg&8192 == 0 {
		goto dt
	}
	if uint32(int32(uint32(bg)>>15)&127) <= uint32(P) {
		cj = P
		aC = I
		aD = aB
		aE = bg
		aF = I
		goto f
	}
	gc = I
du:
	l3 = *(*int32)(unsafe.Add(a, uint32(gc+aB)))
	bh = P + 1
	ci = l3
	bi = aB + 4
	bj = bg
	goto aV
dt:
	gb = *(*int32)(unsafe.Add(a, uint32(I)))
	lY = base.B2i32(gb <= P)
	if gb <= P {
		cj = P
		aC = lY
		aD = aB
		aE = bg
		aF = I
		goto f
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(i+20)))
	gc = lZ
	goto du
aW:
	m.StepsLeft = b - 1
	l5 = Fn3131(m, O, ci)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		o = bh
		p = ci
		q = bi
		r = h
		s = O
		t = bj
		u = H
		v = i
		w = D
		x = az
		y = f
		z = I
		A = a5
		B = E
		C = 8
		goto a
	}
	bk = l5
	goto aX
aY:
	if bk != 0 {
		cl = bh
		bl = bk
		bm = bi
		bn = bj
		af = H
		bo = i
		bp = I
		goto e
	}
	P = bh
	f9 = bk
	aB = bi
	ga = bj
	goto aT
aZ:
	ck = H + 1
	gd = base.B2i32(ck != g)
	if ck != g {
		fS = gd
		a6 = aC
		a7 = aD
		a8 = aE
		H = ck
		fT = i
		a9 = aF
		goto aK
	}
	dp = gd
	dq = ck
	goto a0
a2:
	ge = base.B2i32(g != af)
	if g != af {
		gh = ge
		gi = bl
		gj = bm
		gk = bn
		gl = af
		gm = bo
		gn = bp
		goto a6
	}
	gf = ge
	goto a3
a4:
	m.StepsLeft = b - 1
	mc = Fn3070(m, D, O)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		o = dr
		p = ds
		q = dt
		r = h
		s = O
		t = du
		u = dv
		v = dw
		w = D
		x = az
		y = f
		z = dx
		A = a5
		B = E
		C = 9
		goto a
	}
	gg = mc
	goto a5
a7:
	fI = gh
	fJ = gi
	fK = gj
	h = h + 1
	fL = O
	c3 = gk
	fM = gl
	c4 = gm
	c5 = gn
	goto aH
a8:
	dy = ai + 8
	mg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if mg == 0 {
		goto z
	}
	gp = *(*int32)(unsafe.Add(a, uint32(dy)))
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(dy))) = gq
	if gp == gq {
		goto z
	}
	gr = gp + 4
	mh = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int64)(unsafe.Add(a, uint32(gr))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, mh)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = ai + 16
	m.StepsLeft = b
	return D
}
func Fn3195(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, eJ, eK, eL, eM, eN, x, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, ag, aa, cC, cD, aA, ah, cE, d, aB, e, h, f, e0 int32
	var e1, e2, e3, e4, e5, e6, j, e7, e8, aQ, aR, aS, B, e9, fa, cF int32
	var fb, fc, cG, i, fd, fe, cH, bA, cI, ff, fg, aT, fh, cJ, fi, bB int32
	var cK, fj, cL, fk, fl, aU, fm, cM, aC, aD, fn, cN, fo, fp, fq, fr int32
	var fs, ai, ft, fu, fv, fw, fx, fy, aV, bC, bD, bE, bF, cO, fz, fA int32
	var fB, fC, fD, fE, fF, cP, fG, fH, bG, fI, cQ, fJ, fK, cR, fL, fM int32
	var fN, fO, fP, fQ, fR, aj, fS, fT, fU, cS, cT, fV, bH, fW, c, cU int32
	var ak, fX, aE, aW, fY, al, cV, aX, I, C, D, fZ, f0, aF, am, f1 int32
	var cW, f2, aY, f3, f4, f5, f6, f7, an, f8, f9, ga, gb, gc, gd, ao int32
	var aZ, a0, cX, cY, cZ, ge, gf, gg, gh, gi, gj, gk, bI, gl, gm, a1 int32
	var c0, c1, gn, gp, gq, a2, aG, bJ, gr, c2, c3, gs, gt, J, gu, gv int32
	var c4, ap, bK, a3, bL, gw, c5, c6, c7, c8, gx, c9, da, db, dc, dd int32
	var gy, de, gz, gA, df, dg, dh, di, dj, gB, gC, gD, gE, gF, gG, aq int32
	var gH, gI, gJ, dk, gK, a4, gL, gM, gN, bM, gO, a5, gP, dl, a6, gQ int32
	var bN, gR, gS, gT, gU, gV, ar, gW, gX, gY, gZ, g0, g1, bO, a7, a8 int32
	var a9, dm, dn, g2, g3, g4, g5, g6, g7, g8, bP, g9, ha, bQ, do, hb int32
	var hc, hd, ba, bb, bR, he, dp, dq, hf, hg, K, hh, hi, dr, bc, bd int32
	var bS, hj, ds, dt, du, hk, dv, dw, dx, dy, hl, dz, hm, hn, dA, dB int32
	var dC, dD, ho, hp, hq, hr, hs, ht, as, hu, hv, hw, dE, hx, ab, hy int32
	var dF, dG, at, au, hz, hA, hB, aH, hC, hD, hE, hF, bT, hG, dH, dI int32
	var dJ, dK, hH, dL, dM, dN, E, ac, F, L, bU, N, hI, hJ, hK, dO int32
	var dP, bV, hL, dQ, hM, hN, be, hO, hP, hQ, bW, hR, hS, bX, av, g int32
	var bY, aI, O, hT, hU, dR, bf, ad, hV, dS, hW, hX, P, hY, bg, hZ int32
	var dT, dU, bh, bi, h0, aJ, h1, h2, h3, h4, h5, ae, h6, h7, h8, h9 int32
	var ia, ib, ic, bZ, aK, b0, dV, dW, bj, bk, id, ie, ig, ih, ii, ij int32
	var ik, bl, il, im, dX, bm, bn, in, io, bo, ip, dY, dZ, iq, ir, aL int32
	var is, d0, bp, it, d1, iu, d2, iv, aw, iw, d3, ix, d4, b1, b2, iy int32
	var iz, iA, b3, iB, b4, b5, b6, b7, b8, iC, iD, iE, iF, iG, iH, af int32
	var iI, iJ, iK, d5, iL, d6, d7, d8, G, iM, d9, b9, ea, eb, ax, aM int32
	var ec, A, ca, cb, iN, ed, ee, bq, cc, ef, eg, eh, cd, ce, br, bs int32
	var ei, iO, ay, cf, bt, cg, bu, iP, ch, ci, cj, ck, az, cl, aN, aO int32
	var iQ, iR, iS, bv, iT, aP, bw, ej, iU, ek, bx, el, cm, em, en, eo int32
	var iV, cn, iW, ep, eq, er, iX, iY, H, Q, R, S, T, U, V, W int32
	var X, Y, Z, iZ, co, cp, cq, cr, by, cs, ct, cu, cv, cw, cx, i0 int32
	var es, i1, i2, i3, i4, i5, et, i6, i7, cy, eu, i8, i9, ja, jb, jc int32
	var jd, je, ev, jf, jg, bz, jh, cz, cA, ji, ew, jj, jk, jl, jm, jn int32
	var jo, jp, jq, ex, jr, js, jt, ju, jv, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, jw, jx, cB, jy, jz, jA, k, l, n, o, p, q int32
	var r, s, t, u, v, w, jB, jC, jD, jE, jF, jG, y, jH, jI, jJ int32
	z = 0
	eJ = m.G1
	if eJ == 2 {
		goto n
	}
	ag = l0
	aa = l1
	cC = z
	cD = z
	aA = z
	ah = z
	cE = z
	d = z
	aB = z
	e = z
	h = z
	f = z
o:
	e0 = m.G1
	if e0 == 2 {
		goto p
	}
	j = z
q:
	e7 = m.G1
	if e7 == 0 {
		goto r
	}
	aR = cC
	aS = cD
	B = cE
s:
	e9 = m.G1
	if e9|aS != 0 {
		goto t
	}
	i = aa >> 1
u:
	fd = m.G1
	if fd == 0 {
		goto v
	}
	aT = aa
w:
	fh = m.G1
	if fh == 0 {
		goto x
	}
	aC = aT
	aD = aR
y:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	bH = ag
A:
	fW = m.G1
	if fW == 0 {
		H = bH
		Q = aC
		R = aD
		S = i
		T = aA
		U = ah
		V = d
		W = aB
		X = e
		Y = h
		Z = f
		goto b
	}
	c = bH
	cU = aC
	ak = aD
B:
	fX = m.G1
	if fX == 0 {
		goto C
	}
	aX = cU
	I = aA
	C = ah
	D = aB
D:
	fZ = m.G1
	if fZ == 0 {
		goto E
	}
	aF = aX
	am = ak
F:
	f1 = m.G1
	if am != 0 {
		goto G
	}
	cW = 1
H:
	if cW != 0 {
		goto I
	}
	a5 = aF
J:
	gP = m.G1
	if gP == 0 {
		goto K
	}
	a6 = am
L:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	ab = a5
N:
	hy = m.G1
	if hy == 0 {
		goto O
	}
	at = a6
	au = I
P:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
	aH = i
R:
	hC = m.G1
	if hC == 0 {
		goto S
	}
T:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
	bT = ab
V:
	hG = m.G1
	if hG == 0 {
		H = c
		Q = bT
		R = at
		S = aH
		T = au
		U = C
		V = d
		W = D
		X = e
		Y = h
		Z = f
		goto b
	}
	dH = bT
	dI = at
	dJ = aH
	dK = au
W:
	hH = m.G1
	if hH == 0 {
		goto X
	}
	dM = dH
	dN = dI
	E = C
	ac = D
Y:
	F = dM
	L = dN
	bU = dJ
	N = dK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = m.G1
	if hI == 0 {
		goto aa
	}
	bV = bU
ab:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
	be = bV
ad:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(j == 8) != 0 {
		goto ae
	}
	bW = be
af:
	hR = m.G1
	if hR == 0 {
		goto ag
	}
	bX = F
	av = L
	g = bW
	bY = N
	aI = E
	O = ac
ah:
	hT = m.G1
	if hT == 0 {
		goto ai
	}
	bf = bX
	ad = bY
aj:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(j == 9) != 0 {
		goto ak
	}
	P = h
al:
	hY = m.G1
	if hY != 0 {
		goto am
	}
	bg = base.B2i32(254 < uint32(g))
an:
	hZ = m.G1
	if hZ == 0 {
		goto ao
	}
	bh = bg
	bi = av
ap:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(j == 10) != 0 {
		goto aq
	}
	d6 = d
ar:
	d7 = bh
	d8 = bi
	G = d6
as:
	iM = m.G1
	if iM == 0 {
		goto at
	}
	ea = d7
	eb = d8
	ax = e
	aM = f
au:
	ec = ea
	A = eb
	ca = ad
	cb = aI
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = m.G1
	if iN == 0 {
		goto aw
	}
	az = ec
	cl = A
	aN = ca
	aO = cb
ax:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(j == 11) != 0 {
		goto ay
	}
	bv = cl
az:
	iT = m.G1
	if iT == 0 {
		goto aA
	}
	em = az
	en = bv
	eo = aN
aB:
	iV = m.G1
	if iV == 0 {
		goto aC
	}
aD:
	H = c
	Q = em
	R = en
	S = g
	T = eo
	U = aO
	V = G
	W = O
	X = ax
	Y = P
	Z = aM
b:
	iZ = m.G1
	if iZ == 0 {
		goto aE
	}
	co = H
	cp = Q
	cq = R
	cr = S
	by = T
	cs = U
	ct = V
	cu = W
	cv = X
	cw = Y
	cx = Z
aF:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(j == 12) != 0 {
		goto aG
	}
aH:
	jv = m.G1
	if jv == 0 {
		goto aI
	}
	ey = co
	ez = cp
	eA = cq
	eB = cr
	eC = by
	eD = cs
	eE = ct
	eF = cu
	eG = cv
	eH = cw
	eI = cx
aJ:
	jw = m.G1
	if jw == 0 {
		goto aK
	}
	cB = ey
aL:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(j == 13) != 0 {
		goto aM
	}
aN:
	jA = m.G1
	if jA == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 48
	eN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	eP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(x)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(x)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(x)+28))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+32))
	eW = *(*int32)(unsafe.Add(a, uint32(x)+36))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+40))
	eY = *(*int32)(unsafe.Add(a, uint32(x)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ag = eO
	aa = eZ
	cC = eP
	cD = eQ
	aA = eR
	ah = eS
	cE = eT
	d = eU
	aB = eV
	e = eW
	h = eX
	f = eY
	goto o
a:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = w
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = v
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 48
	m.StepsLeft = b
	return 0
p:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	j = e6
	goto q
r:
	e8 = m.G0
	aQ = e8 - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aa
	aR = aQ
	aS = base.B2i32(aa&1 == 0)
	B = aQ
	goto s
t:
	fa = m.G1
	cF = 0
	if base.B2i32(fa == cF)|base.B2i32(j == cF) != 0 {
		goto aP
	}
	cG = aS
aQ:
	i = cG
	goto u
aP:
	m.StepsLeft = b - 1
	fb = Fn5894(m, aa)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = ag
		l = aa
		n = aR
		o = aS
		p = aA
		q = ah
		r = d
		s = aB
		t = e
		u = h
		v = f
		w = 0
		goto a
	}
	cG = fb
	goto aQ
v:
	fe = m.G0
	cH = 16
	bA = fe - cH
	m.G0 = bA
	cI = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = cI
	ff = *(*int32)(unsafe.Add(a, uint32(cI+8)))
	m.StepsLeft = b - 1
	fg = Fn8581(m, ff)
	a = m.M
	b = m.StepsLeft
	m.G0 = bA + cH
	aT = base.B2i32(fg != 0)
	goto w
x:
	if aT != 0 {
		c = ag
		cU = aT
		ak = aR
		goto B
	}
	cJ = 8
	fi = m.G0
	bB = fi - 16
	m.G0 = bB
	cK = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = cK
	fj = *(*int32)(unsafe.Add(a, uint32(cK+cJ)))
	m.StepsLeft = b - 1
	cL = Fn8598(m, fj)
	a = m.M
	b = m.StepsLeft
	if cL != 0 {
		goto aR
	}
	aU = 0
aS:
	m.G0 = bB + 16
	if aU&1 != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	fm = Fn7938(m, aU)
	a = m.M
	b = m.StepsLeft
	cM = fm
aU:
	aC = cM
	aD = B + cJ
	goto y
aR:
	fk = *(*int32)(unsafe.Add(a, uint32(cL+8)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+32)))
	aU = fl
	goto aS
aT:
	cM = aU<<8 | 14
	goto aU
z:
	cN = 0
	fo = m.G1
	if fo == 2 {
		goto aV
	}
	aV = ag
	bC = aC
	bD = 1
	bE = aD
	bF = 1746
	cO = cN
aW:
	fz = m.G1
	if fz == 2 {
		goto aX
	}
	cP = cN
aY:
	fG = m.G1
	if fG == 0 {
		goto aZ
	}
	bG = cO
a0:
	fI = m.G1
	cQ = 0
	if base.B2i32(fI == cQ)|base.B2i32(cP == cQ) != 0 {
		goto a1
	}
	cR = aV
a2:
	fL = m.G1
	if fL == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cT = 1
	fV = m.G1
	if fV == cT {
		k = ag
		l = aC
		n = aD
		o = i
		p = aA
		q = ah
		r = d
		s = aB
		t = e
		u = h
		v = f
		w = cT
		goto a
	}
	bH = cS
	goto A
aV:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 24
	fs = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(ai)))
	fu = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	aV = ft
	bC = fu
	bD = fv
	bE = fw
	bF = fx
	cO = fy
	goto aW
a4:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = bG
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 24
	cS = 0
	goto f
aX:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cP = fF
	goto aY
aZ:
	m.StepsLeft = b - 1
	fH = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	bG = fH
	goto a0
a1:
	m.StepsLeft = b - 1
	fJ = Fn3836(m, aV, bC, bD, bE, bF, bG)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		goto a4
	}
	cR = fJ
	goto a2
a3:
	cS = cR
	goto f
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = aE & 8192
	if aW != 0 {
		goto a5
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	al = fY
a6:
	if i < 0 {
		H = c
		Q = aW
		R = ak
		S = i
		T = aE
		U = ah
		V = d
		W = al
		X = e
		Y = h
		Z = f
		goto b
	}
	cV = base.B2i32(al < i)
	if al < i {
		H = c
		Q = aW
		R = ak
		S = i
		T = aE
		U = cV
		V = d
		W = al
		X = e
		Y = h
		Z = f
		goto b
	}
	aX = aW
	I = aE
	C = cV
	D = al
	goto D
a5:
	al = int32(uint32(aE)>>15) & 127
	goto a6
E:
	switch i {
	case 0:
	case 1:
		dH = aX
		dI = ak
		dJ = i
		dK = I
		goto W
	default:
		bX = aX
		av = ak
		g = i
		bY = I
		aI = C
		O = D
		goto ah
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[76]))
	aF = f0
	am = 0
	goto F
G:
	cW = f1
	goto H
I:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(j == 2) != 0 {
		goto a7
	}
	a4 = aF
a8:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(j == 3) != 0 {
		goto a9
	}
	bM = a4
ba:
	gO = m.G1
	if gO == 0 {
		H = c
		Q = bM
		R = am
		S = i
		T = I
		U = C
		V = d
		W = D
		X = e
		Y = h
		Z = f
		goto b
	}
	a5 = bM
	goto J
a7:
	aY = 0
	f3 = m.G1
	if f3 == 2 {
		goto bb
	}
	ao = aF
	aZ = 8199
	a0 = 24
	cX = aY
	cY = aY
	cZ = aY
bc:
	ge = m.G1
	if ge == 2 {
		goto bd
	}
	bI = aY
be:
	gl = m.G1
	if gl == 0 {
		goto bf
	}
	a2 = cX
	aG = cY
	bJ = cZ
bg:
	gr = m.G1
	c2 = 0
	if base.B2i32(gr == c2)|base.B2i32(bI == c2) != 0 {
		goto bh
	}
	J = a0
bi:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto bj
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if J&3 != 0 {
		bK = ao
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if ap&31 != 26 {
		bK = ap
		goto c
	}
	if ap&127002 == 53274 {
		bK = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap & -131078
	c6 = ap
	c7 = c4
	c8 = aG
bk:
	gx = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	c9 = c6
	da = c7
	db = c8
	dc = base.B2i32(gx&64 == 0)
bl:
	if dc != 0 {
		goto bm
	}
	dd = 1
bn:
	if dd != 0 {
		goto bo
	}
bp:
	gA = m.G1
	if gA == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gK = m.G1
	if gK == 1 {
		k = c
		l = aF
		n = am
		o = i
		p = I
		q = C
		r = d
		s = D
		t = e
		u = h
		v = f
		w = 2
		goto a
	}
	a4 = dk
	goto a8
bb:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(an)))
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(an)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(an)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(an)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = f8
	aZ = gd
	a0 = f9
	cX = ga
	cY = gb
	cZ = gc
	goto bc
h:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = dj
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = bJ
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 24
	dk = 0
	goto g
bd:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bI = gk
	goto be
bf:
	gm = m.G0
	a1 = gm - 16
	m.G0 = a1
	c0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = c0
	c1 = 12
	gn = *(*int32)(unsafe.Add(a, uint32(c0+28)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+c1)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+328)))
	a2 = a1
	aG = gq
	bJ = a1 + c1
	goto bg
bh:
	c3 = 1
	m.StepsLeft = b - 1
	gs = Fn4453(m, aG, ao, aZ, c3, a0, bJ)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == c3 {
		df = ao
		dg = aZ
		dh = a0
		di = aG
		dj = 0
		goto h
	}
	J = gs
	goto bi
bj:
	c9 = ao
	da = aZ
	db = aG
	dc = ao
	goto bl
c:
	a3 = int32(uint32(c4-12) >> 2)
	bL = 127
	gw = base.B2i32(uint32(a3) < uint32(bL))
	if uint32(a3) < uint32(bL) {
		goto br
	}
	c5 = bL
bs:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = c5<<19 | 1610612736
	c6 = bK
	c7 = a3
	c8 = gw
	goto bk
br:
	c5 = a3
	goto bs
bm:
	dd = gu
	goto bn
bo:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(bI == 1) != 0 {
		goto bt
	}
bu:
	goto bp
bt:
	m.StepsLeft = b - 1
	Fn4454(m, J)
	a = m.M
	b = m.StepsLeft
	de = 1
	gz = m.G1
	if gz == de {
		df = c9
		dg = da
		dh = J
		di = db
		dj = de
		goto h
	}
	goto bu
bq:
	m.G0 = a2 + 16
	dk = J
	goto g
a9:
	m.StepsLeft = b - 1
	gM = Fn8770(m, a4)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		k = c
		l = a4
		n = am
		o = i
		p = I
		q = C
		r = d
		s = D
		t = e
		u = h
		v = f
		w = 3
		goto a
	}
	bM = gM
	goto ba
K:
	dl = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dl
	a6 = dl
	goto L
M:
	bN = 0
	gR = m.G1
	if gR == 2 {
		goto bv
	}
	bO = a6
	a7 = a5
	a8 = 7
	a9 = 24
	dm = bN
	dn = bN
bw:
	g2 = m.G1
	if g2 == 2 {
		goto bx
	}
	bP = bN
by:
	g9 = m.G1
	if g9 == 0 {
		goto bz
	}
	ba = bO
	bb = dm
	bR = dn
bA:
	he = m.G1
	dp = 0
	if base.B2i32(he == dp)|base.B2i32(bP == dp) != 0 {
		goto bB
	}
	K = ba
bC:
	hh = m.G1
	hi = m.G1
	if hi != 0 {
		goto bD
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if K&3 != 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc&31 != 26 {
		goto d
	}
	if bc&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bc & -131078
	dt = bc
	du = dr
bE:
	hk = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	dv = dt
	dw = du
	dx = base.B2i32(hk&64 == 0)
bF:
	if dx != 0 {
		goto bG
	}
	dy = 1
bH:
	if dy != 0 {
		goto bI
	}
bJ:
	hn = m.G1
	if hn == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hx = m.G1
	if hx == 1 {
		k = c
		l = a5
		n = a6
		o = i
		p = I
		q = C
		r = d
		s = D
		t = e
		u = h
		v = f
		w = 4
		goto a
	}
	ab = dE
	goto N
bv:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 24
	gV = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	gX = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bO = gW
	a7 = g1
	a8 = gX
	a9 = gY
	dm = gZ
	dn = g0
	goto bw
j:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = dD
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dA
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bR
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 24
	dE = 0
	goto i
bx:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	bP = g8
	goto by
bz:
	ha = m.G0
	bQ = ha - 16
	m.G0 = bQ
	do = 12
	hb = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb+do)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc+328)))
	ba = hd
	bb = bQ
	bR = bQ + do
	goto bA
bB:
	dq = 1
	m.StepsLeft = b - 1
	hf = Fn4453(m, ba, a7, a8, dq, a9, bR)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == dq {
		dA = ba
		dB = a8
		dC = a9
		dD = 0
		goto j
	}
	K = hf
	goto bC
bD:
	dv = a8
	dw = a9
	dx = a7
	goto bF
d:
	bd = int32(uint32(dr-12) >> 2)
	bS = 127
	hj = base.B2i32(uint32(bd) < uint32(bS))
	if uint32(bd) < uint32(bS) {
		goto bL
	}
	ds = bS
bM:
	*(*int32)(unsafe.Add(a, uint32(K+8))) = ds<<19 | 1610612736
	dt = hj
	du = bd
	goto bE
bL:
	ds = bd
	goto bM
bG:
	dy = hh
	goto bH
bI:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(bP == 1) != 0 {
		goto bN
	}
bO:
	goto bJ
bN:
	m.StepsLeft = b - 1
	Fn4454(m, K)
	a = m.M
	b = m.StepsLeft
	dz = 1
	hm = m.G1
	if hm == dz {
		dA = K
		dB = dv
		dC = dw
		dD = dz
		goto j
	}
	goto bO
bK:
	m.G0 = bb + 16
	dE = K
	goto i
O:
	dF = ab + 20
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = ab + 12
	*(*int64)(unsafe.Add(a, uint32(dG))) = 0
	at = dF
	au = dG
	goto P
Q:
	m.StepsLeft = b - 1
	hA = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		k = c
		l = ab
		n = at
		o = i
		p = au
		q = C
		r = d
		s = D
		t = e
		u = h
		v = f
		w = 5
		goto a
	}
	aH = hA
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = aH
	goto T
U:
	m.StepsLeft = b - 1
	hE = Fn8770(m, ab)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		k = c
		l = ab
		n = at
		o = aH
		p = au
		q = C
		r = d
		s = D
		t = e
		u = h
		v = f
		w = 6
		goto a
	}
	bT = hE
	goto V
X:
	dL = 0
	dM = dL
	dN = dL
	E = c + 12
	ac = c + 20
	goto Y
aa:
	if N&8192 == 0 {
		goto bP
	}
	if uint32(int32(uint32(N)>>15)&127) <= uint32(F) {
		H = c
		Q = F
		R = L
		S = E
		T = N
		U = E
		V = d
		W = ac
		X = e
		Y = h
		Z = f
		goto b
	}
	dO = E
bQ:
	dP = *(*int32)(unsafe.Add(a, uint32(L+dO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = dP
	bV = dP
	goto ab
bP:
	hJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if hJ <= F {
		H = c
		Q = F
		R = L
		S = bU
		T = N
		U = E
		V = d
		W = ac
		X = e
		Y = h
		Z = f
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ac)))
	dO = hK
	goto bQ
ac:
	dQ = 1
	m.StepsLeft = b - 1
	hM = Fn3058(m, dQ, B)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == dQ {
		k = c
		l = F
		n = L
		o = bV
		p = N
		q = E
		r = d
		s = ac
		t = e
		u = h
		v = f
		w = 7
		goto a
	}
	be = hM
	goto ad
ae:
	m.StepsLeft = b - 1
	hP = Fn8770(m, be)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		k = c
		l = F
		n = L
		o = be
		p = N
		q = E
		r = d
		s = ac
		t = e
		u = h
		v = f
		w = 8
		goto a
	}
	bW = hP
	goto af
ag:
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	F = F + 1
	L = L + 4
	bU = bW
	N = hS
	goto Z
ai:
	if bX != 0 {
		goto bR
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dR = hU
bS:
	bf = dR
	ad = g + 1
	goto aj
bR:
	dR = int32(uint32(bY)>>15) & 127
	goto bS
ak:
	dS = 0
	m.StepsLeft = b - 1
	hW = Fn3082(m, c, dS, dS, bf)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		k = c
		l = bf
		n = av
		o = g
		p = ad
		q = aI
		r = d
		s = O
		t = e
		u = h
		v = f
		w = 9
		goto a
	}
	P = hW
	goto al
am:
	bg = bf
	goto an
ao:
	if bg == 0 {
		goto bT
	}
	if 1073741823 <= uint32(g) {
		co = c
		cp = bg
		cq = av
		cr = g
		by = ad
		cs = aI
		ct = d
		cu = O
		cv = e
		cw = P
		cx = f
		goto aF
	}
	bh = B + 12
	bi = ad << 2
	goto ap
bT:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	dT = (ad<<2 + 15) & -16
	dU = av - dT
	m.G0 = dU
	d7 = dT
	d8 = av
	G = dU
	goto as
aq:
	aJ = 0
	h1 = m.G1
	if h1 == 2 {
		goto bU
	}
	bZ = bh
	aK = bi
	b0 = 1
	dV = aJ
	dW = aJ
	bj = aJ
	bk = aJ
bV:
	id = m.G1
	if id == 2 {
		goto bW
	}
	bl = aJ
bX:
	il = m.G1
	if il == 0 {
		goto bY
	}
	bm = dV
	bn = dW
bZ:
	in = m.G1
	if in == 0 {
		goto b0
	}
	bo = bZ
b1:
	ip = m.G1
	dY = 0
	if base.B2i32(ip == dY)|base.B2i32(bl == dY) != 0 {
		goto b2
	}
b3:
	ir = m.G1
	if ir == 0 {
		goto b4
	}
	aL = bo
b5:
	is = m.G1
	if is == 0 {
		goto b6
	}
	bp = bm
b7:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(bl == 1) != 0 {
		goto b8
	}
	aw = bp
b9:
	iw = m.G1
	if iw == 0 {
		goto ca
	}
	b1 = bj
	b2 = bk
cb:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(bl == 2) != 0 {
		goto cc
	}
	b3 = aL
cd:
	iB = m.G1
	if iB == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iL = m.G1
	if iL == 1 {
		k = c
		l = bh
		n = bi
		o = g
		p = ad
		q = aI
		r = d
		s = O
		t = e
		u = P
		v = f
		w = 10
		goto a
	}
	d6 = d5
	goto ar
bU:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 28
	h5 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ia = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bZ = h6
	aK = ic
	b0 = h7
	dV = h8
	dW = h9
	bj = ia
	bk = ib
	goto bV
e:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = b8
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b4
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = b7
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 28
	d5 = 0
	goto k
bW:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	bl = ik
	goto bX
bY:
	im = m.G0
	dX = im - 16
	m.G0 = dX
	bm = base.B2i32(0 <= aK)
	bn = dX
	goto bZ
b0:
	if bm != 0 {
		aL = bZ
		goto b5
	}
	io = *(*int32)(unsafe.Add(a, _consts[11]))
	bo = io
	goto b1
b2:
	dZ = 0
	m.StepsLeft = b - 1
	Fn3986(m, bo, 16965297, dZ)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		b4 = bo
		b5 = bm
		b6 = bj
		b7 = bk
		b8 = dZ
		goto e
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	d0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = d0
	bp = d0
	goto b7
b8:
	d1 = 0
	m.StepsLeft = b - 1
	iu = Fn4452(m, bp, d1, 32794, 1610612736, d1, 16)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	iv = m.G1
	if iv == d2 {
		b4 = aL
		b5 = bp
		b6 = bj
		b7 = bk
		b8 = d2
		goto e
	}
	aw = iu
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	d3 = aw + 12
	ix = 0
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(ix)
	d4 = aw + 4
	*(*int64)(unsafe.Add(a, uint32(d4))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = aw
	b1 = d3
	b2 = d4
	goto cb
cc:
	m.StepsLeft = b - 1
	iz = Fn4585(m, aK)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		b4 = aL
		b5 = aw
		b6 = b1
		b7 = b2
		b8 = 2
		goto e
	}
	b3 = iz
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(b0)
	m.G0 = bn + 16
	d5 = b3
	goto k
at:
	d9 = G + 4
	b9 = g << 2
	if b9 != 0 {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	ea = b9
	eb = 1
	ax = d9
	aM = G + 16
	goto au
cf:
	base.MemoryFill(m, d9, int32(0), b9)
	goto cg
aw:
	if g <= A {
		goto ch
	}
	ed = A << 2
	ee = *(*int32)(unsafe.Add(a, uint32(G+ed)))
	bq = (g - A) & 3
	if bq == 0 {
		goto ci
	}
	cc = ed + ax
	ef = ee
	eg = bq
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 1
	cd = ef + eh
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	ce = eg - eh
	if ce != 0 {
		cc = cc + 4
		ef = cd
		eg = ce
		goto cj
	}
	br = A + bq
	bs = cd
	ei = ce
ck:
	iO = base.B2i32(4294967292 < uint32(A-g))
	if 4294967292 < uint32(A-g) {
		ch = g
		ci = iO
		cj = bs
		ck = ei
		goto l
	}
	ay = aM + br<<2
	cf = 0
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = bs + cf
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + cg
	*(*int32)(unsafe.Add(a, uint32(ay-cg))) = bt + 3
	*(*int32)(unsafe.Add(a, uint32(ay-8))) = bt + 2
	*(*int32)(unsafe.Add(a, uint32(ay-12))) = bt + 1
	bu = cf + cg
	iP = base.B2i32(g-br != bu)
	if g-br != bu {
		ay = ay + 16
		cf = bu
		goto cl
	}
	ch = g
	ci = iP
	cj = bs
	ck = bu
l:
	az = ch
	cl = ci
	aN = cj
	aO = ck
	goto ax
ch:
	ch = A
	ci = A
	cj = ca
	ck = cb
	goto l
ci:
	br = A
	bs = ee
	ei = bq
	goto ck
ay:
	m.StepsLeft = b - 1
	iR = Fn3225(m, P, g, ax)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		k = c
		l = az
		n = cl
		o = g
		p = aN
		q = aO
		r = G
		s = O
		t = ax
		u = P
		v = aM
		w = 11
		goto a
	}
	bv = iR
	goto az
aA:
	if bv == 0 {
		ey = c
		ez = az
		eA = bv
		eB = g
		eC = aN
		eD = aO
		eE = G
		eF = O
		eG = ax
		eH = P
		eI = aM
		goto aJ
	}
	aP = G + az<<2
	bw = az + 1
	ej = aN
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 1 {
		em = aP
		en = bw
		eo = ej
		goto aB
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aP)))
	ek = 1
	bx = iU + ek
	*(*int32)(unsafe.Add(a, uint32(aP))) = bx
	el = aP - 4
	cm = bw - ek
	if O+cm == g+bx {
		aP = el
		bw = cm
		ej = bx
		goto cm
	}
	ec = el
	A = cm
	ca = bx
	cb = aO
	goto av
aC:
	cn = B + 12
	iW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if iW == 0 {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cn)))
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = eq
	if ep == eq {
		goto m
	}
	er = ep + 4
	iX = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(er))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, iX)
	a = m.M
	b = m.StepsLeft
m:
	iY = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(P+4))) = iY
	goto aD
aE:
	m.G0 = B + 16
	m.StepsLeft = b
	return H
aG:
	es = 0
	i1 = m.G1
	if i1 == 2 {
		goto cn
	}
	cy = by
	eu = es
co:
	i8 = m.G1
	if i8 == 2 {
		goto cp
	}
	ev = es
cq:
	jf = m.G1
	if jf == 0 {
		goto cr
	}
	cz = cy
	cA = eu
cs:
	ji = m.G1
	ew = 0
	if base.B2i32(ji == ew)|base.B2i32(ev == ew) != 0 {
		goto ct
	}
cu:
	jk = m.G1
	if jk == 0 {
		goto cv
	}
cw:
	ju = m.G1
	if ju == 1 {
		k = co
		l = cp
		n = cq
		o = cr
		p = by
		q = cs
		r = ct
		s = cu
		t = cv
		u = cw
		v = cx
		w = 12
		goto a
	}
	goto aH
cn:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 8
	i5 = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(et)))
	i7 = *(*int32)(unsafe.Add(a, uint32(et)+4))
	cy = i6
	eu = i7
	goto co
cx:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cz
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = cA
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	goto cw
cp:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	ev = je
	goto cq
cr:
	jg = m.G0
	bz = jg - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz))) = cy
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 4
	jh = *(*int32)(unsafe.Add(a, _consts[11]))
	cz = jh
	cA = bz
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn3986(m, cz, 16958485, cA)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto cx
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	jx = *(*int32)(unsafe.Add(a, _consts[79]))
	cB = jx
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3986(m, cB, 16899567, 0)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		k = cB
		l = ez
		n = eA
		o = eB
		p = eC
		q = eD
		r = eE
		s = eF
		t = eG
		u = eH
		v = eI
		w = 13
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, df, dg, dh, di, dj, f, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, U, V, I, d, bD, aO, aP, bE, aQ, bF, j, bG int32
	var k, dx, dy, dz, dA, dB, dC, dD, l, dE, dF, bH, bI, dG, bJ, ah int32
	var aR, c, aS, D, dH, bK, bL, bM, bN, r, bO, bP, n, o, E, dI int32
	var aT, dJ, bQ, ai, h, dK, aj, dL, ak, dM, bR, dN, dO, W, dP, aU int32
	var dQ, dR, dS, dT, dU, dV, aV, dW, dX, dY, al, aW, aX, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, bS, d7, d8, bT, d9, ea, eb, ec, ed, ee, ef int32
	var aY, eg, eh, ei, bU, bV, ej, am, ek, bW, aZ, el, em, X, bX, en int32
	var eo, ep, eq, er, es, et, eu, an, ev, ew, ex, ey, ez, eA, eB, eC int32
	var bY, bZ, eD, eE, b0, eF, eG, eH, eI, eJ, eK, b1, eL, eM, eN, eO int32
	var eP, b2, eQ, b3, ao, eR, eS, eT, b4, ap, F, eU, b5, b6, b7, a0 int32
	var b8, a1, a2, eV, b9, ca, cb, cc, aq, ar, as, cd, at, eW, au, p int32
	var eX, eY, ce, cf, cg, ch, J, G, ci, H, Y, cj, eZ, a3, e0, a4 int32
	var a5, K, e1, av, e2, e3, e4, aw, e5, ck, ax, e6, e7, e8, e9, fa int32
	var fb, a6, fc, fd, fe, ay, a7, a8, ff, fg, fh, fi, fj, fk, fl, fm int32
	var cl, fn, fo, cm, fp, fq, fr, fs, ft, fu, fv, a9, fw, fx, fy, cn int32
	var fz, az, fA, co, cp, fB, Z, aa, fC, cq, cr, cs, ba, ct, cu, cv int32
	var bb, L, q, s, aA, aB, fD, ab, fE, bc, fF, cw, aC, aD, bd, fG int32
	var fH, fI, fJ, fK, fL, ac, fM, fN, fO, fP, fQ, N, cx, aE, be, cy int32
	var fR, fS, fT, fU, fV, fW, fX, aF, fY, fZ, cz, aG, aH, f0, cA, cB int32
	var aI, ad, f1, bf, f2, cC, aJ, f3, cD, cE, f4, f5, bg, f6, cF, bh int32
	var cG, cH, bi, bj, bk, f7, f8, cI, f9, bl, ga, gb, gc, gd, ge, gf int32
	var cJ, gg, gh, aK, bm, gi, gj, gk, gl, gm, gn, gp, bn, gq, cK, gr int32
	var gs, bo, gt, cL, gu, gv, cM, cN, gw, gx, gy, gz, gA, gB, cO, gC int32
	var gD, gE, gF, gG, bp, bq, br, bs, bt, gH, gI, gJ, gK, gL, gM, ae int32
	var gN, gO, gP, gQ, gR, af, i, gS, ag, cP, bu, cQ, bv, O, cR, cS int32
	var cT, aL, cU, bw, bx, cV, cW, by, cX, cY, cZ, c0, P, Q, R, S int32
	var T, gT, c1, c2, c3, c4, c5, c6, bz, c7, c8, gU, gV, gW, gX, gY int32
	var gZ, c9, g0, g1, aM, bA, g2, g3, g4, g5, g6, g7, g8, bB, g9, da int32
	var ha, hb, bC, hc, db, hd, he, dc, dd, hf, hg, hh, hi, hj, hk, de int32
	var hl, hm, hn, ho, hp, t, u, v, w, x, y, z, A, B, C, hq int32
	var hr, hs, ht, hu, hv, g, hw, hx, hy int32
	var aN int64
	e = 0
	df = m.G1
	if df == 2 {
		goto n
	}
	U = l0
	V = l1
	I = l2
	d = l3
	bD = e
	aO = e
	aP = e
	bE = e
	aQ = e
	bF = e
	j = e
	bG = e
	k = e
o:
	dx = m.G1
	if dx == 2 {
		goto p
	}
	l = e
q:
	dE = m.G1
	if dE == 0 {
		goto r
	}
	ah = U
	aR = bD
	c = bE
	aS = bF
	D = bG
s:
	dH = m.G1
	if dH == 0 {
		goto t
	}
	bK = ah
	bL = aP
	bM = aQ
	bN = aS
u:
	r = bK
	bO = aR
	bP = aO
	n = bL
	o = bM
	E = bN
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto w
	}
	ai = bO
	h = bP
x:
	dK = m.G1
	if dK == 0 {
		goto y
	}
	aj = ai
z:
	dL = m.G1
	if dL == 0 {
		goto A
	}
	ak = aj
B:
	dM = m.G1
	bR = 0
	if base.B2i32(dM == bR)|base.B2i32(l == bR) != 0 {
		goto C
	}
	W = ak
D:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	aU = W
F:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
	am = aU
H:
	ek = m.G1
	if am != 0 {
		goto I
	}
	bW = 1
J:
	if bW == 0 {
		ap = am
		F = o
		goto e
	}
	aZ = am
f:
	el = m.G1
	em = m.G1
	if em != 0 {
		goto K
	}
	X = base.B2i32(o != 2)
L:
	if X != 0 {
		goto M
	}
	bX = 1
N:
	if bX != 0 {
		goto O
	}
	ao = o
P:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	b4 = X
R:
	ap = b4
	F = ao
e:
	eU = m.G1
	if eU == 0 {
		goto S
	}
	b8 = r
	a1 = n
	a2 = E
T:
	eV = m.G1
	if eV == 0 {
		goto U
	}
	ca = b8
	cb = ap
V:
	cc = ca
	aq = cb
	ar = h
	as = a1
	cd = F
	at = a2
W:
	eW = m.G1
	if eW == 0 {
		goto X
	}
	au = cc
	p = cd
Y:
	eX = m.G1
	if eX == 0 {
		goto Z
	}
	cf = au
	cg = as
	ch = at
aa:
	J = cf
	G = aq
	ci = ar
	H = cg
	Y = ch
	cj = k
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = m.G1
	if eZ == 0 {
		goto ac
	}
	a5 = ci
	K = cj
ad:
	e1 = m.G1
	if e1 == 0 {
		goto ae
	}
	av = a5
af:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(l == 4) != 0 {
		goto ag
	}
	aw = av
ah:
	e5 = m.G1
	if e5 == 0 {
		goto ai
	}
	ax = aw
aj:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
	az = ax
al:
	fA = m.G1
	if fA == 0 {
		goto am
	}
	cp = az
an:
	fB = m.G1
	if fB == 0 {
		goto ao
	}
ap:
	Z = G
	aa = cp
c:
	fC = m.G1
	if fC == 0 {
		goto aq
	}
	ct = J
	cu = H
	cv = Y
ar:
	bb = ct
	L = Z
	q = aa
	s = cu
	aA = cv
	aB = K
g:
	fD = m.G1
	if fD != 0 {
		goto as
	}
	ab = base.B2i32(c == 0)
at:
	fE = m.G1
	if fE == 0 {
		goto au
	}
	aD = ab
	bd = d
av:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(l == 6) != 0 {
		goto aw
	}
ax:
	gR = m.G1
	if gR == 0 {
		goto ay
	}
	af = aD
	i = bd
h:
	gS = m.G1
	if gS == 0 {
		goto az
	}
	cX = af
	cY = q
	cZ = s
	c0 = c
aA:
	P = cX
	Q = i
	R = cY
	S = cZ
	T = c0
b:
	gT = m.G1
	if gT == 0 {
		goto aB
	}
	c1 = P
	c2 = Q
	c3 = L
	c4 = R
	c5 = S
	c6 = T
	bz = p
	c7 = aA
	c8 = aB
aC:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(l == 7) != 0 {
		goto aD
	}
aE:
	hp = m.G1
	if hp == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 52
	dj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	do = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+40))
	du = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = dk
	V = dw
	I = dm
	d = dn
	bD = do
	aO = dp
	aP = dq
	bE = dr
	aQ = ds
	bF = dt
	j = dl
	bG = du
	k = dv
	goto o
a:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = C
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = B
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 52
	m.StepsLeft = b
	return 0
p:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	l = dD
	goto q
r:
	dF = m.G0
	bH = dF - 16
	m.G0 = bH
	bI = 0
	dG = base.B2i32(U == 2)
	if U == 2 {
		goto aG
	}
	bJ = U
aH:
	ah = base.B2i32(j <= 0)
	aR = bI
	c = bJ
	aS = dG
	D = bH
	goto s
aG:
	bJ = bI
	goto aH
t:
	if ah != 0 {
		cc = ah
		aq = aR
		ar = aO
		as = aP
		cd = aQ
		at = aS
		goto W
	}
	bK = V
	bL = d
	bM = 2
	bN = j
	goto u
w:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if aT&1 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	dJ = Fn7938(m, aT)
	a = m.M
	b = m.StepsLeft
	bQ = dJ
aJ:
	ai = base.B2i32(c == 0)
	h = bQ
	goto x
aI:
	bQ = aT<<8 | 14
	goto aJ
y:
	if ai != 0 {
		aZ = ai
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	aj = base.B2i32(d == 0)
	goto z
A:
	if aj != 0 {
		aU = aj
		goto F
	}
	ak = D + 12
	goto B
C:
	m.StepsLeft = b - 1
	dN = Fn4760(m, c, ak, n)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		t = r
		u = d
		v = ak
		w = h
		x = n
		y = c
		z = o
		A = E
		B = k
		C = 0
		goto a
	}
	W = dN
	goto D
E:
	if W != 0 {
		ap = W
		F = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 10
	aZ = W
	goto f
G:
	dR = m.G1
	if dR == 2 {
		goto aK
	}
	al = c
	aW = h
	aX = 0
aL:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto aM
	}
	bS = 0
aN:
	if base.B2i32(dZ == 0)|base.B2i32(bS == 0) != 0 {
		goto aO
	}
	bT = al
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bV = 1
	ej = m.G1
	if ej == bV {
		t = r
		u = d
		v = aU
		w = h
		x = n
		y = c
		z = o
		A = E
		B = k
		C = bV
		goto a
	}
	am = bU
	goto H
aK:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aV)))
	dX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	al = dW
	aW = dX
	aX = dY
	goto aL
aR:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = al
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	bU = 0
	goto i
aM:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bS = d6
	goto aN
aO:
	m.StepsLeft = b - 1
	d7 = Fn4752(m, al, aW, aX)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aR
	}
	bT = d7
	goto aP
aQ:
	bU = bT
	goto i
I:
	bW = ek
	goto J
K:
	X = aZ
	goto L
M:
	bX = el
	goto N
O:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(l == 2) != 0 {
		goto aS
	}
	b3 = o
aT:
	ao = b3
	goto P
aS:
	eo = m.G1
	if eo == 2 {
		goto aU
	}
	an = 1
aV:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto aW
	}
	bY = 0
aX:
	if base.B2i32(ev == 0)|base.B2i32(bY == 0) != 0 {
		goto aY
	}
	b0 = an
aZ:
	eF = m.G1
	if eF == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eQ = m.G1
	if eQ == 1 {
		t = r
		u = d
		v = X
		w = h
		x = n
		y = c
		z = o
		A = E
		B = k
		C = 2
		goto a
	}
	b3 = b2
	goto aT
aU:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	an = eu
	goto aV
a1:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bZ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + b1
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = an
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + b1
	b2 = 0
	goto j
aW:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bY = eC
	goto aX
aY:
	bZ = 0
	m.StepsLeft = b - 1
	eD = Fn3056(m, bZ, an)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto a1
	}
	b0 = eD
	goto aZ
a0:
	b2 = b0
	goto j
Q:
	m.StepsLeft = b - 1
	eS = Fn3070(m, ao, h)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		t = r
		u = d
		v = X
		w = h
		x = n
		y = c
		z = ao
		A = E
		B = k
		C = 3
		goto a
	}
	b4 = eS
	goto R
S:
	b5 = 4
	b6 = r + b5
	b7 = n + b5
	a0 = E - 1
	if a0 != 0 {
		r = b6
		bO = ap
		bP = h
		n = b7
		o = F
		E = a0
		goto v
	}
	b8 = b6
	a1 = b7
	a2 = a0
	goto T
U:
	b9 = base.B2i32(F != 2)
	if F != 2 {
		c1 = b9
		c2 = d
		c3 = j
		c4 = h
		c5 = a1
		c6 = c
		bz = F
		c7 = a2
		c8 = k
		goto aC
	}
	ca = b9
	cb = j
	goto V
X:
	au = base.B2i32(c == 0)
	p = I ^ I>>31
	goto Y
Z:
	if au != 0 {
		bb = au
		L = aq
		q = ar
		s = as
		aA = at
		aB = k
		goto g
	}
	eY = base.B2i32(p <= 0)
	if p <= 0 {
		bb = eY
		L = aq
		q = ar
		s = as
		aA = at
		aB = k
		goto g
	}
	ce = j << 2
	cf = ce + V
	cg = d + ce
	ch = p
	goto aa
ac:
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a3&1 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	e0 = Fn7938(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = e0
a3:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a4
	a5 = a4
	K = base.B2i32(d == 0)
	goto ad
a2:
	a4 = a3<<8 | 14
	goto a3
ae:
	if K != 0 {
		ax = a5
		goto aj
	}
	av = D + 12
	goto af
ag:
	m.StepsLeft = b - 1
	e3 = Fn4760(m, c, av, H)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		t = J
		u = d
		v = G
		w = av
		x = H
		y = c
		z = p
		A = Y
		B = K
		C = 4
		goto a
	}
	aw = e3
	goto ah
ai:
	ck = base.B2i32(aw == 0)
	if aw == 0 {
		cp = ck
		goto an
	}
	Z = G + 1
	aa = ck
	goto c
ak:
	e7 = m.G1
	if e7 == 2 {
		goto a4
	}
	ay = c
	a7 = ax
	a8 = 0
a5:
	ff = m.G1
	fg = m.G1
	if fg == 2 {
		goto a6
	}
	cl = 0
a7:
	if base.B2i32(ff == 0)|base.B2i32(cl == 0) != 0 {
		goto a8
	}
	cm = ay
a9:
	fp = m.G1
	if fp == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fz = m.G1
	if fz == 1 {
		t = J
		u = d
		v = G
		w = ax
		x = H
		y = c
		z = p
		A = Y
		B = K
		C = 5
		goto a
	}
	az = cn
	goto al
a4:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(a6)))
	fd = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ay = fc
	a7 = fd
	a8 = fe
	goto a5
bb:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ay
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 12
	cn = 0
	goto k
a6:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cl = fm
	goto a7
a8:
	m.StepsLeft = b - 1
	fn = Fn4752(m, ay, a7, a8)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bb
	}
	cm = fn
	goto a9
ba:
	cn = cm
	goto k
am:
	co = base.B2i32(az == 0)
	if az == 0 {
		Z = G
		aa = co
		goto c
	}
	Z = G + 1
	aa = co
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(H))) = 10
	goto ap
aq:
	cq = 4
	cr = J + cq
	cs = H + cq
	ba = Y - 1
	if ba != 0 {
		J = cr
		G = Z
		ci = aa
		H = cs
		Y = ba
		cj = K
		goto ab
	}
	ct = cr
	cu = cs
	cv = ba
	goto ar
as:
	ab = bb
	goto at
au:
	if ab != 0 {
		af = ab
		i = d
		goto h
	}
	if I < 0 {
		af = ab
		i = d
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&32768 == 0 {
		goto bc
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cw = fF
bd:
	if d != 0 {
		goto be
	}
	aC = L
bf:
	if uint32(cw) <= uint32(aC) {
		P = bc
		Q = aC
		R = q
		S = s
		T = c
		goto b
	}
	aD = I + j
	bd = aC
	goto av
bc:
	cw = int32(uint32(bc)>>16) & 15
	goto bd
be:
	aC = 0
	goto bf
aw:
	fH = m.G1
	if fH == 2 {
		goto bg
	}
	N = c
	cx = e
	aE = aD
	be = V
	cy = e
bh:
	fR = m.G1
	if fR == 2 {
		goto bi
	}
	aF = e
bj:
	fY = m.G1
	if fY == 0 {
		goto bk
	}
	aG = cx
	aH = cy
bl:
	f0 = m.G1
	if aG != 0 {
		goto bm
	}
	cA = 1
bn:
	if cA != 0 {
		goto bo
	}
	bi = aG
	bj = aE
	bk = be
bp:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aF == 1) != 0 {
		goto bq
	}
	bl = N
br:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aF == 2) != 0 {
		goto bs
	}
bt:
	gG = m.G1
	if gG == 0 {
		goto bu
	}
bv:
	gQ = m.G1
	if gQ == 1 {
		t = aD
		u = bd
		v = L
		w = q
		x = s
		y = c
		z = p
		A = aA
		B = aB
		C = 6
		goto a
	}
	goto ax
bg:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 20
	fL = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	fN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	N = fM
	cx = fN
	aE = fQ
	be = fP
	cy = fO
	goto bh
d:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = bt
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bp
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aH
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 20
	goto bv
bi:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aF = fX
	goto bj
bk:
	fZ = m.G0
	cz = fZ - 16
	m.G0 = cz
	aG = base.B2i32(aE <= 0)
	aH = cz
	goto bl
bm:
	cA = f0
	goto bn
bo:
	cB = aG
	aI = aE
	ad = be
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if f1 == 0 {
		goto bx
	}
	aJ = cB
by:
	f3 = m.G1
	cD = 0
	if base.B2i32(f3 == cD)|base.B2i32(aF == cD) != 0 {
		goto bz
	}
	bg = aJ
bA:
	f6 = m.G1
	if f6 == 0 {
		goto bB
	}
	cG = aI
	cH = ad
bC:
	bi = bg
	bj = cG
	bk = cH
	goto bp
bx:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bf&1 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	f2 = Fn7938(m, bf)
	a = m.M
	b = m.StepsLeft
	cC = f2
bE:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cC
	aJ = aH + 12
	goto by
bD:
	cC = bf<<8 | 14
	goto bE
bz:
	cE = 0
	m.StepsLeft = b - 1
	f4 = Fn4760(m, N, aJ, cE)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		bp = N
		bq = aJ
		br = aI
		bs = ad
		bt = cE
		goto d
	}
	bg = f4
	goto bA
bB:
	cF = ad + 4
	bh = aI - 1
	if bh != 0 {
		cB = bg
		aI = bh
		ad = cF
		goto bw
	}
	cG = bh
	cH = cF
	goto bC
bq:
	m.StepsLeft = b - 1
	f8 = Fn4778(m, N)
	a = m.M
	b = m.StepsLeft
	cI = 1
	f9 = m.G1
	if f9 == cI {
		bp = N
		bq = bi
		br = bj
		bs = bk
		bt = cI
		goto d
	}
	bl = f8
	goto br
bs:
	gb = m.G1
	if gb == 2 {
		goto bF
	}
	aK = 16836957
	bm = bl
bG:
	gi = m.G1
	if gi == 2 {
		goto bH
	}
	bn = 0
bI:
	gq = m.G1
	cK = 0
	if base.B2i32(gq == cK)|base.B2i32(bn == cK) != 0 {
		goto bJ
	}
	bo = aK
bK:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(bn == 1) != 0 {
		goto bL
	}
bM:
	gv = m.G1
	if gv == 0 {
		goto bN
	}
bO:
	gF = m.G1
	if gF == 1 {
		bp = bl
		bq = bi
		br = bj
		bs = bk
		bt = 2
		goto d
	}
	goto bt
bF:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gh = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aK = gg
	bm = gh
	goto bG
l:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = cN
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cM
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bm
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	goto bO
bH:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	bn = gp
	goto bI
bJ:
	m.StepsLeft = b - 1
	gr = Fn3469(m, aK, bm)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		cM = aK
		cN = 0
		goto l
	}
	bo = gr
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4115(m, bo)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gu = m.G1
	if gu == cL {
		cM = bo
		cN = cL
		goto l
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if c != 0 {
		P = af
		Q = i
		R = q
		S = s
		T = c
		goto b
	}
	if i == 0 {
		P = af
		Q = i
		R = q
		S = s
		T = c
		goto b
	}
	ag = p + j
	if ag <= 0 {
		P = ag
		Q = i
		R = q
		S = s
		T = c
		goto b
	}
	cP = 7
	bu = ag & cP
	cQ = 0
	if uint32(cP) <= uint32(ag-1) {
		goto bP
	}
	cU = q
	bw = cQ
bQ:
	bx = i + bw<<2
	cV = bu
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 10
	cW = bx + 4
	by = cV - 1
	if by != 0 {
		bx = cW
		cV = by
		goto bR
	}
	cX = cW
	cY = cU
	cZ = bw
	c0 = by
	goto aA
bP:
	bv = ag & 2147483640
	O = i
	cR = cQ
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 42949672970
	*(*int64)(unsafe.Add(a, uint32(O))) = aN
	*(*int64)(unsafe.Add(a, uint32(O+24))) = aN
	*(*int64)(unsafe.Add(a, uint32(O+16))) = aN
	cS = 8
	*(*int64)(unsafe.Add(a, uint32(O+cS))) = aN
	cT = O + 32
	aL = cR + cS
	if aL != bv {
		O = cT
		cR = aL
		goto bS
	}
	if bu == 0 {
		P = cT
		Q = i
		R = bv
		S = aL
		T = bu
		goto b
	}
	cU = bv
	bw = aL
	goto bQ
aB:
	m.G0 = D + 16
	m.StepsLeft = b
	return L
aD:
	gV = m.G1
	if gV == 2 {
		goto bT
	}
	aM = 16859095
	bA = bz
bU:
	g2 = m.G1
	if g2 == 2 {
		goto bV
	}
	bB = 0
bW:
	g9 = m.G1
	da = 0
	if base.B2i32(g9 == da)|base.B2i32(bB == da) != 0 {
		goto bX
	}
	bC = aM
bY:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bB == 1) != 0 {
		goto bZ
	}
b0:
	he = m.G1
	if he == 0 {
		goto b1
	}
b2:
	ho = m.G1
	if ho == 1 {
		t = c1
		u = c2
		v = c3
		w = c4
		x = c5
		y = c6
		z = bz
		A = c7
		B = c8
		C = 7
		goto a
	}
	goto aE
bT:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	g1 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aM = g0
	bA = g1
	goto bU
m:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = dd
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dc
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = bA
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 8
	goto b2
bV:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	bB = g8
	goto bW
bX:
	m.StepsLeft = b - 1
	ha = Fn3469(m, aM, bA)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		dc = aM
		dd = 0
		goto m
	}
	bC = ha
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4115(m, bC)
	a = m.M
	b = m.StepsLeft
	db = 1
	hd = m.G1
	if hd == db {
		dc = bC
		dd = db
		goto m
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d7, d8, d9, ea, eb, s, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, e, O, H, aj, q, P, b6, b7, D, E, t, en, eo, ep int32
	var eq, er, es, et, f, eu, ev, b8, d, ak, ew, ex, b9, ey, ez, ca int32
	var u, eA, I, eB, cb, eC, cc, eD, a0, eE, eF, eG, eH, eI, cd, eJ int32
	var eK, al, ce, eL, eM, eN, eO, eP, eQ, eR, cf, eS, eT, a1, eU, cg int32
	var eV, eW, ch, eX, eY, eZ, e0, e1, e2, e3, ci, e4, e5, e6, cj, ck int32
	var e7, a2, e8, J, e9, cl, cm, cn, am, a3, fa, fb, fc, fd, fe, ff int32
	var fg, fh, an, fi, fj, fk, fl, fm, fn, fo, fp, co, cp, fq, fr, cq int32
	var fs, ft, fu, fv, fw, fx, cr, fy, fz, fA, fB, fC, cs, fD, a4, fE int32
	var fF, ct, a5, cu, fG, fH, cv, a6, cw, cx, fI, ao, Q, Z, fJ, cy int32
	var cz, a7, ap, fK, a8, fL, fM, fN, fO, fP, a9, fQ, fR, fS, y, ba int32
	var cA, fT, fU, fV, fW, fX, fY, fZ, cB, f0, f1, cC, R, f2, cD, cE int32
	var f3, f4, z, f5, f6, f7, bb, cF, bc, cG, cH, cI, cJ, cK, S, cL int32
	var cM, cN, cO, f8, f9, ga, gb, gc, gd, bd, ge, gf, gg, cP, gh, v int32
	var gi, gj, gk, gl, cQ, be, bf, gm, bg, cR, bh, cS, gn, aq, gp, bi int32
	var gq, gr, cT, gs, bj, gt, cU, gu, bk, K, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, T, c3, gv, c4, c5, c6, F, U, A, L, c7, bl, gw, aa int32
	var gx, gy, c8, c9, da, gz, ar, ab, gA, db, gB, gC, as, bm, bn, bo int32
	var bp, bq, br, gD, at, gE, gF, gG, gH, gI, V, gJ, gK, gL, gM, gN int32
	var gO, bs, au, bt, ac, bu, dc, gP, gQ, gR, gS, gT, gU, gV, bv, gW int32
	var gX, N, bw, av, bx, ad, gY, dd, by, gZ, de, df, g0, g1, bz, g2 int32
	var dg, bA, bB, g3, g4, dh, g5, di, g6, dj, dk, dl, dm, g7, g8, g9 int32
	var ha, hb, hc, W, hd, he, hf, dn, hg, do, bC, bD, aw, bE, X, w int32
	var B, C, hh, bF, hi, dp, hj, bG, bH, c, hk, hl, hm, dq, ax, ay int32
	var ae, hn, ho, dr, hp, hq, az, aA, hr, hs, ht, ds, hu, aB, aC, aD int32
	var aE, hv, dt, bI, hw, hx, hy, du, hz, bJ, hA, aF, aG, aH, aI, aJ int32
	var hB, hC, hD, bK, hE, dv, bL, aK, bM, af, hF, hG, dw, hH, aL, aM int32
	var hI, dx, hJ, dy, bN, aN, aO, aP, hK, hL, ag, dz, hM, ah, hN, hO int32
	var hP, hQ, hR, bO, hS, hT, hU, r, dA, dB, hV, hW, hX, hY, hZ, h0 int32
	var h1, aQ, h2, h3, dC, bP, h4, dD, aR, aS, Y, dE, h5, h6, dF, dG int32
	var bQ, h7, dH, h8, h9, dI, ia, ib, ic, id, aT, dJ, aU, aV, ie, bR int32
	var dK, ig, dL, ih, ii, ij, bS, ik, il, im, in, io, ip, bT, iq, ir int32
	var is, dM, it, dN, dO, iu, bU, aW, ai, iv, bV, bW, iw, ix, bX, iy int32
	var dP, iz, dQ, dR, dS, dT, bY, dU, dV, dW, dX, iA, dY, aX, bZ, b0 int32
	var b1, b2, b3, b4, iB, iC, aY, iD, iE, iF, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, iG, iH, b5, iI, iJ, iK, g, h, i, j, k, l, n, o int32
	var p, iL, iM, iN, iO, iP, iQ, x, iR, iS, iT int32
	var aZ, iU, iV, iW, iX int64
	G = 0
	d7 = m.G1
	if d7 == 2 {
		goto n
	}
	e = l0
	O = l1
	H = l2
	aj = l3
	q = l4
	P = G
	b6 = G
	b7 = G
	D = G
	E = G
	t = G
o:
	en = m.G1
	if en == 2 {
		goto p
	}
	f = G
q:
	eu = m.G1
	if eu == 0 {
		goto r
	}
	d = b6
	ak = b7
s:
	ew = m.G1
	if ew|ak != 0 {
		goto t
	}
	u = O >> 1
u:
	eA = m.G1
	if eA == 0 {
		goto v
	}
	I = ak
w:
	eB = m.G1
	if I != 0 {
		goto x
	}
	cb = 1
y:
	if cb != 0 {
		goto z
	}
	dY = e
	aX = u
	bZ = q
	b0 = P
	b1 = I
	b2 = D
	b3 = E
	b4 = t
A:
	iB = m.G1
	if iB == 0 {
		goto B
	}
	aY = dY
C:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 13) != 0 {
		goto D
	}
E:
	iF = m.G1
	if iF == 0 {
		goto F
	}
	dZ = aY
	d0 = aX
	d1 = bZ
	d2 = b0
	d3 = b1
	d4 = b2
	d5 = b3
	d6 = b4
G:
	iG = m.G1
	if iG == 0 {
		goto H
	}
	b5 = dZ
I:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(f == 14) != 0 {
		goto J
	}
K:
	iK = m.G1
	if iK == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 44
	eb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(s)+36))
	el = *(*int32)(unsafe.Add(a, uint32(s)+40))
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = ec
	O = em
	H = ed
	aj = ee
	q = ef
	P = eh
	b6 = eg
	b7 = ei
	D = ej
	E = ek
	t = el
	goto o
a:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = p
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 44
	m.StepsLeft = b
	return 0
p:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	f = et
	goto q
r:
	ev = m.G0
	b8 = ev - 48
	m.G0 = b8
	d = b8
	ak = base.B2i32(O&1 == 0)
	goto s
t:
	ex = m.G1
	b9 = 0
	if base.B2i32(ex == b9)|base.B2i32(f == b9) != 0 {
		goto M
	}
	ca = O
N:
	u = ca
	goto u
M:
	m.StepsLeft = b - 1
	ey = Fn5894(m, O)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		g = e
		h = O
		i = q
		j = P
		k = ak
		l = D
		n = E
		o = t
		p = 0
		goto a
	}
	ca = ey
	goto N
v:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	I = base.B2i32(u < 0)
	goto w
x:
	cb = eB
	goto y
z:
	eC = m.G1
	if u != 0 {
		goto O
	}
	cc = 1
P:
	if cc != 0 {
		goto Q
	}
	J = P
R:
	e9 = m.G1
	if e9 == 0 {
		goto S
	}
	am = u
	a3 = I
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 2) != 0 {
		goto U
	}
	a4 = am
V:
	fE = m.G1
	if fE == 0 {
		goto W
	}
	ao = a4
	Q = a3
	Z = E
X:
	fJ = m.G1
	if fJ|Q == 0 {
		goto Y
	}
	a7 = ao
	ap = D
Z:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 3) != 0 {
		goto aa
	}
	v = a7
ab:
	gi = m.G1
	if gi == 0 {
		goto ac
	}
ad:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 4) != 0 {
		goto ae
	}
af:
	gl = m.G1
	if gl == 0 {
		goto ag
	}
	cW = q
	cX = Q
	cY = ap
	cZ = Z
ah:
	c0 = v
	c1 = cW
	c2 = cX
	T = cY
	c3 = cZ
ai:
	gv = m.G1
	if gv == 0 {
		goto aj
	}
	c5 = c0
	c6 = c1
	F = c3
	U = t
ak:
	A = c5
	L = c6
	c7 = J
	bl = c2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto am
	}
	ar = c7
	ab = bl
an:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 5) != 0 {
		goto ao
	}
ap:
	gC = m.G1
	if gC == 0 {
		goto aq
	}
	as = A
	bm = L
	bn = ar
	bo = ab
	bp = T
	bq = F
	br = U
ar:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(f == 6) != 0 {
		goto as
	}
	do = e
at:
	bC = do
	bD = as
	aw = bm
	bE = bn
	X = bo
	w = bp
	B = bq
	C = br
c:
	hh = m.G1
	if hh == 0 {
		goto au
	}
	bG = bC
	bH = bD
	c = bE
av:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 7) != 0 {
		goto aw
	}
ax:
	hm = m.G1
	if hm == 0 {
		goto ay
	}
	ax = bG
	ay = bH
	ae = aw
az:
	hn = m.G1
	if hn == 0 {
		goto aA
	}
	az = ax
	aA = ay
aB:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(f == 8) != 0 {
		goto aC
	}
aD:
	ht = m.G1
	if ht == 0 {
		goto aE
	}
	aF = az
	aG = aA
	aH = ae
	aI = X
	aJ = w
aF:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(f == 9) != 0 {
		goto aG
	}
	bK = aF
aH:
	hE = m.G1
	if hE == 0 {
		dy = bK
		bN = aG
		aN = aH
		aO = aI
		aP = aJ
		goto aI
	}
	dv = bK
	bL = aG
	aK = aH
	bM = aI
	af = aJ
aJ:
	hF = m.G1
	if hF == 0 {
		goto aK
	}
	aL = dv
	aM = bL
aL:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 10) != 0 {
		goto aM
	}
aN:
	dy = aL
	bN = aM
	aN = aK
	aO = bM
	aP = af
aI:
	hK = m.G1
	hL = m.G1
	if hL != 0 {
		goto aO
	}
	ag = base.B2i32(aj == 0)
aP:
	if ag != 0 {
		goto aQ
	}
	dz = 1
aR:
	if dz != 0 {
		goto aS
	}
	dO = ag
aT:
	iu = m.G1
	if iu == 0 {
		goto aU
	}
	aW = dO
	ai = bN
aV:
	iv = m.G1
	if iv == 0 {
		goto aW
	}
	bW = aW
aX:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(f == 12) != 0 {
		goto aY
	}
aZ:
	bX = bW
d:
	iy = m.G1
	if iy == 0 {
		goto a0
	}
	dQ = bX
a1:
	dR = dQ
	dS = ai
	dT = aN
	bY = c
	dU = aO
	dV = aP
	dW = B
	dX = C
a2:
	iA = m.G1
	if iA == 0 {
		goto a3
	}
	dY = dR
	aX = dS
	bZ = dT
	b0 = bY
	b1 = dU
	b2 = dV
	b3 = dW
	b4 = dX
	goto A
O:
	cc = eC
	goto P
Q:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 1) != 0 {
		goto a4
	}
	a2 = P
a5:
	e8 = m.G1
	if e8 == 0 {
		dR = e
		dS = u
		dT = q
		bY = a2
		dU = I
		dV = D
		dW = E
		dX = t
		goto a2
	}
	J = a2
	goto R
a4:
	a0 = 0
	eE = m.G1
	if eE == 2 {
		goto a6
	}
	al = a0
	ce = a0
a7:
	eL = m.G1
	if eL == 2 {
		goto a8
	}
	cf = a0
a9:
	eS = m.G1
	if eS == 0 {
		goto ba
	}
	a1 = ce
bb:
	eU = m.G1
	cg = 0
	if base.B2i32(eU == cg)|base.B2i32(cf == cg) != 0 {
		goto bc
	}
	ch = al
bd:
	eX = m.G1
	if eX == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = 1
	e7 = m.G1
	if e7 == ck {
		g = e
		h = u
		i = q
		j = P
		k = I
		l = D
		n = E
		o = t
		p = ck
		goto a
	}
	a2 = cj
	goto a5
a6:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	eK = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	al = eJ
	ce = eK
	goto a7
bf:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = al
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = a1
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	cj = 0
	goto e
a8:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cf = eR
	goto a9
ba:
	eT = *(*int32)(unsafe.Add(a, _consts[76]))
	a1 = eT
	goto bb
bc:
	m.StepsLeft = b - 1
	eV = Fn3056(m, a1, al)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bf
	}
	ch = eV
	goto bd
be:
	cj = ch
	goto e
S:
	if H != 0 {
		goto bg
	}
	cl = 536870911
bh:
	if uint32(cl) < uint32(u) {
		dZ = e
		d0 = u
		d1 = q
		d2 = J
		d3 = I
		d4 = D
		d5 = E
		d6 = t
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	cm = u << 2
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cm
	cn = base.B2i32(H != 0)
	am = cm << (uint(cn) % 32)
	a3 = cn
	goto T
bg:
	cl = 268435455
	goto bh
U:
	fb = m.G1
	if fb == 2 {
		goto bi
	}
	an = am
bj:
	fi = m.G1
	fj = m.G1
	if fj == 2 {
		goto bk
	}
	co = 0
bl:
	if base.B2i32(fi == 0)|base.B2i32(co == 0) != 0 {
		goto bm
	}
	cq = an
bn:
	fs = m.G1
	if fs == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fD = m.G1
	if fD == 1 {
		g = e
		h = am
		i = q
		j = J
		k = a3
		l = D
		n = E
		o = t
		p = 2
		goto a
	}
	a4 = cs
	goto V
bi:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	an = fh
	goto bj
bp:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = cp
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + cr
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = an
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cr
	cs = 0
	goto f
bk:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	co = fp
	goto bl
bm:
	cp = 0
	m.StepsLeft = b - 1
	fq = Fn3056(m, cp, an)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bp
	}
	cq = fq
	goto bn
bo:
	cs = cq
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a4
	if H == 0 {
		goto bq
	}
	a6 = 1913
br:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a6
	cw = 1
	cx = aj & cw
	fI = cx | H<<(uint(cw)%32)&2
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(fI)
	ao = a6
	Q = base.B2i32(q == 0)
	Z = cx
	goto X
bq:
	fF = m.G0
	ct = 16
	a5 = fF - ct
	m.G0 = a5
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cu
	fG = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	m.StepsLeft = b - 1
	fH = Fn8581(m, fG)
	a = m.M
	b = m.StepsLeft
	m.G0 = a5 + ct
	if fH != 0 {
		goto bs
	}
	cv = 1913
bt:
	a6 = cv
	goto br
bs:
	cv = 1914
	goto bt
Y:
	cy = d + 16
	cz = base.B2i32(ao != 1914)
	if ao != 1914 {
		c0 = cz
		c1 = q
		c2 = Q
		T = cy
		c3 = Z
		goto ai
	}
	a7 = cz
	ap = cy
	goto Z
aa:
	a8 = 0
	fL = m.G1
	if fL == 2 {
		goto bu
	}
	y = 8
	ba = a8
	cA = a8
bv:
	fT = m.G1
	if fT == 2 {
		goto bw
	}
	cB = a8
bx:
	f0 = m.G1
	if f0 == 0 {
		goto by
	}
	R = cA
bz:
	f2 = m.G1
	cD = 0
	if base.B2i32(f2 == cD)|base.B2i32(cB == cD) != 0 {
		goto bA
	}
	z = ba
bB:
	f5 = m.G1
	if f5 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gh = m.G1
	if gh == 1 {
		g = e
		h = a7
		i = q
		j = J
		k = Q
		l = ap
		n = Z
		o = t
		p = 3
		goto a
	}
	v = cP
	goto ab
bu:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 12
	fP = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	fR = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	y = fQ
	ba = fS
	cA = fR
	goto bv
bD:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cE
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = y
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = R
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	cP = 0
	goto g
bw:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cB = fZ
	goto bx
by:
	f1 = m.G0
	cC = f1 - 16
	m.G0 = cC
	R = cC
	goto bz
bA:
	cE = 0
	m.StepsLeft = b - 1
	f3 = Fn3056(m, cE, y)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bD
	}
	z = f3
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = z
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if f6&32 != 0 {
		goto bE
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(z+20)))
	bb = f7
bF:
	if y == 0 {
		goto h
	}
	cF = y & 7
	if cF == 0 {
		goto bG
	}
	bc = bb
	cG = cF
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 2
	cH = bc + 4
	cI = cG - 1
	if cI != 0 {
		bc = cH
		cG = cI
		goto bH
	}
	cJ = cH
	cK = y & -8
bI:
	if uint32(y) < 8 {
		goto h
	}
	S = cJ
	cL = cK
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 8589934594
	*(*int64)(unsafe.Add(a, uint32(S))) = aZ
	*(*int64)(unsafe.Add(a, uint32(S+24))) = aZ
	*(*int64)(unsafe.Add(a, uint32(S+16))) = aZ
	cM = 8
	*(*int64)(unsafe.Add(a, uint32(S+cM))) = aZ
	cN = cL - cM
	if cN != 0 {
		S = S + 32
		cL = cN
		goto bJ
	}
h:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if cO&8192 != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(z+12))) = y
bL:
	m.G0 = R + 16
	cP = z
	goto g
bE:
	bb = z + 12
	goto bF
bG:
	cJ = bb
	cK = y
	goto bI
bK:
	*(*int32)(unsafe.Add(a, uint32(z))) = cO&-4161537 | y<<15
	goto bL
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3088(m, v, 2)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		g = e
		h = v
		i = q
		j = J
		k = Q
		l = ap
		n = Z
		o = t
		p = 4
		goto a
	}
	goto af
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	be = cQ & 2048
	if be != 0 {
		goto bM
	}
	bf = 0
	gm = m.G0
	bg = gm - 16
	m.G0 = bg
	cR = *(*int32)(unsafe.Add(a, _consts[80]))
	if cR == bf {
		goto bN
	}
	aq = cR
bO:
	if aq != 0 {
		goto bP
	}
bQ:
	bi = aq
i:
	m.StepsLeft = b - 1
	gq = Fn4441(m, bi)
	a = m.M
	b = m.StepsLeft
	cT = gq
bR:
	m.StepsLeft = b - 1
	Fn4536(m, cT, v)
	a = m.M
	b = m.StepsLeft
	m.G0 = bg + 16
	gs = *(*int32)(unsafe.Add(a, uint32(v)))
	bj = gs
bS:
	gt = base.B2i32(bj&8192 == 0)
	if bj&8192 == 0 {
		goto bT
	}
	bk = gt
	K = v + 12
bU:
	iU = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = iX
	cV = base.B2i32(q == 0)
	if q == 0 {
		as = v
		bm = cV
		bn = J
		bo = bk
		bp = K
		bq = be
		br = t
		goto ar
	}
	cW = cV
	cX = bk
	cY = K
	cZ = be
	goto ah
bM:
	bj = cQ
	goto bS
bV:
	gr = *(*int32)(unsafe.Add(a, uint32(aq+328)))
	cT = gr
	goto bR
bN:
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = bh
	if bh == 0 {
		bi = bf
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	if cS == 0 {
		bi = bf
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cS+12)))
	aq = gn
	goto bO
bP:
	gp = *(*int32)(unsafe.Add(a, _consts[81]))
	if gp == 0 {
		goto bV
	}
	goto bQ
bT:
	cU = v + 20
	gu = *(*int32)(unsafe.Add(a, uint32(cU)))
	bk = cU
	K = gu
	goto bU
aj:
	c4 = 0
	c5 = c4
	c6 = c4
	F = e + 12
	U = e + 20
	goto ak
am:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa&8192 == 0 {
		goto bW
	}
	c8 = base.B2i32(uint32(int32(uint32(aa)>>15)&127) <= uint32(A))
	if uint32(int32(uint32(aa)>>15)&127) <= uint32(A) {
		bC = e
		bD = A
		aw = L
		bE = c8
		X = F
		w = T
		B = F
		C = U
		goto c
	}
	c9 = c8
	da = F
bX:
	gz = *(*int32)(unsafe.Add(a, uint32(L+da)))
	ar = c9
	ab = gz
	goto an
bW:
	gx = *(*int32)(unsafe.Add(a, uint32(F)))
	if gx <= A {
		bC = e
		bD = A
		aw = L
		bE = aa
		X = bl
		w = T
		B = F
		C = U
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(U)))
	c9 = aa
	da = gy
	goto bX
ao:
	db = 1
	m.StepsLeft = b - 1
	Fn3642(m, ab, T, db)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == db {
		g = e
		h = A
		i = L
		j = ar
		k = ab
		l = T
		n = F
		o = U
		p = 5
		goto a
	}
	goto ap
aq:
	A = A + 1
	L = L + 4
	c7 = ar
	bl = ab
	goto al
as:
	at = 0
	gE = m.G1
	if gE == 2 {
		goto bY
	}
	bs = e
	au = 3169
	bt = at
	ac = 1915
	bu = as
	dc = at
bZ:
	gP = m.G1
	if gP == 2 {
		goto b0
	}
	bv = at
b1:
	gW = m.G1
	if gW == 0 {
		goto b2
	}
	av = bs
	bx = bt
	ad = dc
b3:
	gY = m.G1
	if av != 0 {
		goto b4
	}
	dd = 1
b5:
	by = 0
	gZ = m.G1
	if base.B2i32(gZ == by)|base.B2i32(bv == by) != 0 {
		goto b6
	}
	de = by
b7:
	if de != 0 {
		goto b8
	}
	bz = bx
b9:
	g2 = m.G1
	if g2 == 0 {
		goto ca
	}
	bA = av
	bB = au
cb:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(bv == 1) != 0 {
		goto cc
	}
	di = ac
cd:
	g6 = m.G1
	if g6 == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hg = m.G1
	if hg == 1 {
		g = e
		h = as
		i = bm
		j = bn
		k = bo
		l = bp
		n = bq
		o = br
		p = 6
		goto a
	}
	do = dn
	goto at
bY:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 24
	gI = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(V)))
	gK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(V)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(V)+20))
	bs = gJ
	au = gK
	bt = gL
	ac = gM
	bu = gN
	dc = gO
	goto bZ
k:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = dm
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dj
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = ad
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 24
	dn = 0
	goto j
b0:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	bv = gV
	goto b1
b2:
	gX = m.G0
	N = gX - 32
	m.G0 = N
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bs
	av = base.B2i32(ac == bw)
	bx = bw
	ad = N
	goto b3
b4:
	dd = gY
	goto b5
b6:
	de = dd
	goto b7
b8:
	df = 0
	m.StepsLeft = b - 1
	g0 = Fn6406(m, ac, bu, df, -1)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		dj = av
		dk = au
		dl = bx
		dm = df
		goto k
	}
	bz = g0
	goto b9
ca:
	dg = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = dg
	bA = ad + 8
	bB = dg
	goto cb
cc:
	m.StepsLeft = b - 1
	g4 = Fn8777(m, 4736, bA, bz, bB)
	a = m.M
	b = m.StepsLeft
	dh = 1
	g5 = m.G1
	if g5 == dh {
		dj = bA
		dk = bB
		dl = bz
		dm = dh
		goto k
	}
	di = g4
	goto cd
ce:
	m.G0 = ad + 32
	dn = di
	goto j
au:
	bF = w + 28
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dp = hi | 4
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dp)
	hj = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = dp
	bH = bF
	c = hj
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3644(m, w)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		g = bG
		h = bH
		i = aw
		j = c
		k = X
		l = w
		n = B
		o = C
		p = 7
		goto a
	}
	goto ax
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = base.B2i32(H == 0)
	ay = dq & 8192
	ae = dq
	goto az
aA:
	if ax != 0 {
		dv = ax
		bL = ay
		aK = ae
		bM = X
		af = w
		goto aJ
	}
	if ay != 0 {
		goto cf
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dr = ho
cg:
	hp = base.I32_div_s(dr, int32(2))
	hq = *(*int32)(unsafe.Add(a, uint32(w+24)))
	az = hp
	aA = hq
	goto aB
cf:
	dr = int32(uint32(ae)>>15) & 127
	goto cg
aC:
	m.StepsLeft = b - 1
	Fn3108(m, c, az, 2, aA, w)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		g = az
		h = aA
		i = ae
		j = c
		k = X
		l = w
		n = B
		o = C
		p = 8
		goto a
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if ds&8192 != 0 {
		goto ch
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aB = hu
ci:
	aC = 1
	aD = aB + 4
	aE = ds
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE&8192 != 0 {
		goto ck
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dt = hv
cl:
	if aC < dt {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if du&8192 != 0 {
		goto cn
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bJ = hz
co:
	hA = base.I32_div_s(bJ, int32(2))
	aF = hA
	aG = bJ
	aH = aD
	aI = aE
	aJ = aB
	goto aF
ch:
	aB = c + 12
	goto ci
ck:
	dt = int32(uint32(aE)>>15) & 127
	goto cl
cm:
	bI = 2
	hw = base.I32_div_s(aC, bI)
	hx = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aB+hw<<(uint(bI)%32)))) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = aC + bI
	aD = aD + 8
	aE = hy
	goto cj
cn:
	bJ = int32(uint32(du)>>15) & 127
	goto co
aG:
	m.StepsLeft = b - 1
	hC = Fn3090(m, c, aF)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		g = aF
		h = aG
		i = aH
		j = c
		k = aI
		l = aJ
		n = B
		o = C
		p = 9
		goto a
	}
	bK = hC
	goto aH
aK:
	if bL != 0 {
		goto cp
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dw = hG
cq:
	hH = *(*int32)(unsafe.Add(a, uint32(af+24)))
	aL = hH
	aM = dw
	goto aL
cp:
	dw = int32(uint32(aK)>>15) & 127
	goto cq
aM:
	dx = 1
	m.StepsLeft = b - 1
	Fn3108(m, c, aM, dx, aL, af)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == dx {
		g = aL
		h = aM
		i = aK
		j = c
		k = bM
		l = af
		n = B
		o = C
		p = 10
		goto a
	}
	goto aN
aO:
	ag = dy
	goto aP
aQ:
	dz = hK
	goto aR
aS:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 11) != 0 {
		goto cr
	}
	dN = ag
cs:
	dO = dN
	goto aT
cr:
	ah = 0
	hN = m.G1
	if hN == 2 {
		goto ct
	}
	r = c
	dA = ah
	dB = ah
cu:
	hV = m.G1
	if hV == 2 {
		goto cv
	}
	aQ = ah
cw:
	h2 = m.G1
	if h2 == 0 {
		goto cx
	}
	aR = ah
	aS = dA
	Y = dB
	dE = ah
cy:
	h5 = m.G1
	h6 = m.G1
	if h6 != 0 {
		goto cz
	}
	if dE != 0 {
		goto l
	}
	if aR&2048|r&3 != 0 {
		goto l
	}
	dF = base.B2i32(aR&16415 != 16389)
cA:
	if dF != 0 {
		goto cB
	}
	dG = 1
cC:
	bQ = 0
	h7 = m.G1
	if base.B2i32(h7 == bQ)|base.B2i32(aQ == bQ) != 0 {
		goto cD
	}
	dH = bQ
cE:
	if dH != 0 {
		goto cF
	}
cG:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(aQ == 1) != 0 {
		goto cH
	}
cI:
	ib = m.G1
	if ib == 0 {
		goto cJ
	}
l:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(aQ == 2) != 0 {
		goto cK
	}
cL:
	ij = m.G1
	if ij == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	it = m.G1
	if it == 1 {
		g = ag
		h = bN
		i = aN
		j = c
		k = aO
		l = aP
		n = B
		o = C
		p = 11
		goto a
	}
	dN = dM
	goto cs
ct:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 12
	hR = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(bO)))
	hT = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	r = hS
	dA = hT
	dB = hU
	goto cu
b:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = bS
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = r
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = Y
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	dM = 0
	goto m
cv:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	aQ = h1
	goto cw
cx:
	h3 = m.G0
	dC = h3 - 16
	m.G0 = dC
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if bP&8192 != 0 {
		goto cN
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	dD = h4
cO:
	aR = bP
	aS = dD
	Y = dC
	dE = base.B2i32(r == 0)
	goto cy
cN:
	dD = int32(uint32(bP)>>15) & 127
	goto cO
cz:
	dF = aR
	goto cA
cB:
	dG = h5
	goto cC
cD:
	dH = dG
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn7557(m, r)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		bS = 0
		goto b
	}
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn3051(m, r)
	a = m.M
	b = m.StepsLeft
	dI = 1
	ia = m.G1
	if ia == dI {
		bS = dI
		goto b
	}
	goto cI
cJ:
	if 2 <= aS {
		goto cP
	}
cQ:
	m.G0 = Y + 16
	dM = r
	goto m
cP:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = r
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ic&32 != 0 {
		goto cR
	}
	id = *(*int32)(unsafe.Add(a, uint32(r+20)))
	aT = id
cS:
	dJ = aS<<2 + aT
	if uint32(aT) < uint32(dJ-4) {
		goto cT
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = Y + 12
	goto cQ
cR:
	aT = r + 12
	goto cS
cT:
	aU = aT
	aV = dJ - 8
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aU)))
	bR = 4
	dK = aV + bR
	ig = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ig
	*(*int32)(unsafe.Add(a, uint32(dK))) = ie
	dL = aU + bR
	if uint32(dL) < uint32(aV) {
		aU = dL
		aV = aV - bR
		goto cV
	}
	goto cU
cK:
	m.StepsLeft = b - 1
	Fn4096(m, r)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		bS = 2
		goto b
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bU = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bU
	aW = base.B2i32(bU == 0)
	ai = bU
	goto aV
aW:
	if aW != 0 {
		bX = aW
		goto d
	}
	bV = ai & 3
	if bV != 0 {
		bX = bV
		goto d
	}
	bW = bV
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4460(m, c, ai)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		g = bW
		h = ai
		i = aN
		j = c
		k = aO
		l = aP
		n = B
		o = C
		p = 12
		goto a
	}
	goto aZ
a0:
	dP = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dP
	iz = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = iz
	goto a1
a3:
	m.G0 = d + 48
	m.StepsLeft = b
	return bY
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	iC = *(*int32)(unsafe.Add(a, _consts[11]))
	aY = iC
	goto C
D:
	m.StepsLeft = b - 1
	Fn3986(m, aY, 16967372, d)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		g = aY
		h = aX
		i = bZ
		j = b0
		k = b1
		l = b2
		n = b3
		o = b4
		p = 13
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	iH = *(*int32)(unsafe.Add(a, _consts[11]))
	b5 = iH
	goto I
J:
	m.StepsLeft = b - 1
	Fn3986(m, b5, 16864319, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = b5
		h = d0
		i = d1
		j = d2
		k = d3
		l = d4
		n = d5
		o = d6
		p = 14
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cM, cN, cO, cP, cQ, q, cR, cS, cT, cU, cV, cW, d, g, l int32
	var bv, bw, h, cX, cY, cZ, c0, c1, c2, c3, r, c4, c5, bx, ac, i int32
	var c6, c7, ad, c8, by, c9, da, db, dc, dd, bz, de, df, n, aN, dg int32
	var dh, di, dj, dk, dl, dm, bA, dn, bB, z, do, ae, dp, bC, dq, dr int32
	var ds, dt, du, j, dv, dw, dx, dy, dz, dA, dB, dC, af, aO, ag, aP int32
	var aQ, bD, aR, bE, dD, dE, dF, dG, dH, dI, dJ, s, dK, dL, bF, o int32
	var A, dM, bG, dN, dO, dP, dQ, dR, bH, dS, dT, aS, ah, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, bI, aT, d2, d3, ai, d4, bJ, d5, bK, d6, d7 int32
	var d8, d9, ea, eb, bL, ec, ed, ee, bM, ef, aU, eg, eh, aV, bN, t int32
	var aj, bO, B, u, p, ei, C, ej, ek, bP, el, e, ak, D, em, aW int32
	var aX, bQ, bR, v, aY, en, aZ, eo, ep, eq, er, es, bS, et, eu, bT int32
	var bU, ev, ew, ex, ey, ez, eA, eB, bV, eC, eD, bW, eE, al, am, eF int32
	var eG, bX, an, eH, bY, eI, eJ, bZ, a0, eK, eL, eM, eN, eO, eP, eQ int32
	var b0, eR, eS, eT, b1, b2, eU, f, eV, eW, b3, b4, eX, w, ao, eY int32
	var ap, eZ, e0, aq, E, F, e1, e2, e3, ar, e4, b5, e5, b6, b7, as int32
	var at, x, au, b8, e6, b9, G, H, I, J, av, e7, e8, e9, aw, K int32
	var fa, fb, fc, fd, fe, ff, ca, fg, fh, a1, ax, fi, fj, fk, fl, fm int32
	var fn, fo, fp, cb, a2, fq, fr, ay, fs, cc, ft, cd, fu, fv, fw, fx int32
	var fy, fz, ce, fA, fB, fC, cf, fD, az, fE, cg, fF, aA, a3, a4, a5 int32
	var a6, a7, fG, fH, aB, a8, fI, fJ, fK, a9, fL, fM, ch, ci, ba, fN int32
	var L, N, O, P, Q, R, S, fO, fP, fQ, fR, fS, fT, k, fU, fV int32
	var fW, cj, fX, ck, fY, fZ, f0, f1, f2, f3, f4, cl, f5, f6, f7, cm int32
	var f8, aC, f9, cn, bb, ga, gb, co, gc, bc, gd, aD, ge, gf, cp, cq int32
	var cr, cs, gg, bd, ct, gh, cu, T, cv, be, gi, cw, bf, bg, bh, gj int32
	var gk, bi, bj, aE, U, cx, cy, gl, gm, gn, aF, V, gp, gq, gr, gs int32
	var gt, gu, aG, gv, gw, gx, gy, aH, bk, bl, bm, gz, gA, gB, gC, gD int32
	var gE, gF, gG, cz, cA, gH, gI, cB, gJ, gK, gL, gM, gN, gO, gP, aI int32
	var gQ, gR, gS, cC, gT, bn, gU, cD, bo, cE, cF, gV, aJ, W, bp, bq int32
	var gW, gX, br, gY, gZ, g0, g1, g2, g3, aK, g4, g5, g6, g7, aL, bs int32
	var bt, bu, g8, g9, ha, hb, hc, hd, he, hf, cG, cH, hg, hh, cI, hi int32
	var hj, hk, hl, hm, hn, ho, aM, hp, hq, hr, cJ, hs, cK, cL, ht, X int32
	var Y, Z, aa, ab, hu, hv, hw, hx, hy, hz, y, hA, hB, hC int32
	c = 0
	cM = m.G1
	if cM == 2 {
		goto y
	}
	d = l0
	g = l1
	l = l2
	bv = c
	bw = c
	h = c
z:
	cX = m.G1
	if cX == 2 {
		goto A
	}
	r = c
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	ac = bv
	i = bw
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	ad = ac
F:
	c8 = m.G1
	by = 0
	if base.B2i32(c8 == by)|base.B2i32(r == by) != 0 {
		goto G
	}
	aC = ad
H:
	f9 = m.G1
	if f9 == 0 {
		goto I
	}
	bb = aC
J:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(r == 1) != 0 {
		goto K
	}
	bc = bb
L:
	gd = m.G1
	if gd != 0 {
		goto M
	}
	aD = base.B2i32(d == bc)
N:
	ge = m.G1
	if ge == 0 {
		goto O
	}
	bg = aD
	bh = h
P:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(r == 2) != 0 {
		goto Q
	}
R:
	bi = bg
	bj = bh
f:
	aE = g
	U = l
	cx = bi
	cy = bj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = m.G1
	if gl == 0 {
		goto T
	}
	aF = cx
	V = cy
U:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(r == 3) != 0 {
		goto V
	}
	bn = aF
W:
	gU = m.G1
	if gU == 0 {
		goto X
	}
	cE = aE
	cF = U
Y:
	gV = m.G1
	if gV == 0 {
		cL = 2
		goto Z
	}
	aJ = cE
	W = cF
	bp = bn
	bq = V
g:
	gW = m.G1
	if gW == 0 {
		goto aa
	}
	br = bp
ab:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(r == 4) != 0 {
		goto ac
	}
	cK = W
ad:
	cL = cK
Z:
	ht = m.G1
	if ht == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 24
	cQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	cS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = cR
	g = cW
	l = cS
	bv = cT
	bw = cU
	h = cV
	goto z
a:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = ab
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aa
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 24
	m.StepsLeft = b
	return 0
A:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	r = c3
	goto B
C:
	c5 = m.G0
	bx = c5 - 16
	m.G0 = bx
	ac = base.B2i32(g < 2)
	i = bx
	goto D
E:
	if ac != 0 {
		aJ = g
		W = l
		bp = ac
		bq = h
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[82]))
	ad = c7
	goto F
G:
	c9 = m.G1
	if c9 == 2 {
		goto af
	}
	n = d
	aN = ad
ag:
	dg = m.G1
	if dg == 2 {
		goto ah
	}
	bA = c
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	ae = n
ak:
	dp = m.G1
	bC = 0
	if base.B2i32(dp == bC)|base.B2i32(bA == bC) != 0 {
		goto al
	}
	ck = ae
am:
	fY = m.G1
	if fY == 0 {
		cm = ck
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f8 = m.G1
	if f8 == 1 {
		X = g
		Y = l
		Z = ad
		aa = h
		ab = 0
		goto a
	}
	aC = cm
	goto H
af:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bz)))
	df = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	n = de
	aN = df
	goto ag
an:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ae
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = aN
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 8
	cm = 0
	goto h
ah:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bA = dm
	goto ai
aj:
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	z = n + 4
c:
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = do
	goto ak
i:
	switch n {
	case 0:
		z = 18723716
		goto c
	default:
	case 2:
		goto ao
	case 6:
		goto ap
	}
	if n&1 != 0 {
		goto aq
	}
	bB = 18725212
ar:
	z = bB
	goto c
ap:
	z = 18723712
	goto c
ao:
	z = 18723708
	goto c
aq:
	bB = 18723644
	goto ar
al:
	dq = m.G1
	if dq == 2 {
		goto as
	}
	af = aN
	aO = c
	ag = ae
	aP = c
	aQ = c
	bD = c
	aR = c
	bE = c
at:
	dD = m.G1
	if dD == 2 {
		goto au
	}
	s = c
av:
	dK = m.G1
	if dK == 0 {
		goto aw
	}
	o = bD
	A = bE
ax:
	dM = m.G1
	bG = 0
	if base.B2i32(dM == bG)|base.B2i32(s == bG) != 0 {
		goto ay
	}
	aU = af
az:
	eg = m.G1
	eh = m.G1
	if eh != 0 {
		goto aA
	}
	aV = base.B2i32(aU == 0)
aB:
	if aV != 0 {
		goto aC
	}
	bN = 1
aD:
	if bN == 0 {
		ba = A
		goto j
	}
	t = aU
	aj = aO
	bO = aV
	B = aP
	u = aQ
	p = aR
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto aF
	}
	e = t
	ak = aj
	D = bO
aG:
	em = m.G1
	if em == 0 {
		goto aH
	}
	v = ak
	aY = B
aI:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(s == 1) != 0 {
		goto aJ
	}
	f = aY
aK:
	eV = m.G1
	if eV == 0 {
		goto aL
	}
	w = u
	ao = p
aM:
	eY = m.G1
	if eY == 0 {
		goto aN
	}
	aq = v
	E = f
	F = ao
aO:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(s == 2) != 0 {
		goto aP
	}
	ar = aq
aQ:
	e4 = m.G1
	if e4 == 0 {
		goto aR
	}
	b6 = ar
	b7 = w
aS:
	as = b6
	at = E
	x = b7
	au = F
e:
	if x != 0 {
		goto aT
	}
	b8 = e + 16
aU:
	e6 = m.G1
	if e6 != 0 {
		goto aV
	}
	b9 = b8
aW:
	G = as
	H = at
	I = x
	J = au
	av = b9
k:
	e7 = m.G1
	if e7 == 0 {
		goto aX
	}
	aw = av
	K = D
aY:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(s == 3) != 0 {
		goto aZ
	}
	az = aw
a0:
	fE = m.G1
	if az != 0 {
		goto a1
	}
	cg = 1
a2:
	if cg == 0 {
		t = az
		aj = G
		bO = K
		B = H
		u = I
		p = J
		goto aE
	}
	fF = m.G1
	if fF == 0 {
		ba = A
		goto j
	}
	aA = az
	a3 = G
	a4 = K
	a5 = H
	a6 = I
	a7 = J
l:
	fG = m.G1
	if fG == 0 {
		goto a3
	}
	aB = aA
	a8 = a4
a4:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(s == 4) != 0 {
		goto a5
	}
	a9 = aB
a6:
	fL = m.G1
	if fL == 0 {
		goto a7
	}
	ci = A
a8:
	ba = ci
j:
	fN = m.G1
	if fN == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fX = m.G1
	if fX == 1 {
		goto an
	}
	ck = cj
	goto am
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 32
	du = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = dC
	aO = dw
	ag = dv
	aP = dx
	aQ = dy
	bD = dz
	aR = dB
	bE = dA
	goto at
b:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = S
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = R
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 32
	cj = 0
	goto m
au:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	s = dJ
	goto av
aw:
	dL = m.G0
	bF = dL - 16
	m.G0 = bF
	o = bF
	A = 0
	goto ax
ay:
	dN = m.G1
	if dN == 2 {
		goto ba
	}
	aS = ag
	ah = af
bb:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto bc
	}
	bI = 0
bd:
	if base.B2i32(dU == 0)|base.B2i32(bI == 0) != 0 {
		goto be
	}
	ai = ah
bf:
	d4 = m.G1
	if d4 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ef = m.G1
	if ef == 1 {
		L = af
		N = aO
		O = ag
		P = aP
		Q = aQ
		R = aR
		S = 0
		goto b
	}
	aU = bM
	goto az
ba:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bH)))
	dT = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aS = dS
	ah = dT
	goto bb
bh:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aT
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aS
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = ah
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	bM = 0
	goto n
bc:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bI = d1
	goto bd
be:
	aT = 0
	m.StepsLeft = b - 1
	d2 = Fn8662(m, aS, ah, aT, aT)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto bh
	}
	ai = d2
	goto bf
bg:
	if ai == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if bJ == 0 {
		goto o
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if d5&15 != 7 {
		bK = ai
		goto bi
	}
o:
	bK = 0
bi:
	bM = bK
	goto n
aA:
	aV = ag
	goto aB
aC:
	bN = eg
	goto aD
aF:
	C = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch ej&15 - 1 {
	case 0:
		goto bj
	default:
		aA = t
		a3 = aj
		a4 = C
		a5 = B
		a6 = u
		a7 = p
		goto l
	case 4:
	}
bk:
	bP = *(*int32)(unsafe.Add(a, uint32(t+16)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
	e = bP
	ak = base.B2i32(el&1 == 0)
	D = C
	goto aG
bj:
	ek = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ek != 3539 {
		aA = t
		a3 = aj
		a4 = C
		a5 = B
		a6 = u
		a7 = p
		goto l
	}
	goto bk
aH:
	if ak == 0 {
		goto bl
	}
	bQ = ak
	bR = B
bm:
	G = bQ
	H = bR
	I = u
	J = p
	av = e + 16
	goto k
bn:
	v = aW
	aY = aX
	goto aI
bl:
	aW = e + 96
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		goto bn
	}
	bQ = aW
	bR = aX
	goto bm
aJ:
	aZ = 0
	eo = m.G1
	if eo == 2 {
		goto bo
	}
	bT = aZ
	bU = aZ
bp:
	ev = m.G1
	if ev == 2 {
		goto bq
	}
	bV = aZ
br:
	eC = m.G1
	if eC == 0 {
		goto bs
	}
	al = bT
	am = bU
bt:
	eF = m.G1
	if eF == 0 {
		goto bu
	}
	an = al
bv:
	eH = m.G1
	bY = 0
	if base.B2i32(eH == bY)|base.B2i32(bV == bY) != 0 {
		goto bw
	}
	bZ = an
bx:
	a0 = bZ
p:
	eK = m.G1
	if eK == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b2 = 1
	eU = m.G1
	if eU == b2 {
		L = e
		N = v
		O = D
		P = aY
		Q = u
		R = p
		S = b2
		goto b
	}
	f = b1
	goto aK
bo:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(bS)))
	eu = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = et
	bU = eu
	goto bp
bz:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = an
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = am
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	b1 = 0
	goto q
bq:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bV = eB
	goto br
bs:
	eD = m.G0
	bW = eD - 16
	m.G0 = bW
	eE = *(*int32)(unsafe.Add(a, _consts[83]))
	al = eE
	am = bW
	goto bt
bu:
	if al == 0 {
		goto bA
	}
	eG = *(*int32)(unsafe.Add(a, _consts[84]))
	if eG == 0 {
		a0 = al
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bX
	an = bX
	goto bv
bA:
	a0 = 18707840
	goto p
bw:
	m.StepsLeft = b - 1
	eI = Fn8858(m, an)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bz
	}
	bZ = eI
	goto bx
by:
	m.G0 = am + 16
	b1 = a0
	goto q
aL:
	if f == 0 {
		goto r
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if eW != 0 {
		goto r
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if b3 == 0 {
		G = v
		H = f
		I = b3
		J = p
		av = e + 16
		goto k
	}
r:
	b4 = 0
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	w = b4
	ao = base.B2i32(eX&1 == b4)
	goto aM
aN:
	if ao != 0 {
		as = v
		at = f
		x = w
		au = ao
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	eZ = base.B2i32(ap == 0)
	if ap == 0 {
		as = ap
		at = f
		x = w
		au = eZ
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = ap
	E = e0
	F = o + 8
	goto aO
aP:
	m.StepsLeft = b - 1
	e2 = Fn7457(m, aq, E, F)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		L = e
		N = aq
		O = D
		P = E
		Q = w
		R = F
		S = 2
		goto b
	}
	ar = e2
	goto aQ
aR:
	b5 = base.B2i32(ar == 0)
	if ar == 0 {
		as = b5
		at = E
		x = w
		au = F
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b6 = b5
	b7 = e5
	goto aS
aT:
	b8 = x
	goto aU
aV:
	b9 = e
	goto aW
aX:
	e8 = *(*int32)(unsafe.Add(a, uint32(D+32)))
	e9 = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = e9
	K = e8
	goto aY
aZ:
	fb = m.G1
	if fb == 2 {
		goto bB
	}
	a1 = aw
	ax = K
bC:
	fi = m.G1
	fj = m.G1
	if fj == 2 {
		goto bD
	}
	cb = 0
bE:
	if base.B2i32(fi == 0)|base.B2i32(cb == 0) != 0 {
		goto bF
	}
	ay = ax
bG:
	fs = m.G1
	if fs == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fD = m.G1
	if fD == 1 {
		L = aw
		N = G
		O = K
		P = H
		Q = I
		R = J
		S = 3
		goto b
	}
	az = cf
	goto a0
bB:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 8
	ff = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(ca)))
	fh = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	a1 = fg
	ax = fh
	goto bC
bI:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = a2
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = a1
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ax
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	cf = 0
	goto s
bD:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cb = fp
	goto bE
bF:
	a2 = 0
	m.StepsLeft = b - 1
	fq = Fn8662(m, a1, ax, a2, a2)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bI
	}
	ay = fq
	goto bG
bH:
	if ay == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if cc == 0 {
		goto t
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if ft&15 != 7 {
		cd = ay
		goto bJ
	}
t:
	cd = 0
bJ:
	cf = cd
	goto s
a1:
	cg = fE
	goto a2
a3:
	fH = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	aB = o + 12
	a8 = fH
	goto a4
a5:
	m.StepsLeft = b - 1
	fJ = Fn6419(m, a8, aB)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		L = aB
		N = a3
		O = a8
		P = a5
		Q = a6
		R = a7
		S = 4
		goto b
	}
	a9 = fJ
	goto a6
a7:
	fM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a9 != fM {
		goto bK
	}
	ch = 0
bL:
	ci = a9 ^ ch
	goto a8
bK:
	ch = -1
	goto bL
a9:
	m.G0 = o + 16
	cj = ba
	goto m
I:
	cn = base.B2i32(aC != 1)
	if aC != 1 {
		aJ = g
		W = l
		bp = cn
		bq = h
		goto g
	}
	bb = cn
	goto J
K:
	m.StepsLeft = b - 1
	gb = Fn6641(m)
	a = m.M
	b = m.StepsLeft
	co = 1
	gc = m.G1
	if gc == co {
		X = g
		Y = l
		Z = bb
		aa = h
		ab = co
		goto a
	}
	bc = gb
	goto L
M:
	aD = bc
	goto N
O:
	if aD != 0 {
		bi = aD
		bj = h
		goto f
	}
	gf = m.G0
	cp = *(*int32)(unsafe.Add(a, _consts[80]))
	if cp != 0 {
		bd = cp
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(gf-16)+12)) = cq
	cr = 0
	cs = *(*int32)(unsafe.Add(a, uint32(cq+28)))
	if cs == cr {
		bd = cr
		goto u
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	bd = gg
u:
	ct = *(*int32)(unsafe.Add(a, uint32(bd+312)))
	gh = base.B2i32(ct&-3 == 0)
	if ct&-3 == 0 {
		bi = gh
		bj = h
		goto f
	}
	if d == 0 {
		goto v
	}
	if d&3 != 0 {
		goto v
	}
	T = d + 4
d:
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	be = *(*int32)(unsafe.Add(a, uint32(cv)))
	gi = base.B2i32(be&8223 == 8194)
	if be&8223 == 8194 {
		goto bM
	}
	cw = 35
bN:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cw
	if be&8223 == 8194 {
		goto bO
	}
	bf = cv
bP:
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	bg = bf
	bh = gi
	goto P
v:
	switch d {
	case 0:
		T = 18723716
		goto d
	default:
	case 2:
		goto bQ
	case 6:
		goto bR
	}
	if d&1 != 0 {
		goto bS
	}
	cu = 18725212
bT:
	T = cu
	goto d
bR:
	T = 18723712
	goto d
bQ:
	T = 18723708
	goto d
bS:
	cu = 18723644
	goto bT
bM:
	cw = 46
	goto bN
bO:
	bf = d
	goto bP
Q:
	m.StepsLeft = b - 1
	Fn4000(m, 16790933, i)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		X = g
		Y = l
		Z = bg
		aa = bh
		ab = 2
		goto a
	}
	goto R
T:
	gm = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gm
	gn = *(*int32)(unsafe.Add(a, _consts[82]))
	aF = gn
	V = i + 12
	goto U
V:
	gq = m.G1
	if gq == 2 {
		goto bU
	}
	aH = d
	bk = aF
	bl = 1
	bm = V
bV:
	gz = m.G1
	gA = m.G1
	if gA == 2 {
		goto bW
	}
	cz = 0
bX:
	if base.B2i32(gz == 0)|base.B2i32(cz == 0) != 0 {
		goto bY
	}
	cB = aH
bZ:
	gJ = m.G1
	if gJ == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gT = m.G1
	if gT == 1 {
		X = aE
		Y = U
		Z = aF
		aa = V
		ab = 3
		goto a
	}
	bn = cC
	goto W
bU:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 16
	gu = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(aG)))
	gw = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = gv
	bk = gw
	bl = gx
	bm = gy
	goto bV
b1:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bm
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 16
	cC = 0
	goto w
bW:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cz = gG
	goto bX
bY:
	cA = 1
	m.StepsLeft = b - 1
	gH = Fn8642(m, aH, bk, bl, bm, cA)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == cA {
		goto b1
	}
	cB = gH
	goto bZ
b0:
	cC = cB
	goto w
X:
	cD = U + 4
	bo = aE - 1
	if bo != 0 {
		aE = bo
		U = cD
		cx = bn
		cy = V
		goto S
	}
	cE = bo
	cF = cD
	goto Y
aa:
	gX = *(*int32)(unsafe.Add(a, _consts[82]))
	br = gX
	goto ab
ac:
	gZ = m.G1
	if gZ == 2 {
		goto b2
	}
	aL = d
	bs = br
	bt = aJ
	bu = W
b3:
	g8 = m.G1
	g9 = m.G1
	if g9 == 2 {
		goto b4
	}
	cG = 0
b5:
	if base.B2i32(g8 == 0)|base.B2i32(cG == 0) != 0 {
		goto b6
	}
	cI = aL
b7:
	hi = m.G1
	if hi == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hs = m.G1
	if hs == 1 {
		X = aJ
		Y = W
		Z = br
		aa = bq
		ab = 4
		goto a
	}
	cK = cJ
	goto ad
b2:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 16
	g3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = g4
	bs = g5
	bt = g6
	bu = g7
	goto b3
b9:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bu
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 16
	cJ = 0
	goto x
b4:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	cG = hf
	goto b5
b6:
	cH = 1
	m.StepsLeft = b - 1
	hg = Fn8642(m, aL, bs, bt, bu, cH)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == cH {
		goto b9
	}
	cI = hg
	goto b7
b8:
	cJ = cI
	goto x
ae:
	m.G0 = i + 16
	m.StepsLeft = b
	return cL
}
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cg, ch, ci, cj, ck, i, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, f, s, d, g, p, bb, at, bc, bd, Q, cv, cw, cx, cy, cz int32
	var cA, cB, t, cC, cD, au, be, R, av, c, cE, aw, S, ax, cF, h int32
	var bf, bg, J, ay, cG, cH, bh, az, cI, aA, cJ, bi, cK, K, bj, cL int32
	var T, w, aB, U, bk, bl, bm, V, cM, cN, aC, cO, aD, bn, aE, bo int32
	var aF, cP, W, cQ, cR, aG, cS, aH, bp, aI, bq, aJ, br, aK, L, aL int32
	var q, j, k, l, r, cT, X, cU, cV, aM, cW, aN, bs, aO, bt, bu int32
	var Y, cX, bv, cY, Z, aP, bw, n, aa, bx, cZ, u, c0, by, c1, c2 int32
	var aQ, bz, bA, c3, c4, c5, bB, c6, bC, c7, bD, c8, aR, aS, bE, N int32
	var bF, c9, da, ab, ac, db, bG, dc, dd, aT, de, bH, bI, df, bJ, bK int32
	var bL, bM, O, x, dg, dh, aU, di, aV, ad, bN, dj, bO, bP, aW, dk int32
	var aX, aY, ae, aZ, dl, bQ, dm, dn, do, bR, v, a0, P, y, dp, dq int32
	var dr, af, ds, dt, bS, du, dv, bT, ag, dw, bU, dx, dy, z, dz, bV int32
	var bW, ah, dA, dB, dC, bX, bY, a1, dD, ai, a2, bZ, aj, dE, b0, b1 int32
	var a3, b2, b3, b4, b5, dF, b6, b7, b8, A, dG, ak, al, am, dH, dI int32
	var dJ, an, dK, b9, a4, ca, dL, dM, ao, ap, a5, aq, ar, a6, dN, as int32
	var dO, dP, dQ, cb, a7, a8, a9, dR, cc, ba, dS, cd, ce, B, dT, C int32
	var D, E, F, G, H, I, dU, dV, dW, dX, dY, dZ, o, d0, d1, d2 int32
	var cf int64
	e = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	f = l0
	s = l1
	d = l2
	g = l3
	p = l4
	bb = e
	at = e
	bc = e
	bd = e
	Q = e
q:
	cv = m.G1
	if cv == 2 {
		goto r
	}
	t = e
s:
	cC = m.G1
	if cC == 0 {
		goto t
	}
	R = bb
	av = bc
	c = bd
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	Z = R
	aP = at
	bw = e
	n = av
	aa = Q
	bx = e
w:
	cZ = m.G1
	if cZ == 0 {
		goto x
	}
	aR = Z
	aS = aP
	bE = bw
	N = aa
	bF = bx
y:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	ab = aR
	ac = aS
A:
	db = m.G1
	bG = 0
	if base.B2i32(db == bG)|base.B2i32(t == bG) != 0 {
		goto B
	}
	aT = p
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	bJ = aT
	bK = ab
	bL = ac
E:
	bM = bJ
	O = bK
	x = bL
F:
	dg = m.G1
	if dg == 0 {
		goto G
	}
	ae = bM
	aZ = O
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	v = ae
	a0 = aZ
	P = x
	y = N
f:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	af = a0
M:
	ds = m.G1
	if ds == 0 {
		goto N
	}
	ag = af
O:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(t == 2) != 0 {
		goto P
	}
	z = ag
Q:
	dz = m.G1
	if dz == 0 {
		goto R
	}
	ah = z
S:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(t == 3) != 0 {
		goto T
	}
	bX = ah
U:
	bY = bX
	a1 = P
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	ak = d
	al = bY
	am = a1
X:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(t == 4) != 0 {
		goto Y
	}
	an = al
Z:
	dK = m.G1
	if dK == 0 {
		goto aa
	}
	ao = ak
	ap = v
	a5 = an
	aq = am
	ar = n
	a6 = y
g:
	dN = m.G1
	if dN != 0 {
		goto ab
	}
	as = c + 28
ac:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(t == 5) != 0 {
		goto ad
	}
	cb = as
ae:
	a7 = cb
	a8 = aq
	a9 = ar
h:
	dR = m.G1
	if dR == 0 {
		goto af
	}
	ce = a8
ag:
	B = ce
c:
	dT = m.G1
	if dT == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 40
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+36))
	f = cl
	s = cm
	d = cn
	g = co
	p = cp
	bb = cq
	at = cr
	bc = cu
	bd = cs
	Q = ct
	goto q
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = I
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = G
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 40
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
	t = cB
	goto s
t:
	cD = m.G0
	au = cD - 32
	m.G0 = au
	be = 1
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = be
	R = base.B2i32(d == 0)
	av = be
	c = au
	goto u
v:
	if R != 0 {
		ao = d
		ap = p
		a5 = R
		aq = at
		ar = av
		a6 = Q
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aw & 32512
	if S == 20224 {
		goto ai
	}
	h = d
	bf = aw
aj:
	bg = 0
	J = 1
	ay = int32(uint32(bf)>>8)&127 - 76
	switch ay {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		aK = ay
		L = bg
		aL = e
		goto e
	default:
		q = h
		j = ay
		k = J
		l = bg
		r = e
	}
a:
	if d == q {
		Y = k
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+28)))
	X = cT
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	switch int32(uint32(cU)>>8)&127 - 43 {
	case 0:
		goto an
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto ao
	case 45:
		goto ap
	}
	aO = 1
j:
	bt = aO
aq:
	if bt == 0 {
		Y = k
		goto i
	}
	bu = 3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bu
	Y = bu
i:
	cX = base.B2i32(S != 20224)
	if S != 20224 {
		ao = d
		ap = p
		a5 = cX
		aq = j
		ar = Y
		a6 = l
		goto g
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	Z = base.B2i32(cY&1 == bv)
	aP = j
	bw = S
	n = Y
	aa = l
	bx = r
	goto w
ai:
	ax = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ax != 0 {
		cF = *(*int32)(unsafe.Add(a, uint32(ax)))
		h = ax
		bf = cF
		goto aj
	}
	q = 0
	j = aw
	k = 1
	l = Q
	r = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	q = h
	j = aK
	k = L
	l = L
	r = aL
	goto a
al:
	az = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = int32(uint32(cI)>>8)&127 - 76
	switch aA {
	case 0:
		goto ar
	default:
		q = h
		j = az
		k = J
		l = aA
		r = e
		goto a
	case 2:
		goto k
	}
ak:
	cG = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bh = cH & 32512
	aK = bh
	L = base.B2i32(bh != 11008)
	aL = e
	goto e
k:
	K = *(*int32)(unsafe.Add(a, uint32(h+28)))
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	cL = base.B2i32(bj&32512 != 11520)
	if bj&32512 != 11520 {
		q = h
		j = K
		k = J
		l = cL
		r = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(K+28)))
	w = base.B2i32(T != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if T != 0 {
		q = h
		j = K
		k = J
		l = T
		r = w
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if aB == 0 {
		goto as
	}
	U = aB
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U+24)))
	bl = 0
	bm = base.B2i32(bk == bl)
	if bm == bl {
		goto au
	}
av:
	aF = *(*int32)(unsafe.Add(a, uint32(U+32)))
	cP = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	W = cP
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	switch int32(uint32(cQ)>>8)&127 - 43 {
	case 0:
		goto ax
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto ay
	case 45:
		goto az
	}
	aI = 1
l:
	bq = aI
aA:
	if bq != 0 {
		br = aF
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	if aJ != 0 {
		U = aJ
		goto at
	}
	q = h
	j = aJ
	k = w
	l = bm
	r = w
	goto a
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(az+24)))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = base.B2i32(bi&32512 != 11008)
	if bi&32512 != 11008 {
		q = h
		j = cK
		k = J
		l = aA
		r = e
		goto a
	}
	goto k
as:
	q = h
	j = aB
	k = 0
	l = T
	r = w
	goto a
m:
	aK = br
	L = 1
	aL = w
	goto e
au:
	V = bk
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	switch int32(uint32(cM)>>8)&127 - 43 {
	case 0:
		goto aC
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto aD
	case 45:
		goto aE
	}
	aE = 1
n:
	bo = aE
aF:
	if bo != 0 {
		br = U
		goto m
	}
	goto av
aD:
	bo = 0
	goto aF
aC:
	aC = V
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	m.StepsLeft = b - 1
	aD = Fn5548(m, cO)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		aE = aD
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aC+32)))
	if bn != 0 {
		aC = bn
		goto aG
	}
	aE = aD
	goto n
aE:
	cN = *(*int32)(unsafe.Add(a, uint32(V+24)))
	V = cN
	goto aB
ay:
	bq = 0
	goto aA
ax:
	aG = W
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	m.StepsLeft = b - 1
	aH = Fn5548(m, cS)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		aI = aH
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aG+32)))
	if bp != 0 {
		aG = bp
		goto aH
	}
	aI = aH
	goto l
az:
	cR = *(*int32)(unsafe.Add(a, uint32(W+24)))
	W = cR
	goto aw
ao:
	bt = 0
	goto aq
an:
	aM = X
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	m.StepsLeft = b - 1
	aN = Fn5548(m, cW)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		aO = aN
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aM+32)))
	if bs != 0 {
		aM = bs
		goto aI
	}
	aO = aN
	goto j
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(X+24)))
	X = cV
	goto am
x:
	if Z != 0 {
		v = p
		a0 = Z
		P = aP
		y = aa
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(u+86))))
	by = c0 & 32
	if by != 0 {
		goto aJ
	}
	aQ = u
aK:
	cf = *(*int64)(unsafe.Add(a, uint32(aQ+16)))
	if cf&1 == 0 {
		goto aL
	}
	bz = aQ + 17
aM:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	c3 = base.B2i32(bA&32 == 0)
	if bA&32 == 0 {
		v = p
		a0 = u
		P = c3
		y = aa
		goto f
	}
	if by != 0 {
		goto aN
	}
	bB = u
aO:
	c6 = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	bC = 24
	c7 = *(*int32)(unsafe.Add(a, uint32(d+bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(c7+bC)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	aR = u
	aS = 1
	bE = bD
	N = c6
	bF = base.B2i32(c8&32512 != 19456)
	goto y
aJ:
	c1 = *(*int32)(unsafe.Add(a, uint32(u+108)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	aQ = c2
	goto aK
aL:
	bz = base.I32_wrap_i64(cf)
	goto aM
aN:
	c4 = *(*int32)(unsafe.Add(a, uint32(u+108)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	bB = c5
	goto aO
z:
	if bF != 0 {
		bM = p
		O = aR
		x = aS
		goto F
	}
	da = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	ab = da
	ac = c + 28
	goto A
B:
	m.StepsLeft = b - 1
	dc = Fn5549(m, f, s, ab, ac, g, p)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		C = d
		D = p
		E = ab
		F = ac
		G = n
		H = N
		I = 0
		goto b
	}
	aT = dc
	goto C
D:
	bH = 1
	bI = f + 4
	df = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = bI
	bK = df
	bL = aT<<(uint(bH)%32) | bH
	goto E
G:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dh | 8192
	aU = 0
	di = int32(*(*uint8)(unsafe.Add(a, uint32(O+86))))
	if di&32 == aU {
		aX = aU
		aY = O
		goto o
	}
	aV = aU
	ad = O
	bN = f
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ad+108)))
	if dj == bN {
		aX = aV
		aY = ad
		goto o
	}
	bO = aV + 1
	bP = *(*int32)(unsafe.Add(a, uint32(ad+104)))
	aW = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aW+86))))
	if dk&32 != 0 {
		aV = bO
		ad = aW
		bN = bP
		goto aP
	}
	aX = bO
	aY = aW
o:
	ae = aX
	aZ = aY
	goto H
I:
	m.StepsLeft = b - 1
	Fn5416(m, f, s, d, N, ae)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dm = m.G1
	if dm == bQ {
		C = d
		D = ae
		E = aZ
		F = x
		G = n
		H = N
		I = bQ
		goto b
	}
	goto J
K:
	do = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n == do {
		B = x
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if bR&1 == 0 {
		B = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bR | 4096
	B = x
	goto c
L:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dq | 2
	dr = *(*int32)(unsafe.Add(a, uint32(d+28)))
	af = dr
	goto M
N:
	if af != 0 {
		ah = af
		goto S
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(dt - -64)))
	if bS != 0 {
		goto aQ
	}
	du = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+36)))
	bT = dv
aR:
	ag = bT
	goto O
aQ:
	bT = bS
	goto aR
P:
	bU = 0
	m.StepsLeft = b - 1
	dx = Fn5407(m, f, ag, -1, 14, bU, bU)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		C = d
		D = v
		E = ag
		F = P
		G = n
		H = y
		I = 2
		goto b
	}
	z = dx
	goto Q
R:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = bV
	bW = bV + 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bY = z
	a1 = bW
	goto V
T:
	m.StepsLeft = b - 1
	dB = Fn5414(m, f, c, ah, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = d
		D = v
		E = ah
		F = P
		G = n
		H = y
		I = 3
		goto b
	}
	bX = dB
	goto U
W:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai == 0 {
		A = a1
		goto d
	}
	a2 = ai
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	dE = base.B2i32(bZ&-2 == 2)
	if bZ&-2 == 2 {
		goto aT
	}
	if aj != 0 {
		a2 = aj
		goto aS
	}
	A = dE
d:
	dG = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ak = dG
	al = c + 28
	am = A
	goto X
aT:
	b0 = 0
	b1 = base.B2i32(aj == b0)
	if b1 == b0 {
		goto aU
	}
	b5 = b1
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dF != 2 {
		A = b5
		goto d
	}
	b6 = ai + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = base.B2i32(b7 != 30)
	if b7 != 30 {
		A = b8
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = 32
	A = b8
	goto d
aU:
	a3 = aj
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	b3 = base.B2i32(b2&-2 == 2)
	if b2&-2 == 2 {
		A = b3
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if b4 != 0 {
		a3 = b4
		goto aW
	}
	b5 = b3
	goto aV
Y:
	m.StepsLeft = b - 1
	dI = Fn5549(m, f, s, ak, al, g, v)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		C = ak
		D = v
		E = al
		F = am
		G = n
		H = y
		I = 4
		goto b
	}
	an = dI
	goto Z
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b9 == 0 {
		a7 = an
		a8 = am
		a9 = n
		goto h
	}
	a4 = s + 12
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = b9
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a4))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dM+8))) = ca
	a7 = an
	a8 = a4
	a9 = n
	goto h
ab:
	as = a5
	goto ac
ad:
	m.StepsLeft = b - 1
	dP = Fn5549(m, f, s, ao, as, g, ap)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		C = ao
		D = ap
		E = as
		F = aq
		G = ar
		H = a6
		I = 5
		goto b
	}
	cb = dP
	goto ae
af:
	cc = 1
	ba = a7<<(uint(cc)%32) | cc
	dS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 == dS {
		B = ba
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if cd&1 == 0 {
		B = ba
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cd | 4096
	ce = ba
	goto ag
ah:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
}
func Fn5809(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, eW, eX, eY, eZ, e0, w, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, g, b, cN, U, aD, L, cO, x, d, h, fb, fc, fd, fe, ff int32
	var fg, fh, i, fi, cP, cQ, aE, e, fj, cR, fk, cS, aF, fl, fm, fn int32
	var fo, fp, bB, fq, fr, fs, aG, bC, cT, ft, fu, fv, fw, fx, fy, fz int32
	var cU, fA, fB, bD, fC, cV, cW, fD, fE, cX, fF, fG, fH, fI, fJ, fK int32
	var fL, bE, fM, fN, fO, cY, fP, bF, fQ, cZ, fR, c0, aH, y, fS, c1 int32
	var aj, fT, c2, ak, c3, c4, fU, bG, al, aI, bH, aJ, fV, bI, fW, fX int32
	var fY, fZ, f0, aK, f1, f2, f3, f4, aL, bJ, c5, c6, f5, f6, f7, f8 int32
	var f9, ga, gb, c7, gc, gd, ge, bK, bL, gf, c8, gg, gh, c9, gi, gj int32
	var gk, gl, gm, gn, gp, aM, gq, gr, gs, da, db, gt, bM, gu, bN, gv int32
	var dc, aN, aO, N, aP, gw, dd, gx, V, aQ, aR, gy, de, aS, gz, df int32
	var dg, gA, W, am, aT, gB, bO, gC, gD, gE, gF, gG, aU, gH, gI, gJ int32
	var gK, aV, bP, dh, di, gL, gM, gN, gO, gP, gQ, gR, dj, gS, gT, gU int32
	var bQ, bR, gV, dk, gW, gX, dl, gY, gZ, g0, g1, g2, g3, g4, aW, g5 int32
	var g6, g7, dm, g8, bS, g9, ha, bT, hb, dn, v, bU, aX, do, hc, dp int32
	var bV, bW, bX, bY, f, an, aY, C, hd, dq, he, bZ, hf, hg, hh, hi int32
	var hj, b0, hk, hl, hm, ao, dr, ds, hn, ho, hp, hq, hr, hs, ht, dt int32
	var hu, du, hv, aZ, a0, hw, dv, b1, hx, hy, O, hz, b2, dw, hA, dx int32
	var dy, hB, hC, hD, hE, hF, hG, b3, hH, hI, hJ, dz, hK, dA, hL, hM int32
	var dB, b4, a1, hN, hO, X, E, hP, hQ, hR, hS, hT, hU, a2, hV, hW int32
	var hX, hY, a3, b5, b6, b7, hZ, h0, h1, h2, h3, h4, h5, h6, dC, dD int32
	var h7, h8, dE, h9, ia, ib, ic, id, ie, ig, a4, ih, ii, ij, dF, ik int32
	var D, il, im, a5, in, b8, io, ip, iq, ir, is, dG, it, iu, a6, dH int32
	var iv, iw, ix, iy, iz, iA, iB, dI, iC, dJ, P, dK, iD, iE, iF, dL int32
	var iG, iH, b9, iI, dM, iJ, iK, iL, iM, iN, iO, iP, dN, iQ, iR, iS int32
	var dO, iT, dP, iU, iV, ca, dQ, iW, Q, a7, ap, iX, cb, iY, iZ, i0 int32
	var i1, i2, a8, i3, i4, i5, i6, a9, cc, dR, dS, i7, i8, i9, ja, jb int32
	var jc, jd, dT, je, jf, jg, cd, ce, jh, dU, ji, jj, dV, jk, jl, jm int32
	var jn, jo, jp, jq, ba, jr, js, jt, dW, ju, Y, jv, cf, dX, dY, jw int32
	var jx, dZ, bb, cg, bc, jy, jz, jA, d0, jB, ch, bd, jC, d1, d2, d3 int32
	var d4, jD, be, z, aq, bf, ar, as, jE, d5, jF, d6, jG, jH, ci, jI int32
	var bg, jJ, d7, d8, jK, jL, bh, d9, ea, eb, ec, ed, ee, cj, at, bi int32
	var bj, bk, bl, bm, jM, ef, u, eg, ck, bn, F, G, H, I, jN, bo int32
	var jO, eh, jP, cl, jQ, jR, jS, jT, jU, cm, jV, jW, jX, au, ei, ej int32
	var jY, jZ, j0, j1, j2, j3, j4, ek, j5, el, j6, bp, bq, j7, em, cn int32
	var j8, j9, R, ka, co, en, kb, eo, ep, kc, kd, ke, kf, kg, kh, cp int32
	var ki, kj, kk, eq, kl, er, km, kn, es, cq, br, ko, kp, J, K, kq int32
	var kr, ks, kt, ku, kv, bs, kw, kx, ky, kz, bt, cr, cs, ct, kA, kB int32
	var kC, kD, kE, kF, kG, kH, et, eu, kI, kJ, ev, kK, kL, kM, kN, kO int32
	var kP, kQ, bu, kR, kS, kT, ew, kU, S, kV, ex, ey, bv, kW, cu, kX int32
	var kY, kZ, k0, k1, ez, k2, k3, bw, eA, k4, k5, k6, k7, k8, k9, la int32
	var eB, lb, eC, T, eD, lc, ld, le, eE, lf, lg, cv, lh, eF, li, lj int32
	var lk, ll, lm, ln, lo, eG, lp, lq, lr, eH, ls, eI, lt, cw, bx, eJ int32
	var eK, eL, eM, av, aw, ax, ay, Z, az, aA, aB, aC, lu, eN, cx, cy int32
	var cz, cA, cB, cC, cD, cE, lv, lw, by, lx, ly, lz, eO, eP, cF, cG int32
	var cH, cI, cJ, cK, cL, lA, lB, bz, bA, lC, lD, lE, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, lF, eQ, lG, lH, lI, lJ, lK, lL, lM, eR, lN int32
	var lO, lP, lQ, lR, lS, lT, eS, lU, lV, cM, lW, eT, eU, lX, lY, lZ int32
	var l2, l3, l4, l5, eV, l6, l7, l8, l9, ma, mb, mc, j, k, l, n int32
	var o, p, q, r, s, t, md, me, mf, mg, mh, mi, A, mj, mk, ml int32
	B = 0
	eW = m.G1
	if eW == 2 {
		goto r
	}
	g = l0
	b = l1
	cN = B
	U = B
	aD = B
	L = B
	cO = B
	x = B
	d = B
	h = B
s:
	fb = m.G1
	if fb == 2 {
		goto t
	}
	i = B
u:
	fi = m.G1
	if fi == 0 {
		goto v
	}
	aE = cN
	e = cO
w:
	fj = m.G1
	if g != 0 {
		goto x
	}
	cR = 1
y:
	if cR != 0 {
		goto z
	}
	cZ = aD
A:
	fR = m.G1
	if fR == 0 {
		goto B
	}
	aH = aE
	y = cZ
C:
	fS = m.G1
	if fS == 0 {
		goto D
	}
	al = aH
	aI = U
	bH = y
	aJ = L
E:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	bM = bH
G:
	gu = m.G1
	if gu == 0 {
		goto H
	}
	aN = al
	aO = aI
	N = bM
	aP = aJ
d:
	gw = m.G1
	if gw == 0 {
		goto I
	}
	V = aN
	aQ = aO
	aR = aP
J:
	gy = m.G1
	if gy == 0 {
		goto K
	}
	aS = aR
L:
	gz = m.G1
	if gz == 0 {
		goto M
	}
	W = V
	am = aQ
	aT = aS
N:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
	bS = N
P:
	g9 = m.G1
	if g9 == 0 {
		goto Q
	}
	v = W
	bU = am
	aX = bS
	do = aT
R:
	hc = m.G1
	if hc == 0 {
		goto S
	}
	f = g
	an = bU
	aY = do
	C = x
T:
	hd = m.G1
	if hd|aY == 0 {
		goto U
	}
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(i == 3) != 0 {
		goto V
	}
	dA = an
W:
	hL = m.G1
	if hL == 0 {
		goto X
	}
	dB = aX
Y:
	b4 = dA
	a1 = dB
Z:
	hN = m.G1
	if hN == 0 {
		goto aa
	}
	X = b4
	E = aY
ab:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
	D = a1
ad:
	il = m.G1
	if il == 0 {
		goto ae
	}
	a5 = X
af:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(i == 5) != 0 {
		goto ag
	}
	dP = a5
ah:
	iU = m.G1
	if iU == 0 {
		goto ai
	}
	Q = dP
	a7 = E
	ap = h
aj:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(i == 6) != 0 {
		goto ak
	}
	Y = D
al:
	jv = m.G1
	if jv == 0 {
		goto am
	}
	bb = v
	cg = a7
	bc = C
an:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(i == 7) != 0 {
		goto ao
	}
	d0 = bb
ap:
	jB = m.G1
	if jB == 0 {
		goto aq
	}
	ch = d0
	bd = cg
ar:
	jC = m.G1
	if jC == 0 {
		goto as
	}
	be = ch
	z = Q
	aq = bd
	bf = bc
	ar = d
	as = ap
at:
	jE = m.G1
	if aq != 0 {
		goto au
	}
	d5 = 1
av:
	if d5 != 0 {
		goto aw
	}
	bg = ar
ax:
	jJ = m.G1
	if jJ == 0 {
		goto ay
	}
	ec = f
	ed = be
	ee = bf
az:
	cj = ec
	at = ed
	bi = z
	bj = aq
	bk = ee
	bl = bg
	bm = as
e:
	jM = m.G1
	if jM == 0 {
		goto aA
	}
	u = cj
	eg = at
	ck = bi
	bn = Y
	F = bj
	G = bk
	H = bl
	I = bm
aB:
	jN = m.G1
	if jN != 0 {
		goto aC
	}
	bo = base.B2i32(u+1073741824 < 0)
aD:
	jO = m.G1
	if bo|jO == 0 {
		goto aE
	}
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(i == 9) != 0 {
		goto aF
	}
	er = bo
aG:
	km = m.G1
	if km == 0 {
		goto aH
	}
	es = bn
aI:
	cq = er
	br = es
aJ:
	ko = m.G1
	if ko == 0 {
		goto aK
	}
	J = cq
	K = ck
aL:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(i == 10) != 0 {
		goto aM
	}
	S = br
aN:
	kV = m.G1
	if kV == 0 {
		goto aO
	}
	bv = b
aP:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(i == 11) != 0 {
		goto aQ
	}
	eI = bv
aR:
	lt = m.G1
	if lt == 0 {
		goto aS
	}
	eK = u
	eL = eI
	eM = S
aT:
	av = eK
	aw = eL
	ax = J
	ay = K
	Z = eM
	az = F
	aA = G
	aB = H
	aC = I
c:
	lu = m.G1
	if lu == 0 {
		goto aU
	}
	eN = av
	cx = aw
	cy = ax
	cz = ay
	cA = Z
	cB = az
	cC = aA
	cD = aB
	cE = aC
aV:
	lv = m.G1
	if lv == 0 {
		goto aW
	}
	by = eN
aX:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(i == 12) != 0 {
		goto aY
	}
aZ:
	lz = m.G1
	if lz == 0 {
		goto a0
	}
	eO = by
	eP = cx
	cF = cy
	cG = cz
	cH = cA
	cI = cB
	cJ = cC
	cK = cD
	cL = cE
a1:
	lA = m.G1
	if lA == 0 {
		goto a2
	}
	bz = eO
	bA = eP
a3:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(i == 13) != 0 {
		goto a4
	}
a5:
	lE = m.G1
	if lE == 0 {
		goto a6
	}
	aa = bz
	ab = bA
	ac = cF
	ad = cG
	ae = cH
	af = cI
	ag = cJ
	ah = cK
	ai = cL
b:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(i == 14) != 0 {
		goto a7
	}
a8:
	mc = m.G1
	if mc == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 40
	e0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = e1
	b = fa
	cN = e2
	U = e3
	aD = e4
	L = e5
	cO = e6
	x = e7
	d = e8
	h = e9
	goto s
a:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = t
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = s
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 40
	m.StepsLeft = c
	return 0
t:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	i = fh
	goto u
v:
	cP = m.G0
	cQ = cP - 32
	m.G0 = cQ
	aE = cP
	e = cQ
	goto w
x:
	cR = fj
	goto y
z:
	fk = m.G1
	cS = 0
	if base.B2i32(fk == cS)|base.B2i32(i == cS) != 0 {
		goto ba
	}
	bF = aD
bb:
	fQ = m.G1
	if fQ == 0 {
		av = g
		aw = b
		ax = aE
		ay = U
		Z = bF
		az = L
		aA = x
		aB = d
		aC = h
		goto c
	}
	cZ = bF
	goto A
ba:
	aF = 0
	fl = m.G1
	if fl == 2 {
		goto bc
	}
	aG = aF
	bC = aF
	cT = aF
bd:
	ft = m.G1
	if ft == 2 {
		goto be
	}
	cU = aF
bf:
	fA = m.G1
	if fA == 0 {
		goto bg
	}
	bD = cT
bh:
	fC = m.G1
	cV = 0
	if base.B2i32(fC == cV)|base.B2i32(cU == cV) != 0 {
		goto bi
	}
	cX = aG
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fP = m.G1
	if fP == 1 {
		j = g
		k = b
		l = aE
		n = U
		o = aD
		p = L
		q = x
		r = d
		s = h
		t = 0
		goto a
	}
	bF = cY
	goto bb
bc:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 12
	fp = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(bB)))
	fr = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	aG = fq
	bC = fr
	cT = fs
	goto bd
bl:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cW
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aG
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bD
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 12
	cY = 0
	goto f
be:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cU = fz
	goto bf
bg:
	fB = *(*int32)(unsafe.Add(a, _consts[9]))
	bD = fB
	goto bh
bi:
	cW = 0
	m.StepsLeft = c - 1
	fD = Fn7545(m, bD, aG, bC, cW)
	a = m.M
	c = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bl
	}
	cX = fD
	goto bj
bk:
	cY = cX
	goto f
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = base.B2i32(c0 == 0)
	y = c0
	goto C
D:
	if aH != 0 {
		aN = aH
		aO = U
		N = y
		aP = L
		goto d
	}
	c1 = y & 3
	if c1 != 0 {
		aN = c1
		aO = U
		N = y
		aP = L
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	fT = base.B2i32(aj&31 != 5)
	if aj&31 != 5 {
		aN = aj
		aO = fT
		N = y
		aP = L
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+20)))
	c3 = base.B2i32(c2-ak < g)
	if c2-ak < g {
		aa = g
		ab = b
		ac = aj
		ad = ak
		ae = y
		af = c3
		ag = x
		ah = d
		ai = h
		goto b
	}
	c4 = y + 16
	if aj&8192 != 0 {
		goto bm
	}
	bG = c4
bn:
	al = ak + bG
	aI = ak
	bH = bG
	aJ = c3
	goto E
bm:
	fU = *(*int32)(unsafe.Add(a, uint32(c4)))
	bG = fU
	goto bn
F:
	bI = 0
	fW = m.G1
	if fW == 2 {
		goto bo
	}
	aL = al
	bJ = g
	c5 = bI
	c6 = bI
bp:
	f5 = m.G1
	if f5 == 2 {
		goto bq
	}
	c7 = bI
br:
	gc = m.G1
	if gc == 0 {
		goto bs
	}
	bK = c5
	bL = c6
bt:
	gf = m.G1
	c8 = 0
	if base.B2i32(gf == c8)|base.B2i32(c7 == c8) != 0 {
		goto bu
	}
	c9 = aL
bv:
	gi = m.G1
	if gi == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = 1
	gt = m.G1
	if gt == db {
		j = g
		k = b
		l = al
		n = aI
		o = bH
		p = aJ
		q = x
		r = d
		s = h
		t = db
		goto a
	}
	bM = da
	goto G
bo:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 16
	f0 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = f1
	bJ = f2
	c5 = f4
	c6 = f3
	goto bp
bx:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bK
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	da = 0
	goto g
bq:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	c7 = gb
	goto br
bs:
	gd = *(*int32)(unsafe.Add(a, _consts[85]))
	ge = *(*int32)(unsafe.Add(a, _consts[9]))
	bK = ge
	bL = gd
	goto bt
bu:
	m.StepsLeft = c - 1
	gg = Fn7520(m, bK, aL, bJ, bL)
	a = m.M
	c = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bx
	}
	c9 = gg
	goto bv
bw:
	da = c9
	goto g
H:
	bN = b + 20
	gv = *(*int32)(unsafe.Add(a, uint32(bN)))
	dc = gv + g
	*(*int32)(unsafe.Add(a, uint32(bN))) = dc
	av = dc
	aw = bN
	ax = al
	ay = aI
	Z = bM
	az = aJ
	aA = x
	aB = d
	aC = h
	goto c
I:
	dd = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	V = gx
	aQ = dd
	aR = base.B2i32(0 < dd)
	goto J
K:
	de = 0
	if base.B2i32(aR == de)&base.B2i32(V <= de) != 0 {
		u = g
		eg = V
		ck = aQ
		bn = N
		F = aR
		G = x
		H = d
		I = h
		goto aB
	}
	aS = base.B2i32(V < g)
	goto L
M:
	if aS != 0 {
		v = V
		bU = aQ
		aX = N
		do = aS
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dg = b + 20
	gA = *(*int32)(unsafe.Add(a, uint32(dg)))
	W = dg
	am = df + gA
	aT = df
	goto N
O:
	bO = 0
	gC = m.G1
	if gC == 2 {
		goto by
	}
	aV = am
	bP = g
	dh = bO
	di = bO
bz:
	gL = m.G1
	if gL == 2 {
		goto bA
	}
	dj = bO
bB:
	gS = m.G1
	if gS == 0 {
		goto bC
	}
	bQ = dh
	bR = di
bD:
	gV = m.G1
	dk = 0
	if base.B2i32(gV == dk)|base.B2i32(dj == dk) != 0 {
		goto bE
	}
	dl = aV
bF:
	gY = m.G1
	if gY == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g8 = m.G1
	if g8 == 1 {
		j = g
		k = b
		l = W
		n = am
		o = N
		p = aT
		q = x
		r = d
		s = h
		t = 2
		goto a
	}
	bS = dm
	goto P
by:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(aU)))
	gI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = gH
	bP = gI
	dh = gK
	di = gJ
	goto bz
bH:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bQ
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	dm = 0
	goto h
bA:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	dj = gR
	goto bB
bC:
	gT = *(*int32)(unsafe.Add(a, _consts[85]))
	gU = *(*int32)(unsafe.Add(a, _consts[9]))
	bQ = gU
	bR = gT
	goto bD
bE:
	m.StepsLeft = c - 1
	gW = Fn7520(m, bQ, aV, bP, bR)
	a = m.M
	c = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto bH
	}
	dl = gW
	goto bF
bG:
	dm = dl
	goto h
Q:
	ha = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ha + g
	bT = b + 12
	hb = *(*int32)(unsafe.Add(a, uint32(bT)))
	dn = hb - g
	*(*int32)(unsafe.Add(a, uint32(bT))) = dn
	av = dn
	aw = bT
	ax = W
	ay = am
	Z = bS
	az = aT
	aA = x
	aB = d
	aC = h
	goto c
S:
	dp = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bW = g - v
	if dp < bV {
		goto bI
	}
	bX = bV
bJ:
	if bX < bW {
		goto bK
	}
	bY = bX
bL:
	f = bW
	an = bY
	aY = base.B2i32(bY+1073741824 < 0)
	C = bV
	goto T
bI:
	bX = dp
	goto bJ
bK:
	bY = bW
	goto bL
U:
	dq = 1
	b4 = an<<(uint(dq)%32) | dq
	a1 = aX
	goto Z
V:
	bZ = 0
	hf = m.G1
	if hf == 2 {
		goto bM
	}
	ao = an
	dr = bZ
	ds = bZ
bN:
	hn = m.G1
	if hn == 2 {
		goto bO
	}
	dt = bZ
bP:
	hu = m.G1
	if hu == 0 {
		goto bQ
	}
	aZ = dr
	a0 = ds
bR:
	hw = m.G1
	dv = 0
	if base.B2i32(hw == dv)|base.B2i32(dt == dv) != 0 {
		goto bS
	}
	O = aZ
bT:
	hz = m.G1
	if hz == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hK = m.G1
	if hK == 1 {
		j = f
		k = b
		l = v
		n = an
		o = aX
		p = aY
		q = C
		r = d
		s = h
		t = 3
		goto a
	}
	dA = dz
	goto W
bM:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 12
	hj = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(b0)))
	hl = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ao = hk
	dr = hl
	ds = hm
	goto bN
bV:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ao
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = a0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 12
	dz = 0
	goto i
bO:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	dt = ht
	goto bP
bQ:
	du = ao >> 31
	hv = *(*int32)(unsafe.Add(a, _consts[18]))
	aZ = hv
	a0 = du ^ ao - du
	goto bR
bS:
	b1 = 1
	m.StepsLeft = c - 1
	hx = Fn3245(m, aZ, b1, b1)
	a = m.M
	c = m.StepsLeft
	hy = m.G1
	if hy == b1 {
		goto bV
	}
	O = hx
	goto bT
bU:
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b2&16384 != 0 {
		goto bW
	}
	hA = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = a0
	dx = b2
	dy = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = dy
	if ao < 0 {
		goto bY
	}
bZ:
	dz = O
	goto i
bW:
	dw = b2&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(O))) = dw
	dx = dw
	dy = a0
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(O))) = dx & -8193
	goto bZ
X:
	hM = *(*int32)(unsafe.Add(a, uint32(b)))
	dB = hM
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b4
	hO = *(*int32)(unsafe.Add(a, _consts[86]))
	X = e + 24
	E = hO
	goto ab
ac:
	hQ = m.G1
	if hQ == 2 {
		goto b0
	}
	a3 = a1
	b5 = E
	b6 = 1
	b7 = X
b1:
	hZ = m.G1
	h0 = m.G1
	if h0 == 2 {
		goto b2
	}
	dC = 0
b3:
	if base.B2i32(hZ == 0)|base.B2i32(dC == 0) != 0 {
		goto b4
	}
	dE = a3
b5:
	h9 = m.G1
	if h9 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ik = m.G1
	if ik == 1 {
		j = f
		k = b
		l = v
		n = X
		o = a1
		p = E
		q = C
		r = d
		s = h
		t = 4
		goto a
	}
	D = dF
	goto ad
b0:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 16
	hU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(a2)))
	hW = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = hV
	b5 = hW
	b6 = hX
	b7 = hY
	goto b1
b7:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = 0
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b7
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 16
	dF = 0
	goto j
b2:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	dC = h6
	goto b3
b4:
	dD = 1
	m.StepsLeft = c - 1
	h7 = Fn8642(m, a3, b5, b6, b7, dD)
	a = m.M
	c = m.StepsLeft
	h8 = m.G1
	if h8 == dD {
		goto b7
	}
	dE = h7
	goto b5
b6:
	dF = dE
	goto j
ae:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	if im == 0 {
		eN = f
		cx = b
		cy = v
		cz = X
		cA = D
		cB = E
		cC = C
		cD = d
		cE = h
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	if D == 2 {
		aa = f
		ab = b
		ac = v
		ad = X
		ae = D
		af = E
		ag = C
		ah = d
		ai = h
		goto b
	}
	a5 = e + 28
	goto af
ag:
	b8 = 0
	io = m.G1
	if io == 2 {
		goto b8
	}
	a6 = a5
	dH = b8
b9:
	iv = m.G1
	if iv == 2 {
		goto ca
	}
	dI = b8
cb:
	iC = m.G1
	if iC == 0 {
		goto cc
	}
	P = dH
	dK = b8
cd:
	iD = m.G1
	if iD == 0 {
		goto ce
	}
cf:
	iF = m.G1
	dL = 0
	if base.B2i32(iF == dL)|base.B2i32(dI == dL) != 0 {
		goto cg
	}
	b9 = P
ch:
	iI = m.G1
	if iI == 0 {
		goto ci
	}
cj:
	dM = b9
ck:
	iJ = m.G1
	if iJ == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iT = m.G1
	if iT == 1 {
		j = f
		k = b
		l = v
		n = a5
		o = D
		p = E
		q = C
		r = d
		s = h
		t = 5
		goto a
	}
	dP = dO
	goto ah
b8:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 8
	is = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(dG)))
	iu = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	a6 = it
	dH = iu
	goto b9
cm:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = a6
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = P
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	dO = 0
	goto k
ca:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	dI = iB
	goto cb
cc:
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	P = dJ
	dK = base.B2i32(dJ == 0)
	goto cd
ce:
	if dK != 0 {
		goto l
	}
	if P&3 != 0 {
		goto l
	}
	iE = *(*int32)(unsafe.Add(a, uint32(P)))
	if iE&31 == 5 {
		dM = P
		goto ck
	}
l:
	goto cf
cg:
	m.StepsLeft = c - 1
	iG = Fn6087(m, P, 5, 16860535, 3377)
	a = m.M
	c = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		goto cm
	}
	b9 = iG
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(a6))) = b9
	goto cj
cl:
	dO = dM
	goto k
ai:
	iV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	if ca < f {
		aa = f
		ab = b
		ac = v
		ad = ca
		ae = D
		af = E
		ag = C
		ah = d
		ai = h
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	iW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Q = ca
	a7 = dQ + iW
	ap = dQ
	goto aj
ak:
	cb = 0
	iY = m.G1
	if iY == 2 {
		goto cn
	}
	a9 = a7
	cc = v
	dR = cb
	dS = cb
co:
	i7 = m.G1
	if i7 == 2 {
		goto cp
	}
	dT = cb
cq:
	je = m.G1
	if je == 0 {
		goto cr
	}
	cd = dR
	ce = dS
cs:
	jh = m.G1
	dU = 0
	if base.B2i32(jh == dU)|base.B2i32(dT == dU) != 0 {
		goto ct
	}
	dV = a9
cu:
	jk = m.G1
	if jk == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ju = m.G1
	if ju == 1 {
		j = f
		k = b
		l = v
		n = Q
		o = D
		p = a7
		q = C
		r = d
		s = ap
		t = 6
		goto a
	}
	Y = dW
	goto al
cn:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 16
	i2 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = i3
	cc = i4
	dR = i6
	dS = i5
	goto co
cw:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cd
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	dW = 0
	goto m
cp:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	dT = jd
	goto cq
cr:
	jf = *(*int32)(unsafe.Add(a, _consts[85]))
	jg = *(*int32)(unsafe.Add(a, _consts[9]))
	cd = jg
	ce = jf
	goto cs
ct:
	m.StepsLeft = c - 1
	ji = Fn7520(m, cd, a9, cc, ce)
	a = m.M
	c = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto cw
	}
	dV = ji
	goto cu
cv:
	dW = dV
	goto m
am:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dX = cf + 16
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+1)))
	jw = base.B2i32(dY&32 == 0)
	if dY&32 == 0 {
		goto cx
	}
	jx = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = jx
cy:
	bb = dZ
	cg = jw
	bc = cf
	goto an
cx:
	dZ = dX
	goto cy
ao:
	m.StepsLeft = c - 1
	jz = Fn7558(m, Y, bb, f)
	a = m.M
	c = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		j = f
		k = b
		l = bb
		n = Q
		o = Y
		p = cg
		q = bc
		r = d
		s = ap
		t = 7
		goto a
	}
	d0 = jz
	goto ap
aq:
	ch = 0
	bd = base.B2i32(Q <= f)
	goto ar
as:
	if bd != 0 {
		cj = f
		at = ch
		bi = Q
		bj = bd
		bk = bc
		bl = d
		bm = ap
		goto e
	}
	d1 = Q - f
	d2 = b + 8
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = b + 4
	jD = *(*int32)(unsafe.Add(a, uint32(d4)))
	be = d4
	z = d1
	aq = base.B2i32(d1 <= d3)
	bf = d2
	ar = jD
	as = d3
	goto at
au:
	d5 = jE
	goto av
aw:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(i == 8) != 0 {
		goto cz
	}
	ci = ar
cA:
	jI = m.G1
	if jI == 0 {
		goto cB
	}
cC:
	bg = ci
	goto ax
cz:
	d6 = 1
	m.StepsLeft = c - 1
	jG = Fn4606(m, ar, z, d6, as)
	a = m.M
	c = m.StepsLeft
	jH = m.G1
	if jH == d6 {
		j = f
		k = b
		l = be
		n = z
		o = Y
		p = aq
		q = bf
		r = ar
		s = as
		t = 8
		goto a
	}
	ci = jG
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(bf))) = z
	*(*int32)(unsafe.Add(a, uint32(be))) = ci
	goto cC
ay:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d8 = d7 + 16
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+1)))
	if jK&32 != 0 {
		goto cD
	}
	bh = d8
cE:
	d9 = 0
	if z == d9 {
		cj = f
		at = d9
		bi = z
		bj = aq
		bk = bh
		bl = bg
		bm = as
		goto e
	}
	if z != 0 {
		goto cF
	}
	eb = f
cG:
	ec = eb
	ed = z
	ee = bh
	goto az
cD:
	jL = *(*int32)(unsafe.Add(a, uint32(d8)))
	bh = jL
	goto cE
cF:
	ea = f + bh
	base.MemoryCopy(m, bg, ea, z)
	eb = ea
	goto cG
aA:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	ef = b + 12
	*(*int32)(unsafe.Add(a, uint32(ef))) = at
	av = ef
	aw = b
	ax = at
	ay = bi
	Z = Y
	az = bj
	aA = bk
	aB = bl
	aC = bm
	goto c
aC:
	bo = eg
	goto aD
aE:
	eh = 1
	cq = u<<(uint(eh)%32) | eh
	br = bn
	goto aJ
aF:
	cl = 0
	jQ = m.G1
	if jQ == 2 {
		goto cH
	}
	au = u
	ei = cl
	ej = cl
cI:
	jY = m.G1
	if jY == 2 {
		goto cJ
	}
	ek = cl
cK:
	j5 = m.G1
	if j5 == 0 {
		goto cL
	}
	bp = ei
	bq = ej
cM:
	j7 = m.G1
	em = 0
	if base.B2i32(j7 == em)|base.B2i32(ek == em) != 0 {
		goto cN
	}
	R = bp
cO:
	ka = m.G1
	if ka == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	kl = m.G1
	if kl == 1 {
		j = u
		k = b
		l = bo
		n = ck
		o = bn
		p = F
		q = G
		r = H
		s = I
		t = 9
		goto a
	}
	er = eq
	goto aG
cH:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 12
	jU = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(cm)))
	jW = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	au = jV
	ei = jW
	ej = jX
	goto cI
cQ:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = 0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = au
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = bq
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 12
	eq = 0
	goto n
cJ:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	ek = j4
	goto cK
cL:
	el = au >> 31
	j6 = *(*int32)(unsafe.Add(a, _consts[18]))
	bp = j6
	bq = el ^ au - el
	goto cM
cN:
	cn = 1
	m.StepsLeft = c - 1
	j8 = Fn3245(m, bp, cn, cn)
	a = m.M
	c = m.StepsLeft
	j9 = m.G1
	if j9 == cn {
		goto cQ
	}
	R = j8
	goto cO
cP:
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	if co&16384 != 0 {
		goto cR
	}
	kb = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = bq
	eo = co
	ep = 1
cS:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = ep
	if au < 0 {
		goto cT
	}
cU:
	eq = R
	goto n
cR:
	en = co&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = en
	eo = en
	ep = bq
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(R))) = eo & -8193
	goto cU
aH:
	kn = *(*int32)(unsafe.Add(a, uint32(b)))
	es = kn
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cq
	kp = *(*int32)(unsafe.Add(a, _consts[86]))
	J = e + 24
	K = kp
	goto aL
aM:
	kr = m.G1
	if kr == 2 {
		goto cV
	}
	bt = br
	cr = K
	cs = 1
	ct = J
cW:
	kA = m.G1
	kB = m.G1
	if kB == 2 {
		goto cX
	}
	et = 0
cY:
	if base.B2i32(kA == 0)|base.B2i32(et == 0) != 0 {
		goto cZ
	}
	ev = bt
c0:
	kK = m.G1
	if kK == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kU = m.G1
	if kU == 1 {
		j = u
		k = b
		l = J
		n = K
		o = br
		p = F
		q = G
		r = H
		s = I
		t = 10
		goto a
	}
	S = ew
	goto aN
cV:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 16
	kv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(bs)))
	kx = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = kw
	cr = kx
	cs = ky
	ct = kz
	goto cW
c2:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ct
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 16
	ew = 0
	goto o
cX:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	et = kH
	goto cY
cZ:
	eu = 1
	m.StepsLeft = c - 1
	kI = Fn8642(m, bt, cr, cs, ct, eu)
	a = m.M
	c = m.StepsLeft
	kJ = m.G1
	if kJ == eu {
		goto c2
	}
	ev = kI
	goto c0
c1:
	ew = ev
	goto o
aO:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	ey = base.B2i32(ex == 0)
	if ex == 0 {
		eO = u
		eP = ey
		cF = J
		cG = K
		cH = S
		cI = F
		cJ = G
		cK = H
		cL = I
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = S
	if S == 2 {
		aa = u
		ab = ey
		ac = J
		ad = K
		ae = S
		af = F
		ag = G
		ah = H
		ai = I
		goto b
	}
	bv = e + 28
	goto aP
aQ:
	cu = 0
	kX = m.G1
	if kX == 2 {
		goto c3
	}
	bw = bv
	eA = cu
c4:
	k4 = m.G1
	if k4 == 2 {
		goto c5
	}
	eB = cu
c6:
	lb = m.G1
	if lb == 0 {
		goto c7
	}
	T = eA
	eD = cu
c8:
	lc = m.G1
	if lc == 0 {
		goto c9
	}
da:
	le = m.G1
	eE = 0
	if base.B2i32(le == eE)|base.B2i32(eB == eE) != 0 {
		goto db
	}
	cv = T
dc:
	lh = m.G1
	if lh == 0 {
		goto dd
	}
de:
	eF = cv
df:
	li = m.G1
	if li == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ls = m.G1
	if ls == 1 {
		j = u
		k = bv
		l = J
		n = K
		o = S
		p = F
		q = G
		r = H
		s = I
		t = 11
		goto a
	}
	eI = eH
	goto aR
c3:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 8
	k1 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(ez)))
	k3 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bw = k2
	eA = k3
	goto c4
dh:
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = 0
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 4
	lo = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bw
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = T
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 8
	eH = 0
	goto p
c5:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	eB = la
	goto c6
c7:
	eC = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = eC
	eD = base.B2i32(eC == 0)
	goto c8
c9:
	if eD != 0 {
		goto q
	}
	if T&3 != 0 {
		goto q
	}
	ld = *(*int32)(unsafe.Add(a, uint32(T)))
	if ld&31 == 5 {
		eF = T
		goto df
	}
q:
	goto da
db:
	m.StepsLeft = c - 1
	lf = Fn6087(m, T, 5, 16860535, 3377)
	a = m.M
	c = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		goto dh
	}
	cv = lf
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cv
	goto de
dg:
	eH = eF
	goto p
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	eJ = base.B2i32(bx != u)
	if bx != u {
		aa = eJ
		ab = bx
		ac = J
		ad = K
		ae = cw
		af = F
		ag = G
		ah = H
		ai = I
		goto b
	}
	eK = eJ
	eL = bx
	eM = cw
	goto aT
aU:
	m.G0 = e + 32
	m.StepsLeft = c
	return Z
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16903663
	lw = *(*int32)(unsafe.Add(a, _consts[79]))
	by = lw
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn3986(m, by, 16812765, e)
	a = m.M
	c = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		j = by
		k = cx
		l = cy
		n = cz
		o = cA
		p = cB
		q = cC
		r = cD
		s = cE
		t = 12
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16903663
	lB = *(*int32)(unsafe.Add(a, _consts[79]))
	bz = e + 16
	bA = lB
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn3986(m, bA, 16812765, bz)
	a = m.M
	c = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		j = bz
		k = bA
		l = cF
		n = cG
		o = cH
		p = cI
		q = cJ
		r = cK
		s = cL
		t = 13
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	eQ = 0
	lG = m.G1
	if lG == 2 {
		goto di
	}
	eR = eQ
dj:
	lN = m.G1
	if lN == 2 {
		goto dk
	}
	eS = eQ
dl:
	lU = m.G1
	if lU == 0 {
		goto dm
	}
	cM = eR
dn:
	lW = m.G1
	eT = 0
	if base.B2i32(lW == eT)|base.B2i32(eS == eT) != 0 {
		goto do
	}
dp:
	lY = m.G1
	if lY == 0 {
		goto dq
	}
dr:
	mb = m.G1
	if mb == 1 {
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = af
		q = ag
		r = ah
		s = ai
		t = 14
		goto a
	}
	goto a8
di:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	eR = lM
	goto dj
ds:
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = eU
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	eV = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + eV
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cM
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + eV
	goto dr
dk:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	eS = lT
	goto dl
dm:
	lV = *(*int32)(unsafe.Add(a, _consts[11]))
	cM = lV
	goto dn
do:
	eU = 0
	m.StepsLeft = c - 1
	Fn3986(m, cM, 16787676, eU)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		goto ds
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dW, dX, dY, dZ, d0, y, d1, d2, d3, d4, d5, d6, ag, z, be int32
	var b8, b9, V, d7, d8, d9, ea, eb, ec, ed, d, ee, ef, ca, e, ah int32
	var eg, eh, cb, cc, aw, A, ai, ei, cd, bf, ej, ce, bg, ek, el, em int32
	var en, eo, bh, ep, eq, er, aj, cf, cg, es, et, eu, ev, ew, ex, ey int32
	var ch, ez, ci, eA, ax, ay, eB, cj, bi, eC, eD, K, eE, bj, ck, eF int32
	var cl, cm, eG, eH, eI, eJ, eK, eL, bk, eM, eN, eO, cn, eP, bl, eQ int32
	var bm, ak, eR, az, co, bn, cp, u, f, L, eS, al, eT, eU, cq, am int32
	var c, eV, aA, eW, cr, eX, aB, aC, eY, bo, eZ, e0, e1, e2, e3, W int32
	var e4, e5, e6, e7, e8, e9, bp, aD, aE, aF, cs, ct, fa, fb, fc, fd int32
	var fe, ff, fg, bq, fh, fi, br, cu, fj, fk, fl, aG, aH, bs, fm, cv int32
	var cw, fn, fo, B, fp, fq, cx, aI, aJ, bt, fr, cy, cz, cA, fs, cB int32
	var cC, cD, cE, ft, cF, fu, fv, cG, cH, cI, cJ, fw, fx, fy, fz, fA int32
	var fB, X, fC, fD, fE, cK, cL, fF, s, fG, cM, aK, an, fH, cN, fI int32
	var bu, bv, fJ, fK, fL, cO, cP, aL, fM, cQ, fN, aM, ao, fO, bw, fP int32
	var fQ, fR, fS, fT, Y, fU, fV, fW, fX, fY, fZ, bx, aN, aO, aP, cR int32
	var cS, f0, f1, f2, f3, f4, f5, f6, by, f7, f8, bz, cT, f9, ga, gb int32
	var aQ, aR, bA, gc, cU, cV, gd, ge, C, gf, gg, cW, aS, aT, bB, gh int32
	var cX, cY, cZ, gi, c0, c1, c2, c3, gj, c4, gk, gl, c5, c6, c7, c8 int32
	var gm, gn, gp, gq, gr, gs, Z, gt, gu, gv, c9, gw, q, gx, gy, da int32
	var bC, gz, gA, gB, ap, D, db, aa, gC, dc, ab, gD, gE, gF, bD, gG int32
	var gH, gI, dd, bE, aq, aU, aV, gJ, aW, gK, bF, gL, gM, gN, gO, gP int32
	var bG, gQ, gR, gS, ar, de, df, gT, gU, gV, gW, gX, gY, gZ, dg, g0 int32
	var dh, g1, aX, aY, g2, di, bH, g3, g4, N, g5, bI, dj, g6, dk, dl int32
	var g7, g8, g9, ha, hb, hc, bJ, hd, he, hf, dm, hg, aZ, hh, hi, hj int32
	var hk, hl, hm, dn, hn, ho, a0, bK, hp, hq, hr, hs, ht, hu, hv, hw int32
	var do, hx, hy, dp, hz, hA, hB, hC, hD, hE, hF, dq, hG, hH, hI, dr int32
	var hJ, bL, hK, a1, a2, a3, a4, hL, ds, hM, hN, hO, hP, hQ, dt, hR int32
	var bM, hS, hT, hU, hV, hW, hX, hY, bN, hZ, du, h0, h1, a5, h2, h3 int32
	var dv, h4, dw, h5, dx, dy, h6, h7, h8, h9, ia, ib, dz, ic, id, ie int32
	var dA, ig, bO, ih, O, P, Q, R, ii, ij, ik, il, im, in, io, bP int32
	var ip, iq, ir, v, dB, dC, is, it, iu, iv, iw, ix, iy, dD, iz, dE int32
	var as, iA, iB, iC, a6, bQ, bR, iD, dF, dG, iE, iF, dH, iG, iH, iI int32
	var iJ, iK, iL, iM, bS, iN, iO, iP, dI, iQ, bT, iR, S, T, w, E int32
	var F, iS, a7, at, iT, iU, iV, iW, iX, a8, iY, dJ, iZ, i0, bU, i1 int32
	var bV, bW, a9, bX, bY, i2, dK, i3, i4, i5, i6, i7, i8, i9, dL, ja int32
	var jb, jc, jd, je, jf, jg, dM, jh, ji, bZ, jj, dN, dO, jk, jl, jm int32
	var jn, jo, jp, jq, dP, jr, js, jt, ju, jv, jw, jx, g, jy, h, i int32
	var j, k, l, n, jz, jA, jB, jC, jD, jE, G, jF, jG, jH int32
	var dQ, jI, jJ, t, r, dR, ac, jK, dS, x, b0, dT, b1, b2, ba, au float64
	var dU, ad, b3, b4, dV, U, bb, bc, av, bd, jL, b5, ae, af, H, I float64
	var b6, b7, o, p float64
	J = 0
	dQ = float64(0)
	dW = m.G1
	if dW == 2 {
		goto x
	}
	ag = l0
	z = l1
	be = l2
	b8 = J
	b9 = J
	V = J
	t = dQ
	r = dQ
y:
	d7 = m.G1
	if d7 == 2 {
		goto z
	}
	d = J
A:
	ee = m.G1
	if ee == 0 {
		goto B
	}
	e = b8
	ah = b9
C:
	eg = m.G1
	if eg == 0 {
		goto D
	}
	aw = ag
	A = z
	ai = be
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	bf = aw
G:
	ej = m.G1
	ce = 0
	if base.B2i32(ej == ce)|base.B2i32(d == ce) != 0 {
		goto H
	}
	bl = ai
I:
	eQ = m.G1
	if eQ == 0 {
		g = bl
		goto b
	}
	bm = bf
	ak = bl
h:
	eR = m.G1
	if eR == 0 {
		goto J
	}
	u = bm
	f = A
	L = ak
K:
	eS = m.G1
	if eS != 0 {
		goto L
	}
	al = base.B2i32(f == 0)
M:
	eT = m.G1
	if eT == 0 {
		goto N
	}
	am = al
	c = V
O:
	eV = m.G1
	if eV == 0 {
		goto P
	}
	aA = L
Q:
	eW = m.G1
	if eW == 0 {
		goto R
	}
	aB = aA
	aC = am
S:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 1) != 0 {
		goto T
	}
	s = aB
U:
	fG = m.G1
	if fG == 0 {
		goto V
	}
	aK = u
	an = aC
	ac = t
W:
	fH = m.G1
	if fH == 0 {
		goto X
	}
	bv = aK
Y:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 2) != 0 {
		goto Z
	}
aa:
	fL = m.G1
	if fL == 0 {
		goto ab
	}
	cP = bv
	dS = ac
ac:
	aL = cP
	x = dS
e:
	fM = m.G1
	if fM == 0 {
		goto ad
	}
	aM = aL
	ao = f
	ba = x
	au = r
ae:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 3) != 0 {
		goto af
	}
	q = s
ag:
	gx = m.G1
	if gx == 0 {
		goto ah
	}
	bC = aM
ai:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 4) != 0 {
		goto aj
	}
ak:
	gB = m.G1
	if gB == 0 {
		g = q
		goto b
	}
	ap = bC
	D = ao
	db = q
	aa = an
	dU = ba
	ad = au
al:
	gC = m.G1
	if gC == 0 {
		goto am
	}
	ab = db
	b4 = dU
an:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 5) != 0 {
		goto ao
	}
	bD = ap
ap:
	gG = m.G1
	if gG == 0 {
		goto aq
	}
	bE = bD
	aq = D
	aU = ab
	aV = aa
	bb = b4
	bc = ad
ar:
	gJ = m.G1
	if gJ != 0 {
		goto as
	}
	aW = bE >> 1
at:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
	aZ = aW
av:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
	bL = aU
ax:
	hK = m.G1
	if hK == 0 {
		g = bL
		goto b
	}
	a1 = aZ
	a2 = aq
	a3 = bL
	a4 = aV
	av = bb
	bd = bc
i:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	bO = a3
az:
	ih = m.G1
	if ih == 0 {
		g = bO
		goto b
	}
	O = a1
	P = a2
	Q = bO
	R = a4
	ae = av
	af = bd
aA:
	ii = m.G1
	if ii == 0 {
		goto aB
	}
aC:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
	bT = Q
aE:
	iR = m.G1
	if iR == 0 {
		g = bT
		goto b
	}
	S = O
	T = P
	w = bT
	E = R
	F = c
	H = ae
	I = af
c:
	iS = m.G1
	if iS == 0 {
		goto aF
	}
	a7 = S
	at = T
aG:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	iV = m.G1
	if iV == 0 {
		goto aJ
	}
	a8 = a7
aK:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
	bU = w
aM:
	i1 = m.G1
	if i1 == 0 {
		g = bU
		goto b
	}
	bV = a8
	bW = at
	a9 = bU
	bX = E
	bY = F
	b6 = H
	b7 = I
j:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 12) != 0 {
		goto aN
	}
aO:
	jx = m.G1
	if jx == 0 {
		goto aP
	}
	g = a9
b:
	jy = m.G1
	if jy == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 40
	d0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jI = *(*float64)(unsafe.Add(a, uint32(y)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	jJ = *(*float64)(unsafe.Add(a, uint32(y)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ag = d1
	z = d6
	be = d2
	b8 = d3
	b9 = d4
	V = d5
	t = jI
	r = jJ
	goto y
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = n
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(G)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = l
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 40
	m.StepsLeft = b
	return 0
z:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	d = ed
	goto A
B:
	ef = m.G0
	ca = ef - 16
	m.G0 = ca
	e = ca
	ah = base.B2i32(z&1 == 0)
	goto C
D:
	if ah != 0 {
		u = ag
		f = z
		L = be
		goto K
	}
	eh = base.B2i32(z == 1)
	if z == 1 {
		bV = ag
		bW = z
		a9 = eh
		bX = ah
		bY = V
		b6 = t
		b7 = r
		goto j
	}
	cb = 1
	cc = ag >> (uint(cb) % 32)
	aw = base.B2i32(cc != -1073741824)
	A = z >> (uint(cb) % 32)
	ai = cc
	goto E
F:
	if aw != 0 {
		bm = aw
		ak = ai
		goto h
	}
	cd = base.B2i32(A != -1)
	if A != -1 {
		bm = cd
		ak = ai
		goto h
	}
	bf = cd
	goto G
H:
	bg = 0
	ek = m.G1
	if ek == 2 {
		goto aR
	}
	aj = 1073741824
	cf = bg
	cg = bg
aS:
	es = m.G1
	if es == 2 {
		goto aT
	}
	ch = bg
aU:
	ez = m.G1
	if ez == 0 {
		goto aV
	}
	ax = cf
	ay = cg
aW:
	eB = m.G1
	cj = 0
	if base.B2i32(eB == cj)|base.B2i32(ch == cj) != 0 {
		goto aX
	}
	K = ax
aY:
	eE = m.G1
	if eE == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		h = bf
		i = A
		j = ai
		k = ah
		l = V
		o = t
		p = r
		n = 0
		goto a
	}
	bl = cn
	goto I
aR:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bh)))
	eq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	aj = ep
	cf = eq
	cg = er
	goto aS
a0:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = ay
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	cn = 0
	goto k
aT:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ch = ey
	goto aU
aV:
	ci = aj >> 31
	eA = *(*int32)(unsafe.Add(a, _consts[18]))
	ax = eA
	ay = ci ^ aj - ci
	goto aW
aX:
	bi = 1
	m.StepsLeft = b - 1
	eC = Fn3245(m, ax, bi, bi)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bi {
		goto a0
	}
	K = eC
	goto aY
aZ:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if bj&16384 != 0 {
		goto a1
	}
	eF = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = ay
	cl = bj
	cm = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = cm
	if aj < 0 {
		goto a3
	}
a4:
	cn = K
	goto k
a1:
	ck = bj&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	cl = ck
	cm = ay
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(K))) = cl & -8193
	goto a4
J:
	az = base.I32_div_s(ak, A)
	co = ak - A*az
	if 0 < A {
		goto a5
	}
	if co <= 0 {
		bn = az
		goto l
	}
a6:
	bn = az - 1
l:
	cp = 1
	g = bn<<(uint(cp)%32) | cp
	goto b
a5:
	if co < 0 {
		goto a6
	}
	bn = az
	goto l
L:
	al = ah
	goto M
N:
	if al != 0 {
		S = u
		T = f
		w = L
		E = al
		F = V
		H = t
		I = r
		goto c
	}
	if f&2 != 0 {
		S = u
		T = f
		w = L
		E = al
		F = V
		H = t
		I = r
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	cq = eU & 31
	am = cq
	c = cq - 4
	goto O
P:
	switch c {
	case 0:
	default:
		O = u
		P = f
		Q = L
		R = am
		ae = t
		af = r
		goto aA
	case 6:
		bE = u
		aq = f
		aU = L
		aV = am
		bb = t
		bc = r
		goto ar
	}
	aA = base.B2i32(L != 47)
	goto Q
R:
	if aA != 0 {
		ap = u
		D = f
		db = aA
		aa = am
		dU = t
		ad = r
		goto al
	}
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cr
	eX = *(*int32)(unsafe.Add(a, _consts[87]))
	aB = cr
	aC = eX
	goto S
T:
	bo = 0
	eZ = m.G1
	if eZ == 2 {
		goto a7
	}
	bp = aB
	aD = aC
	aE = 4
	aF = 20
	cs = bo
	ct = bo
a8:
	fa = m.G1
	if fa == 2 {
		goto a9
	}
	bq = bo
ba:
	fh = m.G1
	if fh == 0 {
		goto bb
	}
	aG = bp
	aH = cs
	bs = ct
bc:
	fm = m.G1
	cv = 0
	if base.B2i32(fm == cv)|base.B2i32(bq == cv) != 0 {
		goto bd
	}
	B = aG
be:
	fp = m.G1
	fq = m.G1
	if fq != 0 {
		goto bf
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if B&3 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI&31 != 26 {
		goto f
	}
	if aI&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aI & -131078
	cz = aI
	cA = cx
bg:
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	cB = cz
	cC = cA
	cD = base.B2i32(fs&64 == 0)
bh:
	if cD != 0 {
		goto bi
	}
	cE = 1
bj:
	if cE != 0 {
		goto bk
	}
bl:
	fv = m.G1
	if fv == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cL = 1
	fF = m.G1
	if fF == cL {
		h = u
		i = f
		j = aB
		k = aC
		l = c
		o = t
		p = r
		n = cL
		goto a
	}
	s = cK
	goto U
a7:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(W)))
	e5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bp = e4
	aD = e9
	aE = e5
	aF = e6
	cs = e7
	ct = e8
	goto a8
n:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cJ
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cG
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bs
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	cK = 0
	goto m
a9:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bq = fg
	goto ba
bb:
	fi = m.G0
	br = fi - 16
	m.G0 = br
	cu = 12
	fj = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+cu)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+328)))
	aG = fl
	aH = br
	bs = br + cu
	goto bc
bd:
	cw = 1
	m.StepsLeft = b - 1
	fn = Fn4453(m, aG, aD, aE, cw, aF, bs)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cw {
		cG = aG
		cH = aE
		cI = aF
		cJ = 0
		goto n
	}
	B = fn
	goto be
bf:
	cB = aE
	cC = aF
	cD = aD
	goto bh
f:
	aJ = int32(uint32(cx-12) >> 2)
	bt = 127
	fr = base.B2i32(uint32(aJ) < uint32(bt))
	if uint32(aJ) < uint32(bt) {
		goto bn
	}
	cy = bt
bo:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = cy<<19 | 1610612736
	cz = fr
	cA = aJ
	goto bg
bn:
	cy = aJ
	goto bo
bi:
	cE = fp
	goto bj
bk:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bq == 1) != 0 {
		goto bp
	}
bq:
	goto bl
bp:
	m.StepsLeft = b - 1
	Fn4454(m, B)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fu = m.G1
	if fu == cF {
		cG = B
		cH = cB
		cI = cC
		cJ = cF
		goto n
	}
	goto bq
bm:
	m.G0 = aH + 16
	cK = B
	goto m
V:
	cM = s + 12
	dR = base.F64_convert_i32_s(u >> 1)
	*(*float64)(unsafe.Add(a, uint32(cM))) = dR
	aK = base.B2i32(s == 0)
	an = cM
	ac = dR
	goto W
X:
	if aK != 0 {
		aL = aK
		x = ac
		goto e
	}
	cN = s & 3
	if cN != 0 {
		aL = cN
		x = ac
		goto e
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bu = fI & 8
	if bu != 0 {
		aL = bu
		x = ac
		goto e
	}
	bv = bu
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8424(m, s)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = bv
		i = f
		j = s
		k = an
		l = c
		o = ac
		p = r
		n = 2
		goto a
	}
	goto aa
ab:
	cO = s + 12
	jK = *(*float64)(unsafe.Add(a, uint32(cO)))
	cP = cO
	dS = jK
	goto ac
ad:
	b0 = *(*float64)(unsafe.Add(a, uint32(f+12)))
	if base.F64_ne(b0, float64(0)) != 0 {
		goto br
	}
	if base.F64_eq(x, float64(0)) != 0 {
		b1 = x
		b2 = math.Float64frombits(uint64(0x7ff8000000000000))
		goto o
	}
	dT = base.F64_mul(x, base.F64_copysign(float64(1), b0))
	b1 = dT
	b2 = base.F64_mul(dT, math.Float64frombits(uint64(0x7ff0000000000000)))
o:
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cQ
	fN = *(*int32)(unsafe.Add(a, _consts[87]))
	aM = cQ
	ao = fN
	ba = b1
	au = b2
	goto ae
br:
	b1 = x
	b2 = base.F64_div(x, b0)
	goto o
af:
	bw = 0
	fP = m.G1
	if fP == 2 {
		goto bs
	}
	bx = aM
	aN = ao
	aO = 4
	aP = 20
	cR = bw
	cS = bw
bt:
	f0 = m.G1
	if f0 == 2 {
		goto bu
	}
	by = bw
bv:
	f7 = m.G1
	if f7 == 0 {
		goto bw
	}
	aQ = bx
	aR = cR
	bA = cS
bx:
	gc = m.G1
	cU = 0
	if base.B2i32(gc == cU)|base.B2i32(by == cU) != 0 {
		goto by
	}
	C = aQ
bz:
	gf = m.G1
	gg = m.G1
	if gg != 0 {
		goto bA
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if C&3 != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if aS&31 != 26 {
		goto g
	}
	if aS&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS & -131078
	cY = aS
	cZ = cW
bB:
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	c0 = cY
	c1 = cZ
	c2 = base.B2i32(gi&64 == 0)
bC:
	if c2 != 0 {
		goto bD
	}
	c3 = 1
bE:
	if c3 != 0 {
		goto bF
	}
bG:
	gl = m.G1
	if gl == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gw = m.G1
	if gw == 1 {
		h = aM
		i = ao
		j = s
		k = an
		l = c
		o = ba
		p = au
		n = 3
		goto a
	}
	q = c9
	goto ag
bs:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 24
	fT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(Y)))
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bx = fU
	aN = fZ
	aO = fV
	aP = fW
	cR = fX
	cS = fY
	goto bt
q:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = c8
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bA
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 24
	c9 = 0
	goto p
bu:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	by = f6
	goto bv
bw:
	f8 = m.G0
	bz = f8 - 16
	m.G0 = bz
	cT = 12
	f9 = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+cT)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+328)))
	aQ = gb
	aR = bz
	bA = bz + cT
	goto bx
by:
	cV = 1
	m.StepsLeft = b - 1
	gd = Fn4453(m, aQ, aN, aO, cV, aP, bA)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cV {
		c5 = aQ
		c6 = aO
		c7 = aP
		c8 = 0
		goto q
	}
	C = gd
	goto bz
bA:
	c0 = aO
	c1 = aP
	c2 = aN
	goto bC
g:
	aT = int32(uint32(cW-12) >> 2)
	bB = 127
	gh = base.B2i32(uint32(aT) < uint32(bB))
	if uint32(aT) < uint32(bB) {
		goto bI
	}
	cX = bB
bJ:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = cX<<19 | 1610612736
	cY = gh
	cZ = aT
	goto bB
bI:
	cX = aT
	goto bJ
bD:
	c3 = gf
	goto bE
bF:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(by == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn4454(m, C)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	gk = m.G1
	if gk == c4 {
		c5 = C
		c6 = c0
		c7 = c1
		c8 = c4
		goto q
	}
	goto bL
bH:
	m.G0 = aR + 16
	c9 = C
	goto p
ah:
	*(*float64)(unsafe.Add(a, uint32(q+12))) = au
	if q == 0 {
		g = q
		goto b
	}
	if q&3 != 0 {
		g = q
		goto b
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	da = gy & 8
	if da != 0 {
		g = q
		goto b
	}
	bC = da
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8424(m, q)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		h = bC
		i = ao
		j = q
		k = an
		l = c
		o = ba
		p = au
		n = 4
		goto a
	}
	goto ak
am:
	b3 = *(*float64)(unsafe.Add(a, uint32(D+12)))
	dc = base.F64_eq(b3, float64(0))
	if dc != 0 {
		bV = ap
		bW = D
		a9 = dc
		bX = aa
		bY = c
		b6 = b3
		b7 = ad
		goto j
	}
	ab = 1
	b4 = b3
	goto an
ao:
	m.StepsLeft = b - 1
	gE = Fn5905(m, ap, D, 47)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		h = ap
		i = D
		j = ab
		k = aa
		l = c
		o = b4
		p = ad
		n = 5
		goto a
	}
	bD = gE
	goto ap
aq:
	dV = *(*float64)(unsafe.Add(a, uint32(bD+12)))
	if base.F64_eq(dV, float64(0)) != 0 {
		g = ab
		goto b
	}
	U = base.F64_floor(dV)
	gH = base.B2i32(base.F64_lt(U, float64(1.073741824e+09)) == 0)
	if base.F64_lt(U, float64(1.073741824e+09)) == 0 {
		a1 = gH
		a2 = D
		a3 = ab
		a4 = aa
		av = U
		bd = ad
		goto i
	}
	gI = base.B2i32(base.F64_ge(U, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(U, float64(-1.073741824e+09)) == 0 {
		a1 = gI
		a2 = D
		a3 = ab
		a4 = aa
		av = U
		bd = ad
		goto i
	}
	dd = 1
	g = base.I32_trunc_sat_f64_s(U)<<(uint(dd)%32) | dd
	goto b
as:
	aW = bE
	goto at
au:
	bF = 0
	gL = m.G1
	if gL == 2 {
		goto bM
	}
	ar = aW
	de = bF
	df = bF
bN:
	gT = m.G1
	if gT == 2 {
		goto bO
	}
	dg = bF
bP:
	g0 = m.G1
	if g0 == 0 {
		goto bQ
	}
	aX = de
	aY = df
bR:
	g2 = m.G1
	di = 0
	if base.B2i32(g2 == di)|base.B2i32(dg == di) != 0 {
		goto bS
	}
	N = aX
bT:
	g5 = m.G1
	if g5 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hg = m.G1
	if hg == 1 {
		h = aW
		i = aq
		j = aU
		k = aV
		l = c
		o = bb
		p = bc
		n = 6
		goto a
	}
	aZ = dm
	goto av
bM:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	gR = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ar = gQ
	de = gR
	df = gS
	goto bN
bV:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = aY
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	dm = 0
	goto r
bO:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dg = gZ
	goto bP
bQ:
	dh = ar >> 31
	g1 = *(*int32)(unsafe.Add(a, _consts[18]))
	aX = g1
	aY = dh ^ ar - dh
	goto bR
bS:
	bH = 1
	m.StepsLeft = b - 1
	g3 = Fn3245(m, aX, bH, bH)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == bH {
		goto bV
	}
	N = g3
	goto bT
bU:
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if bI&16384 != 0 {
		goto bW
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aY
	dk = bI
	dl = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = dl
	if ar < 0 {
		goto bY
	}
bZ:
	dm = N
	goto r
bW:
	dj = bI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	dk = dj
	dl = aY
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(N))) = dk & -8193
	goto bZ
aw:
	hi = m.G1
	if hi == 2 {
		goto b0
	}
	a0 = aZ
	bK = aq
b1:
	hp = m.G1
	hq = m.G1
	if hq == 2 {
		goto b2
	}
	do = 0
b3:
	if base.B2i32(hp == 0)|base.B2i32(do == 0) != 0 {
		goto b4
	}
	dp = a0
b5:
	hz = m.G1
	if hz == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hJ = m.G1
	if hJ == 1 {
		h = aZ
		i = aq
		j = aU
		k = aV
		l = c
		o = bb
		p = bc
		n = 7
		goto a
	}
	bL = dr
	goto ax
b0:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(dn)))
	ho = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	a0 = hn
	bK = ho
	goto b1
b7:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a0
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = bK
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 8
	dr = 0
	goto s
b2:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	do = hw
	goto b3
b4:
	m.StepsLeft = b - 1
	hx = Fn3312(m, a0, bK, 47)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto b7
	}
	dp = hx
	goto b5
b6:
	dr = dp
	goto s
ay:
	ds = 0
	hM = m.G1
	if hM == 2 {
		goto b8
	}
	b5 = av
	bM = ds
b9:
	hS = m.G1
	if hS == 2 {
		goto ca
	}
	bN = ds
cb:
	hZ = m.G1
	du = 0
	if base.B2i32(hZ == du)|base.B2i32(bN == du) != 0 {
		goto cc
	}
	a5 = bM
cd:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(bN == 1) != 0 {
		goto ce
	}
	dw = a5
cf:
	h5 = m.G1
	if h5 == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ig = m.G1
	if ig == 1 {
		h = a1
		i = a2
		j = a3
		k = a4
		l = c
		o = av
		p = bd
		n = 8
		goto a
	}
	bO = dA
	goto az
b8:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 12
	hQ = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(hQ)))
	jL = *(*float64)(unsafe.Add(a, uint32(dt)))
	hR = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	b5 = jL
	bM = hR
	goto b9
u:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = dy
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*float64)(unsafe.Add(a, uint32(dz))) = b5
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = dx
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 12
	dA = 0
	goto t
ca:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	bN = hY
	goto cb
cc:
	m.StepsLeft = b - 1
	h0 = Fn3292(m, b5)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		dx = bM
		dy = 0
		goto u
	}
	a5 = h0
	goto cd
ce:
	m.StepsLeft = b - 1
	h3 = Fn3260(m, a5)
	a = m.M
	b = m.StepsLeft
	dv = 1
	h4 = m.G1
	if h4 == dv {
		dx = a5
		dy = dv
		goto u
	}
	dw = h3
	goto cf
cg:
	dA = dw
	goto t
aB:
	if O&-2 != 2 {
		S = O
		T = P
		w = Q
		E = R
		F = c
		H = ae
		I = af
		goto c
	}
	if Q != 47 {
		S = O
		T = P
		w = Q
		E = R
		F = c
		H = ae
		I = af
		goto c
	}
	if R != 15 {
		S = O
		T = P
		w = Q
		E = R
		F = c
		H = ae
		I = af
		goto c
	}
	goto aC
aD:
	ik = m.G1
	if ik == 2 {
		goto ch
	}
	v = P
	dB = J
	dC = J
ci:
	is = m.G1
	if is == 2 {
		goto cj
	}
	dD = J
ck:
	iz = m.G1
	if iz == 0 {
		goto cl
	}
	a6 = v
	bQ = dB
	bR = dC
cm:
	iD = m.G1
	dF = 0
	if base.B2i32(iD == dF)|base.B2i32(dD == dF) != 0 {
		goto cn
	}
	dH = a6
co:
	iG = m.G1
	if iG == 0 {
		dI = dH
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iQ = m.G1
	if iQ == 1 {
		h = O
		i = P
		j = Q
		k = R
		l = c
		o = ae
		p = af
		n = 9
		goto a
	}
	bT = dI
	goto aE
ch:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 12
	io = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(bP)))
	iq = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	v = ip
	dB = iq
	dC = ir
	goto ci
cp:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dG
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = a6
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bR
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 12
	dI = 0
	goto v
cj:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	dD = iy
	goto ck
cl:
	if v == 0 {
		goto w
	}
	if v&3 != 0 {
		goto w
	}
	as = v + 4
d:
	iA = *(*int32)(unsafe.Add(a, uint32(as)))
	iB = *(*int32)(unsafe.Add(a, uint32(v+16)))
	iC = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a6 = iC
	bQ = iA
	bR = iB
	goto cm
w:
	switch v {
	case 0:
		as = 18723716
		goto d
	default:
	case 2:
		goto cq
	case 6:
		goto cr
	}
	if v&1 != 0 {
		goto cs
	}
	dE = 18725212
ct:
	as = dE
	goto d
cr:
	as = 18723712
	goto d
cq:
	as = 18723708
	goto d
cs:
	dE = 18723644
	goto ct
cn:
	dG = 0
	m.StepsLeft = b - 1
	iE = Fn6886(m, bQ, bR, a6, dG)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto cp
	}
	dH = iE
	goto co
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	a7 = e + 12
	at = e + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5876(m, a7, at)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		h = a7
		i = at
		j = w
		k = E
		l = F
		o = H
		p = I
		n = 10
		goto a
	}
	goto aI
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = iX
	goto aK
aL:
	dJ = 1
	m.StepsLeft = b - 1
	iZ = Fn8618(m, a8, w, dJ, e)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == dJ {
		h = a8
		i = at
		j = w
		k = E
		l = F
		o = H
		p = I
		n = 11
		goto a
	}
	bU = iZ
	goto aM
aN:
	dK = 0
	i3 = m.G1
	if i3 == 2 {
		goto cu
	}
	dL = dK
cv:
	ja = m.G1
	if ja == 2 {
		goto cw
	}
	dM = dK
cx:
	jh = m.G1
	if jh == 0 {
		goto cy
	}
	bZ = dL
cz:
	jj = m.G1
	dN = 0
	if base.B2i32(jj == dN)|base.B2i32(dM == dN) != 0 {
		goto cA
	}
cB:
	jl = m.G1
	if jl == 0 {
		goto cC
	}
cD:
	jw = m.G1
	if jw == 1 {
		h = bV
		i = bW
		j = a9
		k = bX
		l = bY
		o = b6
		p = b7
		n = 12
		goto a
	}
	goto aO
cu:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	dL = i9
	goto cv
cE:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = dO
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	dP = 4
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + dP
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = bZ
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + dP
	goto cD
cw:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	dM = jg
	goto cx
cy:
	ji = *(*int32)(unsafe.Add(a, _consts[88]))
	bZ = ji
	goto cz
cA:
	dO = 0
	m.StepsLeft = b - 1
	Fn3986(m, bZ, 16950463, dO)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ds, dt, du, dv, dw, D, dx, dy, dz, dA, dB, dC, dD, dE, Z int32
	var c, A, bQ, ak, bR, T, aR, dF, dG, dH, dI, dJ, dK, dL, j, dM int32
	var dN, bS, al, U, dO, V, dP, bT, bU, dQ, dR, dS, dT, dU, dV, dW int32
	var J, dX, dY, dZ, d0, d1, d2, d3, bV, d4, bW, d5, d6, d7, bX, d8 int32
	var d9, bY, bZ, ea, eb, ec, ed, ee, ef, b0, eg, eh, ei, ej, ek, b1 int32
	var el, aa, em, aS, en, eo, am, aT, ep, b2, eq, er, E, aU, aV, es int32
	var b3, b4, ab, y, et, b5, an, b6, eu, b7, ev, ew, b8, b9, ca, ao int32
	var aW, ap, ex, cb, ey, ez, eA, eB, eC, cc, eD, aX, eE, eF, eG, eH int32
	var eI, eJ, eK, aY, eL, cd, eM, eN, aq, eO, eP, ce, eQ, cf, eR, cg int32
	var ch, eS, eT, eU, eV, eW, eX, ci, eY, eZ, e0, cj, e1, aZ, e2, h int32
	var ac, ar, e3, a0, ck, e4, cl, a1, g, e5, cm, cn, a2, e6, e7, e8 int32
	var a3, e9, a4, fa, co, ad, W, fb, cp, a5, fc, cq, fd, fe, ff, fg int32
	var fh, cr, fi, fj, a6, a7, fk, fl, fm, fn, fo, fp, fq, fr, cs, fs int32
	var ft, fu, fv, fw, fx, fy, fz, ct, fA, fB, fC, fD, fE, e, fF, fG int32
	var fH, d, fI, fJ, cu, cv, fK, a8, as, fL, cw, a9, fM, fN, fO, fP int32
	var fQ, ba, fR, fS, fT, N, cx, cy, fU, fV, fW, fX, fY, fZ, f0, bb int32
	var f1, f2, cz, bc, at, f3, f4, au, f5, cA, f6, f7, bd, f8, f9, av int32
	var ga, cB, gb, gc, be, gd, cC, cD, cE, cF, ge, gf, gg, gh, gi, gj int32
	var bf, gk, gl, gm, gn, gp, cG, gq, gr, gs, gt, gu, gv, gw, K, gx int32
	var gy, gz, gA, gB, gC, gD, cH, gE, cI, gF, gG, gH, cJ, gI, gJ, cK int32
	var cL, gK, gL, gM, gN, gO, gP, cM, gQ, gR, gS, gT, gU, cN, gV, X int32
	var gW, gX, cO, cP, gY, gZ, g0, bg, g1, aw, g2, cQ, g3, g4, g5, ae int32
	var g6, cR, bh, g7, g8, g9, ha, hb, bi, hc, hd, he, O, cS, cT, hf int32
	var hg, hh, hi, hj, hk, hl, bj, hm, hn, cU, bk, ax, ho, hp, ay, hq int32
	var cV, hr, hs, bl, ht, hu, az, hv, cW, hw, hx, bm, hy, cX, cY, cZ int32
	var c0, hz, hA, hB, hC, hD, hE, bn, hF, hG, hH, hI, hJ, aA, c1, bo int32
	var bp, hK, hL, hM, bq, br, hN, hO, hP, c2, hQ, hR, P, hS, hT, hU int32
	var hV, hW, hX, Q, hY, hZ, h0, h1, h2, h3, h4, bs, af, bt, aB, Y int32
	var aC, bu, h5, h6, h7, h8, h9, ia, ib, aD, ic, c3, bv, id, ie, ig int32
	var ih, ii, aE, ij, ik, il, im, aF, bw, bx, by, in, io, ip, iq, ir int32
	var is, it, iu, c4, c5, iv, iw, c6, ix, iy, iz, iA, iB, iC, iD, aG int32
	var iE, iF, iG, c7, iH, aH, iI, aI, iJ, bz, aJ, iK, bA, ag, iL, bB int32
	var c8, iM, iN, bC, c9, iO, iP, bD, da, iQ, iR, db, aK, bE, bF, dc int32
	var iS, iT, F, L, dd, de, iU, bG, x, aL, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, G, z, df, bH, i7, i8, i9, ja, jb, jc int32
	var dg, jd, je, bI, bJ, jf, jg, jh, ji, jj, jk, jl, jm, dh, jn, jo int32
	var jp, jq, jr, js, jt, ju, di, jv, jw, jx, dj, jy, jz, aM, jA, dk int32
	var jB, jC, jD, jE, jF, jG, dl, jH, jI, bK, bL, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, dm, jR, jS, jT, jU, jV, jW, jX, jY, dn, jZ, j0, j1 int32
	var j2, j3, bM, bN, bO, j4, j5, j6, j7, j8, j9, R, ka, kb, kc, do int32
	var kd, H, ke, kf, dp, dq, dr, k, l, i, n, o, kg, ah, aN, ai int32
	var aO, aP, kh, ki, kj, q, r, s, t, u, v, kk, kl, km, kn, ko int32
	var kp, I, kq, kr, ks int32
	var kt, S, B, aj, ku, bP, f, p, aQ, w float64
	_ = hP
	C = 0
	ds = m.G1
	if ds == 2 {
		goto H
	}
	Z = l0
	c = l1
	A = l2
	bQ = C
	ak = C
	bR = C
	T = C
	aR = C
	S = float64(0)
I:
	dF = m.G1
	if dF == 2 {
		goto J
	}
	j = C
K:
	dM = m.G1
	if dM == 0 {
		goto L
	}
	al = bQ
	U = bR
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	V = al
O:
	dP = m.G1
	bT = 0
	if base.B2i32(dP == bT)|base.B2i32(j == bT) != 0 {
		goto P
	}
	aa = Z
Q:
	em = m.G1
	if em == 0 {
		goto R
	}
	am = aa
	aT = ak
S:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(j == 1) != 0 {
		goto T
	}
U:
	er = m.G1
	if er == 0 {
		goto V
	}
	E = am
	aU = V
	aV = aT
j:
	es = m.G1
	if es == 0 {
		goto W
	}
	ab = aU
	y = aV
X:
	et = m.G1
	if et == 0 {
		goto Y
	}
	ao = E
	aW = ab
	ap = T
	aj = S
Z:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(j == 2) != 0 {
		goto aa
	}
	aZ = aW
ab:
	e2 = m.G1
	if e2 == 0 {
		k = ao
		l = c
		i = aZ
		n = y
		o = ap
		p = aj
		goto a
	}
	h = ao
	ac = aZ
	ar = ap
	f = aj
k:
	e3 = m.G1
	if e3 == 0 {
		goto ac
	}
	a1 = ac
	g = ar
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	a2 = a1
af:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(j == 3) != 0 {
		goto ag
	}
	a3 = a2
ah:
	e9 = m.G1
	if e9 == 0 {
		k = h
		l = c
		i = a3
		n = y
		o = g
		p = f
		goto a
	}
	a4 = a3
l:
	fa = m.G1
	if fa == 0 {
		goto ai
	}
	ad = a4
	W = y
aj:
	fb = m.G1
	if fb == 0 {
		goto ak
	}
	a5 = h
al:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 4) != 0 {
		goto am
	}
an:
	fE = m.G1
	if fE == 0 {
		goto ao
	}
	e = a5
ap:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(j == 5) != 0 {
		goto aq
	}
	d = W
ar:
	fI = m.G1
	if fI == 0 {
		goto as
	}
	as = ad
at:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 6) != 0 {
		goto au
	}
av:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(j == 7) != 0 {
		goto aw
	}
	X = as
ax:
	gW = m.G1
	gX = m.G1
	if gX != 0 {
		goto ay
	}
	cO = base.B2i32(X == 2)
az:
	if cO != 0 {
		goto aA
	}
	cP = 1
aB:
	if cP != 0 {
		goto aC
	}
	aw = X
aD:
	g2 = m.G1
	if A != 0 {
		goto aE
	}
	cQ = 1
aF:
	if cQ != 0 {
		goto aG
	}
	bq = c
	br = aw
aH:
	hN = m.G1
	if hN == 0 {
		goto aI
	}
	P = bq
aJ:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(j == 12) != 0 {
		goto aK
	}
	H = br
aL:
	ke = m.G1
	if ke == 0 {
		goto aM
	}
	dr = e
aN:
	k = dr
	l = P
	i = H
	n = d
	o = g
	p = f
a:
	kg = m.G1
	if kg == 0 {
		goto aO
	}
	ah = k
	aN = l
	ai = i
	aO = n
	aP = o
	aQ = p
f:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(j == 13) != 0 {
		goto aP
	}
aQ:
	kj = m.G1
	if kj == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 40
	dw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(D)+20))
	kt = *(*float64)(unsafe.Add(a, uint32(D)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Z = dx
	c = dE
	A = dy
	bQ = dz
	ak = dA
	bR = dB
	T = dC
	aR = dD
	S = kt
	goto I
b:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = v
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = U
	*(*float64)(unsafe.Add(a, uint32(I)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = aR
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 40
	m.StepsLeft = b
	return 0
J:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	j = dL
	goto K
L:
	dN = m.G0
	bS = dN - 16
	m.G0 = bS
	al = base.B2i32(c == 0)
	U = bS
	goto M
N:
	if al != 0 {
		E = Z
		aU = al
		aV = ak
		goto j
	}
	V = 2
	goto O
P:
	bU = 0
	dQ = m.G1
	if dQ == 2 {
		goto aS
	}
	J = Z
aT:
	dX = m.G1
	if dX == 2 {
		goto aU
	}
	bV = bU
aV:
	d4 = m.G1
	if d4 != 0 {
		goto aW
	}
	bW = base.B2i32(J == 0)
aX:
	d5 = m.G1
	if d5 == 0 {
		goto aY
	}
aZ:
	d7 = m.G1
	bX = 0
	if base.B2i32(d7 == bX)|base.B2i32(bV == bX) != 0 {
		goto a0
	}
	bY = J
a1:
	bZ = bY
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	el = m.G1
	if el == 1 {
		q = Z
		r = c
		s = V
		t = ak
		u = T
		w = S
		v = 0
		goto b
	}
	aa = b1
	goto Q
aS:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	J = dW
	goto aT
a4:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + b0
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = J
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + b0
	b1 = 0
	goto m
aU:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bV = d3
	goto aV
aW:
	bW = bU
	goto aX
aY:
	if bW != 0 {
		goto n
	}
	if J&3 != 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if d6&31 == 5 {
		bZ = J
		goto a2
	}
n:
	goto aZ
a0:
	m.StepsLeft = b - 1
	d8 = Fn6089(m, J, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto a4
	}
	bY = d8
	goto a1
a3:
	b1 = bZ
	goto m
R:
	aS = base.B2i32(aa != 2)
	if aa != 2 {
		E = aa
		aU = V
		aV = aS
		goto j
	}
	en = base.B2i32(A == 0)
	if A == 0 {
		k = en
		l = c
		i = V
		n = aS
		o = T
		p = S
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, _consts[11]))
	am = eo
	aT = aS
	goto S
T:
	m.StepsLeft = b - 1
	Fn3986(m, am, 16867323, 0)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eq = m.G1
	if eq == b2 {
		q = am
		r = c
		s = V
		t = aT
		u = T
		w = S
		v = b2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	b3 = 0
	b4 = base.B2i32(E == b3)
	ab = b4
	y = b4 | base.B2i32(E&3 != b3)
	goto X
Y:
	if y != 0 {
		h = E
		ac = ab
		ar = T
		f = S
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	an = base.B2i32(b5&31 != 4)
	if b5&31 != 4 {
		h = E
		ac = ab
		ar = an
		f = S
		goto k
	}
	B = *(*float64)(unsafe.Add(a, uint32(E+12)))
	if A == 0 {
		goto a5
	}
	b7 = ab
a6:
	ev = base.B2i32(base.F64_lt(B, float64(1.073741824e+09)) == 0)
	if base.F64_lt(B, float64(1.073741824e+09)) == 0 {
		ca = ev
		goto o
	}
	ew = base.B2i32(base.F64_ge(B, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(B, float64(-1.073741824e+09)) == 0 {
		ca = ew
		goto o
	}
	b8 = 1
	b9 = base.I32_trunc_sat_f64_s(B) << (uint(b8) % 32)
	k = b9
	l = c
	i = b9 | b8
	n = y
	o = an
	p = B
	goto a
a5:
	b6 = 2
	eu = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(B)&9223372036854775807))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(B)&9223372036854775807) {
		k = eu
		l = c
		i = b6
		n = y
		o = an
		p = B
		goto a
	}
	b7 = b6
	goto a6
o:
	ao = ca
	aW = b7
	ap = an
	aj = B
	goto Z
aa:
	cb = 0
	ey = m.G1
	if ey == 2 {
		goto a7
	}
	bP = aj
	aX = cb
a8:
	eE = m.G1
	if eE == 2 {
		goto a9
	}
	aY = cb
ba:
	eL = m.G1
	cd = 0
	if base.B2i32(eL == cd)|base.B2i32(aY == cd) != 0 {
		goto bb
	}
	aq = aX
bc:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aY == 1) != 0 {
		goto bd
	}
	cf = aq
be:
	eR = m.G1
	if eR == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e1 = m.G1
	if e1 == 1 {
		q = ao
		r = c
		s = aW
		t = y
		u = ap
		w = aj
		v = 2
		goto b
	}
	aZ = cj
	goto ab
a7:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(eC)))
	ku = *(*float64)(unsafe.Add(a, uint32(cc)))
	eD = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	bP = ku
	aX = eD
	goto a8
q:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ch
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*float64)(unsafe.Add(a, uint32(ci))) = bP
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = cg
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	cj = 0
	goto p
a9:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aY = eK
	goto ba
bb:
	m.StepsLeft = b - 1
	eM = Fn3292(m, bP)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		cg = aX
		ch = 0
		goto q
	}
	aq = eM
	goto bc
bd:
	m.StepsLeft = b - 1
	eP = Fn3260(m, aq)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eQ = m.G1
	if eQ == ce {
		cg = aq
		ch = ce
		goto q
	}
	cf = eP
	goto be
bf:
	cj = cf
	goto p
ac:
	if h&1 != 0 {
		goto bg
	}
	a0 = int32(uint32(h&2)>>1) | ac
	if a0 != 0 {
		cl = ac
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	e4 = base.B2i32(ck&31 != 10)
	if ck&31 != 10 {
		cl = e4
		goto r
	}
	k = h
	l = c
	i = h
	n = y
	o = a0
	p = f
	goto a
bg:
	k = h
	l = c
	i = h
	n = y
	o = ar
	p = f
	goto a
r:
	a1 = cl
	g = a0
	goto ad
ae:
	if y != 0 {
		a4 = a1
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	cn = base.B2i32(cm&31 != 5)
	if cm&31 != 5 {
		a4 = cn
		goto l
	}
	a2 = cn
	goto af
ag:
	m.StepsLeft = b - 1
	e7 = Fn3278(m, h, c, A)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		q = h
		r = c
		s = a2
		t = y
		u = g
		w = f
		v = 3
		goto b
	}
	a3 = e7
	goto ah
ai:
	co = 2
	ad = co
	W = base.B2i32(h != co)
	goto aj
ak:
	if W != 0 {
		e = h
		goto ap
	}
	cp = base.B2i32(A == 0)
	if A == 0 {
		k = cp
		l = c
		i = ad
		n = W
		o = g
		p = f
		goto a
	}
	a5 = cp
	goto al
am:
	cq = 2
	fd = m.G1
	if fd == cq {
		goto bh
	}
	a6 = cq
	a7 = 16829581
bi:
	fk = m.G1
	fl = m.G1
	if fl == 2 {
		goto bj
	}
	cs = 0
bk:
	if base.B2i32(fk == 0)|base.B2i32(cs == 0) != 0 {
		goto bl
	}
bm:
	ft = m.G1
	if ft == 0 {
		goto bn
	}
bo:
	fD = m.G1
	if fD == 1 {
		q = a5
		r = c
		s = ad
		t = W
		u = g
		w = f
		v = 4
		goto b
	}
	goto an
bh:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 8
	fh = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(cr)))
	fj = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	a6 = fi
	a7 = fj
	goto bi
bp:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = a6
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = a7
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	goto bo
bj:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cs = fr
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4030(m, a6, a7, 16787813)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bp
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	fG = Fn4141(m, 3394, e, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		q = e
		r = c
		s = ad
		t = W
		u = g
		w = f
		v = 5
		goto b
	}
	d = fG
	goto ar
as:
	if d&1 != 0 {
		goto bq
	}
	fJ = base.B2i32(d == 0)
	if d == 0 {
		a8 = fJ
		goto g
	}
	cu = d & 2
	if cu != 0 {
		a8 = cu
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	fK = base.B2i32(cv&31 != 10)
	if cv&31 != 10 {
		a8 = fK
		goto g
	}
	k = e
	l = c
	i = d
	n = d
	o = g
	p = f
	goto a
bq:
	k = e
	l = c
	i = d
	n = d
	o = g
	p = f
	goto a
g:
	as = a8
	goto at
au:
	cw = 2
	a9 = 0
	fM = m.G1
	if fM == cw {
		goto br
	}
	N = cw
	cx = a9
	cy = a9
bs:
	fU = m.G1
	if fU == 2 {
		goto bt
	}
	bb = a9
bu:
	f1 = m.G1
	if f1 == 0 {
		goto bv
	}
	bc = cx
	at = cy
bw:
	f3 = m.G1
	if f3 == 0 {
		goto bx
	}
	au = bc
by:
	f5 = m.G1
	cA = 0
	if base.B2i32(f5 == cA)|base.B2i32(bb == cA) != 0 {
		goto bz
	}
	bd = au
bA:
	f8 = m.G1
	if f8 == 0 {
		goto bB
	}
	av = N
bC:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(bb == 1) != 0 {
		goto bD
	}
bE:
	gc = m.G1
	if gc == 0 {
		goto bF
	}
	be = av
s:
	gd = m.G1
	if gd == 0 {
		goto bG
	}
t:
	gn = m.G1
	if gn == 1 {
		q = e
		r = c
		s = as
		t = d
		u = g
		w = f
		v = 6
		goto b
	}
	goto av
br:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(ba)))
	fS = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	N = fR
	cx = fT
	cy = fS
	goto bs
u:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cF
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cD
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = at
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	goto t
bt:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bb = f0
	goto bu
bv:
	f2 = m.G0
	cz = f2 - 16
	m.G0 = cz
	bc = base.B2i32(N == 2)
	at = cz
	goto bw
bx:
	if bc != 0 {
		be = N
		goto s
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[89]))
	au = f4
	goto by
bz:
	m.StepsLeft = b - 1
	f6 = Fn6068(m, N, au)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		cD = N
		cE = au
		cF = 0
		goto u
	}
	bd = f6
	goto bA
bB:
	if bd != 0 {
		be = N
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[90]))
	av = f9
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn3986(m, av, 16985760, 0)
	a = m.M
	b = m.StepsLeft
	cB = 1
	gb = m.G1
	if gb == cB {
		cD = av
		cE = bd
		cF = cB
		goto u
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	cC = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(cC+76))) = be
	m.G0 = at + 16
	goto t
aw:
	cG = 0
	gq = m.G1
	if gq == 2 {
		goto bH
	}
	K = e
bI:
	gx = m.G1
	if gx == 2 {
		goto bJ
	}
	cH = cG
bK:
	gE = m.G1
	if gE != 0 {
		goto bL
	}
	cI = base.B2i32(K == 0)
bM:
	gF = m.G1
	if gF == 0 {
		goto bN
	}
bO:
	gH = m.G1
	cJ = 0
	if base.B2i32(gH == cJ)|base.B2i32(cH == cJ) != 0 {
		goto bP
	}
	cK = K
bQ:
	cL = cK
bR:
	gK = m.G1
	if gK == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gV = m.G1
	if gV == 1 {
		q = e
		r = c
		s = as
		t = d
		u = g
		w = f
		v = 7
		goto b
	}
	X = cN
	goto ax
bH:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	K = gw
	goto bI
bT:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + cM
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = K
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + cM
	cN = 0
	goto v
bJ:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	cH = gD
	goto bK
bL:
	cI = cG
	goto bM
bN:
	if cI != 0 {
		goto w
	}
	if K&3 != 0 {
		goto w
	}
	gG = *(*int32)(unsafe.Add(a, uint32(K)))
	if gG&31 == 5 {
		cL = K
		goto bR
	}
w:
	goto bO
bP:
	m.StepsLeft = b - 1
	gI = Fn6089(m, K, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto bT
	}
	cK = gI
	goto bQ
bS:
	cN = cL
	goto v
ay:
	cO = aR
	goto az
aA:
	cP = gW
	goto aB
aC:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(j == 8) != 0 {
		goto bU
	}
	bg = X
bV:
	g1 = m.G1
	if g1 == 0 {
		k = e
		l = c
		i = bg
		n = d
		o = g
		p = f
		goto a
	}
	aw = bg
	goto aD
bU:
	m.StepsLeft = b - 1
	gZ = Fn3278(m, X, c, A)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		q = e
		r = c
		s = X
		t = d
		u = g
		w = f
		v = 8
		goto b
	}
	bg = gZ
	goto bV
aE:
	cQ = g2
	goto aF
aG:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(j == 9) != 0 {
		goto bW
	}
	ae = aw
bX:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(j == 10) != 0 {
		goto bY
	}
bZ:
	hJ = m.G1
	if hJ == 0 {
		goto b0
	}
	bo = c
	bp = ae
b1:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(j == 11) != 0 {
		goto b2
	}
b3:
	hM = m.G1
	if hM == 0 {
		goto b4
	}
	bq = bo
	br = bp
	goto aH
bW:
	m.StepsLeft = b - 1
	g4 = Fn4141(m, 3395, e, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		q = e
		r = c
		s = aw
		t = d
		u = g
		w = f
		v = 9
		goto b
	}
	ae = g4
	goto bX
bY:
	cR = 2
	bh = 0
	g7 = m.G1
	if g7 == cR {
		goto b5
	}
	O = cR
	cS = bh
	cT = bh
b6:
	hf = m.G1
	if hf == 2 {
		goto b7
	}
	bj = bh
b8:
	hm = m.G1
	if hm == 0 {
		goto b9
	}
	bk = cS
	ax = cT
ca:
	ho = m.G1
	if ho == 0 {
		goto cb
	}
	ay = bk
cc:
	hq = m.G1
	cV = 0
	if base.B2i32(hq == cV)|base.B2i32(bj == cV) != 0 {
		goto cd
	}
	bl = ay
ce:
	ht = m.G1
	if ht == 0 {
		goto cf
	}
	az = O
cg:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(bj == 1) != 0 {
		goto ch
	}
ci:
	hx = m.G1
	if hx == 0 {
		goto cj
	}
	bm = az
x:
	hy = m.G1
	if hy == 0 {
		goto ck
	}
y:
	hI = m.G1
	if hI == 1 {
		q = e
		r = c
		s = ae
		t = d
		u = g
		w = f
		v = 10
		goto b
	}
	goto bZ
b5:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 12
	hb = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bi)))
	hd = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	he = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	O = hc
	cS = he
	cT = hd
	goto b6
z:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = c0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cY
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ax
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	goto y
b7:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	bj = hl
	goto b8
b9:
	hn = m.G0
	cU = hn - 16
	m.G0 = cU
	bk = base.B2i32(O == 2)
	ax = cU
	goto ca
cb:
	if bk != 0 {
		bm = O
		goto x
	}
	hp = *(*int32)(unsafe.Add(a, _consts[89]))
	ay = hp
	goto cc
cd:
	m.StepsLeft = b - 1
	hr = Fn6068(m, O, ay)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		cY = O
		cZ = ay
		c0 = 0
		goto z
	}
	bl = hr
	goto ce
cf:
	if bl != 0 {
		bm = O
		goto x
	}
	hu = *(*int32)(unsafe.Add(a, _consts[90]))
	az = hu
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn3986(m, az, 16985760, 0)
	a = m.M
	b = m.StepsLeft
	cW = 1
	hw = m.G1
	if hw == cW {
		cY = az
		cZ = bl
		c0 = cW
		goto z
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(cX+76))) = bm
	m.G0 = ax + 16
	goto y
b0:
	if ae != 2 {
		k = e
		l = c
		i = ae
		n = d
		o = g
		p = f
		goto a
	}
	aA = 2
	c1 = base.B2i32(d == aA)
	if d == aA {
		k = e
		l = c1
		i = aA
		n = d
		o = g
		p = f
		goto a
	}
	bo = c1
	bp = aA
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn4033(m, e, 16829581, 16789382, d)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		q = e
		r = bo
		s = bp
		t = d
		u = g
		w = f
		v = 11
		goto b
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if g != 0 {
		goto cl
	}
	hO = *(*int32)(unsafe.Add(a, uint32(e)))
	if hO&31 == 10 {
		k = e
		l = bq
		i = e
		n = d
		o = g
		p = f
		goto a
	}
cl:
	hP = 18726768
	c2 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c2
	hQ = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	hR = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = hR
	P = hQ
	goto aJ
aK:
	hT = m.G1
	if hT == 2 {
		goto cm
	}
	bs = C
	af = e
	bt = C
	aB = -1
	Y = 3489
	aC = 16829581
	bu = 1
cn:
	h5 = m.G1
	if h5 == 2 {
		goto co
	}
	aD = C
cp:
	ic = m.G1
	c3 = 0
	if base.B2i32(ic == c3)|base.B2i32(aD == c3) != 0 {
		goto cq
	}
	aH = bs
cr:
	iI = m.G1
	if iI != 0 {
		goto cs
	}
	aI = base.B2i32(aH != 10)
ct:
	iJ = m.G1
	if iJ == 0 {
		goto cu
	}
	bH = aH
cv:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(aD == 1) != 0 {
		goto cw
	}
cx:
	jz = m.G1
	if jz == 0 {
		goto cy
	}
	aM = bH
A:
	jA = m.G1
	if jA == 0 {
		do = aM
		goto B
	}
	dk = aM
cz:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(aD == 2) != 0 {
		goto cA
	}
cB:
	j3 = m.G1
	if j3 == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kd = m.G1
	if kd == 1 {
		q = e
		r = P
		s = br
		t = d
		u = g
		w = f
		v = 12
		goto b
	}
	H = do
	goto aL
cm:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 28
	hX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(Q)))
	hZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bs = h4
	af = hY
	bt = h2
	aB = h1
	Y = hZ
	aC = h3
	bu = h0
	goto cn
h:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = bO
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(R))) = af
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = bN
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 28
	do = 0
	goto B
co:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	aD = ib
	goto cp
cq:
	bv = 0
	id = m.G1
	if id == 2 {
		goto cD
	}
	aF = af
	bw = Y
	bx = bv
	by = bv
cE:
	in = m.G1
	io = m.G1
	if io == 2 {
		goto cF
	}
	c4 = bv
cG:
	if base.B2i32(in == 0)|base.B2i32(c4 == 0) != 0 {
		goto cH
	}
	c6 = aF
cI:
	ix = m.G1
	if ix == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	iH = m.G1
	if iH == 1 {
		bM = bs
		bN = bt
		bO = 0
		goto h
	}
	aH = c7
	goto cr
cD:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 16
	ii = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	ik = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	il = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	im = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = ij
	bw = ik
	bx = il
	by = im
	goto cE
cK:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = c5
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = by
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 16
	c7 = 0
	goto C
cF:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	c4 = iu
	goto cG
cH:
	c5 = 0
	m.StepsLeft = b - 1
	iv = Fn8630(m, aF, bw, bx, by, 10, c5)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto cK
	}
	c6 = iv
	goto cI
cJ:
	c7 = c6
	goto C
cs:
	aI = bt
	goto ct
cu:
	if aI != 0 {
		aM = aH
		goto A
	}
	bz = 2
	if bu == 0 {
		aM = bz
		goto A
	}
	if aB < 0 {
		goto cL
	}
	df = aB
cM:
	if uint32(df) <= 6 {
		dk = bz
		goto cz
	}
	bH = bz
	goto cv
cL:
	aJ = 0
	iK = m.G0
	bA = iK - 16
	if 174 < uint32(Y) {
		goto cN
	}
	ag = Y
cO:
	if ag == 0 {
		F = aJ
		goto e
	}
	iL = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(iL) <= uint32(ag) {
		F = aJ
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = bB
	c8 = bB + 20
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bB+16))))
	if iM&1 == 0 {
		goto cP
	}
	bC = c8
cQ:
	c9 = int32(uint32(ag) >> 9)
	iO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if uint32(iO) <= uint32(c9) {
		aK = aJ
		goto D
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(iP+c9<<2)))
	if bD == 0 {
		aK = aJ
		goto D
	}
	da = bD + 20
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(bD+16))))
	if iQ&1 != 0 {
		goto cR
	}
	iR = *(*int32)(unsafe.Add(a, uint32(da)))
	db = iR
cS:
	aK = db + ag&511<<3 + 8
D:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bA + 12
	bE = 0
	if aK == bE {
		F = bE
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if bF == 0 {
		F = bE
		goto e
	}
	dc = bF + 16
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	if iS&32 == 0 {
		F = dc
		goto e
	}
	iT = *(*int32)(unsafe.Add(a, uint32(dc)))
	F = iT
e:
	L = 12
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if dd != 116 {
		goto cT
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if de != 111 {
		goto cU
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	bG = 95 - iU
E:
	if bG != 0 {
		G = L
		goto d
	}
	x = F + 3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aL == 105 {
		goto cV
	}
	switch aL - 97 {
	case 0:
		goto cW
	default:
		G = L
	case 5:
		goto F
	case 7:
		goto cX
	case 15:
		goto cY
	case 17:
		goto G
	case 18:
		goto cZ
	}
d:
	z = G
c:
	df = z
	goto cM
cN:
	ag = int32(uint32(Y) >> 4)
	goto cO
cP:
	iN = *(*int32)(unsafe.Add(a, uint32(c8)))
	bC = iN
	goto cQ
cR:
	db = da
	goto cS
cT:
	bG = 116 - dd
	goto E
cU:
	bG = 111 - de
	goto E
G:
	m.StepsLeft = b - 1
	i6 = Fn9828(m, 17976536, x)
	a = m.M
	b = m.StepsLeft
	if i6 != 0 {
		G = L
		goto d
	}
	G = 11
	goto d
F:
	m.StepsLeft = b - 1
	i5 = Fn9828(m, 17976528, x)
	a = m.M
	b = m.StepsLeft
	if i5 != 0 {
		G = L
		goto d
	}
	z = 10
	goto c
i:
	if aL == 105 {
		goto c0
	}
	switch aL - 102 {
	case 0:
		goto F
	default:
		G = L
		goto d
	case 12:
		goto G
	}
c1:
	m.StepsLeft = b - 1
	i3 = Fn9828(m, 17976512, x)
	a = m.M
	b = m.StepsLeft
	if i3 != 0 {
		goto i
	}
	z = 8
	goto c
c2:
	m.StepsLeft = b - 1
	i2 = Fn9828(m, 17976504, x)
	a = m.M
	b = m.StepsLeft
	if i2 != 0 {
		goto i
	}
	z = 7
	goto c
c3:
	m.StepsLeft = b - 1
	i1 = Fn9828(m, 17976496, x)
	a = m.M
	b = m.StepsLeft
	if i1 != 0 {
		goto i
	}
	z = 6
	goto c
cV:
	m.StepsLeft = b - 1
	iV = Fn9828(m, 17976448, x)
	a = m.M
	b = m.StepsLeft
	if iV != 0 {
		goto c3
	}
	z = 0
	goto c
cY:
	m.StepsLeft = b - 1
	i0 = Fn9828(m, 17976488, x)
	a = m.M
	b = m.StepsLeft
	if i0 != 0 {
		G = L
		goto d
	}
	z = 5
	goto c
cX:
	m.StepsLeft = b - 1
	iZ = Fn9828(m, 17976480, x)
	a = m.M
	b = m.StepsLeft
	if iZ != 0 {
		G = L
		goto d
	}
	z = 4
	goto c
cZ:
	m.StepsLeft = b - 1
	iX = Fn9828(m, 17976464, x)
	a = m.M
	b = m.StepsLeft
	if iX == 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	iY = Fn9828(m, 17976472, x)
	a = m.M
	b = m.StepsLeft
	if iY != 0 {
		goto c1
	}
	z = 3
	goto c
cW:
	m.StepsLeft = b - 1
	iW = Fn9828(m, 17976456, x)
	a = m.M
	b = m.StepsLeft
	if iW != 0 {
		goto c2
	}
	z = 1
	goto c
c4:
	z = 2
	goto c
c0:
	m.StepsLeft = b - 1
	i4 = Fn9828(m, 17976520, x)
	a = m.M
	b = m.StepsLeft
	if i4 != 0 {
		G = L
		goto d
	}
	z = 9
	goto c
cw:
	i8 = m.G1
	if i8 == 2 {
		goto c5
	}
	bI = af
	bJ = aC
c6:
	jf = m.G1
	jg = m.G1
	if jg == 2 {
		goto c7
	}
	dh = 0
c8:
	if base.B2i32(jf == 0)|base.B2i32(dh == 0) != 0 {
		goto c9
	}
da:
	jo = m.G1
	if jo == 0 {
		goto db
	}
dc:
	dj = 1
	jy = m.G1
	if jy == dj {
		bM = bH
		bN = aI
		bO = dj
		goto h
	}
	goto cx
c5:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 8
	jc = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(dg)))
	je = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	bI = jd
	bJ = je
	goto c6
dd:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bI
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = bJ
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	goto dc
c7:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	dh = jm
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn4030(m, bI, bJ, 16787813)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto dd
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	jC = m.G1
	if jC == 2 {
		goto de
	}
	bK = af
	bL = aC
df:
	jJ = m.G1
	jK = m.G1
	if jK == 2 {
		goto dg
	}
	dm = 0
dh:
	if base.B2i32(jJ == 0)|base.B2i32(dm == 0) != 0 {
		goto di
	}
dj:
	jS = m.G1
	if jS == 0 {
		goto dk
	}
dl:
	j2 = m.G1
	if j2 == 1 {
		bM = dk
		bN = aI
		bO = 2
		goto h
	}
	goto cB
de:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 8
	jG = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(dl)))
	jI = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	bK = jH
	bL = jI
	goto df
dm:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = 0
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bK
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = bL
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 8
	goto dl
dg:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	dm = jQ
	goto dh
di:
	m.StepsLeft = b - 1
	Fn4030(m, bK, bL, 16863023)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto dm
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	if H&1 == 0 {
		goto dn
	}
do:
	dp = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dp
	dq = dp + 8
	*(*int32)(unsafe.Add(a, uint32(dq))) = P
	dr = dq
	goto aN
dn:
	if H == 0 {
		ah = e
		aN = P
		ai = H
		aO = d
		aP = g
		aQ = f
		goto f
	}
	if H&2 != 0 {
		ah = e
		aN = P
		ai = H
		aO = d
		aP = g
		aQ = f
		goto f
	}
	kf = *(*int32)(unsafe.Add(a, uint32(H)))
	if kf&31 != 10 {
		ah = e
		aN = P
		ai = H
		aO = d
		aP = g
		aQ = f
		goto f
	}
	goto do
aO:
	m.G0 = U + 16
	m.StepsLeft = b
	return i
aP:
	m.StepsLeft = b - 1
	Fn4033(m, ah, 16829581, 16855634, ai)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		q = ah
		r = aN
		s = ai
		t = aO
		u = aP
		w = aQ
		v = 13
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ea, eb, ec, ed, ee, e, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, cm, v, p, Z, q, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, eu, ev, ew, ex, ey, ez, eA, r, eB, eC, cx int32
	var bi, d, eD, N, eE, ai, ay, eF, cy, eG, cz, w, eH, cA, cB, i int32
	var cC, cD, az, cE, cF, eI, cG, aa, eJ, aA, eK, cH, bj, eL, aB, bk int32
	var cI, f, O, aC, s, h, U, P, aj, aD, eM, aE, ak, eN, eO, aF int32
	var eP, cJ, eQ, eR, aG, eS, eT, cK, cL, cM, bl, aH, aI, eU, eV, aJ int32
	var eW, eX, cN, eY, bm, cO, eZ, cP, bn, c, n, k, o, e0, bo, e1 int32
	var cQ, cR, aK, e2, cS, j, Q, aL, t, e3, V, e4, e5, e6, e7, e8 int32
	var e9, cT, fa, fb, aM, bp, fc, fd, fe, ff, fg, fh, fi, fj, cU, fk int32
	var fl, cV, fm, fn, fo, fp, fq, fr, fs, cW, ft, fu, fv, cX, fw, u int32
	var fx, al, aN, fy, fz, cY, cZ, c0, bq, aO, aP, fA, c1, fB, fC, br int32
	var fD, ab, aQ, ac, ad, c2, fE, fF, W, ae, fG, aR, fH, fI, fJ, fK int32
	var fL, aS, fM, fN, fO, fP, aT, bs, bt, c3, fQ, fR, fS, fT, fU, fV int32
	var fW, c4, fX, fY, fZ, bu, bv, f0, c5, f1, f2, c6, f3, f4, f5, f6 int32
	var f7, f8, f9, aU, ga, gb, gc, c7, gd, am, ge, c8, gf, aV, gg, gh int32
	var gi, gj, gk, bw, gl, gm, gn, c9, bx, by, gp, aW, gq, gr, gs, gt int32
	var gu, gv, gw, bz, gx, da, gy, gz, bA, gA, db, bB, bC, gB, gC, gD int32
	var gE, gF, aX, gG, gH, dc, gI, dd, de, gJ, df, dg, dh, di, gK, gL int32
	var gM, gN, gO, gP, bD, gQ, gR, gS, dj, gT, aY, gU, dk, X, an, R int32
	var ao, ap, S, gV, aq, af, ar, dl, bE, bF, dm, dn, gW, do, bG, dp int32
	var dq, dr, bH, bI, ag, ah, ds, gX, dt, du, dv, gY, dw, dx, dy, gZ int32
	var dz, dA, dB, g0, dC, dD, dE, bJ, aZ, bK, bL, dF, g1, dG, bM, bN int32
	var a0, dH, dI, g2, dJ, bO, a1, a2, a3, a4, a5, g3, dK, g4, g5, g6 int32
	var g7, g8, a6, g9, ha, hb, hc, bP, bQ, as, dL, hd, he, hf, hg, hh int32
	var hi, hj, dM, hk, hl, bR, bS, hm, dN, hn, ho, dO, hp, hq, hr, hs int32
	var ht, hu, hv, a7, hw, hx, hy, dP, hz, bT, hA, at, bU, bV, a8, bW int32
	var bX, bY, bZ, b0, hB, a9, hC, dQ, hD, hE, hF, hG, hH, ba, hI, hJ int32
	var hK, hL, b1, b2, bb, dR, hM, hN, hO, hP, hQ, hR, hS, dS, hT, hU int32
	var b3, b4, hV, dT, hW, hX, hY, hZ, h0, h1, h2, h3, h4, bc, h5, h6 int32
	var h7, h8, dU, dV, dW, b5, dX, dY, dZ, d0, d1, h9, au, ia, ib, ic int32
	var id, ie, av, ig, ih, ii, ij, ik, T, b6, d2, b7, b8, il, im, in int32
	var io, ip, iq, ir, bd, is, it, b9, Y, iu, d3, iv, iw, be, ix, d4 int32
	var ca, bf, iy, iz, d5, iA, d6, iB, iC, iD, d7, iE, bg, bh, aw, iF int32
	var cb, iG, iH, cc, iI, cd, ce, d8, iJ, iK, cf, cg, iL, d9, iM, iN int32
	var iO, ch, ci, cj, ck, cl, iP, iQ, iR, iS, iT, iU, ax, iV, iW, iX int32
	var iY, iZ, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, i0, i1, i2, i3, i4, i5, g, i6, i7, i8 int32
	_, _ = hW, iM
	l = 0
	ea = m.G1
	if ea == 2 {
		goto q
	}
	cm = l0
	v = l1
	p = l2
	Z = l3
	q = l4
	cn = l
	co = l
	cp = l
	cq = l
	cr = l
	cs = l
	ct = l
	cu = l
	cv = l
	cw = l
r:
	eu = m.G1
	if eu == 2 {
		goto s
	}
	r = l
t:
	eB = m.G1
	if eB == 0 {
		goto u
	}
	bi = cm
	d = cr
v:
	eD = m.G1
	if eD == 0 {
		goto w
	}
	f = bi
	O = cn
	aC = co
	s = cp
	h = cq
	U = cs
	P = ct
	aj = cu
	aD = cv
x:
	eM = m.G1
	if eM == 0 {
		goto y
	}
	aE = aC
	ak = cw
z:
	eN = m.G1
	if eN == 0 {
		goto A
	}
	aF = aE
B:
	eP = m.G1
	cJ = 0
	if base.B2i32(eP == cJ)|base.B2i32(r == cJ) != 0 {
		goto C
	}
	aG = U
D:
	eS = m.G1
	if eS != 0 {
		goto E
	}
	eT = base.B2i32(uint32(s) < uint32(aG))
	if uint32(s) < uint32(aG) {
		goto F
	}
	cK = 17012653
G:
	cL = eT
	cM = cK
H:
	bl = cL
	aH = aG
	aI = cM
I:
	eU = m.G1
	if eU == 0 {
		goto J
	}
	aJ = bl
K:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(r == 1) != 0 {
		goto L
	}
	bm = P
M:
	if uint32(bm) < uint32(h) {
		goto N
	}
	cO = 17012653
O:
	eZ = m.G1
	if eZ != 0 {
		goto P
	}
	cP = cO
Q:
	bn = aJ
	c = aH
	n = bm
	k = aI
	o = cP
g:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	j = p
	Q = Z
	aL = bn
	t = s
S:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	V = aj
U:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
	u = q
W:
	fx = m.G1
	if fx == 0 {
		goto X
	}
	bq = v
	aO = O
	aP = aL
Y:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(r == 3) != 0 {
		goto Z
	}
	br = bq
aa:
	fD = m.G1
	if fD == 0 {
		X = br
		an = Q
		R = u
		ao = aO
		ap = aP
		S = V
		goto b
	}
	ab = br
	aQ = u
	ac = aO
	ad = aP
	c2 = V
ab:
	fE = m.G1
	if fE == 0 {
		goto ac
	}
	W = Q
	ae = c2
ad:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(r == 4) != 0 {
		goto ae
	}
	am = aQ
af:
	ge = m.G1
	if ab != 0 {
		goto ag
	}
	c8 = 1
ah:
	if c8 == 0 {
		X = ab
		an = W
		R = am
		ao = ac
		ap = ad
		S = ae
		goto b
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(r == 5) != 0 {
		goto ai
	}
	aY = ab
aj:
	gU = m.G1
	if gU == 0 {
		goto ak
	}
	dk = ae
al:
	X = aY
	an = W
	R = am
	ao = ac
	ap = ad
	S = dk
b:
	gV = m.G1
	if gV == 0 {
		goto am
	}
	bO = f
	a1 = an
	a2 = ao
	a3 = ap
	a4 = t
	a5 = h
an:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(r == 6) != 0 {
		goto ao
	}
	bT = bO
ap:
	hA = m.G1
	if hA == 0 {
		goto aq
	}
	at = bT
	bU = X
	bV = a1
	a8 = R
	bW = a2
	bX = a3
	bY = a4
	bZ = a5
	b0 = S
ar:
	hB = m.G1
	if hB == 0 {
		goto as
	}
	a9 = at
at:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(r == 7) != 0 {
		goto au
	}
av:
	dU = a9
	dV = bU
	dW = bV
	b5 = a8
	dX = bW
	dY = bX
	dZ = bY
	d0 = bZ
	d1 = b0
aw:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(r == 8) != 0 {
		goto ax
	}
c:
	iZ = m.G1
	if iZ == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
q:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 60
	ee = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+24))
	el = *(*int32)(unsafe.Add(a, uint32(e)+28))
	em = *(*int32)(unsafe.Add(a, uint32(e)+32))
	en = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	er = *(*int32)(unsafe.Add(a, uint32(e)+52))
	es = *(*int32)(unsafe.Add(a, uint32(e)+56))
	et = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = ef
	v = et
	p = eg
	Z = eh
	q = ei
	cn = ej
	co = ek
	cp = el
	cq = em
	cr = en
	cs = ep
	ct = eo
	cu = eq
	cv = er
	cw = es
	goto r
a:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = L
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = K
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 60
	m.StepsLeft = b
	return
s:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	r = eA
	goto t
u:
	eC = m.G0
	cx = eC + -64
	m.G0 = cx
	bi = base.B2i32(p == 0)
	d = cx
	goto v
w:
	if bi != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(q+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ai = N + eE
	if uint32(ai) <= uint32(N) {
		w = ai
		goto d
	}
	ay = ai - 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if eF != 10 {
		w = ai
		goto d
	}
	if uint32(ay) <= uint32(N) {
		goto aA
	}
	cy = ai - 2
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if eG == 13 {
		goto aB
	}
	cz = ay
aC:
	w = cz
d:
	eH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if eH != Z {
		goto aD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cA < w-N {
		goto aE
	}
	cB = w
aF:
	i = cB
aG:
	cC = 30
	if cC < i-N {
		goto aH
	}
	cD = N
aI:
	az = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = i + az
	if uint32(cE) <= uint32(cD) {
		goto aK
	}
	cF = az - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cF+i))))
	if eI != 10 {
		az = cF
		goto aJ
	}
aK:
	cG = 30
	if cG < w-i {
		goto aL
	}
	aa = w
aM:
	eJ = base.B2i32(uint32(aa) <= uint32(i))
	if uint32(aa) <= uint32(i) {
		aB = i
		bk = eJ
		goto h
	}
	aA = i
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cH = eK - 10
	switch cH {
	case 0, 3:
		aB = aA
		bk = cH
		goto h
	default:
	}
	bj = aA + 1
	eL = base.B2i32(bj != aa)
	if bj != aa {
		aA = bj
		goto aN
	}
	aB = aa
	bk = eL
h:
	cI = aB - i - az
	f = i
	O = cI
	aC = base.B2i32(5 <= cI)
	s = N
	h = w
	U = cE
	P = aB
	aj = bk
	aD = 17012653
	goto x
aA:
	w = ay
	goto d
aB:
	cz = cy
	goto aC
aD:
	i = w
	goto aG
aE:
	cB = N + cA
	goto aF
aH:
	cD = i - cC
	goto aI
aL:
	aa = i + cG
	goto aM
y:
	if aC != 0 {
		aE = base.B2i32(uint32(s) < uint32(U))
		ak = 17012653
		goto z
	}
	bn = aC
	c = U
	n = P
	k = aD
	o = 17012653
	goto g
A:
	if aE == 0 {
		bl = aE
		aH = U
		aI = 17012653
		goto I
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aF = eO
	goto B
C:
	m.StepsLeft = b - 1
	eQ = Fn7098(m, aF, s, U, f)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		x = f
		y = v
		z = p
		A = Z
		B = q
		C = O
		D = aF
		E = s
		F = h
		G = U
		H = P
		I = aj
		J = aD
		K = ak
		L = 0
		goto a
	}
	aG = eQ
	goto D
E:
	cL = aF
	cM = aD
	goto H
F:
	cK = 16956521
	goto G
J:
	if uint32(h) <= uint32(P) {
		bn = bl
		c = aH
		n = P
		k = aI
		o = ak
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aJ = eV
	goto K
L:
	m.StepsLeft = b - 1
	eX = Fn7098(m, aJ, f, P, h)
	a = m.M
	b = m.StepsLeft
	cN = 1
	eY = m.G1
	if eY == cN {
		x = f
		y = v
		z = p
		A = Z
		B = q
		C = O
		D = aJ
		E = s
		F = h
		G = aH
		H = P
		I = aj
		J = aI
		K = ak
		L = cN
		goto a
	}
	bm = eX
	goto M
N:
	cO = 16956521
	goto O
P:
	cP = ak
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z == bo {
		goto aO
	}
	aK = s
aP:
	if O <= 4 {
		goto aQ
	}
aR:
	if uint32(aK) < uint32(c) {
		goto aS
	}
	cS = aK
aT:
	j = cS
	Q = base.B2i32(v&-3 == 0)
	aL = bo
	t = aK
	goto S
aO:
	e1 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cQ = s + e1
	if uint32(f) < uint32(cQ) {
		goto aU
	}
	cR = cQ
aV:
	aK = cR
	goto aP
aU:
	cR = f
	goto aV
aQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bo == e2 {
		goto c
	}
	goto aR
aS:
	cS = c
	goto aT
T:
	if Q != 0 {
		ab = v
		aQ = q
		ac = O
		ad = aL
		c2 = aj
		goto ab
	}
	V = 0
	goto U
V:
	e5 = m.G1
	if e5 == 2 {
		goto aW
	}
	aM = v
	bp = 3601
aX:
	fc = m.G1
	fd = m.G1
	if fd == 2 {
		goto aY
	}
	cU = 0
aZ:
	if base.B2i32(fc == 0)|base.B2i32(cU == 0) != 0 {
		goto a0
	}
	cV = aM
a1:
	fm = m.G1
	if fm == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fw = m.G1
	if fw == 1 {
		x = f
		y = v
		z = j
		A = Q
		B = q
		C = O
		D = aL
		E = t
		F = h
		G = c
		H = n
		I = V
		J = k
		K = o
		L = 2
		goto a
	}
	u = cX
	goto W
aW:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(cT)))
	fb = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	aM = fa
	bp = fb
	goto aX
a3:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aM
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = bp
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	cX = 0
	goto i
aY:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cU = fj
	goto aZ
a0:
	m.StepsLeft = b - 1
	fk = Fn8478(m, aM, bp, 2)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto a3
	}
	cV = fk
	goto a1
a2:
	cX = cV
	goto i
X:
	al = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if al <= 0 {
		X = v
		an = Q
		R = u
		ao = O
		ap = al
		S = V
		goto b
	}
	aN = u + 16
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if fy&32 != 0 {
		goto a4
	}
	cY = aN
a5:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+al-1))))
	c0 = base.B2i32(cZ == 10)
	if cZ == 10 {
		X = c0
		an = Q
		R = u
		ao = aN
		ap = al
		S = V
		goto b
	}
	bq = c0
	aO = aN
	aP = al
	goto Y
a4:
	fz = *(*int32)(unsafe.Add(a, uint32(aN)))
	cY = fz
	goto a5
Z:
	c1 = 1
	m.StepsLeft = b - 1
	fB = Fn7558(m, u, 17012650, c1)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == c1 {
		x = f
		y = bq
		z = j
		A = Q
		B = u
		C = aO
		D = aP
		E = t
		F = h
		G = c
		H = n
		I = V
		J = k
		K = o
		L = 3
		goto a
	}
	br = fB
	goto aa
ac:
	fF = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	W = fF
	ae = 0
	goto ad
ae:
	aR = 0
	fH = m.G1
	if fH == 2 {
		goto a6
	}
	aT = aR
	bs = aR
	bt = W
	c3 = aR
a7:
	fQ = m.G1
	if fQ == 2 {
		goto a8
	}
	c4 = aR
a9:
	fX = m.G1
	if fX == 0 {
		goto ba
	}
	bu = bt
	bv = c3
bb:
	f0 = m.G1
	c5 = 0
	if base.B2i32(f0 == c5)|base.B2i32(c4 == c5) != 0 {
		goto bc
	}
	c6 = aT
bd:
	f3 = m.G1
	if f3 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gd = m.G1
	if gd == 1 {
		x = f
		y = ab
		z = j
		A = W
		B = aQ
		C = ac
		D = ad
		E = t
		F = h
		G = c
		H = n
		I = ae
		J = k
		K = o
		L = 4
		goto a
	}
	am = c7
	goto af
a6:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 16
	fL = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(aS)))
	fN = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = fM
	bs = fN
	bt = fO
	c3 = fP
	goto a7
bf:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bv
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	c7 = 0
	goto j
a8:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	c4 = fW
	goto a9
ba:
	fY = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	fZ = Fn3557(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = fZ
	bv = fY
	goto bb
bc:
	m.StepsLeft = b - 1
	f1 = Fn7545(m, bv, aT, bs, bu)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bf
	}
	c6 = f1
	goto bd
be:
	c7 = c6
	goto j
ag:
	c8 = ge
	goto ah
ai:
	aV = 0
	gg = m.G1
	if gg == 2 {
		goto bg
	}
	c9 = aV
	bx = aV
	by = aV
bh:
	gp = m.G1
	if gp != 0 {
		goto bi
	}
	aW = 0
bj:
	gq = m.G1
	if gq == 2 {
		goto bk
	}
	bz = aV
bl:
	gx = m.G1
	da = 0
	if base.B2i32(gx == da)|base.B2i32(bz == da) != 0 {
		goto bm
	}
	bA = bx
bn:
	gA = m.G1
	if gA == 0 {
		goto bo
	}
	bB = bA
	bC = by
bp:
	gB = m.G1
	if gB == 0 {
		goto bq
	}
	aX = aW
br:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bz == 1) != 0 {
		goto bs
	}
	dd = aX
bt:
	de = dd
bu:
	gJ = m.G1
	if gJ == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gT = m.G1
	if gT == 1 {
		x = f
		y = ab
		z = j
		A = W
		B = am
		C = ac
		D = ad
		E = t
		F = h
		G = c
		H = n
		I = ae
		J = k
		K = o
		L = 5
		goto a
	}
	aY = dj
	goto aj
bg:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 12
	gk = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(bw)))
	gm = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	c9 = gl
	bx = gn
	by = gm
	goto bh
l:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = di
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = df
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dh
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	dj = 0
	goto k
bi:
	aW = c9
	goto bj
bk:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bz = gw
	goto bl
bm:
	m.StepsLeft = b - 1
	gy = Fn6641(m)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		df = aW
		dg = bx
		dh = by
		di = 0
		goto l
	}
	bA = gy
	goto bn
bo:
	db = *(*int32)(unsafe.Add(a, _consts[93]))
	bB = base.B2i32(bA == db)
	bC = db
	goto bp
bq:
	if bB == 0 {
		goto bw
	}
bx:
	gE = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	gF = Fn9799(m, gE)
	a = m.M
	b = m.StepsLeft
	aX = gF
	goto br
bw:
	gC = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+8)))
	if 0 <= gD {
		de = aW
		goto bu
	}
	goto bx
bs:
	m.StepsLeft = b - 1
	gH = Fn9726(m, aX)
	a = m.M
	b = m.StepsLeft
	dc = 1
	gI = m.G1
	if gI == dc {
		df = aX
		dg = bB
		dh = bC
		di = dc
		goto l
	}
	dd = gH
	goto bt
bv:
	dj = de
	goto k
ak:
	if aY != 0 {
		at = f
		bU = aY
		bV = W
		a8 = am
		bW = ac
		bX = ad
		bY = t
		bZ = h
		b0 = ae
		goto ar
	}
	dk = 1
	goto al
am:
	if uint32(f) < uint32(h) {
		goto by
	}
	aq = h
bz:
	af = d - (aq-c+17)&-16
	m.G0 = af
	if uint32(j) <= uint32(c) {
		aZ = af
		bK = c
		bL = t
		goto m
	}
	if uint32(t) < uint32(c) {
		goto bA
	}
	ar = t
bB:
	dl = (ar - c) & 3
	if dl != 0 {
		goto bC
	}
	bH = af
	bI = c
bD:
	if 4294967292 < uint32(c-ar) {
		aZ = bH
		bK = bI
		bL = ar
		goto m
	}
	ag = bH
	ah = bI
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = 9
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if gX == ds {
		goto bF
	}
	dt = 32
bG:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dt)
	du = 1
	dv = 9
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(ah+du))))
	if gY == dv {
		goto bH
	}
	dw = 32
bI:
	*(*uint8)(unsafe.Add(a, uint32(ag+du))) = uint8(dw)
	dx = 2
	dy = 9
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+dx))))
	if gZ == dy {
		goto bJ
	}
	dz = 32
bK:
	*(*uint8)(unsafe.Add(a, uint32(ag+dx))) = uint8(dz)
	dA = 3
	dB = 9
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+dA))))
	if g0 == dB {
		goto bL
	}
	dC = 32
bM:
	*(*uint8)(unsafe.Add(a, uint32(ag+dA))) = uint8(dC)
	dD = 4
	dE = ag + dD
	bJ = ah + dD
	if uint32(bJ) < uint32(j) {
		ag = dE
		ah = bJ
		goto bE
	}
	aZ = dE
	bK = bJ
	bL = ar
m:
	dF = n - c
	g1 = 94
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(g1)
	dG = 1
	bM = aZ + dG
	bN = bK + dG
	if uint32(bN) < uint32(aq) {
		goto bN
	}
	dH = bN
	dI = bM
bO:
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(g2)
	*(*int32)(unsafe.Add(a, uint32(d+20))) = af
	dJ = d + 16
	*(*int32)(unsafe.Add(a, uint32(dJ))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	bO = dJ
	a1 = aq
	a2 = dH
	a3 = dF
	a4 = bL
	a5 = af
	goto an
by:
	aq = f
	goto bz
bA:
	ar = c
	goto bB
bC:
	bE = af
	bF = c
	dm = dl
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 9
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if gW == dn {
		goto bQ
	}
	do = 32
bR:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(do)
	bG = 1
	dp = bE + bG
	dq = bF + bG
	dr = dm - bG
	if dr != 0 {
		bE = dp
		bF = dq
		dm = dr
		goto bP
	}
	bH = dp
	bI = dq
	goto bD
bQ:
	do = dn
	goto bR
bF:
	dt = ds
	goto bG
bH:
	dw = dv
	goto bI
bJ:
	dz = dy
	goto bK
bL:
	dC = dB
	goto bM
bN:
	a0 = aq - bN
	if a0 != 0 {
		goto bS
	}
bT:
	dH = a0
	dI = bM + a0
	goto bO
bS:
	base.MemoryFill(m, bM, int32(126), a0)
	goto bT
ao:
	dK = 0
	g4 = m.G1
	if g4 == 2 {
		goto bU
	}
	bP = R
	bQ = 16998672
	as = d
	dL = dK
bV:
	hd = m.G1
	if hd == 2 {
		goto bW
	}
	dM = dK
bX:
	hk = m.G1
	if hk == 0 {
		goto bY
	}
	bS = dL
bZ:
	hm = m.G1
	dN = 0
	if base.B2i32(hm == dN)|base.B2i32(dM == dN) != 0 {
		goto b0
	}
	dO = as
b1:
	hp = m.G1
	if hp == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hz = m.G1
	if hz == 1 {
		x = bO
		y = X
		z = j
		A = a1
		B = R
		C = a2
		D = a3
		E = a4
		F = a5
		G = c
		H = n
		I = S
		J = k
		K = o
		L = 6
		goto a
	}
	bT = dP
	goto ap
bU:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 16
	g8 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ha = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bP = g9
	bQ = ha
	as = hb
	dL = hc
	goto bV
b3:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bP
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bS
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	dP = 0
	goto n
bW:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	dM = hj
	goto bX
bY:
	hl = m.G0
	bR = hl - 16
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = as
	bS = bR
	goto bZ
b0:
	m.StepsLeft = b - 1
	hn = Fn7433(m, bP, bQ, as)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		goto b3
	}
	dO = hn
	goto b1
b2:
	m.G0 = bS + 16
	dP = dO
	goto n
aq:
	if S == 0 {
		goto c
	}
	dU = bT
	dV = X
	dW = a1
	b5 = R
	dX = a2
	dY = a3
	dZ = a4
	d0 = a5
	d1 = S
	goto aw
as:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = o
	*(*int32)(unsafe.Add(a, uint32(d+56))) = at
	*(*int32)(unsafe.Add(a, uint32(d+52))) = n - at
	*(*int32)(unsafe.Add(a, uint32(d+48))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = at - j
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j - c
	a9 = d + 32
	goto at
au:
	dQ = 0
	hD = m.G1
	if hD == 2 {
		goto b4
	}
	b1 = a8
	b2 = 16998687
	bb = a9
	dR = dQ
b5:
	hM = m.G1
	if hM == 2 {
		goto b6
	}
	dS = dQ
b7:
	hT = m.G1
	if hT == 0 {
		goto b8
	}
	b4 = dR
b9:
	hV = m.G1
	dT = 0
	if base.B2i32(hV == dT)|base.B2i32(dS == dT) != 0 {
		goto ca
	}
cb:
	hY = m.G1
	if hY == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h8 = m.G1
	if h8 == 1 {
		x = a9
		y = bU
		z = j
		A = bV
		B = a8
		C = bW
		D = bX
		E = bY
		F = bZ
		G = c
		H = n
		I = b0
		J = k
		K = o
		L = 7
		goto a
	}
	goto av
b4:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(ba)))
	hJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	b1 = hI
	b2 = hJ
	bb = hK
	dR = hL
	goto b5
cd:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = b1
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = b4
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 16
	goto o
b6:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	dS = hS
	goto b7
b8:
	hU = m.G0
	b3 = hU - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = bb
	b4 = b3
	goto b9
ca:
	m.StepsLeft = b - 1
	hW = Fn7433(m, b1, b2, bb)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cd
	}
	goto cb
cc:
	m.G0 = b4 + 16
	goto o
ax:
	au = 0
	ia = m.G1
	if ia == 2 {
		goto ce
	}
	T = b5
	b6 = au
	d2 = au
	b7 = au
	b8 = au
cf:
	il = m.G1
	if il == 2 {
		goto cg
	}
	bd = au
ch:
	is = m.G1
	if is == 0 {
		goto ci
	}
	Y = d2
cj:
	iu = m.G1
	d3 = 0
	if base.B2i32(iu == d3)|base.B2i32(bd == d3) != 0 {
		goto ck
	}
	be = b6
cl:
	ix = m.G1
	if ix == 0 {
		goto cm
	}
	ca = b7
	bf = b8
cn:
	iy = m.G1
	if iy == 0 {
		goto co
	}
	bg = T
	bh = be
	aw = ca
cp:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(bd == 1) != 0 {
		goto cq
	}
	cc = bg
cr:
	iI = m.G1
	if iI == 0 {
		goto cs
	}
	cd = cc
	ce = bh
	d8 = aw
ct:
	iJ = m.G1
	if iJ == 0 {
		goto cu
	}
	cf = cd
	cg = d8
cv:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(bd == 2) != 0 {
		goto cw
	}
e:
	iO = m.G1
	if iO == 0 {
		goto cx
	}
p:
	iY = m.G1
	if iY == 1 {
		x = dU
		y = dV
		z = j
		A = dW
		B = b5
		C = dX
		D = dY
		E = dZ
		F = d0
		G = c
		H = n
		I = d1
		J = k
		K = o
		L = 8
		goto a
	}
	goto c
ce:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 20
	ie = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(av)))
	ih = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ik = *(*int32)(unsafe.Add(a, uint32(av)+8))
	T = ig
	b6 = ik
	d2 = ih
	b7 = ii
	b8 = ij
	goto cf
f:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = cl
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ch
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = ck
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 20
	goto p
cg:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	bd = ir
	goto ch
ci:
	it = m.G0
	b9 = it - 16
	m.G0 = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = T
	Y = b9
	goto cj
ck:
	m.StepsLeft = b - 1
	iv = Fn6641(m)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		ch = T
		ci = b6
		cj = b7
		ck = b8
		cl = 0
		goto f
	}
	be = iv
	goto cl
cm:
	d4 = *(*int32)(unsafe.Add(a, _consts[93]))
	ca = d4
	bf = base.B2i32(be == d4)
	goto cn
co:
	if bf == 0 {
		goto cy
	}
cz:
	d6 = T + 16
	iB = *(*int32)(unsafe.Add(a, uint32(T+12)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if iC&32 != 0 {
		goto cA
	}
	d7 = d6
cB:
	iE = *(*int32)(unsafe.Add(a, _consts[94]))
	bg = iE
	bh = d7
	aw = iB
	goto cp
cy:
	iz = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	d5 = *(*int32)(unsafe.Add(a, uint32(iz+8)))
	iA = base.B2i32(0 <= d5)
	if 0 <= d5 {
		cd = T
		ce = be
		d8 = iA
		goto ct
	}
	goto cz
cA:
	iD = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = iD
	goto cB
cq:
	cb = 1
	m.StepsLeft = b - 1
	iG = Fn9807(m, bh, cb, aw, bg)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == cb {
		ch = bg
		ci = bh
		cj = aw
		ck = bf
		cl = cb
		goto f
	}
	cc = iG
	goto cr
cs:
	if uint32(aw) <= uint32(cc) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = Y + 8
	goto e
cu:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cd
	iK = *(*int32)(unsafe.Add(a, _consts[82]))
	cf = iK
	cg = Y + 12
	goto cv
cw:
	d9 = 1
	m.StepsLeft = b - 1
	iM = Fn8705(m, ce, cf, d9, cg)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == d9 {
		ch = cf
		ci = ce
		cj = cg
		ck = bf
		cl = 2
		goto f
	}
	goto e
cx:
	m.G0 = Y + 16
	goto p
ay:
	m.G0 = d - -64
	goto az
}
func Fn6400(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, em, en, eo, ep, eq, x, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, ai, g, K, b3, bb, L, bc, I, b4, S, bd, J, eD int32
	var eE, eF, eG, eH, eI, eJ, h, eK, eL, b5, eM, aj, C, eN, b6, eO int32
	var eP, eQ, eR, eS, b7, eT, eU, ak, be, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, b8, e3, e4, b9, e5, e6, e7, e8, e9, fa, fb, ca, fc, fd, fe int32
	var cb, ff, c, fg, fh, fi, bf, fj, fk, al, bg, d, fl, am, fm, T int32
	var fn, fo, fp, fq, fr, an, fs, ft, fu, fv, ao, cc, cd, ce, fw, fx int32
	var fy, fz, fA, fB, fC, cf, fD, fE, bh, cg, ch, ci, cj, ck, fF, ap int32
	var fG, cl, aq, cm, ar, fH, cn, fI, co, cp, cq, cr, cs, fJ, bi, bj int32
	var fK, ct, fL, fM, fN, fO, fP, fQ, fR, fS, as, fT, fU, fV, cu, fW int32
	var bk, fX, fY, N, fZ, f0, bl, f1, f2, f3, f4, f5, at, f6, f7, f8 int32
	var f9, bm, au, cv, cw, ga, gb, gc, gd, ge, gf, gg, cx, gh, gi, bn int32
	var bo, av, gj, cy, gk, gl, cz, gm, gn, cA, gp, gq, gr, gs, gt, gu int32
	var aw, gv, gw, gx, cB, gy, cC, e, gz, gA, ax, gB, gC, bp, gD, cD int32
	var gE, ay, gF, gG, cE, gH, cF, y, O, cG, az, gI, E, cH, aA, gJ int32
	var aB, gK, gL, cI, bq, gM, br, cJ, gN, gO, cK, bs, gP, bt, cL, gQ int32
	var bu, cM, U, bv, gR, cN, bw, gS, cO, cP, gT, cQ, bx, cR, cS, aC int32
	var gU, cT, cU, by, aD, bz, cV, cW, cX, V, W, X, Y, Z, aa, bA int32
	var bB, bC, bD, bE, aE, gV, cY, gW, ab, bF, aF, F, B, v, gX, gY int32
	var gZ, w, g0, cZ, g1, g2, g3, g4, g5, g6, g7, aG, g8, g9, ha, hb int32
	var hc, hd, he, hf, c0, c1, hg, hh, c2, hi, hj, hk, hl, hm, hn, c3 int32
	var ho, hp, hq, hr, hs, c4, ht, f, hu, hv, hw, bG, hx, hy, hz, c5 int32
	var hA, aH, hB, c6, hC, bH, bI, hD, hE, ac, hF, hG, hH, hI, hJ, hK int32
	var hL, hM, aI, hN, hO, hP, hQ, hR, hS, hT, hU, c7, hV, hW, hX, hY int32
	var hZ, h0, h1, c8, h2, h3, h4, h5, h6, c9, h7, da, h8, h9, ad, aJ int32
	var ia, db, ib, bJ, ic, id, ie, ig, ih, dc, ii, ij, dd, bK, ik, il int32
	var im, in, io, ip, iq, bL, ir, is, aK, it, de, iu, iv, D, iw, ix int32
	var bM, iy, iz, df, iA, iB, iC, dg, dh, di, iD, iE, iF, iG, iH, iI int32
	var dj, iJ, iK, iL, dk, iM, P, iN, dl, dm, i, iO, iP, aL, iQ, aM int32
	var iR, ae, iS, iT, iU, iV, iW, aN, iX, iY, iZ, i0, aO, dn, do, dp int32
	var i1, i2, i3, i4, i5, i6, i7, dq, i8, i9, bN, dr, ds, dt, du, dv int32
	var ja, aP, jb, dw, aQ, dx, aR, jc, dy, jd, dz, dA, dB, dC, dD, je int32
	var bO, bP, jf, dE, jg, jh, ji, jj, jk, jl, jm, jn, aS, jo, jp, jq int32
	var jr, aT, js, jt, Q, ju, dF, jv, jw, jx, jy, jz, jA, jB, jC, aU int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, dG, jL, jM, jN, jO, jP, jQ, jR int32
	var dH, jS, jT, jU, jV, jW, dI, jX, bQ, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, dJ, j6, j7, R, dK, j8, af, dL, aV, dM, dN, dO, j9, ka, G int32
	var aW, kb, kc, dP, kd, bR, bS, ke, bT, dQ, kf, dR, dS, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, dT, bU, ag, kp, kq, kr, dU, ks, dV, dW int32
	var aX, kt, ku, bV, kv, dX, kw, dY, bW, H, aY, aZ, a0, a1, kx, ky int32
	var a2, kz, a3, kA, ah, kB, kC, kD, kE, kF, a4, kG, kH, kI, kJ, a5 int32
	var dZ, d0, d1, kK, kL, kM, kN, kO, kP, kQ, d2, kR, kS, bX, d3, d4 int32
	var d5, d6, d7, kT, a6, kU, d8, a7, d9, a8, kV, ea, kW, eb, ec, ed int32
	var ee, ef, kX, bY, bZ, kY, eg, kZ, k0, k1, k2, k3, k4, k5, k6, a9 int32
	var k7, k8, k9, la, eh, lb, ei, lc, ld, b0, b1, le, lf, lg, lh, li int32
	var ba, lj, lk, b2, ll, ej, lm, j, k, l, n, o, p, q, r, s int32
	var t, u, ln, lo, lp, lq, lr, ls, z, lt, lu, lv int32
	var ek, el int64
	_ = iz
	A = 0
	em = m.G1
	if em == 2 {
		goto D
	}
	ai = l0
	g = l1
	K = A
	b3 = A
	bb = A
	L = A
	bc = A
	I = A
	b4 = A
	S = A
	bd = A
	J = A
E:
	eD = m.G1
	if eD == 2 {
		goto F
	}
	h = A
G:
	eK = m.G1
	if eK == 0 {
		goto H
	}
	aj = b3
	C = b4
I:
	eN = m.G1
	b6 = 0
	if base.B2i32(eN == b6)|base.B2i32(h == b6) != 0 {
		goto J
	}
	c = bc
K:
	fg = m.G1
	if fg == 0 {
		goto L
	}
	al = aj
	bg = bb
	d = bd
M:
	fl = m.G1
	if fl == 0 {
		goto N
	}
	am = al
O:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
Q:
	bk = am
R:
	fX = m.G1
	if fX == 0 {
		goto S
	}
	N = bg
T:
	fZ = m.G1
	if fZ|N != 0 {
		goto U
	}
	e = 2
V:
	gz = m.G1
	if gz == 0 {
		goto W
	}
	ay = bk
X:
	gF = m.G1
	if gF == 0 {
		goto Y
	}
	bA = K
	bB = ay
	bC = N
	bD = L
	bE = I
	aE = J
Z:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
ab:
	ab = bA
	bF = bB
	aF = bC
	F = bD
	B = bE
	v = aE
ac:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	w = bF
ae:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
	f = aF
ag:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	bG = ab
ai:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(h == 7) != 0 {
		goto aj
	}
	c5 = bG
ak:
	hA = m.G1
	if hA != 0 {
		goto al
	}
	aH = base.B2i32(f == 0)
am:
	hB = m.G1
	if hB == 0 {
		goto an
	}
	bI = aH
ao:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
aq:
	ac = bI
d:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(h == 9) != 0 {
		goto ar
	}
	da = ac
as:
	h8 = m.G1
	if h8 == 0 {
		goto at
	}
	ad = da
	aJ = F
au:
	ia = m.G1
	if ad != 0 {
		goto av
	}
	db = 1
aw:
	if db != 0 {
		goto ax
	}
	dm = ad
	i = aJ
ay:
	iO = m.G1
	if iO == 0 {
		goto az
	}
	aL = dm
aA:
	iQ = m.G1
	if iQ == 0 {
		goto aB
	}
	aM = aL
aC:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(h == 11) != 0 {
		goto aD
	}
aE:
	aT = aM
aF:
	js = m.G1
	if js == 0 {
		goto aG
	}
	Q = B
aH:
	ju = m.G1
	if Q != 0 {
		goto aI
	}
	dF = 1
aJ:
	if dF != 0 {
		goto aK
	}
	bU = aT
	ag = Q
aL:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(h == 14) != 0 {
		goto aM
	}
	dU = bU
aN:
	ks = m.G1
	if ks == 0 {
		goto aO
	}
	dY = dU
aP:
	bW = dY
	H = w
	aY = f
	aZ = i
	a0 = ag
	a1 = v
f:
	kx = m.G1
	if kx == 0 {
		goto aQ
	}
	a2 = bW
aR:
	kz = m.G1
	if kz == 0 {
		goto aS
	}
	a3 = a2
aT:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(h == 15) != 0 {
		goto aU
	}
aV:
	eh = a3
aW:
	lb = m.G1
	if lb == 0 {
		goto aX
	}
	b0 = g
	b1 = aY
aY:
	le = m.G1
	if le == 0 {
		goto aZ
	}
a0:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(h == 16) != 0 {
		goto a1
	}
b:
	lh = m.G1
	if lh == 0 {
		goto a2
	}
a3:
	m.StepsLeft = b
	return
D:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 48
	eq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(x)))
	es = *(*int32)(unsafe.Add(a, uint32(x)+8))
	et = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(x)+36))
	eA = *(*int32)(unsafe.Add(a, uint32(x)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(x)+44))
	eC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ai = er
	g = eC
	K = et
	b3 = es
	bb = eu
	L = ev
	bc = ew
	I = ex
	b4 = ey
	S = ez
	bd = eA
	J = eB
	goto E
a:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = u
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = t
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 48
	m.StepsLeft = b
	return
F:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	h = eJ
	goto G
H:
	eL = m.G0
	b5 = eL - 16
	m.G0 = b5
	eM = *(*int32)(unsafe.Add(a, _consts[95]))
	aj = eM
	C = b5
	goto I
J:
	eO = m.G1
	if eO == 2 {
		goto a4
	}
	ak = ai
	be = aj
a5:
	eV = m.G1
	eW = m.G1
	if eW == 2 {
		goto a6
	}
	b8 = 0
a7:
	if base.B2i32(eV == 0)|base.B2i32(b8 == 0) != 0 {
		goto a8
	}
	b9 = ak
a9:
	e5 = m.G1
	if e5 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ff = m.G1
	if ff == 1 {
		j = g
		k = K
		l = aj
		n = bb
		o = L
		p = bc
		q = I
		r = S
		s = bd
		t = J
		u = 0
		goto a
	}
	c = cb
	goto K
a4:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 8
	eS = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(b7)))
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ak = eT
	be = eU
	goto a5
bb:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ak
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = be
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	cb = 0
	goto g
a6:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	b8 = e2
	goto a7
a8:
	m.StepsLeft = b - 1
	e3 = Fn8478(m, ak, be, 2)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bb
	}
	b9 = e3
	goto a9
ba:
	cb = b9
	goto g
L:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fh&32 != 0 {
		goto bc
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bf = fi
bd:
	fj = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	fk = *(*int32)(unsafe.Add(a, _consts[80]))
	al = fk
	bg = bf
	d = fj
	goto M
bc:
	bf = c + 12
	goto bd
N:
	if al != 0 {
		bk = al
		goto R
	}
	am = C + 8
	goto O
P:
	T = 0
	fn = m.G1
	if fn == 2 {
		goto be
	}
	ao = am
	cc = T
	cd = T
	ce = T
bf:
	fw = m.G1
	if fw == 2 {
		goto bg
	}
	cf = T
bh:
	fD = m.G1
	if fD == 0 {
		goto bi
	}
	cl = T
	aq = cc
	cm = cd
	ar = ce
bj:
	fH = m.G1
	if fH == 0 {
		goto bk
	}
	bj = cm
bl:
	fK = m.G1
	ct = 0
	if base.B2i32(fK == ct)|base.B2i32(cf == ct) != 0 {
		goto bm
	}
h:
	fM = m.G1
	if fM == 0 {
		goto bn
	}
i:
	cu = 1
	fW = m.G1
	if fW == cu {
		j = g
		k = K
		l = am
		n = bg
		o = L
		p = c
		q = I
		r = S
		s = d
		t = J
		u = cu
		goto a
	}
	goto Q
be:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(an)))
	ft = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = fs
	cc = fv
	cd = ft
	ce = fu
	goto bf
bo:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	goto i
bg:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cf = fC
	goto bh
bi:
	fE = m.G0
	bh = fE - 16
	m.G0 = bh
	cg = *(*int32)(unsafe.Add(a, _consts[96]))
	ch = *(*int32)(unsafe.Add(a, _consts[80]))
	if ch != 0 {
		ap = ch
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = ci
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	if ck == cj {
		ap = cj
		goto j
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ap = fF
j:
	fG = *(*int32)(unsafe.Add(a, uint32(cg+44)))
	cl = base.B2i32(ap != fG)
	aq = bh
	cm = ap
	ar = cg
	goto bj
bk:
	if cl == 0 {
		goto bp
	}
	cp = *(*int32)(unsafe.Add(a, _consts[80]))
	if cp != 0 {
		bi = cp
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cq
	cr = 0
	cs = *(*int32)(unsafe.Add(a, uint32(cq+28)))
	if cs == cr {
		bi = cr
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	bi = fJ
k:
	bj = bi
	goto bl
bp:
	cn = ar + 48
	fI = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = fI + 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	*(*int32)(unsafe.Add(a, uint32(ao))) = co
	goto h
bm:
	m.StepsLeft = b - 1
	Fn9079(m, bj, ar, ao)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto bo
	}
	goto h
bn:
	m.G0 = aq + 16
	goto i
S:
	fY = *(*int32)(unsafe.Add(a, _consts[97]))
	N = fY
	goto T
U:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 2) != 0 {
		goto bq
	}
	cC = S
br:
	e = cC
	goto V
bq:
	bl = 0
	f1 = m.G1
	if f1 == 2 {
		goto bs
	}
	bm = N
	au = d
	cv = bl
	cw = bl
bt:
	ga = m.G1
	if ga == 2 {
		goto bu
	}
	cx = bl
bv:
	gh = m.G1
	if gh == 0 {
		goto bw
	}
	bo = cv
	av = cw
bx:
	gj = m.G1
	cy = 0
	if base.B2i32(gj == cy)|base.B2i32(cx == cy) != 0 {
		goto by
	}
	cz = au
bz:
	gm = m.G1
	if gm == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gy = m.G1
	if gy == 1 {
		j = g
		k = K
		l = bk
		n = N
		o = L
		p = c
		q = I
		r = S
		s = d
		t = J
		u = 2
		goto a
	}
	cC = cB
	goto br
bs:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 16
	f5 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(at)))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bm = f6
	au = f7
	cv = f9
	cw = f8
	goto bt
bB:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bm
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bo
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	cB = 0
	goto l
bu:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cx = gg
	goto bv
bw:
	gi = m.G0
	bn = gi - 16
	m.G0 = bn
	bo = bn + 12
	av = bn
	goto bx
by:
	m.StepsLeft = b - 1
	gk = Fn4752(m, bm, au, bo)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bB
	}
	cz = gk
	goto bz
bA:
	gn = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.G0 = av + 16
	if cz != 0 {
		goto bC
	}
	cA = 2
bD:
	cB = cA
	goto l
bC:
	cA = gn
	goto bD
W:
	gA = *(*int32)(unsafe.Add(a, _consts[80]))
	if gA == 0 {
		goto bE
	}
bF:
	ay = base.B2i32(e == 2)
	goto X
bE:
	ax = *(*int32)(unsafe.Add(a, _consts[96]))
	gB = *(*int32)(unsafe.Add(a, uint32(ax+184)))
	gC = *(*int32)(unsafe.Add(a, uint32(ax+44)))
	if gB == gC {
	}
	bp = ax + 48
	gD = *(*int32)(unsafe.Add(a, uint32(bp)))
	cD = gD - 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = cD
	*(*int32)(unsafe.Add(a, uint32(C+8))) = cD
	gE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if gE == 0 {
		goto bG
	}
bH:
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(ax+44))) = 0
	goto bH
Y:
	if ay != 0 {
		ab = K
		bF = ay
		aF = N
		F = L
		B = I
		v = J
		goto ac
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)))
	cE = gG & 8192
	if cE != 0 {
		goto bI
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e+20)))
	cF = gH
bJ:
	y = *(*int32)(unsafe.Add(a, uint32(cF)))
	if c == y {
		bx = J
		goto m
	}
	O = 16840838
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	az = cG & 8192
	if az != 0 {
		goto bK
	}
	gI = *(*int32)(unsafe.Add(a, uint32(y+12)))
	E = gI
bL:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = cH & 8192
	if aA != 0 {
		goto bM
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aB = gJ
bN:
	gK = base.B2i32(E != aB)
	if E != aB {
		V = gK
		W = y
		X = E
		Y = aB
		Z = I
		aa = O
		goto c
	}
	if az != 0 {
		goto bO
	}
	gL = *(*int32)(unsafe.Add(a, uint32(y+20)))
	cI = gL
bP:
	bq = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aA != 0 {
		goto bQ
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c+20)))
	br = gM
bR:
	cJ = *(*int32)(unsafe.Add(a, uint32(br)))
	gN = base.B2i32(bq != cJ)
	if bq != cJ {
		V = gN
		W = y
		X = E
		Y = bq
		Z = br
		aa = O
		goto c
	}
	if az != 0 {
		goto bS
	}
	gO = *(*int32)(unsafe.Add(a, uint32(y+20)))
	cK = gO
bT:
	bs = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	if aA != 0 {
		goto bU
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bt = gP
bV:
	cL = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	gQ = base.B2i32(bs != cL)
	if bs != cL {
		V = gQ
		W = y
		X = E
		Y = bs
		Z = bt
		aa = O
		goto c
	}
	if E < 4 {
		bx = O
		goto m
	}
	bu = 12
	cM = y + bu
	U = bu
	bv = E - 3
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 0 {
		goto bX
	}
	gR = *(*int32)(unsafe.Add(a, uint32(y+20)))
	cN = gR
bY:
	bw = *(*int32)(unsafe.Add(a, uint32(cN+U)))
	if aA != 0 {
		goto bZ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cO = gS
b0:
	cP = *(*int32)(unsafe.Add(a, uint32(cO+U)))
	gT = base.B2i32(bw != cP)
	if bw != cP {
		V = cM
		W = gT
		X = U
		Y = bv
		Z = bw
		aa = O
		goto c
	}
	cQ = bv - 1
	if cQ != 0 {
		U = U + 4
		bv = cQ
		goto bW
	}
	bx = O
m:
	cR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ek = *(*int64)(unsafe.Add(a, uint32(cR+16)))
	if ek&1 == 0 {
		goto b1
	}
	cS = cR + 17
b2:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if cE != 0 {
		goto b3
	}
	gU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	cT = gU
b4:
	cU = 4
	by = *(*int32)(unsafe.Add(a, uint32(cT+cU)))
	aD = *(*int32)(unsafe.Add(a, uint32(by+cU)))
	el = *(*int64)(unsafe.Add(a, uint32(aD+16)))
	bz = base.I32_wrap_i64(el)
	if el&1 == 0 {
		goto b5
	}
	cV = aD + 17
b6:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	cX = base.B2i32((aC^cW)&512 == 0)
	if (aC^cW)&512 == 0 {
		bW = cX
		H = by
		aY = aD
		aZ = aC
		a0 = bz
		a1 = bx
		goto f
	}
	V = cX
	W = by
	X = aD
	Y = aC
	Z = bz
	aa = 16895405
c:
	bA = V
	bB = W
	bC = X
	bD = Y
	bE = Z
	aE = aa
	goto Z
bI:
	cF = e + 12
	goto bJ
bK:
	E = int32(uint32(cG)>>15) & 127
	goto bL
bM:
	aB = int32(uint32(cH)>>15) & 127
	goto bN
bO:
	cI = y + 12
	goto bP
bQ:
	br = c + 12
	goto bR
bS:
	cK = y + 12
	goto bT
bU:
	bt = c + 12
	goto bV
bX:
	cN = cM
	goto bY
bZ:
	cO = c + bu
	goto b0
b1:
	cS = base.I32_wrap_i64(ek)
	goto b2
b3:
	cT = e + 12
	goto b4
b5:
	cV = bz
	goto b6
aa:
	cY = 3
	m.StepsLeft = b - 1
	Fn3997(m, cY, aE, 0)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		j = g
		k = bA
		l = bB
		n = bC
		o = bD
		p = c
		q = bE
		r = e
		s = d
		t = aE
		u = cY
		goto a
	}
	goto ab
ad:
	m.StepsLeft = b - 1
	gY = Fn5432(m, d)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		j = g
		k = ab
		l = bF
		n = aF
		o = F
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 4
		goto a
	}
	w = gY
	goto ae
af:
	cZ = 2
	g1 = m.G1
	if g1 == cZ {
		goto b7
	}
	aG = cZ
b8:
	g8 = m.G1
	g9 = m.G1
	if g9 == 2 {
		goto b9
	}
	c0 = 0
ca:
	if base.B2i32(g8 == 0)|base.B2i32(c0 == 0) != 0 {
		goto cb
	}
	c2 = aG
cc:
	hi = m.G1
	if hi == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ht = m.G1
	if ht == 1 {
		j = g
		k = ab
		l = w
		n = aF
		o = F
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 5
		goto a
	}
	f = c4
	goto ag
b7:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	aG = g7
	goto b8
ce:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = c1
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + c3
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = aG
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + c3
	c4 = 0
	goto n
b9:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	c0 = hf
	goto ca
cb:
	c1 = 0
	m.StepsLeft = b - 1
	hg = Fn3056(m, c1, aG)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto ce
	}
	c2 = hg
	goto cc
cd:
	c4 = c2
	goto n
ah:
	m.StepsLeft = b - 1
	hv = Fn3070(m, f, c)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		j = g
		k = ab
		l = w
		n = f
		o = F
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 6
		goto a
	}
	bG = hv
	goto ai
aj:
	m.StepsLeft = b - 1
	hy = Fn3070(m, f, w)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		j = g
		k = bG
		l = w
		n = f
		o = F
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 7
		goto a
	}
	c5 = hy
	goto ak
al:
	aH = c5
	goto am
an:
	if aH != 0 {
		ac = aH
		goto d
	}
	c6 = f & 3
	if c6 != 0 {
		ac = c6
		goto d
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bH = hC & 8
	if bH != 0 {
		ac = bH
		goto d
	}
	bI = bH
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8424(m, f)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		j = g
		k = bI
		l = w
		n = f
		o = F
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 8
		goto a
	}
	goto aq
ar:
	hG = m.G1
	if hG == 2 {
		goto cf
	}
	aI = f
cg:
	hN = m.G1
	hO = m.G1
	if hO == 2 {
		goto ch
	}
	c7 = 0
ci:
	if base.B2i32(hN == 0)|base.B2i32(c7 == 0) != 0 {
		goto cj
	}
ck:
	hW = m.G1
	if hW == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h7 = m.G1
	if h7 == 1 {
		j = g
		k = ac
		l = w
		n = f
		o = F
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 9
		goto a
	}
	da = c9
	goto as
cf:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	aI = hM
	goto cg
cm:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + c8
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = aI
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + c8
	c9 = 0
	goto o
ch:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	c7 = hU
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn6623(m, aI)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cm
	}
	goto ck
cl:
	c9 = aI
	goto o
at:
	h9 = *(*int32)(unsafe.Add(a, _consts[97]))
	ad = h9
	aJ = 0
	goto au
av:
	db = ia
	goto aw
ax:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(h == 10) != 0 {
		goto cn
	}
	P = ad
co:
	iN = m.G1
	if iN != 0 {
		goto cp
	}
	if P == 0 {
		goto p
	}
	if P&3 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
p:
	dl = P
cq:
	dm = P
	i = dl
	goto ay
cn:
	bJ = 0
	ic = m.G1
	if ic == 2 {
		goto cr
	}
	dd = bJ
	bK = bJ
cs:
	ik = m.G1
	if ik == 2 {
		goto ct
	}
	bL = bJ
cu:
	ir = m.G1
	if ir == 0 {
		goto cv
	}
	aK = dd
cw:
	it = m.G1
	de = 0
	if base.B2i32(it == de)|base.B2i32(bL == de) != 0 {
		goto cx
	}
	D = aK
cy:
	iw = m.G1
	if iw == 0 {
		goto cz
	}
	bM = bK
cA:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(bL == 1) != 0 {
		goto cB
	}
cC:
	iB = m.G1
	if iB == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iM = m.G1
	if iM == 1 {
		j = g
		k = ad
		l = w
		n = f
		o = aJ
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 10
		goto a
	}
	P = dk
	goto co
cr:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 8
	ih = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(dc)))
	ij = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = ii
	bK = ij
	goto cs
r:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = di
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dg
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = dh
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 8
	dk = 0
	goto q
ct:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	bL = iq
	goto cu
cv:
	is = *(*int32)(unsafe.Add(a, _consts[98]))
	aK = is
	goto cw
cx:
	m.StepsLeft = b - 1
	iu = Fn4456(m, aK, 8, 40)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		dg = aK
		dh = bK
		di = 0
		goto r
	}
	D = iu
	goto cy
cz:
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 2
	ix = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ix | 16777216
	bM = D + 16
	goto cA
cB:
	m.StepsLeft = b - 1
	iz = Fn7443(m, bM, 17967296, 0)
	a = m.M
	b = m.StepsLeft
	df = 1
	iA = m.G1
	if iA == df {
		dg = D
		dh = bM
		di = df
		goto r
	}
	goto cC
cD:
	iC = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = iC | 32768
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	dk = D
	goto q
cp:
	dl = aJ
	goto cq
az:
	iP = *(*int32)(unsafe.Add(a, _consts[80]))
	aL = iP
	goto aA
aB:
	if aL != 0 {
		aT = aL
		goto aF
	}
	aM = C + 12
	goto aC
aD:
	ae = 0
	iS = m.G1
	if iS == 2 {
		goto cE
	}
	aO = aM
	dn = ae
	do = ae
	dp = ae
cF:
	i1 = m.G1
	if i1 == 2 {
		goto cG
	}
	dq = ae
cH:
	i8 = m.G1
	if i8 == 0 {
		goto cI
	}
	dw = ae
	aQ = dn
	dx = do
	aR = dp
cJ:
	jc = m.G1
	if jc == 0 {
		goto cK
	}
	bP = dx
cL:
	jf = m.G1
	dE = 0
	if base.B2i32(jf == dE)|base.B2i32(dq == dE) != 0 {
		goto cM
	}
s:
	jh = m.G1
	if jh == 0 {
		goto cN
	}
t:
	jr = m.G1
	if jr == 1 {
		j = g
		k = aM
		l = w
		n = f
		o = i
		p = c
		q = B
		r = e
		s = d
		t = v
		u = 11
		goto a
	}
	goto aE
cE:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 16
	iW = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(aN)))
	iY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = iX
	dn = i0
	do = iY
	dp = iZ
	goto cF
cO:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = 0
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aQ
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 16
	goto t
cG:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	dq = i7
	goto cH
cI:
	i9 = m.G0
	bN = i9 - 16
	m.G0 = bN
	dr = *(*int32)(unsafe.Add(a, _consts[96]))
	ds = *(*int32)(unsafe.Add(a, _consts[80]))
	if ds != 0 {
		aP = ds
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = dt
	du = 0
	dv = *(*int32)(unsafe.Add(a, uint32(dt+28)))
	if dv == du {
		aP = du
		goto u
	}
	ja = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	aP = ja
u:
	jb = *(*int32)(unsafe.Add(a, uint32(dr+44)))
	dw = base.B2i32(aP != jb)
	aQ = bN
	dx = aP
	aR = dr
	goto cJ
cK:
	if dw == 0 {
		goto cP
	}
	dA = *(*int32)(unsafe.Add(a, _consts[80]))
	if dA != 0 {
		bO = dA
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = dB
	dC = 0
	dD = *(*int32)(unsafe.Add(a, uint32(dB+28)))
	if dD == dC {
		bO = dC
		goto v
	}
	je = *(*int32)(unsafe.Add(a, uint32(dD+12)))
	bO = je
v:
	bP = bO
	goto cL
cP:
	dy = aR + 48
	jd = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = jd + 1
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	*(*int32)(unsafe.Add(a, uint32(aO))) = dz
	goto s
cM:
	m.StepsLeft = b - 1
	Fn9079(m, bP, aR, aO)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		goto cO
	}
	goto s
cN:
	m.G0 = aQ + 16
	goto t
aG:
	jt = *(*int32)(unsafe.Add(a, _consts[97]))
	Q = jt
	goto aH
aI:
	dF = ju
	goto aJ
aK:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(h == 12) != 0 {
		goto cQ
	}
	bQ = aT
cR:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(h == 13) != 0 {
		goto cS
	}
cT:
	ko = m.G1
	if ko != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = i
	dT = i
cV:
	bU = bQ
	ag = dT
	goto aL
cQ:
	jw = m.G1
	if jw == 2 {
		goto cW
	}
	aU = i
cX:
	jD = m.G1
	jE = m.G1
	if jE == 2 {
		goto cY
	}
	dG = 0
cZ:
	if base.B2i32(jD == 0)|base.B2i32(dG == 0) != 0 {
		goto c0
	}
c1:
	jM = m.G1
	if jM == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jX = m.G1
	if jX == 1 {
		j = g
		k = aT
		l = w
		n = f
		o = i
		p = c
		q = Q
		r = e
		s = d
		t = v
		u = 12
		goto a
	}
	bQ = dI
	goto cR
cW:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	aU = jC
	goto cX
c3:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + dH
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = aU
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + dH
	dI = 0
	goto w
cY:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	dG = jK
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn6623(m, aU)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto c3
	}
	goto c1
c2:
	dI = aU
	goto w
cS:
	jZ = m.G1
	if jZ == 2 {
		goto c4
	}
	dJ = 0
c5:
	j6 = m.G1
	if j6 == 0 {
		goto c6
	}
c7:
	kf = m.G1
	dR = 0
	if base.B2i32(kf == dR)|base.B2i32(dJ == dR) != 0 {
		goto c8
	}
c9:
	kh = m.G1
	if kh == 0 {
		goto da
	}
x:
	kn = m.G1
	if kn == 1 {
		j = g
		k = bQ
		l = w
		n = f
		o = i
		p = c
		q = Q
		r = e
		s = d
		t = v
		u = 13
		goto a
	}
	goto cT
db:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = dS
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	goto x
c4:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	dJ = j5
	goto c5
c6:
	j7 = m.G0
	R = j7 - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	if i == 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if dK&30 != 2 {
		goto y
	}
	if dK&4096 != 0 {
		goto e
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(i)))
	af = j8
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = af | 4096
	if dL == af {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == aV {
		goto dd
	}
	dM = aV
de:
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if af != aV {
		af = aV
		goto dc
	}
y:
	dN = *(*int32)(unsafe.Add(a, _consts[80]))
	if dN == 0 {
		goto df
	}
	G = dN
dg:
	aW = *(*int32)(unsafe.Add(a, uint32(G+132)))
	kb = *(*int32)(unsafe.Add(a, uint32(G+136)))
	if aW != kb {
		goto dh
	}
	dP = G + 128
	kd = *(*int32)(unsafe.Add(a, uint32(dP)))
	if aW != 0 {
		goto di
	}
	bR = 64
dj:
	m.StepsLeft = b - 1
	bS = Fn9844(m, kd, bR<<2)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(G+136))) = bR
	*(*int32)(unsafe.Add(a, uint32(dP))) = bS
	ke = *(*int32)(unsafe.Add(a, uint32(G+132)))
	bT = ke
	dQ = bS
dk:
	*(*int32)(unsafe.Add(a, uint32(G+132))) = bT + 1
	*(*int32)(unsafe.Add(a, uint32(dQ+bT<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = R + 8
e:
	m.G0 = R + 16
	goto x
dd:
	dM = dL
	goto de
df:
	dO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dO
	j9 = *(*int32)(unsafe.Add(a, uint32(dO+28)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9+12)))
	G = ka
	goto dg
dh:
	kc = *(*int32)(unsafe.Add(a, uint32(G+128)))
	bT = aW
	dQ = kc
	goto dk
di:
	bR = aW << 1
	goto dj
c8:
	dS = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16778800, dS)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		goto db
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	dT = Q
	goto cV
aM:
	m.StepsLeft = b - 1
	kq = Fn4768(m, ag, d, f)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		j = g
		k = bU
		l = w
		n = f
		o = i
		p = c
		q = ag
		r = e
		s = d
		t = v
		u = 14
		goto a
	}
	dU = kq
	goto aN
aO:
	dV = *(*int32)(unsafe.Add(a, _consts[80]))
	if dV != 0 {
		bW = dV
		H = w
		aY = f
		aZ = i
		a0 = ag
		a1 = v
		goto f
	}
	dW = C + 12
	aX = *(*int32)(unsafe.Add(a, _consts[96]))
	kt = *(*int32)(unsafe.Add(a, uint32(aX+184)))
	ku = *(*int32)(unsafe.Add(a, uint32(aX+44)))
	if kt == ku {
	}
	bV = aX + 48
	kv = *(*int32)(unsafe.Add(a, uint32(bV)))
	dX = kv - 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = dX
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	kw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if kw == 0 {
		goto dl
	}
dm:
	dY = dW
	goto aP
dl:
	*(*int32)(unsafe.Add(a, uint32(aX+44))) = 0
	goto dm
aQ:
	ky = *(*int32)(unsafe.Add(a, _consts[80]))
	a2 = ky
	goto aR
aS:
	if a2 != 0 {
		eh = a2
		goto aW
	}
	a3 = C + 4
	goto aT
aU:
	ah = 0
	kB = m.G1
	if kB == 2 {
		goto dn
	}
	a5 = a3
	dZ = ah
	d0 = ah
	d1 = ah
do:
	kK = m.G1
	if kK == 2 {
		goto dp
	}
	d2 = ah
dq:
	kR = m.G1
	if kR == 0 {
		goto dr
	}
	d8 = ah
	a7 = dZ
	d9 = d0
	a8 = d1
ds:
	kV = m.G1
	if kV == 0 {
		goto dt
	}
	bZ = d9
du:
	kY = m.G1
	eg = 0
	if base.B2i32(kY == eg)|base.B2i32(d2 == eg) != 0 {
		goto dv
	}
z:
	k0 = m.G1
	if k0 == 0 {
		goto dw
	}
A:
	la = m.G1
	if la == 1 {
		j = g
		k = a3
		l = H
		n = aY
		o = aZ
		p = c
		q = a0
		r = e
		s = d
		t = a1
		u = 15
		goto a
	}
	goto aV
dn:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 16
	kF = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(kF)))
	kG = *(*int32)(unsafe.Add(a, uint32(a4)))
	kH = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = kG
	dZ = kJ
	d0 = kH
	d1 = kI
	goto do
dx:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a5
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 16
	goto A
dp:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	d2 = kQ
	goto dq
dr:
	kS = m.G0
	bX = kS - 16
	m.G0 = bX
	d3 = *(*int32)(unsafe.Add(a, _consts[96]))
	d4 = *(*int32)(unsafe.Add(a, _consts[80]))
	if d4 != 0 {
		a6 = d4
		goto B
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = d5
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(d5+28)))
	if d7 == d6 {
		a6 = d6
		goto B
	}
	kT = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	a6 = kT
B:
	kU = *(*int32)(unsafe.Add(a, uint32(d3+44)))
	d8 = base.B2i32(a6 != kU)
	a7 = bX
	d9 = a6
	a8 = d3
	goto ds
dt:
	if d8 == 0 {
		goto dy
	}
	ec = *(*int32)(unsafe.Add(a, _consts[80]))
	if ec != 0 {
		bY = ec
		goto C
	}
	ed = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ed
	ee = 0
	ef = *(*int32)(unsafe.Add(a, uint32(ed+28)))
	if ef == ee {
		bY = ee
		goto C
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ef+12)))
	bY = kX
C:
	bZ = bY
	goto du
dy:
	ea = a8 + 48
	kW = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = kW + 1
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	*(*int32)(unsafe.Add(a, uint32(a5))) = eb
	goto z
dv:
	m.StepsLeft = b - 1
	Fn9079(m, bZ, a8, a5)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		goto dx
	}
	goto z
dw:
	m.G0 = a7 + 16
	goto A
aX:
	ei = g + 12
	lc = *(*int32)(unsafe.Add(a, uint32(ei)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc)+2)))
	b0 = ld & 64
	b1 = ei
	goto aY
aZ:
	if b0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = H
	if H == 0 {
		goto b
	}
	if H&3 != 0 {
		goto b
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4460(m, ai, H)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		j = b0
		k = eh
		l = H
		n = b1
		o = aZ
		p = c
		q = a0
		r = e
		s = d
		t = a1
		u = 16
		goto a
	}
	goto b
a2:
	li = *(*int32)(unsafe.Add(a, _consts[80]))
	if li == 0 {
		goto dz
	}
dA:
	m.G0 = C + 16
	goto a3
dz:
	ba = *(*int32)(unsafe.Add(a, _consts[96]))
	lj = *(*int32)(unsafe.Add(a, uint32(ba+184)))
	lk = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	if lj == lk {
	}
	b2 = ba + 48
	ll = *(*int32)(unsafe.Add(a, uint32(b2)))
	ej = ll - 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ej
	*(*int32)(unsafe.Add(a, uint32(C+4))) = ej
	lm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if lm == 0 {
		goto dB
	}
dC:
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(ba+44))) = 0
	goto dC
}
func Fn6506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, dE, dF, dG, dH, dI, z, dJ, dK, dL, dM, dN, dO, dP, dQ, K int32
	var r, d, L, b5, a3, b6, ak, dR, dS, dT, dU, dV, dW, dX, e, dY int32
	var dZ, b7, al, o, d0, d1, E, N, d2, b8, d3, d4, A, d5, am, d6 int32
	var d7, S, d8, a4, d9, ea, an, eb, b9, ca, ec, x, ed, ee, ao, cb int32
	var cc, ef, ap, a5, cd, aq, eg, T, a6, U, eh, ar, ei, ej, ek, el int32
	var em, as, en, eo, ep, eq, F, ce, cf, cg, er, es, et, eu, ev, ew int32
	var ex, ch, ey, ez, a7, ci, V, eA, eB, a8, at, a9, ba, eC, cj, eD int32
	var eE, au, eF, ck, eG, eH, bb, eI, eJ, eK, eL, eM, eN, av, eO, eP int32
	var eQ, cl, eR, bc, eS, aw, eT, eU, eV, ax, bd, be, bf, bg, eW, cm int32
	var eX, eY, W, X, G, B, H, eZ, e0, ay, e1, bh, e2, e3, e4, e5 int32
	var e6, bi, e7, e8, e9, p, cn, co, fa, fb, fc, fd, fe, ff, fg, Y int32
	var fh, fi, cp, bj, Z, fj, fk, cq, cr, cs, az, fl, ct, fm, fn, bk int32
	var fo, O, cu, fp, cv, fq, I, aa, fr, fs, cw, ft, aA, fu, bl, aB int32
	var fv, fw, fx, cx, bm, cy, fy, bn, cz, fz, fA, bo, fB, fC, fD, aC int32
	var aD, aE, fE, fF, fG, fH, fI, fJ, bp, fK, fL, fM, cA, fN, cB, cC int32
	var c, fO, fP, ab, aF, fQ, fR, bq, cD, cE, fS, cF, C, q, aG, s int32
	var fT, aH, fU, cG, cH, cI, br, fV, cJ, fW, fX, fY, fZ, f0, cK, f1 int32
	var f2, aI, cL, f3, f4, f5, f6, f7, f8, f9, bs, ga, gb, ac, gc, cM int32
	var gd, cN, ge, gf, bt, gg, bu, gh, gi, cO, gj, cP, gk, cQ, cR, gl int32
	var gm, gn, gp, gq, gr, cS, gs, gt, gu, cT, gv, aJ, cU, gw, cV, f int32
	var aK, gx, gy, gz, cW, cX, cY, bv, bw, gA, gB, gC, bx, gD, aL, cZ int32
	var c0, c1, aM, by, bz, gE, gF, gG, y, ad, t, ae, gH, gI, gJ, aN int32
	var J, gK, gL, gM, gN, gO, gP, aO, gQ, gR, gS, gT, af, bA, bB, bC int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, c2, g2, g3, c3, g4, g5, g6, g7 int32
	var g8, g9, ha, aP, hb, hc, hd, c4, he, c5, hf, hg, ag, hh, c6, hi int32
	var hj, hk, hl, hm, hn, ho, hp, aQ, hq, hr, hs, ht, hu, hv, hw, hx int32
	var c7, c8, hy, hz, c9, hA, hB, hC, hD, hE, hF, da, hG, hH, hI, hJ int32
	var hK, db, hL, aR, hM, hN, aS, hO, hP, hQ, hR, hS, hT, aT, hU, hV int32
	var hW, hX, ah, bD, bE, bF, hY, hZ, h0, h1, h2, h3, h4, h5, dc, h6 int32
	var h7, dd, h8, h9, ia, ib, ic, id, ie, aU, ig, ih, ii, de, ij, df int32
	var dg, bG, ik, dh, il, aV, ai, u, aW, v, im, in, di, io, bH, bI int32
	var ip, bJ, iq, ir, is, it, iu, bK, iv, iw, ix, P, bL, bM, iy, iz int32
	var iA, iB, iC, iD, iE, aX, iF, dj, iG, iH, aj, iI, iJ, dk, iK, aY int32
	var iL, iM, dl, dm, iN, iO, iP, bN, bO, bP, iQ, iR, iS, iT, iU, iV int32
	var bQ, iW, iX, iY, dn, iZ, w, i0, do, bR, bS, i1, i2, dp, i3, i4 int32
	var bT, i5, i6, i7, aZ, Q, i8, i9, ja, dq, dr, bU, jb, jc, jd, je int32
	var jf, jg, jh, ji, a0, jj, jk, jl, jm, jn, jo, jp, jq, ds, dt, jr int32
	var js, du, jt, ju, jv, jw, jx, jy, dv, jz, jA, jB, jC, jD, dw, jE int32
	var a1, jF, dx, jG, bV, bW, bX, bY, bZ, jH, jI, dy, a2, b0, b1, b2 int32
	var b3, jJ, jK, jL, dz, dA, dB, dC, dD, jM, jN, b4, jO, jP, jQ, g int32
	var h, i, j, k, l, n, jR, jS, jT, jU, jV, jW, D, jX, jY, jZ int32
	R = 0
	dE = m.G1
	if dE == 2 {
		goto x
	}
	K = l0
	r = l1
	d = l2
	L = l3
	b5 = R
	a3 = R
	b6 = R
	ak = R
y:
	dR = m.G1
	if dR == 2 {
		goto z
	}
	e = R
A:
	dY = m.G1
	if dY == 0 {
		goto B
	}
	al = b5
	o = b6
C:
	d0 = m.G1
	if d0 == 0 {
		goto D
	}
	E = al
	N = a3
E:
	d2 = m.G1
	b8 = 0
	if base.B2i32(d2 == b8)|base.B2i32(e == b8) != 0 {
		goto F
	}
	A = ak
G:
	d5 = m.G1
	if d5 != 0 {
		goto H
	}
	am = base.B2i32(K != 1)
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	S = am
K:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	an = N
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	b9 = S
	ca = an
O:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	T = b9
	a6 = r
	U = ca
Q:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	bc = a6
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	aw = bc
U:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	eV = m.G1
	if eV == 0 {
		goto X
	}
	ax = T
	bd = aw
	be = E
	bf = U
	bg = A
Y:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
aa:
	eY = m.G1
	if eY == 0 {
		goto ab
	}
	W = ax
	X = bd
	G = be
	B = bf
	H = bg
e:
	eZ = m.G1
	if eZ == 0 {
		goto ac
	}
	ay = W
ad:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	cB = H
af:
	cC = ay
	c = cB
ag:
	fO = m.G1
	if fO == 0 {
		goto ah
	}
	ab = cC
	aF = X
ai:
	fQ = m.G1
	if fQ == 0 {
		goto aj
	}
	C = ab
	q = aF
	aG = G
	s = B
ak:
	fT = m.G1
	if fT == 0 {
		goto al
	}
	aH = aG
am:
	fU = m.G1
	if fU == 0 {
		goto an
	}
	br = aH
ao:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 6) != 0 {
		goto ap
	}
	aJ = br
aq:
	if aJ == 2 {
		goto ar
	}
	cU = aJ
as:
	gw = m.G1
	if gw != 0 {
		goto at
	}
	cV = cU
au:
	f = cV
	aK = aJ
f:
	gx = m.G1
	if gx == 0 {
		goto av
	}
	bw = aK
aw:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 7) != 0 {
		goto ax
	}
	bx = bw
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	aM = C
	by = d
	bz = bx
aA:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
aC:
	gG = m.G1
	if gG == 0 {
		goto aD
	}
	y = aM
	ad = f
	t = by
	ae = bz
b:
	gH = m.G1
	if gH == 0 {
		goto aE
	}
	aN = ad
	J = ae
aF:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 9) != 0 {
		goto aG
	}
	c5 = aN
aH:
	hf = m.G1
	if hf == 0 {
		goto aI
	}
	ag = c5
aJ:
	hh = m.G1
	if ag != 0 {
		goto aK
	}
	c6 = 1
aL:
	if c6 != 0 {
		goto aM
	}
	dg = y
	bG = ag
aN:
	ik = m.G1
	if ik == 0 {
		goto aO
	}
	aV = dg
	ai = bG
	u = t
	aW = J
	v = s
aP:
	im = m.G1
	if im == 0 {
		goto aQ
	}
	bI = aV
aR:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 12) != 0 {
		goto aS
	}
	w = aW
aT:
	i0 = m.G1
	if i0 == 0 {
		goto aU
	}
	aZ = bI
	Q = ai
aV:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(e == 13) != 0 {
		goto aW
	}
aX:
	ja = m.G1
	if ja == 0 {
		goto aY
	}
	bU = aZ
aZ:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(e == 14) != 0 {
		goto a0
	}
	a1 = bU
a1:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	bV = a1
	bW = Q
	bX = u
	bY = w
	bZ = v
k:
	jH = m.G1
	if jH == 0 {
		goto a4
	}
	a2 = bV
	b0 = bW
	b1 = bX
	b2 = bY
	b3 = bZ
a5:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(e == 16) != 0 {
		goto a6
	}
a7:
	jL = m.G1
	if jL == 0 {
		goto a8
	}
	dz = a2
	dA = b0
	dB = b1
	dC = b2
	dD = b3
a9:
	jM = m.G1
	if jM == 0 {
		goto ba
	}
	b4 = dz
bb:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
bd:
	jQ = m.G1
	if jQ == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 32
	dI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = dJ
	r = dQ
	d = dK
	L = dL
	b5 = dM
	a3 = dN
	b6 = dO
	ak = dP
	goto y
a:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = n
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 32
	m.StepsLeft = b
	return 0
z:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	e = dX
	goto A
B:
	dZ = m.G0
	b7 = dZ - 32
	m.G0 = b7
	al = base.B2i32(uint32(K-3) <= 4294967293)
	o = b7
	goto C
D:
	if al != 0 {
		ax = K
		bd = r
		be = al
		bf = a3
		bg = ak
		goto Y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = d1
	E = 1
	N = o + 24
	goto E
F:
	m.StepsLeft = b - 1
	d3 = Fn7950(m, N)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = K
		h = r
		i = d
		j = E
		k = N
		l = ak
		n = 0
		goto a
	}
	A = d3
	goto G
H:
	am = K
	goto I
J:
	if am != 0 {
		b9 = am
		ca = N
		goto O
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[99]))
	S = d7
	goto K
L:
	a4 = 1
	m.StepsLeft = b - 1
	d9 = Fn6409(m, S, a4)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == a4 {
		g = S
		h = r
		i = d
		j = E
		k = N
		l = A
		n = a4
		goto a
	}
	an = d9
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = an
	W = S
	X = r
	G = E
	B = an
	H = A
	goto e
P:
	x = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = x
	if x == 0 {
		aq = r
		goto g
	}
	if x&3 != 0 {
		aq = r
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if ed&31 != 12 {
		aq = r
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ao = ee & -2
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = base.B2i32(ao != 18073328)
	if cb == 0 {
		goto bg
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if cc != 0 {
		ao = cc
		goto bf
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ap = ef & -2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = base.B2i32(ap != 18073200)
	if a5 == 0 {
		goto bi
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if cd != 0 {
		ap = cd
		goto bh
	}
	aq = a5
g:
	eg = *(*int32)(unsafe.Add(a, _consts[90]))
	T = eg
	a6 = aq
	U = x
	goto Q
bg:
	W = ao
	X = cb
	G = 0
	B = x
	H = A
	goto e
bi:
	W = ap
	X = a5
	G = 1
	B = x
	H = A
	goto e
R:
	ar = 0
	ei = m.G1
	if ei == 2 {
		goto bj
	}
	F = U
	ce = ar
	cf = ar
	cg = ar
bk:
	er = m.G1
	if er == 2 {
		goto bl
	}
	ch = ar
bm:
	ey = m.G1
	if ey == 0 {
		goto bn
	}
	a8 = F
	at = ce
	a9 = cf
	ba = cg
bo:
	eC = m.G1
	cj = 0
	if base.B2i32(eC == cj)|base.B2i32(ch == cj) != 0 {
		goto bp
	}
	au = at
bq:
	eF = m.G1
	if eF == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eR = m.G1
	if eR == 1 {
		g = T
		h = a6
		i = d
		j = E
		k = U
		l = A
		n = 2
		goto a
	}
	bc = cl
	goto S
bj:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	eo = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = en
	ce = eo
	cf = eq
	cg = ep
	goto bk
bs:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a9
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	cl = 0
	goto l
bl:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ch = ex
	goto bm
bn:
	ez = m.G0
	a7 = ez - 16
	m.G0 = a7
	if F == 0 {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	V = F + 4
c:
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	eB = Fn6049(m, eA)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	at = eB
	a9 = a7 + 15
	ba = a7
	goto bo
m:
	switch F {
	case 0:
		V = 18723716
		goto c
	default:
	case 2:
		goto bt
	case 6:
		goto bu
	}
	if F&1 != 0 {
		goto bv
	}
	ci = 18725212
bw:
	V = ci
	goto c
bu:
	V = 18723712
	goto c
bt:
	V = 18723708
	goto c
bv:
	ci = 18723644
	goto bw
bp:
	m.StepsLeft = b - 1
	eD = Fn8423(m, at, a9, 4637)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bs
	}
	au = eD
	goto bq
br:
	if au == 2 {
		bb = a8
		goto n
	}
	ck = au + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if eG&32 == 0 {
		bb = ck
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ck)))
	bb = eH
n:
	m.G0 = ba + 16
	cl = bb
	goto l
T:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bc
	aw = o + 16
	goto U
V:
	m.StepsLeft = b - 1
	Fn3986(m, T, 16967004, aw)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		g = T
		h = aw
		i = d
		j = E
		k = U
		l = A
		n = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cm = 1
	m.StepsLeft = b - 1
	Fn8594(m, ax, cm, 2)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cm {
		g = ax
		h = bd
		i = d
		j = be
		k = bf
		l = bg
		n = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if H != 0 {
		cC = W
		c = H
		goto ag
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ay = e0
	goto ad
ae:
	bh = 0
	e2 = m.G1
	if e2 == 2 {
		goto bx
	}
	p = ay
	cn = bh
	co = bh
by:
	fa = m.G1
	if fa == 2 {
		goto bz
	}
	Y = bh
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
	bj = cn
	Z = co
bC:
	fj = m.G1
	if fj|bj == 0 {
		goto bD
	}
	az = bj
bE:
	fl = m.G1
	ct = 0
	if base.B2i32(fl == ct)|base.B2i32(Y == ct) != 0 {
		goto bF
	}
	bk = p
bG:
	fo = m.G1
	if fo == 0 {
		bm = bk
		cy = az
		goto bH
	}
	O = bk
	cu = az
bI:
	fp = m.G1
	if fp == 0 {
		goto bJ
	}
	I = O
	aa = cu
h:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(Y == 1) != 0 {
		goto bK
	}
	aA = aa
bL:
	fu = m.G1
	if base.B2i32(fu == 0)&base.B2i32(aA == 2) != 0 {
		bn = I
		cz = aA
		goto bM
	}
	bl = I
	aB = aA
bN:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(Y == 2) != 0 {
		goto bO
	}
	cx = bl
bP:
	bm = cx
	cy = aB
bH:
	fy = m.G1
	if fy == 0 {
		goto bQ
	}
	bn = bm
	cz = cy
bM:
	fz = m.G1
	if fz == 0 {
		goto bR
	}
	bo = bn
bS:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(Y == 3) != 0 {
		goto bT
	}
bU:
	fD = m.G1
	if fD == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fN = m.G1
	if fN == 1 {
		g = ay
		h = X
		i = d
		j = G
		k = B
		l = H
		n = 5
		goto a
	}
	cB = cA
	goto af
bx:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 12
	e6 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	p = e7
	cn = e9
	co = e8
	goto by
d:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = aE
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aC
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = Z
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 12
	cA = 0
	goto o
bz:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	Y = fg
	goto bA
bB:
	fi = m.G0
	cp = fi - 16
	m.G0 = cp
	bj = base.B2i32(p&255 == 14)
	Z = cp
	goto bC
bD:
	fk = base.B2i32(p == 0)
	if p == 0 {
		I = p
		aa = fk
		goto h
	}
	cq = p & 3
	if cq != 0 {
		I = p
		aa = cq
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	cs = base.B2i32(cr&31 != 20)
	if cr&31 != 20 {
		O = p
		cu = cs
		goto bI
	}
	az = cs
	goto bE
bF:
	m.StepsLeft = b - 1
	fm = Fn7925(m, p)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		aC = p
		aD = az
		aE = 0
		goto d
	}
	bk = fm
	goto bG
bJ:
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	fq = base.B2i32(cv&31 != 5)
	if cv&31 != 5 {
		I = O
		aa = fq
		goto h
	}
	bl = O
	aB = O
	goto bN
bK:
	m.StepsLeft = b - 1
	fs = Fn6089(m, I, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cw = 1
	ft = m.G1
	if ft == cw {
		aC = I
		aD = aa
		aE = cw
		goto d
	}
	aA = fs
	goto bL
bO:
	m.StepsLeft = b - 1
	fw = Fn7934(m, aB)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		aC = bl
		aD = aB
		aE = 2
		goto d
	}
	cx = fw
	goto bP
bQ:
	m.G0 = Z + 16
	cA = bm
	goto o
bR:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bn
	fA = *(*int32)(unsafe.Add(a, _consts[90]))
	bo = fA
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3986(m, bo, 16860478, Z)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		aC = bo
		aD = cz
		aE = 3
		goto d
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	fP = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ab = B + 20
	aF = fP & 1
	goto ai
aj:
	if G != 0 {
		aV = ab
		ai = aF
		u = d
		aW = G
		v = B
		goto aP
	}
	if aF == 0 {
		goto bW
	}
	bq = ab
bX:
	cD = 16
	cE = bq + cD
	fS = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(fS+cD)))
	C = bq
	q = cF
	aG = base.B2i32(d == cF)
	s = cE
	goto ak
bW:
	fR = *(*int32)(unsafe.Add(a, uint32(ab)))
	bq = fR
	goto bX
al:
	if aG != 0 {
		y = C
		ad = q
		t = d
		ae = aG
		goto b
	}
	aH = base.B2i32(q == 0)
	goto am
an:
	if aH != 0 {
		f = q
		aK = aH
		goto f
	}
	cG = q & 3
	if cG != 0 {
		f = q
		aK = cG
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	cI = base.B2i32(cH&8223 != 8195)
	if cH&8223 != 8195 {
		f = q
		aK = cI
		goto f
	}
	br = cI
	goto ao
ap:
	cJ = 0
	fW = m.G1
	if fW == 2 {
		goto bY
	}
	aI = q
	cL = cJ
bZ:
	f3 = m.G1
	if f3 == 2 {
		goto b0
	}
	bs = cJ
b1:
	ga = m.G1
	if ga == 0 {
		goto b2
	}
	ac = cL
b3:
	gc = m.G1
	if ac != 0 {
		goto b4
	}
	cM = 1
b5:
	if cM != 0 {
		goto b6
	}
	bu = ac
b7:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bs == 1) != 0 {
		goto b8
	}
	cP = aI
b9:
	gk = m.G1
	if gk == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gv = m.G1
	if gv == 1 {
		g = C
		h = q
		i = d
		j = br
		k = s
		l = c
		n = 6
		goto a
	}
	aJ = cT
	goto aq
bY:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 8
	f0 = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cK)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	aI = f1
	cL = f2
	goto bZ
q:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = cR
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aI
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cQ
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 8
	cT = 0
	goto p
b0:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bs = f9
	goto b1
b2:
	gb = *(*int32)(unsafe.Add(a, _consts[100]))
	ac = gb
	goto b3
b4:
	cM = gc
	goto b5
b6:
	gd = m.G1
	cN = 0
	if base.B2i32(gd == cN)|base.B2i32(bs == cN) != 0 {
		goto cb
	}
	bt = ac
cc:
	gg = m.G1
	if gg == 0 {
		goto cd
	}
ce:
	bu = bt
	goto b7
cb:
	m.StepsLeft = b - 1
	ge = Fn7932(m, 16912191, 17)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cQ = ac
		cR = 0
		goto q
	}
	bt = ge
	goto cc
cd:
	*(*int32)(unsafe.Add(a, _consts[100])) = bt
	goto ce
b8:
	m.StepsLeft = b - 1
	gi = Fn8480(m, aI, bu)
	a = m.M
	b = m.StepsLeft
	cO = 1
	gj = m.G1
	if gj == cO {
		cQ = bu
		cR = cO
		goto q
	}
	cP = gi
	goto b9
ca:
	cT = cP
	goto p
ar:
	cU = q
	goto as
at:
	cV = q
	goto au
av:
	gy = base.B2i32(f == d)
	if f == d {
		y = C
		ad = f
		t = d
		ae = gy
		goto b
	}
	gz = base.B2i32(f == 0)
	if f == 0 {
		bv = gz
		goto r
	}
	cW = f & 3
	if cW != 0 {
		bv = cW
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	cY = base.B2i32(cX&31 == 3)
	if cX&31 == 3 {
		y = C
		ad = f
		t = d
		ae = cY
		goto b
	}
	bv = cY
r:
	bw = bv
	goto aw
ax:
	m.StepsLeft = b - 1
	gB = Fn6076(m, d, f)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		g = C
		h = f
		i = d
		j = bw
		k = s
		l = c
		n = 7
		goto a
	}
	bx = gB
	goto ay
az:
	aL = bx & -3
	if aL != 0 {
		y = C
		ad = f
		t = d
		ae = aL
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[90]))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = base.B2i32(c0&8223 == 8194)
	if c0&8223 == 8194 {
		a2 = cZ
		b0 = f
		b1 = c1
		b2 = aL
		b3 = s
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	aM = cZ
	by = c1
	bz = aL
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3986(m, aM, 16996555, o)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		g = aM
		h = f
		i = by
		j = bz
		k = s
		l = c
		n = 8
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	gJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = gJ
	J = gI & 7
	goto aF
aG:
	gL = m.G1
	if gL == 2 {
		goto cf
	}
	af = t
	bA = c
	bB = aN
	bC = J
cg:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto ch
	}
	c2 = 0
ci:
	if base.B2i32(gU == 0)|base.B2i32(c2 == 0) != 0 {
		goto cj
	}
	c3 = af
ck:
	g4 = m.G1
	if g4 == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	he = m.G1
	if he == 1 {
		g = y
		h = aN
		i = t
		j = J
		k = s
		l = c
		n = 9
		goto a
	}
	c5 = c4
	goto aH
cf:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 16
	gP = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	gR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	af = gQ
	bA = gR
	bB = gS
	bC = gT
	goto cg
cm:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = af
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bC
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 16
	c4 = 0
	goto s
ch:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	c2 = g1
	goto ci
cj:
	m.StepsLeft = b - 1
	g2 = Fn8699(m, af, bA, bB, bC, af)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto cm
	}
	c3 = g2
	goto ck
cl:
	c4 = c3
	goto s
aI:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ag = base.B2i32(hg&8 == 0)
	goto aJ
aK:
	c6 = hh
	goto aL
aM:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 10) != 0 {
		goto cn
	}
	aR = ag
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
	aS = y
cq:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 11) != 0 {
		goto cr
	}
	df = aS
cs:
	dg = df
	bG = aR
	goto aN
cn:
	hj = m.G1
	if hj == 2 {
		goto ct
	}
	aQ = t
cu:
	hq = m.G1
	hr = m.G1
	if hr == 2 {
		goto cv
	}
	c7 = 0
cw:
	if base.B2i32(hq == 0)|base.B2i32(c7 == 0) != 0 {
		goto cx
	}
	c9 = aQ
cy:
	hA = m.G1
	if hA == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hL = m.G1
	if hL == 1 {
		g = y
		h = ag
		i = t
		j = J
		k = s
		l = c
		n = 10
		goto a
	}
	aR = db
	goto co
ct:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aQ = hp
	goto cu
cA:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + da
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aQ
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + da
	db = 0
	goto t
cv:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	c7 = hx
	goto cw
cx:
	c8 = 1
	m.StepsLeft = b - 1
	hy = Fn3426(m, aQ, c8, 10)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == c8 {
		goto cA
	}
	c9 = hy
	goto cy
cz:
	db = c9
	goto t
cp:
	hN = *(*int32)(unsafe.Add(a, uint32(y+16)))
	aS = hN
	goto cq
cr:
	hP = m.G1
	if hP == 2 {
		goto cB
	}
	ah = aR
	bD = c
	bE = aS
	bF = 1
cC:
	hY = m.G1
	hZ = m.G1
	if hZ == 2 {
		goto cD
	}
	dc = 0
cE:
	if base.B2i32(hY == 0)|base.B2i32(dc == 0) != 0 {
		goto cF
	}
	dd = ah
cG:
	h8 = m.G1
	if h8 == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ij = m.G1
	if ij == 1 {
		g = aS
		h = aR
		i = t
		j = J
		k = s
		l = c
		n = 11
		goto a
	}
	df = de
	goto cs
cB:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 16
	hT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	hV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ah = hU
	bD = hV
	bE = hW
	bF = hX
	goto cC
cI:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = 0
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bF
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 16
	de = 0
	goto u
cD:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	dc = h5
	goto cE
cF:
	m.StepsLeft = b - 1
	h6 = Fn8699(m, ah, bD, bE, bF, ah)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto cI
	}
	dd = h6
	goto cG
cH:
	de = dd
	goto u
aO:
	dh = o + 28
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dh
	il = *(*int32)(unsafe.Add(a, uint32(dh)))
	bV = il
	bW = bG
	bX = t
	bY = J
	bZ = s
	goto k
aQ:
	if ai != 0 {
		goto cJ
	}
	in = *(*int32)(unsafe.Add(a, uint32(aV)))
	di = in
cK:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	bH = io & 8
	if bH != 0 {
		dz = bH
		dA = ai
		dB = u
		dC = aW
		dD = v
		goto a9
	}
	bI = bH
	goto aR
cJ:
	di = aV
	goto cK
aS:
	bJ = 0
	iq = m.G1
	if iq == 2 {
		goto cL
	}
	P = v
	bL = bJ
	bM = bJ
cM:
	iy = m.G1
	if iy == 2 {
		goto cN
	}
	aX = bJ
cO:
	iF = m.G1
	dj = 0
	if base.B2i32(iF == dj)|base.B2i32(aX == dj) != 0 {
		goto cP
	}
	aj = bL
cQ:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(aX == 1) != 0 {
		goto cR
	}
	aY = P
cS:
	iL = m.G1
	iM = m.G1
	if iM != 0 {
		goto cT
	}
	dl = base.B2i32(aY == 2)
cU:
	if dl != 0 {
		goto cV
	}
	dm = 1
cW:
	if dm != 0 {
		goto cX
	}
cY:
	iP = m.G1
	if iP == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iZ = m.G1
	if iZ == 1 {
		g = bI
		h = ai
		i = u
		j = aW
		k = v
		l = c
		n = 12
		goto a
	}
	w = dn
	goto aT
cL:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 12
	iu = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(bK)))
	iw = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	P = iv
	bL = ix
	bM = iw
	goto cM
i:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = bP
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bM
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	dn = 0
	goto v
cN:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	aX = iE
	goto cO
cP:
	m.StepsLeft = b - 1
	iG = Fn8827(m, P)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		bN = P
		bO = bL
		bP = 0
		goto i
	}
	aj = iG
	goto cQ
cR:
	m.StepsLeft = b - 1
	iJ = Fn6393(m, P)
	a = m.M
	b = m.StepsLeft
	dk = 1
	iK = m.G1
	if iK == dk {
		bN = P
		bO = aj
		bP = dk
		goto i
	}
	aY = iJ
	goto cS
cT:
	dl = bM
	goto cU
cV:
	dm = iL
	goto cW
cX:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(aX == 2) != 0 {
		goto c0
	}
c1:
	goto cY
c0:
	m.StepsLeft = b - 1
	Fn6394(m, aj, aY)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		bN = aY
		bO = aj
		bP = 2
		goto i
	}
	goto c1
cZ:
	dn = aj
	goto v
aU:
	do = w
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(do+20)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS != 3 {
		goto c3
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	do = i1
	goto c2
j:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aZ = i7 & 7
	Q = bS
	goto aV
c4:
	i2 = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	if i2 == 0 {
		goto j
	}
	dp = w + 20
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if i3&1 == 0 {
		goto c5
	}
	bT = dp
c6:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	i6 = i5 | 768
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(i6)
	goto j
c3:
	switch bS - 1 {
	case 0, 1:
		goto j
	default:
	}
	goto c4
c5:
	i4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	bT = i4
	goto c6
aW:
	m.StepsLeft = b - 1
	Fn8676(m, u, c, 4, w, aZ)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = aZ
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 13
		goto a
	}
	goto aX
aY:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	dr = base.B2i32(dq&8 == 0)
	if dq&8 == 0 {
		bV = dr
		bW = Q
		bX = u
		bY = w
		bZ = v
		goto k
	}
	bU = dr
	goto aZ
a0:
	jc = m.G1
	if jc == 2 {
		goto c7
	}
	a0 = u
c8:
	jj = m.G1
	jk = m.G1
	if jk == 2 {
		goto c9
	}
	ds = 0
da:
	if base.B2i32(jj == 0)|base.B2i32(ds == 0) != 0 {
		goto db
	}
	du = a0
dc:
	jt = m.G1
	if jt == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jE = m.G1
	if jE == 1 {
		g = bU
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 14
		goto a
	}
	a1 = dw
	goto a1
c7:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	a0 = ji
	goto c8
de:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	dv = 4
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + dv
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = a0
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + dv
	dw = 0
	goto w
c9:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	ds = jq
	goto da
db:
	dt = 1
	m.StepsLeft = b - 1
	jr = Fn3426(m, a0, dt, 10)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == dt {
		goto de
	}
	du = jr
	goto dc
dd:
	dw = du
	goto w
a2:
	dx = 1
	m.StepsLeft = b - 1
	Fn8676(m, a1, c, 4, v, dx)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == dx {
		g = a1
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 15
		goto a
	}
	goto a3
a4:
	if c&1 != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	jI = Fn7938(m, c)
	a = m.M
	b = m.StepsLeft
	dy = jI
dg:
	m.G0 = o + 32
	m.StepsLeft = b
	return dy
df:
	dy = c<<8 | 14
	goto dg
a6:
	m.StepsLeft = b - 1
	Fn3986(m, a2, 16803270, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		g = a2
		h = b0
		i = b1
		j = b2
		k = b3
		l = c
		n = 16
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	jN = *(*int32)(unsafe.Add(a, _consts[11]))
	b4 = jN
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3986(m, b4, 16801155, 0)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		g = b4
		h = dA
		i = dB
		j = dC
		k = dD
		l = c
		n = 17
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6638(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b1, b2, b3, b4, b5, o, b6, b7, b8, b9, ca, cb, d, aD, aE int32
	var aF, aG, aH, cc, cd, ce, cf, cg, ch, ci, p, cj, ck, aI, aJ, aK int32
	var cl, cm, R, S, T, k, U, cn, aL, co, cp, q, cq, cr, A, cs int32
	var ct, V, r, cu, cv, cw, cx, cy, cz, B, cA, cB, cC, cD, cE, aj int32
	var aM, aN, l, W, cF, cG, cH, cI, cJ, cK, cL, aO, cM, aP, aQ, cN int32
	var h, C, aR, cO, ak, aS, cP, al, am, aT, cQ, X, cR, aU, cS, cT int32
	var an, cU, aV, cV, s, Y, D, Z, aW, cW, aX, aY, E, aZ, a0, a1 int32
	var cX, a2, a3, a4, a5, ao, cY, a6, a7, a8, a9, ba, cZ, c0, bb, c1 int32
	var f, c2, c3, bc, aa, c4, c5, c6, c7, c8, c9, da, F, db, dc, dd int32
	var bd, be, de, ap, df, bf, g, ab, dg, bg, dh, bh, G, di, dj, dk int32
	var ac, dl, dm, bi, t, ad, dn, do, dp, dq, ae, u, af, dr, bj, ds int32
	var dt, du, dv, dw, v, dx, dy, dz, dA, dB, dC, bk, w, H, i, bl int32
	var bm, dD, dE, dF, dG, dH, dI, dJ, aq, dK, dL, bn, bo, bp, e, bq int32
	var I, ar, dM, ag, br, as, dN, dO, bs, bt, at, au, bu, dP, bv, av int32
	var bw, dQ, bx, x, ah, J, ai, by, dR, bz, bA, K, bB, bC, bD, dS int32
	var bE, bF, bG, bH, aw, dT, bI, bJ, bK, bL, bM, dU, dV, bN, dW, n int32
	var dX, bO, ax, dY, bP, dZ, d0, j, d1, d2, d3, bQ, d4, d5, bR, bS int32
	var d6, d7, d8, d9, ea, eb, y, ec, ed, ee, ef, eg, eh, bT, ay, bU int32
	var bV, ei, bW, ej, az, ek, bX, bY, bZ, b0, el, aA, em, aB, en, eo int32
	var ep, aC, eq, er, L, N, O, P, Q, es, et, eu, ev, ew, ex, z int32
	var ey, ez, eA int32
	_, _ = d3, eo
	c = 0
	b1 = m.G1
	if b1 == 2 {
		goto v
	}
	d = l0
	aD = c
	aE = c
	aF = c
	aG = c
	aH = c
w:
	cc = m.G1
	if cc == 2 {
		goto x
	}
	p = c
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	R = aD
	S = aE
	T = aF
	k = aG
	U = aH
A:
	cn = m.G1
	aL = 0
	if base.B2i32(cn == aL)|base.B2i32(p == aL) != 0 {
		goto B
	}
	q = T
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	A = S
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
	V = R
	r = U
G:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	ap = V
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	g = ap
	ab = A
K:
	dg = m.G1
	if dg == 0 {
		goto L
	}
	G = ab
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
	ac = g
O:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	bi = ac
Q:
	t = bi
	ad = G
f:
	dn = m.G1
	if dn == 0 {
		goto R
	}
	ae = ad
	u = q
	af = r
S:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bT = t
	ay = ae
	bU = u
	bV = af
W:
	ei = m.G1
	if ei == 0 {
		goto X
	}
	aB = bT
Y:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 4) != 0 {
		goto Z
	}
aa:
	aC = aB
l:
	eq = m.G1
	if eq == 0 {
		goto ab
	}
g:
	er = m.G1
	if er == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = b6
	aD = cb
	aE = b7
	aF = ca
	aG = b8
	aH = b9
	goto w
d:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = Q
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = O
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
	m.StepsLeft = b
	return 0
x:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	p = ci
	goto y
z:
	ck = m.G0
	aI = ck - 16
	m.G0 = aI
	aJ = d + 12
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 10
	aK = d + 4
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	R = aK
	S = cm
	T = cl
	k = aI
	U = aJ
	goto A
B:
	m.StepsLeft = b - 1
	co = Fn8463(m, S, T)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		L = R
		N = S
		O = T
		P = U
		Q = 0
		goto d
	}
	q = co
	goto C
D:
	cr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = cr
	goto E
F:
	if A != 0 {
		ct = *(*int32)(unsafe.Add(a, uint32(R)))
		V = ct
		r = k + 12
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	goto g
H:
	cv = m.G1
	if cv == 2 {
		goto ad
	}
	aj = V
	aM = c
	aN = c
	l = A
	W = r
ae:
	cF = m.G1
	if cF == 2 {
		goto af
	}
	aO = c
ag:
	cM = m.G1
	if cM == 0 {
		goto ah
	}
	h = aj
	C = aM
	aR = aN
ai:
	cO = m.G1
	if cO == 0 {
		goto aj
	}
	am = aR
	aT = c
ak:
	cQ = m.G1
	if cQ == 0 {
		goto al
	}
	X = h
am:
	cR = m.G1
	aU = 0
	if base.B2i32(cR == aU)|base.B2i32(aO == aU) != 0 {
		goto an
	}
	an = X
ao:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
	aV = an
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	bc = l
as:
	aa = bc
h:
	c4 = m.G1
	if c4 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = 1
	de = m.G1
	if de == be {
		L = V
		N = A
		O = q
		P = r
		Q = be
		goto d
	}
	ap = bd
	goto I
ad:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aj = cA
	aM = cE
	aN = cD
	l = cB
	W = cC
	goto ae
au:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = C
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bd = 0
	goto m
af:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aO = cL
	goto ag
ah:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	cN = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	h = cN
	C = aQ
	aR = aP
	goto ai
aj:
	if h == 0 {
		goto av
	}
	if h&3 != 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak&31 != 26 {
		goto i
	}
	if ak&127002 == 53274 {
		goto i
	}
	if ak&131072 != 0 {
		goto aw
	}
	aS = 1610612736
ax:
	al = aS
ay:
	am = al
	aT = base.B2i32(al&67108864 == 0)
	goto ak
av:
	aa = 0
	goto h
i:
	cP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	al = cP
	goto ay
aw:
	aS = 1879048193
	goto ax
al:
	if aT != 0 {
		aV = h
		goto aq
	}
	X = h + 12
	goto am
an:
	m.StepsLeft = b - 1
	cS = Fn7457(m, X, l, W)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto au
	}
	an = cS
	goto ao
ap:
	aa = base.B2i32(an != 0)
	goto h
ar:
	s = 0
	if 174 < uint32(l) {
		goto az
	}
	Y = l
aA:
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	Z = D + am&524287*20
	aW = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aW == 0 {
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if uint32(cW) < 10 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, _consts[102]))
	aY = aX + aW<<4 - 16
	if aY == 0 {
		f = s
		goto a
	}
	E = aY
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if Y != aZ {
		goto aC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a9 = D + cX&524287*20
aD:
	ba = 20
	cZ = base.I32_div_s(a9-D, ba)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(D+cZ&524287*ba+16))))
	bb = 1
	c1 = c0 - bb
	*(*uint8)(unsafe.Add(a, uint32(C+15))) = uint8(c1)
	f = bb
a:
	if f == 0 {
		aa = f
		goto h
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+15)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2<<2+aV+12)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c3
	bc = f
	goto as
az:
	Y = int32(uint32(l) >> 4)
	goto aA
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if a4 == 524287 {
		f = s
		goto a
	}
	a5 = a4
	ao = Z
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if cY == Y {
		a9 = ao
		goto aD
	}
	a6 = 524287
	a7 = D + a5&a6*20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	if a8 != a6 {
		a5 = a8
		ao = a7
		goto aE
	}
	f = s
	goto a
aF:
	f = s
	goto a
o:
	a3 = aX + a2<<4 - 16
	if a3 != 0 {
		E = a3
		goto aB
	}
	goto aF
aC:
	if uint32(Y) < uint32(aZ) {
		goto aG
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if a1 != 0 {
		a2 = a1
		goto o
	}
	f = s
	goto a
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if a0 == 0 {
		f = s
		goto a
	}
	a2 = a0
	goto o
at:
	m.G0 = C + 16
	bd = aa
	goto m
J:
	if ap == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = bf
	ab = base.B2i32(bf == 0)
	goto K
L:
	if ab != 0 {
		t = g
		ad = ab
		goto f
	}
	bg = g & 3
	if bg != 0 {
		t = g
		ad = bg
		goto f
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bh = dh & 1
	if bh != 0 {
		t = g
		ad = bh
		goto f
	}
	G = d + 20
	goto M
N:
	m.StepsLeft = b - 1
	dj = Fn6653(m, g, 3709, G, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		L = g
		N = G
		O = q
		P = r
		Q = 2
		goto d
	}
	ac = dj
	goto O
P:
	if ac != 0 {
		bT = ac
		ay = G
		bU = q
		bV = r
		goto W
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = dm
	goto Q
R:
	do = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = dq
	u = dp
	af = do
	goto S
T:
	bj = 0
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	bk = bj
	w = t
	H = af
	i = ae
	bl = c
	bm = c
aI:
	dD = m.G1
	if dD == 2 {
		goto aJ
	}
	aq = c
aK:
	dK = m.G1
	if dK == 0 {
		goto aL
	}
	e = bk
	bq = bj
	I = bl
	ar = bm
aM:
	dM = m.G1
	if dM == 0 {
		goto aN
	}
	ax = i
aO:
	dY = m.G1
	bP = 0
	if base.B2i32(dY == bP)|base.B2i32(aq == bP) != 0 {
		goto aP
	}
aQ:
	d0 = m.G1
	if d0 == 0 {
		goto e
	}
	j = ax
b:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
aS:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aq == 1) != 0 {
		goto aT
	}
e:
	d5 = m.G1
	if d5 == 0 {
		goto aU
	}
p:
	ef = m.G1
	if ef == 1 {
		L = t
		N = ae
		O = u
		P = af
		Q = 3
		goto d
	}
	goto U
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 24
	dw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bk = dy
	w = dC
	H = dB
	i = dx
	bl = dz
	bm = dA
	goto aI
q:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bS
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ar
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	goto p
aJ:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aq = dJ
	goto aK
aL:
	dL = m.G0
	bn = dL - 16
	m.G0 = bn
	bo = H + 12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	bq = base.B2i32(bp == 0)
	I = bn
	ar = bo
	goto aM
aN:
	if bq != 0 {
		j = i
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ag == 0 {
		j = i
		goto b
	}
	br = e & 3
	if br == 0 {
		goto aV
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bt&67108864 != 0 {
		j = i
		goto b
	}
	at = bt
r:
	if ag&3 != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(ag)))
	if au&31 != 26 {
		goto j
	}
	if au&127002 == 53274 {
		goto j
	}
	if au&131072 != 0 {
		goto aW
	}
	bu = 1610612736
aX:
	bv = bu
aY:
	if at != bv {
		j = i
		goto b
	}
	if br != 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av&31 != 26 {
		goto k
	}
	if av&127002 == 53274 {
		goto k
	}
	if av&131072 != 0 {
		goto aZ
	}
	bw = 1610612736
a0:
	bx = bw
a1:
	x = 0
	if 174 < uint32(u) {
		goto a2
	}
	ah = u
a3:
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	ai = J + bx&524287*20
	by = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if by == 0 {
		goto s
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if uint32(dR) < 10 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, _consts[102]))
	bA = bz + by<<4 - 16
	if bA == 0 {
		n = x
		goto c
	}
	K = bA
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if ah != bB {
		goto a5
	}
	dS = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bL = J + dS&524287*20
a6:
	bM = 20
	dU = base.I32_div_s(bL-J, bM)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(J+dU&524287*bM+16))))
	bN = 1
	dW = dV - bN
	*(*uint8)(unsafe.Add(a, uint32(I+15))) = uint8(dW)
	n = bN
c:
	if n == 0 {
		j = i
		goto b
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+15)))
	*(*int32)(unsafe.Add(a, uint32(e+dX<<2+12))) = w
	if w == 0 {
		goto e
	}
	bO = w & 3
	if bO != 0 {
		goto e
	}
	ax = bO
	goto aO
aV:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(as&31 == 26)&base.B2i32(as&127002 != 53274) == 0 {
		goto a7
	}
	if as&131072 != 0 {
		goto a8
	}
	bs = 1610612736
a9:
	at = bs
	goto r
a7:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	if dN&4 != 0 {
		j = i
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e+8)))
	at = dO
	goto r
a8:
	bs = 1879048193
	goto a9
j:
	dP = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	bv = dP
	goto aY
aW:
	bu = 1879048193
	goto aX
k:
	dQ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bx = dQ
	goto a1
aZ:
	bw = 1879048193
	goto a0
a2:
	ah = int32(uint32(u) >> 4)
	goto a3
s:
	bG = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if bG == 524287 {
		n = x
		goto c
	}
	bH = bG
	aw = ai
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if dT == ah {
		bL = aw
		goto a6
	}
	bI = 524287
	bJ = J + bH&bI*20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	if bK != bI {
		bH = bK
		aw = bJ
		goto ba
	}
	n = x
	goto c
bb:
	n = x
	goto c
t:
	bF = bz + bE<<4 - 16
	if bF != 0 {
		K = bF
		goto a4
	}
	goto bb
a5:
	if uint32(ah) < uint32(bB) {
		goto bc
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if bD != 0 {
		bE = bD
		goto t
	}
	n = x
	goto c
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if bC == 0 {
		n = x
		goto c
	}
	bE = bC
	goto t
aP:
	m.StepsLeft = b - 1
	Fn4460(m, e, w)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bR = ax
		bS = 0
		goto q
	}
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	goto aS
aT:
	m.StepsLeft = b - 1
	d3 = Fn8463(m, j, H)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	d4 = m.G1
	if d4 == bQ {
		bR = j
		bS = bQ
		goto q
	}
	goto e
aU:
	m.G0 = I + 16
	goto p
V:
	eh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = eh
	aC = 1
	goto l
X:
	bW = 2
	ej = m.G0
	az = ej - 16
	m.G0 = az
	ek = *(*int32)(unsafe.Add(a, _consts[96]))
	bX = *(*int32)(unsafe.Add(a, _consts[80]))
	if bX != 0 {
		aA = bX
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	if b0 == bZ {
		aA = bZ
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	aA = el
u:
	em = *(*int32)(unsafe.Add(a, uint32(ek+44)))
	m.G0 = az + 16
	if em == aA {
		aC = bW
		goto l
	}
	aB = bW
	goto Y
Z:
	m.StepsLeft = b - 1
	eo = Fn6654(m, ay)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		L = aB
		N = ay
		O = bU
		P = bV
		Q = 4
		goto d
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aC
	goto g
ac:
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
}
func Fn6779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cI, cJ, cK, cL, cM, A, cN, cO, cP, cQ, cR, cS, cT, e, d int32
	var c, a0, bH, bI, av, cU, cV, cW, cX, cY, cZ, c0, g, c1, c2, bJ int32
	var c3, w, t, c4, aw, c5, bK, c6, c7, a1, c8, X, J, c9, da, db int32
	var Y, a2, a3, ax, dc, dd, K, Z, aa, de, bL, df, a4, dg, dh, di int32
	var dj, dk, ay, dl, dm, dn, do, B, az, bM, bN, dp, dq, dr, ds, dt int32
	var du, dv, ab, dw, dx, bO, dy, aA, x, dz, bP, dA, bQ, dB, dC, bR int32
	var dD, dE, bS, aB, dF, dG, bT, dH, aC, dI, dJ, dK, dL, L, dM, dN int32
	var dO, dP, aD, aE, dQ, dR, dS, dT, dU, dV, aF, dW, dX, dY, bU, bV int32
	var dZ, bW, bX, d0, bY, bZ, h, b0, f, d1, ac, a5, y, d2, b1, d3 int32
	var d4, d5, b2, d6, d7, d8, d9, ea, eb, N, ec, ed, ee, ef, eg, eh int32
	var b3, b4, a6, C, b5, D, ei, ej, ek, el, em, en, eo, O, ep, eq int32
	var a7, er, b6, b7, b8, ad, i, E, a8, es, s, b9, et, ca, aG, eu int32
	var cb, ae, ev, ew, ex, ey, ez, F, eA, eB, eC, eD, eE, eF, eG, a9 int32
	var af, ba, cc, cd, aH, aI, eH, eI, eJ, eK, eL, eM, eN, aJ, eO, eP int32
	var ce, aK, aL, eQ, eR, aM, eS, cf, cg, eT, eU, ag, eV, ch, aN, eW int32
	var ci, eX, cj, eY, P, eZ, ck, e0, cl, bb, bc, e1, e2, e3, bd, e4 int32
	var be, bf, bg, bh, bi, e5, e6, e7, e8, e9, fa, G, fb, fc, fd, cm int32
	var fe, cn, u, ff, fg, co, fh, fi, fj, aO, fk, fl, fm, bj, fn, cp int32
	var cq, cr, aP, bk, bl, fo, fp, fq, bm, fr, bn, fs, cs, ct, cu, ft int32
	var cv, bo, cw, bp, bq, fu, cx, fv, br, bs, fw, fx, fy, cy, cz, fz int32
	var ah, ai, aj, ak, al, am, fA, fB, fC, fD, fE, fF, Q, fG, fH, fI int32
	var cA, fJ, v, fK, fL, cB, an, fM, fN, aQ, fO, fP, fQ, aR, fR, fS int32
	var fT, z, fU, fV, bt, cC, bu, aS, fW, fX, ao, ap, fY, cD, bv, aT int32
	var bw, fZ, f0, f1, aU, aV, f2, f3, f4, cE, bx, aW, aX, by, f5, cF int32
	var f6, aY, bz, f7, f8, f9, aZ, bA, bB, bC, bD, bE, ga, cG, gb, gc int32
	var aq, ar, R, as, at, au, gd, ge, gf, S, T, H, U, V, W, gg int32
	var cH, gh, gi, gj, bF, bG, gk, gl, gm, j, k, l, n, o, p, q int32
	var gn, gp, gq, gr, gs, gt, I, gu, gv, gw int32
	_ = fg
	r = 0
	cI = m.G1
	if cI == 2 {
		goto m
	}
	e = l0
	d = l1
	c = l2
	a0 = r
	bH = r
	bI = r
	av = r
n:
	cU = m.G1
	if cU == 2 {
		goto o
	}
	g = r
p:
	c1 = m.G1
	if c1 == 0 {
		goto q
	}
	w = bH
	t = bI
r:
	c4 = m.G1
	if c4 == 0 {
		goto s
	}
	aw = a0
t:
	c5 = m.G1
	bK = 0
	if base.B2i32(c5 == bK)|base.B2i32(g == bK) != 0 {
		goto u
	}
	a1 = av
v:
	c8 = m.G1
	if c8 == 0 {
		h = aw
		b0 = w
		f = a1
		goto w
	}
	X = aw
	J = a1
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	K = X
	Z = w
	aa = J
z:
	de = m.G1
	if Z != 0 {
		goto A
	}
	bL = 1
B:
	if bL != 0 {
		goto C
	}
	bX = Z
D:
	d0 = m.G1
	if d0 == 0 {
		goto E
	}
	bZ = bX
F:
	h = K
	b0 = bZ
	f = aa
w:
	d1 = m.G1
	if d1 == 0 {
		goto G
	}
	y = b0
H:
	d2 = m.G1
	if y != 0 {
		goto I
	}
	b1 = 1
J:
	if b1 != 0 {
		goto K
	}
L:
	d5 = m.G1
	if e != 0 {
		goto M
	}
	b2 = 1
N:
	if b2 != 0 {
		goto O
	}
	an = h
P:
	fM = m.G1
	if fM == 0 {
		goto Q
	}
	aQ = e
R:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	aR = aQ
T:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	z = an
V:
	fU = m.G1
	if fU == 0 {
		goto W
	}
	cC = aR
X:
	bu = cC
	aS = z
Y:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
aa:
	ao = bu
	ap = aS
e:
	fY = m.G1
	if fY == 0 {
		goto ab
	}
	cD = ao
	bv = ap
	aT = y
	bw = f
ac:
	fZ = m.G1
	if fZ == 0 {
		goto ad
	}
	aU = cD
	aV = d
ae:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
ag:
	f4 = m.G1
	if f4 == 0 {
		goto ah
	}
	cE = aU
	bx = aV
	aW = bv
	aX = aT
	by = bw
ai:
	f5 = m.G1
	if f5 == 0 {
		goto aj
	}
	aY = cE
	bz = c
ak:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	f9 = m.G1
	if f9 == 0 {
		goto an
	}
	aZ = aY
	bA = bx
	bB = bz
	bC = aW
	bD = aX
	bE = by
ao:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(g == 9) != 0 {
		goto ap
	}
aq:
	gc = m.G1
	if gc == 0 {
		goto ar
	}
	aq = aZ
	ar = bA
	R = bB
	as = bC
	at = bD
	au = bE
g:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 10) != 0 {
		goto as
	}
at:
	gf = m.G1
	if gf == 0 {
		goto au
	}
	S = aq
	T = ar
	H = R
	U = as
	V = at
	W = au
b:
	gg = m.G1
	if gg == 0 {
		goto av
	}
	bF = S
	bG = T
aw:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(g == 11) != 0 {
		goto ax
	}
ay:
	gm = m.G1
	if gm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 28
	cM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = cN
	d = cT
	c = cO
	a0 = cP
	bH = cQ
	bI = cR
	av = cS
	goto n
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = q
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = p
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 28
	m.StepsLeft = b
	return 0
o:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g = c0
	goto p
q:
	c2 = m.G0
	bJ = c2 - 48
	m.G0 = bJ
	c3 = *(*int32)(unsafe.Add(a, _consts[103]))
	w = base.B2i32(c3 != c)
	t = bJ
	goto r
s:
	if w != 0 {
		X = a0
		J = av
		goto x
	}
	aw = 18074804
	goto t
u:
	m.StepsLeft = b - 1
	c6 = Fn6766(m)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = e
		k = d
		l = c
		n = aw
		o = w
		p = av
		q = 0
		goto a
	}
	a1 = c6
	goto v
y:
	if c == 0 {
		S = e
		T = d
		H = c
		U = X
		V = w
		W = J
		goto b
	}
	if c&3 != 0 {
		S = e
		T = d
		H = c
		U = X
		V = w
		W = J
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if da&31 != 12 {
		S = e
		T = d
		H = c
		U = X
		V = w
		W = J
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = db & -2
	a2 = Y
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 18074740 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if a3 != 0 {
		a2 = a3
		goto aA
	}
	S = e
	T = d
	H = c
	U = a3
	V = Y
	W = J
	goto b
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dc = base.B2i32(ax == 0)
	if ax == 0 {
		cD = e
		bv = dc
		aT = Y
		bw = ax
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	K = dd
	Z = base.B2i32(Y != 18074840)
	aa = ax
	goto z
A:
	bL = de
	goto B
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 1) != 0 {
		goto aC
	}
	bW = Z
aD:
	bX = bW
	goto D
aC:
	a4 = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	B = aa
	az = c
	bM = a4
	bN = a4
aF:
	dp = m.G1
	if dp == 2 {
		goto aG
	}
	ab = a4
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	aA = bM
	x = bN
aJ:
	dz = m.G1
	if aA != 0 {
		goto aK
	}
	bP = 1
aL:
	if bP == 0 {
		goto c
	}
	dA = m.G1
	bQ = 0
	if base.B2i32(dA == bQ)|base.B2i32(ab == bQ) != 0 {
		goto aM
	}
	bR = aA
aN:
	dD = m.G1
	if dD == 0 {
		goto aO
	}
	aB = bR
aP:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(ab == 1) != 0 {
		goto aQ
	}
	aC = aB
aR:
	dI = m.G1
	if dI == 0 {
		goto aS
	}
aT:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ab == 2) != 0 {
		goto aU
	}
	L = aC
aV:
	dM = m.G1
	if dM == 0 {
		goto aW
	}
aX:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ab == 3) != 0 {
		goto aY
	}
c:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bV = 1
	dZ = m.G1
	if dZ == bV {
		j = e
		k = d
		l = c
		n = K
		o = Z
		p = aa
		q = bV
		goto a
	}
	bW = bU
	goto aD
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	dm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	B = dl
	az = do
	bM = dm
	bN = dn
	goto aF
f:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aE
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = x
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	bU = 0
	goto i
aG:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ab = dv
	goto aH
aI:
	dx = m.G0
	bO = dx - 32
	m.G0 = bO
	dy = *(*int32)(unsafe.Add(a, uint32(B+2500)))
	aA = dy
	x = bO
	goto aJ
aK:
	bP = dz
	goto aL
aM:
	m.StepsLeft = b - 1
	dB = Fn6768(m, x, 16, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aD = aA
		aE = 0
		goto f
	}
	bR = dB
	goto aN
aO:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(dE) <= 1 {
		goto a0
	}
	bS = 4
a1:
	aB = bS
	goto aP
a0:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	bS = 5
	goto a1
aQ:
	m.StepsLeft = b - 1
	dG = Fn3267(m, x, aB, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dH = m.G1
	if dH == bT {
		aD = aB
		aE = bT
		goto f
	}
	aC = dG
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn9822(m, x, 16)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	dK = Fn6769(m, 18074804, B, aC)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aD = aC
		aE = 2
		goto f
	}
	L = dK
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	if az == 0 {
		goto c
	}
	if L == 0 {
		goto c
	}
	if L&3 != 0 {
		goto c
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4460(m, az, L)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		aD = L
		aE = 3
		goto f
	}
	goto c
aZ:
	m.G0 = x + 32
	bU = B
	goto i
E:
	bY = base.B2i32(K == 0)
	if K == 0 {
		S = e
		T = d
		H = c
		U = K
		V = bY
		W = aa
		goto b
	}
	bZ = bY
	goto F
G:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if ac != 1 {
		cE = e
		bx = d
		aW = h
		aX = ac
		by = f
		goto ai
	}
	if 2 <= uint32(e) {
		aZ = e
		bA = d
		bB = c
		bC = h
		bD = ac
		bE = f
		goto ao
	}
	if c == 0 {
		aq = e
		ar = d
		R = c
		as = h
		at = ac
		au = f
		goto g
	}
	if c&3 != 0 {
		aq = e
		ar = d
		R = c
		as = h
		at = ac
		au = f
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&2048 != 0 {
		aq = e
		ar = d
		R = c
		as = h
		at = a5
		au = f
		goto g
	}
	y = base.B2i32(a5&16415 != 16389)
	goto H
I:
	b1 = d2
	goto J
K:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 2) != 0 {
		goto a2
	}
a3:
	goto L
a2:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = e
		k = d
		l = c
		n = h
		o = y
		p = f
		q = 2
		goto a
	}
	goto a3
M:
	b2 = d5
	goto N
O:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 3) != 0 {
		goto a4
	}
	v = h
a5:
	fK = m.G1
	if fK == 0 {
		goto a6
	}
	an = v
	goto P
a4:
	d7 = m.G1
	if d7 == 2 {
		goto a7
	}
	b3 = r
	b4 = r
	a6 = r
	C = h
	b5 = r
	D = f
a8:
	ei = m.G1
	if ei == 2 {
		goto a9
	}
	O = r
ba:
	ep = m.G1
	if ep == 0 {
		goto bb
	}
	b8 = 0
	ad = b3
	i = b4
	E = b5
	a8 = r
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	s = a6
	b9 = a8
be:
	et = m.G1
	if et == 0 {
		goto bf
	}
	aG = ad
bg:
	eu = m.G1
	cb = 0
	if base.B2i32(eu == cb)|base.B2i32(O == cb) != 0 {
		goto bh
	}
	cn = aG
bi:
	u = cn
bj:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(O == 1) != 0 {
		goto bk
	}
bl:
	fi = m.G1
	if fi == 0 {
		goto bm
	}
	aO = C
bn:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(O == 2) != 0 {
		goto bo
	}
bp:
	fm = m.G1
	if fm == 0 {
		goto bq
	}
	aP = i
	bk = aO
	bl = D
br:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(O == 3) != 0 {
		goto bs
	}
	bm = aP
bt:
	fr = m.G1
	if fr == 0 {
		goto bu
	}
	cv = u
	bo = bm
	cw = s
	bp = bk
	bq = bl
bv:
	fu = m.G1
	if fu == 0 {
		goto bw
	}
	br = cv
	bs = bp
bx:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(O == 4) != 0 {
		goto by
	}
bz:
	fy = m.G1
	if fy != 0 {
		goto bA
	}
	cy = 1
bB:
	cz = cy
bC:
	fz = m.G1
	if fz == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fJ = m.G1
	if fJ == 1 {
		j = e
		k = d
		l = c
		n = h
		o = y
		p = f
		q = 3
		goto a
	}
	v = cA
	goto a5
a7:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 24
	eb = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	ed = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(N)+20))
	b3 = ee
	b4 = ef
	a6 = eh
	C = ec
	b5 = eg
	D = ed
	goto a8
d:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = am
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aj
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 24
	cA = 0
	goto j
a9:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	O = eo
	goto ba
bb:
	eq = m.G0
	a7 = eq - 16
	m.G0 = a7
	er = *(*int32)(unsafe.Add(a, uint32(C)))
	b6 = er + 31
	b7 = int32(uint32(b6) >> 5)
	b8 = b6
	ad = a7
	i = b7
	E = a7
	a8 = base.B2i32(b7 == 0)
	goto bc
bd:
	if a8 != 0 {
		cv = ad
		bo = i
		cw = a6
		bp = C
		bq = D
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	s = i << 2
	b9 = base.B2i32(8191 < uint32(b8))
	goto be
bf:
	if b9 != 0 {
		aG = E + 12
		goto bg
	}
	ca = ad - (s+15)&1073741808
	m.G0 = ca
	u = ca
	goto bj
bh:
	ae = 0
	ev = m.G1
	if ev == 2 {
		goto bE
	}
	a9 = aG
	af = s
	ba = 1
	cc = ae
	cd = ae
	aH = ae
	aI = ae
bF:
	eH = m.G1
	if eH == 2 {
		goto bG
	}
	aJ = ae
bH:
	eO = m.G1
	if eO == 0 {
		goto bI
	}
	aK = cc
	aL = cd
bJ:
	eQ = m.G1
	if eQ == 0 {
		goto bK
	}
	aM = a9
bL:
	eS = m.G1
	cf = 0
	if base.B2i32(eS == cf)|base.B2i32(aJ == cf) != 0 {
		goto bM
	}
bN:
	eU = m.G1
	if eU == 0 {
		goto bO
	}
	ag = aM
bP:
	eV = m.G1
	if eV == 0 {
		goto bQ
	}
	aN = aK
bR:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(aJ == 1) != 0 {
		goto bS
	}
	P = aN
bT:
	eZ = m.G1
	if eZ == 0 {
		goto bU
	}
	bb = aH
	bc = aI
bV:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aJ == 2) != 0 {
		goto bW
	}
	bd = ag
bX:
	e4 = m.G1
	if e4 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fe = m.G1
	if fe == 1 {
		ah = aG
		ai = i
		aj = s
		ak = C
		al = D
		am = 0
		goto d
	}
	cn = cm
	goto bi
bE:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 28
	ez = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(F)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a9 = eA
	af = eG
	ba = eB
	cc = eC
	cd = eD
	aH = eE
	aI = eF
	goto bF
h:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bi
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bh
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 28
	cm = 0
	goto k
bG:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aJ = eN
	goto bH
bI:
	eP = m.G0
	ce = eP - 16
	m.G0 = ce
	aK = base.B2i32(0 <= af)
	aL = ce
	goto bJ
bK:
	if aK != 0 {
		ag = a9
		goto bP
	}
	eR = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = eR
	goto bL
bM:
	cg = 0
	m.StepsLeft = b - 1
	Fn3986(m, aM, 16965297, cg)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		be = aM
		bf = aK
		bg = aH
		bh = aI
		bi = cg
		goto h
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ch
	aN = ch
	goto bR
bS:
	ci = 0
	m.StepsLeft = b - 1
	eX = Fn4452(m, aN, ci, 32794, 1610612736, ci, 16)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eY = m.G1
	if eY == cj {
		be = ag
		bf = aN
		bg = aH
		bh = aI
		bi = cj
		goto h
	}
	P = eX
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	ck = P + 12
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(e0)
	cl = P + 4
	*(*int64)(unsafe.Add(a, uint32(cl))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = P
	bb = ck
	bc = cl
	goto bV
bW:
	m.StepsLeft = b - 1
	e2 = Fn4585(m, af)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		be = ag
		bf = P
		bg = bb
		bh = bc
		bi = 2
		goto h
	}
	bd = e2
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = af
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(ba)
	m.G0 = aL + 16
	cm = bd
	goto k
bk:
	m.StepsLeft = b - 1
	fg = Fn6768(m, u, s, i)
	a = m.M
	b = m.StepsLeft
	co = 1
	fh = m.G1
	if fh == co {
		ah = u
		ai = i
		aj = s
		ak = C
		al = D
		am = co
		goto d
	}
	goto bl
bm:
	fj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aO = fj
	goto bn
bo:
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32, int32, int32))(m, D, u, i)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		ah = u
		ai = i
		aj = s
		ak = aO
		al = D
		am = 2
		goto d
	}
	goto bp
bq:
	bj = u + i<<2
	fn = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	cp = base.B2i32(1 < uint32(fn))
	if cp == 0 {
		goto bZ
	}
	cr = i
b0:
	aP = cr
	bk = bj
	bl = cp
	goto br
bZ:
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cq
	cr = i + cq
	goto b0
bs:
	m.StepsLeft = b - 1
	fp = Fn3267(m, u, aP, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		ah = u
		ai = aP
		aj = s
		ak = bk
		al = bl
		am = 3
		goto d
	}
	bm = fp
	goto bt
bu:
	if s != 0 {
		goto b1
	}
b2:
	bn = E + 12
	fs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fs == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bn)))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = ct
	if cs == ct {
		goto l
	}
	cu = cs + 4
	ft = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(cu))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, ft)
	a = m.M
	b = m.StepsLeft
l:
	cz = bm
	goto bC
b1:
	base.MemoryFill(m, u, int32(0), s)
	goto b2
bw:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	cx = 8
	fv = *(*int32)(unsafe.Add(a, uint32(bp+cx)))
	br = E + cx
	bs = fv
	goto bx
by:
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32, int32, int32))(m, bq, br, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		ah = br
		ai = bo
		aj = cw
		ak = bs
		al = bq
		am = 4
		goto d
	}
	goto bz
bA:
	cy = bo
	goto bB
bD:
	m.G0 = E + 16
	cA = cz
	goto j
a6:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	fL = base.B2i32(v == 0)
	if v == 0 {
		ao = fL
		ap = v
		goto e
	}
	cB = base.B2i32(v&3 == 0)
	if v&3 == 0 {
		bu = cB
		aS = v
		goto Y
	}
	ao = cB
	ap = v
	goto e
Q:
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = fN
	goto R
S:
	m.StepsLeft = b - 1
	fP = Fn6091(m, aQ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		j = aQ
		k = d
		l = c
		n = an
		o = y
		p = f
		q = 4
		goto a
	}
	aR = fP
	goto T
U:
	m.StepsLeft = b - 1
	fS = Fn6769(m, an, f, aR)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		j = aR
		k = d
		l = c
		n = an
		o = y
		p = f
		q = 5
		goto a
	}
	z = fS
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	fV = base.B2i32(z == 0)
	if z == 0 {
		ao = fV
		ap = z
		goto e
	}
	bt = z & 3
	if bt != 0 {
		ao = bt
		ap = z
		goto e
	}
	cC = bt
	goto X
Z:
	m.StepsLeft = b - 1
	Fn4460(m, c, aS)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		j = bu
		k = d
		l = c
		n = aS
		o = y
		p = f
		q = 6
		goto a
	}
	goto aa
ab:
	m.G0 = t + 48
	m.StepsLeft = b
	return c
ad:
	f0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = f0
	f1 = *(*int32)(unsafe.Add(a, _consts[11]))
	aU = t + 32
	aV = f1
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3986(m, aV, 16816427, aU)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		j = aU
		k = aV
		l = c
		n = bv
		o = aT
		p = bw
		q = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aW+5))))
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cF
	f6 = *(*int32)(unsafe.Add(a, _consts[90]))
	aY = f6
	bz = cF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3986(m, aY, 16904438, t)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		j = aY
		k = bx
		l = bz
		n = aW
		o = aX
		p = by
		q = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cG = 1
	m.StepsLeft = b - 1
	Fn8594(m, aZ, 0, cG)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cG {
		j = aZ
		k = bA
		l = bB
		n = bC
		o = bD
		p = bE
		q = 9
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn4096(m, R)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = aq
		k = ar
		l = R
		n = as
		o = at
		p = au
		q = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	cH = 16
	gh = *(*int32)(unsafe.Add(a, uint32(H+cH)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh&-2)))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = gi
	gj = *(*int32)(unsafe.Add(a, _consts[90]))
	bF = t + cH
	bG = gj
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3986(m, bG, 16818214, bF)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		j = bF
		k = bG
		l = H
		n = U
		o = V
		p = W
		q = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e6, e7, e8, e9, fa, R, fb, fc, fd, fe, ff, fg, c, k, cK int32
	var ah, cL, n, fh, fi, fj, fk, fl, fm, fn, d, fo, fp, cM, bV, K int32
	var fq, fr, cN, cO, fs, cP, ai, ft, cQ, aJ, aK, fu, cR, bW, fv, fw int32
	var fx, fy, fz, S, fA, fB, fC, fD, fE, fF, bX, aL, aM, aN, cS, cT int32
	var fG, fH, fI, fJ, fK, fL, fM, bY, fN, fO, bZ, cU, fP, fQ, fR, aO int32
	var aP, b0, fS, cV, cW, fT, fU, E, fV, fW, cX, aQ, aR, b1, fX, cY int32
	var cZ, c0, fY, c1, c2, c3, c4, fZ, c5, f0, f1, c6, c7, c8, c9, f2 int32
	var f3, f4, f5, f6, f7, T, f8, f9, ga, da, gb, o, gc, U, gd, db int32
	var ge, dc, gf, gg, aS, gh, dd, gi, b2, b3, gj, gk, aj, gl, de, gm int32
	var gn, gp, gq, gr, df, gs, gt, aT, dg, gu, gv, gw, gx, gy, gz, gA int32
	var dh, gB, gC, aU, aV, gD, di, gE, gF, dj, gG, gH, gI, gJ, gK, gL int32
	var gM, dk, gN, gO, gP, dl, gQ, b4, gR, F, dm, V, gS, gT, W, gU int32
	var gV, dn, gW, gX, gY, gZ, g0, do, g1, g2, aW, dp, g3, g4, g5, g6 int32
	var g7, g8, g9, dq, ha, hb, aX, aY, hc, dr, hd, he, ds, hf, hg, hh int32
	var hi, hj, hk, hl, dt, hm, hn, ho, du, hp, b5, hq, q, hr, X, hs int32
	var l, aZ, ht, t, p, hu, hv, dv, dw, hw, dx, ak, hx, hy, b6, al int32
	var hz, a0, hA, hB, hC, hD, hE, am, hF, hG, hH, hI, hJ, Y, a1, dy int32
	var dz, dA, hK, hL, hM, hN, hO, hP, hQ, b7, hR, hS, L, dB, an, a2 int32
	var a3, hT, dC, hU, hV, ao, hW, b8, hX, b9, a4, hY, hZ, dD, a5, dE int32
	var h0, ca, h1, h2, cb, h3, dF, dG, dH, h4, dI, dJ, dK, h5, h6, h7 int32
	var h8, h9, ia, ap, ib, ic, id, dL, ie, a6, ig, dM, cc, a7, ih, cd int32
	var aq, a8, a9, ii, dN, dO, ba, v, w, ij, dP, x, bb, ik, dQ, dR int32
	var dS, ce, il, im, in, y, io, ip, iq, ir, dT, dU, is, z, ar, it int32
	var iu, iv, dV, iw, ix, iy, iz, iA, dW, iB, iC, bc, dX, iD, iE, iF int32
	var iG, iH, iI, iJ, dY, iK, iL, bd, be, iM, dZ, iN, iO, d0, iP, iQ int32
	var iR, iS, iT, iU, iV, d1, iW, iX, iY, d2, iZ, cf, i0, Z, bf, i1 int32
	var i2, i3, i4, d3, d4, i5, bg, bh, i6, cg, i7, i8, i9, ja, jb, bi int32
	var jc, jd, je, jf, bj, G, d5, d6, jg, jh, ji, jj, jk, jl, jm, bk int32
	var jn, jo, ch, d7, bl, ci, jp, d8, jq, jr, r, js, bm, jt, ju, d9 int32
	var jv, jw, cj, jx, jy, jz, jA, jB, ck, cl, cm, cn, jC, jD, jE, jF int32
	var jG, jH, bn, jI, jJ, jK, ea, jL, eb, as, bo, jM, ec, jN, jO, jP int32
	var jQ, jR, ed, jS, jT, bp, ee, jU, jV, jW, jX, jY, jZ, j0, ef, j1 int32
	var j2, bq, br, j3, eg, j4, j5, eh, j6, j7, j8, j9, ka, kb, kc, ei int32
	var kd, ke, kf, ej, kg, co, kh, aa, bs, N, O, ki, kj, ab, kk, bt int32
	var kl, km, kn, ko, kp, bu, kq, kr, ks, kt, P, ek, el, em, ku, kv int32
	var kw, kx, ky, kz, kA, en, kB, kC, cp, eo, at, kD, kE, cq, bv, cr int32
	var cs, kF, ep, kG, kH, bw, kI, eq, kJ, kK, ct, kL, kM, kN, kO, kP int32
	var kQ, bx, kR, kS, kT, er, kU, au, kV, by, kW, kX, kY, kZ, k0, bz int32
	var k1, k2, k3, k4, Q, es, et, eu, k5, k6, k7, k8, k9, la, lb, ev int32
	var lc, ld, cu, ew, av, le, lf, cv, bA, cw, cx, lg, ex, lh, li, bB int32
	var lj, ey, lk, ll, cy, lm, ln, lo, lp, lq, lr, bC, ls, lt, lu, ez int32
	var lv, bD, lw, lx, ly, lz, bE, aw, bF, bG, bH, lA, cz, lB, lC, lD int32
	var lE, lF, ax, lG, lH, lI, H, eA, eB, lJ, lK, lL, lM, lN, lO, lP int32
	var ac, lQ, eC, cA, I, lR, lS, eD, eE, lT, A, lU, ad, ay, lV, eF int32
	var lW, lX, lY, az, lZ, eG, l2, l3, l4, l5, l6, cB, l7, aA, aB, l8 int32
	var l9, ma, mb, mc, eH, md, aC, aD, aE, me, mf, mg, mh, mi, mj, aF int32
	var mk, ml, mm, cC, mn, bI, mo, eI, mp, mq, mr, ms, mt, eJ, mu, mv int32
	var bJ, eK, mw, mx, my, mz, mA, mB, mC, eL, mD, mE, bK, bL, mF, eM int32
	var mG, mH, eN, mI, mJ, mK, mL, mM, mN, mO, eO, mP, mQ, mR, eP, mS int32
	var cD, mT, u, s, B, C, D, mU, mV, mW, mX, mY, mZ, cE, m0, m1 int32
	var m2, bM, eQ, cF, m3, m4, m5, m6, m7, m8, m9, eR, na, nb, cG, nc int32
	var eS, eT, nd, ne, eU, nf, ng, nh, ni, nj, nk, nl, cH, nm, nn, no int32
	var eV, np, cI, nq, eW, nr, ns, nt, nu, nv, eX, nw, nx, bN, eY, ny int32
	var nz, nA, nB, nC, nD, nE, eZ, nF, nG, bO, bP, nH, e0, nI, nJ, e1 int32
	var nK, nL, nM, nN, nO, nP, nQ, e2, nR, nS, nT, e3, nU, e4, ae, nV int32
	var e, f, g, h, i, j, nW, nX, nY, nZ, n0, n1, af, n2, n3, n4 int32
	var n5, e5, n6, n7, aG, ag, n8, bQ, n9, bR, bS, bT, bU, oa, cJ, aH float64
	var aI float64
	J = 0
	e6 = m.G1
	if e6 == 2 {
		goto V
	}
	c = l0
	k = l1
	cK = J
	ah = J
	cL = J
	n = J
W:
	fh = m.G1
	if fh == 2 {
		goto X
	}
	d = J
Y:
	fo = m.G1
	if fo == 0 {
		goto Z
	}
	bV = cK
	K = cL
aa:
	fq = m.G1
	if fq == 0 {
		goto ab
	}
	aJ = bV
	aK = ah
ac:
	fu = m.G1
	cR = 0
	if base.B2i32(fu == cR)|base.B2i32(d == cR) != 0 {
		goto ad
	}
	o = aJ
ae:
	gc = m.G1
	if gc == 0 {
		goto af
	}
	U = aK
ag:
	gd = m.G1
	if U != 0 {
		goto ah
	}
	db = 1
ai:
	if db != 0 {
		goto aj
	}
ak:
	gg = m.G1
	if gg == 0 {
		goto al
	}
	aS = k
am:
	gh = m.G1
	if gh == 0 {
		goto an
	}
	b3 = aS
ao:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(d == 2) != 0 {
		goto ap
	}
aq:
	aj = b3
k:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 3) != 0 {
		goto ar
	}
	b4 = aj
as:
	gR = m.G1
	if gR == 0 {
		ae = b4
		goto c
	}
	F = b4
	dm = o
	V = U
at:
	gS = m.G1
	if gS == 0 {
		goto au
	}
	W = dm
av:
	gU = m.G1
	if gU == 0 {
		goto aw
	}
ax:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(d == 4) != 0 {
		goto ay
	}
	b5 = F
az:
	hq = m.G1
	if hq == 0 {
		ae = b5
		goto c
	}
	q = b5
aA:
	hr = m.G1
	if hr == 0 {
		goto aB
	}
	l = W
	aZ = V
aC:
	ht = m.G1
	if ht == 0 {
		goto aD
	}
	t = aZ
	p = n
aE:
	hu = m.G1
	if hu == 0 {
		goto aF
	}
	al = t
aG:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 5) != 0 {
		goto aH
	}
	a6 = l
aI:
	ig = m.G1
	if ig == 0 {
		goto aJ
	}
	cc = a6
	a7 = al
aK:
	ih = m.G1
	if ih == 0 {
		goto aL
	}
	aq = cc
	a8 = a7
	a9 = p
u:
	ii = m.G1
	if ii == 0 {
		goto aM
	}
	dO = aq
aN:
	ba = dO
	v = a8
	w = a9
l:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	x = q
	bb = ba
aP:
	ik = m.G1
	if ik == 0 {
		goto aQ
	}
	ce = bb
aR:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 6) != 0 {
		goto aS
	}
	y = x
aT:
	io = m.G1
	if io == 0 {
		goto aU
	}
	ar = ce
aV:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 7) != 0 {
		goto aW
	}
aX:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(d == 8) != 0 {
		goto aY
	}
	cf = y
aZ:
	i0 = m.G1
	if i0 == 0 {
		ae = cf
		goto c
	}
	Z = cf
	bf = ar
m:
	i1 = m.G1
	if i1 == 0 {
		goto a0
	}
	bh = bf
a1:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(d == 9) != 0 {
		goto a2
	}
	eb = Z
a3:
	as = eb
	bo = bh
v:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 10) != 0 {
		goto a4
	}
	co = as
a5:
	kh = m.G1
	if kh == 0 {
		ae = co
		goto c
	}
	aa = co
	bs = bo
	N = v
	O = w
n:
	ki = m.G1
	if ki == 0 {
		goto a6
	}
	ab = bs
a7:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 11) != 0 {
		goto a8
	}
	au = aa
a9:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 12) != 0 {
		goto ba
	}
	bD = c
bb:
	lw = m.G1
	if lw == 0 {
		goto bc
	}
bd:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(d == 13) != 0 {
		goto be
	}
bf:
	lz = m.G1
	if lz == 0 {
		goto bg
	}
	bE = bD
	aw = au
	bF = ab
	bG = N
	bH = O
bh:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 14) != 0 {
		goto bi
	}
	bI = bE
bj:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(d == 15) != 0 {
		goto bk
	}
	cD = aw
bl:
	mT = m.G1
	if mT == 0 {
		ae = cD
		goto c
	}
	u = bI
	s = cD
	B = bF
	C = bG
	D = bH
b:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 16) != 0 {
		goto bm
	}
	cI = u
bn:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(d == 17) != 0 {
		goto bo
	}
	e4 = s
bp:
	ae = e4
c:
	nV = m.G1
	if nV == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 24
	fa = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	fc = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(R)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = fb
	k = fg
	cK = fc
	ah = fd
	cL = fe
	n = ff
	goto W
a:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = j
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = i
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 24
	m.StepsLeft = b
	return 0
X:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	d = fn
	goto Y
Z:
	fp = m.G0
	cM = fp - 16
	m.G0 = cM
	bV = k & 1
	K = cM
	goto aa
ab:
	if bV == 0 {
		goto br
	}
bs:
	if c == 0 {
		goto w
	}
	if c&3 != 0 {
		goto w
	}
	ai = c + 4
f:
	ft = *(*int32)(unsafe.Add(a, uint32(ai)))
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cQ
	aJ = ft
	aK = cQ
	goto ac
br:
	fr = base.B2i32(k == 0)
	if k == 0 {
		aa = k
		bs = fr
		N = ah
		O = n
		goto n
	}
	cN = k & 2
	if cN != 0 {
		aa = k
		bs = cN
		N = ah
		O = n
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	fs = base.B2i32(cO&31 != 10)
	if cO&31 != 10 {
		F = k
		dm = fs
		V = ah
		goto at
	}
	goto bs
w:
	switch c {
	case 0:
		ai = 18723716
		goto f
	default:
	case 2:
		goto bt
	case 6:
		goto bu
	}
	if c&1 != 0 {
		goto bv
	}
	cP = 18725212
bw:
	ai = cP
	goto f
bu:
	ai = 18723712
	goto f
bt:
	ai = 18723708
	goto f
bv:
	cP = 18723644
	goto bw
ad:
	bW = 0
	fv = m.G1
	if fv == 2 {
		goto bx
	}
	bX = aK
	aL = aJ
	aM = 15
	aN = 20
	cS = bW
	cT = bW
by:
	fG = m.G1
	if fG == 2 {
		goto bz
	}
	bY = bW
bA:
	fN = m.G1
	if fN == 0 {
		goto bB
	}
	aO = bX
	aP = cS
	b0 = cT
bC:
	fS = m.G1
	cV = 0
	if base.B2i32(fS == cV)|base.B2i32(bY == cV) != 0 {
		goto bD
	}
	E = aO
bE:
	fV = m.G1
	fW = m.G1
	if fW != 0 {
		goto bF
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if E&3 != 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ&31 != 26 {
		goto o
	}
	if aQ&127002 == 53274 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ & -131078
	cZ = aQ
	c0 = cX
bG:
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	c1 = cZ
	c2 = c0
	c3 = base.B2i32(fY&64 == 0)
bH:
	if c3 != 0 {
		goto bI
	}
	c4 = 1
bJ:
	if c4 != 0 {
		goto bK
	}
bL:
	f1 = m.G1
	if f1 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gb = m.G1
	if gb == 1 {
		e = c
		f = k
		g = aJ
		h = aK
		i = n
		j = 0
		goto a
	}
	o = da
	goto ae
bx:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 24
	fz = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	fB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(S)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(S)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bX = fA
	aL = fF
	aM = fB
	aN = fC
	cS = fD
	cT = fE
	goto by
y:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = c9
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c6
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = b0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 24
	da = 0
	goto x
bz:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bY = fM
	goto bA
bB:
	fO = m.G0
	bZ = fO - 16
	m.G0 = bZ
	cU = 12
	fP = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP+cU)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+328)))
	aO = fR
	aP = bZ
	b0 = bZ + cU
	goto bC
bD:
	cW = 1
	m.StepsLeft = b - 1
	fT = Fn4453(m, aO, aL, aM, cW, aN, b0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cW {
		c6 = aO
		c7 = aM
		c8 = aN
		c9 = 0
		goto y
	}
	E = fT
	goto bE
bF:
	c1 = aM
	c2 = aN
	c3 = aL
	goto bH
o:
	aR = int32(uint32(cX-12) >> 2)
	b1 = 127
	fX = base.B2i32(uint32(aR) < uint32(b1))
	if uint32(aR) < uint32(b1) {
		goto bN
	}
	cY = b1
bO:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = cY<<19 | 1610612736
	cZ = fX
	c0 = aR
	goto bG
bN:
	cY = aR
	goto bO
bI:
	c4 = fV
	goto bJ
bK:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(bY == 1) != 0 {
		goto bP
	}
bQ:
	goto bL
bP:
	m.StepsLeft = b - 1
	Fn4454(m, E)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	f0 = m.G1
	if f0 == c5 {
		c6 = E
		c7 = c1
		c8 = c2
		c9 = c5
		goto y
	}
	goto bQ
bM:
	m.G0 = aP + 16
	da = E
	goto x
af:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = k
	U = k & 3
	goto ag
ah:
	db = gd
	goto ai
aj:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(d == 1) != 0 {
		goto bR
	}
bS:
	goto ak
bR:
	m.StepsLeft = b - 1
	Fn4460(m, o, k)
	a = m.M
	b = m.StepsLeft
	dc = 1
	gf = m.G1
	if gf == dc {
		e = c
		f = k
		g = o
		h = U
		i = n
		j = dc
		goto a
	}
	goto bS
al:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 3
	aS = base.B2i32(o == 0)
	goto am
an:
	if aS != 0 {
		aj = aS
		goto k
	}
	dd = o & 3
	if dd != 0 {
		aj = dd
		goto k
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	b2 = gi & 8
	if b2 != 0 {
		aj = b2
		goto k
	}
	b3 = b2
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8424(m, o)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		e = c
		f = b3
		g = o
		h = U
		i = n
		j = 2
		goto a
	}
	goto aq
ar:
	de = 0
	gm = m.G1
	if gm == 2 {
		goto bT
	}
	aT = c
	dg = de
bU:
	gu = m.G1
	if gu == 2 {
		goto bV
	}
	dh = de
bW:
	gB = m.G1
	if gB == 0 {
		goto bX
	}
	aV = dg
bY:
	gD = m.G1
	di = 0
	if base.B2i32(gD == di)|base.B2i32(dh == di) != 0 {
		goto bZ
	}
	dj = aT
b0:
	gG = m.G1
	if gG == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gQ = m.G1
	if gQ == 1 {
		e = c
		f = aj
		g = o
		h = U
		i = n
		j = 3
		goto a
	}
	b4 = dl
	goto as
bT:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(df)))
	gt = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aT = gs
	dg = gt
	goto bU
b2:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aT
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = aV
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 8
	dl = 0
	goto z
bV:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	dh = gA
	goto bW
bX:
	gC = m.G0
	aU = gC - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU))) = o
	aV = aU
	goto bY
bZ:
	m.StepsLeft = b - 1
	gE = Fn3058(m, 2, aV)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b2
	}
	dj = gE
	goto b0
b1:
	m.G0 = aV + 16
	dl = dj
	goto z
au:
	gT = *(*int32)(unsafe.Add(a, uint32(F)))
	W = gT&31 - 4
	goto av
aw:
	switch W {
	case 0:
		bE = c
		aw = F
		bF = W
		bG = V
		bH = n
		goto bh
	default:
		aa = F
		bs = W
		N = V
		O = n
		goto n
	case 10:
		q = F
		goto aA
	case 11:
	}
	goto ax
ay:
	dn = 0
	gW = m.G1
	if gW == 2 {
		goto b3
	}
	aW = c
	dp = dn
b4:
	g3 = m.G1
	if g3 == 2 {
		goto b5
	}
	dq = dn
b6:
	ha = m.G1
	if ha == 0 {
		goto b7
	}
	aY = dp
b8:
	hc = m.G1
	dr = 0
	if base.B2i32(hc == dr)|base.B2i32(dq == dr) != 0 {
		goto b9
	}
	ds = aW
ca:
	hf = m.G1
	if hf == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	hp = m.G1
	if hp == 1 {
		e = c
		f = F
		g = W
		h = V
		i = n
		j = 4
		goto a
	}
	b5 = du
	goto az
b3:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 8
	g0 = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(do)))
	g2 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	aW = g1
	dp = g2
	goto b4
cc:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aW
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = aY
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 8
	du = 0
	goto A
b5:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	dq = g9
	goto b6
b7:
	hb = m.G0
	aX = hb - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = F
	aY = aX
	goto b8
b9:
	m.StepsLeft = b - 1
	hd = Fn3058(m, 2, aY)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		goto cc
	}
	ds = hd
	goto ca
cb:
	m.G0 = aY + 16
	du = ds
	goto A
aB:
	X = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if X == 0 {
		goto B
	}
	if X&3 != 0 {
		goto B
	}
	hs = *(*int32)(unsafe.Add(a, uint32(X)))
	if hs&31 == 4 {
		u = c
		s = q
		B = X
		C = V
		D = n
		goto b
	}
B:
	l = X
	aZ = X & 1
	goto aC
aD:
	if aZ != 0 {
		aq = l
		a8 = aZ
		a9 = n
		goto u
	}
	t = l & 2
	p = base.B2i32(l == 0)
	goto aE
aF:
	if p != 0 {
		goto C
	}
	if t != 0 {
		goto C
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l)))
	switch hv&31 - 4 {
	case 0:
		cc = l
		a7 = t
		goto aK
	default:
	case 6:
		aq = l
		a8 = t
		a9 = p
		goto u
	case 11:
		goto cd
	}
C:
	hw = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if hw&32 != 0 {
		b6 = t
		goto D
	}
	dx = 0
	if base.B2i32(t == dx) == base.B2i32(l == dx) {
		u = c
		s = q
		B = l
		C = t
		D = p
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l+4)))
	hx = *(*int32)(unsafe.Add(a, _consts[9]))
	if ak == hx {
		b6 = ak
		goto D
	}
	hy = *(*int32)(unsafe.Add(a, _consts[105]))
	if hy == ak {
		u = c
		s = q
		B = l
		C = ak
		D = p
		goto b
	}
	b6 = ak
D:
	al = b6
	goto aG
cd:
	dv = *(*int32)(unsafe.Add(a, uint32(l+12)))
	dw = base.B2i32(dv != 1)
	if dv != 1 {
		u = c
		s = q
		B = dw
		C = t
		D = p
		goto b
	}
	ba = dw
	v = t
	w = p
	goto l
aH:
	a0 = 0
	hA = m.G1
	if hA == 2 {
		goto ce
	}
	Y = l
	a1 = 1
	dy = a0
	dz = a0
	dA = a0
cf:
	hK = m.G1
	if hK == 2 {
		goto cg
	}
	b7 = a0
ch:
	hR = m.G1
	if hR == 0 {
		goto ci
	}
	an = dy
	a2 = dz
	a3 = dA
cj:
	hT = m.G1
	dC = 0
	if base.B2i32(hT == dC)|base.B2i32(b7 == dC) != 0 {
		goto ck
	}
	ao = a2
cl:
	hW = m.G1
	if hW != 0 {
		goto cm
	}
	b8 = base.B2i32(ao == 0)
cn:
	hX = m.G1
	if hX == 0 {
		goto co
	}
	dE = ao
cp:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(b7 == 1) != 0 {
		goto cq
	}
	cb = Y
cr:
	h3 = m.G1
	if h3 != 0 {
		goto cs
	}
	if cb&-3 != 0 {
		goto ct
	}
	dF = 0
cu:
	dG = dF
cv:
	dH = dG
cw:
	h4 = m.G1
	if h4 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ie = m.G1
	if ie == 1 {
		e = c
		f = q
		g = l
		h = al
		i = p
		j = 5
		goto a
	}
	a6 = dL
	goto aI
ce:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 20
	hE = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(am)))
	hG = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Y = hF
	a1 = hJ
	dy = hG
	dz = hH
	dA = hI
	goto cf
F:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = dK
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = Y
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = dJ
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 20
	dL = 0
	goto E
cg:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	b7 = hQ
	goto ch
ci:
	hS = m.G0
	L = hS - 32
	m.G0 = L
	dB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = dB
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 303130
	an = L
	a2 = dB
	a3 = L + 8
	goto cj
ck:
	m.StepsLeft = b - 1
	hU = Fn8617(m, a2, Y, 140, a3)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		dI = a2
		dJ = a3
		dK = 0
		goto F
	}
	ao = hU
	goto cl
cm:
	b8 = a3
	goto cn
co:
	if b8 != 0 {
		a5 = ao
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if b9 == 0 {
		a5 = b9
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if hY&15 != 1 {
		a5 = a4
		goto g
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	if hZ != 3399 {
		a5 = a4
		goto g
	}
	if Y == a1 {
		goto cy
	}
	dD = 0
cz:
	dH = dD
	goto cw
g:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1
	dE = a5
	goto cp
cy:
	dD = 6
	goto cz
cq:
	ca = 1
	m.StepsLeft = b - 1
	h1 = Fn8618(m, Y, 140, ca, an)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == ca {
		dI = dE
		dJ = b8
		dK = ca
		goto F
	}
	cb = h1
	goto cr
cs:
	dG = cb
	goto cv
ct:
	dF = 6
	goto cu
cx:
	m.G0 = an + 32
	dL = dH
	goto E
aJ:
	dM = base.B2i32(a6 == 0)
	if a6 == 0 {
		u = c
		s = q
		B = dM
		C = al
		D = p
		goto b
	}
	ba = dM
	v = al
	w = p
	goto l
aL:
	n5 = *(*float64)(unsafe.Add(a, uint32(cc+12)))
	cd = base.F64_eq(n5, float64(0))
	if cd != 0 {
		ba = cd
		v = a7
		w = p
		goto l
	}
	u = c
	s = q
	B = cd
	C = a7
	D = p
	goto b
aM:
	dN = base.B2i32(aq != 1)
	if aq != 1 {
		u = c
		s = q
		B = dN
		C = a8
		D = a9
		goto b
	}
	dO = dN
	goto aN
aO:
	dP = *(*int32)(unsafe.Add(a, uint32(q+12)))
	x = dP
	bb = base.B2i32(dP == 0)
	goto aP
aQ:
	if bb != 0 {
		Z = x
		bf = bb
		goto m
	}
	dQ = x & 3
	if dQ != 0 {
		Z = x
		bf = dQ
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)))
	dS = base.B2i32(dR&31 != 4)
	if dR&31 != 4 {
		Z = x
		bf = dS
		goto m
	}
	ce = dS
	goto aR
aS:
	m.StepsLeft = b - 1
	im = Fn6881(m, x)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		e = c
		f = x
		g = ce
		h = v
		i = w
		j = 6
		goto a
	}
	y = im
	goto aT
aU:
	if c == 0 {
		goto G
	}
	if c&3 != 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = ip
p:
	*(*int32)(unsafe.Add(a, uint32(y+4))) = z
	if z == 0 {
		as = y
		bo = z
		goto v
	}
	if z&3 != 0 {
		as = y
		bo = z
		goto v
	}
	ar = z
	goto aV
G:
	switch c {
	case 0:
		dU = 18723716
		goto cA
	default:
	case 2:
		goto cB
	case 6:
		goto cC
	}
	if c&1 != 0 {
		goto cD
	}
	dT = 18725212
cE:
	dU = dT
cA:
	is = *(*int32)(unsafe.Add(a, uint32(dU)))
	z = is
	goto p
cC:
	ir = *(*int32)(unsafe.Add(a, _consts[106]))
	z = ir
	goto p
cB:
	iq = *(*int32)(unsafe.Add(a, _consts[107]))
	z = iq
	goto p
cD:
	dT = 18723644
	goto cE
aW:
	m.StepsLeft = b - 1
	Fn4460(m, y, ar)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		e = c
		f = y
		g = ar
		h = v
		i = w
		j = 7
		goto a
	}
	goto aX
aY:
	dV = 0
	iw = m.G1
	if iw == 2 {
		goto cF
	}
	bc = c
	dX = dV
cG:
	iD = m.G1
	if iD == 2 {
		goto cH
	}
	dY = dV
cI:
	iK = m.G1
	if iK == 0 {
		goto cJ
	}
	be = dX
cK:
	iM = m.G1
	dZ = 0
	if base.B2i32(iM == dZ)|base.B2i32(dY == dZ) != 0 {
		goto cL
	}
	d0 = bc
cM:
	iP = m.G1
	if iP == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	iZ = m.G1
	if iZ == 1 {
		e = c
		f = y
		g = ar
		h = v
		i = w
		j = 8
		goto a
	}
	cf = d2
	goto aZ
cF:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 8
	iA = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(dW)))
	iC = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	bc = iB
	dX = iC
	goto cG
cO:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bc
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = be
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	d2 = 0
	goto H
cH:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	dY = iJ
	goto cI
cJ:
	iL = m.G0
	bd = iL - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd))) = y
	be = bd
	goto cK
cL:
	m.StepsLeft = b - 1
	iN = Fn3058(m, 2, be)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		goto cO
	}
	d0 = iN
	goto cM
cN:
	m.G0 = be + 16
	d2 = d0
	goto H
a0:
	if c == 0 {
		goto I
	}
	if c&3 != 0 {
		goto I
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bg = i2
q:
	bh = bg
	goto a1
I:
	switch c {
	case 0:
		d4 = 18723716
		goto cP
	default:
	case 2:
		goto cQ
	case 6:
		goto cR
	}
	if c&1 != 0 {
		goto cS
	}
	d3 = 18725212
cT:
	d4 = d3
cP:
	i5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bg = i5
	goto q
cR:
	i4 = *(*int32)(unsafe.Add(a, _consts[106]))
	bg = i4
	goto q
cQ:
	i3 = *(*int32)(unsafe.Add(a, _consts[107]))
	bg = i3
	goto q
cS:
	d3 = 18723644
	goto cT
a2:
	cg = 0
	i7 = m.G1
	if i7 == 2 {
		goto cU
	}
	bj = bh
	G = Z
	d5 = cg
	d6 = cg
cV:
	jg = m.G1
	if jg == 2 {
		goto cW
	}
	bk = cg
cX:
	jn = m.G1
	if jn == 0 {
		goto cY
	}
	bl = d5
	ci = d6
cZ:
	jp = m.G1
	d8 = 0
	if base.B2i32(jp == d8)|base.B2i32(bk == d8) != 0 {
		goto c0
	}
	r = bj
c1:
	js = m.G1
	if js == 0 {
		goto c2
	}
	bm = bl
c3:
	jt = m.G1
	if jt == 0 {
		goto c4
	}
c5:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bk == 1) != 0 {
		goto c6
	}
r:
	jw = m.G1
	if jw == 0 {
		goto c7
	}
	cj = G
c8:
	jx = m.G1
	if jx == 0 {
		goto c9
	}
da:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(bk == 2) != 0 {
		goto db
	}
h:
	jB = m.G1
	if jB == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	jL = m.G1
	if jL == 1 {
		e = c
		f = Z
		g = bh
		h = v
		i = w
		j = 9
		goto a
	}
	eb = ea
	goto a3
cU:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 16
	jb = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(bi)))
	jd = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	je = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = jc
	G = jf
	d5 = jd
	d6 = je
	goto cV
s:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = cn
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ck
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = ci
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 16
	ea = 0
	goto J
cW:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	bk = jm
	goto cX
cY:
	jo = m.G0
	ch = jo - 16
	m.G0 = ch
	d7 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = d7
	bl = d7
	ci = ch
	goto cZ
c0:
	m.StepsLeft = b - 1
	jq = Fn4455(m, bl, bj, 15, 20)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		ck = bj
		cl = G
		cm = bl
		cn = 0
		goto s
	}
	r = jq
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = G
	bm = base.B2i32(G == 0)
	goto c3
c4:
	if bm != 0 {
		goto r
	}
	if G&3 != 0 {
		goto r
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn4460(m, r, G)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	jv = m.G1
	if jv == d9 {
		ck = r
		cl = G
		cm = bm
		cn = d9
		goto s
	}
	goto r
c7:
	*(*int32)(unsafe.Add(a, uint32(r+16))) = 3
	cj = base.B2i32(r == 0)
	goto c8
c9:
	if cj != 0 {
		goto h
	}
	if r&3 != 0 {
		goto h
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if jy&8 != 0 {
		goto h
	}
	goto da
db:
	m.StepsLeft = b - 1
	Fn8424(m, r)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		ck = r
		cl = cj
		cm = bm
		cn = 2
		goto s
	}
	goto h
dc:
	m.G0 = ci + 16
	ea = r
	goto J
a4:
	ec = 0
	jN = m.G1
	if jN == 2 {
		goto dd
	}
	bp = c
	ee = ec
de:
	jU = m.G1
	if jU == 2 {
		goto df
	}
	ef = ec
dg:
	j1 = m.G1
	if j1 == 0 {
		goto dh
	}
	br = ee
di:
	j3 = m.G1
	eg = 0
	if base.B2i32(j3 == eg)|base.B2i32(ef == eg) != 0 {
		goto dj
	}
	eh = bp
dk:
	j6 = m.G1
	if j6 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	kg = m.G1
	if kg == 1 {
		e = c
		f = as
		g = bo
		h = v
		i = w
		j = 10
		goto a
	}
	co = ej
	goto a5
dd:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 8
	jR = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(ed)))
	jT = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	bp = jS
	ee = jT
	goto de
dm:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = 0
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bp
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = br
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 8
	ej = 0
	goto K
df:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	ef = j0
	goto dg
dh:
	j2 = m.G0
	bq = j2 - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = as
	br = bq
	goto di
dj:
	m.StepsLeft = b - 1
	j4 = Fn3058(m, 2, br)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		goto dm
	}
	eh = j4
	goto dk
dl:
	m.G0 = br + 16
	ej = eh
	goto K
a6:
	kj = *(*int32)(unsafe.Add(a, _consts[90]))
	ab = kj
	goto a7
a8:
	bt = 0
	kl = m.G1
	if kl == 2 {
		goto dn
	}
	P = aa
	ek = bt
	el = bt
	em = bt
do:
	ku = m.G1
	if ku == 2 {
		goto dp
	}
	en = bt
dq:
	kB = m.G1
	if kB == 0 {
		goto dr
	}
	cq = P
	bv = ek
	cr = el
	cs = em
ds:
	kF = m.G1
	ep = 0
	if base.B2i32(kF == ep)|base.B2i32(en == ep) != 0 {
		goto dt
	}
	bw = bv
du:
	kI = m.G1
	if kI == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	kU = m.G1
	if kU == 1 {
		e = c
		f = aa
		g = ab
		h = N
		i = O
		j = 11
		goto a
	}
	au = er
	goto a9
dn:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 16
	kp = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(bu)))
	kr = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	P = kq
	ek = kr
	el = kt
	em = ks
	goto do
dw:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = cq
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cr
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 16
	er = 0
	goto L
dp:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 4
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	en = kA
	goto dq
dr:
	kC = m.G0
	cp = kC - 16
	m.G0 = cp
	if P == 0 {
		goto M
	}
	if P&3 != 0 {
		goto M
	}
	at = P + 4
i:
	kD = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	kE = Fn6049(m, kD)
	a = m.M
	b = m.StepsLeft
	cq = 0
	bv = kE
	cr = cp + 15
	cs = cp
	goto ds
M:
	switch P {
	case 0:
		at = 18723716
		goto i
	default:
	case 2:
		goto dx
	case 6:
		goto dy
	}
	if P&1 != 0 {
		goto dz
	}
	eo = 18725212
dA:
	at = eo
	goto i
dy:
	at = 18723712
	goto i
dx:
	at = 18723708
	goto i
dz:
	eo = 18723644
	goto dA
dt:
	m.StepsLeft = b - 1
	kG = Fn8423(m, bv, cr, 4637)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto dw
	}
	bw = kG
	goto du
dv:
	if bw == 2 {
		ct = cq
		goto N
	}
	eq = bw + 16
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+1)))
	if kJ&32 == 0 {
		ct = eq
		goto N
	}
	kK = *(*int32)(unsafe.Add(a, uint32(eq)))
	ct = kK
N:
	m.G0 = cs + 16
	er = ct
	goto L
ba:
	by = 0
	kW = m.G1
	if kW == 2 {
		goto dB
	}
	Q = c
	es = by
	et = by
	eu = by
dC:
	k5 = m.G1
	if k5 == 2 {
		goto dD
	}
	ev = by
dE:
	lc = m.G1
	if lc == 0 {
		goto dF
	}
	cv = Q
	bA = es
	cw = et
	cx = eu
dG:
	lg = m.G1
	ex = 0
	if base.B2i32(lg == ex)|base.B2i32(ev == ex) != 0 {
		goto dH
	}
	bB = bA
dI:
	lj = m.G1
	if lj == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	lv = m.G1
	if lv == 1 {
		e = c
		f = au
		g = ab
		h = N
		i = O
		j = 12
		goto a
	}
	bD = ez
	goto bb
dB:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 16
	k0 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Q = k1
	es = k2
	et = k4
	eu = k3
	goto dC
dK:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cv
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = cw
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 16
	ez = 0
	goto O
dD:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	ev = lb
	goto dE
dF:
	ld = m.G0
	cu = ld - 16
	m.G0 = cu
	if Q == 0 {
		goto P
	}
	if Q&3 != 0 {
		goto P
	}
	av = Q + 4
j:
	le = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	lf = Fn6049(m, le)
	a = m.M
	b = m.StepsLeft
	cv = 0
	bA = lf
	cw = cu + 15
	cx = cu
	goto dG
P:
	switch Q {
	case 0:
		av = 18723716
		goto j
	default:
	case 2:
		goto dL
	case 6:
		goto dM
	}
	if Q&1 != 0 {
		goto dN
	}
	ew = 18725212
dO:
	av = ew
	goto j
dM:
	av = 18723712
	goto j
dL:
	av = 18723708
	goto j
dN:
	ew = 18723644
	goto dO
dH:
	m.StepsLeft = b - 1
	lh = Fn8423(m, bA, cw, 4637)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		goto dK
	}
	bB = lh
	goto dI
dJ:
	if bB == 2 {
		cy = cv
		goto Q
	}
	ey = bB + 16
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+1)))
	if lk&32 == 0 {
		cy = ey
		goto Q
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ey)))
	cy = ll
Q:
	m.G0 = cx + 16
	ez = cy
	goto O
bc:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(K))) = au
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3986(m, ab, 16813341, K)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		e = bD
		f = au
		g = ab
		h = N
		i = O
		j = 13
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	cz = 0
	e5 = float64(0)
	lB = m.G1
	if lB == 2 {
		goto dP
	}
	H = bE
	eA = cz
	eB = cz
	aG = e5
	ag = e5
dQ:
	lJ = m.G1
	if lJ == 2 {
		goto dR
	}
	ac = cz
dS:
	lQ = m.G1
	if lQ == 0 {
		goto dT
	}
	cA = eA
	I = eB
dU:
	lR = m.G1
	if lR == 0 {
		goto dV
	}
	ay = cA
dW:
	lV = m.G1
	eF = 0
	if base.B2i32(lV == eF)|base.B2i32(ac == eF) != 0 {
		goto dX
	}
	bQ = aG
dY:
	lX = m.G1
	if lX == 0 {
		goto dZ
	}
	az = H
d0:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(ac == 1) != 0 {
		goto d1
	}
	bR = ag
d2:
	l3 = m.G1
	if l3 != 0 {
		goto d3
	}
	bS = base.F64_div(bQ, bR)
d4:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(ac == 2) != 0 {
		goto d5
	}
	cB = az
d6:
	l7 = m.G1
	if l7 == 0 {
		goto d7
	}
	aA = cB
	aB = ay
	bT = bS
	bU = bR
R:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(ac == 3) != 0 {
		goto d8
	}
	cJ = bT
d9:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(ac == 4) != 0 {
		goto ea
	}
	eH = aA
eb:
	md = m.G1
	if md == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mn = m.G1
	if mn == 1 {
		e = bE
		f = aw
		g = bF
		h = bG
		i = bH
		j = 14
		goto a
	}
	bI = cC
	goto bj
dP:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 28
	lF = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(ax)))
	lH = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	n6 = *(*float64)(unsafe.Add(a, uint32(ax)+20))
	n7 = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	H = lG
	eA = lH
	eB = lI
	aG = n7
	ag = n6
	goto dQ
d:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = aE
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*float64)(unsafe.Add(a, uint32(aF)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = I
	*(*float64)(unsafe.Add(a, uint32(aF)+20)) = aI
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 28
	cC = 0
	goto t
dR:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	ac = lP
	goto dS
dT:
	eC = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cA = eC & 1
	I = eC
	goto dU
dV:
	if cA == 0 {
		goto ed
	}
ee:
	A = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if A&1 != 0 {
		aA = H
		aB = A
		bT = aG
		bU = ag
		goto R
	}
	if A == 0 {
		ad = A
		goto e
	}
	if A&2 != 0 {
		ad = A
		goto e
	}
	lU = *(*int32)(unsafe.Add(a, uint32(A)))
	if lU&31 == 10 {
		aA = H
		aB = A
		bT = aG
		bU = ag
		goto R
	}
	ad = A
e:
	ay = ad
	goto dW
ed:
	lS = base.B2i32(I == 0)
	if I == 0 {
		ad = lS
		goto e
	}
	eD = I & 2
	if eD != 0 {
		ad = eD
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(I)))
	lT = base.B2i32(eE&31 != 10)
	if eE&31 != 10 {
		ad = lT
		goto e
	}
	goto ee
dX:
	m.StepsLeft = b - 1
	n8 = Fn6111(m, I)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		aC = H
		aD = ay
		aH = aG
		aI = ag
		aE = 0
		goto d
	}
	bQ = n8
	goto dY
dZ:
	lY = *(*int32)(unsafe.Add(a, uint32(H+16)))
	az = lY
	goto d0
d1:
	m.StepsLeft = b - 1
	n9 = Fn6111(m, az)
	a = m.M
	b = m.StepsLeft
	eG = 1
	l2 = m.G1
	if l2 == eG {
		aC = az
		aD = ay
		aH = bQ
		aI = ag
		aE = eG
		goto d
	}
	bR = n9
	goto d2
d3:
	bS = bQ
	goto d4
d5:
	m.StepsLeft = b - 1
	l5 = Fn5881(m, bS)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		aC = az
		aD = ay
		aH = bS
		aI = bR
		aE = 2
		goto d
	}
	cB = l5
	goto d6
d7:
	cC = cB
	goto t
d8:
	m.StepsLeft = b - 1
	oa = Fn5935(m, I, aB)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		aC = aA
		aD = aB
		aH = bT
		aI = bU
		aE = 3
		goto d
	}
	cJ = oa
	goto d9
ea:
	m.StepsLeft = b - 1
	mb = Fn5881(m, cJ)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		aC = aA
		aD = aB
		aH = cJ
		aI = bU
		aE = 4
		goto d
	}
	eH = mb
	goto eb
ec:
	cC = eH
	goto t
bk:
	eI = 0
	mp = m.G1
	if mp == 2 {
		goto ef
	}
	bJ = bI
	eK = eI
eg:
	mw = m.G1
	if mw == 2 {
		goto eh
	}
	eL = eI
ei:
	mD = m.G1
	if mD == 0 {
		goto ej
	}
	bL = eK
ek:
	mF = m.G1
	eM = 0
	if base.B2i32(mF == eM)|base.B2i32(eL == eM) != 0 {
		goto el
	}
	eN = bJ
em:
	mI = m.G1
	if mI == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	mS = m.G1
	if mS == 1 {
		e = bI
		f = aw
		g = bF
		h = bG
		i = bH
		j = 15
		goto a
	}
	cD = eP
	goto bl
ef:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 8
	mt = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(eJ)))
	mv = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	bJ = mu
	eK = mv
	goto eg
eo:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = 0
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bJ
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = bL
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 8
	eP = 0
	goto S
eh:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	eL = mC
	goto ei
ej:
	mE = m.G0
	bK = mE - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw
	bL = bK
	goto ek
el:
	m.StepsLeft = b - 1
	mG = Fn3058(m, 2, bL)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		goto eo
	}
	eN = mG
	goto em
en:
	m.G0 = bL + 16
	eP = eN
	goto S
bm:
	mV = m.G1
	if mV == 2 {
		goto ep
	}
	bM = u
	eQ = J
	cF = 1
eq:
	m3 = m.G1
	if m3 == 2 {
		goto er
	}
	eR = J
es:
	na = m.G1
	if na == 0 {
		goto et
	}
	cG = eQ
eu:
	nc = m.G1
	eS = 0
	if base.B2i32(nc == eS)|base.B2i32(eR == eS) != 0 {
		goto ev
	}
	eU = bM
ew:
	nf = m.G1
	if nf == 0 {
		eV = eU
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	np = m.G1
	if np == 1 {
		e = u
		f = s
		g = B
		h = C
		i = D
		j = 16
		goto a
	}
	cI = eV
	goto bn
ep:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 12
	mZ = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(cE)))
	m1 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	bM = m0
	eQ = m2
	cF = m1
	goto eq
ex:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = 0
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bM
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cG
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 12
	eV = 0
	goto T
er:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	eR = m9
	goto es
et:
	nb = *(*int32)(unsafe.Add(a, _consts[108]))
	cG = nb
	goto eu
ev:
	eT = 1
	m.StepsLeft = b - 1
	nd = Fn3515(m, cG, bM, cF, eT)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == eT {
		goto ex
	}
	eU = nd
	goto ew
bo:
	eW = 0
	nr = m.G1
	if nr == 2 {
		goto ey
	}
	bN = cI
	eY = eW
ez:
	ny = m.G1
	if ny == 2 {
		goto eA
	}
	eZ = eW
eB:
	nF = m.G1
	if nF == 0 {
		goto eC
	}
	bP = eY
eD:
	nH = m.G1
	e0 = 0
	if base.B2i32(nH == e0)|base.B2i32(eZ == e0) != 0 {
		goto eE
	}
	e1 = bN
eF:
	nK = m.G1
	if nK == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	nU = m.G1
	if nU == 1 {
		e = cI
		f = s
		g = B
		h = C
		i = D
		j = 17
		goto a
	}
	e4 = e3
	goto bp
ey:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 8
	nv = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = *(*int32)(unsafe.Add(a, uint32(eX)))
	nx = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	bN = nw
	eY = nx
	goto ez
eH:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = 0
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = bN
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = bP
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 8
	e3 = 0
	goto U
eA:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 4
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	eZ = nE
	goto eB
eC:
	nG = m.G0
	bO = nG - 16
	m.G0 = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bO))) = s
	bP = bO
	goto eD
eE:
	m.StepsLeft = b - 1
	nI = Fn3058(m, 2, bP)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto eH
	}
	e1 = nI
	goto eF
eG:
	m.G0 = bP + 16
	e3 = e1
	goto U
bq:
	m.G0 = K + 16
	m.StepsLeft = b
	return ae
}
func Fn7067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ds, dt, du, dv, dw, c, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, ao, h, w, x, aL, cf, bx, cg, by, ch, ci, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, ap, aq, ar, as, at, dX, dY, dZ, d0, d1 int32
	var d2, d3, p, d4, d5, cj, ck, bJ, j, q, d6, d7, aM, f, d8, cl int32
	var X, Y, Z, aa, ab, cm, cn, r, aN, co, aO, bK, au, d9, ea, eb int32
	var aP, aQ, g, ec, cp, ed, ee, av, ef, cq, eg, aR, aS, eh, ei, cr int32
	var ej, ek, cs, el, ct, cu, aw, em, cv, en, cw, aT, bL, bM, n, eo int32
	var cx, y, cy, aU, ax, aV, ep, cz, eq, cA, er, es, et, aW, ac, ad int32
	var eu, ev, ew, aX, ex, ey, cB, aY, cC, ay, az, aA, ez, bN, aZ, a0 int32
	var a1, a2, eA, a3, cD, cE, cF, k, bO, bP, bQ, l, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, eB, cG, cH, cI, ae, cJ, cK, af, ag, ah int32
	var cL, b1, aB, aC, a4, cM, aD, a5, aE, s, aF, aG, a6, aH, aI, eC int32
	var a7, i, eD, eE, eF, a8, a9, eG, eH, eI, cN, cO, cP, o, eJ, cQ int32
	var eK, ba, bb, eL, eM, cR, eN, eO, eP, cS, cT, aJ, eQ, cU, b2, b3 int32
	var b4, z, eR, cV, ai, aj, cW, cX, t, bc, b5, cY, b6, bd, be, eS int32
	var eT, cZ, c0, b7, bf, u, eU, bg, b8, v, eV, c1, c2, c3, ak, c4 int32
	var aK, c5, c6, eW, eX, c7, eY, bh, bi, bj, al, eZ, e0, e1, c8, e2 int32
	var e3, e4, e5, bk, am, an, e6, e7, e8, c9, e9, fa, da, bl, db, dc int32
	var b9, ca, fb, fc, dd, de, df, dg, bm, cb, cc, fd, fe, ff, cd, bn int32
	var bo, fg, fh, fi, fj, fk, bp, bq, br, bs, bt, bu, fl, bv, fm, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, fn, ce, fo, bw, fp, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, fq, fr, fs, ft, fu, fv, d, fw, fx, fy int32
	_ = fh
	e = 0
	ds = m.G1
	if ds == 2 {
		goto g
	}
	ao = l0
	h = l1
	w = l2
	x = l3
	aL = l4
	cf = e
	bx = e
	cg = e
	by = e
	ch = e
	ci = e
	bz = e
	bA = e
	bB = e
	bC = e
	bD = e
	bE = e
	bF = e
	bG = e
	bH = e
	bI = e
	ap = e
	aq = e
	ar = e
	as = e
	at = e
h:
	dX = m.G1
	if dX == 2 {
		goto i
	}
	p = e
j:
	d4 = m.G1
	if d4 == 0 {
		goto k
	}
	bJ = cf
	j = ch
	q = ci
l:
	d6 = m.G1
	if d6 == 0 {
		goto m
	}
	aM = bJ
	f = cg
n:
	d8 = m.G1
	if d8 == 0 {
		goto o
	}
	cl = by
	X = bB
	Y = bD
	Z = bF
	aa = bG
	ab = bI
p:
	cm = aM
	cn = bx
	r = cl
	aN = bz
	co = bA
	aO = bC
	bK = bE
	au = bH
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto r
	}
	aP = cm
	aQ = cn
	g = co
s:
	ec = m.G1
	cp = 0
	if base.B2i32(ec == cp)|base.B2i32(p == cp) != 0 {
		goto t
	}
	av = bK
u:
	ef = m.G1
	if ef == 0 {
		goto v
	}
	aR = aP
	aS = aQ
w:
	eh = m.G1
	if eh|aS == 0 {
		goto x
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
	ct = aR
z:
	cu = aS
	aw = ct
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	aT = aw
	bL = cu
	bM = aN
	n = aO
C:
	eo = m.G1
	if eo == 0 {
		goto D
	}
	cx = aT
E:
	y = cx
	cy = bL
	aU = bM
	ax = av
	aV = au
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if ep == 0 {
		goto G
	}
	aW = cy
	ac = aU
	ad = aV
H:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(p == 2) != 0 {
		goto I
	}
	aX = aW
J:
	ex = m.G1
	if ex == 0 {
		goto K
	}
	ay = aX
	az = ac
	aA = ad
b:
	ez = m.G1
	if ez == 0 {
		goto L
	}
	bN = y
	aZ = ay
	a0 = az
	a1 = ax
	a2 = aA
d:
	eA = m.G1
	if eA == 0 {
		goto M
	}
	cE = bN
	cF = r
N:
	k = h
	bO = cE
	bP = aZ
	bQ = cF
	l = q
	bR = a0
	bS = g
	bT = X
	bU = n
	bV = Y
	bW = a1
	bX = Z
	bY = aa
	bZ = a2
	b0 = ab
e:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	cI = bO
	ae = bP
	cJ = bV
	cK = bX
	af = ap
	ag = aq
	ah = ar
P:
	cL = w
	b1 = cI
	aB = bQ
	aC = bR
	a4 = bS
	cM = bT
	aD = bU
	a5 = cJ
	aE = bW
	s = cK
	aF = bY
	aG = bZ
	a6 = b0
	aH = as
	aI = at
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto R
	}
	a7 = cL
	i = cM
S:
	eD = m.G1
	if eD == 0 {
		goto T
	}
	a8 = a7
	a9 = b1
U:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(p == 3) != 0 {
		goto V
	}
	cN = a5
W:
	cO = a8
	cP = a9
	o = cN
X:
	eJ = m.G1
	if eJ == 0 {
		goto Y
	}
	ba = cO
	bb = cP
Z:
	eL = m.G1
	if eL|ba == 0 {
		goto aa
	}
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(p == 4) != 0 {
		goto ab
	}
	cS = bb
ac:
	cT = ba
	aJ = cS
ad:
	eQ = m.G1
	if eQ == 0 {
		goto ae
	}
	b3 = cT
	b4 = a4
	z = a6
af:
	eR = m.G1
	if eR == 0 {
		goto ag
	}
	cV = aB
	ai = b4
	aj = aH
ah:
	cW = b3
	cX = aJ
	t = cV
	bc = aC
	b5 = aD
	cY = aE
	b6 = aF
	bd = aG
	be = aI
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto aj
	}
	b7 = cW
	bf = cX
	u = cY
ak:
	eU = m.G1
	if eU == 0 {
		goto al
	}
	bg = b7
	b8 = b5
	v = b6
am:
	eV = m.G1
	if eV == 0 {
		goto an
	}
	c1 = bf
	c2 = b8
ao:
	c3 = bg
	ak = c1
	c4 = bc
	aK = c2
	c5 = bd
	c6 = be
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto aq
	}
	bh = c3
	bi = c4
	bj = c5
	al = c6
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(p == 5) != 0 {
		goto as
	}
	c8 = bi
at:
	e2 = m.G1
	if e2 == 0 {
		goto au
	}
	bk = bh
	am = c8
	an = bj
av:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(p == 6) != 0 {
		goto aw
	}
	c9 = bk
ax:
	e9 = m.G1
	if e9 == 0 {
		goto ay
	}
	dc = c9
	b9 = ak
	ca = aK
az:
	fb = m.G1
	if fb == 0 {
		goto aA
	}
	dd = dc
aB:
	de = dd
	df = b9
	dg = am
	bm = ca
	cb = an
	cc = al
aC:
	fd = m.G1
	if fd == 0 {
		goto aD
	}
	cd = de
	bn = df
	bo = dg
aE:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(p == 7) != 0 {
		goto aF
	}
aG:
	fj = m.G1
	if fj == 0 {
		goto aH
	}
aI:
	bp = bn
	bq = bo
	br = bm
	bs = v
	bt = cb
	bu = cc
f:
	fl = m.G1
	if fl == 0 {
		goto aJ
	}
	dh = t
aK:
	di = bp
	dj = dh
	dk = bq
	dl = ai
	dm = br
	dn = u
	do = bs
	dp = bt
	dq = aj
	dr = bu
aL:
	fn = m.G1
	if fn == 0 {
		goto aM
	}
aN:
	bw = l
c:
	fp = m.G1
	if fp == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 104
	dw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = dx
	h = dW
	w = dy
	x = dz
	aL = dA
	cf = dB
	bx = dD
	cg = dC
	by = dE
	ch = dF
	ci = dG
	bz = dH
	bA = dI
	bB = dJ
	bC = dK
	bD = dL
	bE = dM
	bF = dN
	bG = dO
	bH = dP
	bI = dQ
	ap = dR
	aq = dS
	ar = dT
	as = dU
	at = dV
	goto h
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = W
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = V
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 104
	m.StepsLeft = b
	return 0
i:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	p = d3
	goto j
k:
	d5 = m.G0
	cj = d5 - 304
	m.G0 = cj
	ck = h - ao
	bJ = base.B2i32(uint32(ck) <= 255)
	j = cj
	q = ck
	goto l
m:
	if bJ != 0 {
		d7 = *(*int32)(unsafe.Add(a, uint32(w+60)))
		aM = base.B2i32(aL == 0)
		f = d7
		goto n
	}
	bw = -6
	goto c
o:
	if aM != 0 {
		k = h
		bO = aM
		bP = bx
		bQ = by
		l = q
		bR = bz
		bS = bA
		bT = bB
		bU = bC
		bV = bD
		bW = bE
		bX = bF
		bY = bG
		bZ = bH
		b0 = bI
		goto e
	}
	if q != 0 {
		cl = 0
		X = w + 72
		Y = f + 12
		Z = f + 40
		aa = f + 28
		ab = f + 8
		goto p
	}
	base.MemoryFill(m, x, int32(1), int32(256))
	bw = 0
	goto c
r:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)))
	aP = eb
	aQ = ea
	g = ao + r
	goto s
t:
	m.StepsLeft = b - 1
	ed = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aQ, g, h, j, f)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		A = h
		B = w
		C = aP
		D = aQ
		E = r
		F = q
		G = aN
		H = g
		I = X
		J = aO
		K = Y
		L = bK
		N = Z
		O = aa
		P = au
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = 0
		goto a
	}
	av = ed
	goto u
v:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	aR = cq
	aS = base.B2i32(cq != eg)
	goto w
x:
	ei = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto aP
	}
	cr = 0
aQ:
	cu = ei
	aw = cr
	goto A
aP:
	cr = aR
	goto aQ
y:
	m.StepsLeft = b - 1
	ek = Fn7095(m, g, h, f)
	a = m.M
	b = m.StepsLeft
	cs = 1
	el = m.G1
	if el == cs {
		A = h
		B = w
		C = aR
		D = aS
		E = r
		F = q
		G = aN
		H = g
		I = X
		J = aO
		K = Y
		L = av
		N = Z
		O = aa
		P = au
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = cs
		goto a
	}
	ct = ek
	goto z
B:
	cv = h - g
	en = base.B2i32(uint32(h) < uint32(aw+g))
	if uint32(h) < uint32(aw+g) {
		goto aR
	}
	cw = aw
aS:
	aT = base.B2i32(av <= 0)
	bL = en
	bM = cv
	n = cw
	goto C
aR:
	cw = cv
	goto aS
D:
	if aT != 0 {
		bN = aT
		aZ = bL
		a0 = bM
		a1 = av
		a2 = au
		goto d
	}
	cx = j
	goto E
G:
	cz = *(*int32)(unsafe.Add(a, uint32(y+4)))
	eq = base.B2i32(cz != 1)
	if cz != 1 {
		ay = eq
		az = aU
		aA = aV
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	er = base.B2i32(n != cA)
	if n != cA {
		ay = er
		az = aU
		aA = aV
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(y+8)))
	et = *(*int32)(unsafe.Add(a, uint32(aa)))
	aW = et
	ac = j + 272
	ad = es
	goto H
I:
	m.StepsLeft = b - 1
	ev = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac, f)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		A = h
		B = w
		C = y
		D = aW
		E = r
		F = q
		G = ac
		H = g
		I = X
		J = n
		K = Y
		L = ax
		N = Z
		O = aa
		P = ad
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = 2
		goto a
	}
	aX = ev
	goto J
K:
	ey = base.B2i32(aX != n)
	if aX != n {
		ay = ey
		az = ac
		aA = ad
		goto b
	}
	cB = y + 20
	aY = ax - 1
	cC = base.B2i32(aY == 0)
	if aY == 0 {
		bN = cB
		aZ = cC
		a0 = ac
		a1 = aY
		a2 = ad
		goto d
	}
	y = cB
	cy = cC
	aU = ac
	ax = aY
	aV = ad
	goto F
L:
	k = g
	bO = y
	bP = ay
	bQ = r
	l = r
	bR = az
	bS = g
	bT = X
	bU = n
	bV = Y
	bW = ax
	bX = Z
	bY = aa
	bZ = aA
	b0 = ab
	goto e
M:
	a3 = r + n
	cD = base.B2i32(uint32(a3) < uint32(q))
	if uint32(a3) < uint32(q) {
		cm = cD
		cn = aZ
		r = a3
		aN = a0
		co = g
		aO = n
		bK = a1
		au = a2
		goto q
	}
	cE = cD
	cF = a3
	goto N
O:
	cG = l + 1
	base.MemoryFill(m, x, cG, int32(256))
	if l != 0 {
		cH = 0
		cI = cG
		ae = j + 28
		cJ = cH
		cK = cH
		af = f + 12
		ag = f + 8
		ah = w + 72
		goto P
	}
	bw = 0
	goto c
R:
	a7 = base.B2i32(aL == 0)
	i = ao + s
	goto S
T:
	if a7 != 0 {
		cO = a7
		cP = b1
		o = a5
		goto X
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	eF = *(*int32)(unsafe.Add(a, uint32(f+40)))
	a8 = eF
	a9 = eE
	goto U
V:
	m.StepsLeft = b - 1
	eH = m.T0[a8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a9, i, k, j, f)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		A = k
		B = a8
		C = a9
		D = ae
		E = aB
		F = l
		G = aC
		H = a4
		I = i
		J = aD
		K = a5
		L = aE
		N = s
		O = aF
		P = aG
		Q = a6
		R = af
		S = ag
		T = ah
		U = aH
		V = aI
		W = 3
		goto a
	}
	cN = eH
	goto W
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	eK = *(*int32)(unsafe.Add(a, uint32(af)))
	ba = base.B2i32(cQ != eK)
	bb = cQ
	goto Z
aa:
	eM = base.B2i32(uint32(i) < uint32(k))
	if uint32(i) < uint32(k) {
		goto aT
	}
	cR = 0
aU:
	cT = eM
	aJ = cR
	goto ad
aT:
	cR = bb
	goto aU
ab:
	m.StepsLeft = b - 1
	eO = Fn7095(m, i, k, f)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		A = k
		B = ba
		C = bb
		D = ae
		E = aB
		F = l
		G = aC
		H = a4
		I = i
		J = aD
		K = o
		L = aE
		N = s
		O = aF
		P = aG
		Q = a6
		R = af
		S = ag
		T = ah
		U = aH
		V = aI
		W = 4
		goto a
	}
	cS = eO
	goto ac
ae:
	cU = k - i
	if uint32(k) < uint32(aJ+i) {
		goto aV
	}
	b2 = aJ
aW:
	b3 = base.B2i32(b2 <= 0)
	b4 = cU
	z = b2
	goto af
aV:
	b2 = cU
	goto aW
ag:
	if b3 != 0 {
		di = aJ
		dj = aB
		dk = aC
		dl = b4
		dm = aD
		dn = aE
		do = aF
		dp = aG
		dq = aH
		dr = aI
		goto aL
	}
	cV = 0
	ai = o & -2
	aj = o & 1
	goto ah
aj:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(t+i))))
	cZ = x + eT
	c0 = l - (t + s)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(c0)
	b7 = base.B2i32(o <= 0)
	bf = cZ
	u = c0
	goto ak
al:
	if b7 != 0 {
		bp = bf
		bq = bc
		br = b5
		bs = b6
		bt = bd
		bu = be
		goto f
	}
	bg = base.B2i32(o == 1)
	b8 = 0
	v = t + (j + 272)
	goto am
an:
	if bg != 0 {
		de = bg
		df = bf
		dg = bc
		bm = b8
		cb = bd
		cc = be
		goto aC
	}
	c1 = ae
	c2 = 0
	goto ao
aq:
	eX = *(*int32)(unsafe.Add(a, uint32(ak-20)))
	c7 = f + 28
	eY = *(*int32)(unsafe.Add(a, uint32(c7)))
	bh = c7
	bi = eY
	bj = j + 272
	al = eX
	goto ar
as:
	m.StepsLeft = b - 1
	e0 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, al, bj, f)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		A = k
		B = bh
		C = ak
		D = ae
		E = t
		F = l
		G = bi
		H = ai
		I = i
		J = aK
		K = o
		L = u
		N = s
		O = v
		P = bj
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = al
		W = 5
		goto a
	}
	c8 = e0
	goto at
au:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(e3+x))) = uint8(u)
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bk = e5
	am = j + 272
	an = e4
	goto av
aw:
	m.StepsLeft = b - 1
	e7 = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, an, am, f)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		A = k
		B = bk
		C = ak
		D = ae
		E = t
		F = l
		G = am
		H = ai
		I = i
		J = aK
		K = o
		L = u
		N = s
		O = v
		P = an
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = al
		W = 6
		goto a
	}
	c9 = e7
	goto ax
ay:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(x+fa))) = uint8(u)
	da = ak + 40
	bl = aK + 2
	db = base.B2i32(bl != ai)
	if bl != ai {
		c3 = db
		ak = da
		c4 = am
		aK = bl
		c5 = an
		c6 = al
		goto ap
	}
	dc = db
	b9 = da
	ca = bl
	goto az
aA:
	fc = base.B2i32(aj == 0)
	if aj == 0 {
		bp = b9
		bq = am
		br = ca
		bs = v
		bt = an
		bu = al
		goto f
	}
	dd = fc
	goto aB
aD:
	fe = *(*int32)(unsafe.Add(a, uint32(j+bm*20+8)))
	ff = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cd = ff
	bn = j + 272
	bo = fe
	goto aE
aF:
	m.StepsLeft = b - 1
	fh = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn, f)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		A = k
		B = cd
		C = bn
		D = ae
		E = t
		F = l
		G = bo
		H = ai
		I = i
		J = bm
		K = o
		L = u
		N = s
		O = v
		P = cb
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = cc
		W = 7
		goto a
	}
	goto aG
aH:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(x+fk))) = uint8(u)
	goto aI
aJ:
	bv = t + 1
	fm = base.B2i32(bv < z)
	if bv < z {
		cW = fm
		cX = bp
		t = bv
		bc = bq
		b5 = br
		cY = u
		b6 = bs
		bd = bt
		be = bu
		goto ai
	}
	dh = bv
	goto aK
aM:
	ce = s + z
	fo = base.B2i32(uint32(ce) < uint32(l))
	if uint32(ce) < uint32(l) {
		cL = fo
		b1 = di
		aB = dj
		aC = dk
		a4 = dl
		cM = i
		aD = dm
		a5 = o
		aE = dn
		s = ce
		aF = do
		aG = dp
		a6 = z
		aH = dq
		aI = dr
		goto Q
	}
	goto aN
aO:
	m.G0 = j + 304
	m.StepsLeft = b
	return bw
}
func Fn7077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, dc, dd, de, df, dg, k, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, h, f, g, bx, by, bz, r, i, s, l, j, ds, dt, du int32
	var dv, dw, dx, dy, n, dz, dA, bA, bB, dB, o, p, b, dC, dD, bC int32
	var aB, bD, dE, aC, aD, dF, ad, S, ae, T, dG, bE, dH, dI, af, dJ int32
	var bF, dK, ag, ah, dL, bG, bH, U, bI, J, V, bJ, dM, bK, dN, dO int32
	var ai, W, dP, dQ, bL, dR, aj, dS, bM, dT, aE, bN, ak, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, dU, bZ, X, b0, b1, b2, b3, dV int32
	var dW, dX, b4, dY, b5, b6, aF, aG, aH, aI, aJ, dZ, b7, aK, d0, b8 int32
	var b9, d1, d2, aL, al, aM, d3, d4, d5, aN, d6, ca, cb, cc, aO, aP int32
	var aQ, aR, aS, Y, cd, ce, d7, d8, am, an, d9, ea, eb, ao, ec, aT int32
	var ed, aU, aV, cf, cg, ch, ee, Z, ci, cj, ck, aW, aX, aY, aZ, ef int32
	var cl, cm, K, cn, eg, eh, ap, aa, ei, ej, ek, aq, el, em, ar, co int32
	var cp, a0, cq, a1, a2, a3, cr, cs, ct, en, L, cu, cv, a4, a5, a6 int32
	var a7, a8, eo, ep, cw, eq, ab, as, er, cx, cy, es, et, at, a9, N int32
	var eu, ev, ew, ba, ex, cz, ey, bb, cA, cB, ez, eA, cC, cD, cE, bc int32
	var eB, cF, cG, cH, cI, cJ, cK, cL, cM, cN, eC, cO, bd, cP, cQ, cR int32
	var be, cS, cT, cU, cV, cW, cX, eD, O, P, au, cY, cZ, Q, bf, bg int32
	var bh, bi, bj, bk, eE, bl, eF, eG, bm, av, eH, eI, eJ, aw, eK, c0 int32
	var bn, c1, c2, eL, c3, c4, t, I, ac, c5, c6, u, bo, bp, bq, br int32
	var bs, bt, eM, c7, ax, ay, eN, bu, eO, c8, eP, az, R, eQ, eR, eS int32
	var aA, eT, eU, c9, eV, bv, da, eW, eX, bw, eY, eZ, e0, db, d, e int32
	var e1, w, x, y, z, A, B, C, D, E, F, G, H, e2, e3, e4 int32
	var e5, e6, e7, q, e8, e9, fa int32
	v = 0
	dc = m.G1
	if dc == 2 {
		goto c
	}
	h = l0
	f = l1
	g = l2
	bx = v
	by = v
	bz = v
	r = v
	i = v
	s = v
	l = v
	j = v
d:
	ds = m.G1
	if ds == 2 {
		goto e
	}
	n = v
f:
	dz = m.G1
	if dz == 0 {
		goto g
	}
	o = bx
	p = by
	b = bz
h:
	dC = m.G1
	if dC == 0 {
		goto i
	}
	ad = o
	S = p
	ae = r
	T = s
j:
	dG = m.G1
	bE = 0
	if base.B2i32(dG == bE)|base.B2i32(n == bE) != 0 {
		goto k
	}
	af = ad
l:
	dJ = m.G1
	if dJ == 0 {
		goto m
	}
	ag = af
	ah = l
n:
	dL = m.G1
	if dL == 0 {
		goto o
	}
	bG = S
	bH = ae
	U = j
p:
	bI = ag
	J = bG
	V = bH
	bJ = i
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dM = m.G1
	if dM == 0 {
		goto r
	}
	ai = bI
	W = bJ
s:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	aj = ai
u:
	dS = m.G1
	if dS == 0 {
		goto v
	}
	bQ = aj
	bR = J
	bS = V
	bT = W
w:
	bU = bQ
	bV = bR
	bW = bS
	bX = bT
	bY = U
x:
	dU = m.G1
	if dU != 0 {
		goto y
	}
	bZ = 0
z:
	X = bZ
	b0 = bV
	b1 = bW
	b2 = bX
	b3 = bY
A:
	dV = m.G1
	if dV == 0 {
		goto B
	}
	b5 = X
	b6 = b0
	aF = b1
	aG = b2
	aH = T
	aI = ah
	aJ = b3
C:
	dZ = m.G1
	if dZ == 0 {
		goto D
	}
	aL = h
	al = b5
	aM = b6
E:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	aN = al
G:
	d6 = m.G1
	if d6 == 0 {
		d = aN
		e = b
		goto a
	}
	ca = aL
	cb = aN
	cc = aM
	aO = aF
	aP = aG
	aQ = aH
	aR = aI
	aS = aJ
H:
	Y = ca
	cd = cb
	ce = cc
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d7 = m.G1
	if d7 == 0 {
		goto J
	}
	am = cd
	an = ce
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
	ao = am
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	cf = Y
	cg = ao
	ch = an
O:
	ee = m.G1
	if ee == 0 {
		goto P
	}
	Z = cf
	ci = cg
	cj = ch
	ck = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
Q:
	ef = m.G1
	if ef != 0 {
		goto R
	}
	cl = Z
S:
	cm = ci
	K = cl
	cn = ck
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = m.G1
	if eg == 0 {
		goto U
	}
	ap = cm
	aa = cn
V:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(n == 4) != 0 {
		goto W
	}
	aq = ap
X:
	el = m.G1
	if el == 0 {
		goto Y
	}
	cr = aq
	cs = K
	ct = aa
Z:
	en = m.G1
	if en == 0 {
		goto aa
	}
	L = Z
	cu = cr
	cv = cs
	a4 = ct
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
ab:
	eo = m.G1
	if eo == 0 {
		goto ac
	}
	ab = cu
	as = cv
ad:
	er = m.G1
	if er == 0 {
		goto ae
	}
	at = L
	a9 = g
	N = as
af:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(n == 5) != 0 {
		goto ag
	}
	ba = at
ah:
	ex = m.G1
	if ex == 0 {
		goto ai
	}
	bb = ba
	cA = a9
	cB = N
aj:
	ez = m.G1
	if ez != 0 {
		goto ak
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	cC = eA - ab
al:
	cD = cA
	cE = cB
	bc = cC
am:
	eB = m.G1
	if eB == 0 {
		goto an
	}
	cF = bc
	cG = cD
	cH = ab
	cI = cE
	cJ = a4
	cK = a5
	cL = a6
	cM = a7
	cN = a8
ao:
	eC = m.G1
	if eC == 0 {
		goto ap
	}
	cO = cF
	bd = f
	cP = cG
	cQ = cH
	cR = cI
	be = b
	cS = n
	cT = cJ
	cU = cK
	cV = cL
	cW = cM
	cX = cN
aq:
	eD = m.G1
	if eD == 0 {
		goto ar
	}
	O = cO
	P = bd
	au = cP
	cY = cQ
	cZ = cR
	Q = be
	bf = cS
	bg = cT
	bh = cU
	bi = cV
	bj = cW
	bk = cX
as:
	eE = m.G1
	if eE == 0 {
		goto at
	}
	bm = cY
	av = cZ
au:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(bf == 6) != 0 {
		goto av
	}
	aw = bm
aw:
	eK = m.G1
	if eK == 0 {
		goto ax
	}
	t = O
	I = P
	ac = au
	c5 = aw
	c6 = av
	u = Q
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
ay:
	eM = m.G1
	if eM == 0 {
		goto az
	}
	ax = c5
	ay = c6
aA:
	eN = m.G1
	if eN == 0 {
		goto aB
	}
	az = ax
	R = ay
aC:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(bo == 7) != 0 {
		goto aD
	}
	aA = az
aE:
	eT = m.G1
	if eT == 0 {
		goto aF
	}
	bv = aA
	da = R
aG:
	eW = m.G1
	if eW == 0 {
		goto aH
	}
	bw = t
aI:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(bo == 8) != 0 {
		goto aJ
	}
	db = bv
aK:
	d = db
	e = u
a:
	e1 = m.G1
	if e1 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 44
	dg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	di = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+28))
	do = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = dh
	f = dr
	g = di
	bx = dj
	by = dk
	bz = dl
	r = dm
	i = dn
	s = do
	l = dp
	j = dq
	goto d
b:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = H
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = G
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 44
	m.StepsLeft = c
	return 0
e:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	n = dy
	goto f
g:
	dA = m.G0
	bA = dA - 16
	m.G0 = bA
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	o = bB
	p = dB
	b = bA
	goto h
i:
	switch p {
	case 0:
		L = h
		cu = o
		cv = p
		a4 = r
		a5 = i
		a6 = s
		a7 = l
		a8 = j
		goto ab
	case 1, 3:
		cO = h
		bd = f
		cP = g
		cQ = o
		cR = p
		be = b
		cS = n
		cT = r
		cU = i
		cV = s
		cW = l
		cX = j
		goto aq
	case 2:
		cF = h
		cG = g
		cH = o
		cI = p
		cJ = r
		cK = i
		cL = s
		cM = l
		cN = j
		goto ao
	case 4:
	case 5:
		O = h
		P = f
		au = g
		cY = o
		cZ = p
		Q = b
		bf = n
		bg = r
		bh = i
		bi = s
		bj = l
		bk = j
		goto as
	case 6:
		t = h
		I = f
		ac = g
		c5 = o
		c6 = p
		u = b
		bo = n
		bp = r
		bq = i
		br = s
		bs = l
		bt = j
		goto ay
	default:
		d = o
		e = b
		goto a
	case 8:
		ca = h
		cb = o
		cc = p
		aO = r
		aP = i
		aQ = s
		aR = l
		aS = j
		goto H
	case 9:
		Z = h
		ci = o
		cj = p
		ck = r
		aW = i
		aX = s
		aY = l
		aZ = j
		goto Q
	case 10:
		b5 = o
		b6 = p
		aF = r
		aG = i
		aH = s
		aI = l
		aJ = j
		goto C
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if dD&128 != 0 {
		d = 0
		e = b
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if bC != 0 {
		goto aM
	}
	aB = h + 12
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	dE = *(*int32)(unsafe.Add(a, uint32(g+60)))
	if dE < bD {
		goto aO
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+104)))
	if aC != 0 {
		goto aP
	}
	aD = g + 72
aQ:
	dF = *(*int32)(unsafe.Add(a, uint32(aD+bD<<2)))
	ad = dF
	S = aB
	ae = aC
	T = aD
	goto j
aM:
	aB = bC
	goto aN
aO:
	d = -208
	e = b
	goto a
aP:
	aD = aC
	goto aQ
k:
	m.StepsLeft = c - 1
	dH = Fn7077(m, ad, f, g)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		w = h
		x = f
		y = g
		z = ad
		A = S
		B = b
		C = ae
		D = i
		E = T
		F = l
		G = j
		H = 0
		goto b
	}
	af = dH
	goto l
m:
	if af != 0 {
		d = af
		e = b
		goto a
	}
	bF = h + 8
	dK = *(*int32)(unsafe.Add(a, uint32(bF)))
	ag = base.B2i32(dK < 2)
	ah = bF
	goto n
o:
	if ag != 0 {
		bU = ag
		bV = S
		bW = ae
		bX = i
		bY = j
		goto x
	}
	bG = S + 4
	bH = 1
	U = g + 60
	goto p
r:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(dN < bK) {
		dO = *(*int32)(unsafe.Add(a, uint32(T+bK<<2)))
		ai = dO
		W = b + 12
		goto s
	}
	d = -208
	e = b
	goto a
t:
	m.StepsLeft = c - 1
	dQ = Fn7077(m, ai, W, g)
	a = m.M
	c = m.StepsLeft
	bL = 1
	dR = m.G1
	if dR == bL {
		w = h
		x = f
		y = g
		z = ai
		A = J
		B = b
		C = V
		D = W
		E = T
		F = ah
		G = U
		H = bL
		goto b
	}
	aj = dQ
	goto u
v:
	if aj != 0 {
		X = aj
		b0 = J
		b1 = V
		b2 = W
		b3 = U
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = base.B2i32(uint32(dT) <= uint32(bM))
	if aE == 0 {
		goto aR
	}
aS:
	bN = J + 4
	ak = V + 1
	bO = *(*int32)(unsafe.Add(a, uint32(ah)))
	bP = base.B2i32(ak < bO)
	if ak < bO {
		bI = bP
		J = bN
		V = ak
		bJ = aE
		goto q
	}
	bQ = bP
	bR = bN
	bS = ak
	bT = aE
	goto w
aR:
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	goto aS
y:
	bZ = bU
	goto z
B:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	if dW&128 == 0 {
		d = X
		e = b
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(dX+12)))
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(dY) <= uint32(b4) {
		d = X
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	d = X
	e = b
	goto a
D:
	b7 = h + 20
	aK = *(*int32)(unsafe.Add(a, uint32(b7)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	b8 = 0
	b9 = base.B2i32(d0&128 == b8)
	if b9 != b8 {
		aL = b9
		al = aK
		aM = b7
		goto E
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+4))))
	if d1&1 != 0 {
		d2 = *(*int32)(unsafe.Add(a, uint32(aK+28)))
		*(*int32)(unsafe.Add(a, uint32(f))) = d2
		d = 0
		e = b
		goto a
	}
	d = 0
	e = b
	goto a
F:
	m.StepsLeft = c - 1
	d4 = Fn7077(m, al, f, g)
	a = m.M
	c = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		w = aL
		x = f
		y = g
		z = al
		A = aM
		B = b
		C = aF
		D = aG
		E = aH
		F = aI
		G = aJ
		H = 2
		goto b
	}
	aN = d4
	goto G
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	am = b + 12
	an = d8
	goto K
L:
	m.StepsLeft = c - 1
	ea = Fn7077(m, an, am, g)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		w = Y
		x = f
		y = g
		z = am
		A = an
		B = b
		C = aO
		D = aP
		E = aQ
		F = aR
		G = aS
		H = 3
		goto b
	}
	ao = ea
	goto M
N:
	if ao != 0 {
		d = ao
		e = b
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = aT + ed
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if aV != 0 {
		Y = aV
		cd = aT
		ce = aU
		goto I
	}
	cf = aV
	cg = aT
	ch = aU
	goto O
P:
	d = 0
	e = b
	goto a
R:
	cl = cj
	goto S
U:
	eh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ap = eh
	aa = b + 12
	goto V
W:
	m.StepsLeft = c - 1
	ej = Fn7077(m, ap, aa, g)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		w = Z
		x = f
		y = g
		z = ap
		A = K
		B = b
		C = aa
		D = aW
		E = aX
		F = aY
		G = aZ
		H = 4
		goto b
	}
	aq = ej
	goto X
Y:
	if aq != 0 {
		d = aq
		e = b
		goto a
	}
	if Z == K {
		goto aT
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	cp = base.B2i32(uint32(co) <= uint32(ar))
	if uint32(co) <= uint32(ar) {
		a1 = ar
		a2 = cp
		goto aU
	}
	a0 = ar
	cq = cp
aV:
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	a1 = a0
	a2 = cq
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if a3 != 0 {
		cm = a1
		K = a3
		cn = a2
		goto T
	}
	cr = a1
	cs = a3
	ct = a2
	goto Z
aT:
	em = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = em
	cq = aa
	goto aV
aa:
	d = 0
	e = b
	goto a
ac:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(L+12))))
	cw = 4
	eq = *(*int32)(unsafe.Add(a, uint32(L+cw)))
	ab = eq
	as = base.B2i32(ep&cw == 0)
	goto ad
ae:
	if as != 0 {
		bb = L
		cA = g
		cB = as
		goto aj
	}
	cx = 8
	cy = g + cx
	es = *(*int32)(unsafe.Add(a, uint32(cy)))
	et = *(*int32)(unsafe.Add(a, uint32(L+cx)))
	at = et
	a9 = cy
	N = es
	goto af
ag:
	m.StepsLeft = c - 1
	ev = Fn7100(m, N, ab, at)
	a = m.M
	c = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		w = at
		x = f
		y = a9
		z = ab
		A = N
		B = b
		C = a4
		D = a5
		E = a6
		F = a7
		G = a8
		H = 5
		goto b
	}
	ba = ev
	goto ah
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(N+12)))
	ey = base.I32_div_s(ba+2, int32(3))
	cD = cz
	cE = N
	bc = cz * ey
	goto am
ak:
	cC = bb
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	d = 0
	e = b
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	d = 0
	e = b
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	d = 0
	e = be
	goto a
at:
	bl = 0
	eF = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if eF <= bl {
		d = bl
		e = Q
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bm = bl
	av = eG
	goto au
av:
	m.StepsLeft = c - 1
	eI = Fn7077(m, av, P, au)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		w = O
		x = P
		y = au
		z = bm
		A = av
		B = Q
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = 6
		goto b
	}
	aw = eI
	goto aw
ax:
	if aw != 0 {
		d = aw
		e = Q
		goto a
	}
	c0 = 0
	bn = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if bn != 0 {
		goto aW
	}
	c4 = c0
aX:
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	d = c0
	e = Q
	goto a
aW:
	c1 = -1
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	eL = base.I32_div_u_s(c1, bn)
	if uint32(eL) <= uint32(c2) {
		goto aY
	}
	c3 = c2 * bn
aZ:
	c4 = c3
	goto aX
aY:
	c3 = c1
	goto aZ
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if base.I32_popcnt(c7) == 1 {
		ax = 0
		ay = base.I32_ctz(c7)
		goto aA
	}
	d = 0
	e = u
	goto a
aB:
	switch ay {
	case 0:
	case 1, 2, 3:
		bv = ax
		da = ay
		goto aG
	default:
		d = ax
		e = u
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bu&1 != 0 {
		goto a0
	}
	if bu&8 != 0 {
		goto a1
	}
	c8 = t + 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = bu | 8
	eP = *(*int32)(unsafe.Add(a, uint32(t+24)))
	az = eP
	R = c8
	goto aC
a0:
	eO = *(*int32)(unsafe.Add(a, uint32(t+28)))
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	d = 0
	e = u
	goto a
a1:
	d = 0
	e = u
	goto a
aD:
	m.StepsLeft = c - 1
	eR = Fn7077(m, az, I, ac)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		w = t
		x = I
		y = ac
		z = az
		A = R
		B = u
		C = bp
		D = bq
		E = br
		F = bs
		G = bt
		H = 7
		goto b
	}
	aA = eR
	goto aE
aF:
	eU = *(*int32)(unsafe.Add(a, uint32(R)))
	c9 = eU & -9
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if aA != 0 {
		d = aA
		e = u
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c9 | 1
	*(*int32)(unsafe.Add(a, uint32(t+28))) = eV
	d = 0
	e = u
	goto a
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(t+24)))
	bw = eX
	goto aI
aJ:
	m.StepsLeft = c - 1
	eZ = Fn7077(m, bw, I, ac)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		w = bw
		x = I
		y = ac
		z = bv
		A = da
		B = u
		C = bp
		D = bq
		E = br
		F = bs
		G = bt
		H = 8
		goto b
	}
	db = eZ
	goto aK
aL:
	m.G0 = e + 16
	m.StepsLeft = c
	return d
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, cR, cS, cT, cU, cV, h, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, i, d, g, bl, bm, bn, s, n, o, t, u, c7, c8, c9 int32
	var da, db, dc, dd, v, de, df, bo, bp, dg, j, k, b, dh, Q, bq int32
	var br, aE, aF, di, dj, Z, aa, dk, bs, dl, dm, ab, dn, ac, aG, L int32
	var bt, bu, ad, ae, aH, bv, bw, bx, by, bz, do, bA, bB, bC, aI, aJ int32
	var R, bD, bE, dp, dq, af, ag, dr, ds, bF, dt, ah, du, ai, dv, aK int32
	var aL, bG, bH, bI, dw, N, bJ, bK, aM, aN, dx, dy, bL, dz, S, aj int32
	var dA, bM, bN, dB, dC, ak, al, T, dD, dE, dF, aO, dG, dH, bO, aP int32
	var bP, bQ, dI, dJ, bR, bS, bT, aQ, dK, bU, aR, bV, bW, bX, bY, dL int32
	var bZ, dM, dN, b0, aS, b1, b2, b3, b4, dO, b5, dP, dQ, w, x, b6 int32
	var b7, aT, b8, dR, b9, ca, dS, aU, aV, am, dT, cb, cc, aW, cd, ce int32
	var cf, cg, an, ao, ch, U, ci, ap, dU, cj, dV, dW, aq, ar, dX, dY int32
	var dZ, as, d0, ck, d1, cl, at, cm, cn, co, cp, cq, d2, cr, d3, cs int32
	var ct, cu, V, aX, cv, cw, cx, cy, d4, cz, d5, aY, cA, cB, d6, cC int32
	var W, au, cD, aZ, a0, a1, a2, a3, a4, d7, d8, X, d9, ea, av, eb int32
	var ec, ed, a5, ee, cE, cF, ef, O, aw, cG, a6, a7, a8, a9, ba, bb int32
	var eg, eh, ei, ax, ej, ek, el, ay, em, bc, az, cH, en, cI, cJ, p int32
	var y, Y, cK, cL, q, bd, be, bf, bg, bh, eo, cM, aA, aB, ep, bi int32
	var eq, cN, er, aC, P, es, et, eu, aD, ev, ew, cO, ex, bj, cP, ey int32
	var ez, bk, eA, eB, eC, cQ, e, f, eD, z, A, B, C, D, E, F int32
	var G, H, I, J, K, eE, eF, eG, eH, eI, eJ, l, eK, eL, eM int32
	r = 0
	cR = m.G1
	if cR == 2 {
		goto c
	}
	i = l0
	d = l1
	g = l2
	bl = r
	bm = r
	bn = r
	s = r
	n = r
	o = r
	t = r
	u = r
d:
	c7 = m.G1
	if c7 == 2 {
		goto e
	}
	v = r
f:
	de = m.G1
	if de == 0 {
		goto g
	}
	j = bl
	k = bm
	b = bn
h:
	dh = m.G1
	if dh == 0 {
		goto i
	}
j:
	Q = i
	bq = j
	br = k
	aE = n
	aF = o
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	di = m.G1
	if di == 0 {
		goto l
	}
	Z = bq
	aa = br
m:
	dk = m.G1
	bs = 0
	if base.B2i32(dk == bs)|base.B2i32(v == bs) != 0 {
		goto n
	}
	ab = Z
o:
	dn = m.G1
	if dn == 0 {
		goto p
	}
	bv = Q
	bw = ab
	bx = aa
	by = aE
	bz = aF
q:
	do = m.G1
	if do == 0 {
		goto r
	}
	bA = bv
	bB = bw
	bC = bx
	aI = by
	aJ = bz
s:
	R = bA
	bD = bB
	bE = bC
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dp = m.G1
	if dp == 0 {
		goto u
	}
	af = bD
	ag = bE
v:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
	ah = af
x:
	du = m.G1
	if du == 0 {
		goto y
	}
	bG = R
	bH = ah
	bI = ag
z:
	dw = m.G1
	if dw == 0 {
		goto A
	}
	N = bG
	bJ = bH
	bK = bI
	aM = aI
	aN = aJ
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	S = bJ
	aj = bK
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	ak = N
	al = g
	T = aj
F:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(v == 2) != 0 {
		goto G
	}
	aO = ak
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	aP = aO
	bP = al
	bQ = T
J:
	dI = m.G1
	if dI != 0 {
		goto K
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	bR = dJ - S
L:
	bS = bP
	bT = bQ
	aQ = bR
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	bU = aQ
	aR = bS
	bV = S
	bW = bT
	bX = aM
	bY = aN
O:
	dL = m.G1
	if dL == 0 {
		goto P
	}
	b0 = bU
	aS = aR
	b1 = bV
	b2 = bW
	b3 = bX
	b4 = bY
Q:
	dO = m.G1
	if dO == 0 {
		goto R
	}
	w = b0
	x = aS
	b6 = b1
	b7 = b2
	aT = b3
	b8 = b4
S:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	aU = b6
	aV = b7
	am = b8
U:
	dT = m.G1
	if dT == 0 {
		goto V
	}
	ce = aU
	cf = aV
	cg = aT
	an = t
	ao = u
W:
	ch = ce
	U = cf
	ci = s
	ap = cg
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dU = m.G1
	if dU == 0 {
		goto Y
	}
	aq = ch
	ar = ci
Z:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(v == 3) != 0 {
		goto aa
	}
	as = aq
ab:
	d0 = m.G1
	if d0|as == 0 {
		goto ac
	}
	co = U
	cp = ar
	cq = ap
ad:
	d2 = m.G1
	if d2 == 0 {
		goto ae
	}
	cs = w
	ct = co
af:
	cu = cs
	V = as
	aX = ct
	cv = cp
	cw = cq
	cx = an
	cy = ao
ag:
	d4 = m.G1
	if d4 == 0 {
		goto ah
	}
	W = cu
	au = x
	cD = V
	aZ = aX
	a0 = cv
	a1 = cw
	a2 = am
	a3 = cx
	a4 = cy
ai:
	d7 = m.G1
	if d7 == 0 {
		goto aj
	}
	X = cD
ak:
	d9 = m.G1
	if d9 == 0 {
		goto al
	}
	av = W
am:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(v == 4) != 0 {
		goto an
	}
	a5 = X
ao:
	ee = m.G1
	if ee == 0 {
		e = a5
		f = b
		goto a
	}
	cE = av
	cF = a5
ap:
	ef = m.G1
	if ef == 0 {
		goto aq
	}
	O = cE
	aw = au
	cG = cF
	a6 = aZ
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
ar:
	eg = m.G1
	if eg == 0 {
		goto as
	}
	ax = cG
at:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(v == 5) != 0 {
		goto au
	}
	ay = ax
av:
	em = m.G1
	if em == 0 {
		goto aw
	}
	p = O
	y = d
	Y = aw
	cK = ay
	cL = a6
	q = b
	bd = a7
	be = a8
	bf = a9
	bg = ba
	bh = bb
ax:
	eo = m.G1
	if eo == 0 {
		goto ay
	}
	aA = cK
	aB = cL
az:
	ep = m.G1
	if ep == 0 {
		goto aA
	}
	aC = aA
	P = aB
aB:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(v == 6) != 0 {
		goto aC
	}
	aD = aC
aD:
	ev = m.G1
	if ev == 0 {
		goto aE
	}
	bj = aD
	cP = P
aF:
	ey = m.G1
	if ey == 0 {
		goto aG
	}
	bk = p
aH:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(v == 7) != 0 {
		goto aI
	}
	cQ = bj
aJ:
	e = cQ
	f = q
a:
	eD = m.G1
	if eD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 44
	cV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = cW
	d = c6
	g = cX
	bl = cY
	bm = cZ
	bn = c0
	s = c1
	n = c2
	o = c3
	t = c4
	u = c5
	goto d
b:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = K
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = J
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 44
	m.StepsLeft = c
	return 0
e:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	v = dd
	goto f
g:
	df = m.G0
	bo = df - 16
	m.G0 = bo
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	j = bp
	k = dg
	b = bo
	goto h
i:
	switch k {
	case 0:
		N = i
		bJ = j
		bK = k
		aM = n
		aN = o
		goto B
	case 1, 3:
		b0 = i
		aS = g
		b1 = j
		b2 = k
		b3 = n
		b4 = o
		goto Q
	case 2:
		bU = i
		aR = g
		bV = j
		bW = k
		bX = n
		bY = o
		goto O
	case 4:
		w = i
		x = g
		b6 = j
		b7 = k
		aT = n
		b8 = o
		goto S
	case 5:
		O = i
		aw = g
		cG = j
		a6 = k
		a7 = s
		a8 = n
		a9 = o
		ba = t
		bb = u
		goto ar
	case 6:
		p = i
		y = d
		Y = g
		cK = j
		cL = k
		q = b
		bd = s
		be = n
		bf = o
		bg = t
		bh = u
		goto ax
	default:
		e = j
		f = b
		goto a
	case 8:
	case 9:
		bA = i
		bB = j
		bC = k
		aI = n
		aJ = o
		goto s
	case 10:
		W = i
		au = g
		cD = j
		aZ = k
		a0 = s
		a1 = n
		a2 = o
		a3 = t
		a4 = u
		goto ai
	}
	goto j
l:
	dj = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	Z = dj
	aa = b + 12
	goto m
n:
	m.StepsLeft = c - 1
	dl = Fn7094(m, Z, aa, g)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		z = Q
		A = d
		B = g
		C = Z
		D = aa
		E = b
		F = s
		G = aE
		H = aF
		I = t
		J = u
		K = 0
		goto b
	}
	ab = dl
	goto o
p:
	if ab != 0 {
		e = ab
		f = b
		goto a
	}
	ac = -1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG == ac {
		goto aL
	}
	bt = aG + L
aM:
	bu = base.B2i32(L == -1)
	if L == -1 {
		goto aN
	}
	ad = bt
aO:
	if uint32(aG^-1) < uint32(L) {
		goto aP
	}
	ae = ad
aQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	aH = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if aH != 0 {
		Q = aH
		bq = ae
		br = L
		aE = ad
		aF = bu
		goto k
	}
	bv = aH
	bw = ae
	bx = L
	by = ad
	bz = bu
	goto q
aL:
	bt = ac
	goto aM
aN:
	ad = ac
	goto aO
aP:
	ae = ac
	goto aQ
r:
	e = 0
	f = b
	goto a
u:
	dq = *(*int32)(unsafe.Add(a, uint32(R+4)))
	af = dq
	ag = b + 12
	goto v
w:
	m.StepsLeft = c - 1
	ds = Fn7094(m, af, ag, g)
	a = m.M
	c = m.StepsLeft
	bF = 1
	dt = m.G1
	if dt == bF {
		z = R
		A = d
		B = g
		C = af
		D = ag
		E = b
		F = s
		G = aI
		H = aJ
		I = t
		J = u
		K = bF
		goto b
	}
	ah = ds
	goto x
y:
	if ah != 0 {
		e = ah
		f = b
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = base.B2i32(uint32(ai) <= uint32(dv))
	if aK == 0 {
		goto aR
	}
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if aL != 0 {
		R = aL
		bD = ai
		bE = aK
		goto t
	}
	bG = aL
	bH = ai
	bI = aK
	goto z
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	goto aS
A:
	e = 0
	f = b
	goto a
C:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(N+12))))
	bL = 4
	dz = *(*int32)(unsafe.Add(a, uint32(N+bL)))
	S = dz
	aj = base.B2i32(dy&bL == 0)
	goto D
E:
	if aj != 0 {
		aP = N
		bP = g
		bQ = aj
		goto J
	}
	bM = 8
	bN = g + bM
	dB = *(*int32)(unsafe.Add(a, uint32(bN)))
	dC = *(*int32)(unsafe.Add(a, uint32(N+bM)))
	ak = dC
	al = bN
	T = dB
	goto F
G:
	m.StepsLeft = c - 1
	dE = Fn7100(m, T, S, ak)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		z = ak
		A = d
		B = al
		C = S
		D = T
		E = b
		F = s
		G = aM
		H = aN
		I = t
		J = u
		K = 2
		goto b
	}
	aO = dE
	goto H
I:
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	bO = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	bS = bO
	bT = T
	aQ = bO * aO
	goto M
K:
	bR = aP
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	e = 0
	f = b
	goto a
P:
	bZ = 8
	dM = *(*int32)(unsafe.Add(a, uint32(aR+bZ)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+bZ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	e = 0
	f = b
	goto a
R:
	b5 = 8
	dP = *(*int32)(unsafe.Add(a, uint32(aS+b5)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+b5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ
	e = 0
	f = b
	goto a
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if b9&128 == 0 {
		ca = w + 8
		dS = *(*int32)(unsafe.Add(a, uint32(ca)))
		aU = base.B2i32(0 < dS)
		aV = b9
		am = ca
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	e = 0
	f = b
	goto a
V:
	if aU == 0 {
		goto aT
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x+104)))
	if cb != 0 {
		goto aU
	}
	cc = x + 72
aV:
	aW = *(*int32)(unsafe.Add(a, uint32(w+36)))
	if aW != 0 {
		goto aW
	}
	cd = w + 12
aX:
	ce = aW
	cf = cd
	cg = 0
	an = cc
	ao = x + 60
	goto W
aT:
	cu = w
	V = 0
	aX = aV
	cv = s
	cw = aT
	cx = t
	cy = u
	goto ag
aU:
	cc = cb
	goto aV
aW:
	cd = aW
	goto aX
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if !(dV < cj) {
		dW = *(*int32)(unsafe.Add(a, uint32(an+cj<<2)))
		aq = dW
		ar = b + 12
		goto Z
	}
	e = -208
	f = b
	goto a
aa:
	m.StepsLeft = c - 1
	dY = Fn7094(m, aq, ar, x)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		z = w
		A = d
		B = x
		C = aq
		D = U
		E = b
		F = ar
		G = ap
		H = am
		I = an
		J = ao
		K = 3
		goto b
	}
	as = dY
	goto ab
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(d1) < uint32(ck) {
		goto aY
	}
aZ:
	cl = U + 4
	at = ap + 1
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	cn = base.B2i32(at < cm)
	if at < cm {
		ch = as
		U = cl
		ci = cn
		ap = at
		goto X
	}
	co = cl
	cp = cn
	cq = at
	goto ad
aY:
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	goto aZ
ae:
	cr = w + 4
	d3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = cr
	ct = d3
	goto af
ah:
	if aX&32768 == 0 {
		e = V
		f = b
		goto a
	}
	cz = 8
	d5 = *(*int32)(unsafe.Add(a, uint32(x+cz)))
	aY = *(*int32)(unsafe.Add(a, uint32(d5+cz)))
	if aY == 0 {
		goto a0
	}
	cA = -1
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	d6 = base.I32_div_u_s(cA, aY)
	if uint32(d6) <= uint32(cB) {
		goto a1
	}
	cC = cB * aY
a2:
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	e = V
	f = b
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	e = V
	f = b
	goto a
a1:
	cC = cA
	goto a2
aj:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(W+4))))
	X = d8 & 128
	goto ak
al:
	if X != 0 {
		cE = W
		cF = X
		goto ap
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W+20)))
	av = ea
	goto am
an:
	m.StepsLeft = c - 1
	ec = Fn7094(m, av, d, au)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		z = av
		A = d
		B = au
		C = X
		D = aZ
		E = b
		F = a0
		G = a1
		H = a2
		I = a3
		J = a4
		K = 4
		goto b
	}
	a5 = ec
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	e = 0
	f = b
	goto a
as:
	eh = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if eh != 0 {
		ei = *(*int32)(unsafe.Add(a, uint32(O+8)))
		ax = ei
		goto at
	}
	e = 0
	f = b
	goto a
au:
	m.StepsLeft = c - 1
	ek = Fn7094(m, ax, d, aw)
	a = m.M
	c = m.StepsLeft
	el = m.G1
	if el == 1 {
		z = O
		A = d
		B = aw
		C = ax
		D = a6
		E = b
		F = a7
		G = a8
		H = a9
		I = ba
		J = bb
		K = 5
		goto b
	}
	ay = ek
	goto av
aw:
	if ay != 0 {
		e = ay
		f = b
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc == 0 {
		goto a3
	}
	az = *(*int32)(unsafe.Add(a, uint32(O+16)))
	switch az + 1 {
	case 0:
		goto a4
	case 1:
		cJ = az
		goto a5
	default:
	}
	cH = -1
	en = base.I32_div_u_s(cH, az)
	if uint32(en) <= uint32(bc) {
		goto a6
	}
	cI = az * bc
a7:
	cJ = cI
a5:
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	e = 0
	f = b
	goto a
a3:
	e = 0
	f = b
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	e = 0
	f = b
	goto a
a6:
	cI = cH
	goto a7
ay:
	cM = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if base.I32_popcnt(cM) == 1 {
		aA = 0
		aB = base.I32_ctz(cM)
		goto az
	}
	e = 0
	f = q
	goto a
aA:
	switch aB {
	case 0:
	case 1, 2, 3:
		bj = aA
		cP = aB
		goto aF
	default:
		e = aA
		f = q
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bi&2 != 0 {
		goto a8
	}
	if bi&8 != 0 {
		goto a9
	}
	cN = p + 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = bi | 8
	er = *(*int32)(unsafe.Add(a, uint32(p+24)))
	aC = er
	P = cN
	goto aB
a8:
	eq = *(*int32)(unsafe.Add(a, uint32(p+32)))
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	e = 0
	f = q
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(y))) = -1
	e = 0
	f = q
	goto a
aC:
	m.StepsLeft = c - 1
	et = Fn7094(m, aC, y, Y)
	a = m.M
	c = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		z = p
		A = y
		B = Y
		C = aC
		D = P
		E = q
		F = bd
		G = be
		H = bf
		I = bg
		J = bh
		K = 6
		goto b
	}
	aD = et
	goto aD
aE:
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	cO = ew & -9
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	if aD != 0 {
		e = aD
		f = q
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cO | 2
	*(*int32)(unsafe.Add(a, uint32(p+32))) = ex
	e = 0
	f = q
	goto a
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(p+24)))
	bk = ez
	goto aH
aI:
	m.StepsLeft = c - 1
	eB = Fn7094(m, bk, y, Y)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		z = bk
		A = y
		B = Y
		C = bj
		D = cP
		E = q
		F = bd
		G = be
		H = bf
		I = bg
		J = bh
		K = 7
		goto b
	}
	cQ = eB
	goto aJ
aK:
	m.G0 = f + 16
	m.StepsLeft = c
	return e
}
func Fn7207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, by, bz, bA, bB, bC, y, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, V, l, e, f, aC, W, aD, X, aE, Y, Z, aa int32
	var ab, bQ, bR, bS, bT, bU, bV, bW, g, bX, ac, F, ad, aF, P, ae int32
	var A, G, bY, aG, aH, bZ, b0, b1, b2, b3, af, b4, b5, b6, ag, H int32
	var aI, b7, b8, b9, ca, cb, cc, cd, aJ, ce, cf, ah, ai, cg, aK, ch int32
	var ci, aL, cj, ck, cl, cm, cn, co, cp, aj, cq, cr, cs, aM, ct, aN int32
	var cu, aO, aP, cv, aQ, aR, aS, c, I, D, aT, aU, aV, aW, aX, cw int32
	var aY, aZ, a0, a1, a2, Q, J, K, L, d, cx, a3, cy, cz, R, a4 int32
	var a5, a6, cA, ak, cB, a7, E, a8, a9, ba, bb, bc, cC, bd, be, bf int32
	var bg, bh, N, h, i, j, k, cD, cE, cF, al, bi, cG, am, n, S int32
	var cH, bj, cI, cJ, cK, cL, cM, an, cN, cO, cP, ao, O, bk, cQ, cR int32
	var cS, cT, cU, cV, cW, bl, cX, cY, ap, aq, cZ, bm, c0, c1, bn, c2 int32
	var c3, c4, c5, c6, c7, c8, ar, c9, da, db, bo, dc, C, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, x, dq, bp, dr, ds, dt int32
	var du, dv, as, dw, dx, dy, at, T, bq, dz, dA, dB, dC, dD, dE, dF int32
	var br, dG, dH, au, av, dI, bs, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var aw, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bt, d3, d4, d5 int32
	var d6, d7, d8, d9, bu, ea, eb, ec, ed, ee, ax, ef, eg, eh, ay, U int32
	var bv, ei, ej, ek, el, em, en, eo, bw, ep, eq, az, aA, er, bx, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, aB, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, o, p, q, r, s, t, u, v, w, eO int32
	var eP, eQ, eR, eS, eT, z, eU, eV, eW int32
	_, _ = dJ, es
	B = 0
	by = m.G1
	if by == 2 {
		goto g
	}
	V = l0
	l = l1
	e = l2
	f = l3
	aC = B
	W = B
	aD = B
	X = B
	aE = B
	Y = B
	Z = B
	aa = B
	ab = B
h:
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	g = B
j:
	bX = m.G1
	if bX == 0 {
		goto k
	}
	P = V
	ae = aC
	A = aD
	G = aE
l:
	bY = m.G1
	aG = 0
	if base.B2i32(bY == aG)|base.B2i32(g == aG) != 0 {
		goto m
	}
	aN = P
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	aR = aN
	aS = ae
	c = W
	I = Y
p:
	D = aR
	aT = aS
	aU = X
	aV = Z
	aW = aa
	aX = ab
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto r
	}
	Q = aT
	J = aU
	K = aV
	L = aW
	d = aX
s:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	a5 = D
	a6 = Q
w:
	cA = m.G1
	if cA != 0 {
		goto x
	}
	ak = base.B2i32(l == 0)
y:
	cB = m.G1
	if cB == 0 {
		goto z
	}
	a7 = ak
A:
	E = a7
	a8 = a6
	a9 = J
	ba = I
	bb = K
	bc = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto C
	}
	N = a8
	h = a9
	i = ba
	j = bb
	k = bc
D:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	cF = m.G1
	if cF == 0 {
		goto G
	}
	bi = E
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	n = bi
	S = N
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	C = S
L:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 6) != 0 {
		goto Q
	}
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 8) != 0 {
		goto U
	}
V:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 9) != 0 {
		goto W
	}
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	x = C
Z:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 10) != 0 {
		goto aa
	}
ab:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 11) != 0 {
		goto ac
	}
ad:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 12) != 0 {
		goto ae
	}
af:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 13) != 0 {
		goto ag
	}
ah:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 14) != 0 {
		goto ai
	}
aj:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 15) != 0 {
		goto ak
	}
al:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 16) != 0 {
		goto am
	}
an:
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
ap:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 17) != 0 {
		goto aq
	}
ar:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 18) != 0 {
		goto as
	}
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 19) != 0 {
		goto au
	}
av:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 20) != 0 {
		goto aw
	}
ax:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 21) != 0 {
		goto ay
	}
b:
	eN = m.G1
	if eN == 0 {
		goto az
	}
aA:
	m.StepsLeft = b
	return
g:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 52
	bC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = bD
	l = bP
	e = bE
	f = bF
	aC = bG
	W = bH
	aD = bI
	X = bJ
	aE = bK
	Y = bL
	Z = bM
	aa = bN
	ab = bO
	goto h
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = w
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = v
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 52
	m.StepsLeft = b
	return
i:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto j
k:
	ac = m.G0
	F = ac + -64
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = V
	if e != 0 {
		goto aB
	}
	ad = 18079093
aC:
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = ad
	if e != 0 {
		goto aD
	}
	aF = 18079093
aE:
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = aF
	P = ac + -16
	ae = ac
	A = F
	G = ad
	goto l
aB:
	ad = 18079088
	goto aC
aD:
	aF = 18079593
	goto aE
m:
	aH = 0
	bZ = m.G1
	if bZ == 2 {
		goto aF
	}
	ag = 17005673
	H = P
	aI = aH
aG:
	b7 = m.G1
	if b7 == 2 {
		goto aH
	}
	aJ = aH
aI:
	ce = m.G1
	if ce == 0 {
		goto aJ
	}
	ai = aI
aK:
	cg = m.G1
	aK = 0
	if base.B2i32(cg == aK)|base.B2i32(aJ == aK) != 0 {
		goto aL
	}
	aL = H
aM:
	cj = m.G1
	if cj == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ct = m.G1
	if ct == 1 {
		o = P
		p = ae
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = 0
		goto a
	}
	aN = aM
	goto n
aF:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = b4
	H = b5
	aI = b6
	goto aG
aO:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aM = 0
	goto c
aH:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aJ = cd
	goto aI
aJ:
	cf = m.G0
	ah = cf - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = H
	ai = ah
	goto aK
aL:
	m.StepsLeft = b - 1
	ch = Fn9670(m, 18692992, ag, H)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto aO
	}
	aL = ch
	goto aM
aN:
	m.G0 = ai + 16
	aM = aL
	goto c
o:
	if l != 0 {
		goto aP
	}
	aO = 168
aQ:
	aP = 16
	cv = base.B2i32(80 < f)
	if 80 < f {
		goto aR
	}
	aQ = aP
aS:
	aR = 0
	aS = cv
	c = aQ
	I = aO
	goto p
aP:
	aO = 160
	goto aQ
aR:
	aQ = int32(uint32(f-79)>>1) + aP
	goto aS
r:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[110]))))
	a0 = 1
	a1 = aY + aZ
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[111]))))
	Q = a1
	J = a1 + a2
	K = aY
	L = aZ - a0
	d = a2 - a0
	goto s
t:
	m.StepsLeft = b - 1
	Fn7193(m, K, L, Q, d, J, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cy = m.G1
	if cy == a3 {
		o = D
		p = Q
		q = c
		r = J
		s = I
		t = K
		u = L
		v = d
		w = a3
		goto a
	}
	goto u
v:
	R = D + 8
	a4 = base.B2i32(I != R)
	if I != R {
		D = R
		aT = a4
		aU = J
		aV = K
		aW = L
		aX = d
		goto q
	}
	a5 = R
	a6 = a4
	goto w
x:
	ak = a5
	goto y
z:
	if ak != 0 {
		goto b
	}
	a7 = -104
	goto A
C:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(E)+uint32(_consts[113]))))
	bf = 1
	bg = bd + be
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(E)+uint32(_consts[114]))))
	N = bg
	h = bg + bh
	i = be - bf
	j = bd
	k = bh - bf
	goto D
E:
	m.StepsLeft = b - 1
	Fn7193(m, j, i, N, k, h, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		o = E
		p = N
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 2
		goto a
	}
	goto F
G:
	al = E + 8
	if al != 0 {
		E = al
		a8 = N
		a9 = h
		ba = i
		bb = j
		bc = k
		goto B
	}
	bi = al
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = G
	if e != 0 {
		goto aT
	}
	am = 18079093
aU:
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = am
	n = am
	S = A + 32
	goto J
aT:
	am = 18079592
	goto aU
K:
	bj = 0
	cI = m.G1
	if cI == 2 {
		goto aV
	}
	ao = 16998775
	O = S
	bk = bj
aW:
	cQ = m.G1
	if cQ == 2 {
		goto aX
	}
	bl = bj
aY:
	cX = m.G1
	if cX == 0 {
		goto aZ
	}
	aq = bk
a0:
	cZ = m.G1
	bm = 0
	if base.B2i32(cZ == bm)|base.B2i32(bl == bm) != 0 {
		goto a1
	}
	bn = O
a2:
	c2 = m.G1
	if c2 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dc = m.G1
	if dc == 1 {
		o = n
		p = S
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 3
		goto a
	}
	C = bo
	goto L
aV:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = cN
	O = cO
	bk = cP
	goto aW
a4:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	bo = 0
	goto d
aX:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bl = cW
	goto aY
aZ:
	cY = m.G0
	ap = cY - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = O
	aq = ap
	goto a0
a1:
	m.StepsLeft = b - 1
	c0 = Fn9670(m, 18692992, ao, O)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a4
	}
	bn = c0
	goto a2
a3:
	m.G0 = aq + 16
	bo = bn
	goto d
M:
	m.StepsLeft = b - 1
	Fn7193(m, 16953118, 5, 16953124, 0, 16953125, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 4
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn7193(m, 16953393, 7, 16953401, 0, 16953402, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 5
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7193(m, 16957164, 9, 16957174, 0, 16957175, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 6
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn7193(m, 16956598, 9, 16956608, 0, 16956609, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 7
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn7193(m, 16956680, 15, 16956696, 0, 16956697, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 8
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn7193(m, 16956525, 8, 16956534, 0, 16956535, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 9
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	x = A + 16
	goto Z
aa:
	bp = 0
	dr = m.G1
	if dr == 2 {
		goto a5
	}
	at = 16998791
	T = x
	bq = bp
a6:
	dz = m.G1
	if dz == 2 {
		goto a7
	}
	br = bp
a8:
	dG = m.G1
	if dG == 0 {
		goto a9
	}
	av = bq
ba:
	dI = m.G1
	bs = 0
	if base.B2i32(dI == bs)|base.B2i32(br == bs) != 0 {
		goto bb
	}
bc:
	dL = m.G1
	if dL == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dV = m.G1
	if dV == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 10
		goto a
	}
	goto ab
a5:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	dx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = dw
	T = dx
	bq = dy
	goto a6
be:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto e
a7:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	br = dF
	goto a8
a9:
	dH = m.G0
	au = dH - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = T
	av = au
	goto ba
bb:
	m.StepsLeft = b - 1
	dJ = Fn9670(m, 18692992, at, T)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto be
	}
	goto bc
bd:
	m.G0 = av + 16
	goto e
ac:
	m.StepsLeft = b - 1
	Fn7193(m, 16956975, 4, 16956980, 0, 16956981, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 11
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn7193(m, 16956802, 15, 16956818, 0, 16956819, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 12
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn7193(m, 16956927, 12, 16956940, 0, 16956941, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 13
		goto a
	}
	goto ah
ai:
	bt = 14
	m.StepsLeft = b - 1
	Fn7193(m, 16956750, bt, 16956765, 0, 16956766, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = bt
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn7193(m, 16957031, 7, 16957039, 0, 16957040, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 15
		goto a
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn7193(m, 16956856, 21, 16956878, 0, 16956879, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 16
		goto a
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	goto ap
aq:
	bu = 0
	ea = m.G1
	if ea == 2 {
		goto bf
	}
	ay = 16998806
	U = A
	bv = bu
bg:
	ei = m.G1
	if ei == 2 {
		goto bh
	}
	bw = bu
bi:
	ep = m.G1
	if ep == 0 {
		goto bj
	}
	aA = bv
bk:
	er = m.G1
	bx = 0
	if base.B2i32(er == bx)|base.B2i32(bw == bx) != 0 {
		goto bl
	}
bm:
	eu = m.G1
	if eu == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eE = m.G1
	if eE == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 17
		goto a
	}
	goto ar
bf:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	eg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = ef
	U = eg
	bv = eh
	goto bg
bo:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	goto f
bh:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bw = eo
	goto bi
bj:
	eq = m.G0
	az = eq - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = U
	aA = az
	goto bk
bl:
	m.StepsLeft = b - 1
	es = Fn9670(m, 18692992, ay, U)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bo
	}
	goto bm
bn:
	m.G0 = aA + 16
	goto f
as:
	m.StepsLeft = b - 1
	Fn7193(m, 16952963, 10, 16952974, 0, 16952975, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 18
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn7193(m, 16952926, 12, 16952939, 0, 16952940, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 19
		goto a
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn7193(m, 16952893, 11, 16952905, 0, 16952906, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 20
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn7193(m, 16779740, 19, 16779760, 0, 16779761, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 21
		goto a
	}
	goto b
az:
	m.G0 = A - -64
	goto aA
}
func Fn7407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var bb, bc, Y, bd, Z, t, aa, ab, G, ac, ad, be, ae, af, H, ag int32
	var ah, ai, aj, bf, b, c, d, g, I, i, J, K, u, L, ak, al int32
	var am, an, ao, ap, aq, ar, bg, as, v, at, au, av, aw, ax, ay, az int32
	var aA, bh, N, O, w, P, aB, aC, aD, aE, aF, aG, bi, aH, aI, aJ int32
	var x, aK, aL, aM, aN, aO, bj, aP, aQ, aR, j, y, z, A, k, B int32
	var C, l, D, n, Q, bk, bl, bm, aS, aT, R, o, S, aU, aV, bn int32
	var bo, aW, aX, T, p, U, aY, aZ, bp, bq, a0, V, E, F, a1, br int32
	var bs, a2, a3, W, q, a4, a5, bt, bu, a6, a7, X, r, a8, a9, ba int32
	var h, s, e int32
	_, _, _, _, _, _ = bc, bm, bo, bq, bs, bu
	if l0 == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) < uint32(ab) {
		goto j
	}
	if uint32(l1) <= uint32(ab) {
		e = l0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[102]))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ag != 0 {
		goto k
	}
	ah = 0
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ai != 0 {
		goto m
	}
	aj = 0
n:
	m.StepsLeft = f - 1
	bf = Fn7407(m, aj, l1, l2)
	a = m.M
	f = m.StepsLeft
	b = H
	c = ah
	d = bf
o:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I&67108864 == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(br-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bs = 18724736
	a2 = *(*int32)(unsafe.Add(a, _consts[115]))
	a3 = 1
	*(*int32)(unsafe.Add(a, _consts[115])) = a2 + a3
	W = 4
	q = b + a2<<(uint(W)%32)
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q+W))) = I
	a4 = *(*int32)(unsafe.Add(a, _consts[102]))
	if c != 0 {
		goto q
	}
	a5 = 0
r:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = a5
	if d == 0 {
		ba = q
		goto h
	}
	h = q
	s = (d-a4)>>4 + 1
d:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = s
	e = h
a:
	m.StepsLeft = f
	return e
i:
	bb = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(bb-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bc = 18724736
	Y = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = Y + 1
	bd = *(*int32)(unsafe.Add(a, _consts[102]))
	Z = 4
	t = bd + Y<<(uint(Z)%32)
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aa
	*(*int32)(unsafe.Add(a, uint32(t+Z))) = l2 | 67108864
	h = t
	s = aa
	goto d
j:
	G = *(*int32)(unsafe.Add(a, _consts[102]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ac != 0 {
		goto s
	}
	ad = 0
t:
	m.StepsLeft = f - 1
	be = Fn7407(m, ad, l1, l2)
	a = m.M
	f = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae != 0 {
		goto u
	}
	af = 0
v:
	b = G
	c = be
	d = af
	goto o
s:
	ad = G + ac<<4 - 16
	goto t
u:
	af = G + ae<<4 - 16
	goto v
k:
	ah = H + ag<<4 - 16
	goto l
m:
	aj = H + ai<<4 - 16
	goto n
h:
	h = ba
	s = 0
	goto d
b:
	bt = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(bt-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bu = 18724736
	a6 = *(*int32)(unsafe.Add(a, _consts[115]))
	a7 = 1
	*(*int32)(unsafe.Add(a, _consts[115])) = a6 + a7
	X = 4
	r = b + a6<<(uint(X)%32)
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r+X))) = i
	a8 = *(*int32)(unsafe.Add(a, _consts[102]))
	if c != 0 {
		goto w
	}
	a9 = 0
x:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = a9
	if d == 0 {
		ba = r
		goto h
	}
	h = r
	s = (d-a8)>>4 + 1
	goto d
p:
	i = I & -67108865
	if c == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if J&67108864 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = b + K<<4
	L = u - 16
	if K == 0 {
		goto e
	}
	if L == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u-12)))
	if ak&67108864 == 0 {
		goto e
	}
	al = 4
	am = *(*int32)(unsafe.Add(a, uint32(u-al)))
	if am != 0 {
		goto y
	}
	an = 0
z:
	ao = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if ao != 0 {
		goto A
	}
	ap = 0
B:
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aq != 0 {
		goto C
	}
	ar = 0
D:
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	j = d
	y = i
	z = bg
	A = c
	k = an
	B = g
	C = J
	l = ap
	D = ak & -67108865
	n = ar
f:
	Q = 0
	bk = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(bk-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	bm = 18724736
	aS = *(*int32)(unsafe.Add(a, _consts[115]))
	aT = 1
	*(*int32)(unsafe.Add(a, _consts[115])) = aS + aT
	R = 4
	o = b + aS<<(uint(R)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o+R))) = D
	S = *(*int32)(unsafe.Add(a, _consts[102]))
	if k != 0 {
		goto E
	}
	aU = 0
F:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = aU
	if l != 0 {
		goto G
	}
	aV = 0
H:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aV
	bn = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(bn-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bo = 18724736
	aW = *(*int32)(unsafe.Add(a, _consts[115]))
	aX = 1
	*(*int32)(unsafe.Add(a, _consts[115])) = aW + aX
	T = 4
	p = S + aW<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p+T))) = y
	U = *(*int32)(unsafe.Add(a, _consts[102]))
	if j != 0 {
		goto I
	}
	aY = 0
J:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aY
	if n != 0 {
		goto K
	}
	aZ = 0
L:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aZ
	bp = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(bp-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bq = 18724736
	a0 = *(*int32)(unsafe.Add(a, _consts[115]))
	V = 1
	*(*int32)(unsafe.Add(a, _consts[115])) = a0 + V
	E = 4
	F = U + a0<<(uint(E)%32)
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	*(*int32)(unsafe.Add(a, uint32(F+E))) = C
	a1 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = (o-a1)>>(uint(E)%32) + V
	h = F
	s = (p-a1)>>(uint(E)%32) + V
	goto d
c:
	if d == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if N&67108864 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	w = b + O<<4
	P = w - 16
	if O == 0 {
		goto g
	}
	if P == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if aB&67108864 == 0 {
		goto g
	}
	aC = 4
	aD = *(*int32)(unsafe.Add(a, uint32(w-aC)))
	if aD != 0 {
		goto M
	}
	aE = 0
N:
	aF = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if aF != 0 {
		goto O
	}
	aG = 0
P:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aH != 0 {
		goto Q
	}
	aI = 0
R:
	j = aI
	y = N & -67108865
	z = g
	A = P
	k = aG
	B = bi
	C = aB
	l = c
	D = i
	n = aE
	goto f
e:
	as = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if as == 0 {
		goto c
	}
	v = b + as<<4
	at = v - 16
	if at == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v-12)))
	if au&67108864 == 0 {
		goto c
	}
	if K != 0 {
		goto S
	}
	av = 0
T:
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(v-aw)))
	if ax != 0 {
		goto U
	}
	ay = 0
V:
	az = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if az != 0 {
		goto W
	}
	aA = 0
X:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	j = d
	y = i
	z = bh
	A = at
	k = aA
	B = g
	C = au
	l = av
	D = J & -67108865
	n = ay
	goto f
y:
	an = b + am<<(uint(al)%32) - 16
	goto z
A:
	ap = b + ao<<4 - 16
	goto B
C:
	ar = b + aq<<4 - 16
	goto D
S:
	av = L
	goto T
U:
	ay = b + ax<<(uint(aw)%32) - 16
	goto V
W:
	aA = b + az<<4 - 16
	goto X
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aJ == 0 {
		goto b
	}
	x = b + aJ<<4
	aK = x - 16
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x-12)))
	if aL&67108864 == 0 {
		goto b
	}
	if O != 0 {
		goto Y
	}
	aM = 0
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if aN != 0 {
		goto aa
	}
	aO = 0
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	aP = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(x-aP)))
	if aQ != 0 {
		goto ac
	}
	aR = 0
ad:
	j = aR
	y = aL & -67108865
	z = g
	A = d
	k = aM
	B = bj
	C = N
	l = c
	D = i
	n = aO
	goto f
M:
	aE = b + aD<<(uint(aC)%32) - 16
	goto N
O:
	aG = b + aF<<4 - 16
	goto P
Q:
	aI = b + aH<<4 - 16
	goto R
Y:
	aM = P
	goto Z
aa:
	aO = b + aN<<4 - 16
	goto ab
ac:
	aR = b + aQ<<(uint(aP)%32) - 16
	goto ad
E:
	aU = (k-S)>>(uint(R)%32) + aT
	goto F
G:
	aV = (l-S)>>4 + 1
	goto H
I:
	aY = (j-U)>>(uint(T)%32) + aX
	goto J
K:
	aZ = (n-U)>>4 + 1
	goto L
q:
	a5 = (c-a4)>>(uint(W)%32) + a3
	goto r
w:
	a9 = (c-a8)>>(uint(X)%32) + a7
	goto x
}
func Fn7778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, eU, eV, eW, eX, eY, g, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, o, ao, i, bF, cR, ap, cS, bG, aq int32
	var ar, I, as, cT, J, O, K, ff, fg, fh, fi, fj, fk, fl, p, fm int32
	var fn, aB, bH, fo, aC, j, aD, fp, V, cU, bI, fq, cV, cW, cX, cY int32
	var cZ, e, W, c0, c1, bJ, X, bK, aE, bL, fr, bM, aF, Y, fs, c2 int32
	var c3, c4, bN, bO, ft, c5, fu, fv, bP, fw, c6, ai, fx, Z, R, S int32
	var aa, fy, fz, c7, fA, c, fB, fC, fD, c8, aG, c9, bQ, bR, bS, fE int32
	var at, fF, fG, fH, fI, fJ, au, fK, fL, fM, fN, fO, r, da, db, bT int32
	var bU, fP, fQ, fR, fS, fT, fU, fV, aH, fW, dc, aI, aJ, fX, dd, fY int32
	var de, fZ, f0, T, f1, aK, bV, aL, aM, f2, df, dg, aN, aO, f3, dh int32
	var f4, f5, di, f6, dj, bW, f7, f8, dk, f9, dl, dm, bX, bY, ga, gb int32
	var gc, gd, dn, ab, ge, do, bZ, b0, b1, b2, b3, gf, gg, gh, gi, gj int32
	var gk, av, gl, gm, gn, gp, gq, gr, gs, b4, dp, dq, gt, aP, gu, dr int32
	var aQ, b5, aR, b6, H, b7, L, gv, ds, dt, P, d, du, b8, q, b9 int32
	var Q, aj, k, ac, gw, ca, gx, ak, dv, gy, dw, cb, dx, aS, cc, gz int32
	var gA, gB, f, gC, cd, aT, gD, gE, gF, aU, N, ad, gG, dy, dz, gH int32
	var dA, gI, gJ, gK, gL, gM, dB, gN, gO, aV, dC, gP, gQ, gR, gS, gT int32
	var gU, gV, dD, gW, gX, aW, gY, dE, ce, gZ, g0, al, g1, dF, g2, dG int32
	var g3, g4, g5, g6, g7, g8, dH, g9, ha, hb, dI, hc, dJ, dK, n, hd int32
	var aX, he, U, hf, cf, hg, hh, hi, hj, hk, aY, hl, hm, hn, ho, cg int32
	var aZ, dL, dM, hp, hq, hr, hs, ht, hu, hv, dN, hw, hx, ch, ci, a0 int32
	var hy, dO, hz, hA, dP, hB, hC, dQ, hD, hE, hF, hG, hH, hI, a1, hJ int32
	var hK, hL, dR, hM, a2, hN, cj, aw, hO, ck, hP, hQ, hR, hS, hT, a3 int32
	var hU, hV, hW, hX, cl, a4, dS, dT, hY, hZ, h0, h1, h2, h3, h4, dU int32
	var h5, h6, cm, cn, a5, h7, dV, h8, h9, dW, ia, ib, dX, ic, id, ie int32
	var ig, ih, ii, a6, ij, ik, il, dY, im, a7, in, dZ, d0, ae, d1, io int32
	var d2, d3, a8, a9, ip, co, iq, ir, is, it, iu, ba, iv, iw, ix, iy int32
	var cp, bb, d4, d5, iz, iA, iB, iC, iD, iE, iF, d6, iG, iH, cq, cr int32
	var bc, iI, d7, iJ, iK, d8, iL, iM, d9, iN, iO, iP, iQ, iR, iS, bd int32
	var iT, iU, iV, ea, iW, be, iX, eb, ec, am, ax, af, ag, iY, cs, ed int32
	var ee, ct, bf, bg, bh, iZ, bi, i0, i1, bj, i2, i3, i4, ef, eg, eh int32
	var i5, ei, ej, ek, el, em, bk, bl, bm, bn, bo, bp, bq, br, i6, i7 int32
	var en, bs, bt, bu, bv, ay, bw, bx, by, i8, bz, eo, ep, eq, i9, er int32
	var ja, es, et, ah, az, cu, cv, cw, cx, cy, bA, cz, cA, jb, aA, jc int32
	var jd, je, eu, ev, bB, ew, ex, jf, jg, jh, ey, bC, ji, ez, eA, jj int32
	var jk, cB, an, jl, eB, bD, jm, cC, jn, eC, eD, eE, eF, cD, cE, cF int32
	var bE, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, jo, cQ, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, jp, eT, jq, jr, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, js, jt, ju int32
	var jv, jw, jx, h, jy, jz, jA int32
	l = 0
	eU = m.G1
	if eU == 2 {
		goto r
	}
	o = l0
	ao = l1
	i = l2
	bF = l
	cR = l
	ap = l
	cS = l
	bG = l
	aq = l
	ar = l
	I = l
	as = l
	cT = l
	J = l
	O = l
	K = l
s:
	ff = m.G1
	if ff == 2 {
		goto t
	}
	p = l
u:
	fm = m.G1
	if fm == 0 {
		goto v
	}
	aC = cR
	j = cS
	aD = cT
w:
	fp = m.G1
	if fp == 0 {
		goto x
	}
	cX = bF
	cY = aC
	cZ = bG
	e = aD
y:
	W = ao
	c0 = cX
	c1 = cY
	bJ = ap
	X = cZ
	bK = aq
	aE = ar
	bL = as
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = m.G1
	if fr == 0 {
		goto A
	}
	aF = c0
	Y = c1
B:
	fs = m.G1
	if fs == 0 {
		goto C
	}
	bO = aF
D:
	ft = m.G1
	c5 = 0
	if base.B2i32(ft == c5)|base.B2i32(p == c5) != 0 {
		goto E
	}
	bP = Y
F:
	fw = m.G1
	if fw == 0 {
		goto G
	}
H:
	c6 = bO
	ai = bP
I:
	fx = m.G1
	if fx == 0 {
		goto J
	}
	Z = c6
	R = bJ
	S = bK
	aa = bL
K:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	c = aE
M:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
O:
	fD = m.G1
	if fD == 0 {
		goto P
	}
	bQ = W
	bR = ai
	bS = X
Q:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(p == 3) != 0 {
		goto R
	}
S:
	gq = m.G1
	if gq == 0 {
		goto T
	}
	aQ = o
	b5 = bQ
	aR = Z
	b6 = bR
	H = bS
	b7 = aa
	L = O
U:
	gv = m.G1
	if gv == 0 {
		goto V
	}
	ds = b6
	dt = S
	P = K
W:
	d = aQ
	du = b5
	b8 = aR
	q = ds
	b9 = R
	Q = dt
	aj = I
	k = b7
	ac = J
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw != 0 {
		goto Y
	}
	ca = base.B2i32(L == 0)
Z:
	gx = m.G1
	if gx == 0 {
		goto aa
	}
	aS = ca
	cc = b8
ab:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(p == 4) != 0 {
		goto ac
	}
	f = aS
ad:
	gC = m.G1
	if gC == 0 {
		goto ae
	}
	cd = cc
	aT = b9
af:
	gD = m.G1
	if gD == 0 {
		goto ag
	}
	aU = cd
	N = aT
	ad = aj
ah:
	gG = m.G1
	if gG|aU == 0 {
		goto ai
	}
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(p == 5) != 0 {
		goto aj
	}
	dJ = ac
ak:
	dK = aU
	n = dJ
al:
	hd = m.G1
	if hd != 0 {
		goto am
	}
	aX = base.B2i32(ad == 0)
an:
	he = m.G1
	if he == 0 {
		goto ao
	}
	U = aX
ap:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(p == 6) != 0 {
		goto aq
	}
	a2 = ad
ar:
	hN = m.G1
	if hN == 0 {
		goto as
	}
	aw = a2
at:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(p == 7) != 0 {
		goto au
	}
	a7 = N
av:
	in = m.G1
	if in == 0 {
		goto aw
	}
	d0 = U
	ae = a7
	d1 = aw
ax:
	io = m.G1
	if io == 0 {
		goto ay
	}
	a8 = d0
	a9 = d1
az:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(p == 8) != 0 {
		goto aA
	}
	be = ae
aB:
	iX = m.G1
	if iX == 0 {
		goto aC
	}
	ec = be
aD:
	am = a8
	ax = ec
	af = a9
	ag = n
c:
	iY = m.G1
	if iY == 0 {
		goto aE
	}
	ct = am
	bf = ax
	bg = af
	bh = ag
g:
	iZ = m.G1
	if iZ != 0 {
		goto aF
	}
	bi = base.B2i32(d == q)
aG:
	i0 = m.G1
	if i0 == 0 {
		goto aH
	}
	bj = bi
aI:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(p == 9) != 0 {
		goto aJ
	}
	ef = f
aK:
	eg = ef
	eh = bj
aL:
	i5 = m.G1
	if i5 == 0 {
		goto aM
	}
	ek = d
	el = eg
	em = k
aN:
	bk = ek
	bl = el
	bm = eh
	bn = bf
	bo = Q
	bp = bg
	bq = em
	br = bh
d:
	i6 = m.G1
	if i6 == 0 {
		goto aO
	}
	en = bl
aP:
	bs = bk
	bt = en
	bu = bm
	bv = bn
	ay = bo
	bw = bp
	bx = bq
	by = br
h:
	i8 = m.G1
	if i8 == 0 {
		goto aQ
	}
	ep = bt
	eq = q
aR:
	i9 = m.G1
	if i9 == 0 {
		goto aS
	}
	es = ep
	et = eq
aT:
	ah = bs
	az = es
	cu = bu
	cv = et
	cw = bv
	cx = ay
	cy = bw
	bA = bx
	cz = by
	cA = P
aU:
	jb = m.G1
	if jb != 0 {
		goto aV
	}
	aA = base.B2i32(12582911 < uint32(az&532676608))
aW:
	jc = m.G1
	jd = m.G1
	if jd != 0 {
		goto aX
	}
	if aA == 0 {
		goto aY
	}
	eu = 127
	ev = int32(uint32(az)>>22) & eu
	bB = ev
	ew = base.B2i32(ev != eu)
aZ:
	if ew != 0 {
		goto a0
	}
	ex = 1
a1:
	if ex != 0 {
		goto a2
	}
	bC = bB
a3:
	ji = m.G1
	if ji == 0 {
		goto a4
	}
	eB = bC
a5:
	bD = eB
e:
	jm = m.G1
	if jm == 0 {
		goto a6
	}
	eE = ah
	eF = bD
a7:
	cD = eE
	cE = eF
	cF = cu
	bE = cv
	cG = cw
	cH = aA
	cI = cx
	cJ = c
	cK = cy
	cL = bA
	cM = e
	cN = cz
	cO = L
	cP = cA
i:
	jo = m.G1
	if jo == 0 {
		goto a8
	}
	cQ = cD
	eG = cE
	eH = cF
	eI = bE
	eJ = cG
	eK = cH
	eL = cI
	eM = cJ
	eN = cK
	eO = cL
	eP = cM
	eQ = cN
	eR = cO
	eS = cP
a9:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(p == 11) != 0 {
		goto ba
	}
bb:
	jr = m.G1
	if jr == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + -64
	eY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+48))
	fb = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+56))
	fd = *(*int32)(unsafe.Add(a, uint32(g)+60))
	fe = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = eZ
	ao = fe
	i = e0
	bF = e1
	cR = e2
	ap = e4
	cS = e3
	bG = e5
	aq = e6
	ar = e8
	I = e9
	as = e7
	cT = fa
	J = fb
	O = fc
	K = fd
	goto s
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = G
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = F
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - -64
	m.StepsLeft = b
	return 0
t:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	p = fl
	goto u
v:
	fn = m.G0
	aB = fn - 288
	m.G0 = aB
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bH
	fo = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aC = 2
	j = aB
	aD = base.B2i32(fo == bH)
	goto w
x:
	if aD != 0 {
		cD = o
		cE = ao
		cF = bF
		bE = aC
		cG = ap
		cH = bG
		cI = aq
		cJ = ar
		cK = I
		cL = as
		cM = aD
		cN = J
		cO = O
		cP = K
		goto i
	}
	V = i + 16
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bI = base.B2i32(cU&32 == 0)
	if cU&32 == 0 {
		goto bd
	}
	fq = *(*int32)(unsafe.Add(a, uint32(V)))
	cV = fq
be:
	if cV == 0 {
		cD = o
		cE = ao
		cF = bI
		bE = aC
		cG = ap
		cH = V
		cI = aq
		cJ = ar
		cK = I
		cL = as
		cM = V
		cN = J
		cO = O
		cP = K
		goto i
	}
	cW = base.B2i32(o <= 0)
	if o <= 0 {
		cQ = o
		eG = ao
		eH = bI
		eI = cW
		eJ = ap
		eK = V
		eL = aq
		eM = ar
		eN = I
		eO = as
		eP = V
		eQ = J
		eR = O
		eS = K
		goto a9
	}
	cX = bI
	cY = cW
	cZ = 0
	e = V
	goto y
bd:
	cV = V
	goto be
A:
	bM = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bM
	aF = base.B2i32(bM == 0)
	Y = bM
	goto B
C:
	if aF != 0 {
		bN = aF
		goto j
	}
	c2 = Y & 3
	if c2 != 0 {
		bN = c2
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c4 = base.B2i32(c3&31 == 5)
	if c3&31 == 5 {
		c6 = c4
		ai = Y
		goto I
	}
	bN = c4
j:
	bO = bN
	goto D
E:
	m.StepsLeft = b - 1
	fu = Fn6087(m, Y, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		s = o
		t = W
		u = bO
		v = Y
		w = bJ
		x = X
		y = bK
		z = aE
		A = I
		B = bL
		C = e
		D = J
		E = O
		F = K
		G = 0
		goto a
	}
	bP = fu
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bP
	goto H
J:
	Z = j + 16
	R = j + 8
	S = base.B2i32(X == 0)
	aa = j + 12
	goto K
L:
	m.StepsLeft = b - 1
	fz = Fn3595(m, i, ai)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	fA = m.G1
	if fA == c7 {
		s = o
		t = W
		u = Z
		v = ai
		w = R
		x = X
		y = S
		z = aE
		A = I
		B = aa
		C = e
		D = J
		E = O
		F = K
		G = c7
		goto a
	}
	c = fz
	goto M
N:
	m.StepsLeft = b - 1
	Fn7837(m, ai, Z, S, aa, R, c)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		s = o
		t = W
		u = Z
		v = ai
		w = R
		x = X
		y = S
		z = c
		A = I
		B = aa
		C = e
		D = J
		E = O
		F = K
		G = 2
		goto a
	}
	goto O
P:
	c8 = W + 4
	aG = X + 1
	c9 = base.B2i32(aG != o)
	if aG != o {
		W = c8
		c0 = Z
		c1 = c9
		bJ = R
		X = aG
		bK = S
		aE = c
		bL = aa
		goto z
	}
	bQ = c8
	bR = c9
	bS = aG
	goto Q
R:
	at = 0
	fF = m.G1
	if fF == 2 {
		goto bf
	}
	r = i
	da = at
	db = at
	bT = at
	bU = at
bg:
	fP = m.G1
	if fP == 2 {
		goto bh
	}
	aH = at
bi:
	fW = m.G1
	if fW == 0 {
		goto bj
	}
	aI = da
	aJ = db
bk:
	fX = m.G1
	if aJ != 0 {
		goto bl
	}
	dd = 1
bm:
	if dd == 0 {
		ab = aI
		goto b
	}
	fY = m.G1
	de = 0
	if base.B2i32(fY == de)|base.B2i32(aH == de) != 0 {
		goto bn
	}
bo:
	f0 = m.G1
	if f0 == 0 {
		goto bp
	}
	aK = aI
	bV = aJ
	aL = bT
	aM = bU
bq:
	f2 = m.G1
	if f2 == 0 {
		goto br
	}
	aN = aK
	aO = bV
bs:
	f3 = m.G1
	if aO != 0 {
		goto bt
	}
	dh = 1
bu:
	if dh != 0 {
		goto bv
	}
	bW = aN
bw:
	f7 = m.G1
	if f7 == 0 {
		goto bx
	}
	dl = bW
	dm = aO
by:
	bX = dl
	bY = dm
bz:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aH == 2) != 0 {
		goto bA
	}
bB:
	gc = m.G1
	if gc == 0 {
		goto bC
	}
	dn = bX
bD:
	ab = dn
b:
	ge = m.G1
	do = 3145728
	if base.B2i32(ge == 0)&base.B2i32(ab&do == do) != 0 {
		goto bE
	}
k:
	gp = m.G1
	if gp == 1 {
		s = o
		t = bQ
		u = Z
		v = bR
		w = R
		x = bS
		y = S
		z = c
		A = I
		B = aa
		C = e
		D = J
		E = O
		F = K
		G = 3
		goto a
	}
	goto S
bf:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 20
	fJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(au)))
	fL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(au)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r = fK
	da = fO
	db = fL
	bT = fN
	bU = fM
	goto bg
f:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = b3
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(av))) = r
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = b1
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 20
	goto k
bh:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aH = fV
	goto bi
bj:
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	aI = dc
	aJ = base.B2i32(dc&1074288640 == 0)
	goto bk
bl:
	dd = fX
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn7524(m, r)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		bZ = aI
		b0 = aJ
		b1 = bT
		b2 = bU
		b3 = 0
		goto f
	}
	goto bo
bp:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if T&8192 == 0 {
		ab = T
		goto b
	}
	if r == 0 {
		ab = T
		goto b
	}
	if r&3 != 0 {
		ab = T
		goto b
	}
	if T&1073745920 == 0 {
		ab = T
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	aK = T
	bV = 1
	aL = base.B2i32(uint32(T&532676608) < 12582912)
	aM = f1
	goto bq
br:
	if aL != 0 {
		bX = aK
		bY = bV
		goto bz
	}
	df = 127
	dg = int32(uint32(aK)>>22) & df
	aN = dg
	aO = base.B2i32(dg != df)
	goto bs
bt:
	dh = f3
	goto bu
bv:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(aH == 1) != 0 {
		goto bF
	}
	dj = aN
bG:
	bW = dj
	goto bw
bF:
	m.StepsLeft = b - 1
	f5 = Fn3561(m, r)
	a = m.M
	b = m.StepsLeft
	di = 1
	f6 = m.G1
	if f6 == di {
		bZ = aN
		b0 = aO
		b1 = aL
		b2 = aM
		b3 = di
		goto f
	}
	dj = f5
	goto bG
bx:
	m.StepsLeft = b - 1
	f8 = Fn3568(m, bW)
	a = m.M
	b = m.StepsLeft
	dk = f8 + 12
	f9 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = dk
	dm = f9
	goto by
bA:
	m.StepsLeft = b - 1
	Fn7514(m, r, aM, 0, bY)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		bZ = bX
		b0 = bY
		b1 = aL
		b2 = aM
		b3 = 2
		goto f
	}
	goto bB
bC:
	gd = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = gd
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(r))) = ab & -3145729
	goto k
T:
	gr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if gr == 1 {
		goto bH
	}
	b4 = 0
bI:
	if b4 != 0 {
		goto bJ
	}
	dp = 2097152
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if dq&8192 != 0 {
		goto bL
	}
	aP = e
bM:
	gu = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dr = gu + aP
	aQ = aP
	b5 = dq
	aR = base.B2i32(uint32(dr) <= uint32(aP))
	b6 = 2
	H = dr
	b7 = dp
	L = b4
	goto U
bH:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	b4 = base.B2i32(gs&1 == 0)
	goto bI
bJ:
	dp = 1048576
	goto bK
bL:
	gt = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = gt
	goto bM
V:
	if aR != 0 {
		ah = aQ
		az = b5
		cu = aR
		cv = b6
		cw = R
		cx = S
		cy = I
		bA = b7
		cz = J
		cA = K
		goto aU
	}
	ds = aQ
	dt = 0
	P = c + 28
	goto W
Y:
	ca = du
	goto Z
aa:
	if ca != 0 {
		dx = b8
		goto l
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if ak < 0 {
		dx = ak
		goto l
	}
	dv = 1
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+ak))))
	dw = 0
	cb = base.B2i32(gy == dw)
	if cb == dw {
		goto bN
	}
	if d != q {
		goto bO
	}
bP:
	bs = d + 1
	bt = dv
	bu = ak
	bv = cb
	ay = Q
	bw = aj
	bx = k
	by = ac
	goto h
l:
	aS = j + 4
	cc = dx
	goto ab
bN:
	bs = d
	bt = dv
	bu = ak
	bv = cb
	ay = 1
	bw = aj
	bx = k
	by = ac
	goto h
bO:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	goto bP
ac:
	m.StepsLeft = b - 1
	gA = Fn3604(m, q, H, aS, c)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		s = d
		t = aS
		u = cc
		v = q
		w = b9
		x = H
		y = Q
		z = c
		A = aj
		B = k
		C = e
		D = ac
		E = L
		F = P
		G = 4
		goto a
	}
	f = gA
	goto ad
ae:
	cd = f
	aT = base.B2i32(uint32(f) < 256)
	goto af
ag:
	if aT != 0 {
		am = cd
		ax = aT
		af = aj
		ag = ac
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = base.B2i32(1073741823 < uint32(f))
	N = gF
	ad = gE
	goto ah
ai:
	dy = 1
	dz = f << (uint(dy) % 32)
	dK = dz
	n = dz | dy
	goto al
aj:
	dA = 0
	gI = m.G1
	if gI == 2 {
		goto bQ
	}
	aV = f
	dC = dA
bR:
	gP = m.G1
	if gP == 2 {
		goto bS
	}
	dD = dA
bT:
	gW = m.G1
	if gW == 0 {
		goto bU
	}
	aW = dC
bV:
	gY = m.G1
	dE = 0
	if base.B2i32(gY == dE)|base.B2i32(dD == dE) != 0 {
		goto bW
	}
	al = aW
bX:
	g1 = m.G1
	if g1 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hc = m.G1
	if hc == 1 {
		s = d
		t = f
		u = aU
		v = q
		w = N
		x = H
		y = Q
		z = c
		A = ad
		B = k
		C = e
		D = ac
		E = L
		F = P
		G = 5
		goto a
	}
	dJ = dI
	goto ak
bQ:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 8
	gM = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(dB)))
	gO = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	aV = gN
	dC = gO
	goto bR
bZ:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = 0
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aV
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = aW
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 8
	dI = 0
	goto m
bS:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	dD = gV
	goto bT
bU:
	gX = *(*int32)(unsafe.Add(a, _consts[18]))
	aW = gX
	goto bV
bW:
	ce = 1
	m.StepsLeft = b - 1
	gZ = Fn3245(m, aW, ce, ce)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == ce {
		goto bZ
	}
	al = gZ
	goto bX
bY:
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if dF&16384 != 0 {
		goto b0
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(al+16)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = aV
	dG = 1
b1:
	*(*int32)(unsafe.Add(a, uint32(al+12))) = dG
	dI = al
	goto m
b0:
	*(*int32)(unsafe.Add(a, uint32(al))) = dF&-16744449 | 32768
	dG = aV
	goto b1
am:
	aX = dK
	goto an
ao:
	if aX != 0 {
		d0 = aX
		ae = N
		d1 = ad
		goto ax
	}
	U = 256
	goto ap
aq:
	cf = 0
	hg = m.G1
	if hg == 2 {
		goto b2
	}
	cg = ad
	aZ = n
	dL = cf
	dM = cf
b3:
	hp = m.G1
	if hp == 2 {
		goto b4
	}
	dN = cf
b5:
	hw = m.G1
	if hw == 0 {
		goto b6
	}
	ci = dL
	a0 = dM
b7:
	hy = m.G1
	dO = 0
	if base.B2i32(hy == dO)|base.B2i32(dN == dO) != 0 {
		goto b8
	}
	dP = aZ
b9:
	hB = m.G1
	if hB == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hM = m.G1
	if hM == 1 {
		s = d
		t = f
		u = U
		v = q
		w = N
		x = H
		y = Q
		z = c
		A = ad
		B = k
		C = e
		D = n
		E = L
		F = P
		G = 6
		goto a
	}
	a2 = dR
	goto ar
b2:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 16
	hk = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(aY)))
	hm = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cg = hl
	aZ = hm
	dL = ho
	dM = hn
	goto b3
cb:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = 0
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cg
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ci
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 16
	dR = 0
	goto n
b4:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	dN = hv
	goto b5
b6:
	hx = m.G0
	ch = hx - 16
	m.G0 = ch
	ci = ch + 12
	a0 = ch
	goto b7
b8:
	m.StepsLeft = b - 1
	hz = Fn4752(m, cg, aZ, ci)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto cb
	}
	dP = hz
	goto b9
ca:
	hC = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	m.G0 = a0 + 16
	if dP != 0 {
		goto cc
	}
	dQ = 2
cd:
	dR = dQ
	goto n
cc:
	dQ = hC
	goto cd
as:
	cj = base.B2i32(a2 == 2)
	if a2 == 2 {
		am = U
		ax = N
		af = cj
		ag = n
		goto c
	}
	if N != 0 {
		aw = cj
		goto at
	}
	bk = d
	bl = f
	bm = U
	bn = N
	bo = 1
	bp = cj
	bq = k
	br = n
	goto d
au:
	ck = 0
	hP = m.G1
	if hP == 2 {
		goto ce
	}
	cl = N
	a4 = n
	dS = ck
	dT = ck
cf:
	hY = m.G1
	if hY == 2 {
		goto cg
	}
	dU = ck
ch:
	h5 = m.G1
	if h5 == 0 {
		goto ci
	}
	cn = dS
	a5 = dT
cj:
	h7 = m.G1
	dV = 0
	if base.B2i32(h7 == dV)|base.B2i32(dU == dV) != 0 {
		goto ck
	}
	dW = a4
cl:
	ia = m.G1
	if ia == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	im = m.G1
	if im == 1 {
		s = d
		t = f
		u = U
		v = q
		w = N
		x = H
		y = Q
		z = c
		A = aw
		B = k
		C = e
		D = n
		E = L
		F = P
		G = 7
		goto a
	}
	a7 = dY
	goto av
ce:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 16
	hT = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(a3)))
	hV = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cl = hU
	a4 = hV
	dS = hX
	dT = hW
	goto cf
cn:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cn
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 16
	dY = 0
	goto o
cg:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	dU = h4
	goto ch
ci:
	h6 = m.G0
	cm = h6 - 16
	m.G0 = cm
	cn = cm + 12
	a5 = cm
	goto cj
ck:
	m.StepsLeft = b - 1
	h8 = Fn4752(m, cl, a4, cn)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		goto cn
	}
	dW = h8
	goto cl
cm:
	ib = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m.G0 = a5 + 16
	if dW != 0 {
		goto co
	}
	dX = 2
cp:
	dY = dX
	goto o
co:
	dX = ib
	goto cp
aw:
	dZ = base.B2i32(a7 != 2)
	if a7 != 2 {
		am = U
		ax = dZ
		af = aw
		ag = n
		goto c
	}
	bk = d
	bl = f
	bm = U
	bn = dZ
	bo = 1
	bp = aw
	bq = k
	br = n
	goto d
ay:
	d2 = 256
	d3 = base.B2i32(ae == 0)
	if ae == 0 {
		am = d2
		ax = ae
		af = d3
		ag = n
		goto c
	}
	a8 = d2
	a9 = d3
	goto az
aA:
	co = 0
	iq = m.G1
	if iq == 2 {
		goto cq
	}
	cp = ae
	bb = n
	d4 = co
	d5 = co
cr:
	iz = m.G1
	if iz == 2 {
		goto cs
	}
	d6 = co
ct:
	iG = m.G1
	if iG == 0 {
		goto cu
	}
	cr = d4
	bc = d5
cv:
	iI = m.G1
	d7 = 0
	if base.B2i32(iI == d7)|base.B2i32(d6 == d7) != 0 {
		goto cw
	}
	d8 = bb
cx:
	iL = m.G1
	if iL == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iW = m.G1
	if iW == 1 {
		s = d
		t = f
		u = a8
		v = q
		w = ae
		x = H
		y = Q
		z = c
		A = a9
		B = k
		C = e
		D = n
		E = L
		F = P
		G = 8
		goto a
	}
	be = ea
	goto aB
cq:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 16
	iu = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(ba)))
	iw = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	cp = iv
	bb = iw
	d4 = iy
	d5 = ix
	goto cr
cz:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cp
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cr
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 16
	ea = 0
	goto p
cs:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	d6 = iF
	goto ct
cu:
	iH = m.G0
	cq = iH - 16
	m.G0 = cq
	cr = cq + 12
	bc = cq
	goto cv
cw:
	m.StepsLeft = b - 1
	iJ = Fn4752(m, cp, bb, cr)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		goto cz
	}
	d8 = iJ
	goto cx
cy:
	iM = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	m.G0 = bc + 16
	if d8 != 0 {
		goto cA
	}
	d9 = 2
cB:
	ea = d9
	goto p
cA:
	d9 = iM
	goto cB
aC:
	eb = base.B2i32(be != 2)
	if be != 2 {
		ct = a8
		bf = eb
		bg = a9
		bh = n
		goto g
	}
	ec = eb
	goto aD
aE:
	cs = j + 16
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cs+am))))
	ee = base.B2i32(ed == 0)
	if ed == 0 {
		ct = ee
		bf = cs
		bg = af
		bh = ag
		goto g
	}
	bk = d
	bl = f
	bm = ee
	bn = cs
	bo = 1
	bp = af
	bq = k
	br = ag
	goto d
aF:
	bi = ct
	goto aG
aH:
	if bi != 0 {
		eg = f
		eh = bi
		goto aL
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(P)))
	bj = i1
	goto aI
aJ:
	m.StepsLeft = b - 1
	i3 = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		s = d
		t = f
		u = bj
		v = q
		w = bf
		x = H
		y = Q
		z = c
		A = bg
		B = k
		C = e
		D = bh
		E = L
		F = P
		G = 9
		goto a
	}
	ef = i3
	goto aK
aM:
	if k == 1048576 {
		goto cC
	}
	ei = k
cD:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = ej + d
	el = ej
	em = ei
	goto aN
cC:
	ei = 2097152
	goto cD
aO:
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	en = i7
	goto aP
aQ:
	bz = bt + q
	eo = base.B2i32(uint32(bz) < uint32(H))
	if uint32(bz) < uint32(H) {
		d = bs
		du = eo
		b8 = bu
		q = bz
		b9 = bv
		Q = ay
		aj = bw
		k = bx
		ac = by
		goto X
	}
	ep = eo
	eq = bz
	goto aR
aS:
	if ay != 0 {
		goto cE
	}
	er = 2
cF:
	ja = *(*int32)(unsafe.Add(a, uint32(i)))
	es = ja
	et = er
	goto aT
cE:
	er = i
	goto cF
aV:
	aA = H
	goto aW
aX:
	bB = az
	ew = aA
	goto aZ
aY:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(je)
	bD = az
	goto e
a0:
	ex = jc
	goto a1
a2:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(p == 10) != 0 {
		goto cG
	}
	ey = bB
cH:
	bC = ey
	goto a3
cG:
	m.StepsLeft = b - 1
	jg = Fn3561(m, i)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		s = ah
		t = bB
		u = cu
		v = cv
		w = cw
		x = aA
		y = cx
		z = c
		A = cy
		B = bA
		C = e
		D = cz
		E = L
		F = cA
		G = 10
		goto a
	}
	ey = jg
	goto cH
a4:
	ez = 0
	if bC < ez {
		cB = ez
		goto q
	}
	eA = bC & 16777215
	jj = *(*int32)(unsafe.Add(a, _consts[7]))
	if jj <= eA {
		cB = 0
		goto q
	}
	jk = *(*int32)(unsafe.Add(a, uint32(eA<<4)+uint32(_consts[8])))
	cB = jk
q:
	an = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	jl = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(jl)
	if an < 2 {
		bD = an
		goto e
	}
	if an == 0 {
		bD = an
		goto e
	}
	base.MemoryFill(m, ah, int32(0), an)
	eB = an
	goto a5
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if cC&8192 != 0 {
		goto cI
	}
	eC = e
cJ:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ah - eC
	eD = bA | cC&-3145729
	*(*int32)(unsafe.Add(a, uint32(i))) = eD
	eE = eD
	eF = cC
	goto a7
cI:
	jn = *(*int32)(unsafe.Add(a, uint32(e)))
	eC = jn
	goto cJ
a8:
	m.G0 = j + 288
	m.StepsLeft = b
	return bE
ba:
	eT = 1
	m.StepsLeft = b - 1
	Fn8594(m, cQ, eT, -1)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == eT {
		s = cQ
		t = eG
		u = eH
		v = eI
		w = eJ
		x = eK
		y = eL
		z = eM
		A = eN
		B = eO
		C = eP
		D = eQ
		E = eR
		F = eS
		G = 11
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, dR, dS, dT, dU, dV, A, dW, dX, dY, dZ, d0, d1, J, K, c int32
	var ci, u, cj, d2, d3, d4, d5, d6, d7, d8, d, d9, ea, ck, q, L int32
	var eb, ax, ec, N, ed, ay, e, ee, ef, cl, cm, O, az, eg, cn, be int32
	var eh, co, cp, aA, ei, cq, bf, ej, ek, el, em, en, P, eo, ep, eq int32
	var er, es, bg, bh, aB, cr, cs, et, eu, ev, ew, ex, ey, ez, ct, eA int32
	var eB, bi, cu, eC, eD, eE, bj, bk, eF, cv, eG, eH, cw, eI, eJ, eK int32
	var eL, eM, eN, eO, Q, eP, eQ, eR, cx, eS, y, eT, cy, eU, eV, aC int32
	var bl, eW, cz, bm, R, eX, eY, cA, eZ, S, e0, e1, e2, aD, e3, cB int32
	var aE, aF, B, e4, e5, e6, T, e7, U, e8, cC, V, e9, fa, aG, C int32
	var aH, fb, cD, fc, fd, fe, ff, fg, W, fh, fi, fj, fk, fl, aI, bn int32
	var bo, bp, bq, fm, fn, fo, fp, fq, fr, fs, ft, cE, cF, fu, fv, cG int32
	var fw, fx, fy, fz, fA, fB, fC, X, fD, fE, fF, cH, fG, r, fH, aJ int32
	var fI, cI, Y, aK, fJ, cJ, br, fK, cK, cL, aL, fL, bs, fM, fN, fO int32
	var fP, fQ, Z, fR, fS, fT, fU, fV, bt, bu, aM, cM, cN, fW, fX, fY int32
	var fZ, f0, f1, f2, cO, f3, f4, bv, cP, f5, f6, f7, bw, bx, f8, cQ int32
	var f9, ga, cR, gb, gc, gd, ge, gf, gg, gh, aa, gi, gj, gk, cS, gl int32
	var v, gm, cT, gn, gp, aN, by, gq, gr, bz, gs, gt, gu, ab, gv, gw int32
	var gx, aO, gy, cU, bA, bB, bC, gz, cV, gA, gB, gC, gD, gE, cW, gF int32
	var gG, bD, cX, gH, gI, gJ, gK, gL, gM, gN, cY, gO, gP, bE, gQ, bF int32
	var bG, gR, cZ, gS, gT, gU, gV, gW, gX, gY, gZ, c0, g0, g1, g2, g3 int32
	var g4, c1, n, bH, D, g5, c2, ac, aP, g6, c3, bI, g7, c4, c5, aQ int32
	var g8, bJ, g9, ha, hb, hc, hd, ad, he, hf, hg, hh, hi, bK, bL, aR int32
	var c6, c7, hj, hk, hl, hm, hn, ho, hp, c8, hq, hr, bM, c9, hs, ht int32
	var hu, bN, bO, hv, da, hw, hx, db, hy, hz, hA, hB, hC, hD, hE, ae int32
	var hF, hG, hH, dc, hI, w, hJ, dd, hK, hL, aS, bP, hM, de, bQ, af int32
	var hN, hO, hP, aT, hQ, hR, hS, bR, hT, aU, aV, l, bS, aW, hU, hV int32
	var hW, x, hX, df, ag, aX, hY, dg, bT, hZ, dh, di, aY, h0, bU, h1 int32
	var h2, h3, h4, h5, ah, h6, h7, h8, h9, ia, bV, bW, aZ, dj, dk, ib int32
	var ic, id, ie, ig, ih, ii, dl, ij, ik, bX, dm, il, im, in, bY, bZ int32
	var io, dn, ip, iq, do, ir, is, it, iu, iv, iw, ix, ai, iy, iz, iA int32
	var dp, iB, s, iC, dq, iD, iE, a0, b0, iF, dr, b1, E, iG, iH, iI int32
	var a1, iJ, ds, iK, iL, iM, iN, iO, b2, iP, iQ, iR, p, a2, b3, iS int32
	var iT, iU, iV, iW, iX, iY, F, iZ, dt, i0, i1, t, i2, aj, i3, b4 int32
	var ak, i4, du, i5, dv, i6, i7, i8, i9, al, ja, dw, jb, jc, a3, jd int32
	var je, jf, jg, a4, jh, ji, jj, am, an, ao, jk, jl, jm, jn, jo, jp int32
	var b5, jq, jr, js, dx, jt, a5, ju, jv, jw, b6, jx, b7, a6, o, a7 int32
	var G, jy, dy, ap, a8, jz, dz, b8, jA, dA, dB, a9, jB, b9, jC, jD int32
	var jE, jF, jG, aq, jH, jI, jJ, jK, jL, ca, cb, ba, dC, dD, jM, jN int32
	var jO, jP, jQ, jR, jS, dE, jT, jU, cc, dF, jV, jW, jX, cd, ce, jY int32
	var dG, jZ, j0, dH, j1, j2, j3, j4, j5, j6, j7, ar, j8, j9, ka, dI int32
	var kb, z, kc, dJ, kd, ke, bb, cf, kf, dK, cg, bc, kg, kh, ki, bd int32
	var kj, kk, kl, dL, H, as, at, au, av, km, ch, dM, dN, dO, dP, kn int32
	var dQ, ko, kp, f, g, h, i, j, k, kq, kr, ks, kt, ku, kv, I int32
	var kw, kx, ky int32
	aw = 0
	dR = m.G1
	if dR == 2 {
		goto B
	}
	J = l0
	K = l1
	c = l2
	ci = aw
	u = aw
	cj = aw
C:
	d2 = m.G1
	if d2 == 2 {
		goto D
	}
	d = aw
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	q = ci
	L = cj
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	ax = J
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	ay = ax
	e = K
K:
	ee = m.G1
	if ee == 0 {
		goto L
	}
	aA = ay
M:
	ei = m.G1
	cq = 0
	if base.B2i32(ei == cq)|base.B2i32(d == cq) != 0 {
		goto N
	}
	y = q
O:
	eT = m.G1
	if eT == 0 {
		goto P
	}
	bm = aA
	R = u
Q:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 1) != 0 {
		goto R
	}
	S = bm
S:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
	aD = y
U:
	e3 = m.G1
	if aD != 0 {
		goto V
	}
	cB = 1
W:
	if cB == 0 {
		H = S
		as = e
		at = c
		au = aD
		av = R
		goto c
	}
	aE = S
	aF = aD
	B = R
l:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
	T = aE
Y:
	e7 = m.G1
	if e7 != 0 {
		goto Z
	}
	U = T - 2
aa:
	e8 = m.G1
	if e8 == 0 {
		goto ab
	}
	aG = T
	C = U
	aH = B
ac:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	r = aH
ae:
	fH = m.G1
	if fH != 0 {
		goto af
	}
	aJ = base.B2i32(r == 2)
ag:
	fI = m.G1
	if fI == 0 {
		goto ah
	}
	aL = aJ
ai:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	v = C
ak:
	gm = m.G1
	if gm == 0 {
		goto al
	}
	bz = aL
am:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
	ab = bz
ao:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
	aO = c
aq:
	gy = m.G1
	if aO != 0 {
		goto ar
	}
	cU = 1
as:
	if cU == 0 {
		H = ab
		as = e
		at = aO
		au = v
		av = r
		goto c
	}
	bA = ab
	bB = aO
	bC = v
at:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	g4 = m.G1
	if g4 == 0 {
		goto aw
	}
	c1 = bA
	n = bB
	bH = bC
	D = r
ax:
	g5 = m.G1
	if g5 == 0 {
		goto ay
	}
	aQ = c1
az:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(d == 9) != 0 {
		goto aA
	}
	w = e
aB:
	hJ = m.G1
	if hJ == 0 {
		goto aC
	}
	bQ = aQ
	af = bH
aD:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 10) != 0 {
		goto aE
	}
	aT = bQ
aF:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(d == 11) != 0 {
		goto aG
	}
	bR = aT
aH:
	hT = m.G1
	if hT == 0 {
		H = bR
		as = w
		at = n
		au = af
		av = D
		goto c
	}
	aU = bR
	aV = w
	l = n
	bS = af
	aW = D
aI:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(d == 12) != 0 {
		goto aJ
	}
	x = bS
aK:
	hX = m.G1
	if hX == 0 {
		goto aL
	}
	aY = aU
aM:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(d == 13) != 0 {
		goto aN
	}
	s = aV
aO:
	iC = m.G1
	if iC == 0 {
		goto aP
	}
	b1 = aY
	E = aW
aQ:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 14) != 0 {
		goto aR
	}
	a1 = b1
aS:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(d == 15) != 0 {
		goto aT
	}
	a5 = a1
aU:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 16) != 0 {
		goto aV
	}
	b6 = a5
aW:
	jx = m.G1
	if jx == 0 {
		H = b6
		as = s
		at = l
		au = x
		av = E
		goto c
	}
	b7 = b6
	a6 = s
	o = l
	a7 = x
	G = E
m:
	jy = m.G1
	if jy == 0 {
		goto aX
	}
	a9 = b7
aY:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(d == 17) != 0 {
		goto aZ
	}
	z = a6
a0:
	kc = m.G1
	if kc == 0 {
		goto a1
	}
	cg = a9
	bc = a7
a2:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 18) != 0 {
		goto a3
	}
	bd = cg
a4:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(d == 19) != 0 {
		goto a5
	}
	dL = bd
a6:
	H = dL
	as = z
	at = o
	au = bc
	av = G
c:
	km = m.G1
	if km == 0 {
		goto a7
	}
	ch = H
	dM = as
	dN = at
	dO = au
	dP = av
a8:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 20) != 0 {
		goto a9
	}
ba:
	kp = m.G1
	if kp == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 24
	dV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	dX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	J = dW
	K = d1
	c = dX
	ci = dY
	u = dZ
	cj = d0
	goto C
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = k
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = L
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 24
	m.StepsLeft = b
	return 0
D:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d = d8
	goto E
F:
	ea = m.G0
	ck = ea - 16
	m.G0 = ck
	q = base.B2i32(2 <= uint32(J))
	L = ck
	goto G
H:
	if q != 0 {
		ch = J
		dM = K
		dN = c
		dO = q
		dP = u
		goto a8
	}
	ax = base.B2i32(J == 0)
	goto I
J:
	if ax != 0 {
		b7 = ax
		a6 = K
		o = c
		a7 = q
		G = u
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	ed = base.B2i32(N == 2)
	if N == 2 {
		b7 = ed
		a6 = N
		o = c
		a7 = q
		G = u
		goto m
	}
	ay = N & 1
	e = N
	goto K
L:
	if ay != 0 {
		aE = ay
		aF = q
		B = u
		goto l
	}
	if e == 0 {
		goto n
	}
	if e&2 != 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = ef&31 - 5
	switch cl {
	case 0, 5:
		aE = cl
		aF = q
		B = u
		goto l
	default:
	}
n:
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	O = c + 4
d:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az == 0 {
		goto bc
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if eg&8220 != 0 {
		goto bd
	}
	co = az
be:
	cp = co
bf:
	aA = cp
	goto M
o:
	switch c {
	case 0:
		O = 18723716
		goto d
	default:
	case 2:
		goto bg
	case 6:
		goto bh
	}
	if c&1 != 0 {
		goto bi
	}
	cm = 18725212
bj:
	O = cm
	goto d
bh:
	O = 18723712
	goto d
bg:
	O = 18723708
	goto d
bi:
	cm = 18723644
	goto bj
bc:
	cp = 0
	goto bf
bd:
	cn = az
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(cn+20)))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if eh&8220 != 0 {
		cn = be
		goto bk
	}
	co = be
	goto be
N:
	bf = 0
	ej = m.G1
	if ej == 2 {
		goto bl
	}
	bg = aA
	bh = 32
	aB = 18084480
	cr = bf
	cs = bf
bm:
	et = m.G1
	if et == 2 {
		goto bn
	}
	ct = bf
bo:
	eA = m.G1
	if eA == 0 {
		goto bp
	}
	bj = cr
	bk = cs
bq:
	eF = m.G1
	cv = 0
	if base.B2i32(eF == cv)|base.B2i32(ct == cv) != 0 {
		goto br
	}
	cw = aB
bs:
	eI = m.G1
	if eI == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eS = m.G1
	if eS == 1 {
		f = aA
		g = e
		h = c
		i = q
		j = u
		k = 0
		goto a
	}
	y = cx
	goto O
bl:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 20
	en = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	ep = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	er = *(*int32)(unsafe.Add(a, uint32(P)+12))
	es = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bg = eo
	bh = ep
	aB = eq
	cr = es
	cs = er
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
	Q = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bj
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	cx = 0
	goto p
bn:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ct = ez
	goto bo
bp:
	eB = m.G0
	bi = eB - 16
	m.G0 = bi
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cu
	eC = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+328)))
	bj = eE
	bk = bi
	goto bq
br:
	m.StepsLeft = b - 1
	eG = Fn4467(m, bj, bg, bh, aB)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bu
	}
	cw = eG
	goto bs
bt:
	m.G0 = bk + 16
	cx = cw
	goto p
P:
	cy = y + 20
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if eU&1 == 0 {
		goto bv
	}
	aC = cy
bw:
	*(*int64)(unsafe.Add(a, uint32(aC))) = 1
	*(*int32)(unsafe.Add(a, uint32(aC+20))) = 2
	bl = aC + 28
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	cz = eW&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(cz)
	bm = bl
	R = cz
	goto Q
bv:
	eV = *(*int32)(unsafe.Add(a, uint32(cy)))
	aC = eV
	goto bw
R:
	m.StepsLeft = b - 1
	eY = Fn8237(m, y, c)
	a = m.M
	b = m.StepsLeft
	cA = 1
	eZ = m.G1
	if eZ == cA {
		f = bm
		g = e
		h = c
		i = y
		j = R
		k = cA
		goto a
	}
	S = eY
	goto S
T:
	m.StepsLeft = b - 1
	e1 = Fn8287(m, e, S)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		f = S
		g = e
		h = c
		i = y
		j = R
		k = 2
		goto a
	}
	aD = e1
	goto U
V:
	cB = e3
	goto W
X:
	m.StepsLeft = b - 1
	e5 = Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		f = aE
		g = e
		h = c
		i = aF
		j = B
		k = 3
		goto a
	}
	T = e5
	goto Y
Z:
	U = aF
	goto aa
ab:
	switch U {
	case 0:
	default:
		aU = T
		aV = e
		l = c
		bS = U
		aW = B
		goto aI
	case 8:
		c1 = T
		n = c
		bH = U
		D = B
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e
	if c == 0 {
		goto q
	}
	if c&3 != 0 {
		goto q
	}
	V = c + 4
e:
	e9 = *(*int32)(unsafe.Add(a, _consts[116]))
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = fa
	C = e9
	aH = L + 12
	goto ac
q:
	switch c {
	case 0:
		V = 18723716
		goto e
	default:
	case 2:
		goto bx
	case 6:
		goto by
	}
	if c&1 != 0 {
		goto bz
	}
	cC = 18725212
bA:
	V = cC
	goto e
by:
	V = 18723712
	goto e
bx:
	V = 18723708
	goto e
bz:
	cC = 18723644
	goto bA
ad:
	cD = 2
	fc = m.G1
	if fc == cD {
		goto bB
	}
	aI = aG
	bn = C
	bo = 1
	bp = aH
	bq = cD
bC:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto bD
	}
	cE = 0
bE:
	if base.B2i32(fm == 0)|base.B2i32(cE == 0) != 0 {
		goto bF
	}
	cG = aI
bG:
	fw = m.G1
	if fw == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fG = m.G1
	if fG == 1 {
		f = aG
		g = e
		h = c
		i = C
		j = aH
		k = 4
		goto a
	}
	r = cH
	goto ae
bB:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 20
	fg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(W)))
	fi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aI = fh
	bn = fi
	bo = fj
	bp = fk
	bq = fl
	goto bC
bI:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cF
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bq
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 20
	cH = 0
	goto r
bD:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cE = ft
	goto bE
bF:
	cF = 0
	m.StepsLeft = b - 1
	fu = Fn8630(m, aI, bn, bo, bp, bq, cF)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bI
	}
	cG = fu
	goto bG
bH:
	cH = cG
	goto r
af:
	aJ = aG
	goto ag
ah:
	if aJ != 0 {
		bA = aJ
		bB = c
		bC = C
		goto at
	}
	if c == 0 {
		goto s
	}
	if c&3 != 0 {
		goto s
	}
	Y = c + 4
f:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aK == 0 {
		goto bJ
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if fJ&8220 != 0 {
		goto bK
	}
	cK = aK
bL:
	cL = cK
bM:
	aL = cL
	goto ai
s:
	switch c {
	case 0:
		Y = 18723716
		goto f
	default:
	case 2:
		goto bN
	case 6:
		goto bO
	}
	if c&1 != 0 {
		goto bP
	}
	cI = 18725212
bQ:
	Y = cI
	goto f
bO:
	Y = 18723712
	goto f
bN:
	Y = 18723708
	goto f
bP:
	cI = 18723644
	goto bQ
bJ:
	cL = 0
	goto bM
bK:
	cJ = aK
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(cJ+20)))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if fK&8220 != 0 {
		cJ = br
		goto bR
	}
	cK = br
	goto bL
aj:
	bs = 0
	fM = m.G1
	if fM == 2 {
		goto bS
	}
	bt = aL
	bu = 32
	aM = 18084480
	cM = bs
	cN = bs
bT:
	fW = m.G1
	if fW == 2 {
		goto bU
	}
	cO = bs
bV:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	bw = cM
	bx = cN
bX:
	f8 = m.G1
	cQ = 0
	if base.B2i32(f8 == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bY
	}
	cR = aM
bZ:
	gb = m.G1
	if gb == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gl = m.G1
	if gl == 1 {
		f = aL
		g = e
		h = c
		i = C
		j = r
		k = 5
		goto a
	}
	v = cS
	goto ak
bS:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 20
	fQ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	fS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	bt = fR
	bu = fS
	aM = fT
	cM = fV
	cN = fU
	goto bT
b1:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bw
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 20
	cS = 0
	goto t
bU:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cO = f2
	goto bV
bW:
	f4 = m.G0
	bv = f4 - 16
	m.G0 = bv
	cP = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cP
	f5 = *(*int32)(unsafe.Add(a, uint32(cP+28)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+12)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+328)))
	bw = f7
	bx = bv
	goto bX
bY:
	m.StepsLeft = b - 1
	f9 = Fn4467(m, bw, bt, bu, aM)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto b1
	}
	cR = f9
	goto bZ
b0:
	m.G0 = bx + 16
	cS = cR
	goto t
al:
	cT = v + 20
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if gn&1 == 0 {
		goto b2
	}
	aN = cT
b3:
	*(*int64)(unsafe.Add(a, uint32(aN))) = 1
	*(*int32)(unsafe.Add(a, uint32(aN+20))) = 2
	by = aN + 28
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	gr = gq&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(gr)
	bz = by
	goto am
b2:
	gp = *(*int32)(unsafe.Add(a, uint32(cT)))
	aN = gp
	goto b3
an:
	m.StepsLeft = b - 1
	gt = Fn8237(m, v, c)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = bz
		g = e
		h = c
		i = v
		j = r
		k = 6
		goto a
	}
	ab = gt
	goto ao
ap:
	m.StepsLeft = b - 1
	gw = Fn8287(m, r, ab)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		f = ab
		g = e
		h = c
		i = v
		j = r
		k = 7
		goto a
	}
	aO = gw
	goto aq
ar:
	cU = gy
	goto as
au:
	cV = 0
	gA = m.G1
	if gA == 2 {
		goto b4
	}
	bD = e
	cX = cV
b5:
	gH = m.G1
	if gH == 2 {
		goto b6
	}
	cY = cV
b7:
	gO = m.G1
	if gO == 0 {
		goto b8
	}
	bF = bD
	bG = cX
b9:
	gR = m.G1
	cZ = 0
	if base.B2i32(gR == cZ)|base.B2i32(cY == cZ) != 0 {
		goto ca
	}
cb:
	gT = m.G1
	if gT == 0 {
		goto cc
	}
cd:
	g3 = m.G1
	if g3 == 1 {
		f = bA
		g = e
		h = bB
		i = bC
		j = r
		k = 8
		goto a
	}
	goto av
b4:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 8
	gE = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(cW)))
	gG = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	bD = gF
	cX = gG
	goto b5
ce:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bF
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bG
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 8
	goto cd
b6:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cY = gN
	goto b7
b8:
	gP = m.G0
	bE = gP - 16
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD
	gQ = *(*int32)(unsafe.Add(a, _consts[11]))
	bF = gQ
	bG = bE
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn3986(m, bF, 16995294, bG)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if n == 0 {
		goto u
	}
	if n&3 != 0 {
		goto u
	}
	ac = n + 4
g:
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aP == 0 {
		goto cf
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if g6&8220 != 0 {
		goto cg
	}
	c4 = aP
ch:
	c5 = c4
ci:
	aQ = c5
	goto az
u:
	switch n {
	case 0:
		ac = 18723716
		goto g
	default:
	case 2:
		goto cj
	case 6:
		goto ck
	}
	if n&1 != 0 {
		goto cl
	}
	c2 = 18725212
cm:
	ac = c2
	goto g
ck:
	ac = 18723712
	goto g
cj:
	ac = 18723708
	goto g
cl:
	c2 = 18723644
	goto cm
cf:
	c5 = 0
	goto ci
cg:
	c3 = aP
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c3+20)))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if g7&8220 != 0 {
		c3 = bI
		goto cn
	}
	c4 = bI
	goto ch
aA:
	bJ = 0
	g9 = m.G1
	if g9 == 2 {
		goto co
	}
	bK = aQ
	bL = 32
	aR = 18084480
	c6 = bJ
	c7 = bJ
cp:
	hj = m.G1
	if hj == 2 {
		goto cq
	}
	c8 = bJ
cr:
	hq = m.G1
	if hq == 0 {
		goto cs
	}
	bN = c6
	bO = c7
ct:
	hv = m.G1
	da = 0
	if base.B2i32(hv == da)|base.B2i32(c8 == da) != 0 {
		goto cu
	}
	db = aR
cv:
	hy = m.G1
	if hy == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hI = m.G1
	if hI == 1 {
		f = aQ
		g = e
		h = n
		i = bH
		j = D
		k = 9
		goto a
	}
	w = dc
	goto aB
co:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 20
	hd = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(ad)))
	hf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bK = he
	bL = hf
	aR = hg
	c6 = hi
	c7 = hh
	goto cp
cx:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bK
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bN
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 20
	dc = 0
	goto v
cq:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	c8 = hp
	goto cr
cs:
	hr = m.G0
	bM = hr - 16
	m.G0 = bM
	c9 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = c9
	hs = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+12)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht+328)))
	bN = hu
	bO = bM
	goto ct
cu:
	m.StepsLeft = b - 1
	hw = Fn4467(m, bN, bK, bL, aR)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto cx
	}
	db = hw
	goto cv
cw:
	m.G0 = bO + 16
	dc = db
	goto v
aC:
	dd = w + 20
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if hK&1 == 0 {
		goto cy
	}
	aS = dd
cz:
	*(*int64)(unsafe.Add(a, uint32(aS))) = 1
	*(*int32)(unsafe.Add(a, uint32(aS+20))) = 2
	bP = aS + 28
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	de = hM&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bP))) = uint16(de)
	bQ = bP
	af = de
	goto aD
cy:
	hL = *(*int32)(unsafe.Add(a, uint32(dd)))
	aS = hL
	goto cz
aE:
	m.StepsLeft = b - 1
	hO = Fn8237(m, w, n)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		f = bQ
		g = w
		h = n
		i = af
		j = D
		k = 10
		goto a
	}
	aT = hO
	goto aF
aG:
	m.StepsLeft = b - 1
	hR = Fn8208(m, aT)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = aT
		g = w
		h = n
		i = af
		j = D
		k = 11
		goto a
	}
	bR = hR
	goto aH
aJ:
	m.StepsLeft = b - 1
	hV = Fn8212(m, aU)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		f = aU
		g = aV
		h = l
		i = bS
		j = aW
		k = 12
		goto a
	}
	x = hV
	goto aK
aL:
	if l == 0 {
		goto w
	}
	if l&3 != 0 {
		goto w
	}
	ag = l + 4
h:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aX == 0 {
		goto cA
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if hY&8220 != 0 {
		goto cB
	}
	dh = aX
cC:
	di = dh
cD:
	aY = di
	goto aM
w:
	switch l {
	case 0:
		ag = 18723716
		goto h
	default:
	case 2:
		goto cE
	case 6:
		goto cF
	}
	if l&1 != 0 {
		goto cG
	}
	df = 18725212
cH:
	ag = df
	goto h
cF:
	ag = 18723712
	goto h
cE:
	ag = 18723708
	goto h
cG:
	df = 18723644
	goto cH
cA:
	di = 0
	goto cD
cB:
	dg = aX
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(dg+20)))
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if hZ&8220 != 0 {
		dg = bT
		goto cI
	}
	dh = bT
	goto cC
aN:
	bU = 0
	h1 = m.G1
	if h1 == 2 {
		goto cJ
	}
	bV = aY
	bW = 32
	aZ = 18084480
	dj = bU
	dk = bU
cK:
	ib = m.G1
	if ib == 2 {
		goto cL
	}
	dl = bU
cM:
	ij = m.G1
	if ij == 0 {
		goto cN
	}
	bY = dj
	bZ = dk
cO:
	io = m.G1
	dn = 0
	if base.B2i32(io == dn)|base.B2i32(dl == dn) != 0 {
		goto cP
	}
	do = aZ
cQ:
	ir = m.G1
	if ir == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iB = m.G1
	if iB == 1 {
		f = aY
		g = aV
		h = l
		i = x
		j = aW
		k = 13
		goto a
	}
	s = dp
	goto aO
cJ:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 20
	h5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bV = h6
	bW = h7
	aZ = h8
	dj = ia
	dk = h9
	goto cK
cS:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bV
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bY
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	dp = 0
	goto x
cL:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	dl = ii
	goto cM
cN:
	ik = m.G0
	bX = ik - 16
	m.G0 = bX
	dm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dm
	il = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	im = *(*int32)(unsafe.Add(a, uint32(il+12)))
	in = *(*int32)(unsafe.Add(a, uint32(im+328)))
	bY = in
	bZ = bX
	goto cO
cP:
	m.StepsLeft = b - 1
	ip = Fn4467(m, bY, bV, bW, aZ)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto cS
	}
	do = ip
	goto cQ
cR:
	m.G0 = bZ + 16
	dp = do
	goto x
aP:
	dq = s + 20
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if iD&1 == 0 {
		goto cT
	}
	a0 = dq
cU:
	*(*int64)(unsafe.Add(a, uint32(a0))) = 1
	*(*int32)(unsafe.Add(a, uint32(a0+20))) = 2
	b0 = a0 + 28
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	dr = iF&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(dr)
	b1 = b0
	E = dr
	goto aQ
cT:
	iE = *(*int32)(unsafe.Add(a, uint32(dq)))
	a0 = iE
	goto cU
aR:
	m.StepsLeft = b - 1
	iH = Fn8237(m, s, l)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		f = b1
		g = s
		h = l
		i = x
		j = E
		k = 14
		goto a
	}
	a1 = iH
	goto aS
aT:
	ds = 0
	iK = m.G1
	if iK == 2 {
		goto cV
	}
	p = a1
	a2 = x
	b3 = ds
cW:
	iS = m.G1
	if iS == 2 {
		goto cX
	}
	F = ds
cY:
	iZ = m.G1
	dt = 0
	if base.B2i32(iZ == dt)|base.B2i32(F == dt) != 0 {
		goto cZ
	}
	t = a2
c0:
	i2 = m.G1
	if i2 != 0 {
		goto c1
	}
	aj = base.B2i32(p == 0)
c2:
	i3 = m.G1
	if i3 == 0 {
		goto c3
	}
	ak = aj
c4:
	i4 = m.G1
	if ak != 0 {
		goto c5
	}
	du = 1
c6:
	if du != 0 {
		goto c7
	}
c8:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(F == 2) != 0 {
		goto c9
	}
	al = ak
da:
	ja = m.G1
	if ja == 0 {
		goto db
	}
	a3 = al
dc:
	jd = m.G1
	if jd == 0 {
		goto dd
	}
de:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(F == 3) != 0 {
		goto df
	}
j:
	jg = m.G1
	if jg == 0 {
		goto dg
	}
	a4 = a3
k:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(F == 4) != 0 {
		goto dh
	}
di:
	jj = m.G1
	if jj == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jt = m.G1
	if jt == 1 {
		f = a1
		g = s
		h = l
		i = x
		j = E
		k = 15
		goto a
	}
	a5 = dx
	goto aU
cV:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 12
	iO = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(b2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	p = iP
	a2 = iR
	b3 = iQ
	goto cW
b:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = ao
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = p
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = an
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 12
	dx = 0
	goto y
cX:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	F = iY
	goto cY
cZ:
	m.StepsLeft = b - 1
	i0 = Fn8219(m, a2)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		am = a2
		an = b3
		ao = 0
		goto b
	}
	t = i0
	goto c0
c1:
	aj = b3
	goto c2
c3:
	if aj != 0 {
		a4 = aj
		goto k
	}
	if p&3 != 0 {
		a4 = aj
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b4&2048 != 0 {
		a4 = b4
		goto k
	}
	ak = base.B2i32(b4&16415 != 16389)
	goto c4
c5:
	du = i4
	goto c6
c7:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(F == 1) != 0 {
		goto dk
	}
dl:
	goto c8
dk:
	m.StepsLeft = b - 1
	Fn7557(m, p)
	a = m.M
	b = m.StepsLeft
	dv = 1
	i6 = m.G1
	if i6 == dv {
		am = t
		an = ak
		ao = dv
		goto b
	}
	goto dl
c9:
	m.StepsLeft = b - 1
	i8 = Fn8207(m, p)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		am = t
		an = ak
		ao = 2
		goto b
	}
	al = i8
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(al+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(al+16))) = t
	dw = al + 28
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	jc = jb&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(jc)
	a3 = base.B2i32(t == 0)
	goto dc
dd:
	if a3 != 0 {
		goto j
	}
	if t&3 != 0 {
		goto j
	}
	goto de
df:
	m.StepsLeft = b - 1
	Fn4460(m, p, t)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		am = t
		an = a3
		ao = 3
		goto b
	}
	goto j
dg:
	dx = p
	goto y
dh:
	m.StepsLeft = b - 1
	Fn4096(m, p)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		am = t
		an = a4
		ao = 4
		goto b
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	jv = Fn8225(m, a5)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		f = a5
		g = s
		h = l
		i = x
		j = E
		k = 16
		goto a
	}
	b6 = jv
	goto aW
aX:
	if o == 0 {
		goto z
	}
	if o&3 != 0 {
		goto z
	}
	ap = o + 4
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a8 == 0 {
		goto dm
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if jz&8220 != 0 {
		goto dn
	}
	dA = a8
do:
	dB = dA
dp:
	a9 = dB
	goto aY
z:
	switch o {
	case 0:
		ap = 18723716
		goto i
	default:
	case 2:
		goto dq
	case 6:
		goto dr
	}
	if o&1 != 0 {
		goto ds
	}
	dy = 18725212
dt:
	ap = dy
	goto i
dr:
	ap = 18723712
	goto i
dq:
	ap = 18723708
	goto i
ds:
	dy = 18723644
	goto dt
dm:
	dB = 0
	goto dp
dn:
	dz = a8
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(dz+20)))
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	if jA&8220 != 0 {
		dz = b8
		goto du
	}
	dA = b8
	goto do
aZ:
	b9 = 0
	jC = m.G1
	if jC == 2 {
		goto dv
	}
	ca = a9
	cb = 32
	ba = 18084480
	dC = b9
	dD = b9
dw:
	jM = m.G1
	if jM == 2 {
		goto dx
	}
	dE = b9
dy:
	jT = m.G1
	if jT == 0 {
		goto dz
	}
	cd = dC
	ce = dD
dA:
	jY = m.G1
	dG = 0
	if base.B2i32(jY == dG)|base.B2i32(dE == dG) != 0 {
		goto dB
	}
	dH = ba
dC:
	j1 = m.G1
	if j1 == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kb = m.G1
	if kb == 1 {
		f = a9
		g = a6
		h = o
		i = a7
		j = G
		k = 17
		goto a
	}
	z = dI
	goto a0
dv:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 20
	jG = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(aq)))
	jI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	ca = jH
	cb = jI
	ba = jJ
	dC = jL
	dD = jK
	goto dw
dE:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = cd
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 20
	dI = 0
	goto A
dx:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	dE = jS
	goto dy
dz:
	jU = m.G0
	cc = jU - 16
	m.G0 = cc
	dF = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = dF
	jV = *(*int32)(unsafe.Add(a, uint32(dF+28)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV+12)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW+328)))
	cd = jX
	ce = cc
	goto dA
dB:
	m.StepsLeft = b - 1
	jZ = Fn4467(m, cd, ca, cb, ba)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		goto dE
	}
	dH = jZ
	goto dC
dD:
	m.G0 = ce + 16
	dI = dH
	goto A
a1:
	dJ = z + 20
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if kd&1 == 0 {
		goto dF
	}
	bb = dJ
dG:
	*(*int64)(unsafe.Add(a, uint32(bb))) = 1
	*(*int32)(unsafe.Add(a, uint32(bb+20))) = 2
	cf = bb + 28
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	dK = kf&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(cf))) = uint16(dK)
	cg = cf
	bc = dK
	goto a2
dF:
	ke = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bb = ke
	goto dG
a3:
	m.StepsLeft = b - 1
	kh = Fn8237(m, z, o)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		f = cg
		g = z
		h = o
		i = bc
		j = G
		k = 18
		goto a
	}
	bd = kh
	goto a4
a5:
	m.StepsLeft = b - 1
	kk = Fn8226(m, bd)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		f = bd
		g = z
		h = o
		i = bc
		j = G
		k = 19
		goto a
	}
	dL = kk
	goto a6
a7:
	m.G0 = L + 16
	m.StepsLeft = b
	return H
a9:
	dQ = 1
	m.StepsLeft = b - 1
	Fn8594(m, ch, 0, dQ)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == dQ {
		f = ch
		g = dM
		h = dN
		i = dO
		j = dP
		k = 20
		goto a
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
}
