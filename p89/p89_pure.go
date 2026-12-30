package p89

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p79"
	"unsafe"
)

func Fn638(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, cr, cs, ct, cu, cv, K, cw, cx, cy, cz, cA, S, a5, bz, bA int32
	var H, cB, cC, cD, cE, cF, cG, cH, e, cI, cJ, bB, aJ, c, cK, bC int32
	var bD, bE, bF, a6, I, L, cL, bG, cM, cN, o, cO, cP, bH, bI, a7 int32
	var Y, Z, cQ, aK, a8, a9, cR, bJ, cS, cT, bK, cU, ba, cV, bL, cW int32
	var u, aL, bM, bb, cX, aa, cY, bN, cZ, c0, c1, c2, c3, bc, c4, c5 int32
	var c6, aM, T, bO, c7, c8, c9, da, db, dc, dd, bP, de, df, bQ, U int32
	var dg, bR, dh, di, J, dj, bS, bT, dk, dl, bd, bU, aN, be, ab, bf int32
	var bV, bW, dm, bg, dn, bX, bh, do, dp, dq, dr, ds, dt, bi, du, dv int32
	var dw, bY, dx, aO, dy, bZ, dz, dA, N, dB, dC, b0, b1, aP, v, dD int32
	var ac, dE, b2, dF, dG, dH, w, dI, b3, b4, b5, bj, O, dJ, dK, dL int32
	var p, dM, dN, b6, b7, bk, ad, ae, dO, aQ, bl, bm, dP, dQ, dR, b8 int32
	var dS, bn, dT, b9, dU, aR, af, ag, ah, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, aS, d3, d4, d5, d6, d7, d8, d9, ea, ca, cb, eb, ec, cc, ed int32
	var ee, ef, eg, eh, ei, cd, ej, ek, el, em, en, ce, eo, aT, ep, eq int32
	var er, es, bo, et, P, s, cf, t, eu, aU, ev, x, ew, cg, ex, ey int32
	var ez, eA, eB, eC, q, eD, eE, ch, ci, bp, ai, aj, eF, aV, bq, br int32
	var eG, eH, eI, cj, eJ, bs, eK, ck, eL, ak, al, am, an, eM, eN, eO int32
	var eP, eQ, bt, eR, aW, bu, ao, ap, eS, eT, eU, aq, eV, cl, eW, eX int32
	var cm, aX, ar, eY, bv, eZ, e0, aY, e1, e2, e3, cn, y, C, D, E int32
	var e4, V, as, at, au, e5, e6, e7, W, av, aw, ax, e8, e9, fa, ay int32
	var aZ, a0, a1, a2, fb, fc, fd, f, g, h, i, j, k, fe, ff, fg int32
	var fh, fi, fj, Q, fk, fl, fm int32
	var co, fn, fo, bw, d, z, R, A, bx, az, aA, fp, r, cp, B, by int64
	var aB, fq, aC, aD, aE, cq, F, G, aF, aG, aH, aI, a3, a4, l, n int64
	X = 0
	co = 0
	cr = m.G1
	if cr == 2 {
		goto i
	}
	S = l0
	a5 = X
	bz = X
	bw = co
	bA = X
	H = X
	d = co
j:
	cB = m.G1
	if cB == 2 {
		goto k
	}
	e = X
l:
	cI = m.G1
	if cI == 0 {
		goto m
	}
	aJ = bz
	c = bA
n:
	cK = m.G1
	if cK == 0 {
		goto o
	}
	a6 = S
	I = a5
	L = aJ
	z = bw
p:
	cL = m.G1
	bG = 0
	if base.B2i32(cL == bG)|base.B2i32(e == bG) != 0 {
		goto q
	}
	o = a6
r:
	cO = m.G1
	if cO == 0 {
		goto s
	}
	a7 = I
	Y = L
	Z = H
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	a9 = a7
v:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	bK = a9
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	u = o
	aL = bK
	bM = Y
	R = z
	bb = Z
B:
	cX = m.G1
	if cX != 0 {
		goto C
	}
	aa = c + 44
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aO = bb
F:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	N = aL
H:
	dB = m.G1
	if dB == 0 {
		goto I
	}
	aP = aa
	v = aO
J:
	dD = m.G1
	if dD == 0 {
		goto K
	}
	ac = aP
L:
	dE = m.G1
	if ac != 0 {
		goto M
	}
	b2 = 1
N:
	if b2 != 0 {
		goto O
	}
	aR = u
	af = N
	ag = ac
	bx = R
	ah = v
P:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
	aT = aR
R:
	ep = m.G1
	if ep != 0 {
		goto S
	}
	az = base.I64_extend_i32_u(aT)
T:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
	bo = aT
V:
	et = m.G1
	if et == 0 {
		y = bo
		C = af
		D = ag
		F = az
		E = ah
		G = d
		goto b
	}
	P = bo
	s = af
	cf = ag
	aA = az
	t = ah
W:
	eu = m.G1
	if eu != 0 {
		goto X
	}
	aU = base.B2i32(8 < uint32(t))
Y:
	ev = m.G1
	if ev == 0 {
		goto Z
	}
	x = aU
aa:
	ew = m.G1
	if x != 0 {
		goto ab
	}
	cg = 1
ac:
	if cg != 0 {
		goto ad
	}
	ak = P
	al = s
	am = x
	by = aA
	an = t
	aB = d
ae:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 12) != 0 {
		goto af
	}
	aC = by
ag:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 13) != 0 {
		goto ah
	}
	bt = ak
ai:
	eR = m.G1
	if eR == 0 {
		y = bt
		C = al
		D = am
		F = aC
		E = an
		G = aB
		goto b
	}
	aW = bt
	bu = al
	ao = am
	aD = aC
	ap = an
	aE = aB
aj:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 14) != 0 {
		goto ak
	}
	aq = aW
al:
	eV = m.G1
	if eV == 0 {
		goto am
	}
	aX = aq
	ar = bu
an:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 15) != 0 {
		goto ao
	}
ap:
	e0 = m.G1
	if e0 == 0 {
		goto aq
	}
	aY = aX
ar:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 16) != 0 {
		goto as
	}
	cn = aY
at:
	y = cn
	C = ar
	D = ao
	F = aD
	E = ap
	G = aE
b:
	e4 = m.G1
	if e4 == 0 {
		goto au
	}
	V = y
	as = C
	at = D
	aF = F
	au = E
	aG = G
c:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 17) != 0 {
		goto av
	}
aw:
	e7 = m.G1
	if e7 == 0 {
		goto ax
	}
	W = V
	av = as
	aw = at
	aH = aF
	ax = au
	aI = aG
d:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 18) != 0 {
		goto ay
	}
az:
	fa = m.G1
	if fa == 0 {
		goto aA
	}
	ay = W
	aZ = av
	a0 = aw
	a3 = aH
	a1 = c
	a2 = ax
	a4 = aI
e:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 19) != 0 {
		goto aB
	}
aC:
	fd = m.G1
	if fd == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 36
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	cx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fn = *(*int64)(unsafe.Add(a, uint32(K)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(K)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+24))
	fo = *(*int64)(unsafe.Add(a, uint32(K)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	S = cw
	a5 = cA
	bz = cx
	bw = fn
	bA = cy
	H = cz
	d = fo
	goto j
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = k
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(Q)+28)) = n
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 36
	m.StepsLeft = b
	return 0
k:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto l
m:
	cJ = m.G0
	bB = cJ - 48
	m.G0 = bB
	aJ = base.B2i32(S&1 == 0)
	c = bB
	goto n
o:
	if aJ != 0 {
		u = S
		aL = a5
		bM = aJ
		R = bw
		bb = H
		goto B
	}
	bC = S >> 1
	bD = S >> 31
	bE = bC ^ bD
	bF = bE - bD
	a6 = bF
	I = bC
	L = bE
	z = base.I64_extend_i32_u(bF)
	goto p
q:
	m.StepsLeft = b - 1
	cM = Fn662(m, z)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		f = a6
		g = I
		h = L
		l = z
		i = c
		j = H
		n = d
		k = 0
		goto a
	}
	o = cM
	goto r
s:
	if 0 <= I {
		y = o
		C = I
		D = L
		F = z
		E = H
		G = d
		goto b
	}
	if o == 0 {
		V = o
		as = I
		at = L
		aF = z
		au = H
		aG = d
		goto c
	}
	if o&3 != 0 {
		V = o
		as = I
		at = L
		aF = z
		au = H
		aG = d
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if cP&31 != 12 {
		V = o
		as = I
		at = L
		aF = z
		au = H
		aG = d
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bI = bH & -2
	a7 = bI
	Y = bI
	Z = bH
	goto t
u:
	aK = a7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 17222656 {
		bK = aK
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	if a8 != 0 {
		aK = a8
		goto aE
	}
	a9 = a8
	goto v
w:
	m.StepsLeft = b - 1
	Fn4999(m, Y, 17222656)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	cS = m.G1
	if cS == bJ {
		f = o
		g = a9
		h = Y
		l = z
		i = c
		j = Z
		n = d
		k = bJ
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ba = o + 20
	if Z&1 != 0 {
		goto aF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	bL = cV
aG:
	cW = 65534
	*(*uint16)(unsafe.Add(a, uint32(bL)+12)) = uint16(cW)
	y = o
	C = ba
	D = Y
	F = z
	E = Z
	G = d
	goto b
aF:
	bL = ba
	goto aG
C:
	aa = bM
	goto D
E:
	bN = 0
	cZ = m.G1
	if cZ == 2 {
		goto aH
	}
	aM = u
	T = aa
	bO = bN
aI:
	c7 = m.G1
	if c7 == 2 {
		goto aJ
	}
	bP = bN
aK:
	de = m.G1
	if de == 0 {
		goto aL
	}
	U = bO
aM:
	dg = m.G1
	bR = 0
	if base.B2i32(dg == bR)|base.B2i32(bP == bR) != 0 {
		goto aN
	}
	J = aM
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dx = m.G1
	if dx == 1 {
		f = u
		g = aL
		h = aa
		l = R
		i = c
		j = bb
		n = d
		k = 2
		goto a
	}
	aO = bY
	goto F
aH:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aM = c4
	T = c6
	bO = c5
	goto aI
aQ:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aM
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = U
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bY = 0
	goto f
aJ:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bP = dd
	goto aK
aL:
	df = m.G0
	bQ = df - 16
	m.G0 = bQ
	U = bQ
	goto aM
aN:
	m.StepsLeft = b - 1
	dh = Fn7542(m, aM)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aQ
	}
	J = dh
	goto aO
aP:
	if J&1 != 0 {
		goto aR
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if bT&16384 == 0 {
		goto aS
	}
	bd = J + 12
	bU = int32(uint32(bT)>>15) & 511
aT:
	aN = bd
	be = bU<<2 + bd
aU:
	ab = be
	bf = aN - be
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(aN) {
		goto aW
	}
	bV = 4
	bW = ab - bV
	dm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dm == 0 {
		ab = bW
		bf = bf + bV
		goto aV
	}
aW:
	if ab == aN {
		goto aX
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	bX = base.I32_clz(dn)
	if T != 0 {
		goto aY
	}
aZ:
	bh = 0 - (bf + int32(uint32(bX)>>3))
g:
	m.G0 = U + 16
	bY = bh
	goto f
aR:
	bS = J >> 31
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = J>>1 ^ bS - bS
	aN = U + 12
	be = U + 16
	goto aU
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(J+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bd = dk
	bU = dl
	goto aT
aX:
	bg = 0
	if T == bg {
		bh = bg
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	bh = bg
	goto g
aY:
	*(*int32)(unsafe.Add(a, uint32(T))) = bX & 7
	goto aZ
G:
	bZ = 1
	m.StepsLeft = b - 1
	dz = Fn4159(m, u, bZ)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bZ {
		f = u
		g = aL
		h = aa
		l = R
		i = c
		j = aO
		n = d
		k = 3
		goto a
	}
	N = dz
	goto H
I:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b0 = 0
	b1 = aO + base.B2i32(dC == b0)&base.B2i32(N < b0)
	aP = base.B2i32(4 < uint32(b1))
	v = b1
	goto J
K:
	if aP != 0 {
		P = u
		s = N
		cf = aP
		aA = R
		t = v
		goto W
	}
	ac = base.B2i32(0 <= N)
	goto L
M:
	b2 = dE
	goto N
O:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 4) != 0 {
		goto a0
	}
	w = N
a1:
	dI = m.G1
	if dI == 0 {
		goto a2
	}
	bj = u
	O = ac
	A = R
a3:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 5) != 0 {
		goto a4
	}
	p = bj
a5:
	dM = m.G1
	if dM == 0 {
		goto a6
	}
	bk = w
	ad = O
	ae = v
a7:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
	bm = bk
a9:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 6) != 0 {
		goto ba
	}
bb:
	dR = m.G1
	if dR == 0 {
		goto bc
	}
	b8 = bm
bd:
	dS = m.G1
	if dS == 0 {
		goto be
	}
	aR = p
	af = b8
	ag = ad
	bx = A
	ah = ae
	goto P
a0:
	m.StepsLeft = b - 1
	dG = Fn7322(m, u)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = u
		g = N
		h = ac
		l = R
		i = c
		j = v
		n = d
		k = 4
		goto a
	}
	w = dG
	goto a1
a2:
	b3 = w >> 31
	b4 = w ^ b3
	b5 = b4 - b3
	bj = b5
	O = b4
	A = base.I64_extend_i32_u(b5)
	goto a3
a4:
	m.StepsLeft = b - 1
	dK = Fn662(m, A)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		f = bj
		g = w
		h = O
		l = A
		i = c
		j = v
		n = d
		k = 5
		goto a
	}
	p = dK
	goto a5
a6:
	if 0 <= w {
		y = p
		C = w
		D = O
		F = A
		E = v
		G = d
		goto b
	}
	if p == 0 {
		W = p
		av = w
		aw = O
		aH = A
		ax = v
		aI = d
		goto d
	}
	if p&3 != 0 {
		W = p
		av = w
		aw = O
		aH = A
		ax = v
		aI = d
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if dN&31 != 12 {
		W = p
		av = w
		aw = O
		aH = A
		ax = v
		aI = d
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b7 = b6 & -2
	bk = b7
	ad = b7
	ae = b6
	goto a7
a8:
	aQ = bk
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 17222656 {
		b8 = aQ
		goto bd
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	if bl != 0 {
		aQ = bl
		goto bf
	}
	bm = bl
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4999(m, ad, 17222656)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		f = p
		g = bm
		h = ad
		l = A
		i = c
		j = ae
		n = d
		k = 6
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	bn = p + 20
	if ae&1 != 0 {
		goto bg
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bn)))
	b9 = dT
bh:
	dU = 65534
	*(*uint16)(unsafe.Add(a, uint32(b9)+12)) = uint16(dU)
	y = p
	C = bn
	D = ad
	F = A
	E = ae
	G = d
	goto b
bg:
	b9 = bn
	goto bh
Q:
	dW = m.G1
	if dW == 2 {
		goto bi
	}
	aS = aR
bj:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto bk
	}
	ca = 0
bl:
	if base.B2i32(d3 == 0)|base.B2i32(ca == 0) != 0 {
		goto bm
	}
	cc = aS
bn:
	ed = m.G1
	if ed == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eo = m.G1
	if eo == 1 {
		f = aR
		g = af
		h = ag
		l = bx
		i = c
		j = ah
		n = d
		k = 7
		goto a
	}
	aT = ce
	goto R
bi:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aS = d2
	goto bj
bp:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = cb
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + cd
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aS
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + cd
	ce = 0
	goto h
bk:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ca = ea
	goto bl
bm:
	cb = 0
	m.StepsLeft = b - 1
	eb = Fn7348(m, aS, cb)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bp
	}
	cc = eb
	goto bn
bo:
	ce = cc
	goto h
S:
	az = bx
	goto T
U:
	m.StepsLeft = b - 1
	er = Fn662(m, az)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = aT
		g = af
		h = ag
		l = az
		i = c
		j = ah
		n = d
		k = 8
		goto a
	}
	bo = er
	goto V
X:
	aU = cf
	goto Y
Z:
	if aU != 0 {
		aW = P
		bu = s
		ao = aU
		aD = aA
		ap = t
		aE = d
		goto aj
	}
	x = base.B2i32(0 <= s)
	goto aa
ab:
	cg = ew
	goto ac
ad:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 9) != 0 {
		goto bq
	}
	r = d
br:
	ez = m.G1
	if ez == 0 {
		goto bs
	}
	B = aA
bt:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 10) != 0 {
		goto bu
	}
	q = P
bv:
	eD = m.G1
	if eD == 0 {
		goto bw
	}
	bp = s
	ai = x
	aj = t
bx:
	eF = m.G1
	if eF == 0 {
		goto by
	}
	br = bp
bz:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 11) != 0 {
		goto bA
	}
bB:
	eI = m.G1
	if eI == 0 {
		goto bC
	}
	cj = br
bD:
	eJ = m.G1
	if eJ == 0 {
		goto bE
	}
	ak = q
	al = cj
	am = ai
	by = B
	an = aj
	aB = r
	goto ae
bq:
	m.StepsLeft = b - 1
	fp = Fn7350(m, P)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = P
		g = s
		h = x
		l = aA
		i = c
		j = t
		n = d
		k = 9
		goto a
	}
	r = fp
	goto br
bs:
	cp = r >> 63
	B = cp ^ r - cp
	goto bt
bu:
	m.StepsLeft = b - 1
	eB = Fn662(m, B)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = P
		g = s
		h = x
		l = B
		i = c
		j = t
		n = r
		k = 10
		goto a
	}
	q = eB
	goto bv
bw:
	if 0 <= r {
		y = q
		C = s
		D = x
		F = B
		E = t
		G = r
		goto b
	}
	if q == 0 {
		ay = q
		aZ = s
		a0 = x
		a3 = B
		a1 = c
		a2 = t
		a4 = r
		goto e
	}
	if q&3 != 0 {
		ay = q
		aZ = s
		a0 = x
		a3 = B
		a1 = c
		a2 = t
		a4 = r
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if eE&31 != 12 {
		ay = q
		aZ = s
		a0 = x
		a3 = B
		a1 = c
		a2 = t
		a4 = r
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ci = ch & -2
	bp = ci
	ai = ci
	aj = ch
	goto bx
by:
	aV = bp
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == 17222656 {
		cj = aV
		goto bD
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	if bq != 0 {
		aV = bq
		goto bF
	}
	br = bq
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4999(m, ai, 17222656)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = q
		g = br
		h = ai
		l = B
		i = c
		j = aj
		n = r
		k = 11
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	bs = q + 20
	if aj&1 != 0 {
		goto bG
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bs)))
	ck = eK
bH:
	eL = 65534
	*(*uint16)(unsafe.Add(a, uint32(ck)+12)) = uint16(eL)
	y = q
	C = bs
	D = ai
	F = B
	E = aj
	G = r
	goto b
bG:
	ck = bs
	goto bH
af:
	m.StepsLeft = b - 1
	fq = Fn7351(m, ak)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		f = ak
		g = al
		h = am
		l = by
		i = c
		j = an
		n = aB
		k = 12
		goto a
	}
	aC = fq
	goto ag
ah:
	m.StepsLeft = b - 1
	eP = Fn662(m, aC)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = ak
		g = al
		h = am
		l = aC
		i = c
		j = an
		n = aB
		k = 13
		goto a
	}
	bt = eP
	goto ai
ak:
	m.StepsLeft = b - 1
	eT = Fn4147(m, aW, 10)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = aW
		g = bu
		h = ao
		l = aD
		i = c
		j = ap
		n = aE
		k = 14
		goto a
	}
	aq = eT
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aq
	cl = aq + 16
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if eW&32 != 0 {
		goto bI
	}
	cm = cl
bJ:
	aX = c + 24
	ar = cm
	goto an
bI:
	eX = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = eX
	goto bJ
ao:
	bv = 1
	m.StepsLeft = b - 1
	Fn645(m, aX, ar, bv, bv)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bv {
		f = aX
		g = ar
		h = ao
		l = aD
		i = c
		j = ap
		n = aE
		k = 15
		goto a
	}
	goto ap
aq:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cq
	aY = c + 8
	goto ar
as:
	m.StepsLeft = b - 1
	e2 = Fn646(m, aY)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = aY
		g = ar
		h = ao
		l = aD
		i = c
		j = ap
		n = aE
		k = 16
		goto a
	}
	cn = e2
	goto at
au:
	m.G0 = c + 48
	m.StepsLeft = b
	return y
av:
	m.StepsLeft = b - 1
	Fn5000(m, V, 16852811)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		f = V
		g = as
		h = at
		l = aF
		i = c
		j = au
		n = aG
		k = 17
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn5000(m, W, 16852811)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		f = W
		g = av
		h = aw
		l = aH
		i = c
		j = ax
		n = aI
		k = 18
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn5000(m, ay, 16852811)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		f = ay
		g = aZ
		h = a0
		l = a3
		i = a1
		j = a2
		n = a4
		k = 19
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, bl, bm, bn, bo, bp, f, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, b, y, k, N, aC, aD, aE, O, z, A, bA, bB, bC, bD, bE int32
	var bF, bG, B, bH, bI, aF, C, P, e, Q, c, bJ, bK, r, bL, aG int32
	var bM, aH, aI, bN, bO, R, bP, aJ, bQ, S, bR, aK, bS, bT, s, aL int32
	var aM, bU, bV, bW, aN, t, T, U, bX, aO, bY, V, bZ, b0, D, b1 int32
	var aP, aQ, aR, b2, g, l, E, W, X, b3, u, v, b4, b5, F, Y int32
	var b6, Z, aS, aa, b7, b8, n, b9, aT, ab, ca, cb, cc, aU, ac, cd int32
	var aV, ce, o, ad, G, aW, cf, aX, cg, ae, aY, ch, aZ, ci, af, a0 int32
	var cj, a1, ck, ag, a2, cl, ah, ai, cm, aj, cn, co, H, ak, al, cp int32
	var a3, cq, cr, w, cs, a4, ct, I, cu, cv, cw, J, am, cx, an, a5 int32
	var ao, cy, cz, p, cA, a6, ap, cB, cC, cD, a7, a8, q, a9, aq, ba int32
	var cE, bb, cF, ar, bc, cG, bd, cH, as, be, cI, bf, cJ, K, cK, cL int32
	var cM, at, cN, cO, cP, au, cQ, x, cR, cS, cT, cU, av, cV, bg, cW int32
	var i, cX, bh, L, cY, bi, bj, cZ, aw, ax, ay, az, aA, aB, c0, c1 int32
	var c2, c3, c4, c5, h, c6, c7, c8 int32
	var bk, c9, da, db, dc int64
	j = 0
	bl = m.G1
	if bl == 2 {
		goto h
	}
	b = l0
	y = l1
	k = l2
	N = l3
	aC = j
	aD = j
	aE = j
	O = j
	z = j
	A = j
i:
	bA = m.G1
	if bA == 2 {
		goto j
	}
	B = j
k:
	bH = m.G1
	if bH == 0 {
		goto l
	}
	e = aC
	Q = aD
	c = aE
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	r = Q
o:
	bL = m.G1
	if r != 0 {
		goto p
	}
	aG = 1
q:
	if aG != 0 {
		goto r
	}
	aJ = r
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	t = e
	T = aJ
	U = O
u:
	bX = m.G1
	if t != 0 {
		goto v
	}
	aO = 1
w:
	if aO != 0 {
		goto x
	}
	aR = t
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	g = U
	l = z
	E = A
A:
	W = aR
	X = T
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	ak = W
	al = X
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(B == 2) != 0 {
		goto D
	}
	w = ak
E:
	cs = m.G1
	if w != 0 {
		goto F
	}
	a4 = 1
G:
	if a4 == 0 {
		W = w
		X = al
		goto e
	}
	ct = m.G1
	if ct == 0 {
		i = w
		goto a
	}
	I = w
H:
	cu = m.G1
	if cu == 0 {
		goto I
	}
	au = I
f:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	av = au
K:
	cV = m.G1
	if cV == 0 {
		goto L
	}
	bg = av
M:
	cW = m.G1
	if cW == 0 {
		goto N
	}
O:
	i = bg
a:
	cX = m.G1
	if cX == 0 {
		goto P
	}
	L = i
b:
	cY = m.G1
	if cY != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	bi = 1
R:
	bj = bi
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 40
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	by = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bq
	y = bz
	k = br
	N = bs
	aC = bt
	aD = bu
	aE = bv
	O = bw
	z = bx
	A = by
	goto i
c:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aB
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aA
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 40
	m.StepsLeft = d
	return 0
j:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	B = bG
	goto k
l:
	bI = m.G0
	aF = 16
	C = bI - aF
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	m.StepsLeft = d - 1
	P = Fn12589(m, aF)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = P
	e = P
	Q = base.B2i32(P == 0)
	c = C
	goto m
n:
	if Q != 0 {
		av = e
		goto K
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 16
	*(*int64)(unsafe.Add(a, uint32(e))) = bk
	bK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = bK
	goto o
p:
	aG = bL
	goto q
r:
	bM = m.G1
	aH = 0
	if base.B2i32(bM == aH)|base.B2i32(B == aH) != 0 {
		goto U
	}
	R = r
V:
	bP = m.G1
	if bP|R == 0 {
		i = e
		goto a
	}
	aJ = R
	goto s
U:
	aI = 1
	m.StepsLeft = d - 1
	bN = Fn1047(m, b, aI)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == aI {
		aw = e
		ax = r
		ay = O
		az = z
		aA = A
		aB = 0
		goto c
	}
	R = bN
	goto V
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bR == 33 {
		s = 1
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + s
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
		aM = e + s
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aL)
		bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU + s
		bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV + s
		bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
		aN = bW - s
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
		t = aN
		T = aL
		U = aM
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16981018
	if y != 0 {
		goto W
	}
	aK = 16863656
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	c9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	da = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	bT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	i = e
	goto a
W:
	aK = 16866159
	goto X
v:
	aO = bX
	goto w
x:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(B == 1) != 0 {
		goto Y
	}
	D = t
Z:
	b1 = m.G1
	if b1 == 0 {
		goto aa
	}
	aQ = D
ab:
	aR = aQ
	goto y
Y:
	V = 1
	m.StepsLeft = d - 1
	bZ = Fn1047(m, b, V)
	a = m.M
	d = m.StepsLeft
	b0 = m.G1
	if b0 == V {
		aw = t
		ax = T
		ay = U
		az = z
		aA = A
		aB = V
		goto c
	}
	D = bZ
	goto Z
aa:
	aP = base.B2i32(D == 0)
	if D == 0 {
		i = aP
		goto a
	}
	aQ = aP
	goto ab
z:
	g = c + 8
	l = c + 12
	E = b + 112
	goto A
B:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((v-48)&255) < 10 {
		goto d
	}
	if uint32((v&223-65)&255) < 26 {
		goto d
	}
	switch v - 33 {
	case 0:
		I = u
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		au = u
		goto f
	case 12:
		goto d
	default:
	}
	if v != 95 {
		au = u
		goto f
	}
d:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(b4) <= uint32(b5+5) {
		goto ac
	}
	o = u
	ad = v
ad:
	if base.I32_extend8_s(ad) < 0 {
		goto ae
	}
	ag = o
af:
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + a2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah + a2
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cl)
	ai = ah
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm + aj
	cn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn + aj
	co = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = co - aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	if H != 0 {
		W = H
		X = ai
		goto e
	}
	ak = H
	al = ai
	goto C
ac:
	F = c + 4
	Y = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	aS = (b6 - Z) << (uint(Y) % 32)
	if uint32(aS) <= uint32(Y) {
		goto ah
	}
	aa = aS
ai:
	if Z != 0 {
		goto aj
	}
	m.StepsLeft = d - 1
	b8 = Fn12589(m, aa)
	a = m.M
	d = m.StepsLeft
	n = b8
ak:
	if n == 0 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = b9 - aT
	if ab != 0 {
		goto am
	}
an:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + (ca - aT)
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n + (cb-cc)<<(uint(aU)%32)
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	ac = aU
ao:
	cd = base.B2i32(ac == 0)
	if ac == 0 {
		bg = cd
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	o = aV
	ad = ce
	goto ad
ah:
	aa = Y
	goto ai
aj:
	m.StepsLeft = d - 1
	b7 = Fn12595(m, Z, aa)
	a = m.M
	d = m.StepsLeft
	n = b7
	goto ak
al:
	ac = 0
	goto ao
am:
	base.MemoryFill(m, n+ab, int32(0), ab)
	goto an
ae:
	G = ad & 255
	if G&224 != 192 {
		goto ap
	}
	af = o
aq:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af + a0
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1 + a0
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = ck
	goto af
ap:
	if G&240 != 224 {
		goto ar
	}
	ae = o
as:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae + aY
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ + aY
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = ci
	goto aq
ar:
	if G&248 != 240 {
		ai = G
		goto ag
	}
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o + aW
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX + aW
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = cg
	goto as
D:
	a3 = 1
	m.StepsLeft = d - 1
	cq = Fn1047(m, b, a3)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == a3 {
		aw = ak
		ax = al
		ay = g
		az = l
		aA = E
		aB = 2
		goto c
	}
	w = cq
	goto E
F:
	a4 = cs
	goto G
I:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cw+5) < uint32(cv) {
		K = I
		goto g
	}
	J = c + 4
	am = 1
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = (cx - an) << (uint(am) % 32)
	if uint32(a5) <= uint32(am) {
		goto at
	}
	ao = a5
au:
	if an != 0 {
		goto av
	}
	m.StepsLeft = d - 1
	cz = Fn12589(m, ao)
	a = m.M
	d = m.StepsLeft
	p = cz
aw:
	if p == 0 {
		goto ax
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = cA - a6
	if ap != 0 {
		goto ay
	}
az:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p + (cB - a6)
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p + (cC-cD)<<(uint(a7)%32)
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	a8 = a7
aA:
	if a8 == 0 {
		goto aB
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 0 <= a9 {
		K = q
		goto g
	}
	aq = a9 & 255
	if aq&224 != 192 {
		goto aC
	}
	as = q
aD:
	be = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as + be
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf + be
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = cJ
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K + 1
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(cL)
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM + at
	cN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cN + at
	cO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO - at
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = cP
	goto b
at:
	ao = am
	goto au
av:
	m.StepsLeft = d - 1
	cy = Fn12595(m, an, ao)
	a = m.M
	d = m.StepsLeft
	p = cy
	goto aw
ax:
	a8 = 0
	goto aA
ay:
	base.MemoryFill(m, p+ap, int32(0), ap)
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = I
	goto a
aC:
	if aq&240 != 224 {
		goto aF
	}
	ar = q
aG:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar + bc
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd + bc
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	as = cH
	goto aD
aF:
	if aq&248 != 240 {
		goto aE
	}
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + ba
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb + ba
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ar = cF
	goto aG
J:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 0 {
		L = x
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cR == 33 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16866129
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16981018
	db = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	cT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	dc = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	cU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU
	i = x
	goto a
aH:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if cS == 0 {
		L = x
		goto b
	}
	goto aI
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = av
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto O
P:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bh != 0 {
		goto aJ
	}
aK:
	bj = 0
	goto S
aJ:
	m.StepsLeft = d - 1
	Fn12592(m, bh)
	a = m.M
	d = m.StepsLeft
	goto aK
Q:
	bi = b
	goto R
T:
	m.G0 = c + 16
	m.StepsLeft = d
	return bj
}
func Fn1365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bO, bP, bQ, bR, bS, e, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b, z, k, C, q, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, b6, b7, b8, b9, ca, cb, cc, D, cd, aS, aT, d, aU, r, l int32
	var aV, ab, ac, j, ad, ce, cf, A, cg, aW, ch, aX, aY, ci, cj, E int32
	var ck, ae, af, ag, ah, F, cl, s, n, cm, G, cn, co, aZ, a0, ai int32
	var a1, aj, a2, H, cp, cq, I, ak, al, a3, am, a4, B, t, an, ao int32
	var J, K, L, cr, ap, cs, ct, N, cu, a5, cv, a6, a7, O, a8, a9 int32
	var cw, ba, aq, P, bb, Q, ar, cx, cy, cz, bc, bd, R, S, be, cA int32
	var bf, bg, cB, bh, bi, bj, bk, u, bl, o, as, at, cC, bm, T, U int32
	var cD, V, cE, cF, cG, cH, W, cI, X, h, cJ, bn, cK, bo, cL, cM int32
	var bp, cN, cO, cP, cQ, au, cR, av, bq, aw, cS, cT, v, cU, br, ax int32
	var cV, cW, cX, bs, bt, g, Y, bu, Z, cY, cZ, p, c0, bv, bw, c1 int32
	var bx, by, c2, bz, bA, ay, c3, c4, bB, c5, c6, az, aA, c7, c8, c9 int32
	var bC, bD, da, db, aB, aC, aD, bE, bF, dc, dd, bG, w, x, y, bH int32
	var de, bI, bJ, bK, aa, bL, bM, bN, aE, aF, aG, aH, aI, aJ, df, dg int32
	var dh, di, dj, dk, f, dl, dm, dn int32
	var do, dp, dq, dr int64
	i = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	b = l0
	z = l1
	k = l2
	C = l3
	q = l4
	aK = i
	aL = i
	aM = i
	aN = i
	aO = i
	aP = i
	aQ = i
	aR = i
l:
	b6 = m.G1
	if b6 == 2 {
		goto m
	}
	D = i
n:
	cd = m.G1
	if cd == 0 {
		goto o
	}
	aT = aK
	d = aN
	aU = aO
	r = aQ
	l = aR
p:
	aV = aT
	ab = aL
	ac = aM
	j = aU
	ad = aP
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ce = m.G1
	if ce == 0 {
		goto r
	}
	A = aV
s:
	cg = m.G1
	if A != 0 {
		goto t
	}
	aW = 1
u:
	if aW == 0 {
		ae = A
		goto f
	}
	ch = m.G1
	aX = 0
	if base.B2i32(ch == aX)|base.B2i32(D == aX) != 0 {
		goto v
	}
	E = A
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	ae = E
f:
	af = ae
	ag = ab
	ah = ac
	F = ad
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = m.G1
	if cl == 0 {
		goto y
	}
	ao = af
	J = ag
	K = ah
	L = F
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	N = ao
B:
	cu = m.G1
	if N != 0 {
		goto C
	}
	a5 = 1
D:
	if a5 == 0 {
		af = N
		ag = J
		ah = K
		F = L
		goto g
	}
	cv = m.G1
	if cv == 0 {
		goto E
	}
	a6 = N
	a7 = J
	O = K
	a8 = L
F:
	if j < O {
		goto G
	}
	a9 = j
H:
	cw = m.G1
	if cw != 0 {
		goto I
	}
	ba = a9
J:
	aq = a6
	P = a7
	bb = O
	Q = a8
	ar = ba
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	bc = aq
	bd = P
	R = bb
	S = ar
	be = Q
M:
	cA = m.G1
	if cA != 0 {
		goto N
	}
	if S < R {
		goto O
	}
	bf = S
P:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = bf
	bj = cB
	bk = 0
Q:
	u = bh
	bl = bd
	o = bi
	as = bj
	at = bk
R:
	cC = m.G1
	if cC == 0 {
		goto S
	}
	T = bl
	U = as
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	X = u
	h = U
V:
	cJ = m.G1
	if X != 0 {
		goto W
	}
	bn = 1
X:
	if bn == 0 {
		goto h
	}
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(D == 2) != 0 {
		goto Y
	}
	bp = X
Z:
	cN = m.G1
	if cN == 0 {
		goto aa
	}
h:
	cO = m.G1
	if cO == 0 {
		goto ab
	}
a:
	de = m.G1
	if de == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 52
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bT
	z = b5
	k = bU
	C = bV
	q = bW
	aK = bX
	aL = bY
	aM = bZ
	aN = b0
	aO = b1
	aP = b2
	aQ = b3
	aR = b4
	goto l
c:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 52
	m.StepsLeft = c
	return 0
m:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aS
	do = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(q))) = do
	aT = aS
	d = k + 8
	aU = 0
	r = b + 112
	l = k + 4
	goto p
r:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A = cf
	goto s
t:
	aW = cg
	goto u
v:
	aY = 1
	m.StepsLeft = c - 1
	ci = Fn1047(m, b, aY)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == aY {
		aE = A
		aF = ab
		aG = ac
		aH = j
		aI = ad
		aJ = 0
		goto c
	}
	E = ci
	goto w
x:
	if E != 0 {
		ae = E
		goto f
	}
	m.StepsLeft = c
	return 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if s != 0 {
		goto ad
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a1 != 32 {
		a6 = ai
		a7 = s
		O = a0
		a8 = a1
		goto F
	}
	aj = ai
	a2 = a0
ae:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2 + H
	cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp + H
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = cq - H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if 0 <= ak {
		B = ak
		t = H
		goto d
	}
	al = ak & 255
	a3 = base.B2i32(al&224 != 192)
	if a3 == 0 {
		B = a3
		t = 2
		goto d
	}
	am = base.B2i32(al&240 != 224)
	if am == 0 {
		B = am
		t = 3
		goto d
	}
	if al&248 == 240 {
		goto af
	}
	a4 = 0
ag:
	B = am
	t = a4
d:
	an = t + aj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if I != 0 {
		af = an
		ag = t
		ah = I
		F = B
		goto g
	}
	ao = an
	J = t
	K = I
	L = B
	goto z
ad:
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cm = base.B2i32(s <= n)
	if s <= n {
		bc = cm
		bd = s
		R = n
		S = j
		be = F
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cn == 32 {
		aj = G
		a2 = n
		goto ae
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if j < n {
		goto ah
	}
	aZ = j
ai:
	aq = G
	P = s
	bb = n
	Q = co
	ar = aZ
	goto K
ah:
	aZ = n
	goto ai
af:
	a4 = 4
	goto ag
A:
	ap = 1
	m.StepsLeft = c - 1
	cs = Fn1047(m, b, ap)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == ap {
		aE = ao
		aF = J
		aG = K
		aH = j
		aI = L
		aJ = ap
		goto c
	}
	N = cs
	goto B
C:
	a5 = cu
	goto D
E:
	m.StepsLeft = c
	return 0
G:
	a9 = O
	goto H
I:
	ba = j
	goto J
L:
	if Q&255 != 9 {
		u = aq
		bl = P
		o = ar
		as = Q
		at = base.B2i32(P == 0)
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831820
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16898621
	dp = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	cy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	dq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	m.StepsLeft = c
	return 0
N:
	bh = bc
	bi = S
	bj = be
	bk = R
	goto Q
O:
	bf = R
	goto P
S:
	bm = as & 255
	T = bm
	U = bm - 10
	goto T
U:
	switch U {
	case 0, 3:
		W = U
		goto e
	case 1, 2:
		goto a
	default:
	}
	V = base.B2i32(T == 226)
	if V == 0 {
		goto aj
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cF != 128 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if cG == 168 {
		W = V
		goto e
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if cH != 169 {
		goto a
	}
	W = V
e:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = base.B2i32(1 < uint32(cI))
	h = W
	goto V
aj:
	if T != 194 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cE == 133 {
		W = V
		goto e
	}
	goto a
W:
	bn = cJ
	goto X
Y:
	bo = 2
	m.StepsLeft = c - 1
	cL = Fn1047(m, b, bo)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aE = X
		aF = T
		aG = at
		aH = o
		aI = h
		aJ = bo
		goto c
	}
	bp = cL
	goto Z
aa:
	if bp != 0 {
		goto h
	}
	m.StepsLeft = c
	return 0
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cQ+5) < uint32(cP) {
		goto ak
	}
	au = 1
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = (cR - av) << (uint(au) % 32)
	if uint32(bq) <= uint32(au) {
		goto al
	}
	aw = bq
am:
	if av != 0 {
		goto an
	}
	m.StepsLeft = c - 1
	cT = Fn12589(m, aw)
	a = m.M
	c = m.StepsLeft
	v = cT
ao:
	if v == 0 {
		goto ap
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = cU - br
	if ax != 0 {
		goto aq
	}
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + (cV - br)
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = v + (cW-cX)<<(uint(bs)%32)
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	bt = bs
as:
	if bt == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		m.StepsLeft = c
		return 0
	}
ak:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bu = Y - 10
	switch bu {
	case 0:
		goto at
	case 1, 2:
		w = g
		x = bu
		y = h
		goto b
	case 3:
		goto au
	default:
	}
	Z = base.B2i32(Y == 194)
	if Y == 194 {
		goto av
	}
	if Y != 226 {
		w = g
		x = Z
		y = h
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cY != 128 {
		w = g
		x = Z
		y = h
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cZ&254 != 168 {
		w = g
		x = Z
		y = h
		goto b
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g + p
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + p
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(c0)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw + p
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + p
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(c1)
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by + p
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = bz + p
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(c2)
	aB = bA
	aC = p
i:
	aD = aC
	bE = aB
	bF = -1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG + bF
	w = bG
	x = aD
	y = bE
b:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bH
	dr = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dr
	aV = bH
	ab = w
	ac = x
	j = o
	ad = y
	goto q
al:
	aw = au
	goto am
an:
	m.StepsLeft = c - 1
	cS = Fn12595(m, av, aw)
	a = m.M
	c = m.StepsLeft
	v = cS
	goto ao
ap:
	bt = 0
	goto as
aq:
	base.MemoryFill(m, v+ax, int32(0), ax)
	goto ar
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c9 != 133 {
		w = g
		x = Z
		y = h
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + bD
	da = 10
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db + 2
	aB = h
	aC = bD
	goto i
j:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az + aA
	c7 = 10
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c8 + aA
	aB = h
	aC = aA
	goto i
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	az = c6
	goto j
au:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c3 != 10 {
		az = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
	c4 = 10
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(c4)
	bB = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5 + bB
	aD = bB
	bE = h
	bF = -2
	goto aw
ac:
	if at == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	bI = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bK = bJ + bI
	if bK < o {
		goto ay
	}
	aa = bK
az:
	if base.B2i32(bJ < o)&base.B2i32(0 < aa) != 0 {
		goto aA
	}
	bL = 1
	if aa <= bL {
		goto aB
	}
	bM = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	bN = 1
aD:
	m.StepsLeft = c
	return bN
ax:
	m.StepsLeft = c
	return 1
ay:
	aa = o
	goto az
aA:
	bN = bI
	goto aD
aB:
	bM = bL
	goto aC
}
func Fn1687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, K, bH, C, bI, aa, bJ, bK, bL, bM, bN, bO, ab, ac, D, bP int32
	var ad, L, bQ, ae, N, bR, af, ag, ah, E, ai, aj, l, ak, bS, bT int32
	var bU, bV, F, n, al, s, t, G, am, bW, bX, bY, bZ, b0, b1, y int32
	var o, an, ao, b2, p, b3, ap, aq, b4, b5, ar, as, b6, b7, at, au int32
	var b8, b9, av, aw, ca, cb, ax, ay, cc, cd, az, aA, ce, cf, aB, aC int32
	var cg, ch, q, aD, z, ci, cj, r, u, v, aE, aF, H, O, ck, P int32
	var aG, A, cl, cm, cn, Q, aH, co, cp, aI, cq, aJ, cr, aK, cs, ct int32
	var R, aL, cu, aM, cv, cw, cx, B, aN, aO, aP, cy, aQ, cz, cA, cB int32
	var cC, cD, cE, cF, cG, w, S, aR, I, cH, T, aS, cI, U, aT, cJ int32
	var cK, aU, aV, x, cL, aW, aX, cM, aY, cN, aZ, cO, cP, cQ, cR, a0 int32
	var cS, cT, cU, V, cV, a1, a2, cW, cX, cY, W, a3, X, cZ, a4, c0 int32
	var i, c, a5, a6, a7, c1, c2, a8, c3, c4, a9, ba, c5, c6, c7, c8 int32
	var bb, bc, bd, f, c9, da, db, dc, dd, de, be, df, dg, dh, bf, J int32
	var bg, bh, Y, di, bi, dj, j, d, bj, bk, bl, dk, dl, bm, dm, dn int32
	var bn, bo, do, dp, dq, dr, bp, bq, br, g, ds, dt, du, dv, dw, dx int32
	var bs, dy, dz, dA, bt, dB, bu, Z, dC, bv, dD, k, e, bw, bx, by int32
	var dE, dF, bz, dG, dH, bA, bB, dI, dJ, dK, dL, bC, bD, bE, h, dM int32
	var dN, dO, dP, dQ, dR, bF, dS, dT, dU int32
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bG) <= 261 {
		goto l
	}
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C+2))))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = bK & int32(int64(bM)^int64(bN<<(uint(bO)%32)))
	ac = bJ + ab<<(uint(aa)%32)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(bH+C&bI<<(uint(aa)%32)))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ab
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(C)
	if D == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bP-262) < uint32(C-D) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(L) < uint32(bQ) {
		goto n
	}
	ae = int32(uint32(ad) >> 2)
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = N - bR + 262
	if uint32(af) <= uint32(N) {
		goto p
	}
	ag = 0
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ah) < uint32(E) {
		goto r
	}
	ai = E
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = aj + N
	ak = L + l
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = D
	n = L
	al = ae
	s = bS
	t = bT
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + aj
	am = G + n
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bW != s {
		r = n
		u = s
		v = t
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(am-1))))
	if bX != t {
		r = n
		u = s
		v = t
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bY != bZ {
		r = n
		u = s
		v = t
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if b0 != b1 {
		r = n
		u = s
		v = t
		goto b
	}
	y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l + y
	an = 3
	ao = o + an
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	p = y + G
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+an))))
	if b2 != b3 {
		q = ao
		goto a
	}
	ap = 4
	aq = o + ap
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ap))))
	if b4 != b5 {
		q = aq
		goto a
	}
	ar = 5
	as = o + ar
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ar))))
	if b6 != b7 {
		q = as
		goto a
	}
	at = 6
	au = o + at
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+at))))
	if b8 != b9 {
		q = au
		goto a
	}
	av = 7
	aw = o + av
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+av))))
	if ca != cb {
		q = aw
		goto a
	}
	ax = 8
	ay = o + ax
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p+ax))))
	if cc != cd {
		q = ay
		goto a
	}
	az = 9
	aA = o + az
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+az))))
	if ce != cf {
		q = aA
		goto a
	}
	aB = y + 8
	aC = 10
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o+aC))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p+aC))))
	if cg == ch {
		goto v
	}
w:
	q = aB + l + 2
a:
	aD = q - (l + 258)
	z = aD + 258
	if z <= n {
		r = n
		u = s
		v = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = F
	if ai <= z {
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(z+l))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aD+l+257))))
	r = z
	u = ci
	v = cj
b:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bV+F&bU<<1))))
	if uint32(aE) <= uint32(ag) {
		H = r
		goto e
	}
	aF = al - 1
	if aF != 0 {
		F = aE
		n = r
		al = aF
		s = u
		t = v
		goto t
	}
	H = r
e:
	if uint32(H) < uint32(E) {
		goto y
	}
	O = E
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	P = O
A:
	if 3 <= uint32(P) {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cK))))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aV + x
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+cL))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aX + x
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(aX+cM))) = uint8(aW)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aY + x
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(aY+cN))) = uint8(aU)
	aZ = l0 + 148 + aU<<2
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cP = cO + x
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cQ - x
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a0 = cR + x
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a0
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if cS != cT {
		goto c
	}
	W = a0
f:
	a3 = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a3 <= X {
		goto C
	}
	a4 = a3
D:
	m.StepsLeft = b - 1
	Fn1707(m, l0, a4, W-X, 0)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if a5 == 16 {
		goto E
	}
	if a5 < 8 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(ba+c5))) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	bb = c8 - 8
G:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = bb
F:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(bc) < uint32(bd) {
		goto H
	}
	f = bd
I:
	if f == 0 {
		goto g
	}
	if f != 0 {
		goto J
	}
K:
	db = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = db + f
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dc + f
	dd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dd + f
	de = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = de - f
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be - f
	if be != f {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
g:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	if dh != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
L:
	bf = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bf) <= uint32(J) {
		goto M
	}
	bg = J
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = bg
	if l1 == 4 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if dB == 0 {
		goto h
	}
	bu = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bu <= Z {
		goto P
	}
	bv = bu
Q:
	m.StepsLeft = b - 1
	Fn1707(m, l0, bv, J-Z, 0)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dD
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if bw == 16 {
		goto R
	}
	if bw < 8 {
		goto S
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bB + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bB+dI))) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	bC = dL - 8
T:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = bC
S:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(bD) < uint32(bE) {
		goto U
	}
	h = bE
V:
	if h == 0 {
		goto i
	}
	if h != 0 {
		goto W
	}
X:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dO + h
	dP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dP + h
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dQ + h
	dR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dR - h
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bF - h
	if bF != h {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dS
i:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if dU != 0 {
		goto h
	}
	m.StepsLeft = b
	return 0
d:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	P = ck
	goto A
l:
	m.StepsLeft = b - 1
	Fn1678(m, l0)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto Y
	}
	if !(262 <= uint32(K)) {
		m.StepsLeft = b
		return 0
	}
Y:
	if K == 0 {
		goto L
	}
	if uint32(K) < 3 {
		goto d
	}
	goto m
n:
	ae = ad
	goto o
p:
	ag = af
	goto q
r:
	ai = ah
	goto s
v:
	if uint32(y+2) < 250 {
		y = aB
		goto u
	}
	goto w
x:
	H = z
	goto e
y:
	O = H
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = cU + B
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = V
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = cV + V
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a2
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cW & int32(int64(cX)^int64(a2<<(uint(cY)%32)))
	if aO != aP {
		goto c
	}
	W = V
	goto f
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aG + A
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = cm - cn
	*(*uint8)(unsafe.Add(a, uint32(aG+cl))) = uint8(Q)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aH + A
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	cp = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aH+co))) = uint8(cp)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aI + A
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	aJ = P - 3
	*(*uint8)(unsafe.Add(a, uint32(aI+cq))) = uint8(aJ)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&255)+uint32(_consts[7]))))
	aK = l0 + 1176 + cr<<2
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	ct = cs + A
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(ct)
	R = (Q - A) & 65535
	if uint32(R) < 256 {
		goto Z
	}
	aL = int32(uint32(R)>>7) + 19313280
aa:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = l0 + 2440 + cu<<2
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	cw = cv + 1
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aN = cx - B
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(cy) < uint32(B) {
		goto j
	}
	if uint32(aN) < 3 {
		goto j
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B - aQ
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = cz + aQ
	S = B - 2
	aR = cA
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	I = 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w+cF+2))))
	T = int32(int64(cH)^int64(aR<<(uint(cG)%32))) & cE
	aS = cD + T<<(uint(I)%32)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(cC+w&cB<<(uint(I)%32)))) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = T
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(w)
	U = w + I
	aT = S - I
	if aT != -1 {
		w = U
		S = aT
		aR = T
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	if aO != aP {
		goto c
	}
	W = U
	goto f
Z:
	aL = R + 19313024
	goto aa
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a4 = cZ + X
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6 + a7
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(a6+c1))) = uint8(c2)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 + a7
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(a8+c3))) = uint8(c4)
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint16(a9)
	bb = a9
	goto G
H:
	f = bc
	goto I
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, c9, da, f)
	goto K
M:
	bg = bf
	goto N
O:
	bh = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bh <= Y {
		goto ac
	}
	bi = bh
ad:
	m.StepsLeft = b - 1
	Fn1707(m, l0, bi, J-Y, 1)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dj
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if bj == 16 {
		goto ae
	}
	if bj < 8 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bo + 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bo+do))) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = uint16(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	bp = dr - 8
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))) = bp
af:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bq) < uint32(br) {
		goto ah
	}
	g = br
ai:
	if g == 0 {
		goto k
	}
	if g != 0 {
		goto aj
	}
ak:
	du = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = du + g
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dv + g
	dw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dw + g
	dx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dx - g
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bs - g
	if bs != g {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dy
k:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	if dA != 0 {
		goto al
	}
	bt = 2
am:
	m.StepsLeft = b
	return bt
ac:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = di + Y
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bk + bl
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bk+dk))) = uint8(dl)
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bm + bl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(bm+dm))) = uint8(dn)
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = uint16(bn)
	bp = bn
	goto ag
ah:
	g = bq
	goto ai
aj:
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ds, dt, g)
	goto ak
al:
	bt = 3
	goto am
h:
	m.StepsLeft = b
	return 1
P:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = dC + Z
	goto Q
R:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx + by
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bx+dE))) = uint8(dF)
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz + by
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(bz+dG))) = uint8(dH)
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = uint16(bA)
	bC = bA
	goto T
U:
	h = bD
	goto V
W:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, dM, dN, h)
	goto X
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cl, cm, cn, co, cp, t, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, y, f, i, bh, bi, Y, bj, aJ, Z, aa, cA, cB, cC, cD, cE int32
	var cF, cG, g, cH, cI, bk, bl, H, aK, u, cJ, bm, cK, bn, bo, bp int32
	var cL, ab, ac, cM, bq, cN, cO, ad, cP, br, bs, aL, cQ, bt, bu, bv int32
	var bw, bx, D, A, aM, d, v, e, cR, by, cS, I, B, E, cT, bz int32
	var bA, cU, bB, bC, aN, ae, af, bD, h, cV, J, bE, aO, aP, aQ, cW int32
	var bF, cX, cY, bG, bH, cZ, bI, c0, ag, aR, bJ, bK, c, K, ah, L int32
	var w, c1, bL, c2, c3, C, c4, c5, ai, c6, aj, ak, c7, c8, c9, bM int32
	var bN, al, da, db, am, dc, an, dd, de, df, dg, dh, di, bO, dj, dk int32
	var ao, aS, dl, dm, dn, do, dp, dq, dr, ds, bP, bQ, dt, du, bR, dv int32
	var dw, dx, dy, dz, dA, dB, bS, dC, dD, dE, bT, dF, N, dG, dH, dI int32
	var dJ, dK, dL, ap, aq, ar, dM, dN, dO, aT, dP, dQ, as, at, au, av int32
	var dR, dS, aw, dT, aU, dU, dV, dW, dX, dY, ax, dZ, d0, d1, d2, aV int32
	var ay, bU, bV, d3, d4, d5, d6, d7, d8, d9, bW, ea, eb, aW, bX, aX int32
	var aY, ec, bY, bZ, ed, ee, b0, ef, eg, eh, ei, ej, ek, el, az, em int32
	var en, eo, b1, ep, aZ, eq, aA, er, b2, a0, es, a1, b3, et, eu, ev int32
	var ew, ex, F, ey, ez, eA, eB, eC, eD, a2, a3, a4, a5, O, b4, eE int32
	var eF, eG, eH, eI, eJ, eK, b5, eL, eM, a6, a7, eN, b6, eO, eP, b7 int32
	var eQ, eR, eS, eT, eU, eV, eW, G, eX, eY, eZ, b8, e0, b9, ca, e1 int32
	var P, aB, aC, aD, aE, aF, aG, aH, e2, e3, e4, e5, e6, e7, a8, e8 int32
	var e9, fa, aI, a9, ba, fb, fc, fd, fe, ff, fg, fh, bb, fi, cb, fj int32
	var fk, bc, fl, cc, fm, fn, cd, ce, fo, fp, fq, fr, fs, ft, bd, fu int32
	var fv, fw, fx, fy, Q, R, S, T, U, V, W, X, fz, fA, fB, be int32
	var cf, bf, cg, ch, ci, cj, ck, fC, fD, bg, fE, fF, fG, j, k, l int32
	var n, o, p, q, r, s, fH, fI, fJ, fK, fL, fM, x, fN, fO, fP int32
	z = 0
	cl = m.G1
	if cl == 2 {
		goto i
	}
	y = l0
	f = l1
	i = l2
	bh = z
	bi = z
	Y = z
	bj = z
	aJ = z
	Z = z
	aa = z
j:
	cA = m.G1
	if cA == 2 {
		goto k
	}
	g = z
l:
	cH = m.G1
	if cH == 0 {
		goto m
	}
	H = bh
	aK = bi
	u = bj
n:
	cJ = m.G1
	if cJ == 0 {
		goto o
	}
	ab = aK
	ac = aJ
p:
	cM = m.G1
	bq = 0
	if base.B2i32(cM == bq)|base.B2i32(g == bq) != 0 {
		goto q
	}
	ad = Y
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	bt = y
	bu = H
	bv = ab
	bw = ac
	bx = Z
t:
	D = bt
	A = bu
	aM = bv
	d = ad
	v = bw
	e = bx
c:
	cR = m.G1
	if cR == 0 {
		goto u
	}
	aN = D
	ae = f
	af = A
	bD = aM
	h = aa
v:
	cV = m.G1
	if cV == 0 {
		goto w
	}
	aP = aN
	aQ = bD
x:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	bG = aP
	bH = aQ
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	c = bG
	K = ae
	ah = af
	L = bH
	w = v
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	C = ah
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	ai = K
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	aj = ai
	ak = L
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	bM = aj
L:
	bN = bM
	al = ak
M:
	da = m.G1
	if da == 0 {
		goto N
	}
	am = bN
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	an = am
Q:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	N = d
S:
	dG = m.G1
	if dG == 0 {
		goto T
	}
	ap = an
	aq = C
	ar = al
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	aT = ap
W:
	dP = m.G1
	if dP == 0 {
		goto X
	}
Y:
	as = aT
	at = aq
	au = ar
	av = N
Z:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	aw = c
ab:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	aZ = aw
ad:
	eq = m.G1
	if eq != 0 {
		goto ae
	}
	aA = base.B2i32(aZ == 0)
af:
	er = m.G1
	if er == 0 {
		goto ag
	}
	a0 = aA
ah:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
	b9 = a0
aj:
	ca = b9
ak:
	e1 = m.G1
	if e1 == 0 {
		goto al
	}
	P = ca
	aB = as
	aC = at
	aD = au
	aE = av
	aF = w
	aG = e
	aH = h
d:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
an:
	fy = m.G1
	if fy == 0 {
		goto ao
	}
	Q = P
	R = aB
	S = aC
	T = aD
	U = aE
	V = aF
	W = aG
	X = aH
b:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 9) != 0 {
		goto ap
	}
aq:
	fB = m.G1
	if fB == 0 {
		goto ar
	}
	be = Q
	cf = R
	bf = S
	cg = T
	ch = U
	ci = V
	cj = W
	ck = X
as:
	fC = m.G1
	if fC == 0 {
		goto at
	}
	bg = be
au:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
aw:
	fG = m.G1
	if fG == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 40
	cp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	y = cq
	f = cz
	i = cr
	bh = cs
	bi = ct
	Y = cu
	bj = cv
	aJ = cw
	Z = cx
	aa = cy
	goto j
a:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = s
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 40
	m.StepsLeft = b
	return 0
k:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	g = cG
	goto l
m:
	cI = m.G0
	bk = cI - 16
	m.G0 = bk
	bl = 1
	H = bl
	aK = base.B2i32(bl < y)
	u = bk
	goto n
o:
	if aK != 0 {
		bp = 2
		cL = *(*int32)(unsafe.Add(a, uint32(y<<(uint(bp)%32)+f-4)))
		ab = cL
		ac = bp
		goto p
	}
	bm = base.B2i32(y != 1)
	if y != 1 {
		P = y
		aB = f
		aC = H
		aD = bm
		aE = Y
		aF = aJ
		aG = Z
		aH = aa
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = 1
	bo = 2
	D = bn
	A = bn
	aM = bm
	d = bo
	v = bo
	e = cK
	goto c
q:
	m.StepsLeft = b - 1
	cN = Fn7539(m, ab, 8, 16858344, 16857859)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = y
		k = f
		l = H
		n = ab
		o = Y
		p = ac
		q = Z
		r = aa
		s = 0
		goto a
	}
	ad = cN
	goto r
s:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	bs = y - base.B2i32(ad != 2)
	aL = base.B2i32(bs != 1)
	if aL != 0 {
		cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
		bt = bs
		bu = 2
		bv = aL
		bw = cQ
		bx = br
		goto t
	}
	D = 1
	A = H
	aM = aL
	d = ad
	v = ac
	e = br
	goto c
u:
	if uint32(D) <= uint32(A) {
		goto ay
	}
	by = A << 2
	cS = *(*int32)(unsafe.Add(a, uint32(by+f)))
	I = by
	B = A + 1
	E = cS
az:
	if D != B {
		P = D
		aB = f
		aC = I
		aD = B
		aE = d
		aF = v
		aG = e
		aH = E
		goto d
	}
	cT = base.B2i32(i == 0)
	if i == 0 {
		Q = cT
		R = f
		S = I
		T = B
		U = d
		V = v
		W = e
		X = E
		goto b
	}
	bz = i & 3
	if bz != 0 {
		Q = bz
		R = f
		S = I
		T = B
		U = d
		V = v
		W = e
		X = E
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	cU = base.B2i32(bA&31 != 12)
	if bA&31 != 12 {
		Q = cU
		R = f
		S = I
		T = B
		U = d
		V = v
		W = e
		X = E
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bC = bB & -2
	aN = bC
	ae = bC
	af = bB
	bD = B
	h = E
	goto v
ay:
	I = A
	B = A
	E = 2
	goto az
w:
	J = aN
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = base.B2i32(J == 19315888)
	if J == 19315888 {
		bG = J
		bH = bE
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if aO != 0 {
		J = aO
		goto aA
	}
	aP = aO
	aQ = bE
	goto x
y:
	m.StepsLeft = b - 1
	Fn4999(m, ae, 19315888)
	a = m.M
	b = m.StepsLeft
	bF = 1
	cX = m.G1
	if cX == bF {
		j = aP
		k = ae
		l = af
		n = aQ
		o = d
		p = v
		q = e
		r = h
		s = bF
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bI = i + 20
	if af&1 == 0 {
		goto aB
	}
	ag = bI
aC:
	if v == 2 {
		goto aD
	}
	aR = v >> 1
aE:
	*(*int32)(unsafe.Add(a, uint32(ag)+84)) = aR
	bJ = h >> 1
	if h != 2 {
		goto aF
	}
	bK = 0
aG:
	c = ag
	K = bK
	ah = aR
	L = bJ
	w = ag + 20
	goto D
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	ag = c0
	goto aC
aD:
	aR = -1
	goto aE
aF:
	bK = bJ
	goto aG
E:
	bL = 8
	m.StepsLeft = b - 1
	c2 = Fn1673(m, w, ah, bL, -15, bL, K, 16950614, 56)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = c
		k = K
		l = ah
		n = L
		o = d
		p = w
		q = e
		r = h
		s = 2
		goto a
	}
	C = c2
	goto F
G:
	if C != 0 {
		be = c
		cf = K
		bf = C
		cg = L
		ch = d
		ci = w
		cj = e
		ck = h
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 | 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	ai = base.B2i32(d == 2)
	goto H
I:
	if ai != 0 {
		bN = ai
		al = L
		goto M
	}
	aj = c + 136
	ak = c + 132
	goto J
K:
	m.StepsLeft = b - 1
	c8 = Fn6235(m, d, ak, aj, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = c
		k = aj
		l = C
		n = ak
		o = d
		p = w
		q = e
		r = h
		s = 3
		goto a
	}
	bM = c8
	goto L
N:
	db = *(*int32)(unsafe.Add(a, uint32(c)+136))
	am = base.B2i32(db == 0)
	goto O
P:
	if am != 0 {
		as = am
		at = C
		au = al
		av = d
		goto Z
	}
	an = u + 12
	goto Q
R:
	de = m.G1
	if de == 2 {
		goto aH
	}
	ao = d
	aS = an
aI:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto aJ
	}
	bP = 0
aK:
	if base.B2i32(dl == 0)|base.B2i32(bP == 0) != 0 {
		goto aL
	}
	bR = ao
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	if dF == 1 {
		j = c
		k = an
		l = C
		n = al
		o = d
		p = w
		q = e
		r = h
		s = 4
		goto a
	}
	N = bT
	goto S
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bO)))
	dk = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ao = dj
	aS = dk
	goto aI
aO:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bQ
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ao
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aS
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	bT = 0
	goto e
aJ:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bP = ds
	goto aK
aL:
	bQ = 0
	m.StepsLeft = b - 1
	dt = Fn10381(m, ao, aS, bQ)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aO
	}
	bR = dt
	goto aM
aN:
	bT = bR
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = N
	dH = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ap = dL
	aq = dI
	ar = dK
	goto U
V:
	m.StepsLeft = b - 1
	dN = Fn10383(m, aq, ar, N, ap)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		j = c
		k = ap
		l = aq
		n = ar
		o = N
		p = w
		q = e
		r = h
		s = 5
		goto a
	}
	aT = dN
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aT
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dQ
	goto Y
aa:
	dS = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = dS
	goto ab
ac:
	aU = 0
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	aV = e
	ay = aw
	bU = aU
	bV = aU
aQ:
	d3 = m.G1
	if d3 == 2 {
		goto aR
	}
	bW = aU
aS:
	ea = m.G1
	if ea == 0 {
		goto aT
	}
	aX = bU
	aY = bV
aU:
	ec = m.G1
	bY = 0
	if base.B2i32(ec == bY)|base.B2i32(bW == bY) != 0 {
		goto aV
	}
	b0 = ay
aW:
	ef = m.G1
	if ef == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ep = m.G1
	if ep == 1 {
		j = aw
		k = as
		l = at
		n = au
		o = av
		p = w
		q = e
		r = h
		s = 6
		goto a
	}
	aZ = b1
	goto ad
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aV = dZ
	ay = d0
	bU = d2
	bV = d1
	goto aQ
aY:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bZ
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aV
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aX
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	b1 = 0
	goto f
aR:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bW = d9
	goto aS
aT:
	eb = m.G0
	aW = eb - 16
	m.G0 = aW
	bX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bX
	aX = bX
	aY = aW
	goto aU
aV:
	bZ = 0
	m.StepsLeft = b - 1
	ed = Fn10750(m, aX, aV, ay, bZ)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto aY
	}
	b0 = ed
	goto aW
aX:
	m.G0 = aY + 16
	b1 = b0
	goto f
ae:
	aA = aZ
	goto af
ag:
	if aA != 0 {
		ca = aA
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	a0 = b2
	goto ah
ai:
	a1 = 0
	b3 = 2
	et = m.G1
	if et == b3 {
		goto aZ
	}
	a2 = 1134
	a3 = i
	a4 = a1
	a5 = b3
	O = u
	b4 = a1
a0:
	eE = m.G1
	if eE == 2 {
		goto a1
	}
	b5 = a1
a2:
	eL = m.G1
	if eL == 0 {
		goto a3
	}
	a7 = b4
a4:
	eN = m.G1
	b6 = 0
	if base.B2i32(eN == b6)|base.B2i32(b5 == b6) != 0 {
		goto a5
	}
	b7 = O
a6:
	eQ = m.G1
	if eQ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e0 = m.G1
	if e0 == 1 {
		j = a0
		k = as
		l = at
		n = au
		o = av
		p = w
		q = e
		r = h
		s = 7
		goto a
	}
	b9 = b8
	goto aj
aZ:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 24
	ex = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a2 = ey
	a3 = ez
	a4 = eA
	a5 = eB
	O = eC
	b4 = eD
	goto a0
a8:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = a7
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	b8 = 0
	goto g
a1:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	b5 = eK
	goto a2
a3:
	eM = m.G0
	a6 = eM - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = O
	a7 = a6
	goto a4
a5:
	m.StepsLeft = b - 1
	eO = Fn5170(m, a2, a3, a4, a5, O)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto a8
	}
	b7 = eO
	goto a6
a7:
	m.G0 = a7 + 16
	b8 = b7
	goto g
al:
	m.G0 = u + 16
	m.StepsLeft = b
	return i
am:
	e3 = m.G1
	if e3 == 2 {
		goto a9
	}
	aI = P
	a9 = 1
	ba = 3
ba:
	fb = m.G1
	if fb == 2 {
		goto bb
	}
	bb = 0
bc:
	fi = m.G1
	cb = 0
	if base.B2i32(fi == cb)|base.B2i32(bb == cb) != 0 {
		goto bd
	}
	bc = aI
be:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(bb == 1) != 0 {
		goto bf
	}
bg:
	fn = m.G1
	if fn == 0 {
		goto bh
	}
bi:
	fx = m.G1
	if fx == 1 {
		j = P
		k = aB
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		s = 8
		goto a
	}
	goto an
a9:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	aI = e8
	a9 = e9
	ba = fa
	goto ba
h:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = ce
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ba
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 12
	goto bi
bb:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bb = fh
	goto bc
bd:
	m.StepsLeft = b - 1
	fj = Fn10703(m, aI, a9, ba)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		cd = aI
		ce = 0
		goto h
	}
	bc = fj
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5130(m, bc)
	a = m.M
	b = m.StepsLeft
	cc = 1
	fm = m.G1
	if fm == cc {
		cd = bc
		ce = cc
		goto h
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	Fn5000(m, i, 16879990)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		j = Q
		k = R
		l = S
		n = T
		o = U
		p = V
		q = W
		r = X
		s = 9
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	fD = *(*int32)(unsafe.Add(a, uint32(be)+44))
	bg = fD
	goto au
av:
	m.StepsLeft = b - 1
	Fn1806(m, bf, bg)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		j = bg
		k = cf
		l = bf
		n = cg
		o = ch
		p = ci
		q = cj
		r = ck
		s = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fB, fC, fD, fE, fF, y, fG, fH, fI, fJ, fK, fL, fM, fN, fO int32
	var c, e, cS, at, cT, cU, F, cV, G, fP, fQ, fR, fS, fT, fU, fV int32
	var f, fW, fX, bE, cW, T, d, au, u, fY, cX, U, fZ, q, f0, cY int32
	var bF, f1, f2, f3, f4, f5, av, f6, f7, f8, f9, bG, aw, cZ, c0, ga int32
	var gb, gc, gd, ge, gf, gg, c1, gh, gi, bH, bI, ax, gj, c2, gk, gl int32
	var c3, gm, gn, c4, gp, gq, gr, gs, gt, gu, ay, gv, gw, gx, c5, gy int32
	var az, gz, aA, gA, aB, c6, aC, bJ, gB, bK, gC, gD, gE, gF, gG, aD int32
	var gH, gI, gJ, gK, bL, aE, c7, c8, gL, gM, gN, gO, gP, gQ, gR, c9 int32
	var gS, gT, bM, bN, aF, gU, da, gV, gW, db, gX, gY, dc, gZ, g0, g1 int32
	var g2, g3, g4, aG, g5, g6, g7, dd, de, g8, V, g9, df, dg, W, dh int32
	var ha, di, bO, dj, aH, dk, dl, dm, dn, do, bP, bQ, X, D, hb, dp int32
	var Y, aI, hc, dq, bR, hd, dr, bS, z, aJ, he, hf, aK, hg, bT, hh int32
	var hi, hj, hk, hl, aL, hm, hn, ho, hp, bU, aM, ds, dt, hq, hr, hs int32
	var ht, hu, hv, hw, du, hx, hy, bV, bW, aN, hz, dv, hA, hB, dw, hC int32
	var hD, dx, hE, hF, hG, hH, hI, hJ, aO, hK, hL, hM, dy, hN, aP, hO int32
	var aQ, hP, aR, dz, Z, bX, hQ, bY, hR, hS, hT, hU, hV, aS, hW, hX int32
	var hY, hZ, bZ, aT, dA, dB, h0, h1, h2, h3, h4, h5, h6, dC, h7, h8 int32
	var b0, b1, aU, h9, dD, ia, ib, dE, ic, id, dF, ie, ig, ih, ii, ij int32
	var ik, aV, il, im, in, dG, io, aa, ip, dH, dI, dJ, dK, K, iq, dL int32
	var dM, dN, b2, dO, dP, dQ, aW, aX, A, E, ir, is, aY, ab, it, iu int32
	var iv, b3, iw, aZ, a0, ix, b4, iy, iz, iA, iB, iC, a1, iD, iE, iF int32
	var iG, b5, a2, dR, dS, iH, iI, iJ, iK, iL, iM, iN, dT, iO, iP, b6 int32
	var b7, a3, iQ, dU, iR, iS, dV, iT, iU, dW, iV, iW, iX, iY, iZ, i0 int32
	var a4, i1, i2, i3, dX, i4, H, i5, i6, a5, i7, i8, i9, dY, ja, b8 int32
	var dZ, b9, d0, a6, d1, d2, d3, d4, d5, d6, L, a7, ca, t, cb, r int32
	var jb, d7, ac, s, v, jc, d8, jd, a8, je, jf, jg, jh, ji, a9, jj int32
	var jk, jl, jm, N, d9, cc, ea, jn, jo, jp, jq, jr, js, jt, cd, ju int32
	var ce, ba, eb, cf, jv, ec, bb, jw, ed, ee, ef, jx, eg, eh, bc, cg int32
	var bd, jy, ei, jz, jA, O, jB, ch, be, ci, ej, cj, ck, bf, ek, cl int32
	var el, jC, bg, em, jD, jE, en, jF, eo, jG, ep, eq, er, es, jH, jI int32
	var jJ, jK, jL, jM, bh, jN, jO, jP, cm, jQ, w, jR, jS, bi, x, jT int32
	var jU, jV, et, jW, cn, co, jX, jY, jZ, cp, j0, bj, j1, cq, j2, j3 int32
	var j4, j5, j6, eu, j7, j8, bk, ev, j9, ka, kb, kc, kd, ke, kf, ew int32
	var kg, ex, I, ey, kh, ki, kj, ez, kk, kl, cr, km, eA, kn, ko, kp int32
	var kq, kr, ks, kt, eB, ku, kv, kw, eC, kx, cs, ky, bl, kz, kA, kB int32
	var kC, kD, bm, kE, kF, kG, kH, ad, eD, eE, eF, kI, kJ, kK, kL, kM int32
	var kN, kO, ct, kP, eG, eH, cu, bn, bo, kQ, eI, bp, eJ, kR, kS, P int32
	var ae, kT, eK, kU, kV, eL, eM, cv, eN, kW, eO, kX, kY, eP, cw, eQ int32
	var eR, eS, eT, kZ, k0, k1, k2, k3, k4, bq, k5, k6, k7, k8, k9, la int32
	var af, lb, lc, ld, eU, le, eV, Q, ag, lf, br, lg, eW, lh, li, lj int32
	var lk, ll, bs, lm, ln, lo, lp, bt, cx, cy, cz, lq, lr, ls, lt, lu int32
	var lv, lw, lx, eX, eY, ly, lz, eZ, lA, lB, lC, lD, lE, lF, lG, bu int32
	var lH, lI, lJ, e0, lK, cA, lL, bv, lM, cB, lN, lO, lP, lQ, lR, e1 int32
	var lS, lT, bw, e2, lU, lV, lW, lX, lY, lZ, l2, e3, l3, e4, J, e5 int32
	var l4, l5, l6, e6, l7, l8, cC, l9, e7, ma, mb, mc, md, me, mf, mg int32
	var e8, mh, mi, mj, e9, mk, fa, ml, mm, bx, mn, mo, ah, ai, aj, ak int32
	var al, am, R, an, mp, ao, cD, cE, cF, cG, cH, cI, cJ, mq, by, mr int32
	var ms, mt, mu, mv, bz, mw, mx, my, mz, ap, fb, fc, fd, mA, mB, mC int32
	var mD, mE, mF, mG, cK, mH, fe, ff, cL, bA, bB, mI, fg, bC, fh, mJ int32
	var mK, S, aq, mL, fi, mM, mN, fj, fk, cM, fl, mO, fm, mP, mQ, fn int32
	var cN, fo, fp, fq, fr, mR, mS, mT, mU, mV, mW, bD, mX, mY, mZ, m0 int32
	var m1, m2, cO, m3, cP, m4, m5, m6, m7, m8, fs, m9, na, ar, ft, nb int32
	var nc, nd, ne, nf, ng, nh, cQ, ni, nj, fu, as, fv, nk, nl, fw, nm int32
	var nn, no, np, cR, nq, fx, nr, ns, fy, fz, nt, nu, nv, nw, nx, ny int32
	var fA, nz, nA, nB, nC, nD, g, h, i, j, k, l, n, o, p, nE int32
	var nF, nG, nH, nI, nJ, B, nK, nL, nM int32
	C = 0
	fB = m.G1
	if fB == 2 {
		goto A
	}
	c = l0
	e = l1
	cS = C
	at = C
	cT = C
	cU = C
	F = C
	cV = C
	G = C
B:
	fP = m.G1
	if fP == 2 {
		goto C
	}
	f = C
D:
	fW = m.G1
	if fW == 0 {
		goto E
	}
	T = cS
	d = cT
	au = cU
	u = cV
F:
	fY = m.G1
	if fY == 0 {
		goto G
	}
	q = au
H:
	f0 = m.G1
	cY = 0
	if base.B2i32(f0 == cY)|base.B2i32(f == cY) != 0 {
		goto I
	}
	az = T
J:
	gz = m.G1
	if gz != 0 {
		goto K
	}
	aA = base.B2i32(az != 2)
L:
	gA = m.G1
	if gA == 0 {
		goto M
	}
	aC = az
	bJ = aA
N:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	V = aC
P:
	g9 = m.G1
	if g9 == 0 {
		goto Q
	}
	dg = bJ
R:
	W = V
	dh = dg
S:
	ha = m.G1
	if ha == 0 {
		goto T
	}
	dl = W
	dm = dh
	dn = F
	do = G
U:
	bP = dl
	bQ = dm
	X = dn
	D = do
g:
	hb = m.G1
	if hb == 0 {
		goto V
	}
	z = bP
	aJ = bQ
W:
	he = m.G1
	if he == 0 {
		goto X
	}
	aK = aJ
Y:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(f == 2) != 0 {
		goto Z
	}
	aP = X
aa:
	hO = m.G1
	if hO != 0 {
		goto ab
	}
	aQ = base.B2i32(aP != 2)
ac:
	hP = m.G1
	if hP == 0 {
		goto ad
	}
	Z = aQ
	bX = aP
ae:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
	aa = bX
ag:
	ip = m.G1
	if ip == 0 {
		goto ah
	}
	dI = z
ai:
	dJ = dI
	dK = Z
	K = aa
aj:
	iq = m.G1
	if iq == 0 {
		goto ak
	}
	dO = dJ
	dP = dK
	dQ = D
al:
	aW = dO
	aX = dP
	A = K
	E = dQ
e:
	ir = m.G1
	if ir == 0 {
		goto am
	}
	aY = aW
	ab = aX
an:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(f == 4) != 0 {
		goto ao
	}
ap:
	iv = m.G1
	if iv == 0 {
		goto aq
	}
	aZ = aY
	a0 = ab
ar:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(f == 5) != 0 {
		goto as
	}
	H = aZ
at:
	i5 = m.G1
	if i5 == 0 {
		goto au
	}
	a5 = a0
av:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 6) != 0 {
		goto aw
	}
	dY = q
ax:
	ja = m.G1
	if ja == 0 {
		goto ay
	}
	d2 = H
	d3 = a5
	d4 = dY
	d5 = u
	d6 = E
az:
	L = d2
	a7 = d3
	ca = d4
	t = A
	cb = d5
	r = d6
h:
	jb = m.G1
	if jb == 0 {
		goto aA
	}
	ac = a7
	s = ca
	v = cb
aB:
	jc = m.G1
	if ac != 0 {
		goto aC
	}
	d8 = 1
aD:
	if d8 != 0 {
		goto aE
	}
	eV = e
	Q = L
	ag = ac
aF:
	lf = m.G1
	if lf != 0 {
		goto aG
	}
	br = d + 108
aH:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(f == 13) != 0 {
		goto aI
	}
	cA = br
aJ:
	lL = m.G1
	if lL == 0 {
		goto aK
	}
	bv = cA
aL:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(f == 14) != 0 {
		goto aM
	}
	fa = bv
aN:
	ml = m.G1
	if ml == 0 {
		goto aO
	}
	bx = fa
aP:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(f == 15) != 0 {
		goto aQ
	}
aR:
	ah = c
	ai = bx
	aj = Q
	ak = ag
	al = s
	am = t
	R = v
	an = r
b:
	mp = m.G1
	if mp == 0 {
		goto aS
	}
	ao = ah
	cD = ai
	cE = aj
	cF = ak
	cG = al
	cH = am
	cI = R
	cJ = an
aT:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(f == 16) != 0 {
		goto aU
	}
aV:
	m1 = m.G1
	if m1 == 0 {
		goto aW
	}
	cO = ao
aX:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(f == 17) != 0 {
		goto aY
	}
aZ:
	nD = m.G1
	if nD == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 36
	fF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	fH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fM = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fN = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = fG
	e = fO
	cS = fH
	at = fI
	cT = fJ
	cU = fK
	F = fL
	cV = fM
	G = fN
	goto B
a:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = p
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 36
	m.StepsLeft = b
	return 0
C:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	f = fV
	goto D
E:
	fX = m.G0
	bE = fX - 112
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+108)) = e
	cW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	T = cW
	d = bE
	au = base.B2i32(cW == 2)
	u = 0
	goto F
G:
	if au != 0 {
		ah = c
		ai = e
		aj = T
		ak = at
		al = au
		am = F
		R = u
		an = G
		goto b
	}
	if e == 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	U = e + 4
c:
	fZ = *(*int32)(unsafe.Add(a, uint32(U)))
	q = fZ
	goto H
i:
	switch e {
	case 0:
		U = 20116356
		goto c
	default:
	case 2:
		goto a1
	case 6:
		goto a2
	}
	if e&1 != 0 {
		goto a3
	}
	cX = 20117852
a4:
	U = cX
	goto c
a2:
	U = 20116352
	goto c
a1:
	U = 20116348
	goto c
a3:
	cX = 20116284
	goto a4
I:
	bF = 0
	f1 = m.G1
	if f1 == 2 {
		goto a5
	}
	bG = T
	aw = q
	cZ = bF
	c0 = bF
a6:
	ga = m.G1
	if ga == 2 {
		goto a7
	}
	c1 = bF
a8:
	gh = m.G1
	if gh == 0 {
		goto a9
	}
	bI = cZ
	ax = c0
ba:
	gj = m.G1
	c2 = 0
	if base.B2i32(gj == c2)|base.B2i32(c1 == c2) != 0 {
		goto bb
	}
	c3 = aw
bc:
	gm = m.G1
	if gm == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gy = m.G1
	if gy == 1 {
		g = c
		h = e
		i = T
		j = at
		k = q
		l = F
		n = u
		o = G
		p = 0
		goto a
	}
	az = c5
	goto J
a5:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 16
	f5 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(av)))
	f7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bG = f6
	aw = f7
	cZ = f9
	c0 = f8
	goto a6
be:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bI
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	c5 = 0
	goto j
a7:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	c1 = gg
	goto a8
a9:
	gi = m.G0
	bH = gi - 16
	m.G0 = bH
	bI = bH + 12
	ax = bH
	goto ba
bb:
	m.StepsLeft = b - 1
	gk = Fn5893(m, bG, aw, bI)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto be
	}
	c3 = gk
	goto bc
bd:
	gn = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.G0 = ax + 16
	if c3 != 0 {
		goto bf
	}
	c4 = 2
bg:
	c5 = c4
	goto j
bf:
	c4 = gn
	goto bg
K:
	aA = at
	goto L
M:
	if aA != 0 {
		W = az
		dh = aA
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	c6 = base.B2i32(aB&-3 == 0)
	if aB&-3 == 0 {
		bP = aB
		bQ = c6
		X = F
		D = G
		goto g
	}
	aC = aB
	bJ = c6
	goto N
O:
	bK = 0
	gC = m.G1
	if gC == 2 {
		goto bh
	}
	bL = aC
	aE = q
	c7 = bK
	c8 = bK
bi:
	gL = m.G1
	if gL == 2 {
		goto bj
	}
	c9 = bK
bk:
	gS = m.G1
	if gS == 0 {
		goto bl
	}
	bN = c7
	aF = c8
bm:
	gU = m.G1
	da = 0
	if base.B2i32(gU == da)|base.B2i32(c9 == da) != 0 {
		goto bn
	}
	db = aE
bo:
	gX = m.G1
	if gX == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	de = 1
	g8 = m.G1
	if g8 == de {
		g = c
		h = e
		i = aC
		j = bJ
		k = q
		l = F
		n = u
		o = G
		p = de
		goto a
	}
	V = dd
	goto P
bh:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(aD)))
	gI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bL = gH
	aE = gI
	c7 = gK
	c8 = gJ
	goto bi
bq:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bN
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	dd = 0
	goto k
bj:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	c9 = gR
	goto bk
bl:
	gT = m.G0
	bM = gT - 16
	m.G0 = bM
	bN = bM + 12
	aF = bM
	goto bm
bn:
	m.StepsLeft = b - 1
	gV = Fn5893(m, bL, aE, bN)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		goto bq
	}
	db = gV
	goto bo
bp:
	gY = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.G0 = aF + 16
	if db != 0 {
		goto br
	}
	dc = 2
bs:
	dd = dc
	goto k
br:
	dc = gY
	goto bs
Q:
	df = base.B2i32(V == 2)
	if V == 2 {
		bP = V
		bQ = df
		X = F
		D = G
		goto g
	}
	dg = df
	goto R
T:
	m.StepsLeft = b - 1
	di = Fn3917(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bO = 2
	m.StepsLeft = b - 1
	dj = Fn3917(m, W, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aH = Fn3917(m, W, 1)
	a = m.M
	b = m.StepsLeft
	dk = base.B2i32(aH != bO)
	if aH != bO {
		L = aH
		a7 = di
		ca = q
		t = dk
		cb = u
		r = dj
		goto h
	}
	dl = aH
	dm = di
	dn = dk
	do = dj
	goto U
V:
	if e == 0 {
		goto l
	}
	if e&3 != 0 {
		goto l
	}
	Y = e + 4
d:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aI == 0 {
		goto bt
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if hc&8220 != 0 {
		goto bu
	}
	dr = aI
bv:
	bS = dr
bw:
	z = bS
	aJ = base.B2i32(q == bS)
	goto W
l:
	switch e {
	case 0:
		Y = 20116356
		goto d
	default:
	case 2:
		goto bx
	case 6:
		goto by
	}
	if e&1 != 0 {
		goto bz
	}
	dp = 20117852
bA:
	Y = dp
	goto d
by:
	Y = 20116352
	goto d
bx:
	Y = 20116348
	goto d
bz:
	dp = 20116284
	goto bA
bt:
	bS = 0
	goto bw
bu:
	dq = aI
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dq+20)))
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if hd&8220 != 0 {
		dq = bR
		goto bB
	}
	dr = bR
	goto bv
X:
	if aJ != 0 {
		aW = z
		aX = aJ
		A = X
		E = D
		goto e
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aK = hf
	goto Y
Z:
	bT = 0
	hh = m.G1
	if hh == 2 {
		goto bC
	}
	bU = aK
	aM = z
	ds = bT
	dt = bT
bD:
	hq = m.G1
	if hq == 2 {
		goto bE
	}
	du = bT
bF:
	hx = m.G1
	if hx == 0 {
		goto bG
	}
	bW = ds
	aN = dt
bH:
	hz = m.G1
	dv = 0
	if base.B2i32(hz == dv)|base.B2i32(du == dv) != 0 {
		goto bI
	}
	dw = aM
bJ:
	hC = m.G1
	if hC == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hN = m.G1
	if hN == 1 {
		g = c
		h = e
		i = z
		j = aK
		k = q
		l = X
		n = u
		o = D
		p = 2
		goto a
	}
	aP = dy
	goto aa
bC:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 16
	hl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(aL)))
	hn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bU = hm
	aM = hn
	ds = hp
	dt = ho
	goto bD
bL:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bU
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bW
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 16
	dy = 0
	goto m
bE:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	du = hw
	goto bF
bG:
	hy = m.G0
	bV = hy - 16
	m.G0 = bV
	bW = bV + 12
	aN = bV
	goto bH
bI:
	m.StepsLeft = b - 1
	hA = Fn5893(m, bU, aM, bW)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		goto bL
	}
	dw = hA
	goto bJ
bK:
	hD = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.G0 = aN + 16
	if dw != 0 {
		goto bM
	}
	dx = 2
bN:
	dy = dx
	goto m
bM:
	dx = hD
	goto bN
ab:
	aQ = aK
	goto ac
ad:
	if aQ != 0 {
		dJ = z
		dK = aQ
		K = aP
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dz = base.B2i32(aR&-3 == 0)
	if aR&-3 == 0 {
		aW = z
		aX = aR
		A = dz
		E = D
		goto e
	}
	Z = aR
	bX = dz
	goto ae
af:
	bY = 0
	hR = m.G1
	if hR == 2 {
		goto bO
	}
	bZ = Z
	aT = z
	dA = bY
	dB = bY
bP:
	h0 = m.G1
	if h0 == 2 {
		goto bQ
	}
	dC = bY
bR:
	h7 = m.G1
	if h7 == 0 {
		goto bS
	}
	b1 = dA
	aU = dB
bT:
	h9 = m.G1
	dD = 0
	if base.B2i32(h9 == dD)|base.B2i32(dC == dD) != 0 {
		goto bU
	}
	dE = aT
bV:
	ic = m.G1
	if ic == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	io = m.G1
	if io == 1 {
		g = c
		h = e
		i = z
		j = Z
		k = q
		l = bX
		n = u
		o = D
		p = 3
		goto a
	}
	aa = dG
	goto ag
bO:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 16
	hV = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(aS)))
	hX = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	bZ = hW
	aT = hX
	dA = hZ
	dB = hY
	goto bP
bX:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = 0
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = b1
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 16
	dG = 0
	goto n
bQ:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	dC = h6
	goto bR
bS:
	h8 = m.G0
	b0 = h8 - 16
	m.G0 = b0
	b1 = b0 + 12
	aU = b0
	goto bT
bU:
	m.StepsLeft = b - 1
	ia = Fn5893(m, bZ, aT, b1)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		goto bX
	}
	dE = ia
	goto bV
bW:
	id = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.G0 = aU + 16
	if dE != 0 {
		goto bY
	}
	dF = 2
bZ:
	dG = dF
	goto n
bY:
	dF = id
	goto bZ
ah:
	dH = base.B2i32(aa == 2)
	if aa == 2 {
		aW = dH
		aX = Z
		A = aa
		E = D
		goto e
	}
	dI = dH
	goto ai
ak:
	m.StepsLeft = b - 1
	dL = Fn3917(m, K, 0)
	a = m.M
	b = m.StepsLeft
	dM = 2
	m.StepsLeft = b - 1
	dN = Fn3917(m, K, dM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b2 = Fn3917(m, K, 1)
	a = m.M
	b = m.StepsLeft
	if b2 != dM {
		L = b2
		a7 = dL
		ca = q
		t = K
		cb = u
		r = dN
		goto h
	}
	dO = b2
	dP = dL
	dQ = dN
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	is = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aY = is
	ab = d + 24
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5864(m, aY, 1190, ab)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		g = c
		h = e
		i = aY
		j = ab
		k = q
		l = A
		n = u
		o = E
		p = 4
		goto a
	}
	goto ap
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b3 == 2 {
		ah = c
		ai = e
		aj = b3
		ak = ab
		al = q
		am = A
		R = u
		an = E
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aZ = b3
	a0 = iw
	goto ar
as:
	b4 = 0
	iy = m.G1
	if iy == 2 {
		goto b0
	}
	b5 = a0
	a2 = aZ
	dR = b4
	dS = b4
b1:
	iH = m.G1
	if iH == 2 {
		goto b2
	}
	dT = b4
b3:
	iO = m.G1
	if iO == 0 {
		goto b4
	}
	b7 = dR
	a3 = dS
b5:
	iQ = m.G1
	dU = 0
	if base.B2i32(iQ == dU)|base.B2i32(dT == dU) != 0 {
		goto b6
	}
	dV = a2
b7:
	iT = m.G1
	if iT == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i4 = m.G1
	if i4 == 1 {
		g = c
		h = e
		i = aZ
		j = a0
		k = q
		l = A
		n = u
		o = E
		p = 5
		goto a
	}
	H = dX
	goto at
b0:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 16
	iC = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(a1)))
	iE = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	b5 = iD
	a2 = iE
	dR = iG
	dS = iF
	goto b1
b9:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b5
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b7
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 16
	dX = 0
	goto o
b2:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dT = iN
	goto b3
b4:
	iP = m.G0
	b6 = iP - 16
	m.G0 = b6
	b7 = b6 + 12
	a3 = b6
	goto b5
b6:
	m.StepsLeft = b - 1
	iR = Fn5893(m, b5, a2, b7)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto b9
	}
	dV = iR
	goto b7
b8:
	iU = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.G0 = a3 + 16
	if dV != 0 {
		goto ca
	}
	dW = 2
cb:
	dX = dW
	goto o
ca:
	dW = iU
	goto cb
au:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	a5 = i6
	goto av
aw:
	m.StepsLeft = b - 1
	i8 = Fn5910(m, a5, q, H)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = c
		h = e
		i = H
		j = a5
		k = q
		l = A
		n = u
		o = E
		p = 6
		goto a
	}
	dY = i8
	goto ax
ay:
	b8 = 0
	m.StepsLeft = b - 1
	dZ = Fn3917(m, H, b8)
	a = m.M
	b = m.StepsLeft
	b9 = 2
	m.StepsLeft = b - 1
	d0 = Fn3917(m, H, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn3917(m, H, 1)
	a = m.M
	b = m.StepsLeft
	d1 = base.B2i32(a6 == b9)
	if a6 == b9 {
		ah = c
		ai = e
		aj = a6
		ak = dZ
		al = d1
		am = A
		R = b8
		an = d0
		goto b
	}
	d2 = a6
	d3 = dZ
	d4 = d1
	d5 = b8
	d6 = d0
	goto az
aA:
	d7 = 1
	ac = base.B2i32(r&2 == 0)
	s = a7 >> (uint(d7) % 32)
	v = d7
	goto aB
aC:
	d8 = jc
	goto aD
aE:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(f == 7) != 0 {
		goto cc
	}
	w = ac
cd:
	jR = m.G1
	if jR == 0 {
		goto ce
	}
	bi = e
	x = L
cf:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(f == 8) != 0 {
		goto cg
	}
	et = bi
ch:
	jW = m.G1
	if jW == 0 {
		goto ci
	}
	co = et
cj:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(f == 9) != 0 {
		goto ck
	}
	cp = co
cl:
	j0 = m.G1
	if j0 == 0 {
		goto cm
	}
	bj = cp
cn:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(f == 10) != 0 {
		goto co
	}
	cs = bj
cp:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(f == 11) != 0 {
		goto cq
	}
cr:
	k9 = m.G1
	if k9 == 0 {
		goto cs
	}
	af = cs
ct:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(f == 12) != 0 {
		goto cu
	}
cv:
	ld = m.G1
	if ld == 0 {
		goto cw
	}
	eV = af
	Q = x
	ag = w
	goto aF
cc:
	a8 = 0
	je = m.G1
	if je == 2 {
		goto cx
	}
	N = c
	d9 = a8
	cc = a8
	ea = a8
cy:
	jn = m.G1
	if jn == 2 {
		goto cz
	}
	cd = a8
cA:
	ju = m.G1
	if ju == 0 {
		goto cB
	}
	bc = d9
	cg = cc
	bd = ea
cC:
	jy = m.G1
	ei = 0
	if base.B2i32(jy == ei)|base.B2i32(cd == ei) != 0 {
		goto cD
	}
	O = cg
cE:
	jB = m.G1
	if jB == 0 {
		goto cF
	}
	bg = N
	em = bc
cG:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(cd == 1) != 0 {
		goto cH
	}
	eo = bg
cI:
	jG = m.G1
	if jG == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jQ = m.G1
	if jQ == 1 {
		g = c
		h = e
		i = L
		j = ac
		k = s
		l = t
		n = v
		o = r
		p = 7
		goto a
	}
	w = cm
	goto cd
cx:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 16
	ji = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(a9)))
	jk = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	N = jj
	d9 = jm
	cc = jl
	ea = jk
	goto cy
p:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = es
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ep
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bd
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 16
	cm = 0
	goto f
cz:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	cd = jt
	goto cA
cB:
	ce = *(*int32)(unsafe.Add(a, uint32(N)+32))
	ba = N + 8
	if ce == ba {
		goto cK
	}
	eb = 0
	cf = ce
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	ec = base.B2i32(jv != 0) + eb
	bb = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	jw = base.B2i32(ba != bb)
	if ba != bb {
		eb = ec
		cf = bb
		goto cL
	}
	ed = ec
	ee = bb
	ef = jw
cM:
	jx = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	eg = 0
	eh = ed + base.B2i32(jx != eg)
	if eh == eg {
		goto cN
	}
	bc = eh<<2 + 4
	cg = ef
	bd = ba
	goto cC
cK:
	ed = 0
	ee = ce
	ef = cc
	goto cM
cN:
	cm = 2
	goto f
cD:
	m.StepsLeft = b - 1
	jz = Fn5695(m, bc)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		ep = N
		eq = bc
		er = cg
		es = 0
		goto p
	}
	O = jz
	goto cE
cF:
	ch = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if ch == bd {
		goto cO
	}
	be = 0
	ci = ch
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if ej != 0 {
		goto cQ
	}
	cj = be
cR:
	ck = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if bd != ck {
		be = cj
		ci = ck
		goto cP
	}
	bf = cj
	ek = ck
cS:
	cl = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	if cl != 0 {
		goto cT
	}
	el = bf
cU:
	*(*int32)(unsafe.Add(a, uint32(O))) = el
	jC = *(*int32)(unsafe.Add(a, _consts[11]))
	bg = jC
	em = cl
	goto cG
cO:
	bf = 0
	ek = ch
	goto cS
cQ:
	*(*int32)(unsafe.Add(a, uint32(O+4+be<<2))) = ej
	cj = be + 1
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(O+bf<<2)+4)) = cl
	el = bf + 1
	goto cU
cH:
	m.StepsLeft = b - 1
	jE = Fn5529(m, bg, O, 19315956)
	a = m.M
	b = m.StepsLeft
	en = 1
	jF = m.G1
	if jF == en {
		ep = bg
		eq = em
		er = O
		es = en
		goto p
	}
	eo = jE
	goto cI
cJ:
	cm = eo
	goto f
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = w
	base.MemoryCopy(m, d+24, c, int32(80))
	base.MemoryFill(m, c, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	jS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jS
	bi = d + 8
	x = d + 20
	goto cf
cg:
	m.StepsLeft = b - 1
	jU = Fn5172(m, 1191, bi, x)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		g = c
		h = bi
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 8
		goto a
	}
	et = jU
	goto ch
ci:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cn != 0 {
		ao = c
		cD = cn
		cE = x
		cF = w
		cG = s
		cH = t
		cI = v
		cJ = r
		goto aT
	}
	co = cn
	goto cj
ck:
	m.StepsLeft = b - 1
	jY = Fn1886(m, c)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		g = c
		h = co
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 9
		goto a
	}
	cp = jY
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cp
	bj = d + 4
	goto cn
co:
	cq = 0
	j2 = m.G1
	if j2 == 2 {
		goto cV
	}
	bk = bj
	ev = cq
cW:
	j9 = m.G1
	if j9 == 2 {
		goto cX
	}
	ew = cq
cY:
	kg = m.G1
	if kg == 0 {
		goto cZ
	}
	I = ev
	ey = cq
c0:
	kh = m.G1
	if kh == 0 {
		goto c1
	}
c2:
	kj = m.G1
	ez = 0
	if base.B2i32(kj == ez)|base.B2i32(ew == ez) != 0 {
		goto c3
	}
	cr = I
c4:
	km = m.G1
	if km == 0 {
		goto c5
	}
c6:
	eA = cr
c7:
	kn = m.G1
	if kn == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kx = m.G1
	if kx == 1 {
		g = c
		h = bj
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 10
		goto a
	}
	cs = eC
	goto cp
cV:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 8
	j6 = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eu)))
	j8 = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bk = j7
	ev = j8
	goto cW
c9:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = 0
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bk
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = I
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 8
	eC = 0
	goto q
cX:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	ew = kf
	goto cY
cZ:
	ex = *(*int32)(unsafe.Add(a, uint32(bk)))
	I = ex
	ey = base.B2i32(ex == 0)
	goto c0
c1:
	if ey != 0 {
		goto r
	}
	if I&3 != 0 {
		goto r
	}
	ki = *(*int32)(unsafe.Add(a, uint32(I)))
	if ki&31 == 5 {
		eA = I
		goto c7
	}
r:
	goto c2
c3:
	m.StepsLeft = b - 1
	kk = Fn7537(m, I, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto c9
	}
	cr = kk
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cr
	goto c6
c8:
	eC = eA
	goto q
cq:
	bl = 0
	kz = m.G1
	if kz == 2 {
		goto da
	}
	ad = c
	eD = bl
	eE = bl
	eF = bl
db:
	kI = m.G1
	if kI == 2 {
		goto dc
	}
	ct = bl
dd:
	kP = m.G1
	if kP == 0 {
		goto de
	}
	cu = eD
	bn = eE
	bo = eF
df:
	kQ = m.G1
	if bn != 0 {
		goto dg
	}
	eI = 1
dh:
	if eI != 0 {
		goto di
	}
	cv = cu
	eN = bn
dj:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(ct == 1) != 0 {
		goto dk
	}
dl:
	kY = m.G1
	if kY == 0 {
		goto dm
	}
s:
	k8 = m.G1
	if k8 == 1 {
		g = c
		h = cs
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 11
		goto a
	}
	goto cr
da:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 16
	kD = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(bm)))
	kF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ad = kE
	eD = kF
	eE = kG
	eF = kH
	goto db
t:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = eT
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bo
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 16
	goto s
dc:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	ct = kO
	goto dd
de:
	eG = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	eH = ad + 8
	cu = eG
	bn = base.B2i32(eG == eH)
	bo = eH
	goto df
dg:
	eI = kQ
	goto dh
di:
	bp = cu
	eJ = bn
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kR = m.G1
	if kR == 0 {
		goto do
	}
	P = bp
	ae = eJ
dp:
	kT = m.G1
	eK = 0
	if base.B2i32(kT == eK)|base.B2i32(ct == eK) != 0 {
		goto dq
	}
dr:
	kV = m.G1
	if kV == 0 {
		goto ds
	}
	eM = ae
dt:
	cv = P
	eN = eM
	goto dj
do:
	kS = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	P = kS
	ae = bp
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn1873(m, ae)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		eR = P
		eS = ae
		eT = 0
		goto t
	}
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn5623(m, ae)
	a = m.M
	b = m.StepsLeft
	eL = base.B2i32(P != bo)
	if P != bo {
		bp = P
		eJ = eL
		goto dn
	}
	eM = eL
	goto dt
dk:
	m.StepsLeft = b - 1
	Fn1873(m, cv)
	a = m.M
	b = m.StepsLeft
	eO = 1
	kX = m.G1
	if kX == eO {
		eR = cv
		eS = eN
		eT = eO
		goto t
	}
	goto dl
dm:
	eP = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	if eP != 0 {
		goto du
	}
dv:
	goto s
du:
	cw = eP
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	m.StepsLeft = b - 1
	Fn5623(m, cw)
	a = m.M
	b = m.StepsLeft
	if eQ != 0 {
		cw = eQ
		goto dw
	}
	goto dv
cs:
	base.MemoryCopy(m, c, d+24, int32(80))
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = la
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn1929(m, c, s, af)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		g = c
		h = af
		i = x
		j = w
		k = s
		l = t
		n = v
		o = r
		p = 12
		goto a
	}
	goto cv
cw:
	eU = d + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eU
	le = *(*int32)(unsafe.Add(a, uint32(eU)))
	ah = le
	ai = af
	aj = x
	ak = w
	al = s
	am = t
	R = 1
	an = r
	goto b
aG:
	br = eV
	goto aH
aI:
	eW = 2
	lh = m.G1
	if lh == eW {
		goto dx
	}
	bt = Q
	cx = 1
	cy = br
	cz = eW
dy:
	lq = m.G1
	lr = m.G1
	if lr == 2 {
		goto dz
	}
	eX = 0
dA:
	if base.B2i32(lq == 0)|base.B2i32(eX == 0) != 0 {
		goto dB
	}
	eZ = bt
dC:
	lA = m.G1
	if lA == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lK = m.G1
	if lK == 1 {
		g = c
		h = br
		i = Q
		j = ag
		k = s
		l = t
		n = v
		o = r
		p = 13
		goto a
	}
	cA = e0
	goto aJ
dx:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 16
	ll = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(bs)))
	ln = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = lm
	cx = ln
	cy = lo
	cz = lp
	goto dy
dE:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = eY
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cz
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 16
	e0 = 0
	goto u
dz:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	eX = lx
	goto dA
dB:
	eY = 0
	m.StepsLeft = b - 1
	ly = Fn7973(m, bt, cx, cy, cz, eY)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		goto dE
	}
	eZ = ly
	goto dC
dD:
	e0 = eZ
	goto u
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cA
	bv = d + 24
	goto aL
aM:
	cB = 0
	lN = m.G1
	if lN == 2 {
		goto dF
	}
	bw = bv
	e2 = cB
dG:
	lU = m.G1
	if lU == 2 {
		goto dH
	}
	e3 = cB
dI:
	l3 = m.G1
	if l3 == 0 {
		goto dJ
	}
	J = e2
	e5 = cB
dK:
	l4 = m.G1
	if l4 == 0 {
		goto dL
	}
dM:
	l6 = m.G1
	e6 = 0
	if base.B2i32(l6 == e6)|base.B2i32(e3 == e6) != 0 {
		goto dN
	}
	cC = J
dO:
	l9 = m.G1
	if l9 == 0 {
		goto dP
	}
dQ:
	e7 = cC
dR:
	ma = m.G1
	if ma == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mk = m.G1
	if mk == 1 {
		g = c
		h = bv
		i = Q
		j = ag
		k = s
		l = t
		n = v
		o = r
		p = 14
		goto a
	}
	fa = e9
	goto aN
dF:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 8
	lR = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(e1)))
	lT = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	bw = lS
	e2 = lT
	goto dG
dT:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = 0
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bw
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = J
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 8
	e9 = 0
	goto v
dH:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	e3 = l2
	goto dI
dJ:
	e4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	J = e4
	e5 = base.B2i32(e4 == 0)
	goto dK
dL:
	if e5 != 0 {
		goto w
	}
	if J&3 != 0 {
		goto w
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if l5&31 == 5 {
		e7 = J
		goto dR
	}
w:
	goto dM
dN:
	m.StepsLeft = b - 1
	l7 = Fn7537(m, J, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		goto dT
	}
	cC = l7
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cC
	goto dQ
dS:
	e9 = e7
	goto v
aO:
	mm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bx = mm
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1929(m, c, s, bx)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		g = c
		h = bx
		i = Q
		j = ag
		k = s
		l = t
		n = v
		o = r
		p = 15
		goto a
	}
	goto aR
aS:
	m.G0 = d + 112
	m.StepsLeft = b
	return R
aU:
	by = 0
	mr = m.G1
	if mr == 2 {
		goto dU
	}
	ap = ao
	fb = by
	fc = by
	fd = by
dV:
	mA = m.G1
	if mA == 2 {
		goto dW
	}
	cK = by
dX:
	mH = m.G1
	if mH == 0 {
		goto dY
	}
	cL = fb
	bA = fc
	bB = fd
dZ:
	mI = m.G1
	if bA != 0 {
		goto d0
	}
	fg = 1
d1:
	if fg != 0 {
		goto d2
	}
	cM = cL
	fl = bA
d3:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(cK == 1) != 0 {
		goto d4
	}
d5:
	mQ = m.G1
	if mQ == 0 {
		goto d6
	}
x:
	m0 = m.G1
	if m0 == 1 {
		g = ao
		h = cD
		i = cE
		j = cF
		k = cG
		l = cH
		n = cI
		o = cJ
		p = 16
		goto a
	}
	goto aV
dU:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 16
	mv = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(bz)))
	mx = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	my = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ap = mw
	fb = mx
	fc = my
	fd = mz
	goto dV
y:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = fr
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bB
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 16
	goto x
dW:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	cK = mG
	goto dX
dY:
	fe = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	ff = ap + 8
	cL = fe
	bA = base.B2i32(fe == ff)
	bB = ff
	goto dZ
d0:
	fg = mI
	goto d1
d2:
	bC = cL
	fh = bA
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = m.G1
	if mJ == 0 {
		goto d8
	}
	S = bC
	aq = fh
d9:
	mL = m.G1
	fi = 0
	if base.B2i32(mL == fi)|base.B2i32(cK == fi) != 0 {
		goto ea
	}
eb:
	mN = m.G1
	if mN == 0 {
		goto ec
	}
	fk = aq
ed:
	cM = S
	fl = fk
	goto d3
d8:
	mK = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	S = mK
	aq = bC
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn1873(m, aq)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		fp = S
		fq = aq
		fr = 0
		goto y
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn5623(m, aq)
	a = m.M
	b = m.StepsLeft
	fj = base.B2i32(S != bB)
	if S != bB {
		bC = S
		fh = fj
		goto d7
	}
	fk = fj
	goto ed
d4:
	m.StepsLeft = b - 1
	Fn1873(m, cM)
	a = m.M
	b = m.StepsLeft
	fm = 1
	mP = m.G1
	if mP == fm {
		fp = cM
		fq = fl
		fr = fm
		goto y
	}
	goto d5
d6:
	fn = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	if fn != 0 {
		goto ee
	}
ef:
	goto x
ee:
	cN = fn
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	m.StepsLeft = b - 1
	Fn5623(m, cN)
	a = m.M
	b = m.StepsLeft
	if fo != 0 {
		cN = fo
		goto eg
	}
	goto ef
aW:
	base.MemoryCopy(m, ao, d+24, int32(80))
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cO = m2
	goto aX
aY:
	cP = 0
	m4 = m.G1
	if m4 == 2 {
		goto eh
	}
	ar = cO
	ft = cP
ei:
	nb = m.G1
	if nb == 2 {
		goto ej
	}
	cQ = cP
ek:
	ni = m.G1
	if ni == 0 {
		goto el
	}
	as = ft
	fv = cP
em:
	nk = m.G1
	if nk == 0 {
		goto en
	}
eo:
	nl = m.G1
	fw = 0
	if base.B2i32(nl == fw)|base.B2i32(cQ == fw) != 0 {
		goto ep
	}
eq:
	nn = m.G1
	if nn == 0 {
		goto er
	}
es:
	no = m.G1
	if no == 0 {
		goto et
	}
	cR = as
eu:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(cQ == 1) != 0 {
		goto ev
	}
ew:
	ns = m.G1
	if ns == 0 {
		goto ex
	}
ey:
	nC = m.G1
	if nC == 1 {
		g = cO
		h = cD
		i = cE
		j = cF
		k = cG
		l = cH
		n = cI
		o = cJ
		p = 17
		goto a
	}
	goto aZ
eh:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 8
	m8 = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(fs)))
	na = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	ar = m9
	ft = na
	goto ei
z:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = fz
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = ar
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = fy
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 8
	goto ey
ej:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	cQ = nh
	goto ek
el:
	nj = m.G0
	fu = nj - 16
	m.G0 = fu
	as = fu
	fv = base.B2i32(4294967287 < uint32(ar-9))
	goto em
en:
	if fv != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn4989(m, 16906043, as)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		fy = as
		fz = 0
		goto z
	}
	goto eq
er:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	m.StepsLeft = b - 1
	np = Fn5140(m)
	a = m.M
	b = m.StepsLeft
	cR = np
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn5165(m, cR, ar)
	a = m.M
	b = m.StepsLeft
	fx = 1
	nr = m.G1
	if nr == fx {
		fy = cR
		fz = fx
		goto z
	}
	goto ew
ex:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2265(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bV, bW, bX, bY, bZ, f, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, i, aY, aZ, ap, aq, a0, a1, a2, a3, a4, ca, cb, cc, cd, ce int32
	var cf, cg, u, ch, ci, a5, a6, a7, ar, d, e, v, cj, as, a8, at int32
	var n, au, av, aw, ax, a9, ck, ba, cl, r, o, w, bb, bc, bd, be int32
	var cm, ay, cn, x, az, bf, bg, aA, bh, H, bi, aB, aC, bj, y, z int32
	var aD, aE, bk, bl, aF, aG, I, j, bm, k, bn, bo, aH, aI, bp, aJ int32
	var A, B, J, K, s, co, bq, cp, c, C, cq, cr, cs, t, aK, ct int32
	var cu, br, aL, aM, bs, aN, cv, L, N, aO, cw, bt, aP, cx, cy, O int32
	var cz, bu, aQ, P, aR, aS, cA, cB, bv, bw, bx, cC, cD, Q, R, D int32
	var S, cE, cF, by, cG, E, cH, bz, cI, cJ, cK, T, U, V, cL, cM int32
	var cN, W, cO, cP, cQ, bA, bB, bC, bD, bE, bF, bG, aT, X, cR, cS int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, Y, aU, F, bP, Z, cT, cU, bQ int32
	var cV, aV, aa, cW, cX, ab, cY, cZ, c0, bR, c1, c2, bS, bT, aW, ac int32
	var c3, aX, c4, p, c5, ad, ae, af, ag, ah, ai, aj, ak, al, c6, c7 int32
	var c8, c9, da, db, g, dc, dd, de int32
	var df, am, q, l, dg, dh, G, an, bU, ao int64
	h = 0
	bV = m.G1
	if bV == 2 {
		goto g
	}
	i = l0
	aY = h
	aZ = h
	ap = h
	aq = h
	a0 = h
	a1 = h
	a2 = h
	am = 0
	a3 = h
	a4 = h
h:
	ca = m.G1
	if ca == 2 {
		goto i
	}
	u = h
j:
	ch = m.G1
	if ch == 0 {
		goto k
	}
	ar = aZ
	d = a0
	e = a2
	v = a4
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	aJ = aY
	A = ar
	B = ap
	J = aq
	K = a1
	s = a3
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	c = aJ
	C = K
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	L = A
	N = J
	aO = C
r:
	cw = m.G1
	bt = 0
	if base.B2i32(cw == bt)|base.B2i32(u == bt) != 0 {
		goto s
	}
	O = B
t:
	cz = m.G1
	if O != 0 {
		goto u
	}
	bu = 1
v:
	if bu == 0 {
		p = O
		goto a
	}
	aQ = L
	P = O
	aR = N
	aS = aO
e:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	Q = c
	R = aQ
	D = aR
	S = aS
	G = am
x:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	E = P
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	T = Q
	U = R
	V = S
	an = G
B:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	W = E
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	bA = e
	bB = s
F:
	bC = T
	bD = U
	bE = W
	bF = D
	bG = V
	aT = bA
	bU = an
	X = bB
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	bK = i
	bL = bC
	bM = bD
	bN = bE
I:
	bO = bK
	Y = bL
	aU = bM
	F = bN
	bP = bF
	Z = aT
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto K
	}
	aV = bO
	aa = bP
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	ab = aV
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(u == 3) != 0 {
		goto O
	}
	bR = ab
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	bS = F
	bT = Z
R:
	aW = bS
	ac = bT
S:
	c3 = m.G1
	if c3 == 0 {
		goto T
	}
U:
	p = aW
a:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 48
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	df = *(*int64)(unsafe.Add(a, uint32(f)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = b0
	aY = b9
	aZ = b1
	ap = b8
	aq = b2
	a0 = b3
	a1 = b4
	a2 = b5
	am = df
	a3 = b6
	a4 = b7
	goto h
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = al
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 48
	m.StepsLeft = b
	return 0
i:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	u = cg
	goto j
k:
	ci = m.G0
	a5 = ci - 16
	m.G0 = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+104))
	ar = base.B2i32(0 < a7)
	d = a6
	e = a7
	v = a5
	goto l
m:
	if ar == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a8 = as - 1
	at = *(*int32)(unsafe.Add(a, uint32(d)+100))
	n = 0
	au = ap
	av = aq
	aw = at + 76
	ax = e + 7
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = at + n*48
	ck = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if uint32(ck) < uint32(as) {
		aB = au
		aC = av
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(cl) <= uint32(a8) {
		y = au
		z = av
		goto c
	}
	r = ba
	o = a8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if w == 0 {
		goto Z
	}
	bb = base.I32_div_u_s(o, w)
	bc = w * bb
	bd = bb << 2
	be = *(*int32)(unsafe.Add(a, uint32(bd+r)+12))
	if be != 0 {
		r = be
		o = o - bc
		goto Y
	}
	y = bd
	z = bc
c:
	aD = n + 1
	if e <= aD {
		aH = aD
		aI = z
		goto f
	}
	aE = e - n - 2
	if (e+(n^-1))&7 != 0 {
		goto aa
	}
	I = aD
ab:
	if uint32(aE) < 7 {
		aH = I
		aI = aE
		goto f
	}
	j = at + I*48
	bm = e - I
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j+364))) = k
	*(*int32)(unsafe.Add(a, uint32(j+316))) = k
	*(*int32)(unsafe.Add(a, uint32(j+268))) = k
	*(*int32)(unsafe.Add(a, uint32(j+220))) = k
	*(*int32)(unsafe.Add(a, uint32(j+172))) = k
	*(*int32)(unsafe.Add(a, uint32(j+124))) = k
	*(*int32)(unsafe.Add(a, uint32(j+76))) = k
	*(*int32)(unsafe.Add(a, uint32(j+28))) = k
	bn = j + 384
	bo = bm - 8
	if bo != 0 {
		j = bn
		bm = bo
		goto ac
	}
	aH = bn
	aI = aE
f:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	aJ = aH
	A = bp
	B = y
	J = aI
	K = base.B2i32(bp == 2)
	s = as
	goto n
W:
	p = 0
	goto a
ad:
	p = 0
	goto a
d:
	bj = n + 1
	if bj != e {
		n = bj
		au = aB
		av = aC
		aw = aw + 48
		ax = ax + 7
		goto X
	}
	goto ad
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cm) <= 4000 {
		goto ae
	}
	x = r + 12
	az = base.I32_rem_u_s(o, int32(125))
	bf = *(*int32)(unsafe.Add(a, uint32(x+az<<2)))
	if bf == 0 {
		y = x
		z = az
		goto c
	}
	bg = bf
	aA = az
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == o+1 {
		aB = x
		aC = aA
		goto d
	}
	bh = aA + 1
	if bh == 125 {
		goto ag
	}
	H = bh
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(x+H<<2)))
	if bi != 0 {
		bg = bi
		aA = H
		goto af
	}
	y = x
	z = H
	goto c
ae:
	ay = int32(uint32(o) >> 3)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ay+r)+12)))
	if int32(uint32(cn)>>(uint(o&7)%32))&1 == 0 {
		y = ay
		z = w
		goto c
	}
	aB = ay
	aC = w
	goto d
ag:
	H = 0
	goto ah
aa:
	bk = 0
	bl = bk
	aF = aw
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = bl - 1
	if aG != bk-ax&7 {
		bl = aG
		aF = aF + 48
		goto ai
	}
	I = n - aG + 1
	goto ab
o:
	if K != 0 {
		bC = aJ
		bD = A
		bE = B
		bF = J
		bG = K
		aT = e
		bU = am
		X = s
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = bq
	C = cp
	goto p
q:
	if C != 0 {
		aQ = A
		P = B
		aR = J
		aS = C
		goto e
	}
	if A != 4 {
		goto aj
	}
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	aL = -1
	aM = cs
	bs = C
	aN = 1020
al:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8222
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = 19320216
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	aQ = aL
	P = aN
	aR = aM
	aS = bs
	goto e
am:
	cv = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	L = cv
	N = aK
	aO = ct
	goto r
an:
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	ct = base.B2i32(t == 0)
	if t == 0 {
		goto am
	}
	cu = base.B2i32(0 < t)
	if 0 < t {
		goto ao
	}
	br = 1020
ap:
	aL = t
	aM = aK
	bs = cu
	aN = br
	goto al
aj:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if cr == 0 {
		goto an
	}
	goto ak
ao:
	br = t
	goto ap
s:
	aP = 0
	m.StepsLeft = b - 1
	cx = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, N, aP, c, 8222, aP)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ad = i
		ae = c
		af = L
		ag = B
		ah = N
		ai = aO
		aj = e
		ao = am
		ak = s
		al = aP
		goto b
	}
	O = cx
	goto t
u:
	bu = cz
	goto v
w:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	dh = *(*int64)(unsafe.Add(a, uint32(d)+168))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bx = 16711935
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = base.I32_rotr(bw&bx, int32(8)) | base.I32_rotr(bw, int32(24))&bx
	cC = *(*int32)(unsafe.Add(a, uint32(bv)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	Q = bv
	R = v + 12
	D = cB
	S = cD
	G = (dh + 4) * dg
	goto x
y:
	m.StepsLeft = b - 1
	cF = m.T0[S].(func(*base.Module, int32, int32, int32, int64) int32)(m, Q, R, 4, G)
	a = m.M
	b = m.StepsLeft
	by = 1
	cG = m.G1
	if cG == by {
		ad = i
		ae = Q
		af = R
		ag = P
		ah = D
		ai = S
		aj = e
		ao = G
		ak = s
		al = by
		goto b
	}
	E = cF
	goto z
A:
	if E != 0 {
		p = E
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+168))
	T = bz
	U = cK
	V = cJ
	an = G + 4
	goto B
C:
	m.StepsLeft = b - 1
	cM = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, T, D, U, an)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ad = i
		ae = T
		af = U
		ag = E
		ah = D
		ai = V
		aj = e
		ao = an
		ak = s
		al = 2
		goto b
	}
	W = cM
	goto D
E:
	if W != 0 {
		p = W
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bA = cQ
	bB = cP
	goto F
H:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cS + 1
	bH = 0
	bI = base.B2i32(bH < aT)
	if bI != bH {
		bJ = 0
		bK = bI
		bL = 16
		bM = bJ
		bN = bJ
		goto I
	}
	p = 0
	goto a
K:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+100))
	bQ = Y + cU
	cV = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aV = base.B2i32(uint32(cV) < uint32(X))
	aa = bQ
	goto L
M:
	if aV != 0 {
		aW = F
		ac = Z
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = cX
	goto N
O:
	m.StepsLeft = b - 1
	cZ = Fn2497(m, ab, X)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ad = ab
		ae = Y
		af = aU
		ag = F
		ah = aa
		ai = bG
		aj = Z
		ao = bU
		ak = X
		al = 3
		goto b
	}
	bR = cZ
	goto P
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bS = bR | F
	bT = c2
	goto R
T:
	aX = aU + 1
	c4 = base.B2i32(aX < ac)
	if aX < ac {
		bO = c4
		Y = Y + 48
		aU = aX
		F = aW
		bP = aa
		Z = ac
		goto J
	}
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = b
	return p
}
func Fn2476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bO, bP, bQ, bR, bS, e, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, c, g, k, aj, ak, al, am, aR, K, aS, L, aT int32
	var aU, b6, b7, b8, b9, ca, cb, cc, j, cd, ce, aV, aW, aX, cf, an int32
	var N, ao, l, n, cg, O, ch, aY, ci, cj, ap, ck, aq, cl, aZ, a0 int32
	var ar, a1, a2, a3, as, a4, cm, cn, a5, a6, at, a7, au, av, a8, B int32
	var co, cp, aw, ax, ay, a9, cq, cr, ba, az, P, aA, F, G, cs, bb int32
	var ct, Q, R, S, o, cu, bc, cv, cw, aB, T, U, i, aC, cx, V int32
	var cy, bd, cz, cA, be, cB, aD, aE, cC, aF, bf, H, cD, bg, bh, aG int32
	var bi, bj, bk, aH, bl, cE, cF, bm, bn, aI, bo, bp, bq, br, C, cG int32
	var cH, aJ, aK, aL, bs, cI, cJ, bt, bu, aM, aN, bv, cK, d, W, aO int32
	var I, cL, bw, X, Y, cM, cN, Z, cO, cP, cQ, cR, bx, by, bz, cS int32
	var bA, bB, D, cT, bC, cU, aa, aP, cV, bD, ab, ac, cW, cX, ad, cY int32
	var cZ, c0, c1, bE, bF, bG, c2, bH, ae, E, c3, bI, c4, bJ, af, ag int32
	var c5, c6, ah, c7, c8, bK, c9, p, q, r, s, t, da, bL, db, dc int32
	var u, dd, de, aQ, df, dg, ai, bM, bN, dh, di, dj, dk, J, dl, v int32
	var w, x, y, z, A, dm, dn, do, dp, dq, dr, f, ds, dt, du int32
	h = 0
	bO = m.G1
	if bO == 2 {
		goto h
	}
	c = l0
	g = l1
	k = l2
	aj = l3
	ak = l4
	al = l5
	am = h
	aR = h
	K = h
	aS = h
	L = h
	aT = h
	aU = h
i:
	b6 = m.G1
	if b6 == 2 {
		goto j
	}
	j = h
k:
	cd = m.G1
	if cd == 0 {
		goto l
	}
	N = aR
	ao = aS
	l = aT
	n = aU
m:
	cg = m.G1
	if cg == 0 {
		goto n
	}
	O = am
o:
	ch = m.G1
	aY = 0
	if base.B2i32(ch == aY)|base.B2i32(j == aY) != 0 {
		goto p
	}
q:
	cj = m.G1
	if cj == 0 {
		J = O
		goto c
	}
	ap = O
r:
	ck = m.G1
	if ck != 0 {
		goto s
	}
	aq = base.B2i32(g == 0)
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	aB = ap
	T = aq
	U = K
	i = ao
	aC = L
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	V = aB
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		J = V
		goto c
	}
	be = V
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	d = be
	W = T
	aO = U
	I = aC
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	X = W
	Y = aO
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	Z = Y
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	bx = I
K:
	by = Z
	bz = bx
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
N:
	bA = X
	bB = by
	D = bz
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	aa = bA
	aP = bB
Q:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	ab = aa
	ac = aP
S:
	cW = m.G1
	if cW == 0 {
		goto T
	}
	ad = ac
U:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
W:
	c0 = m.G1
	if c0 == 0 {
		goto X
	}
	bE = D
Y:
	bF = ad
	bG = bE
Z:
	c2 = m.G1
	if c2 == 0 {
		goto aa
	}
ab:
	bH = ab
	ae = bF
	E = bG
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
	af = bH
	ag = i
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	ah = ag
ag:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 4) != 0 {
		goto ah
	}
ai:
	bK = ah
aj:
	c9 = m.G1
	if c9 == 0 {
		goto ak
	}
al:
	p = d
	q = af
	r = ae
	s = bK
	t = E
b:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 5) != 0 {
		goto am
	}
	u = q
an:
	dd = m.G1
	de = m.G1
	if de != 0 {
		goto ao
	}
	if u == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ak
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	df = n | k&8
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ai = aQ
	bM = base.B2i32(dg == aQ)
aq:
	if bM != 0 {
		goto ar
	}
	bN = 1
as:
	if bN != 0 {
		goto at
	}
au:
	dk = m.G1
	if dk == 0 {
		goto av
	}
aw:
	J = ai
c:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 52
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bT
	g = b5
	k = bU
	aj = bV
	ak = bW
	al = bX
	am = bY
	aR = bZ
	K = b0
	aS = b1
	L = b2
	aT = b3
	aU = b4
	goto i
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = A
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = n
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 52
	m.StepsLeft = b
	return 0
j:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	j = cc
	goto k
l:
	ce = m.G0
	aV = ce - 16
	m.G0 = aV
	aW = 2
	if k == 8 {
		goto ay
	}
	aX = k
az:
	cf = base.B2i32(k == 4)
	if k == 4 {
		goto aA
	}
	an = aX
aB:
	N = base.B2i32(4294967292 < uint32(an-4))
	ao = cf
	l = aV
	n = an
	goto m
ay:
	aX = aW
	goto az
aA:
	an = aW
	goto aB
n:
	if N != 0 {
		ap = am
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 195544
	*(*int32)(unsafe.Add(a, uint32(l))) = 16872197
	O = 21
	goto o
p:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16913728, l)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		v = O
		w = N
		x = K
		y = ao
		z = L
		A = 0
		goto a
	}
	goto q
s:
	aq = N
	goto t
u:
	if aq == 0 {
		goto aC
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = ap
	R = K
	S = L
	o = ct
aD:
	cu = base.B2i32(o == 0)
	if o == 0 {
		p = Q
		q = cu
		r = R
		s = o
		t = S
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = base.B2i32(bc == 0)
	if bc == 0 {
		p = Q
		q = cv
		r = R
		s = o
		t = S
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+208))
	aB = Q
	T = base.B2i32(cw == 0)
	U = R
	i = o
	aC = S
	goto v
aC:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aZ == 0 {
		goto aE
	}
	a0 = aZ
	ar = g + 1
	a1 = h
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = (a1 + a0&223) * -1640531535
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if a3 != 0 {
		a0 = a3
		ar = ar + 1
		a1 = a2
		goto aF
	}
	as = a2
aG:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if a4 != 0 {
		goto aH
	}
	a6 = c + 460
	at = c + 464
aI:
	a7 = 20090996
	au = *(*int32)(unsafe.Add(a, uint32(a6)))
	if au == 0 {
		P = au
		aA = at
		F = a7
		goto d
	}
	av = au
	a8 = at
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(a8)))
	co = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if as != co {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aw = cp
	ax = g
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay == a9 {
		goto aL
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[13]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[13]))))
	if cq != cr {
		goto f
	}
aM:
	ba = 1
	aw = aw + ba
	ax = ax + ba
	goto aK
aE:
	as = h
	goto aG
aH:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cn = base.I32_rem_u_s(as, cm)
	a5 = a4 + cn<<3
	a6 = a5
	at = a5 + 4
	goto aI
d:
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cs = base.B2i32(G == 0)
	if G == 0 {
		p = G
		q = cs
		r = P
		s = aA
		t = F
		goto b
	}
	bb = 20
	Q = G
	R = P
	S = F
	o = G + n*bb - bb
	goto aD
aN:
	P = az
	aA = B
	F = a7
	goto d
f:
	az = av - 1
	if az != 0 {
		av = az
		a8 = B
		goto aJ
	}
	goto aN
aL:
	if ay != 0 {
		goto aM
	}
	P = av
	aA = B
	F = B
	goto d
w:
	if T != 0 {
		be = aB
		goto A
	}
	V = 5
	goto x
y:
	m.StepsLeft = b - 1
	Fn2249(m, c, 5, 16801185, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cz = m.G1
	if cz == bd {
		v = V
		w = T
		x = U
		y = i
		z = aC
		A = bd
		goto a
	}
	goto z
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD != 0 {
		goto aO
	}
	bf = aD
aP:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	cD = base.B2i32(n != H&247)
	if n != H&247 {
		p = bf
		q = cD
		r = U
		s = i
		t = H
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bg == 0 {
		goto aQ
	}
	bh = bg
	aG = g + 1
	bi = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = (bi + bh&223) * -1640531535
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bk != 0 {
		bh = bk
		aG = aG + 1
		bi = bj
		goto aR
	}
	aH = bj
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if bl != 0 {
		goto aT
	}
	bn = c + 460
	aI = c + 464
aU:
	bo = 20090996
	bp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bp == 0 {
		aM = bo
		aN = aI
		goto e
	}
	bq = aI
	br = bp
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aH != cG {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aJ = cH
	aK = g
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL == bs {
		goto aX
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[13]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[13]))))
	if cI != cJ {
		goto g
	}
aY:
	bt = 1
	aJ = aJ + bt
	aK = aK + bt
	goto aW
aO:
	aE = aD
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+152)) = uint8(cC)
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF != 0 {
		aE = aF
		goto aZ
	}
	bf = aF
	goto aP
aQ:
	aH = 0
	goto aS
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cF = base.I32_rem_u_s(aH, cE)
	bm = bl + cF<<3
	bn = bm
	aI = bm + 4
	goto aU
e:
	bv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	d = bv
	W = base.B2i32(H != cK)
	aO = aN
	I = H
	goto C
a0:
	aM = bo
	aN = C
	goto e
g:
	bu = br - 1
	if bu != 0 {
		bq = C
		br = bu
		goto aV
	}
	goto a0
aX:
	if aL != 0 {
		goto aY
	}
	aM = C
	aN = C
	goto e
D:
	if W != 0 {
		bA = W
		bB = aO
		D = I
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = bw
	Y = base.B2i32(bw == 0)
	goto E
F:
	if Y != 0 {
		by = Y
		bz = I
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = cN
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		v = d
		w = X
		x = Z
		y = i
		z = I
		A = 2
		goto a
	}
	goto I
J:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bx = cR
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto N
P:
	bC = D & 255
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aa = base.B2i32(bC != cU)
	aP = bC
	goto Q
R:
	if aa != 0 {
		bH = aa
		ae = aP
		E = D
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = bD
	ac = base.B2i32(bD == 0)
	goto S
T:
	if ac != 0 {
		bF = ac
		bG = D
		goto Z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = cX
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		v = d
		w = ab
		x = ad
		y = i
		z = D
		A = 3
		goto a
	}
	goto W
X:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bE = c1
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto ab
ad:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	c4 = base.B2i32(bI != E&255)
	if bI != E&255 {
		p = d
		q = c4
		r = ae
		s = i
		t = E
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	af = bJ
	ag = base.B2i32(bJ == 0)
	goto ae
af:
	if ag != 0 {
		bK = ag
		goto aj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ah = c6
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		v = d
		w = af
		x = ae
		y = ah
		z = E
		A = 4
		goto a
	}
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto al
am:
	bL = 1
	m.StepsLeft = b - 1
	db = Fn2487(m, c, n, g, bL)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bL {
		v = p
		w = q
		x = r
		y = s
		z = t
		A = 5
		goto a
	}
	u = db
	goto an
ao:
	ai = p
	bM = g
	goto aq
ap:
	J = 7
	goto c
ar:
	bN = dd
	goto as
at:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(j == 6) != 0 {
		goto a1
	}
a2:
	dj = m.G1
	if dj == 0 {
		J = ai
		goto c
	}
	goto au
a1:
	m.StepsLeft = b - 1
	Fn2242(m, c, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		v = ai
		w = u
		x = r
		y = s
		z = t
		A = 6
		goto a
	}
	goto a2
av:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	goto aw
ax:
	m.G0 = l + 16
	m.StepsLeft = b
	return J
}
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cN, cO, cP, cQ, cR, e, cS, cT, cU, cV, cW, cX, cY, cZ, c int32
	var aH, h, bi, G, bj, j, k, c0, c1, c2, c3, c4, c5, c6, l, c7 int32
	var c8, bk, i, f, n, c9, da, db, ak, al, am, dc, bl, dd, de, bm int32
	var df, bn, aI, bo, dg, dh, bp, aJ, bq, di, dj, br, aK, bs, dk, dl int32
	var bt, aL, bu, dm, dn, do, dp, an, ao, U, ap, dq, dr, bv, ds, aM int32
	var dt, du, bw, bx, by, bz, bA, dv, dw, dx, bB, O, aN, V, W, dy int32
	var aq, dz, dA, dB, dC, dD, X, dE, dF, dG, dH, aO, aP, bC, bD, dI int32
	var dJ, dK, dL, dM, dN, dO, bE, dP, dQ, aQ, ar, aR, as, dR, bF, dS int32
	var dT, at, dU, bG, dV, dW, dX, dY, dZ, d0, Y, d1, d2, d3, d4, d5 int32
	var d6, d7, au, d8, bH, d9, ea, o, eb, av, bI, bJ, bK, bL, Z, aa int32
	var ec, bM, ed, bN, ee, bO, bP, bQ, ef, eg, bR, bS, aS, bT, bU, eh int32
	var bV, bW, bX, bY, ei, bZ, aw, b0, b1, ej, b2, ek, b3, el, em, b4 int32
	var ax, b5, b6, en, b7, eo, b8, ep, eq, aT, ay, aU, aV, er, es, b9 int32
	var aW, et, eu, ev, aX, ew, P, ca, Q, cb, az, ex, ey, ez, ab, H int32
	var eA, cc, eB, eC, eD, aY, eE, cd, aZ, eF, eG, eH, J, eI, eJ, eK int32
	var eL, aA, a0, eM, eN, eO, ce, eP, ac, cf, aB, cg, ch, eQ, a1, eR int32
	var a2, aC, a3, eS, eT, eU, aD, aE, a4, a5, eV, eW, eX, ci, eY, eZ int32
	var cj, a6, e0, ck, cl, e1, cm, cn, d, e2, p, q, r, s, t, u int32
	var v, w, e3, e4, e5, e6, e7, e8, g, e9, fa, fb int32
	var ad, fc, fd, fe, ff, fg, I, x, y, z, A, fh, aF, co, cp, fi int64
	var cq, a7, aG, fj, a8, cr, a9, cs, ae, K, R, af, ct, cu, S, ba int64
	var fk, bb, fl, cv, cw, L, bc, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, bd, be, bf, bg, bh, cH, ag, ah, ai, aj, fm, T, cI, cJ, cK int64
	var cL, cM, fn, fo, B, C, D, E, F int64
	N = 0
	ad = 0
	cN = m.G1
	if cN == 2 {
		goto e
	}
	c = l0
	aH = l1
	h = l2
	bi = N
	I = ad
	G = N
	bj = N
	x = ad
	y = ad
	z = ad
	A = ad
	j = N
	k = N
f:
	c0 = m.G1
	if c0 == 2 {
		goto g
	}
	l = N
h:
	c7 = m.G1
	if c7 == 0 {
		goto i
	}
	i = aH
	f = bi
	n = bj
j:
	c9 = m.G1
	if c9 == 0 {
		goto k
	}
	ak = i
	al = h
	am = f
l:
	dc = m.G1
	bl = 0
	if base.B2i32(dc == bl)|base.B2i32(l == bl) != 0 {
		goto m
	}
	bm = ak
n:
	df = m.G1
	if df == 0 {
		goto o
	}
	bn = bm
	aI = al
	bo = am
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	bp = bn
	aJ = aI
	bq = bo
r:
	di = m.G1
	if di == 0 {
		goto s
	}
	br = bp
	aK = aJ
	bs = bq
t:
	dk = m.G1
	if dk == 0 {
		goto u
	}
	bt = br
	aL = aK
	bu = bs
v:
	dm = m.G1
	if dm == 0 {
		goto w
	}
	an = bt
	ao = aL
	U = bu
	aF = I
	ap = G
x:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	aM = an
z:
	dt = m.G1
	if dt == 0 {
		goto A
	}
	bw = aM
	cs = aF
	ae = x
	K = y
	R = A
B:
	bx = bw
	by = ao
	bz = U
	af = cs
	bA = ap
	ct = z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto D
	}
	bB = bx
	O = bz
	S = af
E:
	aN = bB
	V = by
	W = bA
	ba = ct
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	L = ba
H:
	d5 = m.G1
	if d5 == 0 {
		goto I
	}
	au = aN
J:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
	o = au
L:
	eb = m.G1
	if eb == 0 {
		goto M
	}
	Z = V
	aa = W
N:
	ec = m.G1
	if ec == 0 {
		goto O
	}
	bO = o
	bP = Z
	bQ = aa
P:
	ef = m.G1
	if ef == 0 {
		goto Q
	}
	bR = bP
R:
	bS = bO
	aS = bR
	bT = O
	bU = bQ
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
U:
	bV = bS
	bW = aS
	bX = bT
	bY = bU
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
	bZ = bV
	aw = bW
	b0 = bX
	cx = S
	b1 = bY
	cy = ae
	cz = K
	cA = L
	cB = R
X:
	ej = m.G1
	if ej == 0 {
		goto Y
	}
	b4 = bZ
	ax = aw
	b5 = b0
	cC = cx
	b6 = b1
	cD = cy
	cE = cz
	cF = cA
	cG = cB
Z:
	en = m.G1
	if en == 0 {
		goto aa
	}
	aT = b4
	ay = ax
	aU = b5
	bd = cC
	aV = b6
	be = cD
	bf = cE
	bg = cF
	bh = cG
ab:
	er = m.G1
	if er == 0 {
		goto ac
	}
	aW = c
ad:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 4) != 0 {
		goto ae
	}
	aX = aW
af:
	ew = m.G1
	if ew == 0 {
		goto ag
	}
	P = aX
	ca = aT
	Q = ay
	cb = aU
	cH = bd
	az = aV
	ag = be
	ah = bf
	ai = bg
	aj = bh
ah:
	ex = m.G1
	if ex == 0 {
		goto ai
	}
	ab = ca
	H = cb
	T = cH
aj:
	eA = m.G1
	if ab != 0 {
		goto ak
	}
	cc = 1
al:
	if cc != 0 {
		goto am
	}
	aZ = ab
an:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
	J = aZ
ap:
	eI = m.G1
	if eI == 0 {
		goto aq
	}
	aA = P
	a0 = az
ar:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 7) != 0 {
		goto as
	}
	ce = aA
at:
	eP = m.G1
	if eP == 0 {
		goto au
	}
	ac = ce
	cf = J
	aB = Q
	cg = H
	cI = T
	ch = a0
	cJ = ag
	cK = ah
	cL = ai
	cM = aj
av:
	eQ = m.G1
	if eQ == 0 {
		goto aw
	}
	a2 = cf
	aC = cg
	a3 = ch
ax:
	eS = m.G1
	if eS == 0 {
		goto ay
	}
	aD = a2
	aE = a3
	a4 = j
	a5 = k
az:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(l == 8) != 0 {
		goto aA
	}
	ci = aE
aB:
	eY = m.G1
	if eY == 0 {
		goto aC
	}
	cj = aD
aD:
	a6 = cj
c:
	e0 = m.G1
	if e0 == 0 {
		goto aE
	}
	ck = aB
	cl = aC
aF:
	e1 = m.G1
	if e1 == 0 {
		goto aG
	}
	cn = cl
aH:
	d = cn
a:
	e2 = m.G1
	if e2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 72
	cR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fd = *(*int64)(unsafe.Add(a, uint32(e)+32))
	fe = *(*int64)(unsafe.Add(a, uint32(e)+40))
	ff = *(*int64)(unsafe.Add(a, uint32(e)+48))
	fg = *(*int64)(unsafe.Add(a, uint32(e)+56))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cS
	aH = cZ
	h = cT
	bi = cU
	I = fc
	G = cV
	bj = cW
	x = fd
	y = fe
	z = fg
	A = ff
	j = cX
	k = cY
	goto f
b:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = w
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = v
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 72
	m.StepsLeft = b
	return 0
g:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	l = c6
	goto h
i:
	c8 = m.G0
	bk = c8 - 160
	m.G0 = bk
	i = aH - 1
	f = 12
	n = bk
	goto j
k:
	switch i {
	case 0:
		bn = i
		aI = h
		bo = f
		goto p
	default:
		d = f
		goto a
	case 3:
		bp = i
		aJ = h
		bq = f
		goto r
	case 4:
		bt = i
		aL = h
		bu = f
		goto v
	case 5:
		br = i
		aK = h
		bs = f
		goto t
	case 9:
		bZ = i
		aw = h
		b0 = f
		cx = I
		b1 = G
		cy = x
		cz = y
		cA = z
		cB = A
		goto X
	case 11:
		aT = i
		ay = h
		aU = f
		bd = I
		aV = G
		be = x
		bf = y
		bg = z
		bh = A
		goto ab
	case 12:
		b4 = i
		ax = h
		b5 = f
		cC = I
		b6 = G
		cD = x
		cE = y
		cF = z
		cG = A
		goto Z
	case 15:
		P = c
		ca = i
		Q = h
		cb = f
		cH = I
		az = G
		ag = x
		ah = y
		ai = z
		aj = A
		goto ah
	case 19:
		ac = c
		cf = i
		aB = h
		cg = f
		cI = I
		ch = G
		cJ = x
		cK = y
		cL = z
		cM = A
		goto av
	case 39:
		ck = h
		cl = f
		goto aF
	case 42:
	}
	da = *(*int32)(unsafe.Add(a, _consts[14]))
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = db
	al = da
	am = 0
	goto l
m:
	m.StepsLeft = b - 1
	dd = m.T0[al].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		p = c
		q = ak
		r = al
		s = am
		B = I
		t = G
		C = x
		D = y
		E = z
		F = A
		u = j
		v = k
		w = 0
		goto b
	}
	bm = dd
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	d = am
	goto a
q:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dh
	d = 0
	goto a
s:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj
	d = 0
	goto a
u:
	dl = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dl
	d = 0
	goto a
w:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if !(dn <= 0) {
		fh = *(*int64)(unsafe.Add(a, uint32(aL)))
		do = *(*int32)(unsafe.Add(a, _consts[15]))
		dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
		an = dp
		ao = n + 16
		U = 0
		aF = fh
		ap = do
		goto x
	}
	d = 0
	goto a
y:
	m.StepsLeft = b - 1
	dr = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, an, ao)
	a = m.M
	b = m.StepsLeft
	bv = 1
	ds = m.G1
	if ds == bv {
		p = c
		q = an
		r = ao
		s = U
		B = aF
		t = ap
		C = x
		D = y
		E = z
		F = A
		u = j
		v = k
		w = bv
		goto b
	}
	aM = dr
	goto z
A:
	if aM != 0 {
		goto aJ
	}
	co = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	cp = co + aF - 1
	fi = base.I64_rem_s(cp, co)
	cq = cp - fi
	a7 = *(*int64)(unsafe.Add(a, uint32(n)+64))
	if cq <= a7 {
		d = U
		goto a
	}
	aG = int64(*(*int32)(unsafe.Add(a, uint32(n)+72)))
	fj = base.I64_rem_s(a7, aG)
	a8 = fj ^ -1 + a7 + aG
	cr = cq - 1
	a9 = cr + aG
	du = base.B2i32(a9 <= a8)
	if a9 <= a8 {
		d = U
		goto a
	}
	bw = du
	cs = a8
	ae = aG
	K = cr
	R = a9
	goto B
aJ:
	d = 1802
	goto a
D:
	dw = base.B2i32(af < K)
	if af < K {
		goto aK
	}
	cu = K
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = dw
	O = dx
	S = cu
	goto E
aK:
	cu = af
	goto aL
G:
	aq = 0
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	aO = O
	bb = S
	aP = aq
	bC = aq
	bD = aq
aN:
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	bE = aq
aP:
	dP = m.G1
	if dP == 0 {
		goto aQ
	}
	ar = aP
	aR = bC
	as = bD
aR:
	dR = m.G1
	bF = 0
	if base.B2i32(dR == bF)|base.B2i32(bE == bF) != 0 {
		goto aS
	}
	at = ar
aT:
	dU = m.G1
	if dU == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d4 = m.G1
	if d4 == 1 {
		p = c
		q = aN
		r = V
		s = O
		B = S
		t = W
		C = ae
		D = K
		E = ba
		F = R
		u = j
		v = k
		w = 2
		goto b
	}
	L = cw
	goto H
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 24
	dD = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(X)))
	fk = *(*int64)(unsafe.Add(a, uint32(X)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(X)+20))
	aO = dE
	bb = fk
	aP = dF
	bC = dH
	bD = dG
	goto aN
aV:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = aR
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 24
	cw = 0
	goto d
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bE = dO
	goto aP
aQ:
	dQ = m.G0
	aQ = dQ - 16
	m.G0 = aQ
	ar = aP & 255
	aR = aQ + 8
	as = aQ
	goto aR
aS:
	m.StepsLeft = b - 1
	dS = Fn12366(m, aO, bb, ar, aR)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aV
	}
	at = dS
	goto aT
aU:
	if at != 0 {
		goto aW
	}
	fl = *(*int64)(unsafe.Add(a, uint32(as)+8))
	cv = fl
aX:
	m.G0 = as + 16
	cw = cv
	goto d
aW:
	if at == 76 {
		goto aY
	}
	bG = at
aZ:
	*(*int32)(unsafe.Add(a, _consts[16])) = bG
	cv = -1
	goto aX
aY:
	bG = 70
	goto aZ
I:
	d6 = base.B2i32(L < 0)
	if L < 0 {
		bO = d6
		bP = V
		bQ = W
		goto P
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[17]))
	au = d7
	goto J
K:
	bH = 1
	m.StepsLeft = b - 1
	d9 = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, O, 17014558, bH)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == bH {
		p = c
		q = au
		r = V
		s = O
		B = S
		t = W
		C = ae
		D = K
		E = L
		F = R
		u = j
		v = k
		w = 3
		goto b
	}
	o = d9
	goto L
M:
	av = *(*int32)(unsafe.Add(a, _consts[16]))
	bI = 0
	bJ = base.B2i32(bI <= o)
	if bJ == bI {
		goto a0
	}
	bL = bJ
a1:
	Z = av
	aa = bL
	goto N
a0:
	bK = base.B2i32(av == 27)
	if av == 27 {
		aN = o
		V = av
		W = bK
		ba = L
		goto F
	}
	bL = bK
	goto a1
O:
	bM = base.B2i32(o < 0)
	if o < 0 {
		bS = o
		aS = Z
		bT = bM
		bU = aa
		goto S
	}
	ed = base.B2i32(o != 1)
	if o != 1 {
		bV = ed
		bW = Z
		bX = bM
		bY = aa
		goto V
	}
	bN = 0
	bc = S + ae
	ee = base.B2i32(R <= bc)
	if R <= bc {
		d = bN
		goto a
	}
	bx = ee
	by = Z
	bz = bN
	af = bc
	bA = aa
	ct = L
	goto C
Q:
	eg = *(*int32)(unsafe.Add(a, _consts[16]))
	bR = eg
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	goto U
W:
	d = 778
	goto a
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b2 < 0 {
		goto a2
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if b2 == 0 {
		goto a3
	}
	em = b3 | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(em)
	d = 0
	goto a
a2:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = int32(uint32(ek)>>2) & 1
	d = 0
	goto a
a3:
	el = b3 & 65531
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(el)
	d = 0
	goto a
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b7 < 0 {
		goto a4
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if b7 == 0 {
		goto a5
	}
	eq = b8 | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(eq)
	d = 0
	goto a
a4:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = int32(uint32(eo)>>4) & 1
	d = 0
	goto a
a5:
	ep = b8 & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ep)
	d = 0
	goto a
ac:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	aW = b9
	goto ad
ae:
	m.StepsLeft = b - 1
	eu = Fn2195(m, 16819720, n)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		p = aW
		q = aT
		r = ay
		s = aU
		B = bd
		t = aV
		C = be
		D = bf
		E = bg
		F = bh
		u = j
		v = k
		w = 4
		goto b
	}
	aX = eu
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX
	d = 0
	goto a
ai:
	ey = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fm = int64(*(*int32)(unsafe.Add(a, uint32(ey)+8)))
	ez = *(*int32)(unsafe.Add(a, _consts[18]))
	ab = ez
	H = 0
	T = fm
	goto aj
ak:
	cc = eA
	goto al
am:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 5) != 0 {
		goto a6
	}
	aY = ab
a7:
	eE = m.G1
	if aY != 0 {
		goto a8
	}
	cd = 1
a9:
	if cd == 0 {
		d = H
		goto a
	}
	aZ = aY
	goto an
a6:
	m.StepsLeft = b - 1
	eC = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		p = P
		q = ab
		r = Q
		s = H
		B = T
		t = az
		C = ag
		D = ah
		E = ai
		F = aj
		u = j
		v = k
		w = 5
		goto b
	}
	aY = eC
	goto a7
a8:
	cd = eE
	goto a9
ao:
	m.StepsLeft = b - 1
	eG = Fn2174(m, T)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		p = P
		q = aZ
		r = Q
		s = H
		B = T
		t = az
		C = ag
		D = ah
		E = ai
		F = aj
		u = j
		v = k
		w = 6
		goto b
	}
	J = eG
	goto ap
aq:
	eJ = base.B2i32(J == 0)
	if J == 0 {
		d = H
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	aA = eL
	a0 = eJ
	goto ar
as:
	m.StepsLeft = b - 1
	eN = Fn2201(m, aA, J)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		p = aA
		q = J
		r = Q
		s = H
		B = T
		t = a0
		C = ag
		D = ah
		E = ai
		F = aj
		u = j
		v = k
		w = 7
		goto b
	}
	ce = eN
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(Q))) = J
	d = H
	goto a
aw:
	a1 = 0
	eR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	a2 = a1
	aC = a1
	a3 = base.B2i32(eR == a1)
	goto ax
ay:
	if a3 != 0 {
		a6 = a2
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	eU = *(*int32)(unsafe.Add(a, _consts[19]))
	aD = 1
	aE = eT
	a4 = n + 16
	a5 = eU
	goto az
aA:
	m.StepsLeft = b - 1
	eW = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, aE, a4)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		p = ac
		q = aD
		r = aB
		s = aC
		B = cI
		t = aE
		C = cJ
		D = cK
		E = cL
		F = cM
		u = a4
		v = a5
		w = 8
		goto b
	}
	ci = eW
	goto aB
aC:
	if ci != 0 {
		a6 = aD
		goto c
	}
	fn = *(*int64)(unsafe.Add(a, uint32(n)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fo = *(*int64)(unsafe.Add(a, uint32(eZ)+8))
	cj = base.B2i32(fn != fo)
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6
	d = aC
	goto a
aG:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm
	cn = cm
	goto aH
aI:
	m.G0 = n + 160
	m.StepsLeft = b
	return d
}
func Fn2712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var F, b0, b1, b2, b3, b4, g, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, f, i, j, V, W, b, a7, a8, a9, ba, bb, l, ch int32
	var ci, cj, ck, cl, cm, cn, n, co, cp, aK, bc, cq, aL, I, J, A int32
	var cr, cs, ag, X, ct, bd, cu, Y, cv, cw, cx, be, cy, cz, B, cA int32
	var cB, bf, bg, bh, e, cC, bi, ah, C, cD, cE, ai, cF, bj, cG, bk int32
	var cH, bl, cI, cJ, aj, cK, cL, cM, cN, cO, cP, cQ, cR, K, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, bm, c0, c1, c2, bn, c3, c4, c5, c6, c7 int32
	var c8, c9, bo, da, db, dc, dd, de, bp, df, dg, Z, dh, bq, br, bs int32
	var aa, L, di, ak, bt, dj, N, al, dk, dl, am, dm, dn, do, aM, dp int32
	var dq, bu, dr, ds, bv, bw, bx, by, aN, dt, du, an, dv, dw, ao, O int32
	var P, dx, dy, ab, dz, bz, dA, dB, dC, ap, dD, bA, bB, dE, bC, aO int32
	var dF, dG, dH, aq, dI, bD, bE, dJ, ar, dK, bF, dL, as, Q, ac, dM int32
	var dN, dO, at, dP, aP, bG, dQ, au, aQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, R, dZ, d0, d1, d2, d3, d4, d5, d6, bH, d7, d8, d9, bI, ea int32
	var eb, ec, ed, ee, ef, eg, bJ, eh, ei, ej, ek, el, em, en, bK, bL int32
	var G, av, eo, aR, aw, ax, ep, ay, eq, er, es, aS, et, eu, ev, aT int32
	var aU, ew, ex, ey, aV, ez, az, aA, aW, aX, aY, eA, eB, aZ, a0, eC int32
	var eD, eE, aB, eF, c, bM, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var bN, eQ, bO, eR, eS, eT, eU, bP, bQ, bR, eV, a1, eW, aC, eX, eY int32
	var eZ, e0, bS, ad, e1, e2, e3, aD, e4, o, p, q, r, s, t, u int32
	var e5, e6, e7, e8, e9, fa, h, fb, fc, fd int32
	var bT, fe, ff, fg, k, z, v, aE, fh, H, fi, fj, bU, S, ae, D int64
	var a2, bV, aF, T, E, af, bW, aG, fk, fl, bX, a3, bY, aH, aI, fm int64
	var U, aJ, a4, a5, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, a6, bZ, w, x, y int64
	_, _ = dq, dr
	F = 0
	bT = 0
	b0 = m.G1
	if b0 == 2 {
		goto j
	}
	f = l0
	i = l1
	j = l2
	k = l3
	V = l4
	W = l5
	b = l6
	a7 = F
	a8 = F
	a9 = F
	ba = F
	z = bT
	bb = F
	l = F
	v = bT
k:
	ch = m.G1
	if ch == 2 {
		goto l
	}
	n = F
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	aL = a7
	I = a8
	J = a9
	A = ba
o:
	cr = m.G1
	if cr == 0 {
		goto p
	}
	ag = aL
	X = bb
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	Y = ag
s:
	cv = m.G1
	if cv|Y == 0 {
		goto t
	}
	cx = m.G1
	be = 0
	if base.B2i32(cx == be)|base.B2i32(n == be) != 0 {
		goto u
	}
	B = J
v:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	bg = Y
x:
	bh = bg
	e = B
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	ah = bh
	C = I
A:
	cD = m.G1
	if cD == 0 {
		goto B
	}
	ai = ah
C:
	cF = m.G1
	if cF == 0 {
		goto D
	}
	aj = ai
	H = z
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	S = v
G:
	dg = m.G1
	if dg == 0 {
		goto H
	}
	br = aj
	bs = C
I:
	aa = br
	L = bs
	ae = H
	D = S
c:
	di = m.G1
	if di == 0 {
		goto J
	}
	N = aa
	al = L
	aF = ae
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	am = al
M:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	aM = am
O:
	dp = m.G1
	if dp == 0 {
		goto P
	}
	bw = aM
	bx = l
Q:
	by = bw
	aN = bx
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	an = by
T:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	ao = N
	O = an
	T = aF
	P = aN
	E = D
e:
	dx = m.G1
	if dx == 0 {
		goto W
	}
	ab = ao
X:
	dz = m.G1
	if ab != 0 {
		goto Y
	}
	bz = 1
Z:
	if bz != 0 {
		goto aa
	}
	bB = ab
ab:
	dE = m.G1
	if dE == 0 {
		goto ac
	}
	aO = bB
	af = T
ad:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	aq = aO
af:
	dI = m.G1
	if aq != 0 {
		goto ag
	}
	bD = 1
ah:
	if bD == 0 {
		ar = aq
		aG = af
		goto ai
	}
	bE = aq
	bW = af
aj:
	dJ = m.G1
	if dJ == 0 {
		goto ak
	}
	ar = bE
	aG = bW
ai:
	dK = m.G1
	if dK == 0 {
		goto al
	}
	as = ar
	Q = O
	ac = P
am:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(n == 6) != 0 {
		goto an
	}
	at = as
ao:
	dP = m.G1
	if dP == 0 {
		goto ap
	}
	au = f
	aQ = at
aq:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(n == 7) != 0 {
		goto ar
	}
	a3 = k
as:
	en = m.G1
	if en == 0 {
		goto at
	}
au:
	bK = au
	bY = a3
	bL = aQ
	G = Q
	aH = aG
	av = ac
	aI = E
av:
	eo = m.G1
	if eo == 0 {
		goto aw
	}
	aw = bK
	U = bY
	ax = bL
ax:
	ep = m.G1
	if ep == 0 {
		goto ay
	}
	ay = aw
az:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(n == 8) != 0 {
		goto aA
	}
	aS = ax
aB:
	et = m.G1
	if et == 0 {
		goto aC
	}
	aT = ay
	aU = aS
aD:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(n == 9) != 0 {
		goto aE
	}
	aV = aU
aF:
	ez = m.G1
	if ez == 0 {
		goto aG
	}
	az = aT
	aJ = U
	aA = aV
	aW = G
	aX = e
	a4 = aH
	aY = av
	a5 = aI
g:
	eA = m.G1
	if eA == 0 {
		goto aH
	}
	aZ = az
	a0 = i
aI:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(n == 10) != 0 {
		goto aJ
	}
	aB = aA
aK:
	eF = m.G1
	if eF == 0 {
		goto aL
	}
	bS = aB
aM:
	ad = bS
d:
	e1 = m.G1
	if e1 == 0 {
		goto aN
	}
aO:
	aD = ad
f:
	e4 = m.G1
	if e4 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 72
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ff = *(*int64)(unsafe.Add(a, uint32(g)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+60))
	fg = *(*int64)(unsafe.Add(a, uint32(g)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b5
	i = cg
	j = b6
	k = fe
	V = b7
	W = b8
	b = b9
	a7 = ca
	a8 = cb
	a9 = cc
	ba = cd
	z = ff
	bb = ce
	l = cf
	v = fg
	goto k
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = u
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = t
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = y
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 72
	m.StepsLeft = d
	return 0
l:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = cn
	goto m
n:
	if 128 <= uint32(j) {
		goto aQ
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))))
	aK = cp
aR:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	aL = 18
	I = base.B2i32(cq < aK)
	J = bc
	A = aK
	goto o
aQ:
	aK = int32(uint32(j-12) >> 1)
	goto aR
p:
	if I != 0 {
		aD = aL
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ag = base.B2i32(uint32(A) < 4001)
	X = cs
	goto q
r:
	if ag != 0 {
		az = f
		aJ = k
		aA = ag
		aW = I
		aX = J
		a4 = z
		aY = l
		a5 = v
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bd != 0 {
		az = f
		aJ = k
		aA = bd
		aW = I
		aX = J
		a4 = z
		aY = l
		a5 = v
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	Y = base.B2i32(cu&16 == 0)
	goto s
t:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+80))
	bh = Y
	e = cw
	goto y
u:
	m.StepsLeft = d - 1
	cy = Fn2190(m, J, 32)
	a = m.M
	d = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		o = f
		p = i
		w = k
		q = Y
		r = I
		s = J
		x = z
		t = l
		y = v
		u = 0
		goto a
	}
	B = cy
	goto v
w:
	if B != 0 {
		aE = 0
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = aE
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = aE
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = aE
		*(*int64)(unsafe.Add(a, uint32(B))) = aE
		*(*int32)(unsafe.Add(a, uint32(f)+80)) = B
		cB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		bf = cB | 16
		*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(bf)
		bg = bf
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 0
	m.StepsLeft = d
	return 7
z:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = base.B2i32(bi == 0)
	C = bi
	goto A
B:
	if ah != 0 {
		ao = ah
		O = C
		T = z
		P = l
		E = v
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = base.B2i32(cE != i)
	goto C
D:
	if ai != 0 {
		aa = ai
		L = C
		ae = z
		D = v
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cG = base.B2i32(bj != V)
	if bj != V {
		aa = cG
		L = C
		ae = z
		D = v
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cH = base.B2i32(bk != W)
	if bk != W {
		aa = cH
		L = C
		ae = z
		D = v
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cI = base.B2i32(bl != j)
	if bl != j {
		aa = cI
		L = C
		ae = z
		D = v
		goto c
	}
	fh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aj = cJ
	H = fh
	goto E
F:
	cL = m.G1
	if cL == 2 {
		goto aS
	}
	K = aj
aT:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aU
	}
	bm = 0
aV:
	if base.B2i32(cS == 0)|base.B2i32(bm == 0) != 0 {
		goto aW
	}
aX:
	c1 = m.G1
	if c1 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = 1
	df = m.G1
	if df == bp {
		o = f
		p = i
		w = k
		q = aj
		r = C
		s = e
		x = H
		t = l
		y = v
		u = bp
		goto a
	}
	S = bU
	goto G
aS:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	K = cR
	goto aT
aZ:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + bo
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = K
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + bo
	bU = 0
	goto h
aU:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bm = cZ
	goto aV
aW:
	m.StepsLeft = d - 1
	Fn2343(m, K)
	a = m.M
	d = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aZ
	}
	goto aX
aY:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(c2)+36)))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+116))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(bn)+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	bU = fi*(fj-1) + base.I64_extend_i32_s(c3-c4)
	goto h
H:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = base.B2i32(H == S)
	if H == S {
		bK = f
		bY = k
		bL = dh
		G = Z
		aH = H
		av = l
		aI = S
		goto av
	}
	bq = base.B2i32(Z == 0)
	if Z == 0 {
		ao = bq
		O = Z
		T = H
		P = l
		E = S
		goto e
	}
	br = bq
	bs = Z
	goto I
J:
	ak = L - 8
	a2 = *(*int64)(unsafe.Add(a, uint32(ak)))
	bt = base.B2i32(uint64(a2) < 2)
	if bt != 0 {
		dj = *(*int32)(unsafe.Add(a, _consts[22]))
		N = ak
		al = base.B2i32(dj == 0)
		aF = a2
		goto K
	}
	bV = a2 - 1
	*(*int64)(unsafe.Add(a, uint32(ak))) = bV
	ao = ak
	O = bt
	T = bV
	P = l
	E = D
	goto e
L:
	if al != 0 {
		by = al
		aN = l
		goto R
	}
	dl = *(*int32)(unsafe.Add(a, _consts[23]))
	am = dl
	goto M
N:
	m.StepsLeft = d - 1
	dn = m.T0[am].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	d = m.StepsLeft
	do = m.G1
	if do == 1 {
		o = f
		p = i
		w = k
		q = N
		r = am
		s = e
		x = aF
		t = l
		y = D
		u = 2
		goto a
	}
	aM = dn
	goto O
P:
	dq = 20090600
	bu = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bu - aM
	dr = 20090636
	ds = *(*int32)(unsafe.Add(a, _consts[25]))
	bv = ds - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bv
	bw = bv
	bx = bu
	goto Q
S:
	du = *(*int32)(unsafe.Add(a, _consts[26]))
	an = du
	goto T
U:
	m.StepsLeft = d - 1
	m.T0[an].(func(*base.Module, int32))(m, N)
	a = m.M
	d = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = f
		p = i
		w = k
		q = N
		r = an
		s = e
		x = aF
		t = aN
		y = D
		u = 3
		goto a
	}
	goto V
W:
	dy = *(*int32)(unsafe.Add(a, _consts[18]))
	ab = dy
	goto X
Y:
	bz = dz
	goto Z
aa:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(n == 4) != 0 {
		goto a0
	}
	ap = ab
a1:
	dD = m.G1
	if ap != 0 {
		goto a2
	}
	bA = 1
a3:
	if bA == 0 {
		bE = ap
		bW = T
		goto aj
	}
	bB = ap
	goto ab
a0:
	m.StepsLeft = d - 1
	dB = Fn2170(m)
	a = m.M
	d = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		o = f
		p = i
		w = k
		q = ab
		r = O
		s = e
		x = T
		t = P
		y = E
		u = 4
		goto a
	}
	ap = dB
	goto a1
a2:
	bA = dD
	goto a3
ac:
	bC = A + 12
	aO = bC
	af = base.I64_extend_i32_u(bC)
	goto ad
ae:
	m.StepsLeft = d - 1
	dG = Fn2174(m, af)
	a = m.M
	d = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = f
		p = i
		w = k
		q = aO
		r = O
		s = e
		x = af
		t = P
		y = E
		u = 5
		goto a
	}
	aq = dG
	goto af
ag:
	bD = dI
	goto ah
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d
	return 7
al:
	*(*int64)(unsafe.Add(a, uint32(ar))) = 1
	bF = ar + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	dL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	as = dL
	Q = bF
	ac = base.I32_wrap_i64(k)
	goto am
an:
	m.StepsLeft = d - 1
	dN = Fn2416(m, as, ac, A, Q, 0)
	a = m.M
	d = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		o = f
		p = i
		w = k
		q = as
		r = Q
		s = e
		x = aG
		t = ac
		y = E
		u = 6
		goto a
	}
	at = dN
	goto ao
ap:
	if at != 0 {
		aD = at
		goto f
	}
	aP = Q + A
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(bG)
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	au = dQ
	aQ = aP
	goto aq
ar:
	dS = m.G1
	if dS == 2 {
		goto a4
	}
	R = au
a5:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto a6
	}
	bH = 0
a7:
	if base.B2i32(dZ == 0)|base.B2i32(bH == 0) != 0 {
		goto a8
	}
a9:
	d8 = m.G1
	if d8 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		o = au
		p = i
		w = k
		q = aQ
		r = Q
		s = e
		x = aG
		t = ac
		y = E
		u = 7
		goto a
	}
	a3 = bX
	goto as
a4:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	R = dY
	goto a5
bb:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bJ
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = R
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bJ
	bX = 0
	goto i
a6:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bH = d6
	goto a7
a8:
	m.StepsLeft = d - 1
	Fn2343(m, R)
	a = m.M
	d = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto bb
	}
	goto a9
ba:
	d9 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(d9)+36)))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+116))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(bI)+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(R)+40))
	eb = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	bX = fk*(fl-1) + base.I64_extend_i32_s(ea-eb)
	goto i
at:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a3
	goto au
aw:
	aR = G - 8
	fm = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = fm + 1
	aw = base.B2i32(j&1 == 0)
	U = base.I64_extend_i32_u(A)
	ax = aR
	goto ax
ay:
	if aw != 0 {
		aT = aw
		aU = ax
		goto aD
	}
	ay = X | 128
	goto az
aA:
	m.StepsLeft = d - 1
	er = Fn2238(m, b, G, U, ay, 1354)
	a = m.M
	d = m.StepsLeft
	es = m.G1
	if es == 1 {
		o = ay
		p = i
		w = U
		q = ax
		r = G
		s = e
		x = aH
		t = av
		y = aI
		u = 8
		goto a
	}
	aS = er
	goto aB
aC:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	ev = eu | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ev)
	ad = aS
	goto d
aE:
	m.StepsLeft = d - 1
	ex = Fn2238(m, b, G, U, 0, 1354)
	a = m.M
	d = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		o = aT
		p = i
		w = U
		q = aU
		r = G
		s = e
		x = aH
		t = av
		y = aI
		u = 9
		goto a
	}
	aV = ex
	goto aF
aG:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(X)
	ad = aV
	goto d
aH:
	eB = *(*int32)(unsafe.Add(a, uint32(az)+36))
	aZ = eB
	a0 = base.I32_wrap_i64(aJ)
	goto aI
aJ:
	m.StepsLeft = d - 1
	eD = Fn2344(m, aZ, a0, A, b)
	a = m.M
	d = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		o = aZ
		p = a0
		w = aJ
		q = aA
		r = aW
		s = aX
		x = a4
		t = aY
		y = a5
		u = 10
		goto a
	}
	aB = eD
	goto aK
aL:
	if aB != 0 {
		aD = aB
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch j {
	case 0, 11:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	case 7:
		goto bj
	case 8, 9:
		goto bk
	case 10:
		goto bl
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(j-12) >> (uint(a1) % 32))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(j&a1<<(uint(a1)%32))+uint32(_consts[21]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eW)
b:
	aC = 0
	if j&1 == aC {
		ad = aC
		goto d
	}
	if X != 1 {
		ad = aC
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(A+eX))) = uint8(eY)
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e0 = eZ | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(e0)
	bS = aC
	goto aM
bk:
	eV = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eV)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(j - 8)
	goto b
bj:
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	a6 = fA + (fB<<48 | fC<<56 | fD<<40 | fE<<32 | fF<<24 | fG<<16 | fH<<8)
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	bP = 8
	if a6&4503599627370495 != 0 {
		goto bm
	}
	bQ = bP
bn:
	bZ = 9218868437227405312
	if a6&bZ != bZ {
		goto bo
	}
	bR = bQ
bp:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bR)
	goto b
bi:
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	eU = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eU)
	*(*int64)(unsafe.Add(a, uint32(b))) = fs + (fy<<48 | fz<<56 | fx<<40 | fw<<32 | fv<<24 | fu<<16 | ft<<8)
	goto b
bh:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eS = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eT = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eT)
	*(*int64)(unsafe.Add(a, uint32(b))) = fo | (fq<<16 | fr<<24 | fp<<8) | base.I64_extend_i32_u(eR|eS<<8)<<32
	goto b
bg:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	eQ = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eQ)
	bO = 16711935
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(base.I32_rotr(bN, int32(24))&bO | base.I32_rotr(bN&bO, int32(8)))
	goto b
bf:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eO = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	eP = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eP)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(eM | (eN<<8 | eO<<16))
	goto b
be:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eK = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	eL = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eL)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(eJ | eK<<8)
	goto b
bd:
	fn = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	eI = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eI)
	*(*int64)(unsafe.Add(a, uint32(b))) = fn
	goto b
bc:
	eH = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eH)
	goto b
bl:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	eG = 1025
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eG)
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	goto b
bm:
	bQ = 1
	goto bn
bo:
	bR = bP
	goto bp
aN:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e3 = e2 & 49151
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(e3)
	goto aO
aP:
	m.StepsLeft = d
	return aD
}
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b8, b9, ca, cb, cc, j, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, b, e, J, d, K, h, bk, bl, aF, ad, L, G int32
	var aG, cq, cr, cs, ct, cu, cv, cw, q, cx, cy, bm, cz, ae, f, cA int32
	var aH, cB, bn, Q, bo, af, bp, cC, bq, aI, cD, cE, ag, p, r, g int32
	var cF, R, br, cG, bs, bt, aJ, ah, cH, bu, cI, cJ, aK, cK, aL, N int32
	var cL, bv, cM, bw, S, T, cN, bx, cO, cP, by, cQ, aM, cR, aN, cS int32
	var cT, cU, bz, U, aO, aP, cV, bA, bB, bC, bD, cW, cX, V, H, cY int32
	var cZ, I, c0, c1, W, bE, ai, c2, bF, bG, c3, bH, bI, bJ, bK, c4 int32
	var aQ, l, n, o, i, O, c5, bL, c6, c7, c8, aj, c9, da, db, X int32
	var dc, Y, dd, aR, bM, ak, aS, de, df, dg, bN, bO, dh, aT, bP, al int32
	var P, Z, di, am, dj, dk, aU, aV, dl, bQ, an, aW, dm, dn, do, ao int32
	var dp, dq, dr, bR, bS, bT, bU, bV, aX, ds, aY, bW, dt, bX, aa, bY int32
	var ap, du, dv, aq, bZ, b0, b1, dw, ab, aZ, ar, as, b2, dx, dy, b3 int32
	var dz, dA, b4, dB, at, dC, a0, dD, b5, b6, a1, dE, dF, au, a2, a3 int32
	var a4, a5, dG, dH, dI, a6, b7, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, dJ, av, aw, ax, ac, ay, az, aA, aB, aC, aD, aE, dK, bi int32
	var bj, dL, dM, t, dN, u, v, w, x, y, z, A, B, C, D, E int32
	var F, dO, dP, dQ, dR, dS, dT, k, dU, dV, dW int32
	s = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	b = l0
	e = l1
	J = l2
	d = l3
	K = l4
	h = l5
	bk = s
	bl = s
	aF = s
	ad = s
	L = s
	G = s
	aG = s
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	q = s
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	ae = bk
	f = bl
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	ag = K
	p = ae
	r = aF
	g = aG
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	aJ = ag
	ah = ad
s:
	cH = m.G1
	bu = 0
	if base.B2i32(cH == bu)|base.B2i32(q == bu) != 0 {
		goto t
	}
	aK = aJ
u:
	cK = m.G1
	if cK == 0 {
		U = aK
		aO = p
		aP = ah
		goto e
	}
	aL = aK
	N = ah
f:
	cL = m.G1
	if cL == 0 {
		goto v
	}
	S = aL
	T = p
w:
	cN = m.G1
	if S != 0 {
		goto x
	}
	bx = 1
y:
	if bx != 0 {
		goto z
	}
	aN = S
A:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
	bz = aN
C:
	U = bz
	aO = T
	aP = N
e:
	cV = m.G1
	if U != 0 {
		goto D
	}
	bA = 1
E:
	if bA == 0 {
		t = U
		goto b
	}
	bB = U
	bC = aO
	bD = aP
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	aQ = bB
	l = bC
	n = r
	o = bD
	i = L
	O = G
H:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
	aj = aQ
J:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
	X = aj
L:
	dc = m.G1
	if dc != 0 {
		goto M
	}
	Y = base.B2i32(X == 0)
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	ak = X
	aS = l
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(q == 4) != 0 {
		goto Q
	}
R:
	dg = m.G1
	if dg == 0 {
		t = ak
		goto b
	}
	bN = ak
	bO = aS
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	bP = bN
U:
	al = bP
	P = bO
	Z = Y
c:
	di = m.G1
	if di != 0 {
		goto V
	}
	am = base.B2i32(i+g <= P)
W:
	dj = m.G1
	if dj == 0 {
		goto X
	}
	an = am
	aW = P
Y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(q == 5) != 0 {
		goto Z
	}
	ao = an
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bT = ao
	bU = aW
ac:
	bV = bT
	aX = bU
ad:
	ds = m.G1
	if ds == 0 {
		goto ae
	}
	bX = bV
af:
	aa = bX
	bY = aX
	ap = Z
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	au = e
	a2 = d
	a3 = aa
	a4 = h
	a5 = bY
ai:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(q == 6) != 0 {
		goto aj
	}
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	b7 = a3
am:
	a7 = b
	a8 = au
	a9 = a2
	ba = b7
	bb = a4
	bc = a5
	bd = n
	be = o
	bf = i
	bg = ap
	bh = g
g:
	dJ = m.G1
	if dJ == 0 {
		goto an
	}
	av = a7
	aw = a8
	ax = a9
	ac = ba
	ay = bb
	az = bc
	aA = bd
	aB = be
	aC = bf
	aD = bg
	aE = bh
d:
	dK = m.G1
	if dK == 0 {
		goto ao
	}
	bi = av
	bj = ac
ap:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 7) != 0 {
		goto aq
	}
ar:
	t = bj
b:
	dN = m.G1
	if dN == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 52
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+44))
	co = *(*int32)(unsafe.Add(a, uint32(j)+48))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = cd
	e = cp
	J = ce
	d = cf
	K = cg
	h = ch
	bk = ci
	bl = cj
	aF = ck
	ad = cl
	L = cm
	G = cn
	aG = co
	goto k
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = F
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = E
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 52
	m.StepsLeft = c
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	q = cw
	goto m
n:
	cy = m.G0
	bm = cy - 32
	m.G0 = bm
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ae = cz
	f = bm
	goto o
p:
	if ae == 0 {
		goto at
	}
	bn = aG
au:
	if K == 0 {
		goto av
	}
	if d == 0 {
		Q = K
		goto h
	}
	base.MemoryCopy(m, K, J, d)
	Q = K
h:
	bo = 16711935
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.I32_rotr(h, int32(24))&bo | base.I32_rotr(h&bo, int32(8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bp = 1
	cC = af + bp
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(af<<2+b)+36)) = Q
	bq = af<<(uint(bp)%32) + b
	*(*uint16)(unsafe.Add(a, uint32(bq)+28)) = uint16(e)
	a7 = bq
	a8 = e
	a9 = d
	ba = Q
	bb = af
	bc = ae
	bd = aF
	be = ad
	bf = L
	bg = G
	bh = bn
	goto g
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+28)))
	ag = base.B2i32(cE&4 == 0)
	p = cD
	r = aI
	g = aH
	goto q
at:
	aH = d + 2
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH <= cB {
		goto aw
	}
	bn = aH
	goto au
av:
	Q = J
	goto h
r:
	if ag != 0 {
		aL = ag
		N = ad
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+24))
	br = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cG = base.B2i32(uint32(br) < uint32(R))
	if uint32(br) < uint32(R) {
		aL = cG
		N = R
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)+104))
	bt = base.B2i32(bs == 0)
	if bs == 0 {
		bB = bt
		bC = p
		bD = R
		goto F
	}
	aJ = bt
	ah = R
	goto s
t:
	m.StepsLeft = c - 1
	cI = Fn2265(m, r)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		u = b
		v = e
		w = d
		x = aJ
		y = h
		z = p
		A = r
		B = ah
		C = L
		D = G
		E = g
		F = 0
		goto a
	}
	aK = cI
	goto u
v:
	bv = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if bv != 0 {
		t = bv
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)+156))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+168))
	S = base.B2i32(uint32(cM) <= uint32(bw))
	T = bw
	goto w
x:
	bx = cN
	goto y
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(q == 1) != 0 {
		goto ax
	}
	aM = S
ay:
	cR = m.G1
	if cR == 0 {
		U = aM
		aO = T
		aP = N
		goto e
	}
	aN = aM
	goto A
ax:
	m.StepsLeft = c - 1
	cP = Fn2266(m, r)
	a = m.M
	c = m.StepsLeft
	by = 1
	cQ = m.G1
	if cQ == by {
		u = b
		v = e
		w = d
		x = S
		y = h
		z = T
		A = r
		B = N
		C = L
		D = G
		E = g
		F = by
		goto a
	}
	aM = cP
	goto ay
B:
	m.StepsLeft = c - 1
	cT = Fn2267(m, r)
	a = m.M
	c = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = b
		v = e
		w = d
		x = aN
		y = h
		z = T
		A = r
		B = N
		C = L
		D = G
		E = g
		F = 2
		goto a
	}
	bz = cT
	goto C
D:
	bA = cV
	goto E
G:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	H = cX + V
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	I = cY<<8 | cZ
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	W = c0 + c1<<1
	if uint32(I) < uint32(W) {
		goto az
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c3)+40))
	bI = base.B2i32(bH < I)
	if bH < I {
		av = b
		aw = e
		ax = d
		ac = 76009
		ay = h
		az = I
		aA = H
		aB = V
		aC = W
		aD = bI
		aE = g
		goto d
	}
	bJ = I
	bK = bI
aA:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	aQ = c4
	l = bJ
	n = H
	o = V
	i = W
	O = bK
	goto H
az:
	bE = 76006
	if I != 0 {
		av = b
		aw = e
		ax = d
		ac = bE
		ay = h
		az = I
		aA = H
		aB = V
		aC = W
		aD = G
		aE = g
		goto d
	}
	ai = 65536
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	bG = base.B2i32(bF == ai)
	if bF == ai {
		bJ = ai
		bK = bG
		goto aA
	}
	av = b
	aw = e
	ax = d
	ac = bE
	ay = h
	az = ai
	aA = H
	aB = V
	aC = W
	aD = bG
	aE = g
	goto d
I:
	if aQ == 0 {
		goto aB
	}
	c8 = base.B2i32(uint32(l) < uint32(i+2))
	if uint32(l) < uint32(i+2) {
		al = c8
		P = l
		Z = O
		goto c
	}
aC:
	aj = f + 28
	goto J
aB:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	c6 = base.B2i32(bL == 0)
	if bL == 0 {
		al = c6
		P = l
		Z = O
		goto c
	}
	c7 = base.B2i32(uint32(i+2) <= uint32(l))
	if uint32(i+2) <= uint32(l) {
		goto aC
	}
	al = c7
	P = l
	Z = O
	goto c
K:
	m.StepsLeft = c - 1
	da = Fn2734(m, b, d, aj)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = b
		v = e
		w = d
		x = aj
		y = h
		z = l
		A = n
		B = o
		C = i
		D = O
		E = g
		F = 3
		goto a
	}
	X = da
	goto L
M:
	Y = O
	goto N
O:
	if Y != 0 {
		bN = X
		bO = l
		goto S
	}
	aR = X - o
	bM = base.B2i32(i < aR)
	if i < aR {
		aa = aR
		bY = bM
		ap = Y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 76026
	*(*int32)(unsafe.Add(a, uint32(f))) = 16838833
	ak = 11
	aS = bM
	goto P
Q:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, f)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		u = b
		v = e
		w = d
		x = ak
		y = h
		z = aS
		A = n
		B = o
		C = i
		D = Y
		E = g
		F = 4
		goto a
	}
	goto R
T:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aT != 0 {
		t = aT
		goto b
	}
	bP = aT
	goto U
V:
	am = al
	goto W
X:
	if am != 0 {
		bV = am
		aX = P
		goto ad
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = dk - g
	aV = 4
	dl = base.B2i32(aU < aV)
	if aU < aV {
		goto aD
	}
	bQ = aV
aE:
	an = bQ
	aW = dl
	goto Y
aD:
	bQ = aU
	goto aE
Z:
	m.StepsLeft = c - 1
	dn = Fn2735(m, b, an)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		u = b
		v = e
		w = d
		x = an
		y = h
		z = aW
		A = n
		B = o
		C = i
		D = Z
		E = g
		F = 5
		goto a
	}
	ao = dn
	goto aa
ab:
	if ao != 0 {
		t = ao
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	bR = 1
	bS = (dq | dr<<8 - bR) & 65535
	bT = bS
	bU = bS + bR
	goto ac
ae:
	aY = aX - d
	bW = 8
	dt = aY<<(uint(bW)%32) | int32(uint32(aY&65280)>>(uint(bW)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(dt)
	bX = aY
	goto af
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv - g&65535
	aq = aa + o
	bZ = d - 4
	if bZ != 0 {
		goto aF
	}
aG:
	b1 = 16711935
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_rotr(h, int32(24))&b1 | base.I32_rotr(h&b1, int32(8))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ab = dw + e<<1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if aZ <= e {
		as = aZ
		goto i
	}
	ar = (aZ - e) << 1
	if ar == 0 {
		as = ar
		goto i
	}
	base.MemoryCopy(m, ab+2, ab, ar)
	as = ar
i:
	b2 = 8
	dx = aa<<(uint(b2)%32) | int32(uint32(aa&65280)>>(uint(b2)%32))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(dx)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	b3 = 1
	dz = dy + b3
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	b4 = o + dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	at = dB + b3
	*(*uint8)(unsafe.Add(a, uint32(b4)+4)) = uint8(at)
	if at&255 != at {
		goto aH
	}
	b6 = e
	a1 = at
aI:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+17)))
	if dF == 0 {
		a7 = b
		a8 = b6
		a9 = as
		ba = a1
		bb = ab
		bc = aq
		bd = n
		be = o
		bf = i
		bg = ap
		bh = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	au = f + 28
	a2 = as
	a3 = a1
	a4 = ab
	a5 = aq
	goto ai
aF:
	b0 = 4
	base.MemoryCopy(m, aq+b0, J+b0, bZ)
	goto aG
aH:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	a0 = o + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+3)))
	b5 = dD + 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+3)) = uint8(b5)
	b6 = b5
	a1 = a0
	goto aI
aj:
	m.StepsLeft = c - 1
	Fn2621(m, b, b, J, au)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		u = b
		v = au
		w = a2
		x = a3
		y = a4
		z = a5
		A = n
		B = o
		C = i
		D = ap
		E = g
		F = 6
		goto a
	}
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if a6 != 0 {
		t = a6
		goto b
	}
	b7 = a6
	goto am
an:
	t = 0
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16838833
	bi = f + 16
	bj = 11
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, bi)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		u = bi
		v = aw
		w = ax
		x = bj
		y = ay
		z = az
		A = aA
		B = aB
		C = aC
		D = aD
		E = aE
		F = 7
		goto a
	}
	goto ar
as:
	m.G0 = f + 32
	m.StepsLeft = c
	return t
}
func Fn2830(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, eM, eN, eO, eP, eQ, k, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var E, ci, a5, aE, a6, a7, cj, a8, a9, e0, e1, e2, e3, e4, e5, e6 int32
	var r, e7, e8, ck, e9, aF, d, fa, fb, cl, fc, cm, aG, ba, bb, fd int32
	var cn, bc, fe, ff, fg, fh, fi, N, fj, fk, fl, fm, fn, fo, F, l int32
	var bd, aH, co, cp, fp, fq, fr, fs, ft, fu, fv, be, fw, fx, cq, ah int32
	var h, fy, cr, fz, cs, fA, fB, bf, fC, ct, cu, fD, bg, fE, fF, cv int32
	var cw, bh, bi, fG, cx, fH, fI, fJ, fK, fL, fM, fN, fO, cy, cz, cA int32
	var fP, fQ, fR, fS, fT, fU, O, fV, fW, fX, fY, fZ, b, cB, cC, f0 int32
	var cD, cE, e, bj, i, G, f1, cF, f2, aI, cG, t, ai, f3, bk, f4 int32
	var aJ, aK, f5, cH, cI, bl, bm, bn, bo, P, aj, cJ, cK, f6, cL, cM int32
	var bp, f7, f8, f9, cN, cO, cP, H, ga, cQ, gb, cR, gc, cS, gd, ge int32
	var gf, gg, bq, br, ak, gh, bs, gi, bt, bu, cT, Q, gj, cU, cV, R int32
	var bv, S, cW, T, gk, gl, bw, gm, cX, cY, bx, aL, aM, aN, aO, aP int32
	var al, am, aQ, aR, g, f, n, gn, cZ, gp, c0, c1, gq, gr, gs, gt int32
	var gu, aS, gv, gw, gx, gy, I, by, U, bz, gz, gA, gB, gC, gD, gE int32
	var gF, gG, c2, gH, gI, c3, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, aT int32
	var gS, gT, gU, c4, gV, gW, gX, c5, gY, c6, gZ, c7, c8, c9, bA, g0 int32
	var aU, g1, da, db, dc, V, J, dd, de, g2, df, an, K, g3, bB, ao int32
	var ap, g4, dg, g5, dh, g6, g7, g8, g9, ha, bC, hb, hc, hd, W, bD int32
	var bE, he, hf, hg, hh, hi, hj, hk, hl, di, dj, hm, hn, dk, ho, hp int32
	var hq, hr, hs, ht, hu, hv, bF, hw, hx, hy, hz, hA, hB, dl, hC, dm int32
	var hD, dn, do, dp, dq, hE, dr, hF, aq, bG, s, hG, hH, ds, dt, ar int32
	var bH, as, hI, at, hJ, du, hK, dv, hL, hM, hN, hO, hP, bI, hQ, hR int32
	var hS, X, bJ, bK, hT, hU, hV, hW, hX, hY, hZ, h0, dw, dx, h1, h2 int32
	var dy, h3, h4, h5, h6, h7, h8, h9, ia, bL, ib, ic, id, ie, ig, ih int32
	var ii, dz, ij, dA, aV, bM, bN, ik, dB, dC, aW, Y, il, aX, im, au int32
	var in, dD, io, ip, iq, ir, is, bO, it, iu, iv, Z, bP, bQ, iw, ix int32
	var iy, iz, iA, iB, iC, iD, dE, dF, iE, iF, dG, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, bR, iO, iP, iQ, iR, iS, dH, iT, iU, dI, dJ, dK, iV int32
	var aY, dL, dM, dN, dO, aZ, a0, a1, iW, av, iX, dP, iY, dQ, iZ, i0 int32
	var i1, i2, i3, bS, i4, i5, i6, aa, bT, bU, i7, i8, i9, ja, jb, jc int32
	var jd, je, dR, dS, jf, jg, dT, jh, ji, jj, jk, jl, jm, jn, jo, bV int32
	var jp, jq, jr, js, jt, ju, dU, jv, dV, jw, dW, dX, dY, a2, jx, aw int32
	var jy, dZ, jz, bW, jA, jB, jC, jD, jE, bX, jF, jG, jH, ab, bY, bZ int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, d0, d1, jQ, jR, d2, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, b0, j0, j1, j2, j3, j4, j5, d3, j6, d4, j7 int32
	var d5, d6, d7, d8, j8, j9, d9, ea, eb, ec, a3, ed, b1, ka, b2, b3 int32
	var b4, kb, b5, kc, kd, ke, kf, kg, ac, kh, ki, kj, kk, kl, km, L int32
	var o, b6, a4, ee, ef, kn, ko, kp, kq, kr, ks, kt, b7, ku, kv, eg int32
	var ax, j, kw, eh, kx, ei, ky, kz, b8, kA, ej, ek, kB, b9, kC, kD int32
	var el, em, ca, cb, kE, en, kF, kG, kH, kI, kJ, kK, kL, kM, eo, ep int32
	var eq, kN, kO, kP, kQ, kR, kS, ad, kT, kU, kV, kW, kX, u, v, w int32
	var x, y, z, A, B, C, kY, kZ, k0, k1, k2, k3, p, k4, k5, k6 int32
	var k7, cc, er, cd, k8, k9, la, es, ce, ay, et, eu, lb, ev, az, lc int64
	var ld, ew, ex, cf, aA, ey, le, ae, ez, aB, cg, eA, lf, af, eB, ch int64
	var eC, eD, lg, ag, eE, eF, eG, lh, aC, eH, eI, li, aD, eJ, lj, eK int64
	var lk, ll, lm, eL, D int64
	q = 0
	eM = m.G1
	if eM == 2 {
		goto B
	}
	E = l0
	ci = q
	a5 = q
	cc = 0
	aE = q
	a6 = q
	a7 = q
	cj = q
	a8 = q
	a9 = q
C:
	e0 = m.G1
	if e0 == 2 {
		goto D
	}
	r = q
E:
	e7 = m.G1
	if e7 == 0 {
		goto F
	}
	aF = ci
	d = cj
G:
	fa = m.G1
	if fa == 0 {
		goto H
	}
	aG = E
	ba = aF
	bb = a5
	cd = cc
I:
	fd = m.G1
	cn = 0
	if base.B2i32(fd == cn)|base.B2i32(r == cn) != 0 {
		goto J
	}
K:
	fZ = m.G1
	if fZ == 0 {
		goto c
	}
	b = aG
	cB = ba
	cC = bb
	ce = cd
L:
	f0 = m.G1
	if f0 == 0 {
		goto M
	}
	e = cB
	bj = cC
	i = a6
	G = a9
N:
	f1 = m.G1
	if f1 == 0 {
		goto O
	}
	al = e
	am = bj
	az = ce
	aQ = aE
	aR = i
	g = a7
	f = a8
	n = G
P:
	gn = m.G1
	if al != 0 {
		goto Q
	}
	cZ = 1
R:
	if cZ != 0 {
		goto S
	}
T:
	gX = m.G1
	if gX == 0 {
		goto U
	}
	c7 = al
	ex = az
	c8 = aR
V:
	c9 = c7
	cf = ex
	bA = c8
W:
	g0 = m.G1
	if g0 != 0 {
		goto X
	}
	aU = base.B2i32(g == 0)
Y:
	g1 = m.G1
	if g1 == 0 {
		goto Z
	}
	db = aU
	dc = am
	V = aQ
aa:
	J = db
	dd = dc
	aA = cf
	de = bA
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g2 = m.G1
	if g2 == 0 {
		goto ac
	}
	an = dd
	K = de
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
	ao = J
	ap = an
	ae = aA
af:
	g4 = m.G1
	if ao != 0 {
		goto ag
	}
	dg = 1
ah:
	if dg != 0 {
		goto ai
	}
aj:
	hB = m.G1
	if hB == 0 {
		goto ak
	}
	dn = ao
	do = K
al:
	dp = dn
	dq = do
am:
	hE = m.G1
	if hE == 0 {
		goto an
	}
	aq = dp
	bG = ap
	aB = ae
	s = dq
f:
	hG = m.G1
	if hG == 0 {
		goto ao
	}
	dt = bG
ap:
	ar = aq
	bH = dt
	cg = aB
	as = s
g:
	hI = m.G1
	if hI == 0 {
		goto aq
	}
	at = bH
	af = cg
ar:
	hJ = m.G1
	if at != 0 {
		goto as
	}
	du = 1
at:
	if du != 0 {
		goto au
	}
av:
	ih = m.G1
	if ih == 0 {
		goto aw
	}
	dA = at
ax:
	aV = ar
	bM = dA
	ch = af
	bN = as
h:
	ik = m.G1
	if ik != 0 {
		goto ay
	}
	dB = aV
az:
	dC = aV
	aW = dB
	eC = ch
	Y = bN
aA:
	il = m.G1
	if il == 0 {
		goto aB
	}
	aX = dC
	ag = eC
aC:
	im = m.G1
	if im == 0 {
		goto aD
	}
	au = aX
aE:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(r == 4) != 0 {
		goto aF
	}
aG:
	iS = m.G1
	if iS == 0 {
		dK = au
		goto aH
	}
	dH = au
aI:
	iT = m.G1
	if iT == 0 {
		goto aJ
	}
	dJ = dH
aK:
	dK = dJ
aH:
	iV = m.G1
	if iV == 0 {
		goto aL
	}
	dM = dK
	dN = aW
aM:
	dO = dM
	aZ = dN
	eF = ag
	a0 = V
	a1 = Y
aN:
	iW = m.G1
	if iW == 0 {
		goto aO
	}
	av = dO
	aC = eF
aP:
	iX = m.G1
	if av != 0 {
		goto aQ
	}
	dP = 1
aR:
	if dP != 0 {
		goto aS
	}
aT:
	ju = m.G1
	if ju == 0 {
		goto aU
	}
	dW = av
	dX = aZ
aV:
	dY = dW
	a2 = dX
aW:
	jx = m.G1
	if jx == 0 {
		goto aX
	}
	aw = dY
	aD = aC
aY:
	jy = m.G1
	if aw != 0 {
		goto aZ
	}
	dZ = 1
a0:
	if dZ != 0 {
		goto a1
	}
a2:
	j5 = m.G1
	if j5 == 0 {
		goto a3
	}
	d5 = aw
	d6 = a2
a4:
	d7 = d5
	d8 = d6
a5:
	j8 = m.G1
	if j8 == 0 {
		goto a6
	}
	d9 = d7
	ea = d8
	eK = aD
	eb = a0
	ec = a1
	a3 = g
	ed = f
	b1 = n
a7:
	ka = m.G1
	if ka == 0 {
		goto a8
	}
	b2 = b
	b3 = d9
	b4 = ea
a9:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(r == 7) != 0 {
		goto ba
	}
c:
	kX = m.G1
	if kX == 0 {
		goto bb
	}
bc:
	m.StepsLeft = c
	return
B:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 44
	eQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	eS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	k7 = *(*int64)(unsafe.Add(a, uint32(k)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(k)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(k)+36))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	E = eR
	ci = eS
	a5 = eT
	cc = k7
	aE = eZ
	a6 = eU
	a7 = eV
	cj = eW
	a8 = eX
	a9 = eY
	goto C
a:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = C
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = x
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 44
	m.StepsLeft = c
	return
D:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	r = e6
	goto E
F:
	e8 = m.G0
	ck = e8 - 32
	m.G0 = ck
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	aF = base.B2i32(e9 != 11)
	d = ck
	goto G
H:
	if aF != 0 {
		b = E
		cB = aF
		cC = a5
		ce = cc
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(E)+28))
	cl = fb * 24
	fc = *(*int32)(unsafe.Add(a, uint32(E)+36))
	cm = cl + fc - 8
	er = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(d))) = er
	aG = E + 48
	ba = cm
	bb = cl
	cd = er
	goto I
J:
	bc = 0
	fe = m.G1
	if fe == 2 {
		goto bd
	}
	F = 30
	l = aG
	bd = 16913855
	aH = d
	co = bc
	cp = bc
be:
	fp = m.G1
	if fp == 2 {
		goto bf
	}
	be = bc
bg:
	fw = m.G1
	if fw == 0 {
		goto bh
	}
	ah = co
	h = cp
bi:
	fy = m.G1
	if ah != 0 {
		goto bj
	}
	cr = 1
bk:
	if cr != 0 {
		goto bl
	}
	cu = ah
bm:
	fD = m.G1
	if fD == 0 {
		goto bn
	}
	bg = cu
bo:
	fE = m.G1
	if fE == 0 {
		goto bp
	}
	bh = F
	bi = bg
bq:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(be == 1) != 0 {
		goto br
	}
bs:
	fI = m.G1
	if fI == 0 {
		goto bt
	}
i:
	fL = m.G1
	if fL == 0 {
		goto bu
	}
j:
	fO = m.G1
	if fO == 0 {
		goto bv
	}
k:
	fY = m.G1
	if fY == 1 {
		u = aG
		v = ba
		w = bb
		D = cd
		x = aE
		y = a6
		z = a7
		A = a8
		B = a9
		C = 0
		goto a
	}
	goto K
bd:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 24
	fi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(N)))
	fk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	F = fj
	l = fo
	bd = fk
	aH = fl
	co = fm
	cp = fn
	goto be
l:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cA
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = h
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	goto k
bf:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	be = fv
	goto bg
bh:
	fx = m.G0
	cq = fx - 32
	m.G0 = cq
	k8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	k9 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	ah = base.B2i32(uint64(k9+base.I64_extend_i32_s(F)) < uint64(k8))
	h = cq
	goto bi
bj:
	cr = fy
	goto bk
bl:
	fz = m.G1
	cs = 0
	if base.B2i32(fz == cs)|base.B2i32(be == cs) != 0 {
		goto bw
	}
	bf = ah
bx:
	fC = m.G1
	if bf != 0 {
		goto by
	}
	ct = 1
bz:
	if ct == 0 {
		goto j
	}
	cu = bf
	goto bm
bw:
	m.StepsLeft = c - 1
	fA = Fn2854(m, l, F)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		cy = F
		cz = ah
		cA = 0
		goto l
	}
	bf = fA
	goto bx
by:
	ct = fC
	goto bz
bn:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aH
	bg = base.B2i32(F <= 0)
	goto bo
bp:
	if bg != 0 {
		goto i
	}
	la = *(*int64)(unsafe.Add(a, uint32(l)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cv
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cv)
	cw = fF + base.I32_wrap_i64(la)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cw
	bh = cw
	bi = h + 8
	goto bq
br:
	m.StepsLeft = c - 1
	Fn2179(m, bi, bd, aH)
	a = m.M
	c = m.StepsLeft
	cx = 1
	fH = m.G1
	if fH == cx {
		cy = bh
		cz = bi
		cA = cx
		goto l
	}
	goto bs
bt:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(fJ+bh))) = uint8(fK)
	goto i
bu:
	fM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	es = *(*int64)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = c - 1
	fN = Fn12576(m, fM+base.I32_wrap_i64(es))
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = es + base.I64_extend_i32_s(fN)
	goto j
bv:
	m.G0 = h + 32
	goto k
M:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e = cD
	bj = base.B2i32(uint32(cD) < uint32(cE))
	i = b + 176
	G = cE
	goto N
O:
	if bj == 0 {
		goto bA
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	cG = aI + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	ai = int32(uint32(t) >> 4)
	if 192 <= uint32(t) {
		goto bB
	}
	aJ = 1
	aK = ai
bC:
	ay = base.I64_extend_i32_u(aJ) + (base.I64_extend_i32_u(e) + base.I64_extend_i32_u(aK)&255)
	f5 = base.B2i32(uint64(ay) <= uint64(base.I64_extend_i32_u(G)))
	if uint64(ay) <= uint64(base.I64_extend_i32_u(G)) {
		cU = f5
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cI = base.B2i32(uint64(ay) <= uint64(base.I64_extend_i32_u(G-cH)))
	if uint64(ay) <= uint64(base.I64_extend_i32_u(G-cH)) {
		cU = cI
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bl = t
	bm = aJ
	bn = cI
	bo = aI
n:
	aL = bl
	aM = bm
	aN = bn
	aO = 0
	aP = e + bo
d:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+64))
	al = base.B2i32(uint64(ev+2) < uint64(lb))
	am = aL
	az = ev
	aQ = aM
	aR = aN
	g = aO
	f = b + 48
	n = aP
	goto P
o:
	T = R + cG
	if S == 0 {
		goto bD
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[27]))))
	if gl&2 == 0 {
		aL = t
		aM = R
		aN = bv
		aO = S
		aP = T
		goto d
	}
	bw = 0
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bw+T))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+uint32(_consts[27]))))
	cY = base.B2i32(cX&6 == 0)
	if cX&6 == 0 {
		aL = t
		aM = R
		aN = cY
		aO = S
		aP = T
		goto d
	}
	bx = bw + 1
	if bx != S {
		bw = bx
		goto bE
	}
	d9 = bx
	ea = t
	eK = eu
	eb = R
	ec = cY
	a3 = S
	ed = cW
	b1 = T
	goto a7
m:
	cV = aK & 255
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cV
	eu = ay
	R = aJ
	bv = cU
	S = cV
	cW = aK
	goto o
bF:
	P = d + 28
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch ai - 13 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	cN = e + 8
	if uint32(aj) <= uint32(cN) {
		goto bI
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	H = cP + e
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	if ga != 0 {
		goto bJ
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	if gb != 0 {
		goto bK
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	if gc != 0 {
		goto bL
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(H+4))))
	if gd != 0 {
		bt = 0
		bu = 0
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(H+6))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	bq = ge<<16 | gf<<24 | gg<<8
	br = cN + cP
	ak = 9
q:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = bq | gh
	et = base.I64_extend_i32_u(ak) + (base.I64_extend_i32_u(bs) + base.I64_extend_i32_u(e))
	if uint64(et) <= uint64(base.I64_extend_i32_u(aj)) {
		bt = ak
		bu = bs
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if uint64(base.I64_extend_i32_u(aj-gi)) < uint64(et) {
		goto e
	}
	bt = ak
	bu = bs
p:
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	Q = bt
b:
	gj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eu = ce
	R = Q
	bv = i
	S = gj
	cW = ai
	goto o
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cF+e))))
	bl = f2
	bm = aE
	bn = i
	bo = cF
	goto n
bB:
	f3 = base.B2i32(ai != 12)
	if ai != 12 {
		goto bF
	}
	bk = e + 1
	if !(uint32(G) <= uint32(bk)) {
		f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+aI))))
		aJ = 2
		aK = f4
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bl = t
	bm = f3
	bn = bk
	bo = aI
	goto n
e:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	Q = cT
	goto b
bH:
	cL = e + 4
	if uint32(aj) <= uint32(cL) {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	bp = cM + e
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+2))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+3))))
	bq = f7<<16 | f8<<24 | f9<<8
	br = cL + cM
	ak = 5
	goto q
bG:
	cJ = e + 2
	if uint32(aj) <= uint32(cJ) {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+cK+1))))
	bq = f6 << 8
	br = cK + cJ
	ak = 3
	goto q
bI:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	Q = cO
	goto b
bJ:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	Q = cQ
	goto b
bK:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	Q = cR
	goto b
bL:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	Q = cS
	goto b
bD:
	aL = t
	aM = R
	aN = bv
	aO = 0
	aP = T
	goto d
Q:
	cZ = gn
	goto R
S:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(r == 1) != 0 {
		goto bM
	}
bN:
	gW = m.G1
	if gW == 0 {
		c9 = al
		cf = az
		bA = aR
		goto W
	}
	goto T
bM:
	c0 = 2
	c1 = 0
	gq = m.G1
	if gq == c0 {
		goto bO
	}
	I = f
	by = 16984374
	U = c0
	bz = c1
bP:
	gz = m.G1
	gA = m.G1
	if gA == 2 {
		goto bQ
	}
	c2 = c1
bR:
	if base.B2i32(gz == 0)|base.B2i32(c2 == 0) != 0 {
		goto bS
	}
	c3 = bz
bT:
	gJ = m.G1
	if gJ|c3 == 0 {
		goto bU
	}
r:
	c4 = 1
	gV = m.G1
	if gV == c4 {
		u = b
		v = al
		w = am
		D = az
		x = aQ
		y = aR
		z = g
		A = f
		B = n
		C = c4
		goto a
	}
	goto bN
bO:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 16
	gu = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(aS)))
	gw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	I = gv
	by = gw
	U = gx
	bz = gy
	goto bP
bV:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = I
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bz
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	goto r
bQ:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	c2 = gG
	goto bR
bS:
	m.StepsLeft = c - 1
	gH = Fn2854(m, I, U)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto bV
	}
	c3 = gH
	goto bT
bU:
	if U != 0 {
		goto bW
	}
bX:
	lc = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = lc + base.I64_extend_i32_u(U)
	goto r
bW:
	gK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, gK+gL, by, U)
	goto bX
U:
	c5 = base.I32_wrap_i64(az)
	gY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c6 = c5 + gY
	gZ = 8750
	*(*uint16)(unsafe.Add(a, uint32(c6))) = uint16(gZ)
	ld = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ew = ld + 2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	c7 = c6
	ex = ew
	c8 = c5
	goto V
X:
	aU = c9
	goto Y
Z:
	if aU != 0 {
		dO = aU
		aZ = am
		eF = cf
		a0 = aQ
		a1 = bA
		goto aN
	}
	da = am & 15
	db = 0
	dc = da
	V = base.B2i32(da == 10)
	goto aa
ac:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(J+n))))
	an = base.B2i32(df != 92)
	K = df
	goto ad
ae:
	if an != 0 {
		aq = J
		bG = an
		aB = aA
		s = K
		goto f
	}
	if V != 0 {
		aq = J
		bG = an
		aB = aA
		s = K
		goto f
	}
	bB = J + 1
	if uint32(g) <= uint32(bB) {
		ar = J
		bH = bB
		cg = aA
		as = K
		goto g
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+64))
	le = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ao = base.B2i32(uint64(ey) < uint64(le))
	ap = bB
	ae = ey
	goto af
ag:
	dg = g4
	goto ah
ai:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(r == 2) != 0 {
		goto bY
	}
bZ:
	hA = m.G1
	if hA == 0 {
		dp = ao
		dq = K
		goto am
	}
	goto aj
bY:
	dh = 0
	g6 = m.G1
	if g6 == 2 {
		goto b0
	}
	W = f
	bD = 92
	bE = dh
b1:
	he = m.G1
	hf = m.G1
	if hf == 2 {
		goto b2
	}
	di = dh
b3:
	if base.B2i32(he == 0)|base.B2i32(di == 0) != 0 {
		goto b4
	}
	dk = bE
b5:
	ho = m.G1
	if ho|dk == 0 {
		goto b6
	}
s:
	hz = m.G1
	if hz == 1 {
		u = b
		v = ao
		w = ap
		D = ae
		x = V
		y = K
		z = g
		A = f
		B = n
		C = 2
		goto a
	}
	goto bZ
b0:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 12
	ha = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(bC)))
	hc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	W = hb
	bD = hc
	bE = hd
	goto b1
b7:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = W
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bE
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	goto s
b2:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	di = hl
	goto b3
b4:
	dj = 1
	m.StepsLeft = c - 1
	hm = Fn2854(m, W, dj)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == dj {
		goto b7
	}
	dk = hm
	goto b5
b6:
	ez = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = ez + 1
	hp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*uint8)(unsafe.Add(a, uint32(hp+base.I32_wrap_i64(ez)))) = uint8(bD)
	goto s
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae + 1
	dl = base.I32_wrap_i64(ae)
	hC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dm = dl + hC
	hD = 92
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(hD)
	dn = dm
	do = dl
	goto al
an:
	dr = ap + n
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	dC = dr
	aW = ap
	eC = ae
	Y = hF
	goto aA
ao:
	hH = base.B2i32(s == 92)
	if s == 92 {
		ar = aq
		bH = hH
		cg = aB
		as = s
		goto g
	}
	ds = base.B2i32(s != 34)
	if s != 34 {
		aV = aq
		bM = ds
		ch = aB
		bN = s
		goto h
	}
	dt = ds
	goto ap
aq:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	at = base.B2i32(uint64(eA) < uint64(lf))
	af = eA
	goto ar
as:
	du = hJ
	goto at
au:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(r == 3) != 0 {
		goto b8
	}
b9:
	ig = m.G1
	if ig == 0 {
		aV = ar
		bM = at
		ch = af
		bN = as
		goto h
	}
	goto av
b8:
	dv = 0
	hL = m.G1
	if hL == 2 {
		goto ca
	}
	X = f
	bJ = 92
	bK = dv
cb:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto cc
	}
	dw = dv
cd:
	if base.B2i32(hT == 0)|base.B2i32(dw == 0) != 0 {
		goto ce
	}
	dy = bK
cf:
	h3 = m.G1
	if h3|dy == 0 {
		goto cg
	}
t:
	ie = m.G1
	if ie == 1 {
		u = b
		v = ar
		w = at
		D = af
		x = V
		y = as
		z = g
		A = f
		B = n
		C = 3
		goto a
	}
	goto b9
ca:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	hR = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	X = hQ
	bJ = hR
	bK = hS
	goto cb
ch:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = X
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bK
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto t
cc:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dw = h0
	goto cd
ce:
	dx = 1
	m.StepsLeft = c - 1
	h1 = Fn2854(m, X, dx)
	a = m.M
	c = m.StepsLeft
	h2 = m.G1
	if h2 == dx {
		goto ch
	}
	dy = h1
	goto cf
cg:
	eB = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = eB + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*uint8)(unsafe.Add(a, uint32(h4+base.I32_wrap_i64(eB)))) = uint8(bJ)
	goto t
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af + 1
	ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dz = ii + base.I32_wrap_i64(af)
	ij = 92
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(ij)
	dA = dz
	goto ax
ay:
	dB = bM
	goto az
aB:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aX = base.B2i32(uint64(eD) < uint64(lg))
	ag = eD
	goto aC
aD:
	if aX != 0 {
		dH = aX
		goto aI
	}
	au = base.I32_extend8_s(Y)
	goto aE
aF:
	dD = 0
	io = m.G1
	if io == 2 {
		goto ci
	}
	Z = f
	bP = au
	bQ = dD
cj:
	iw = m.G1
	ix = m.G1
	if ix == 2 {
		goto ck
	}
	dE = dD
cl:
	if base.B2i32(iw == 0)|base.B2i32(dE == 0) != 0 {
		goto cm
	}
	dG = bQ
cn:
	iG = m.G1
	if iG|dG == 0 {
		goto co
	}
u:
	iR = m.G1
	if iR == 1 {
		u = b
		v = au
		w = aW
		D = ag
		x = V
		y = Y
		z = g
		A = f
		B = n
		C = 4
		goto a
	}
	goto aG
ci:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 12
	is = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(bO)))
	iu = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	Z = it
	bP = iu
	bQ = iv
	goto cj
cp:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = Z
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bQ
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 12
	goto u
ck:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	dE = iD
	goto cl
cm:
	dF = 1
	m.StepsLeft = c - 1
	iE = Fn2854(m, Z, dF)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == dF {
		goto cp
	}
	dG = iE
	goto cn
co:
	eE = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = eE + 1
	iH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*uint8)(unsafe.Add(a, uint32(iH+base.I32_wrap_i64(eE)))) = uint8(bP)
	goto u
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag + 1
	iU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dI = iU + base.I32_wrap_i64(ag)
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(Y)
	dJ = dI
	goto aK
aL:
	aY = aW + 1
	dL = base.B2i32(uint32(aY) < uint32(g))
	if uint32(aY) < uint32(g) {
		J = aY
		dd = dL
		aA = ag
		de = Y
		goto ab
	}
	dM = aY
	dN = dL
	goto aM
aO:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	av = base.B2i32(uint64(eG) < uint64(lh))
	aC = eG
	goto aP
aQ:
	dP = iX
	goto aR
aS:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(r == 5) != 0 {
		goto cq
	}
cr:
	jt = m.G1
	if jt == 0 {
		dY = av
		a2 = aZ
		goto aW
	}
	goto aT
cq:
	dQ = 0
	iZ = m.G1
	if iZ == 2 {
		goto cs
	}
	aa = f
	bT = 34
	bU = dQ
ct:
	i7 = m.G1
	i8 = m.G1
	if i8 == 2 {
		goto cu
	}
	dR = dQ
cv:
	if base.B2i32(i7 == 0)|base.B2i32(dR == 0) != 0 {
		goto cw
	}
	dT = bU
cx:
	jh = m.G1
	if jh|dT == 0 {
		goto cy
	}
v:
	js = m.G1
	if js == 1 {
		u = b
		v = av
		w = aZ
		D = aC
		x = a0
		y = a1
		z = g
		A = f
		B = n
		C = 5
		goto a
	}
	goto cr
cs:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 12
	i3 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	i5 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	aa = i4
	bT = i5
	bU = i6
	goto ct
cz:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 12
	goto v
cu:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dR = je
	goto cv
cw:
	dS = 1
	m.StepsLeft = c - 1
	jf = Fn2854(m, aa, dS)
	a = m.M
	c = m.StepsLeft
	jg = m.G1
	if jg == dS {
		goto cz
	}
	dT = jf
	goto cx
cy:
	eH = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = eH + 1
	ji = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*uint8)(unsafe.Add(a, uint32(ji+base.I32_wrap_i64(eH)))) = uint8(bT)
	goto v
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC + 1
	dU = base.I32_wrap_i64(aC)
	jv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dV = dU + jv
	jw = 34
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(jw)
	dW = dV
	dX = dU
	goto aV
aX:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	li = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aw = base.B2i32(uint64(eI) < uint64(li))
	aD = eI
	goto aY
aZ:
	dZ = jy
	goto a0
a1:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(r == 6) != 0 {
		goto cA
	}
cB:
	j4 = m.G1
	if j4 == 0 {
		d7 = aw
		d8 = a2
		goto a5
	}
	goto a2
cA:
	bW = 0
	jA = m.G1
	if jA == 2 {
		goto cC
	}
	ab = f
	bY = bW
	bZ = bW
cD:
	jI = m.G1
	jJ = m.G1
	if jJ == 2 {
		goto cE
	}
	d0 = bW
cF:
	if base.B2i32(jI == 0)|base.B2i32(d0 == 0) != 0 {
		goto cG
	}
	d2 = bZ
cH:
	jS = m.G1
	if jS|d2 == 0 {
		goto cI
	}
w:
	j3 = m.G1
	if j3 == 1 {
		u = b
		v = aw
		w = a2
		D = aD
		x = a0
		y = a1
		z = g
		A = f
		B = n
		C = 6
		goto a
	}
	goto cB
cC:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 12
	jE = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(bX)))
	jG = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ab = jF
	bY = jG
	bZ = jH
	goto cD
cJ:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = 0
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ab
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 12
	goto w
cE:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	d0 = jP
	goto cF
cG:
	d1 = 1
	m.StepsLeft = c - 1
	jQ = Fn2854(m, ab, d1)
	a = m.M
	c = m.StepsLeft
	jR = m.G1
	if jR == d1 {
		goto cJ
	}
	d2 = jQ
	goto cH
cI:
	eJ = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = eJ + 1
	jT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*uint8)(unsafe.Add(a, uint32(jT+base.I32_wrap_i64(eJ)))) = uint8(bY)
	goto w
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD + 1
	d3 = base.I32_wrap_i64(aD)
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d4 = d3 + j6
	j7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(j7)
	d5 = d4
	d6 = d3
	goto a4
a6:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if j9 != 0 {
		goto c
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lj - 1
	goto c
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a3
	b2 = b + 48
	b3 = a3 + 2
	b4 = d + 16
	goto a9
ba:
	b5 = 0
	kc = m.G1
	if kc == 2 {
		goto cK
	}
	L = b3
	o = b2
	b6 = 16811378
	a4 = b4
	ee = b5
	ef = b5
cL:
	kn = m.G1
	if kn == 2 {
		goto cM
	}
	b7 = b5
cN:
	ku = m.G1
	if ku == 0 {
		goto cO
	}
	ax = ee
	j = ef
cP:
	kw = m.G1
	if ax != 0 {
		goto cQ
	}
	eh = 1
cR:
	if eh != 0 {
		goto cS
	}
	ek = ax
cT:
	kB = m.G1
	if kB == 0 {
		goto cU
	}
	b9 = ek
cV:
	kC = m.G1
	if kC == 0 {
		goto cW
	}
	ca = L
	cb = b9
cX:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(b7 == 1) != 0 {
		goto cY
	}
cZ:
	kG = m.G1
	if kG == 0 {
		goto c0
	}
x:
	kJ = m.G1
	if kJ == 0 {
		goto c1
	}
y:
	kM = m.G1
	if kM == 0 {
		goto c2
	}
z:
	kW = m.G1
	if kW == 1 {
		u = b2
		v = b3
		w = b4
		D = eK
		x = eb
		y = ec
		z = a3
		A = ed
		B = b1
		C = 7
		goto a
	}
	goto c
cK:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 24
	kg = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(ac)))
	ki = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	kl = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	km = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	L = kh
	o = km
	b6 = ki
	a4 = kj
	ee = kk
	ef = kl
	goto cL
A:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = eq
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = eo
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = j
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 24
	goto z
cM:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	b7 = kt
	goto cN
cO:
	kv = m.G0
	eg = kv - 32
	m.G0 = eg
	lk = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ll = *(*int64)(unsafe.Add(a, uint32(o)+16))
	ax = base.B2i32(uint64(ll+base.I64_extend_i32_s(L)) < uint64(lk))
	j = eg
	goto cP
cQ:
	eh = kw
	goto cR
cS:
	kx = m.G1
	ei = 0
	if base.B2i32(kx == ei)|base.B2i32(b7 == ei) != 0 {
		goto c3
	}
	b8 = ax
c4:
	kA = m.G1
	if b8 != 0 {
		goto c5
	}
	ej = 1
c6:
	if ej == 0 {
		goto y
	}
	ek = b8
	goto cT
c3:
	m.StepsLeft = c - 1
	ky = Fn2854(m, o, L)
	a = m.M
	c = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		eo = L
		ep = ax
		eq = 0
		goto A
	}
	b8 = ky
	goto c4
c5:
	ej = kA
	goto c6
cU:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a4
	b9 = base.B2i32(L <= 0)
	goto cV
cW:
	if b9 != 0 {
		goto x
	}
	lm = *(*int64)(unsafe.Add(a, uint32(o)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	el = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = el
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(el)
	em = kD + base.I32_wrap_i64(lm)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = em
	ca = em
	cb = j + 8
	goto cX
cY:
	m.StepsLeft = c - 1
	Fn2179(m, cb, b6, a4)
	a = m.M
	c = m.StepsLeft
	en = 1
	kF = m.G1
	if kF == en {
		eo = ca
		ep = cb
		eq = en
		goto A
	}
	goto cZ
c0:
	kH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	kI = 0
	*(*uint8)(unsafe.Add(a, uint32(kH+ca))) = uint8(kI)
	goto x
c1:
	kK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eL = *(*int64)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = c - 1
	kL = Fn12576(m, kK+base.I32_wrap_i64(eL))
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = eL + base.I64_extend_i32_s(kL)
	goto y
c2:
	m.G0 = j + 32
	goto z
bb:
	m.G0 = d + 32
	goto bc
}
func Fn2854(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ap, b4, b5, b6, b7, b8, v, b9, ca, cb, b, aq, aP, cc, cd, ce int32
	var cf, cg, ch, ci, d, cj, aQ, o, N, ck, aR, cl, cm, aS, aT, cn int32
	var w, aU, co, cp, aV, aW, aX, cq, cr, aY, cs, ct, O, cu, cv, P int32
	var aZ, cw, x, Q, cx, cy, R, cz, cA, a0, cB, ar, cC, cD, cE, cF int32
	var cG, a1, a2, a3, cH, cI, S, cJ, cK, as, at, cL, cM, cN, cO, a4 int32
	var a5, cP, cQ, a6, T, C, cR, cS, U, cT, a7, cU, D, E, cV, a8 int32
	var cW, cX, cY, V, cZ, a9, au, c0, c1, c2, c3, W, c4, ba, bb, c5 int32
	var c6, c7, bc, X, F, c8, bd, c9, be, da, db, dc, dd, de, bf, df int32
	var dg, y, av, dh, di, dj, dk, dl, dm, dn, aw, do, dp, bg, dq, G int32
	var bh, bi, dr, bj, ds, dt, du, dv, dw, ax, dx, bk, dy, l, ay, dz int32
	var dA, dB, dC, bl, dD, bm, az, dE, bn, dF, dG, bo, bp, H, dH, bq int32
	var br, bs, bt, dI, dJ, dK, dL, dM, dN, bu, dO, dP, dQ, dR, dS, dT int32
	var Y, dU, dV, Z, bv, dW, z, aa, dX, dY, ab, dZ, d0, d1, aA, d2 int32
	var d3, d4, d5, d6, bw, bx, by, d7, d8, ac, d9, ea, aB, aC, eb, ec int32
	var ad, bz, ed, aD, bA, ee, ef, bB, bC, eg, eh, ei, p, I, ej, bD int32
	var ek, el, em, ae, en, bE, aE, eo, ep, eq, er, af, es, bF, bG, et int32
	var eu, ag, ev, ew, ah, ex, ey, ez, aF, eA, eB, eC, eD, eE, bH, bI int32
	var bJ, eF, eG, ai, eH, eI, eJ, bK, eK, eL, bL, eM, bM, bN, bO, eN int32
	var bP, bQ, eO, e, f, g, eP, eQ, eR, eS, eT, eU, A, eV, eW, eX int32
	var aG, eY, eZ, e0, bR, bS, bT, aH, bU, aI, bV, q, B, J, e1, bW int64
	var e2, bX, r, s, aJ, bY, aj, aK, ak, al, bZ, b0, n, t, h, K int64
	var L, aL, b1, am, aM, aN, b2, u, an, ao, aO, b3, i, j, k int64
	_, _, _, _, _, _ = cD, cF, d3, d5, eB, eD
	ap = 0
	aG = 0
	b4 = m.G1
	if b4 == 2 {
		goto g
	}
	b = l0
	aq = l1
	aP = ap
	bR = aG
	bS = aG
	bT = aG
h:
	cc = m.G1
	if cc == 2 {
		goto i
	}
	d = ap
j:
	cj = m.G1
	if cj == 0 {
		goto k
	}
	o = aq
	N = aP
	q = bR
	B = bS
	J = bT
l:
	ck = m.G1
	if ck == 0 {
		goto m
	}
	w = N
	r = B
	s = J
	aU = ap
n:
	co = m.G1
	if co == 0 {
		goto o
	}
p:
	cp = m.G1
	aV = 0
	if base.B2i32(cp == aV)|base.B2i32(d == aV) != 0 {
		goto q
	}
	aY = o
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	O = aY
t:
	cu = m.G1
	if cu == 0 {
		goto u
	}
	x = O
	Q = w
	aj = q
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	R = Q
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ar = R
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	a2 = ar
B:
	a3 = a2
C:
	cH = m.G1
	if cH == 0 {
		goto D
	}
	S = a3
E:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
G:
	as = x
	at = S
	aK = aj
d:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	a4 = as
	a5 = at
	ak = aK
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	a6 = a4
	b0 = ak
K:
	T = a6
	C = a5
	n = b0
	t = r
	h = s
c:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	U = T
M:
	cT = m.G1
	if cT == 0 {
		goto N
	}
	D = U
	E = C
O:
	cV = m.G1
	if D != 0 {
		goto P
	}
	a8 = 1
Q:
	if a8 != 0 {
		goto R
	}
	au = D
S:
	c0 = m.G1
	if c0 != 0 {
		goto T
	}
	K = n + 9
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	W = au
W:
	c4 = m.G1
	if W != 0 {
		goto X
	}
	ba = 1
Y:
	if ba == 0 {
		ad = W
		bz = E
		aN = n
		b2 = K
		goto Z
	}
	bb = W
	L = K
aa:
	c5 = m.G1
	if c5 == 0 {
		goto ab
	}
	X = bb
	F = E
ac:
	c8 = m.G1
	if F != 0 {
		goto ad
	}
	bd = 1
ae:
	if bd != 0 {
		goto af
	}
ag:
	dS = m.G1
	if dS == 0 {
		goto ah
	}
	Y = X
ai:
	dU = m.G1
	if dU == 0 {
		goto aj
	}
	z = Y
	aa = F
	am = n
ak:
	dX = m.G1
	if dX == 0 {
		goto al
	}
	ab = aa
am:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
	aA = ab
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	bx = aA
aq:
	by = bx
ar:
	d7 = m.G1
	if d7 == 0 {
		goto as
	}
	ac = by
at:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	aB = z
	aC = ac
	aM = am
e:
	eb = m.G1
	if eb == 0 {
		goto aw
	}
	ad = aB
	bz = aC
	aN = aM
	b2 = L
Z:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	bB = ad
	bC = bz
	u = aN
	an = b2
ay:
	eg = m.G1
	if eg == 0 {
		goto az
	}
	p = bB
	I = bC
aA:
	ej = m.G1
	if I != 0 {
		goto aB
	}
	bD = 1
aC:
	if bD != 0 {
		goto aD
	}
	aE = I
aE:
	eo = m.G1
	if eo != 0 {
		goto aF
	}
	ao = u + 9
aG:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 9) != 0 {
		goto aH
	}
	af = aE
aI:
	es = m.G1
	if af != 0 {
		goto aJ
	}
	bF = 1
aK:
	if bF == 0 {
		bL = af
		goto aL
	}
	bG = af
	aO = ao
aM:
	et = m.G1
	if et == 0 {
		goto aN
	}
	ag = bG
aO:
	ev = m.G1
	if ev == 0 {
		goto aP
	}
	ah = ag
aQ:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 10) != 0 {
		goto aR
	}
	aF = ah
aS:
	eA = m.G1
	if eA == 0 {
		goto aT
	}
	bI = aF
aU:
	bJ = bI
aV:
	eF = m.G1
	if eF == 0 {
		goto aW
	}
	ai = bJ
aX:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 11) != 0 {
		goto aY
	}
aZ:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	bL = ai
aL:
	eM = m.G1
	if eM == 0 {
		goto a1
	}
	bN = p
a2:
	bO = bN
	b3 = u
a3:
	eN = m.G1
	if eN != 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	bP = 0
a5:
	bQ = bP
a6:
	eO = m.G1
	if eO == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 36
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(v)+12))
	eZ = *(*int64)(unsafe.Add(a, uint32(v)+20))
	e0 = *(*int64)(unsafe.Add(a, uint32(v)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = b9
	aq = cb
	aP = ca
	bR = eY
	bS = eZ
	bT = e0
	goto h
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = g
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(A)+28)) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 36
	m.StepsLeft = c
	return 0
i:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	d = ci
	goto j
k:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bU = aH << 1
	aI = base.I64_extend_i32_u(aq)
	if uint64(aI) < uint64(aH) {
		goto a8
	}
	bV = aI + aH + 10
a9:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	o = aQ
	N = base.B2i32(aQ == 0)
	q = bV
	B = aI
	J = bU
	goto l
a8:
	bV = bU
	goto a9
m:
	if N != 0 {
		T = o
		C = N
		n = q
		t = B
		h = J
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aR != 0 {
		T = o
		C = aR
		n = q
		t = B
		h = J
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	aS = cm & 16
	if aS != 0 {
		T = o
		C = aS
		n = q
		t = B
		h = J
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	e1 = int64(*(*int32)(unsafe.Add(a, uint32(cn)+128)))
	bW = e1 + 1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bX = B + e2
	w = aT
	r = bX
	s = bW
	aU = base.B2i32(uint64(bX) <= uint64(bW))
	goto n
o:
	if aU != 0 {
		a4 = o
		a5 = w
		ak = q
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 18
	goto p
q:
	aW = 1
	aX = 0
	m.StepsLeft = c - 1
	cq = Fn2238(m, w, 16863410, -1, aW, aX)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == aW {
		e = o
		f = w
		i = q
		j = r
		k = s
		g = aX
		goto a
	}
	aY = cq
	goto r
s:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	O = ct
	goto t
u:
	if O != 0 {
		as = O
		at = w
		aK = q
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = cv - 8
	aJ = *(*int64)(unsafe.Add(a, uint32(P)))
	aZ = base.B2i32(uint64(aJ) < 2)
	if aZ != 0 {
		cw = *(*int32)(unsafe.Add(a, _consts[22]))
		x = P
		Q = base.B2i32(cw == 0)
		aj = aJ
		goto v
	}
	bY = aJ - 1
	*(*int64)(unsafe.Add(a, uint32(P))) = bY
	as = P
	at = aZ
	aK = bY
	goto d
w:
	if Q != 0 {
		a3 = Q
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, _consts[23]))
	R = cy
	goto x
y:
	m.StepsLeft = c - 1
	cA = m.T0[R].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	c = m.StepsLeft
	a0 = 1
	cB = m.G1
	if cB == a0 {
		e = x
		f = R
		i = aj
		j = r
		k = s
		g = a0
		goto a
	}
	ar = cA
	goto z
A:
	cD = 20090600
	cE = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cE - ar
	cF = 20090636
	cG = *(*int32)(unsafe.Add(a, _consts[25]))
	a1 = cG - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = a1
	a2 = a1
	goto B
D:
	cI = *(*int32)(unsafe.Add(a, _consts[26]))
	S = cI
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[S].(func(*base.Module, int32))(m, x)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		e = x
		f = S
		i = aj
		j = r
		k = s
		g = 2
		goto a
	}
	goto G
H:
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	cO = cN | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(cO)
	m.StepsLeft = c
	return 18
J:
	if uint64(ak) < uint64(s) {
		goto ba
	}
	al = s
bb:
	cQ = base.B2i32(uint64(r) < uint64(al))
	if uint64(r) < uint64(al) {
		goto bc
	}
	bZ = r + 1
bd:
	a6 = cQ
	b0 = bZ
	goto K
ba:
	al = ak
	goto bb
bc:
	bZ = al
	goto bd
L:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	U = base.B2i32(cS == 0)
	goto M
N:
	if U != 0 {
		bB = U
		bC = C
		u = n
		an = t
		goto ay
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if a7 != 0 {
		bQ = 1
		goto a6
	}
	cU = *(*int32)(unsafe.Add(a, _consts[18]))
	D = cU
	E = a7
	goto O
P:
	a8 = cV
	goto Q
R:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 3) != 0 {
		goto be
	}
	V = D
bf:
	cZ = m.G1
	if V != 0 {
		goto bg
	}
	a9 = 1
bh:
	if a9 == 0 {
		bb = V
		L = t
		goto aa
	}
	au = V
	goto S
be:
	m.StepsLeft = c - 1
	cX = Fn2170(m)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		e = D
		f = E
		i = n
		j = t
		k = h
		g = 3
		goto a
	}
	V = cX
	goto bf
bg:
	a9 = cZ
	goto bh
T:
	K = t
	goto U
V:
	m.StepsLeft = c - 1
	c2 = Fn2174(m, K)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		e = au
		f = E
		i = n
		j = K
		k = h
		g = 4
		goto a
	}
	W = c2
	goto W
X:
	ba = c4
	goto Y
ab:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	c7 = c6 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(c7)
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	X = bc
	F = base.B2i32(bc == 0)
	goto ac
ad:
	bd = c8
	goto ae
af:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 5) != 0 {
		goto bi
	}
bj:
	goto ag
bi:
	be = 0
	da = m.G1
	if da == 2 {
		goto bk
	}
	y = X
	av = be
bl:
	dh = m.G1
	if dh == 2 {
		goto bm
	}
	aw = be
bn:
	do = m.G1
	dp = m.G1
	if dp != 0 {
		goto bo
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+17)))
	G = bg
	bh = base.B2i32(dq&144 == 0)
bp:
	if bh != 0 {
		goto bq
	}
	bi = 1
br:
	if bi != 0 {
		goto bs
	}
bt:
	dv = m.G1
	if dv == 0 {
		goto bu
	}
bv:
	ax = G
bw:
	dx = m.G1
	if dx == 0 {
		goto bx
	}
	l = y
	ay = ax
by:
	dz = m.G1
	if dz == 0 {
		goto bz
	}
	az = ay
bA:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(aw == 1) != 0 {
		goto bB
	}
bC:
	dG = m.G1
	if dG == 0 {
		goto bD
	}
b:
	dR = m.G1
	if dR == 1 {
		e = X
		f = F
		i = n
		j = L
		k = h
		g = 5
		goto a
	}
	goto bj
bk:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bf)))
	dg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	y = df
	av = dg
	goto bl
f:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bt
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	goto b
bm:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aw = dn
	goto bn
bo:
	G = av
	bh = av
	goto bp
bq:
	bi = do
	goto br
bs:
	dr = m.G1
	bj = 0
	if base.B2i32(dr == bj)|base.B2i32(aw == bj) != 0 {
		goto bE
	}
bF:
	dt = m.G1
	if dt == 0 {
		goto bG
	}
	goto bt
bE:
	m.StepsLeft = c - 1
	Fn2239(m, G)
	a = m.M
	c = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		br = y
		bs = G
		bt = 0
		goto f
	}
	goto bF
bG:
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	ax = du
	goto bw
bu:
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(dw)
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 7
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+83)))
	l = bk
	ay = dy
	goto by
bz:
	if ay != 0 {
		goto b
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	if dA != 0 {
		goto b
	}
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(l)+220))
	if 0 < dC {
		goto bH
	}
bI:
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+332)) = uint16(bl)
	dD = *(*int32)(unsafe.Add(a, uint32(l)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+328)) = dD + 1
	bm = *(*int32)(unsafe.Add(a, uint32(l)+288))
	if bm == bl {
		goto b
	}
	az = bm
	goto bA
bH:
	*(*int32)(unsafe.Add(a, uint32(l)+320)) = 1
	goto bI
bB:
	m.StepsLeft = c - 1
	Fn2234(m, az, 16779118, 0)
	a = m.M
	c = m.StepsLeft
	bn = 1
	dF = m.G1
	if dF == bn {
		br = l
		bs = az
		bt = bn
		goto f
	}
	goto bC
bD:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+288))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = 7
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+164))
	if bp == 0 {
		goto b
	}
	H = bp
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 7
	dH = *(*int32)(unsafe.Add(a, uint32(H)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = dH + 1
	bq = *(*int32)(unsafe.Add(a, uint32(H)+164))
	if bq != 0 {
		H = bq
		goto bJ
	}
	goto b
ah:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	Y = dT
	goto ai
aj:
	if Y != 0 {
		aB = Y
		aC = F
		aM = n
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = dV - 8
	aL = *(*int64)(unsafe.Add(a, uint32(Z)))
	bv = base.B2i32(uint64(aL) < 2)
	if bv != 0 {
		dW = *(*int32)(unsafe.Add(a, _consts[22]))
		z = Z
		aa = base.B2i32(dW == 0)
		am = aL
		goto ak
	}
	b1 = aL - 1
	*(*int64)(unsafe.Add(a, uint32(Z))) = b1
	aB = Z
	aC = bv
	aM = b1
	goto e
al:
	if aa != 0 {
		by = aa
		goto ar
	}
	dY = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = dY
	goto am
an:
	m.StepsLeft = c - 1
	d0 = m.T0[ab].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		e = z
		f = ab
		i = am
		j = L
		k = h
		g = 6
		goto a
	}
	aA = d0
	goto ao
ap:
	d3 = 20090600
	d4 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = d4 - aA
	d5 = 20090636
	d6 = *(*int32)(unsafe.Add(a, _consts[25]))
	bw = d6 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bw
	bx = bw
	goto aq
as:
	d8 = *(*int32)(unsafe.Add(a, _consts[26]))
	ac = d8
	goto at
au:
	m.StepsLeft = c - 1
	m.T0[ac].(func(*base.Module, int32))(m, z)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		e = z
		f = ac
		i = am
		j = L
		k = h
		g = 7
		goto a
	}
	goto av
aw:
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ec)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	m.StepsLeft = c
	return 7
ax:
	*(*int64)(unsafe.Add(a, uint32(ad))) = 1
	aD = ad + 8
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bA != 0 {
		goto bK
	}
bL:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	bO = aD
	b3 = aN
	goto a3
bK:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, aD, ee, bA)
	goto bL
az:
	eh = *(*int32)(unsafe.Add(a, _consts[18]))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = ei - 8
	I = eh
	goto aA
aB:
	bD = ej
	goto aC
aD:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 8) != 0 {
		goto bM
	}
	ae = I
bN:
	en = m.G1
	if ae != 0 {
		goto bO
	}
	bE = 1
bP:
	if bE == 0 {
		bG = ae
		aO = an
		goto aM
	}
	aE = ae
	goto aE
bM:
	m.StepsLeft = c - 1
	el = Fn2170(m)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == 1 {
		e = p
		f = I
		i = u
		j = an
		k = h
		g = 8
		goto a
	}
	ae = el
	goto bN
bO:
	bE = en
	goto bP
aF:
	ao = an
	goto aG
aH:
	m.StepsLeft = c - 1
	eq = Fn2177(m, p, ao)
	a = m.M
	c = m.StepsLeft
	er = m.G1
	if er == 1 {
		e = p
		f = aE
		i = u
		j = ao
		k = h
		g = 9
		goto a
	}
	af = eq
	goto aI
aJ:
	bF = es
	goto aK
aN:
	eu = *(*int32)(unsafe.Add(a, _consts[22]))
	ag = base.B2i32(eu == 0)
	goto aO
aP:
	if ag != 0 {
		bJ = ag
		goto aV
	}
	ew = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = ew
	goto aQ
aR:
	m.StepsLeft = c - 1
	ey = m.T0[ah].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		e = p
		f = ah
		i = u
		j = aO
		k = h
		g = 10
		goto a
	}
	aF = ey
	goto aS
aT:
	eB = 20090600
	eC = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = eC - aF
	eD = 20090636
	eE = *(*int32)(unsafe.Add(a, _consts[25]))
	bH = eE - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bH
	bI = bH
	goto aU
aW:
	eG = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = eG
	goto aX
aY:
	m.StepsLeft = c - 1
	m.T0[ai].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		e = p
		f = ai
		i = u
		j = aO
		k = h
		g = 11
		goto a
	}
	goto aZ
a0:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	eL = eK | bK
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(eL)
	m.StepsLeft = c
	return 7
a1:
	bM = bL + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = bM
	goto a2
a4:
	bP = bO
	goto a5
a7:
	m.StepsLeft = c
	return bQ
}
func Fn3395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dg, dh, di, dj, dk, d, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, i, e, G, bL, bM, au, bN, U, H, a6, l, n, dx int32
	var dy, dz, dA, dB, dC, dD, o, dE, bO, a7, bP, av, a8, V, dF, bQ int32
	var dG, dH, bR, a9, dI, bS, bT, dJ, dK, bU, bV, f, dL, bW, bX, q int32
	var ba, p, dM, dN, dO, bY, dP, bZ, b0, bb, bc, bd, dQ, dR, dS, dT int32
	var dU, dV, b1, dW, dX, aw, ax, dY, dZ, d0, d1, d2, d3, d4, d5, b2 int32
	var d6, d7, b3, d8, d9, ea, eb, ec, ed, ee, ef, b4, eg, eh, ei, be int32
	var b5, ej, b6, ak, c, ek, ay, el, bf, b7, b8, J, az, bg, em, b9 int32
	var en, eo, ca, bh, ep, cb, eq, er, cc, cd, h, es, bi, bj, ce, cf int32
	var cg, et, ch, bk, ci, cj, aA, bl, ck, eu, K, W, X, L, ev, ew int32
	var cl, ex, ey, cm, ez, Y, eA, eB, eC, N, eD, cn, eE, co, eF, eG int32
	var eH, eI, eJ, cp, eK, eL, Z, bm, eM, eN, eO, eP, eQ, eR, eS, bn int32
	var eT, eU, cq, eV, al, cr, cs, eW, ct, eX, eY, eZ, e0, e1, bo, e2 int32
	var cu, e3, j, bp, e4, e5, e6, e7, cv, e8, cw, bq, e9, cx, fa, fb int32
	var cy, cz, am, fc, cA, cB, cC, cD, fd, fe, ff, fg, fh, fi, cE, fj int32
	var fk, fl, fm, fn, fo, fp, cF, aa, br, bs, fq, cG, bt, fr, an, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, ab, cQ, aB, cR, aC, aD, r, O int32
	var P, fs, ft, cS, aE, aF, bu, aG, bv, Q, fu, bw, bx, cT, fv, fw int32
	var cU, by, cV, cW, cX, cY, bz, cZ, bA, bB, c0, aH, I, aI, aJ, R int32
	var bC, ao, aK, aL, c1, bD, ac, ap, fx, bE, bF, c2, fy, fz, c3, bG int32
	var c4, c5, bH, c6, c7, c8, bI, ad, ae, af, ag, ah, ai, aj, fA, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, fB, fC, aU, fD, fE, fF, bJ, fG, fH int32
	var fI, fJ, fK, c9, da, db, bK, fL, fM, aV, fN, fO, aq, aW, aX, aY int32
	var aZ, ar, a0, a1, a2, as, a3, a4, fP, dc, fQ, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, fR, fS, fT, fU, fV, fW, g, fX int32
	var fY, fZ int32
	var f0, dd, de, S, df, f1, T, at, a5, F int64
	_, _ = fH, fJ
	k = 0
	dg = m.G1
	if dg == 2 {
		goto j
	}
	i = l0
	e = l1
	G = l2
	bL = k
	bM = k
	au = k
	bN = k
	U = k
	H = k
	a6 = k
	l = k
	n = k
	dd = 0
k:
	dx = m.G1
	if dx == 2 {
		goto l
	}
	o = k
m:
	dE = m.G1
	if dE == 0 {
		goto n
	}
	av = bL
	a8 = bM
	V = bN
	S = dd
o:
	dF = m.G1
	if dF == 0 {
		goto p
	}
	a9 = a8
q:
	dI = m.G1
	bS = 0
	if base.B2i32(dI == bS)|base.B2i32(o == bS) != 0 {
		goto r
	}
	bU = a6
s:
	bV = a9
	f = bU
t:
	dL = m.G1
	if dL == 0 {
		goto u
	}
	q = av
	ba = bV
	p = V
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	bc = ba
	bd = au
x:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	b6 = bc
z:
	ak = bd
	c = b6
d:
	ek = m.G1
	if ek != 0 {
		goto A
	}
	ay = base.B2i32(e != 1)
B:
	el = m.G1
	if el == 0 {
		goto C
	}
	J = G
	az = q
	bg = ay
D:
	em = m.G1
	if em == 0 {
		goto E
	}
	bh = bg
F:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	cc = U
H:
	cd = bh
	h = cc
I:
	es = m.G1
	if es == 0 {
		goto J
	}
	K = J
	W = az
	X = cd
	L = p
	T = S
K:
	ev = m.G1
	if ev == 0 {
		goto L
	}
M:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(o == 3) != 0 {
		goto N
	}
	cm = i
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	Y = cm
Q:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(o == 4) != 0 {
		goto R
	}
	N = H
S:
	eD = m.G1
	if N != 0 {
		goto T
	}
	cn = 1
U:
	if cn != 0 {
		goto V
	}
W:
	fo = m.G1
	if fo == 0 {
		goto X
	}
	cK = K
	cL = W
	cM = X
	cN = h
	cO = l
	cP = n
Y:
	ab = Y
	cQ = cK
	aB = cL
	cR = cM
	aC = L
	aD = cN
	r = N
	O = cO
	P = cP
	at = T
Z:
	fs = m.G1
	if fs == 0 {
		goto aa
	}
	aM = e
	aN = cQ
	aO = aB
	aP = c
	aQ = cR
	aR = aC
	aS = aD
	aT = f
ab:
	fB = m.G1
	if fB == 0 {
		goto ac
	}
	aU = aM
ad:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(o == 6) != 0 {
		goto ae
	}
	bJ = aN
af:
	fG = m.G1
	if fG == 0 {
		goto ag
	}
	da = aU
ah:
	db = da
	bK = bJ
ai:
	fL = m.G1
	if fL == 0 {
		goto aj
	}
	aV = db
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(o == 7) != 0 {
		goto al
	}
am:
	aq = ab
	aW = aV
	aX = bK
	aY = aO
	aZ = aP
	ar = aQ
	a0 = aR
	a1 = aS
	a2 = r
	as = aT
	a3 = O
	a4 = P
	a5 = at
f:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(o == 8) != 0 {
		goto an
	}
b:
	m.StepsLeft = b
	return
j:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 56
	dk = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	du = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = dl
	e = dw
	G = dm
	bL = dn
	bM = do
	au = dp
	bN = dq
	U = dr
	H = ds
	a6 = dt
	l = du
	n = dv
	dd = f0
	goto k
a:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = E
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = F
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 56
	m.StepsLeft = b
	return
l:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	o = dD
	goto m
n:
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+16)))
	de = int64(1) << (uint(base.I64_extend_i32_u(a7)) % 64) & -6148914691236517206
	if de != 0 {
		goto b
	}
	bP = 514
	av = a7
	a8 = base.B2i32(a7&bP != bP)
	V = bO
	S = de
	goto o
p:
	if a8 != 0 {
		goto ao
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	dG = base.B2i32(bQ != 1)
	if bQ == 1 {
		dH = *(*int32)(unsafe.Add(a, uint32(V)+8))
		bV = dG
		f = dH
		goto t
	}
ao:
	bR = av & 1
	if bR != 0 {
		goto b
	}
	a9 = bR
	goto q
r:
	bT = 1
	m.StepsLeft = b - 1
	dJ = Fn2183(m, V, bT)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bT {
		s = i
		t = e
		u = G
		v = av
		w = a9
		x = au
		y = V
		z = U
		A = H
		B = a6
		C = l
		D = n
		F = S
		E = 0
		goto a
	}
	bU = dJ
	goto s
u:
	if f == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+16)))
	q = bW
	ba = base.B2i32(bX&2 == 0)
	p = bX
	goto v
w:
	if ba != 0 {
		goto ap
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if dN == 1 {
		dO = *(*int32)(unsafe.Add(a, uint32(q)+12))
		ak = au
		c = dO
		goto d
	}
ap:
	if p&16 != 0 {
		goto aq
	}
	b0 = 0
	bb = p & 1
	if bb != 0 {
		ak = bb
		c = b0
		goto d
	}
	bc = b0
	bd = bb
	goto x
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dP = base.B2i32(p&1024 == 0)
	if p&1024 == 0 {
		ak = dP
		c = bY
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = bZ
	c = bY + bZ
	goto d
y:
	dR = m.G1
	if dR == 2 {
		goto ar
	}
	aw = q
	ax = 1
as:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto at
	}
	b2 = 0
au:
	if base.B2i32(dY == 0)|base.B2i32(b2 == 0) != 0 {
		goto av
	}
	b3 = ax
aw:
	d8 = m.G1
	if d8 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b5 = 1
	ej = m.G1
	if ej == b5 {
		s = i
		t = e
		u = G
		v = q
		w = bc
		x = bd
		y = p
		z = U
		A = H
		B = f
		C = l
		D = n
		F = S
		E = b5
		goto a
	}
	b6 = be
	goto z
ar:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	dX = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aw = dW
	ax = dX
	goto as
ay:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aw
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ax
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	be = 0
	goto g
at:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	b2 = d5
	goto au
av:
	m.StepsLeft = b - 1
	d6 = Fn2183(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto ay
	}
	b3 = d6
	goto aw
ax:
	if b3 != 0 {
		d9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
		be = d9
		goto g
	}
	be = 0
	goto g
A:
	ay = ak
	goto B
C:
	if ay == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bf == 0 {
		goto b
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+16)))
	b8 = 514
	J = bf
	az = b7
	bg = base.B2i32(b7&b8 != b8)
	goto D
az:
	ab = i
	cQ = G
	aB = q
	cR = ay
	aC = p
	aD = U
	r = 19340868
	O = 1
	P = 19340864
	at = S
	goto Z
E:
	if bg != 0 {
		goto aA
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+18)))
	en = base.B2i32(b9 != 1)
	if b9 == 1 {
		eo = *(*int32)(unsafe.Add(a, uint32(J)+8))
		cd = en
		h = eo
		goto I
	}
aA:
	ca = az & 1
	if ca != 0 {
		goto b
	}
	bh = ca
	goto F
G:
	cb = 1
	m.StepsLeft = b - 1
	eq = Fn2183(m, J, cb)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cb {
		s = i
		t = e
		u = J
		v = az
		w = c
		x = bh
		y = p
		z = U
		A = H
		B = f
		C = l
		D = n
		F = S
		E = 2
		goto a
	}
	cc = eq
	goto H
J:
	if h == 0 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bi == 0 {
		goto aB
	}
	bj = h
	ce = bi
	cf = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ce&255) < 192 {
		goto aD
	}
	ch = bj
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = ch + 1
	ci = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	if ci < -64 {
		ch = bk
		goto aE
	}
	cj = bk
	aA = ci
aF:
	bl = cf + 1
	if aA&255 != 0 {
		bj = cj
		ce = aA
		cf = bl
		goto aC
	}
	df = base.I64_extend_i32_u(bl) << 3
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	eu = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	f1 = int64(*(*int32)(unsafe.Add(a, uint32(eu)+128)))
	K = ck
	W = aA
	X = base.B2i32(df <= f1)
	L = bl
	T = df
	goto K
aB:
	aq = i
	aW = e
	aX = J
	aY = bi
	aZ = c
	ar = c
	a0 = p
	a1 = h
	a2 = H
	as = f
	a3 = l
	a4 = n
	a5 = S
	goto f
aD:
	cg = bj + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	cj = cg
	aA = et
	goto aF
L:
	if X != 0 {
		Y = i
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 18
	goto M
N:
	cl = 1
	m.StepsLeft = b - 1
	ex = Fn2238(m, K, 16863410, -1, cl, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == cl {
		s = i
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = H
		B = f
		C = l
		D = n
		F = T
		E = 3
		goto a
	}
	cm = ex
	goto O
P:
	m.StepsLeft = b
	return
R:
	m.StepsLeft = b - 1
	eB = Fn2174(m, T)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		s = Y
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = H
		B = f
		C = l
		D = n
		F = T
		E = 4
		goto a
	}
	N = eB
	goto S
T:
	cn = eD
	goto U
V:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(o == 5) != 0 {
		goto aG
	}
aH:
	fn = m.G1
	if fn == 0 {
		goto aI
	}
	goto W
aG:
	co = 0
	eF = m.G1
	if eF == 2 {
		goto aJ
	}
	Z = Y
	bm = co
aK:
	eM = m.G1
	if eM == 2 {
		goto aL
	}
	bn = co
aM:
	eT = m.G1
	eU = m.G1
	if eU != 0 {
		goto aN
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+17)))
	al = cq
	cr = base.B2i32(eV&144 == 0)
aO:
	if cr != 0 {
		goto aP
	}
	cs = 1
aQ:
	if cs != 0 {
		goto aR
	}
aS:
	e0 = m.G1
	if e0 == 0 {
		goto aT
	}
aU:
	bo = al
aV:
	e2 = m.G1
	if e2 == 0 {
		goto aW
	}
	j = Z
	bp = bo
aX:
	e4 = m.G1
	if e4 == 0 {
		goto aY
	}
	bq = bp
aZ:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(bn == 1) != 0 {
		goto a0
	}
a1:
	fb = m.G1
	if fb == 0 {
		goto a2
	}
c:
	fm = m.G1
	if fm == 1 {
		s = Y
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = N
		B = f
		C = l
		D = n
		F = T
		E = 5
		goto a
	}
	goto aH
aJ:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 8
	eJ = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(cp)))
	eL = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Z = eK
	bm = eL
	goto aK
h:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = cD
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	goto c
aL:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bn = eS
	goto aM
aN:
	al = bm
	cr = bm
	goto aO
aP:
	cs = eT
	goto aQ
aR:
	eW = m.G1
	ct = 0
	if base.B2i32(eW == ct)|base.B2i32(bn == ct) != 0 {
		goto a3
	}
a4:
	eY = m.G1
	if eY == 0 {
		goto a5
	}
	goto aS
a3:
	m.StepsLeft = b - 1
	Fn2239(m, al)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		cB = Z
		cC = al
		cD = 0
		goto h
	}
	goto a4
a5:
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	bo = eZ
	goto aV
aT:
	e1 = 1
	*(*uint16)(unsafe.Add(a, uint32(al)+16)) = uint16(e1)
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = 7
	cu = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+83)))
	j = cu
	bp = e3
	goto aX
aY:
	if bp != 0 {
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+84)))
	if e5 != 0 {
		goto c
	}
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+83)) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+220))
	if 0 < e7 {
		goto a6
	}
a7:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+332)) = uint16(cv)
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+328))
	*(*int32)(unsafe.Add(a, uint32(j)+328)) = e8 + 1
	cw = *(*int32)(unsafe.Add(a, uint32(j)+288))
	if cw == cv {
		goto c
	}
	bq = cw
	goto aZ
a6:
	*(*int32)(unsafe.Add(a, uint32(j)+320)) = 1
	goto a7
a0:
	m.StepsLeft = b - 1
	Fn2234(m, bq, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fa = m.G1
	if fa == cx {
		cB = j
		cC = bq
		cD = cx
		goto h
	}
	goto a1
a2:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+288))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = 7
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+164))
	if cz == 0 {
		goto c
	}
	am = cz
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 7
	fc = *(*int32)(unsafe.Add(a, uint32(am)+40))
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = fc + 1
	cA = *(*int32)(unsafe.Add(a, uint32(am)+164))
	if cA != 0 {
		am = cA
		goto a8
	}
	goto c
aI:
	m.StepsLeft = b
	return
X:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fp == 0 {
		goto a9
	}
	cF = N + L<<2
	aa = h
	br = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = br << 2
	*(*int32)(unsafe.Add(a, uint32(N+bs))) = aa
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32(fq) < 192 {
		goto bb
	}
	cG = aa
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = cG + 1
	fr = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	if fr < -64 {
		cG = bt
		goto bc
	}
	an = bt
bd:
	cH = bs + cF
	*(*int32)(unsafe.Add(a, uint32(cH))) = an - aa
	cI = br + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cJ != 0 {
		aa = an
		br = cI
		goto ba
	}
	cK = cJ
	cL = bs
	cM = cH
	cN = an
	cO = cI
	cP = cF
	goto Y
a9:
	aq = Y
	aW = e
	aX = K
	aY = W
	aZ = c
	ar = c
	a0 = L
	a1 = h
	a2 = N
	as = f
	a3 = l
	a4 = n
	a5 = T
	goto f
bb:
	an = aa + 1
	goto bd
aa:
	ft = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if cS&1 == 0 {
		aH = aB
		I = c
		aI = aC
		aJ = aD
		R = f
		goto i
	}
	if c == 0 {
		aH = aB
		I = c
		aI = aC
		aJ = aD
		R = f
		goto i
	}
	aE = c
	aF = f
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = P
	aG = r
	bv = O
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(Q) <= uint32(aE) {
		goto bg
	}
bh:
	cX = 4
	cY = aG + cX
	bz = bv - 1
	if bz != 0 {
		bu = bu + cX
		aG = cY
		bv = bz
		goto bf
	}
	aH = cY
	I = aE
	aI = bz
	aJ = Q
	R = aF
i:
	bC = cS & 2
	if bC == 0 {
		goto bi
	}
	if I == 0 {
		goto bj
	}
	ao = I
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = P
	aL = r
	c1 = ao
	bD = O
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(ac) <= uint32(ao) {
		goto bm
	}
	bH = c1
bn:
	c6 = 4
	c7 = aK + c6
	c8 = aL + c6
	bI = bD - 1
	if bI != 0 {
		aK = c7
		aL = c8
		c1 = bH
		bD = bI
		goto bl
	}
	ad = c7
	ae = c8
	af = bH
	ag = ao
	ah = bI
	ai = ac
	aj = R
e:
	if e == 1 {
		aq = ab
		aW = e
		aX = ad
		aY = ae
		aZ = af
		ar = ag
		a0 = ah
		a1 = ai
		a2 = r
		as = aj
		a3 = O
		a4 = P
		a5 = at
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, _consts[22]))
	aM = base.B2i32(fA == 0)
	aN = ad
	aO = ae
	aP = af
	aQ = ag
	aR = ah
	aS = ai
	aT = aj
	goto ab
bo:
	ad = c0
	ae = aG
	af = bB
	ag = bA
	ah = bv
	ai = Q
	aj = cZ
	goto e
bp:
	cZ = Q + aF
	bA = 0
	bB = aE - Q
	c0 = base.B2i32(bB == bA)
	if c0 == bA {
		aE = bB
		aF = cZ
		goto be
	}
	goto bo
bg:
	fu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if Q != 0 {
		goto bq
	}
br:
	cW = 0
bs:
	if cW == 0 {
		goto bp
	}
	goto bh
bq:
	bw = aF
	bx = fu
	cT = Q
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	cU = fv - fw
	if cU != 0 {
		cW = cU
		goto bs
	}
	by = 1
	cV = cT - by
	if cV != 0 {
		bw = bw + by
		bx = bx + by
		cT = cV
		goto bt
	}
	goto br
bi:
	ad = bC
	ae = aH
	af = I
	ag = I
	ah = aI
	ai = aJ
	aj = R
	goto e
bj:
	ad = bC
	ae = aH
	af = I
	ag = I
	ah = aI
	ai = aJ
	aj = R
	goto e
bu:
	ad = aK
	ae = aL
	af = ap
	ag = 0
	ah = bD
	ai = ac
	aj = R
	goto e
bv:
	if ap != 0 {
		ao = ap
		goto bk
	}
	goto bu
bm:
	ap = ao - ac
	fx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ac != 0 {
		goto bw
	}
bx:
	c5 = 0
by:
	if c5 == 0 {
		goto bv
	}
	bH = ap
	goto bn
bw:
	bE = R + ap
	bF = fx
	c2 = ac
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	c3 = fy - fz
	if c3 != 0 {
		c5 = c3
		goto by
	}
	bG = 1
	c4 = c2 - bG
	if c4 != 0 {
		bE = bE + bG
		bF = bF + bG
		c2 = c4
		goto bz
	}
	goto bx
ac:
	if aM != 0 {
		db = aM
		bK = aN
		goto ai
	}
	fC = *(*int32)(unsafe.Add(a, _consts[23]))
	aU = fC
	goto ad
ae:
	m.StepsLeft = b - 1
	fE = m.T0[aU].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		s = ab
		t = aU
		u = aN
		v = aO
		w = aP
		x = aQ
		y = aR
		z = aS
		A = r
		B = aT
		C = O
		D = P
		F = at
		E = 6
		goto a
	}
	bJ = fE
	goto af
ag:
	fH = 20090600
	fI = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = fI - bJ
	fJ = 20090636
	fK = *(*int32)(unsafe.Add(a, _consts[25]))
	c9 = fK - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = c9
	da = c9
	goto ah
aj:
	fM = *(*int32)(unsafe.Add(a, _consts[26]))
	aV = fM
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		s = ab
		t = aV
		u = bK
		v = aO
		w = aP
		x = aQ
		y = aR
		z = aS
		A = r
		B = aT
		C = O
		D = P
		F = at
		E = 7
		goto a
	}
	goto am
an:
	dc = 1
	m.StepsLeft = b - 1
	Fn2323(m, aq, as, ar, dc, -1)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == dc {
		s = aq
		t = aW
		u = aX
		v = aY
		w = aZ
		x = ar
		y = a0
		z = a1
		A = a2
		B = as
		C = a3
		D = a4
		F = a5
		E = 8
		goto a
	}
	goto b
	goto b
}
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var T, bz, bA, bB, bC, bD, h, bE, bF, bG, bH, bI, o, aA, i, aB int32
	var aC, bJ, bK, bL, bM, bN, bO, bP, z, bQ, bR, aD, aE, bS, c, A int32
	var B, bT, aF, bU, aG, U, bV, bW, bX, bY, bZ, C, b0, b1, b2, b3 int32
	var D, j, aH, aI, b4, b5, b6, b7, b8, b9, ca, V, cb, cc, E, f int32
	var cd, ce, F, cf, aJ, cg, aK, ch, ci, cj, ck, cl, aL, W, cm, cn int32
	var q, co, aM, cp, cq, aN, cr, aO, cs, ct, aP, cu, aQ, aR, X, cv int32
	var cw, cx, cy, aS, aT, aU, cz, cA, cB, cC, cD, cE, G, cF, cG, cH int32
	var H, cI, Y, cJ, aV, cK, cL, aW, b, cM, aX, r, I, cN, aY, cO int32
	var aZ, cP, cQ, cR, Z, cS, cT, k, aa, cU, cV, a0, s, cW, cX, cY int32
	var cZ, c0, g, t, c1, c2, a1, u, c3, c4, c5, c6, c7, d, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var c8, c9, J, v, ab, da, db, dc, dd, bk, bl, bm, de, ac, ad, ae int32
	var af, ag, df, dg, dh, di, dj, dk, l, dl, dm, dn int32
	var ah, do, ai, dp, bn, K, dq, bo, L, dr, n, ds, dt, p, w, N int64
	var O, P, bp, du, bq, dv, Q, x, R, br, bs, dw, bt, dx, aj int64
	var dy, y, ak, al, bu, am, an, ao, dz, dA, dB, dC, dD, ap, aq, dE float64
	var dF, dG, dH, dI, ar, as, dJ, dK, dL, dM, dN, at, bv, dO, dP, dQ float64
	var dR, dS, au, bw, dT, dU, dV, dW, dX, av, bx, dY, dZ, d0, d1, d2 float64
	var d3, d4, aw, d5, d6, by, S, ax, ay, d7, d8, d9, ea, eb, az float64
	_, _ = cZ, c6
	T = 0
	ah = 0
	bz = m.G1
	if bz == 2 {
		goto o
	}
	o = l0
	aA = l1
	i = l2
	aB = T
	y = float64(0)
	ai = ah
	aC = T
p:
	bJ = m.G1
	if bJ == 2 {
		goto q
	}
	z = T
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	c = aA
	A = aB
	B = aC
t:
	bT = m.G1
	if B != 0 {
		goto u
	}
	aF = 1
v:
	if aF != 0 {
		goto w
	}
	aV = o
x:
	cK = m.G1
	if cK == 0 {
		goto y
	}
	aW = aV
z:
	b = aW
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	r = A
	K = ai
	I = B
C:
	cN = m.G1
	if I != 0 {
		goto D
	}
	aY = 1
E:
	if aY != 0 {
		goto F
	}
	L = K
G:
	cR = m.G1
	if cR != 0 {
		goto H
	}
	Z = base.B2i32(b == 0)
I:
	cS = m.G1
	if cS == 0 {
		goto J
	}
	J = i
	v = Z
	aw = y
	ab = I
K:
	da = m.G1
	if da == 0 {
		goto L
	}
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	by = aw
O:
	S = by
d:
	dd = m.G1
	if dd == 0 {
		goto P
	}
a:
	de = m.G1
	if de == 0 {
		goto Q
	}
R:
	m.StepsLeft = e
	return
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 36
	bD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dy = *(*float64)(unsafe.Add(a, uint32(h)+16))
	do = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = bE
	aA = bI
	i = bF
	aB = bG
	y = dy
	ai = do
	aC = bH
	goto p
e:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ag
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ae
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = af
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 36
	m.StepsLeft = e
	return
q:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	z = bP
	goto r
s:
	bR = m.G0
	aD = bR - 32
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(aE)+16)))
	c = aD
	A = aE
	B = base.B2i32(bS < 0)
	goto t
u:
	aF = bT
	goto v
w:
	bU = m.G1
	aG = 0
	if base.B2i32(bU == aG)|base.B2i32(z == aG) != 0 {
		goto S
	}
	Y = o
T:
	cJ = m.G1
	if cJ == 0 {
		b = Y
		goto A
	}
	aV = Y
	goto x
S:
	U = 0
	bV = m.G1
	if bV == 2 {
		goto U
	}
	D = o
	j = 40
	aH = U
	aI = U
V:
	b4 = m.G1
	if b4 == 2 {
		goto W
	}
	V = U
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	E = aH
	f = aI
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
	F = D
ab:
	cf = m.G1
	if F != 0 {
		goto ac
	}
	aJ = 1
ad:
	if aJ != 0 {
		goto ae
	}
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
h:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
	W = F
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	q = E
ak:
	co = m.G1
	if q != 0 {
		goto al
	}
	aM = 1
am:
	if aM != 0 {
		goto an
	}
	aP = q
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	aR = aP
aq:
	X = aR
ar:
	cv = m.G1
	if cv == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cI = m.G1
	if cI == 1 {
		ac = o
		ad = i
		ae = A
		az = y
		aj = ai
		af = B
		ag = 0
		goto e
	}
	Y = H
	goto T
U:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = b0
	j = b1
	aH = b3
	aI = b2
	goto V
i:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aU
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aT
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	H = 0
	goto b
W:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	V = ca
	goto X
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(0 < j)
	f = cc
	goto Z
aa:
	if E != 0 {
		W = D
		goto ai
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	F = base.B2i32(ce&144 == 0)
	goto ab
ac:
	aJ = cf
	goto ad
ae:
	cg = m.G1
	aK = 0
	if base.B2i32(cg == aK)|base.B2i32(V == aK) != 0 {
		goto at
	}
au:
	ci = m.G1
	if ci == 0 {
		goto h
	}
	goto af
at:
	m.StepsLeft = e - 1
	Fn2239(m, f)
	a = m.M
	e = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aS = F
		aT = E
		aU = 0
		goto i
	}
	goto au
ag:
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ck)
	goto h
ah:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	H = aL
	goto b
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	q = base.B2i32(j <= cn)
	goto ak
al:
	aM = co
	goto am
an:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(V == 1) != 0 {
		goto av
	}
	aO = q
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	aP = aO
	goto ao
av:
	m.StepsLeft = e - 1
	cq = Fn2235(m, f, j, 0)
	a = m.M
	e = m.StepsLeft
	aN = 1
	cr = m.G1
	if cr == aN {
		aS = W
		aT = q
		aU = aN
		goto i
	}
	aO = cq
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = ct
	goto ar
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	aR = aQ
	goto aq
as:
	cw = 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if X == 0 {
		goto ay
	}
	if j != 0 {
		goto az
	}
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = cy
	goto b
ay:
	H = 0
	goto b
az:
	base.MemoryFill(m, X, int32(0), j)
	goto aA
y:
	cL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aW = cL
	goto z
B:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	dp = int64(*(*uint16)(unsafe.Add(a, uint32(aX)+16)))
	bn = int64(1) << (uint(dp) % 64)
	r = aX
	K = bn
	I = base.B2i32(bn&1125899907104772 == 0)
	goto C
D:
	aY = cN
	goto E
F:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(z == 1) != 0 {
		goto aB
	}
aC:
	cQ = m.G1
	if cQ != 0 {
		goto aD
	}
	dq = int64(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	bo = int64(1) << (uint(dq) % 64)
aE:
	L = bo
	goto G
aB:
	m.StepsLeft = e - 1
	Fn2381(m, r, 0)
	a = m.M
	e = m.StepsLeft
	aZ = 1
	cP = m.G1
	if cP == aZ {
		ac = b
		ad = i
		ae = r
		az = y
		aj = K
		af = I
		ag = aZ
		goto e
	}
	goto aC
aD:
	bo = K
	goto aE
H:
	Z = r
	goto I
J:
	if Z != 0 {
		goto a
	}
	if L&6148914691236517205 == 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr - 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cT == 0 {
		goto aF
	}
	bu = y
aG:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if L&1347440720 != 0 {
		goto aH
	}
	J = t
	v = g
	aw = bu
	ab = base.B2i32(t&8 == 0)
	goto K
aF:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if aa&36 != 0 {
		goto aI
	}
	if aa&8 != 0 {
		goto aJ
	}
	if aa&18 == 0 {
		w = ah
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cU == 0 {
		w = ah
		goto f
	}
	cV = m.G0
	a0 = 16
	s = cV - a0
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = e - 1
	cZ = Fn2383(m, cW, s+8, cX, cY)
	a = m.M
	e = m.StepsLeft
	dt = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + a0
	p = dt
j:
	if p != int64(-9223372036854775807-1) {
		goto aK
	}
aL:
	if !(0 <= n) {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = n & 9223372036854775807
		goto a
	}
k:
	c0 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(c0)
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(P-4503599627370496) <= 18437736874454810624 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(P)
	al = float64(0)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = al
	bu = al
	goto aG
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n - O
	goto a
l:
	if 0 <= n {
		O = N
		goto c
	}
	if 1-N < -9223372036854775807-n {
		goto k
	}
	O = N
	goto c
f:
	if n <= 0 {
		O = w
		goto c
	}
	if uint64(0-w) <= uint64(n^9223372036854775807) {
		O = w
		goto c
	}
	goto k
aK:
	if 0 < p {
		N = p
		goto l
	}
	w = p
	goto f
aI:
	ds = *(*int64)(unsafe.Add(a, uint32(k)))
	p = ds
	goto j
aJ:
	ak = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(ak, float64(-9.223372036854775e+18)) != 0 {
		goto aL
	}
	if base.F64_gt(ak, float64(9.223372036854775e+18)) != 0 {
		N = 9223372036854775807
		goto l
	}
	p = base.I64_trunc_sat_f64_s(ak)
	goto j
aM:
	bp = base.I64_rem_s(P, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(P - bp)
	al = base.F64_convert_i64_s(bp)
	goto aN
aH:
	if t&36 != 0 {
		goto aO
	}
	if t&8 != 0 {
		goto aP
	}
	bq = 0
	if t&18 == 0 {
		x = bq
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c1 == 0 {
		x = bq
		goto g
	}
	c2 = m.G0
	a1 = 16
	u = c2 - a1
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	m.StepsLeft = e - 1
	c6 = Fn2383(m, c3, u+8, c4, c5)
	a = m.M
	e = m.StepsLeft
	dv = *(*int64)(unsafe.Add(a, uint32(u)+8))
	m.G0 = u + a1
	Q = dv
m:
	if Q == int64(-9223372036854775807-1) {
		goto n
	}
	x = Q
g:
	R = 0 - x
	c7 = m.G0
	d = c7 - 32
	if uint64(R-4503599627370496) <= 18437736874454810624 {
		goto aQ
	}
	ar = base.F64_convert_i64_s(R)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ar
	as = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = as
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(as, ar)
	a8 = base.F64_gt(base.F64_abs(as), base.F64_abs(ar))
	if a8 != 0 {
		goto aR
	}
	a9 = d + 24
aS:
	dJ = *(*float64)(unsafe.Add(a, uint32(a9)))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a8 != 0 {
		goto aT
	}
	ba = d + 16
aU:
	dL = *(*float64)(unsafe.Add(a, uint32(ba)))
	dM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dK, base.F64_add(dL, base.F64_sub(dJ, dM)))
	dN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dN
aV:
	bs = x
aW:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if c8 == 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bt = dw - bs
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	d3 = *(*float64)(unsafe.Add(a, uint32(b)))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_sub(base.F64_add(d3, d4), base.F64_convert_i64_s(bt)), float64(5.421010862427522e-20))), float64(0.5)) == 0 {
		goto a
	}
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(c9)
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4890909195324358640
	at = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = at
	bv = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(at, bv)
	bb = base.F64_gt(base.F64_abs(at), base.F64_abs(bv))
	if bb != 0 {
		goto aX
	}
	bc = c + 24
aY:
	dO = *(*float64)(unsafe.Add(a, uint32(bc)))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bb != 0 {
		goto aZ
	}
	bd = c + 16
a0:
	dQ = *(*float64)(unsafe.Add(a, uint32(bd)))
	dR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dP, base.F64_add(dQ, base.F64_sub(dO, dR)))
	dS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4670232263827390464
	au = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = au
	bw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(au, bw)
	be = base.F64_gt(base.F64_abs(au), base.F64_abs(bw))
	if be != 0 {
		goto a1
	}
	bf = c + 24
a2:
	dT = *(*float64)(unsafe.Add(a, uint32(bf)))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if be != 0 {
		goto a3
	}
	bg = c + 16
a4:
	dV = *(*float64)(unsafe.Add(a, uint32(bg)))
	dW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dU, base.F64_add(dV, base.F64_sub(dT, dW)))
	dX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dX
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	av = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = av
	bx = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(av, bx)
	bh = base.F64_gt(base.F64_abs(av), base.F64_abs(bx))
	if bh != 0 {
		goto a5
	}
	bi = c + 24
a6:
	dY = *(*float64)(unsafe.Add(a, uint32(bi)))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bh != 0 {
		goto a7
	}
	bj = c + 16
a8:
	d0 = *(*float64)(unsafe.Add(a, uint32(bj)))
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dZ, base.F64_add(d0, base.F64_sub(dY, d1)))
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = d2
	bs = int64(-9223372036854775807 - 1)
	goto aW
aO:
	du = *(*int64)(unsafe.Add(a, uint32(g)))
	Q = du
	goto m
aP:
	am = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(am, float64(-9.223372036854775e+18)) != 0 {
		goto n
	}
	if base.F64_gt(am, float64(9.223372036854775e+18)) != 0 {
		x = 9223372036854775807
		goto g
	}
	Q = base.I64_trunc_sat_f64_s(am)
	goto m
aQ:
	br = base.I64_rem_s(R, int64(16384))
	an = base.F64_convert_i64_s(R - br)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	ao = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ao
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(ao, an)
	a2 = base.F64_gt(base.F64_abs(ao), base.F64_abs(an))
	if a2 != 0 {
		goto a9
	}
	a3 = d + 24
ba:
	dz = *(*float64)(unsafe.Add(a, uint32(a3)))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a2 != 0 {
		goto bb
	}
	a4 = d + 16
bc:
	dB = *(*float64)(unsafe.Add(a, uint32(a4)))
	dC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dA, base.F64_add(dB, base.F64_sub(dz, dC)))
	dD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dD
	ap = base.F64_convert_i64_s(br)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	aq = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(aq, ap)
	a5 = base.F64_gt(base.F64_abs(aq), base.F64_abs(ap))
	if a5 != 0 {
		goto bd
	}
	a6 = d + 24
be:
	dE = *(*float64)(unsafe.Add(a, uint32(a6)))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a5 != 0 {
		goto bf
	}
	a7 = d + 16
bg:
	dG = *(*float64)(unsafe.Add(a, uint32(a7)))
	dH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dF, base.F64_add(dG, base.F64_sub(dE, dH)))
	dI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dI
	goto aV
a9:
	a3 = d + 16
	goto ba
bb:
	a4 = d + 24
	goto bc
bd:
	a6 = d + 16
	goto be
bf:
	a7 = d + 24
	goto bg
aR:
	a9 = d + 16
	goto aS
aT:
	ba = d + 24
	goto aU
aX:
	bc = c + 16
	goto aY
aZ:
	bd = c + 24
	goto a0
a1:
	bf = c + 16
	goto a2
a3:
	bg = c + 24
	goto a4
a5:
	bi = c + 16
	goto a6
a7:
	bj = c + 24
	goto a8
L:
	if ab == 0 {
		goto bh
	}
	if J&36 != 0 {
		goto bi
	}
	if J&18 == 0 {
		S = float64(0)
		goto d
	}
	goto M
bh:
	d5 = *(*float64)(unsafe.Add(a, uint32(v)))
	S = d5
	goto d
bi:
	dx = *(*int64)(unsafe.Add(a, uint32(v)))
	S = base.F64_convert_i64_s(dx)
	goto d
N:
	m.StepsLeft = e - 1
	d6 = Fn2182(m, v)
	a = m.M
	e = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		ac = b
		ad = J
		ae = v
		az = aw
		aj = L
		af = ab
		ag = 2
		goto e
	}
	by = d6
	goto O
P:
	ax = base.F64_neg(S)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ay
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(ay, ax)
	bk = base.F64_gt(base.F64_abs(ay), base.F64_abs(ax))
	if bk != 0 {
		goto bj
	}
	bl = c + 24
bk:
	d7 = *(*float64)(unsafe.Add(a, uint32(bl)))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bk != 0 {
		goto bl
	}
	bm = c + 16
bm:
	d9 = *(*float64)(unsafe.Add(a, uint32(bm)))
	ea = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(d8, base.F64_add(d9, base.F64_sub(d7, ea)))
	eb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eb
	goto a
bj:
	bl = c + 16
	goto bk
bl:
	bm = c + 24
	goto bm
Q:
	m.G0 = c + 32
	goto R
}
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cF, cG, cH, cI, cJ, w, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, a2, e, H, a3, I, bO, a4, a5, a6, a7, cU, cV, cW, cX, cY int32
	var cZ, c0, f, c1, c2, bP, aq, c, c3, c4, ar, c5, bQ, bR, c6, c7 int32
	var bS, c8, g, c9, d, u, da, db, X, O, P, dc, dd, J, Y, de int32
	var df, Q, dg, z, a8, bT, a9, D, R, i, as, dh, Z, bU, di, dj int32
	var bV, ba, bb, dk, bc, dl, dm, bW, aa, h, dn, bX, at, K, do, au int32
	var av, dp, bY, bZ, dq, bd, be, bf, bg, dr, b0, ds, dt, b1, aw, ax int32
	var v, du, dv, ay, az, E, dw, dx, dy, F, dz, dA, aA, b2, dB, b3 int32
	var dC, dD, dE, dF, ab, dG, b4, dH, aB, dI, dJ, dK, b5, bh, aC, dL int32
	var dM, ac, aD, ad, dN, dO, dP, aE, dQ, dR, dS, dT, dU, dV, aF, aG int32
	var aH, aI, aJ, aK, dW, dX, dY, b6, bi, ae, G, A, B, C, dZ, d0 int32
	var af, d1, t, d2, d3, aL, d4, aM, d5, b7, aN, d6, bj, S, b8, b9 int32
	var ca, cb, bk, cc, cd, ce, bl, cf, cg, d7, ag, ch, d8, aO, bm, d9 int32
	var ea, eb, aP, ec, ci, cj, ah, ai, L, ed, aQ, ee, bn, x, ef, ck int32
	var eg, aR, eh, aS, ei, cl, aT, ej, bo, T, cm, cn, co, cp, bp, cq int32
	var cr, cs, bq, ct, cu, ek, aj, cv, br, cw, ak, al, am, bs, el, em int32
	var en, an, eo, aU, aV, aW, ao, ep, eq, cx, bt, bu, bv, aX, er, cy int32
	var cz, es, et, cA, aY, U, bw, V, eu, bx, ev, aZ, W, ew, ex, a0 int32
	var ey, ez, eA, by, eB, eC, eD, eE, eF, cB, cC, cD, bz, eG, eH, a1 int32
	var eI, eJ, bA, bB, bC, ap, bD, bE, bF, eK, eL, eM, eN, j, k, l int32
	var n, o, p, q, r, s, eO, eP, eQ, eR, eS, eT, y, eU, eV, eW int32
	var eX, eY, bG, eZ, e0, bH, e1, e2, bI, e3, cE, e4, bJ int64
	var bK, bL, bM, bN float64
	_, _ = eC, eE
	N = 0
	cF = m.G1
	if cF == 2 {
		goto w
	}
	a2 = l0
	e = l1
	H = l2
	a3 = l3
	I = l4
	bO = N
	a4 = N
	a5 = N
	a6 = N
	a7 = N
x:
	cU = m.G1
	if cU == 2 {
		goto y
	}
	f = N
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	aq = a3
	c = bO
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	ar = a2
D:
	c5 = m.G1
	bQ = 0
	if base.B2i32(c5 == bQ)|base.B2i32(f == bQ) != 0 {
		goto E
	}
	bS = ar
F:
	c8 = m.G1
	if c8 == 0 {
		goto d
	}
	g = bS
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	a9 = aq
	D = a4
	R = a5
	i = a6
	as = a7
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	ba = a9
	bb = as
K:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bW = ba
M:
	aa = bW
	h = bb
i:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	at = aa
	K = I
O:
	do = m.G1
	if do == 0 {
		goto P
	}
	bf = at
	bg = D
Q:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
	b1 = R
S:
	aw = bf
	ax = bg
	v = b1
j:
	du = m.G1
	if du == 0 {
		goto T
	}
	ay = aw
	az = K
	E = ax
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	F = az
W:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto X
	}
	aA = base.B2i32(F != 25)
Y:
	if aA != 0 {
		goto Z
	}
	b2 = 1
aa:
	if b2 != 0 {
		goto ab
	}
ac:
	dE = m.G1
	if dE == 0 {
		goto ad
	}
	ab = aA
ae:
	dG = m.G1
	if dG == 0 {
		goto af
	}
ag:
	dH = m.G1
	if dH == 0 {
		goto ah
	}
	aB = ab
ai:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	b5 = F
ak:
	bh = aB
	aC = b5
al:
	dL = m.G1
	if dL == 0 {
		goto am
	}
	ac = bh
	aD = aC
	ad = E
an:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
	aE = aD
ap:
	dQ = m.G1
	if dQ == 0 {
		goto aq
	}
	aF = g
	aG = ac
	aH = aE
	aI = ad
	aJ = v
	aK = i
ar:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
	b6 = aH
at:
	bi = aF
	ae = aG
	G = b6
	A = aI
	B = aJ
	C = aK
n:
	dZ = m.G1
	if dZ == 0 {
		goto au
	}
	af = bi
av:
	d1 = m.G1
	if d1 == 0 {
		goto aw
	}
	aO = af
	bm = ae
ax:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
	aP = G
az:
	ec = m.G1
	if ec == 0 {
		goto aA
	}
	cj = aP
aB:
	ah = aO
	ai = bm
	L = cj
k:
	ed = m.G1
	if ed == 0 {
		goto aC
	}
	ak = ah
	al = e
	am = ai
	bs = L
aD:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 9) != 0 {
		goto aE
	}
	an = bs
aF:
	eo = m.G1
	if eo == 0 {
		goto aG
	}
	aU = ak
	aV = al
	aW = am
	ao = an
o:
	ep = m.G1
	if ep == 0 {
		goto aH
	}
	cx = ao
aI:
	bt = aU
	bu = aV
	bv = aW
	aX = cx
aJ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 10) != 0 {
		goto aK
	}
aL:
	et = m.G1
	if et != 0 {
		goto aM
	}
	cA = 0
aN:
	aY = bt
	U = bu
	bw = bv
	V = cA
p:
	eu = m.G1
	if eu == 0 {
		goto aO
	}
	aZ = aY
	W = bw
aP:
	ew = m.G1
	if ew == 0 {
		goto aQ
	}
	a0 = aZ
aR:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 11) != 0 {
		goto aS
	}
	by = U
aT:
	eB = m.G1
	if eB == 0 {
		goto aU
	}
	cC = a0
aV:
	cD = cC
	bz = by
aW:
	eG = m.G1
	if eG == 0 {
		goto aX
	}
	a1 = cD
aY:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
a0:
	bA = a1
	bB = bz
	bC = W
	ap = V
	bD = A
	bE = B
	bF = C
q:
	eK = m.G1
	if eK|ap == 0 {
		goto d
	}
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 13) != 0 {
		goto a1
	}
d:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
a3:
	m.StepsLeft = b
	return
w:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 40
	cJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = cK
	e = cT
	H = cL
	a3 = cM
	I = cN
	bO = cO
	a4 = cP
	a5 = cQ
	a6 = cR
	a7 = cS
	goto x
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = s
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = r
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 40
	m.StepsLeft = b
	return
y:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f = c0
	goto z
A:
	c2 = m.G0
	bP = c2 - 112
	m.G0 = bP
	aq = base.B2i32(a3 == 3)
	c = bP
	goto B
C:
	if aq != 0 {
		g = a2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = c4
	goto D
E:
	bR = 1
	m.StepsLeft = b - 1
	c6 = Fn2238(m, ar, 16974967, -1, bR, -1)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bR {
		j = ar
		k = e
		l = aq
		n = I
		o = a4
		p = a5
		q = a6
		r = a7
		s = 0
		goto a
	}
	bS = c6
	goto F
H:
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if u&36 != 0 {
		goto a4
	}
	if u&8 != 0 {
		goto a5
	}
	if u&18 == 0 {
		goto a6
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if da == 0 {
		O = u
		P = u
		goto l
	}
	m.StepsLeft = b - 1
	eY = Fn2181(m, d)
	a = m.M
	b = m.StepsLeft
	db = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bG = eY
	X = db
r:
	if bG < 0 {
		J = X
		goto c
	}
	O = X & 65535
	P = X
l:
	if O&36 != 0 {
		goto a7
	}
	if O&8 != 0 {
		goto a8
	}
	if O&18 == 0 {
		J = P
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc == 0 {
		J = P
		goto c
	}
	m.StepsLeft = b - 1
	e0 = Fn2181(m, d)
	a = m.M
	b = m.StepsLeft
	bH = e0
s:
	if 2147483646 < bH {
		goto a9
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	J = dd
c:
	if J&36 != 0 {
		goto ba
	}
	Y = J & 65535
	if Y&8 != 0 {
		goto bb
	}
	if Y&18 == 0 {
		Q = Y
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if de == 0 {
		Q = Y
		goto m
	}
	m.StepsLeft = b - 1
	e2 = Fn2181(m, d)
	a = m.M
	b = m.StepsLeft
	bI = e2
t:
	if bI < 0 {
		goto bc
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	Q = df
m:
	if Q&36 != 0 {
		goto bd
	}
	if Q&8 != 0 {
		goto be
	}
	cE = 0
	if Q&18 == 0 {
		bJ = cE
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dg == 0 {
		bJ = cE
		goto u
	}
	m.StepsLeft = b - 1
	e4 = Fn2181(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = e4
u:
	z = base.I32_wrap_i64(bJ)
b:
	a8 = 0
	base.MemoryFill(m, c+44, a8, int32(68))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a9 = a8
	D = bT
	R = 0
	i = z
	as = base.B2i32(bT == a8)
	goto I
a4:
	eX = *(*int64)(unsafe.Add(a, uint32(d)))
	bG = eX
	X = u
	goto r
a5:
	bK = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bK, float64(-9.223372036854775e+18)) != 0 {
		goto bf
	}
	if base.F64_gt(bK, float64(9.223372036854775e+18)) != 0 {
		goto bg
	}
	bG = base.I64_trunc_sat_f64_s(bK)
	X = u
	goto r
bf:
	J = u
	goto c
bg:
	O = u
	P = u
	goto l
a6:
	O = u
	P = u
	goto l
a7:
	eZ = *(*int64)(unsafe.Add(a, uint32(d)))
	bH = eZ
	goto s
a8:
	bL = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bL, float64(-9.223372036854775e+18)) != 0 {
		J = P
		goto c
	}
	if base.F64_gt(bL, float64(9.223372036854775e+18)) == 0 {
		bH = base.I64_trunc_sat_f64_s(bL)
		goto s
	}
	z = 2147483647
	goto b
a9:
	z = 2147483647
	goto b
ba:
	e1 = *(*int64)(unsafe.Add(a, uint32(d)))
	bI = e1
	goto t
bb:
	bM = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bM, float64(-9.223372036854775e+18)) != 0 {
		goto bh
	}
	if base.F64_gt(bM, float64(9.223372036854775e+18)) != 0 {
		Q = Y
		goto m
	}
	bI = base.I64_trunc_sat_f64_s(bM)
	goto t
bh:
	z = -1
	goto b
bc:
	z = -1
	goto b
bd:
	e3 = *(*int64)(unsafe.Add(a, uint32(d)))
	z = base.I32_wrap_i64(e3)
	goto b
be:
	bN = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bN, float64(-9.223372036854775e+18)) != 0 {
		goto bi
	}
	if base.F64_gt(bN, float64(9.223372036854775e+18)) != 0 {
		goto bj
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
	goto b
bi:
	z = 0
	goto b
bj:
	z = -1
	goto b
J:
	if as != 0 {
		aa = a9
		h = as
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	bU = 514
	if Z&bU != bU {
		goto bk
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	if di == 1 {
		dj = *(*int32)(unsafe.Add(a, uint32(D)+8))
		aa = dj
		h = Z
		goto i
	}
bk:
	bV = 0
	if Z&1 != 0 {
		aa = bV
		h = Z
		goto i
	}
	ba = bV
	bb = Z
	goto K
L:
	bc = 1
	m.StepsLeft = b - 1
	dl = Fn2183(m, D, bc)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bc {
		j = g
		k = e
		l = ba
		n = I
		o = D
		p = R
		q = i
		r = bb
		s = bc
		goto a
	}
	bW = dl
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	bX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	at = base.B2i32(bX == 0)
	K = bX
	goto O
P:
	if at != 0 {
		aw = at
		ax = D
		v = R
		goto j
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	av = 514
	dp = base.B2i32(au&av != av)
	if au&av != av {
		bd = dp
		goto v
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	bZ = base.B2i32(bY != 1)
	if bY != 1 {
		bd = bZ
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aw = au
	ax = bZ
	v = dq
	goto j
v:
	be = au & 1
	if be != 0 {
		aw = be
		ax = bd
		v = R
		goto j
	}
	bf = be
	bg = bd
	goto Q
R:
	b0 = 1
	m.StepsLeft = b - 1
	ds = Fn2183(m, K, b0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b0 {
		j = g
		k = e
		l = bf
		n = K
		o = bg
		p = R
		q = i
		r = h
		s = 2
		goto a
	}
	b1 = ds
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	dv = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ay = c + 60
	az = c - -64
	E = dv
	goto U
V:
	m.StepsLeft = b - 1
	dx = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, ay, az)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = g
		k = e
		l = ay
		n = az
		o = E
		p = v
		q = i
		r = h
		s = 3
		goto a
	}
	F = dx
	goto W
X:
	aA = ay
	goto Y
Z:
	b2 = dz
	goto aa
ab:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto bl
	}
bm:
	dD = m.G1
	if dD == 0 {
		goto d
	}
	goto ac
bl:
	b3 = 1
	m.StepsLeft = b - 1
	Fn2323(m, H, 17014558, -1, b3, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == b3 {
		j = g
		k = e
		l = aA
		n = F
		o = E
		p = v
		q = i
		r = h
		s = 4
		goto a
	}
	goto bm
ad:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ab = base.B2i32(dF == 0)
	goto ae
af:
	if ab != 0 {
		bA = g
		bB = e
		bC = ab
		ap = F
		bD = E
		bE = v
		bF = i
		goto q
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b4
	goto ag
ah:
	if F != 0 {
		bh = ab
		aC = F
		goto al
	}
	aB = c + 68
	goto ai
aj:
	m.StepsLeft = b - 1
	dJ = Fn3807(m, g, e, i, aB)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = g
		k = e
		l = aB
		n = F
		o = E
		p = v
		q = i
		r = h
		s = 5
		goto a
	}
	b5 = dJ
	goto ak
am:
	if aC != 0 {
		bi = g
		ae = bh
		G = aC
		A = E
		B = v
		C = i
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+88))
	ac = c + 40
	aD = c + 36
	ad = dM
	goto an
ao:
	m.StepsLeft = b - 1
	dO = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, ac, aD)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = g
		k = e
		l = ac
		n = aD
		o = ad
		p = v
		q = i
		r = h
		s = 6
		goto a
	}
	aE = dO
	goto ap
aq:
	if aE != 0 {
		bi = g
		ae = ac
		G = aE
		A = ad
		B = v
		C = i
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+92))
	aF = dV
	aG = dR
	aH = dS
	aI = dT
	aJ = dU
	aK = c + 44
	goto ar
as:
	m.StepsLeft = b - 1
	dX = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, aG, aH, aI, aJ, aK, 1480)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		j = aF
		k = e
		l = aG
		n = aH
		o = aI
		p = aJ
		q = aK
		r = h
		s = 7
		goto a
	}
	b6 = dX
	goto at
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	af = base.B2i32(d0 == 0)
	goto av
aw:
	if af != 0 {
		ah = af
		ai = ae
		L = G
		goto k
	}
	if G != 0 {
		ah = af
		ai = ae
		L = G
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d2 = base.B2i32(t == 0)
	if t == 0 {
		ah = d2
		ai = t
		L = G
		goto k
	}
	if t&3 == 0 {
		S = t
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if d3 == 0 {
		goto bn
	}
	aL = t + 1
	if aL&3 == 0 {
		S = aL
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if d4 == 0 {
		ag = aL
		goto f
	}
	aM = t + 2
	if aM&3 == 0 {
		S = aM
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if d5 == 0 {
		ag = aM
		goto f
	}
	b7 = 3
	aN = t + b7
	if aN&b7 == 0 {
		S = aN
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if d6 == 0 {
		ag = aN
		goto f
	}
	bj = t + 4
	if bj&3 != 0 {
		ag = bj
		goto f
	}
	S = bj
e:
	b8 = S - 5
	b9 = S - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 4
	cb = b8 + ca
	bk = b9 + ca
	cc = *(*int32)(unsafe.Add(a, uint32(bk)))
	cd = -2139062144
	if (16843008-cc|cc)&cd == cd {
		b8 = cb
		b9 = bk
		goto bo
	}
	ce = cb
	bl = bk
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 1
	cg = ce + cf
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if d7 != 0 {
		ce = cg
		bl = bl + cf
		goto bp
	}
	ag = cg
f:
	ch = ag - t
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d8
	aO = c + 16
	bm = t
	goto ax
bn:
	ch = 0
	goto bq
ay:
	m.StepsLeft = b - 1
	ea = Fn2195(m, 16811347, aO)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = aO
		k = e
		l = bm
		n = G
		o = A
		p = B
		q = C
		r = h
		s = 8
		goto a
	}
	aP = ea
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP
	if aP != 0 {
		goto br
	}
	ci = 7
bs:
	cj = ci
	goto aB
br:
	ci = 0
	goto bs
aC:
	if L != 0 {
		aU = ah
		aV = e
		aW = ai
		ao = L
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ee = base.B2i32(aQ == 0)
	if aQ == 0 {
		aU = ee
		aV = e
		aW = aQ
		ao = L
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	x = aQ + bn
	ef = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ck = ef - bn
	if ck < 0 {
		goto bt
	}
	br = ck
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	ak = cw
	al = bn
	am = br
	bs = x
	goto aD
bt:
	if x&3 == 0 {
		T = x
		goto g
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if eg == 0 {
		goto bv
	}
	aR = x + 1
	if aR&3 == 0 {
		T = aR
		goto g
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eh == 0 {
		aj = aR
		goto h
	}
	aS = x + 2
	if aS&3 == 0 {
		T = aS
		goto g
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ei == 0 {
		aj = aS
		goto h
	}
	cl = 3
	aT = x + cl
	if aT&cl == 0 {
		T = aT
		goto g
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if ej == 0 {
		aj = aT
		goto h
	}
	bo = x + 4
	if bo&3 != 0 {
		aj = bo
		goto h
	}
	T = bo
g:
	cm = T - 5
	cn = T - 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 4
	cp = cm + co
	bp = cn + co
	cq = *(*int32)(unsafe.Add(a, uint32(bp)))
	cr = -2139062144
	if (16843008-cq|cq)&cr == cr {
		cm = cp
		cn = bp
		goto bw
	}
	cs = cp
	bq = bp
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	cu = cs + ct
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if ek != 0 {
		cs = cu
		bq = bq + ct
		goto bx
	}
	aj = cu
h:
	cv = aj - x
by:
	br = cv
	goto bu
bv:
	cv = 0
	goto by
aE:
	m.StepsLeft = b - 1
	em = Fn2195(m, 16811347, c)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		j = ak
		k = al
		l = am
		n = bs
		o = A
		p = B
		q = C
		r = h
		s = 9
		goto a
	}
	an = em
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an
	if an != 0 {
		bt = ak
		bu = al
		bv = am
		aX = an
		goto aJ
	}
	aY = ak
	U = al
	bw = am
	V = 7
	goto p
aH:
	if ao != 0 {
		aY = aU
		U = aV
		bw = aW
		V = ao
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cx = eq
	goto aI
aK:
	cy = -1
	cz = 1
	m.StepsLeft = b - 1
	Fn2323(m, H, aX, cy, cz, cy)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == cz {
		j = bt
		k = bu
		l = bv
		n = aX
		o = A
		p = B
		q = C
		r = h
		s = 10
		goto a
	}
	goto aL
aM:
	cA = aX
	goto aN
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bx == 0 {
		bA = aY
		bB = U
		bC = bx
		ap = V
		bD = A
		bE = B
		bF = C
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, _consts[22]))
	aZ = base.B2i32(ev == 0)
	W = bx
	goto aP
aQ:
	if aZ != 0 {
		cD = aZ
		bz = U
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, _consts[23]))
	a0 = ex
	goto aR
aS:
	m.StepsLeft = b - 1
	ez = m.T0[a0].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		j = a0
		k = U
		l = W
		n = V
		o = A
		p = B
		q = C
		r = h
		s = 11
		goto a
	}
	by = ez
	goto aT
aU:
	eC = 20090600
	eD = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = eD - by
	eE = 20090636
	eF = *(*int32)(unsafe.Add(a, _consts[25]))
	cB = eF - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = cB
	cC = cB
	goto aV
aX:
	eH = *(*int32)(unsafe.Add(a, _consts[26]))
	a1 = eH
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		j = a1
		k = bz
		l = W
		n = V
		o = A
		p = B
		q = C
		r = h
		s = 12
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3809(m, H, ap)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = bA
		k = bB
		l = bC
		n = ap
		o = bD
		p = bE
		q = bF
		r = h
		s = 13
		goto a
	}
	goto d
a2:
	m.G0 = c + 112
	goto a3
}
func Fn3721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, el, em, en, eo, ep, k, eq, er, es, et, eu, ev, ew, ex, ey int32
	var e, b, f, b4, b5, b6, Q, R, b7, ez, eA, eB, eC, eD, eE, eF int32
	var y, eG, eH, b8, eI, eJ, ao, S, V, n, eK, eL, eM, aZ, a0, eN int32
	var b9, eO, eP, eQ, a1, ca, cb, cc, a2, cd, ce, ap, eR, a3, cf, aq int32
	var cg, a4, ar, as, eS, ch, eT, eU, eV, a5, a6, ci, cj, W, h, z int32
	var D, eW, eX, eY, eZ, o, p, a7, ck, cl, cm, a8, cn, X, co, at int32
	var cp, a9, cq, cr, ba, au, cs, ct, cu, cv, cw, cx, e0, cy, q, e1 int32
	var av, e2, r, e3, e4, e5, cz, cA, cB, bb, cC, e6, cD, bc, e7, e8 int32
	var e9, aw, cE, bd, cF, cG, cH, fa, fb, be, bf, bg, cI, cJ, fc, Y int32
	var fd, Z, fe, cK, ff, cL, bh, fg, g, cM, bi, cN, cO, cP, cQ, s int32
	var bj, cR, cS, cT, bk, cU, aa, cV, ax, cW, bl, cX, cY, bm, ay, cZ int32
	var c0, c1, c2, c3, fh, c4, fi, az, aA, c5, c6, i, bn, bo, fj, c7 int32
	var aB, c8, c9, t, bp, da, db, dc, bq, dd, ab, de, aC, df, br, dg int32
	var dh, bs, aD, di, dj, dk, dl, dm, dn, fk, do, u, fl, ac, aE, aF int32
	var dp, bt, dq, dr, ds, bu, bv, aG, bw, bx, fm, fn, fo, dt, du, by int32
	var bz, bA, fp, aH, fq, d, ad, ae, E, fr, fs, dv, dw, ft, fu, fv int32
	var af, A, dx, bB, dy, fw, fx, dz, fy, dA, fz, fA, dB, ag, dC, dD int32
	var bC, dE, dF, bD, fB, bE, dG, bF, aI, B, F, ah, fC, fD, dH, fE int32
	var fF, ai, aj, fG, dI, fH, fI, fJ, bG, fK, dJ, bH, fL, fM, fN, aJ int32
	var fO, fP, dK, bI, bJ, fQ, fR, aK, bK, aL, ak, aM, fS, dL, aN, al int32
	var fT, fU, aO, fV, fW, aP, fX, fY, fZ, bL, f0, f1, dM, f2, f3, dN int32
	var dO, dP, dQ, bM, f4, f5, aQ, f6, f7, dR, dS, f8, aR, bN, bO, f9 int32
	var bP, bQ, j, ga, v, bR, dT, dU, dV, bS, dW, am, dX, aS, dY, bT int32
	var dZ, d0, bU, aT, d1, d2, d3, d4, d5, d6, gb, d7, w, bV, bW, gc int32
	var gd, aU, ge, x, gf, gg, gh, d8, d9, ea, bX, eb, gi, ec, bY, gj int32
	var gk, gl, aV, ed, bZ, ee, ef, eg, gm, gn, b0, b1, b2, eh, ei, gp int32
	var an, gq, G, H, I, J, K, L, N, O, gr, gs, gt, gu, gv, gw int32
	var l, gx, gy, gz int32
	var gA, T, gB, gC, ej, b3, aW, aX, U, ek, aY, P int64
	_, _, _ = fx, f1, f2
	C = 0
	el = m.G1
	if el == 2 {
		goto t
	}
	e = l0
	b = l1
	f = l2
	b4 = C
	b5 = C
	b6 = C
	Q = C
	R = C
	b7 = C
	T = 0
u:
	ez = m.G1
	if ez == 2 {
		goto v
	}
	y = C
w:
	eG = m.G1
	if eG == 0 {
		goto x
	}
	ao = b4
	S = b5
	V = b6
	n = b7
y:
	eK = m.G1
	if eK == 0 {
		goto z
	}
	a0 = ao
A:
	eN = m.G1
	b9 = 0
	if base.B2i32(eN == b9)|base.B2i32(y == b9) != 0 {
		goto B
	}
C:
	eP = m.G1
	if eP == 0 {
		goto D
	}
	cb = a0
	cc = S
E:
	a2 = cb
	cd = cc
	ce = V
	ap = Q
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = m.G1
	if eR == 0 {
		goto G
	}
	a4 = a2
	ar = cd
	as = ce
H:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(y == 1) != 0 {
		goto I
	}
J:
	eU = m.G1
	if eU == 0 {
		goto K
	}
	ci = a4
	cj = ap
L:
	W = ci
	h = ar
	z = as
	D = cj
g:
	eW = m.G1
	if eW == 0 {
		goto M
	}
	Z = W
N:
	fe = m.G1
	if Z != 0 {
		goto O
	}
	cK = 1
P:
	if cK == 0 {
		aK = Z
		bK = h
		aL = z
		ak = D
		aM = R
		aY = T
		goto m
	}
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	bu = Z
	bv = h
	aG = z
	bw = D
	bx = R
	b3 = T
R:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(y == 2) != 0 {
		goto S
	}
T:
	fo = m.G1
	if fo == 0 {
		bV = e
		bW = f
		goto U
	}
	dt = bu
	du = bv
	by = aG
	bz = bw
	bA = bx
	aW = b3
V:
	fp = m.G1
	if fp == 0 {
		goto W
	}
	bF = dt
	aI = du
	B = by
	F = bz
	ah = bA
X:
	fC = m.G1
	if fC == 0 {
		goto Y
	}
	ai = bF
	aj = aI
	U = aW
Z:
	fG = m.G1
	if ai != 0 {
		goto aa
	}
	dI = 1
ab:
	if dI != 0 {
		goto ac
	}
	bH = ai
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(y == 4) != 0 {
		goto ae
	}
	aJ = aj
af:
	fO = m.G1
	if fO != 0 {
		goto ag
	}
	if aJ == 0 {
		aR = e
		bN = f
		bO = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(U)
	fP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dK = fP
ah:
	bI = aJ
	ek = U
	bJ = dK
ai:
	fQ = m.G1
	if fQ == 0 {
		goto aj
	}
	aK = bJ
	bK = bI
	aL = B
	ak = F
	aM = ah
	aY = ek
m:
	fS = m.G1
	if fS == 0 {
		goto ak
	}
	aN = e
	al = bK
al:
	fT = m.G1
	if fT == 0 {
		goto am
	}
	aO = aN
an:
	fV = m.G1
	if fV == 0 {
		goto ao
	}
	aP = aO
ap:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(y == 5) != 0 {
		goto aq
	}
	bL = aP
ar:
	f0 = m.G1
	if f0 == 0 {
		goto as
	}
	dO = bL
	dP = f
at:
	dQ = dO
	bM = dP
au:
	f4 = m.G1
	if f4 == 0 {
		goto av
	}
	aQ = dQ
aw:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(y == 6) != 0 {
		goto ax
	}
ay:
	dR = aQ
	dS = bM
az:
	f8 = m.G1
	if f8 == 0 {
		goto aA
	}
	aR = dR
	bN = dS
	bO = ak
n:
	f9 = m.G1
	if f9 == 0 {
		goto aB
	}
aC:
	bP = aR
	bQ = bN
	j = bO
o:
	ga = m.G1
	if ga == 0 {
		goto aD
	}
aE:
	bV = bP
	bW = bQ
U:
	gc = m.G1
	if gc == 0 {
		goto aF
	}
e:
	gq = m.G1
	if gq == 0 {
		goto aG
	}
aH:
	m.StepsLeft = c
	return
t:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 44
	ep = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	er = *(*int32)(unsafe.Add(a, uint32(k)+8))
	es = *(*int32)(unsafe.Add(a, uint32(k)+12))
	et = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ex = *(*int32)(unsafe.Add(a, uint32(k)+32))
	gA = *(*int64)(unsafe.Add(a, uint32(k)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = eq
	b = ey
	f = er
	b4 = es
	b5 = et
	b6 = eu
	Q = ev
	R = ew
	b7 = ex
	T = gA
	goto u
f:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = O
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = P
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 44
	m.StepsLeft = c
	return
v:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	y = eF
	goto w
x:
	eH = m.G0
	b8 = eH - 16
	m.G0 = b8
	eI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = base.B2i32(eJ == 0)
	S = eI
	V = 1
	n = b8
	goto y
z:
	if ao != 0 {
		W = ao
		h = S
		z = V
		D = Q
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	aZ = base.B2i32(eM <= S)
	if aZ != 0 {
		a0 = aZ
		goto A
	}
	W = aZ
	h = S
	z = 0
	D = Q
	goto g
B:
	m.StepsLeft = c - 1
	Fn3700(m, e, b)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		G = e
		H = f
		I = a0
		J = S
		K = V
		L = Q
		N = R
		P = T
		O = 0
		goto f
	}
	goto C
D:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eQ != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if ca != 0 {
		cb = a1
		cc = ca
		goto E
	}
	W = a1
	h = 4
	z = V
	D = Q
	goto g
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	cf = base.B2i32(a3 < 5)
	aq = 4
	cg = base.B2i32(aq < a3)
	if aq < a3 {
		W = cg
		h = aq
		z = cf
		D = ap
		goto g
	}
	a4 = cg
	ar = aq
	as = cf
	goto H
I:
	m.StepsLeft = c - 1
	Fn3700(m, e, b)
	a = m.M
	c = m.StepsLeft
	ch = 1
	eT = m.G1
	if eT == ch {
		G = e
		H = f
		I = a4
		J = ar
		K = as
		L = ap
		N = R
		P = T
		O = ch
		goto f
	}
	goto J
K:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eV != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a5 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 != 0 {
		a2 = a5
		cd = ar
		ce = as
		ap = a6
		goto F
	}
	ci = a5
	cj = a6
	goto L
M:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if !(h < eX) {
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		Z = fd & 1
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	o = h + eZ
	p = n + 8
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= a7 {
		goto aI
	}
	ck = 255
	cl = a7 & ck
	cm = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	a8 = cm & ck
	if 0 <= cm {
		goto aJ
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	X = (cn&127 | cl<<14) & 2080895
	if 0 <= cn {
		goto aK
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	at = (a8<<14 | co&127) & 2080895
	if 0 <= co {
		goto aL
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	a9 = cp | X<<14
	cq = base.I32_extend8_s(cp)
	if 0 <= cq {
		goto aM
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	ba = cr&255 | at<<14
	au = at | X<<7
	if 0 <= cr {
		goto aN
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	ct = cs&255 | a9<<14
	if 0 <= cs {
		goto aO
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cw = cv&255 | ba<<14
	cx = ct & 2080895
	if 0 <= cv {
		goto aP
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	cy = 15
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cw<<8&532709120|(e0|cx<<(uint(cy)%32))) | base.I64_extend_i32_u(int32(uint32(cq)>>3)&cy|au<<4)<<32
	q = 9
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(q + h)
	gB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	gC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gB + gC
	e1 = m.G0
	av = e1 - 16
	m.G0 = av
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if e2 == 0 {
		goto aQ
	}
aR:
	m.G0 = av + 16
	goto e
aI:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(a7) & 255
	q = 1
	goto a
aJ:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cl<<7&16256 | a8)
	q = 2
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(X | a8<<7&16256)
	q = 3
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(at | X<<7)
	q = 4
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(a9|at<<7) | base.I64_extend_i32_u(int32(uint32(X)>>18))<<32
	q = 5
	goto a
aN:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ba|a9<<7&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>18))<<32
	q = 6
	goto a
aO:
	cu = 7
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ct&-266354561|ba<<(uint(cu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>11))<<32
	q = cu
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cw&-266354561|cx<<7) | base.I64_extend_i32_u(int32(uint32(au)>>4))<<32
	q = 8
	goto a
aQ:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+68))
	if e4 == 1 {
		goto aS
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	aw = e9 + r
	cE = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bd = cE & 255
	if 0 <= cE {
		goto aT
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	cG = cF & 255
	if 0 <= cF {
		goto aU
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	if 0 <= cH {
		goto aV
	}
	m.StepsLeft = c - 1
	fa = Fn3701(m, aw, av+8)
	a = m.M
	c = m.StepsLeft
	fb = *(*int32)(unsafe.Add(a, uint32(av)+8))
	be = fa
	bf = fb & 2147483647
p:
	bg = bf
	cI = be + r
aW:
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(bg) >> (uint(cJ) % 32))
	fc = bg & cJ
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(fc)
	Y = cI
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(Y)
	goto aR
aS:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if cz < cB {
		goto aX
	}
	bb = cB
aY:
	if bb <= r {
		goto aZ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cA)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+r))))
	if e6 != 0 {
		goto a0
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(cD)
	bc = r + cD
	if bb <= bc {
		goto q
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+cC))))
	if e7 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	Y = r + 2
	goto h
aX:
	bb = cz
	goto aY
aZ:
	Y = r
	goto h
a0:
	Y = r
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Y = bc
	goto h
aT:
	bg = bd
	cI = r + 1
	goto aW
aU:
	be = 2
	bf = bd<<7&16256 | cG
	goto p
aV:
	be = 3
	bf = cG<<7&16256 | bd<<14&2080768 | cH
	goto p
O:
	cK = fe
	goto P
Q:
	if z != 0 {
		dt = Z
		du = h
		by = z
		bz = D
		bA = R
		aW = T
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cL)))
	fg = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	g = bh + fg
	cM = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bi = cM & 255
	if 0 <= cM {
		az = bi
		aA = g
		goto k
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	cO = cN & 255
	if 0 <= cN {
		goto a1
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= cP {
		goto a2
	}
	s = n + 8
	bj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= bj {
		goto a3
	}
	cR = 255
	cS = bj & cR
	cT = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	bk = cT & cR
	if 0 <= cT {
		goto a4
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	aa = (cU&127 | cS<<14) & 2080895
	if 0 <= cU {
		goto a5
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	ax = (bk<<14 | cV&127) & 2080895
	if 0 <= cV {
		goto a6
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bl = cW | aa<<14
	cX = base.I32_extend8_s(cW)
	if 0 <= cX {
		goto a7
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bm = cY&255 | ax<<14
	ay = ax | aa<<7
	if 0 <= cY {
		goto a8
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	c0 = cZ&255 | bl<<14
	if 0 <= cZ {
		goto a9
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	c2 = c1&255 | bm<<14
	c3 = c0 & 2080895
	if 0 <= c1 {
		goto ba
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	c4 = 15
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c2<<8&532709120|(fh|c3<<(uint(c4)%32))) | base.I64_extend_i32_u(int32(uint32(cX)>>3)&c4|ay<<4)<<32
b:
	fi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = fi & 2147483647
	aA = g
k:
	c5 = 0
	c6 = base.B2i32(az == h)
	if c6 == c5 {
		goto bb
	}
	dp = c6
	bt = h
	dq = c5
	dr = aA
	ds = bh
bc:
	ej = base.I64_extend_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	bu = dp
	bv = bt
	aG = dq
	bw = dr
	bx = ds
	b3 = ej
	goto R
a1:
	az = cO | bi<<7&16256
	aA = g
	goto k
a2:
	cQ = cO << 7 & 16256
	az = cP | (cQ | bi<<14&2080768)
	aA = cQ
	goto k
a3:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bj) & 255
	goto b
a4:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(cS<<7&16256 | bk)
	goto b
a5:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aa | bk<<7&16256)
	goto b
a6:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(ax | aa<<7)
	goto b
a7:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bl|ax<<7) | base.I64_extend_i32_u(int32(uint32(aa)>>18))<<32
	goto b
a8:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bm|bl<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
	goto b
a9:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c0&-266354561|bm<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>11))<<32
	goto b
ba:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c2&-266354561|c3<<7) | base.I64_extend_i32_u(int32(uint32(ay)>>4))<<32
	goto b
bb:
	i = h + bh
	bn = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bo = bn & 255
	fj = base.B2i32(0 <= bn)
	if 0 <= bn {
		ac = 1
		aE = bo
		aF = fj
		goto l
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	aB = c7 & 255
	if 0 <= c7 {
		goto bd
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= c8 {
		goto be
	}
	t = n + 8
	bp = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= bp {
		goto bf
	}
	da = 255
	db = bp & da
	dc = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bq = dc & da
	if 0 <= dc {
		goto bg
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	ab = (dd&127 | db<<14) & 2080895
	if 0 <= dd {
		goto bh
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	aC = (bq<<14 | de&127) & 2080895
	if 0 <= de {
		goto bi
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	br = df | ab<<14
	dg = base.I32_extend8_s(df)
	if 0 <= dg {
		goto bj
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	bs = dh&255 | aC<<14
	aD = aC | ab<<7
	if 0 <= dh {
		goto bk
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	dj = di&255 | br<<14
	if 0 <= di {
		goto bl
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	dm = dl&255 | bs<<14
	dn = dj & 2080895
	if 0 <= dl {
		goto bm
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	do = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dm<<8&532709120|(fk|dn<<(uint(do)%32))) | base.I64_extend_i32_u(int32(uint32(dg)>>3)&do|aD<<4)<<32
	u = 9
c:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = u
	aE = fl & 2147483647
	aF = aB
l:
	dp = ac
	bt = ac + h
	dq = aE
	dr = aF
	ds = i
	goto bc
bd:
	ac = 2
	aE = aB | bo<<7&16256
	aF = aB
	goto l
be:
	c9 = aB << 7 & 16256
	ac = 3
	aE = c9 | bo<<14&2080768 | c8
	aF = c9
	goto l
bf:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bp) & 255
	u = 1
	goto c
bg:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(db<<7&16256 | bq)
	u = 2
	goto c
bh:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ab | bq<<7&16256)
	u = 3
	goto c
bi:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aC | ab<<7)
	u = 4
	goto c
bj:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(br|aC<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	u = 5
	goto c
bk:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bs|br<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
	u = 6
	goto c
bl:
	dk = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dj&-266354561|bs<<(uint(dk)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>11))<<32
	u = dk
	goto c
bm:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dm&-266354561|dn<<7) | base.I64_extend_i32_u(int32(uint32(aD)>>4))<<32
	u = 8
	goto c
S:
	m.StepsLeft = c - 1
	Fn3723(m, e, b, aG)
	a = m.M
	c = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		G = e
		H = f
		I = bu
		J = bv
		K = aG
		L = bw
		N = bx
		P = b3
		O = 2
		goto f
	}
	goto T
W:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	d = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = d
	if d == 0 {
		aK = aH
		bK = d
		aL = by
		ak = bz
		aM = bA
		aY = aW
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae == 0 {
		goto bn
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fr == 1 {
		goto bo
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	af = E + (ae ^ -1)
	A = fv + af<<1
	if A <= 127 {
		goto bp
	}
	if 16384 <= uint32(A) {
		goto bq
	}
	if af != 0 {
		goto br
	}
bs:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dA = d + fy
	fz = A & 127
	*(*uint8)(unsafe.Add(a, uint32(dA)+1)) = uint8(fz)
	fA = int32(uint32(A)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(fA)
	dB = 2
bt:
	ag = E + dB - 1
i:
	dC = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
bn:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dD
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dE = 40
	dF = d + dE
	bD = dF + ad
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	fB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = fB - ad - dE
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	if ad == dD {
		bP = e
		bQ = f
		j = bD
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = base.B2i32(uint32(dG) < uint32(ad))
	aI = dG
	B = ad
	F = bD
	ah = dF
	goto X
bo:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if fs == 0 {
		ag = E
		goto i
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(E+d))) = uint8(dv)
	dw = E + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ft != dv {
		fu = 0
		*(*uint8)(unsafe.Add(a, uint32(dw+d))) = uint8(fu)
		ag = E + 2
		goto i
	}
	ag = dw
	goto i
bp:
	*(*uint8)(unsafe.Add(a, uint32(ae+d))) = uint8(A)
	ag = E
	goto i
bq:
	if uint32(A) < 268435456 {
		goto bu
	}
	dx = 5
bv:
	if uint32(A) < 2097152 {
		goto bw
	}
	bB = dx
bx:
	if af != 0 {
		goto by
	}
bz:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	fx = Fn3668(m, d+fw, base.I64_extend_i32_u(A))
	a = m.M
	c = m.StepsLeft
	dB = bB
	goto bt
bu:
	dx = 4
	goto bv
bw:
	bB = 3
	goto bx
by:
	dy = ae + d
	base.MemoryCopy(m, dy+bB, dy+1, af)
	goto bz
br:
	dz = ae + d
	base.MemoryCopy(m, dz+2, dz+1, af)
	goto bs
Y:
	if bF == 0 {
		goto bA
	}
	if aI != 0 {
		goto bB
	}
	dH = 64
bC:
	aX = base.I64_extend_i32_s(dH)
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aX) < uint64(base.I64_extend_i32_u(B)) {
		aX = aX << 1
		goto bD
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fF = *(*int32)(unsafe.Add(a, _consts[18]))
	ai = fF
	aj = fE
	U = aX
	goto Z
bA:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bI = fD
	ek = aW
	bJ = 0
	goto ai
bB:
	dH = aI
	goto bC
aa:
	dI = fG
	goto ab
ac:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(y == 3) != 0 {
		goto bE
	}
	bG = ai
bF:
	fK = m.G1
	if bG != 0 {
		goto bG
	}
	dJ = 1
bH:
	if dJ == 0 {
		aR = e
		bN = f
		bO = F
		goto n
	}
	bH = bG
	goto ad
bE:
	m.StepsLeft = c - 1
	fI = Fn2170(m)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		G = e
		H = f
		I = ai
		J = aj
		K = B
		L = F
		N = ah
		P = U
		O = 3
		goto f
	}
	bG = fI
	goto bF
bG:
	dJ = fK
	goto bH
ae:
	m.StepsLeft = c - 1
	fM = Fn2177(m, aj, U)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		G = e
		H = f
		I = bH
		J = aj
		K = B
		L = F
		N = ah
		P = U
		O = 4
		goto f
	}
	aJ = fM
	goto af
ag:
	dK = bH
	goto ah
aj:
	if B != 0 {
		goto bI
	}
bJ:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B + fR
	bP = e
	bQ = f
	j = F
	goto o
bI:
	base.MemoryCopy(m, bJ+bI, ah, B)
	goto bJ
ak:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = base.B2i32(dL == 0)
	al = dL
	goto al
am:
	if aN != 0 {
		dR = aN
		dS = f
		goto az
	}
	fU = *(*int32)(unsafe.Add(a, _consts[22]))
	aO = base.B2i32(fU == 0)
	goto an
ao:
	if aO != 0 {
		dQ = aO
		bM = f
		goto au
	}
	fW = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = fW
	goto ap
aq:
	m.StepsLeft = c - 1
	fY = m.T0[aP].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	c = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		G = aP
		H = f
		I = aK
		J = al
		K = aL
		L = ak
		N = aM
		P = aY
		O = 5
		goto f
	}
	bL = fY
	goto ar
as:
	f1 = 20090600
	dM = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dM - bL
	f2 = 20090636
	f3 = *(*int32)(unsafe.Add(a, _consts[25]))
	dN = f3 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = dN
	dO = dN
	dP = dM
	goto at
av:
	f5 = *(*int32)(unsafe.Add(a, _consts[26]))
	aQ = f5
	goto aw
ax:
	m.StepsLeft = c - 1
	m.T0[aQ].(func(*base.Module, int32))(m, al)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		G = aQ
		H = bM
		I = aK
		J = al
		K = aL
		L = ak
		N = aM
		P = aY
		O = 6
		goto f
	}
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(aR)+44)) = 7
	goto aC
aD:
	v = b + 88
	bR = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= bR {
		goto bK
	}
	dT = 255
	dU = bR & dT
	dV = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bS = dV & dT
	if 0 <= dV {
		goto bL
	}
	dW = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	am = (dW&127 | dU<<14) & 2080895
	if 0 <= dW {
		goto bM
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	aS = (bS<<14 | dX&127) & 2080895
	if 0 <= dX {
		goto bN
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bT = dY | am<<14
	dZ = base.I32_extend8_s(dY)
	if 0 <= dZ {
		goto bO
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	bU = d0&255 | aS<<14
	aT = aS | am<<7
	if 0 <= d0 {
		goto bP
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	d2 = d1&255 | bT<<14
	if 0 <= d1 {
		goto bQ
	}
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	d5 = d4&255 | bU<<14
	d6 = d2 & 2080895
	if 0 <= d4 {
		goto bR
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	d7 = 15
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d5<<8&532709120|(gb|d6<<(uint(d7)%32))) | base.I64_extend_i32_u(int32(uint32(dZ)>>3)&d7|aT<<4)<<32
	w = 9
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(w)
	goto aE
bK:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bR) & 255
	w = 1
	goto d
bL:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(dU<<7&16256 | bS)
	w = 2
	goto d
bM:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(am | bS<<7&16256)
	w = 3
	goto d
bN:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(aS | am<<7)
	w = 4
	goto d
bO:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bT|aS<<7) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	w = 5
	goto d
bP:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bU|bT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>18))<<32
	w = 6
	goto d
bQ:
	d3 = 7
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d2&-266354561|bU<<(uint(d3)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>11))<<32
	w = d3
	goto d
bR:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d5&-266354561|d6<<7) | base.I64_extend_i32_u(int32(uint32(aT)>>4))<<32
	w = 8
	goto d
aF:
	if bW != 0 {
		goto bS
	}
bT:
	gd = m.G0
	aU = gd - 16
	m.G0 = aU
	ge = *(*int32)(unsafe.Add(a, uint32(bV)+44))
	if ge == 0 {
		goto bU
	}
bV:
	m.G0 = aU + 16
	goto e
bS:
	*(*int32)(unsafe.Add(a, uint32(bW))) = 1
	goto bT
bU:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(bV)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+68))
	if gg == 1 {
		goto bW
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	aV = gl + x
	ed = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bZ = ed & 255
	if 0 <= ed {
		goto bX
	}
	ee = int32(*(*int8)(unsafe.Add(a, uint32(aV)+1)))
	ef = ee & 255
	if 0 <= ee {
		goto bY
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aV)+2)))
	if 0 <= eg {
		goto bZ
	}
	m.StepsLeft = c - 1
	gm = Fn3701(m, aV, aU+8)
	a = m.M
	c = m.StepsLeft
	gn = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	b0 = gm
	b1 = gn & 2147483647
r:
	b2 = b1
	eh = b0 + x
b0:
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(b2) >> (uint(ei) % 32))
	gp = b2 & ei
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gp)
	an = eh
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(an)
	goto bV
bW:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if d8 < ea {
		goto b1
	}
	bX = ea
b2:
	if bX <= x {
		goto b3
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d9)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(eb+x))))
	if gi != 0 {
		goto b4
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ec)
	bY = x + ec
	if bX <= bY {
		goto s
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bY+eb))))
	if gj != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	an = x + 2
	goto j
b1:
	bX = d8
	goto b2
b3:
	an = x
	goto j
b4:
	an = x
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	an = bY
	goto j
bX:
	b2 = bZ
	eh = x + 1
	goto b0
bY:
	b0 = 2
	b1 = bZ<<7&16256 | ef
	goto r
bZ:
	b0 = 3
	b1 = ef<<7&16256 | bZ<<14&2080768 | eg
	goto r
aG:
	m.G0 = n + 16
	goto aH
}
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bG, bH, bI, bJ, bK, r, bL, bM, bN, bO, bP, bQ, n, c, C int32
	var aJ, l, o, bR, bS, bT, bU, bV, bW, bX, d, bY, bZ, J, b0, b1 int32
	var K, b2, aK, al, b3, aL, b4, b5, b6, am, aM, aN, an, ao, b7, aO int32
	var b8, ap, aq, b9, aP, s, t, L, ca, cb, N, cc, cd, O, ce, cf int32
	var cg, ar, ch, ci, aQ, cj, ck, aR, aS, aT, aU, as, cl, cm, P, cn int32
	var co, aV, D, cp, aW, aX, u, v, Q, cq, cr, R, cs, ct, S, cu int32
	var cv, cw, at, cx, cy, aY, cz, cA, aZ, a0, a1, a2, au, cB, cC, T int32
	var cD, cE, a3, E, cF, a4, a5, w, x, U, cG, cH, V, cI, cJ, W int32
	var cK, cL, cM, av, cN, cO, a6, cP, cQ, a7, a8, a9, ba, aw, cR, cS int32
	var X, cT, cU, bb, F, cV, bc, bd, y, p, Y, cW, cX, Z, cY, cZ int32
	var aa, c0, c1, c2, ax, c3, c4, be, c5, c6, bf, bg, bh, bi, ay, c7 int32
	var c8, ab, c9, da, az, aA, db, bj, dc, ac, dd, bk, bl, z, bm, G int32
	var bn, bo, de, df, bp, bq, A, ad, q, dg, dh, ae, di, dj, af, dk int32
	var dl, dm, aB, dn, do, dp, dq, dr, br, bs, bt, ds, dt, ag, du, dv int32
	var aC, dw, bu, ah, bv, bw, bx, by, bz, bA, ai, aD, aE, aF, dx, bB int32
	var H, aG, dy, dz, aj, dA, dB, ak, dC, dD, dE, aH, dF, dG, dH, dI int32
	var dJ, bC, bD, bE, bF, dK, dL, aI, dM, dN, e, f, g, h, i, j int32
	var k, dO, dP, dQ, dR, dS, dT, B, dU, dV, dW int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ci, cj, cy, cz, cO, cP, c4, c5, do, dq, dG, dI
	I = 0
	bG = m.G1
	if bG == 2 {
		goto d
	}
	n = l0
	c = l1
	C = l2
	aJ = I
	l = I
	o = I
e:
	bR = m.G1
	if bR == 2 {
		goto f
	}
	d = I
g:
	bY = m.G1
	if bY == 0 {
		goto h
	}
	J = aJ
i:
	b0 = m.G1
	if b0 == 0 {
		goto j
	}
	K = J
k:
	b2 = m.G1
	if K != 0 {
		goto l
	}
	aK = 1
m:
	al = 0
	b3 = m.G1
	if base.B2i32(b3 == al)|base.B2i32(d == al) != 0 {
		goto n
	}
	aL = al
o:
	if aL != 0 {
		goto p
	}
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	an = C
	ao = K
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	ap = an
	aq = ao
c:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	s = n
	t = ap
	L = aq
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	N = L
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	O = N
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	ar = O
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	aS = ar
	aT = o
E:
	aU = aS
	as = aT
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	P = aU
H:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	aV = P
	D = as
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	u = s
	v = t
	Q = aV
M:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	R = Q
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	S = R
Q:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
	at = S
S:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	a0 = at
	a1 = D
U:
	a2 = a0
	au = a1
V:
	cB = m.G1
	if cB == 0 {
		goto W
	}
	T = a2
X:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	a3 = T
	E = au
aa:
	cF = m.G1
	if cF == 0 {
		goto ab
	}
	w = u
	x = v
	U = a3
ac:
	cG = m.G1
	if cG == 0 {
		goto ad
	}
	V = U
ae:
	cI = m.G1
	if cI == 0 {
		goto af
	}
	W = V
ag:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
	av = W
ai:
	cN = m.G1
	if cN == 0 {
		goto aj
	}
	a8 = av
	a9 = E
ak:
	ba = a8
	aw = a9
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	X = ba
an:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
ap:
	bb = X
	F = aw
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	y = w
	p = x
	Y = bb
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	Z = Y
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	aa = Z
aw:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 8) != 0 {
		goto ax
	}
	ax = aa
ay:
	c3 = m.G1
	if c3 == 0 {
		goto az
	}
	bg = ax
	bh = F
aA:
	bi = bg
	ay = bh
aB:
	c7 = m.G1
	if c7 == 0 {
		goto aC
	}
	ab = bi
aD:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
aF:
	az = ab
	aA = ay
aG:
	db = m.G1
	if db == 0 {
		goto aH
	}
	ac = y
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
	bk = ac
	bl = az
aK:
	z = bk
	bm = p
	G = bl
	bn = l
	bo = aA
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto aM
	}
	A = bm
	ad = bn
	q = bo
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	ae = ad
aP:
	di = m.G1
	if di == 0 {
		goto aQ
	}
	af = ae
aR:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 10) != 0 {
		goto aS
	}
	aB = af
aT:
	dn = m.G1
	if dn == 0 {
		goto aU
	}
	bs = aB
aV:
	bt = bs
aW:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
	ag = bt
aY:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 11) != 0 {
		goto aZ
	}
a0:
	aC = ag
a1:
	dw = m.G1
	if dw == 0 {
		goto a2
	}
	bx = z
	by = A
	bz = G
a3:
	bA = bx
	ai = by
	aD = bz
	aE = aC
	aF = q
a4:
	dx = m.G1
	if dx == 0 {
		goto a5
	}
	H = bA
	aG = c
a6:
	dy = m.G1
	if dy == 0 {
		goto a7
	}
	aj = aG
a8:
	dA = m.G1
	if dA == 0 {
		goto a9
	}
	ak = aj
ba:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 12) != 0 {
		goto bb
	}
	aH = ai
bc:
	dF = m.G1
	if dF == 0 {
		goto bd
	}
	bD = ak
be:
	bE = bD
	bF = aH
bf:
	dK = m.G1
	if dK == 0 {
		goto bg
	}
	aI = bE
bh:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 13) != 0 {
		goto bi
	}
b:
	m.StepsLeft = b
	return
d:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = bL
	c = bQ
	C = bM
	aJ = bN
	l = bO
	o = bP
	goto e
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = k
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	m.StepsLeft = b
	return
f:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	d = bX
	goto g
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	J = bZ
	goto i
j:
	if J != 0 {
		ap = C
		aq = J
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = base.B2i32(b1 < 5)
	goto k
l:
	aK = b2
	goto m
n:
	aL = aK
	goto o
p:
	m.StepsLeft = b - 1
	Fn3741(m, n, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		e = n
		f = c
		g = C
		h = K
		i = l
		j = o
		k = 0
		goto a
	}
	goto q
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = base.B2i32(aM < 2)
	if aM < 2 {
		ap = aN
		aq = am
		goto c
	}
	an = aN
	ao = am
	goto s
t:
	m.StepsLeft = b - 1
	Fn3752(m, n, c)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b8 = m.G1
	if b8 == aO {
		e = n
		f = c
		g = an
		h = ao
		i = l
		j = o
		k = aO
		goto a
	}
	goto u
v:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = c + 36
	t = aP
	L = base.B2i32(aP == 0)
	goto w
x:
	if L != 0 {
		aV = L
		D = o
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, _consts[22]))
	N = base.B2i32(cb == 0)
	goto y
z:
	if N != 0 {
		aU = N
		as = o
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, _consts[23]))
	O = cd
	goto A
B:
	m.StepsLeft = b - 1
	cf = m.T0[O].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		e = s
		f = c
		g = t
		h = O
		i = l
		j = o
		k = 2
		goto a
	}
	ar = cf
	goto C
D:
	ci = 20090600
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = aQ - ar
	cj = 20090636
	ck = *(*int32)(unsafe.Add(a, _consts[25]))
	aR = ck - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aR
	aS = aR
	aT = aQ
	goto E
G:
	cm = *(*int32)(unsafe.Add(a, _consts[26]))
	P = cm
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = s
		f = c
		g = t
		h = P
		i = l
		j = as
		k = 3
		goto a
	}
	goto J
L:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = c + 12
	v = aX
	Q = base.B2i32(aX == aW)
	goto M
N:
	if Q != 0 {
		a3 = Q
		E = D
		goto aa
	}
	cr = *(*int32)(unsafe.Add(a, _consts[22]))
	R = base.B2i32(cr == 0)
	goto O
P:
	if R != 0 {
		a2 = R
		au = D
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	S = ct
	goto Q
R:
	m.StepsLeft = b - 1
	cv = m.T0[S].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		e = u
		f = c
		g = v
		h = S
		i = l
		j = D
		k = 4
		goto a
	}
	at = cv
	goto S
T:
	cy = 20090600
	aY = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = aY - at
	cz = 20090636
	cA = *(*int32)(unsafe.Add(a, _consts[25]))
	aZ = cA - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aZ
	a0 = aZ
	a1 = aY
	goto U
W:
	cC = *(*int32)(unsafe.Add(a, _consts[26]))
	T = cC
	goto X
Y:
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		e = u
		f = c
		g = v
		h = T
		i = l
		j = au
		k = 5
		goto a
	}
	goto Z
ab:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = c + 24
	x = a5
	U = base.B2i32(a5 == a4)
	goto ac
ad:
	if U != 0 {
		bb = U
		F = E
		goto aq
	}
	cH = *(*int32)(unsafe.Add(a, _consts[22]))
	V = base.B2i32(cH == 0)
	goto ae
af:
	if V != 0 {
		ba = V
		aw = E
		goto al
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[23]))
	W = cJ
	goto ag
ah:
	m.StepsLeft = b - 1
	cL = m.T0[W].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		e = w
		f = c
		g = x
		h = W
		i = l
		j = E
		k = 6
		goto a
	}
	av = cL
	goto ai
aj:
	cO = 20090600
	a6 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = a6 - av
	cP = 20090636
	cQ = *(*int32)(unsafe.Add(a, _consts[25]))
	a7 = cQ - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = a7
	a8 = a7
	a9 = a6
	goto ak
am:
	cS = *(*int32)(unsafe.Add(a, _consts[26]))
	X = cS
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		e = w
		f = c
		g = x
		h = X
		i = l
		j = aw
		k = 7
		goto a
	}
	goto ap
ar:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	y = c + 76
	p = bd
	Y = base.B2i32(bd == bc)
	goto as
at:
	if Y != 0 {
		az = Y
		aA = F
		goto aG
	}
	cX = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = base.B2i32(cX == 0)
	goto au
av:
	if Z != 0 {
		bi = Z
		ay = F
		goto aB
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = cZ
	goto aw
ax:
	m.StepsLeft = b - 1
	c1 = m.T0[aa].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		e = y
		f = c
		g = p
		h = aa
		i = l
		j = F
		k = 8
		goto a
	}
	ax = c1
	goto ay
az:
	c4 = 20090600
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = be - ax
	c5 = 20090636
	c6 = *(*int32)(unsafe.Add(a, _consts[25]))
	bf = c6 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bf
	bg = bf
	bh = be
	goto aA
aC:
	c8 = *(*int32)(unsafe.Add(a, _consts[26]))
	ab = c8
	goto aD
aE:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		e = y
		f = c
		g = p
		h = ab
		i = l
		j = ay
		k = 9
		goto a
	}
	goto aF
aH:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ac = base.B2i32(dc <= bj)
	goto aI
aJ:
	if ac != 0 {
		bA = ac
		ai = p
		aD = az
		aE = l
		aF = aA
		goto a4
	}
	bk = 16
	bl = 0
	goto aK
aM:
	df = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bp = df + z
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	A = bp
	ad = base.B2i32(bq == 0)
	q = bq
	goto aN
aO:
	if ad != 0 {
		aC = ad
		goto a1
	}
	dh = *(*int32)(unsafe.Add(a, _consts[22]))
	ae = base.B2i32(dh == 0)
	goto aP
aQ:
	if ae != 0 {
		bt = ae
		goto aW
	}
	dj = *(*int32)(unsafe.Add(a, _consts[23]))
	af = dj
	goto aR
aS:
	m.StepsLeft = b - 1
	dl = m.T0[af].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		e = z
		f = c
		g = A
		h = G
		i = af
		j = q
		k = 10
		goto a
	}
	aB = dl
	goto aT
aU:
	do = 20090600
	dp = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dp - aB
	dq = 20090636
	dr = *(*int32)(unsafe.Add(a, _consts[25]))
	br = dr - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = br
	bs = br
	goto aV
aX:
	dt = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = dt
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		e = z
		f = c
		g = A
		h = G
		i = ag
		j = q
		k = 11
		goto a
	}
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	bu = z + 32
	ah = G + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bw = base.B2i32(ah < bv)
	if ah < bv {
		z = bu
		bm = bw
		G = ah
		bn = aC
		bo = q
		goto aL
	}
	bx = bu
	by = bw
	bz = ah
	goto a3
a5:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	H = bB
	aG = base.B2i32(bB == 0)
	goto a6
a7:
	if aG != 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, _consts[22]))
	aj = base.B2i32(dz == 0)
	goto a8
a9:
	if aj != 0 {
		bE = aj
		bF = ai
		goto bf
	}
	dB = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = dB
	goto ba
bb:
	m.StepsLeft = b - 1
	dD = m.T0[ak].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		e = H
		f = ak
		g = ai
		h = aD
		i = aE
		j = aF
		k = 12
		goto a
	}
	aH = dD
	goto bc
bd:
	dG = 20090600
	dH = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dH - aH
	dI = 20090636
	dJ = *(*int32)(unsafe.Add(a, _consts[25]))
	bC = dJ - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bC
	bD = bC
	goto be
bg:
	dL = *(*int32)(unsafe.Add(a, _consts[26]))
	aI = dL
	goto bh
bi:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		e = H
		f = aI
		g = bF
		h = aD
		i = aE
		j = aF
		k = 13
		goto a
	}
	goto b
	goto b
}
func Fn3863(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cr, cs, ct, cu, cv, ak, cw, cx, cy, al, y, am, cz, cA, cB int32
	var cC, cD, cE, cF, c, cG, cH, cI, a8, an, a9, cJ, cK, ba, cL, cM int32
	var n, cN, cO, z, cP, cQ, cR, cS, cT, cU, bb, cV, cW, A, ao, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, bc, ap, bd, c5, c6, be, c7, c8, c9 int32
	var da, db, dc, dd, bf, de, df, dg, bg, bh, dh, aq, di, dj, k, p int32
	var dk, bi, dl, dm, dn, do, dp, dq, bj, dr, ds, B, ar, dt, du, dv int32
	var dw, dx, dy, dz, dA, bk, as, bl, dB, dC, bm, dD, dE, dF, dG, dH int32
	var dI, dJ, bn, dK, dL, dM, bo, dN, o, dO, dP, dQ, C, dR, dS, dT int32
	var dU, dV, dW, bp, dX, dY, D, at, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var bq, br, au, d7, d8, bs, d9, ea, eb, ec, ed, ee, ef, bt, eg, eh int32
	var ei, bu, ej, av, ek, aw, E, el, em, en, q, eo, ep, eq, r, er int32
	var es, et, F, eu, ev, G, ew, ex, ey, ez, eA, eB, ax, eC, eD, eE int32
	var ay, az, H, eF, eG, eH, eI, eJ, eK, eL, aA, eM, bv, eN, eO, I int32
	var eP, bw, eQ, eR, bx, by, eS, eT, eU, eV, eW, eX, aB, eY, eZ, e0 int32
	var bz, e1, bA, j, s, h, e2, bB, e3, e4, e5, e6, e7, J, e8, e9 int32
	var fa, fb, aC, K, aD, aE, fc, fd, fe, ff, fg, fh, fi, aF, fj, bC int32
	var fk, fl, aG, fm, bD, fn, bE, bF, fo, fp, fq, fr, fs, ft, L, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, N, fE, fF, fG, fH, aH, O int32
	var aI, aJ, fI, fJ, fK, fL, fM, fN, fO, aK, fP, bG, fQ, fR, aL, fS int32
	var bH, fT, bI, bJ, fU, fV, fW, fX, fY, fZ, P, f0, f1, f2, f3, f4 int32
	var bK, f5, f6, f7, f8, f9, aM, ga, gb, gc, Q, aN, bL, gd, ge, gf int32
	var gg, gh, gi, gj, bM, gk, gl, aO, gm, bN, bO, gn, gp, bP, gq, gr int32
	var gs, gt, gu, gv, gw, aP, gx, gy, gz, bQ, gA, t, gB, gC, gD, bR int32
	var gE, gF, gG, gH, gI, aQ, gJ, gK, gL, R, aR, bS, gM, gN, gO, gP int32
	var gQ, gR, gS, bT, gT, gU, aS, gV, bU, bV, gW, gX, bW, gY, gZ, g0 int32
	var g1, g2, g3, g4, aT, g5, g6, g7, bX, g8, u, g9, ha, hb, hc, hd int32
	var S, he, hf, i, hg, hh, hi, hj, hk, hl, aU, hm, hn, ho, aV, aW int32
	var T, hp, hq, hr, hs, ht, hu, hv, aX, hw, bY, hx, hy, U, hz, bZ int32
	var hA, hB, b0, b1, hC, hD, hE, hF, hG, hH, aY, hI, hJ, hK, b2, hL int32
	var v, hM, hN, b3, hO, hP, hQ, hR, hS, hT, hU, l, hV, hW, hX, hY int32
	var hZ, h0, h1, aZ, h2, b4, h3, h4, h5, w, b5, V, b6, h6, b7, h7 int32
	var h8, h9, b8, ia, ib, b9, ic, id, ie, ig, ih, ca, ii, ij, ik, il int32
	var im, in, io, ip, W, iq, ir, is, it, iu, iv, cb, iw, ix, a0, X int32
	var iy, iz, iA, iB, iC, iD, iE, a1, iF, cc, iG, iH, a2, iI, cd, ce int32
	var iJ, cf, cg, iK, iL, iM, iN, iO, iP, ch, iQ, iR, iS, iT, iU, iV int32
	var Y, iW, iX, iY, iZ, i0, i1, ci, i2, i3, a3, Z, i4, i5, i6, i7 int32
	var i8, i9, ja, a4, jb, cj, jc, jd, a5, je, ck, cl, jf, cm, cn, jg int32
	var jh, ji, jj, jk, jl, co, jm, jn, jo, jp, jq, cp, a6, jr, js, jt int32
	var aa, ju, jv, jw, jx, ab, jy, jz, jA, jB, ac, jC, jD, jE, jF, ad int32
	var jG, jH, jI, jJ, ae, jK, jL, jM, jN, af, jO, jP, jQ, jR, ag, jS int32
	var jT, jU, jV, ah, jW, jX, jY, jZ, ai, j0, j1, j2, j3, aj, j4, j5 int32
	var j6, j7, cq, j8, d, e, f, g, j9, ka, kb, kc, kd, ke, a7, kf int32
	var kg, kh int32
	x = 0
	cr = m.G1
	if cr == 2 {
		goto v
	}
	al = x
	y = x
	am = x
w:
	cz = m.G1
	if cz == 2 {
		goto x
	}
	c = x
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
A:
	cK = m.G1
	ba = 0
	if base.B2i32(cK == ba)|base.B2i32(c == ba) != 0 {
		goto B
	}
	n = al
C:
	cN = m.G1
	if cN == 0 {
		goto D
	}
	z = am
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 1) != 0 {
		goto F
	}
	aq = z
G:
	di = m.G1
	if di == 0 {
		goto H
	}
	k = y
	p = aq
I:
	dk = m.G1
	if p != 0 {
		goto J
	}
	bi = 1
K:
	if bi != 0 {
		goto L
	}
	aw = n
	E = p
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
	q = aw
O:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(c == 6) != 0 {
		goto P
	}
	r = E
Q:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(c == 7) != 0 {
		goto R
	}
	F = q
S:
	eu = m.G1
	if eu == 0 {
		goto T
	}
	G = k
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 8) != 0 {
		goto V
	}
	bA = F
W:
	j = bA
	s = G
	h = r
X:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(c == 9) != 0 {
		goto Y
	}
Z:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 10) != 0 {
		goto aa
	}
ab:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 11) != 0 {
		goto ac
	}
	t = s
ad:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(c == 12) != 0 {
		goto ae
	}
af:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(c == 13) != 0 {
		goto ag
	}
	u = t
ah:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 14) != 0 {
		goto ai
	}
aj:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(c == 15) != 0 {
		goto ak
	}
	S = j
al:
	he = m.G1
	if he == 0 {
		goto am
	}
	i = u
an:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(c == 16) != 0 {
		goto ao
	}
	v = S
ap:
	hM = m.G1
	if hM == 0 {
		goto aq
	}
ar:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 17) != 0 {
		goto as
	}
at:
	io = m.G1
	if io == 0 {
		goto au
	}
	W = v
av:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(c == 18) != 0 {
		goto aw
	}
ax:
	iU = m.G1
	if iU == 0 {
		goto ay
	}
	Y = W
az:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(c == 19) != 0 {
		goto aA
	}
aB:
	jq = m.G1
	if jq == 0 {
		goto aC
	}
	a6 = Y
aD:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(c == 20) != 0 {
		goto aE
	}
	aa = a6
aF:
	ju = m.G1
	if ju == 0 {
		goto aG
	}
aH:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(c == 21) != 0 {
		goto aI
	}
	ab = aa
aJ:
	jy = m.G1
	if jy == 0 {
		goto aK
	}
aL:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(c == 22) != 0 {
		goto aM
	}
	ac = ab
aN:
	jC = m.G1
	if jC == 0 {
		goto aO
	}
aP:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 23) != 0 {
		goto aQ
	}
	ad = ac
aR:
	jG = m.G1
	if jG == 0 {
		goto aS
	}
aT:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(c == 24) != 0 {
		goto aU
	}
	ae = ad
aV:
	jK = m.G1
	if jK == 0 {
		goto aW
	}
aX:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(c == 25) != 0 {
		goto aY
	}
	af = ae
aZ:
	jO = m.G1
	if jO == 0 {
		goto a0
	}
a1:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(c == 26) != 0 {
		goto a2
	}
	ag = af
a3:
	jS = m.G1
	if jS == 0 {
		goto a4
	}
a5:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(c == 27) != 0 {
		goto a6
	}
	ah = ag
a7:
	jW = m.G1
	if jW == 0 {
		goto a8
	}
a9:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(c == 28) != 0 {
		goto ba
	}
	ai = ah
bb:
	j0 = m.G1
	if j0 == 0 {
		goto bc
	}
bd:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(c == 29) != 0 {
		goto be
	}
	aj = ai
bf:
	j4 = m.G1
	if j4 == 0 {
		goto bg
	}
bh:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 30) != 0 {
		goto bi
	}
	cq = aj
bj:
	j8 = m.G1
	if j8 == 0 {
		goto bk
	}
bl:
	m.StepsLeft = b
	return
v:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = cw
	y = cy
	am = cx
	goto w
a:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = g
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = f
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 12
	m.StepsLeft = b
	return
x:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	c = cF
	goto y
z:
	cH = 1
	cI = m.G0
	a8 = 16
	an = cI - a8
	m.G0 = an
	m.StepsLeft = b - 1
	a9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a9
	cJ = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	*(*uint8)(unsafe.Add(a, uint32(cJ+260))) = uint8(cH)
	m.G0 = an + a8
	goto A
B:
	m.StepsLeft = b - 1
	cL = Fn9860(m, 16909112, 4)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		d = al
		e = y
		f = am
		g = 0
		goto a
	}
	n = cL
	goto C
D:
	cO = *(*int32)(unsafe.Add(a, _consts[28]))
	z = cO
	goto E
F:
	cQ = m.G1
	if cQ == 2 {
		goto bm
	}
	A = z
	ao = n
bn:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto bo
	}
	bc = 0
bp:
	if base.B2i32(cX == 0)|base.B2i32(bc == 0) != 0 {
		goto bq
	}
	be = A
br:
	c7 = m.G1
	if c7 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bh = 1
	dh = m.G1
	if dh == bh {
		d = n
		e = y
		f = z
		g = bh
		goto a
	}
	aq = bg
	goto G
bm:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bb)))
	cW = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	A = cV
	ao = cW
	goto bn
bt:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ap
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = A
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ao
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	bg = 0
	goto c
bo:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bc = c4
	goto bp
bq:
	ap = 0
	bd = 1
	m.StepsLeft = b - 1
	c5 = Fn10635(m, A, ao, ap, bd, ap)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == bd {
		goto bt
	}
	be = c5
	goto br
bs:
	bg = be
	goto c
H:
	dj = *(*int32)(unsafe.Add(a, _consts[28]))
	k = dj
	p = base.B2i32(aq == 0)
	goto I
J:
	bi = dk
	goto K
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 2) != 0 {
		goto bu
	}
	o = p
bv:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(c == 3) != 0 {
		goto bw
	}
	C = n
bx:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 4) != 0 {
		goto by
	}
	av = C
bz:
	ek = m.G1
	if ek == 0 {
		j = av
		s = k
		h = o
		goto X
	}
	aw = av
	E = o
	goto M
bu:
	dm = m.G1
	if dm == 2 {
		goto bA
	}
	B = k
	ar = n
bB:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto bC
	}
	bk = 0
bD:
	if base.B2i32(dt == 0)|base.B2i32(bk == 0) != 0 {
		goto bE
	}
	bm = B
bF:
	dD = m.G1
	if dD == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		d = n
		e = k
		f = p
		g = 2
		goto a
	}
	o = bo
	goto bv
bA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bj)))
	ds = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	B = dr
	ar = ds
	goto bB
bH:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = as
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = B
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ar
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	bo = 0
	goto d
bC:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bk = dA
	goto bD
bE:
	as = 0
	bl = 1
	m.StepsLeft = b - 1
	dB = Fn10614(m, B, ar, as, bl, as)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bl {
		goto bH
	}
	bm = dB
	goto bF
bG:
	bo = bm
	goto d
bw:
	m.StepsLeft = b - 1
	dP = Fn9860(m, 16828318, 6)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		d = n
		e = k
		f = o
		g = 3
		goto a
	}
	C = dP
	goto bx
by:
	dS = m.G1
	if dS == 2 {
		goto bI
	}
	D = o
	at = C
bJ:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto bK
	}
	bq = 0
bL:
	if base.B2i32(dZ == 0)|base.B2i32(bq == 0) != 0 {
		goto bM
	}
	bs = D
bN:
	d9 = m.G1
	if d9 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ej = m.G1
	if ej == 1 {
		d = C
		e = k
		f = o
		g = 4
		goto a
	}
	av = bu
	goto bz
bI:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bp)))
	dY = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	D = dX
	at = dY
	goto bJ
bP:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = au
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = D
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = at
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	bu = 0
	goto e
bK:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bq = d6
	goto bL
bM:
	br = 1
	au = 0
	m.StepsLeft = b - 1
	d7 = Fn10614(m, D, at, br, au, au)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == br {
		goto bP
	}
	bs = d7
	goto bN
bO:
	bu = bs
	goto e
N:
	m.StepsLeft = b - 1
	em = Fn9860(m, 16909112, 4)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		d = aw
		e = k
		f = E
		g = 5
		goto a
	}
	q = em
	goto O
P:
	m.StepsLeft = b - 1
	ep = Fn4319(m, k, q)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		d = q
		e = k
		f = E
		g = 6
		goto a
	}
	r = ep
	goto Q
R:
	m.StepsLeft = b - 1
	es = Fn9860(m, 16828318, 6)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		d = q
		e = k
		f = r
		g = 7
		goto a
	}
	F = es
	goto S
T:
	ev = *(*int32)(unsafe.Add(a, _consts[28]))
	G = ev
	goto U
V:
	ex = m.G1
	if ex == 2 {
		goto bQ
	}
	ay = r
	az = F
	H = G
bR:
	eF = m.G1
	if eF == 2 {
		goto bS
	}
	aA = 0
bT:
	eM = m.G1
	bv = 0
	if base.B2i32(eM == bv)|base.B2i32(aA == bv) != 0 {
		goto bU
	}
	I = H
bV:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aA == 1) != 0 {
		goto bW
	}
bX:
	eR = m.G1
	if eR == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e1 = m.G1
	if e1 == 1 {
		d = F
		e = G
		f = r
		g = 8
		goto a
	}
	bA = bz
	goto W
bQ:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ax)))
	eD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = eC
	az = eD
	H = eE
	goto bR
g:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = by
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bx
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bz = 0
	goto f
bS:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aA = eL
	goto bT
bU:
	m.StepsLeft = b - 1
	eN = Fn4314(m, ay, az, H)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bx = H
		by = 0
		goto g
	}
	I = eN
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn10974(m, I)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eQ = m.G1
	if eQ == bw {
		bx = I
		by = bw
		goto g
	}
	goto bX
bY:
	bz = I
	goto f
Y:
	bB = 2
	e3 = m.G1
	if e3 == bB {
		goto bZ
	}
	aC = j
	K = 16909192
	aD = 1837
	aE = bB
b0:
	fc = m.G1
	if fc == 2 {
		goto b1
	}
	aF = 0
b2:
	fj = m.G1
	bC = 0
	if base.B2i32(fj == bC)|base.B2i32(aF == bC) != 0 {
		goto b3
	}
	aG = K
b4:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aF == 1) != 0 {
		goto b5
	}
h:
	fx = m.G1
	if fx == 1 {
		d = j
		e = s
		f = h
		g = 9
		goto a
	}
	goto Z
bZ:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 16
	e7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aC = e8
	K = e9
	aD = fa
	aE = fb
	goto b0
i:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bF
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aE
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 16
	goto h
b1:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aF = fi
	goto b2
b3:
	m.StepsLeft = b - 1
	fk = Fn9861(m, K)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bE = K
		bF = 0
		goto i
	}
	aG = fk
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn10817(m, aC, aG, aD, aE, 2)
	a = m.M
	b = m.StepsLeft
	bD = 1
	fn = m.G1
	if fn == bD {
		bE = aG
		bF = bD
		goto i
	}
	goto h
aa:
	fz = m.G1
	if fz == 2 {
		goto b6
	}
	aH = j
	O = 16909176
	aI = 1838
	aJ = 4
b7:
	fI = m.G1
	if fI == 2 {
		goto b8
	}
	aK = 0
b9:
	fP = m.G1
	bG = 0
	if base.B2i32(fP == bG)|base.B2i32(aK == bG) != 0 {
		goto ca
	}
	aL = O
cb:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(aK == 1) != 0 {
		goto cc
	}
j:
	f3 = m.G1
	if f3 == 1 {
		d = j
		e = s
		f = h
		g = 10
		goto a
	}
	goto ab
b6:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(N)))
	fF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aH = fE
	O = fF
	aI = fG
	aJ = fH
	goto b7
k:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bJ
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aJ
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	goto j
b8:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aK = fO
	goto b9
ca:
	m.StepsLeft = b - 1
	fQ = Fn9861(m, O)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		bI = O
		bJ = 0
		goto k
	}
	aL = fQ
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn10817(m, aH, aL, aI, aJ, 2)
	a = m.M
	b = m.StepsLeft
	bH = 1
	fT = m.G1
	if fT == bH {
		bI = aL
		bJ = bH
		goto k
	}
	goto j
ac:
	bK = 0
	f5 = m.G1
	if f5 == 2 {
		goto cd
	}
	Q = 16950598
	aN = 5
	bL = bK
ce:
	gd = m.G1
	if gd == 2 {
		goto cf
	}
	bM = bK
cg:
	gk = m.G1
	if gk == 0 {
		goto ch
	}
	aO = bL
ci:
	gm = m.G1
	bN = 0
	if base.B2i32(gm == bN)|base.B2i32(bM == bN) != 0 {
		goto cj
	}
	bP = Q
ck:
	gq = m.G1
	if gq == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gA = m.G1
	if gA == 1 {
		d = j
		e = s
		f = h
		g = 11
		goto a
	}
	t = bQ
	goto ad
cd:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aM)))
	gb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	Q = ga
	aN = gb
	bL = gc
	goto ce
cm:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bO
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	bQ = 0
	goto l
cf:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bM = gj
	goto cg
ch:
	gl = *(*int32)(unsafe.Add(a, _consts[29]))
	aO = gl
	goto ci
cj:
	bO = 0
	m.StepsLeft = b - 1
	gn = Fn9419(m, aO, Q, aN, bO)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto cm
	}
	bP = gn
	goto ck
cl:
	bQ = bP
	goto l
ae:
	m.StepsLeft = b - 1
	Fn10639(m, j, 16937569, t)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		d = j
		e = t
		f = h
		g = 12
		goto a
	}
	goto af
ag:
	bR = 0
	gE = m.G1
	if gE == 2 {
		goto cn
	}
	R = 16981630
	aR = 60
	bS = bR
co:
	gM = m.G1
	if gM == 2 {
		goto cp
	}
	bT = bR
cq:
	gT = m.G1
	if gT == 0 {
		goto cr
	}
	aS = bS
cs:
	gV = m.G1
	bU = 0
	if base.B2i32(gV == bU)|base.B2i32(bT == bU) != 0 {
		goto ct
	}
	bW = R
cu:
	gY = m.G1
	if gY == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g8 = m.G1
	if g8 == 1 {
		d = j
		e = t
		f = h
		g = 13
		goto a
	}
	u = bX
	goto ah
cn:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	R = gJ
	aR = gK
	bS = gL
	goto co
cw:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bV
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = R
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aS
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 12
	bX = 0
	goto m
cp:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	bT = gS
	goto cq
cr:
	gU = *(*int32)(unsafe.Add(a, _consts[29]))
	aS = gU
	goto cs
ct:
	bV = 0
	m.StepsLeft = b - 1
	gW = Fn9419(m, aS, R, aR, bV)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto cw
	}
	bW = gW
	goto cu
cv:
	bX = bW
	goto m
ai:
	m.StepsLeft = b - 1
	Fn10639(m, j, 16937597, u)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		d = j
		e = u
		f = h
		g = 14
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	hc = Fn9860(m, 16807263, 12)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		d = j
		e = u
		f = h
		g = 15
		goto a
	}
	S = hc
	goto al
am:
	hf = *(*int32)(unsafe.Add(a, _consts[28]))
	i = hf
	goto an
ao:
	hh = m.G1
	if hh == 2 {
		goto cx
	}
	aV = h
	aW = S
	T = i
cy:
	hp = m.G1
	if hp == 2 {
		goto cz
	}
	aX = 0
cA:
	hw = m.G1
	bY = 0
	if base.B2i32(hw == bY)|base.B2i32(aX == bY) != 0 {
		goto cB
	}
	U = T
cC:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(aX == 1) != 0 {
		goto cD
	}
cE:
	hB = m.G1
	if hB == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hL = m.G1
	if hL == 1 {
		d = S
		e = i
		f = h
		g = 16
		goto a
	}
	v = b2
	goto ap
cx:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 12
	hl = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(aU)))
	hn = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = hm
	aW = hn
	T = ho
	goto cy
o:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = b1
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 12
	b2 = 0
	goto n
cz:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	aX = hv
	goto cA
cB:
	m.StepsLeft = b - 1
	hx = Fn4314(m, aV, aW, T)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		b0 = T
		b1 = 0
		goto o
	}
	U = hx
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn10974(m, U)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	hA = m.G1
	if hA == bZ {
		b0 = U
		b1 = bZ
		goto o
	}
	goto cE
cF:
	b2 = U
	goto n
aq:
	*(*int32)(unsafe.Add(a, _consts[30])) = v
	goto ar
as:
	b3 = 0
	hO = m.G1
	if hO == 2 {
		goto cG
	}
	l = v
cH:
	hV = m.G1
	if hV == 2 {
		goto cI
	}
	aZ = b3
cJ:
	h2 = m.G1
	if h2 != 0 {
		goto cK
	}
	b4 = base.B2i32(l == 0)
cL:
	h3 = m.G1
	if h3 == 0 {
		goto cM
	}
cN:
	h6 = m.G1
	b7 = 0
	if base.B2i32(h6 == b7)|base.B2i32(aZ == b7) != 0 {
		goto cO
	}
cP:
	h8 = m.G1
	if h8 == 0 {
		goto p
	}
b:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(aZ == 1) != 0 {
		goto cQ
	}
cR:
	ib = m.G1
	if ib == 0 {
		goto cS
	}
p:
	in = m.G1
	if in == 1 {
		d = v
		e = i
		f = h
		g = 17
		goto a
	}
	goto at
cG:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	l = hU
	goto cH
q:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = b9
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + ca
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = l
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + ca
	goto p
cI:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	aZ = h1
	goto cJ
cK:
	b4 = b3
	goto cL
cM:
	if b4 != 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if h4&31 != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+68))) = -1
	h5 = *(*int32)(unsafe.Add(a, uint32(l)))
	w = h5
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = w | 131072
	if w != b5 {
		goto cU
	}
cV:
	goto cN
cU:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == V {
		goto cW
	}
	b6 = V
cX:
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if w != V {
		w = V
		goto cT
	}
	goto cV
cW:
	b6 = b5
	goto cX
cO:
	m.StepsLeft = b - 1
	Fn4283(m, l, 4927, -1)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		b9 = 0
		goto q
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn4962(m, l, 2)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	ia = m.G1
	if ia == b8 {
		b9 = b8
		goto q
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ip = *(*int32)(unsafe.Add(a, _consts[30]))
	W = ip
	goto av
aw:
	ir = m.G1
	if ir == 2 {
		goto cY
	}
	a0 = W
	X = 16865865
cZ:
	iy = m.G1
	if iy == 2 {
		goto c0
	}
	a1 = 0
c1:
	iF = m.G1
	cc = 0
	if base.B2i32(iF == cc)|base.B2i32(a1 == cc) != 0 {
		goto c2
	}
	a2 = X
c3:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(a1 == 1) != 0 {
		goto c4
	}
r:
	iT = m.G1
	if iT == 1 {
		d = W
		e = i
		f = h
		g = 18
		goto a
	}
	goto ax
cY:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 8
	iv = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(cb)))
	ix = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	a0 = iw
	X = ix
	goto cZ
s:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = cg
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = a0
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	goto r
c0:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	a1 = iE
	goto c1
c2:
	m.StepsLeft = b - 1
	iG = Fn9861(m, X)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		cf = X
		cg = 0
		goto s
	}
	a2 = iG
	goto c3
c4:
	cd = 0
	m.StepsLeft = b - 1
	Fn10818(m, a0, a2, 7, cd, cd)
	a = m.M
	b = m.StepsLeft
	ce = 1
	iJ = m.G1
	if iJ == ce {
		cf = a2
		cg = ce
		goto s
	}
	goto r
ay:
	iV = *(*int32)(unsafe.Add(a, _consts[30]))
	Y = iV
	goto az
aA:
	iX = m.G1
	if iX == 2 {
		goto c5
	}
	a3 = Y
	Z = 16779594
c6:
	i4 = m.G1
	if i4 == 2 {
		goto c7
	}
	a4 = 0
c8:
	jb = m.G1
	cj = 0
	if base.B2i32(jb == cj)|base.B2i32(a4 == cj) != 0 {
		goto c9
	}
	a5 = Z
da:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(a4 == 1) != 0 {
		goto db
	}
t:
	jp = m.G1
	if jp == 1 {
		d = Y
		e = i
		f = h
		g = 19
		goto a
	}
	goto aB
c5:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 8
	i1 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	i3 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	a3 = i2
	Z = i3
	goto c6
u:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = cn
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a3
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 8
	goto t
c7:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	a4 = ja
	goto c8
c9:
	m.StepsLeft = b - 1
	jc = Fn9861(m, Z)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		cm = Z
		cn = 0
		goto u
	}
	a5 = jc
	goto da
db:
	ck = 0
	m.StepsLeft = b - 1
	Fn10818(m, a3, a5, 7, ck, ck)
	a = m.M
	b = m.StepsLeft
	cl = 1
	jf = m.G1
	if jf == cl {
		cm = a5
		cn = cl
		goto u
	}
	goto t
aC:
	cp = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cp
	a6 = cp
	goto aD
aE:
	m.StepsLeft = b - 1
	js = Fn9860(m, 16859011, 8)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		d = a6
		e = i
		f = h
		g = 20
		goto a
	}
	aa = js
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[33])) = aa
	goto aH
aI:
	m.StepsLeft = b - 1
	jw = Fn9860(m, 16847248, 10)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		d = aa
		e = i
		f = h
		g = 21
		goto a
	}
	ab = jw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, _consts[34])) = ab
	goto aL
aM:
	m.StepsLeft = b - 1
	jA = Fn9860(m, 16824047, 8)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		d = ab
		e = i
		f = h
		g = 22
		goto a
	}
	ac = jA
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[35])) = ac
	goto aP
aQ:
	m.StepsLeft = b - 1
	jE = Fn9860(m, 16876862, 12)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		d = ac
		e = i
		f = h
		g = 23
		goto a
	}
	ad = jE
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[36])) = ad
	goto aT
aU:
	m.StepsLeft = b - 1
	jI = Fn9860(m, 16799990, 18)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		d = ad
		e = i
		f = h
		g = 24
		goto a
	}
	ae = jI
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[37])) = ae
	goto aX
aY:
	m.StepsLeft = b - 1
	jM = Fn9860(m, 16795051, 10)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		d = ae
		e = i
		f = h
		g = 25
		goto a
	}
	af = jM
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, _consts[38])) = af
	goto a1
a2:
	m.StepsLeft = b - 1
	jQ = Fn9860(m, 16889376, 11)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		d = af
		e = i
		f = h
		g = 26
		goto a
	}
	ag = jQ
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[39])) = ag
	goto a5
a6:
	m.StepsLeft = b - 1
	jU = Fn9860(m, 16788427, 11)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		d = ag
		e = i
		f = h
		g = 27
		goto a
	}
	ah = jU
	goto a7
a8:
	*(*int32)(unsafe.Add(a, _consts[40])) = ah
	goto a9
ba:
	m.StepsLeft = b - 1
	jY = Fn9860(m, 16847259, 15)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		d = ah
		e = i
		f = h
		g = 28
		goto a
	}
	ai = jY
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[41])) = ai
	goto bd
be:
	m.StepsLeft = b - 1
	j2 = Fn9860(m, 16869345, 15)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		d = ai
		e = i
		f = h
		g = 29
		goto a
	}
	aj = j2
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[42])) = aj
	goto bh
bi:
	m.StepsLeft = b - 1
	j6 = Fn9860(m, 16833062, 10)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		d = aj
		e = i
		f = h
		g = 30
		goto a
	}
	cq = j6
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[43])) = cq
	goto bl
}
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, s, av int32
	var aw, ax, ay, az, aA, cd, ce, cf, cg, ch, ci, cj, aB, ck, N, O int32
	var P, w, Q, aC, cl, x, R, S, cm, aD, aE, aF, aG, l, y, t int32
	var z, T, A, aH, cn, U, V, B, co, aI, aJ, aK, n, o, p, aL int32
	var W, X, aM, aN, Y, aO, aP, aQ, C, i, d, c, e, aR, Z, D int32
	var cp, aS, aT, k, aU, aV, aW, aX, q, r, aY, aa, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, ab, ac, a7, a8, a9, ba, bb, bc, bd, be, cq, ad int32
	var bf, bg, bh, ae, bi, E, u, bj, bk, bl, bm, af, ag, cr, bn, bo int32
	var cs, ct, cu, cv, cw, bp, cx, cy, ah, bq, cz, cA, cB, cC, cD, cE int32
	var cF, br, cG, cH, F, cI, ai, aj, cJ, bs, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, bt, cS, cT, cU, cV, cW, bu, ak, bv, cX, bw, bx, cY, al int32
	var am, by, an, cZ, G, H, ao, bz, f, c0, c1, c2, c3, c4, c5, c6 int32
	var j, c7, c8, c9 int32
	var I, da, db, ap, aq, v, bA, dc, bB, dd, de, bC, J, df, dg, bD int64
	var dh, di, bE, dj, ar, bF, bG, dk, bH, dl, bI, bJ, K, bK, bL, bM int64
	var dm, bN, dn, bO, bP, do, bQ, dp, bR, as, at, bS, au, bT, dq, bU int64
	var bV, dr, bW, bX, L, bY, ds, bZ, b0 int64
	g = 0
	I = 0
	b1 = m.G1
	if b1 == 2 {
		goto h
	}
	s = l4
	av = g
	aw = g
	ax = g
	ap = I
	ay = g
	az = g
	aA = g
	aq = I
i:
	cd = m.G1
	if cd == 2 {
		goto j
	}
	aB = g
k:
	ck = m.G1
	if ck == 0 {
		goto l
	}
	C = av
	i = aw
	d = ax
	c = ay
	e = az
	aR = g
	Z = aA
	D = g
m:
	cp = m.G1
	if cp == 0 {
		goto n
	}
	ag = C
o:
	cr = m.G1
	bn = 0
	if base.B2i32(cr == bn)|base.B2i32(aB == bn) != 0 {
		goto p
	}
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	bu = s
	ak = ag
	at = ap
	bv = Z
	bS = aq
s:
	cX = m.G1
	if cX|bu == 0 {
		an = ak
		L = at
		goto c
	}
	bw = ak
	au = at
	bx = bv
	bT = bS
t:
	cY = m.G1
	if cY == 0 {
		goto u
	}
	by = bw
	bX = au
v:
	an = by
	L = bX
c:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	bz = an
x:
	f = bz
a:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 44
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	da = *(*int64)(unsafe.Add(a, uint32(h)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+32))
	db = *(*int64)(unsafe.Add(a, uint32(h)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = b6
	av = cc
	aw = b7
	ax = b8
	ap = da
	ay = b9
	az = ca
	aA = cb
	aq = db
	goto i
z:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 44
	m.StepsLeft = b
	return 0
j:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aB = cj
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if P != 0 {
		goto A
	}
B:
	aG = 0
	l = aG
	y = O
	t = aG
d:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if N == 0 {
		n = l
		o = g
		p = z
		goto b
	}
	T = z + N<<2
	A = 0 - N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = T - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cn != 0 {
		goto D
	}
	aK = A + 1
	if aK != 0 {
		T = aH
		A = aK
		goto C
	}
	n = l
	o = 0
	p = z
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto E
	}
	aM = W
	aN = aL
F:
	if uint32(t) <= uint32(o) {
		goto G
	}
	Y = o
	aO = y
	aP = t
	aQ = p
H:
	C = Y
	i = aO
	d = aM
	c = aP
	e = aN
	aR = base.B2i32(1 < uint32(Y))
	Z = p
	D = aQ
	goto m
A:
	w = P
	Q = O + P<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = Q - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cl != 0 {
		goto J
	}
	aF = w - 1
	if aF != 0 {
		w = aF
		Q = aC
		goto I
	}
	goto B
J:
	x = O
	R = w
	S = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if cm != 0 {
		goto L
	}
	aD = 1
	aE = R - aD
	if aE != 0 {
		x = x + 4
		R = aE
		S = S + aD
		goto K
	}
	l = w
	y = Q
	t = 0
	goto d
L:
	l = S
	y = x
	t = R
	goto d
D:
	U = l
	V = 0 - A
	B = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if co != 0 {
		n = U
		o = V
		p = B
		goto b
	}
	aI = 1
	aJ = V - aI
	if aJ != 0 {
		U = U + aI
		V = aJ
		B = B + 4
		goto M
	}
	n = l - A
	o = 0
	p = T
	goto b
E:
	X = n << 2
	if X != 0 {
		goto N
	}
O:
	aM = W + X
	aN = aL - n
	goto F
N:
	base.MemoryFill(m, W, int32(0), X)
	goto O
G:
	Y = t
	aO = p
	aP = o
	aQ = y
	goto H
n:
	if aR == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	f = 0
	goto a
Q:
	ag = k
	goto o
P:
	if C == 0 {
		goto R
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	if k == 1 {
		goto S
	}
	if k&(k-1) == 0 {
		goto T
	}
	if c != 1 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ad = 1
	if e == ad {
		f = ad
		goto a
	}
	bf = e<<2 - 4
	if bf == 0 {
		f = ad
		goto a
	}
	base.MemoryFill(m, d+4, int32(0), bf)
	m.StepsLeft = b
	return 1
R:
	aS = 1
	if e == 0 {
		f = aS
		goto a
	}
	aT = e << 2
	if aT == 0 {
		f = aS
		goto a
	}
	base.MemoryFill(m, d, int32(0), aT)
	m.StepsLeft = b
	return 1
S:
	if 1073741824 <= uint32(c) {
		goto Q
	}
	if c == 0 {
		goto f
	}
	aU = c << 2
	if aU == 0 {
		goto f
	}
	base.MemoryCopy(m, d, i, aU)
f:
	aV = 1
	if c == e {
		f = aV
		goto a
	}
	aW = (e - c) << 2
	if aW == 0 {
		f = aV
		goto a
	}
	base.MemoryFill(m, d+c<<2, int32(0), aW)
	m.StepsLeft = b
	return 1
T:
	if c != 0 {
		goto U
	}
	ba = 0
V:
	bb = d + c<<2
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	bc = 1
	bd = e + (c ^ -1)
	if bd == 0 {
		f = bc
		goto a
	}
	be = bd << 2
	if be == 0 {
		f = bc
		goto a
	}
	base.MemoryFill(m, bb+4, int32(0), be)
	m.StepsLeft = b
	return 1
U:
	aX = c & 3
	v = base.I64_extend_i32_u(31 - base.I32_clz(k))
	if uint32(c) < 4 {
		goto W
	}
	q = d
	r = i
	aY = c & -4
	bA = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bB = dc << (uint(v) % 64)
	dd = bB | bA
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(dd)
	aa = 4
	de = int64(*(*uint32)(unsafe.Add(a, uint32(r+aa))))
	bC = de << (uint(v) % 64)
	J = 32
	df = bC | int64(uint64(bB)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aa))) = uint32(df)
	aZ = 8
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(r+aZ))))
	bD = dg << (uint(v) % 64)
	dh = bD | int64(uint64(bC)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aZ))) = uint32(dh)
	a0 = 12
	di = int64(*(*uint32)(unsafe.Add(a, uint32(r+a0))))
	bE = di << (uint(v) % 64)
	dj = bE | int64(uint64(bD)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+a0))) = uint32(dj)
	a1 = 16
	a2 = q + a1
	a3 = r + a1
	ar = int64(uint64(bE) >> (uint(J) % 64))
	a4 = aY - aa
	if a4 != 0 {
		q = a2
		r = a3
		aY = a4
		bA = ar
		goto X
	}
	if aX == 0 {
		bJ = ar
		goto Y
	}
	a5 = a2
	a6 = a3
	bF = ar
Z:
	ab = a5
	ac = a6
	a7 = aX
	bG = bF
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	bH = dk << (uint(v) % 64)
	dl = bH | bG
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(dl)
	a8 = 4
	bI = int64(uint64(bH) >> 32)
	a9 = a7 - 1
	if a9 != 0 {
		ab = ab + a8
		ac = ac + a8
		a7 = a9
		bG = bI
		goto aa
	}
	bJ = bI
Y:
	ba = base.I32_wrap_i64(bJ)
	goto V
W:
	a5 = d
	a6 = i
	bF = I
	goto Z
e:
	if e == 0 {
		ae = k
		goto g
	}
	bg = e << 2
	if bg != 0 {
		goto ab
	}
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if bh != 0 {
		ae = bh
		goto g
	}
	m.StepsLeft = b
	return 1
g:
	if c == 0 {
		goto ad
	}
	K = base.I64_extend_i32_u(ae)
	bK = 0
	bi = 0
	if c == 1 {
		bw = ae
		au = bK
		bx = bi
		bT = K
		goto t
	}
	E = i
	bL = bK
	u = d
	bj = bi
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 0
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	bN = bL + K*dm
	if bN != bM {
		goto af
	}
	bP = bM
ag:
	do = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	bQ = bP + K*do
	if bQ == 0 {
		goto ah
	}
	bk = u + 4
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(bk))))
	bR = bQ + dp
	*(*uint32)(unsafe.Add(a, uint32(bk))) = uint32(bR)
	as = int64(uint64(bR) >> 32)
ai:
	bl = 8
	bm = E + bl
	af = bj + 2
	if c&-2 != af {
		E = bm
		bL = as
		u = u + bl
		bj = af
		goto ae
	}
	bu = c & 1
	ak = bm
	at = as
	bv = af
	bS = K
	goto s
ab:
	base.MemoryFill(m, d, int32(0), bg)
	goto ac
ad:
	m.StepsLeft = b
	return 1
af:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	bO = bN + dn
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(bO)
	bP = int64(uint64(bO) >> 32)
	goto ag
ah:
	as = 0
	goto ai
p:
	bo = 0
	cs = m.G1
	if cs == 2 {
		goto aj
	}
	ah = 4
	bq = bo
ak:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	br = bo
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	ai = ah
	aj = bq
ao:
	cJ = m.G1
	bs = 0
	if base.B2i32(cJ == bs)|base.B2i32(br == bs) != 0 {
		goto ap
	}
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
as:
	cV = m.G1
	if cV == 1 {
		goto z
	}
	goto q
aj:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(bp)))
	cy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ah = cx
	bq = cy
	goto ak
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aj
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto as
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	br = cF
	goto am
an:
	cH = m.G0
	F = cH - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	cI = *(*int32)(unsafe.Add(a, _consts[44]))
	ai = cI
	aj = F
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4959(m, ai, 16960390, aj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = bx << 2
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(i+al))))
	bU = au + bT*dq
	bV = 0
	if bU == bV {
		an = al
		L = bV
		goto c
	}
	am = al + d
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	bW = bU + dr
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(bW)
	by = am
	bX = int64(uint64(bW) >> 32)
	goto v
w:
	G = 1
	if uint32(e) <= uint32(c) {
		f = G
		goto a
	}
	if L == 0 {
		f = G
		goto a
	}
	H = d + c<<2
	bY = L
	ao = c + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	bZ = bY + ds
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(bZ)
	if uint32(e) <= uint32(ao) {
		f = G
		goto a
	}
	b0 = int64(uint64(bZ) >> 32)
	if b0 != 0 {
		H = H + 4
		bY = b0
		ao = ao + 1
		goto au
	}
	bz = G
	goto x
y:
	m.StepsLeft = b
	return f
}
func Fn4720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, dy, dz, dA, dB, dC, t, dD, dE, dF, dG, dH, dI, dJ, bU, u int32
	var P, v, bV, bW, bX, dK, dL, dM, dN, dO, dP, dQ, d, dR, dS, bY int32
	var bZ, a8, dT, a9, b0, ba, b1, dU, ad, dV, bb, dW, dX, b2, dY, b3 int32
	var dZ, b4, bc, d0, b5, bd, d1, b6, ae, k, c, n, af, d2, d3, d4 int32
	var b7, be, d5, d6, d7, d8, d9, ag, ea, eb, ec, ed, w, ah, b8, bf int32
	var ee, ef, eg, eh, ei, ej, ek, bg, el, em, ai, en, b9, eo, ep, o int32
	var eq, bh, er, es, ca, et, eu, cb, ev, cc, cd, ce, ew, ex, ey, ez int32
	var eA, eB, aj, eC, eD, eE, bi, eF, cf, ak, eG, eH, al, am, eI, eJ int32
	var eK, eL, eM, eN, an, eO, eP, eQ, eR, ao, bj, bk, bl, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, cg, ch, e0, e1, ci, e2, e3, e4, e5, e6, e7 int32
	var e8, ap, e9, fa, fb, cj, ck, fc, Q, fd, aq, fe, cl, cm, R, S int32
	var ar, ff, fg, as, fh, cn, fi, fj, fk, fl, fm, co, fn, fo, at, cp int32
	var fp, fq, fr, fs, ft, fu, fv, cq, fw, fx, au, av, fy, cr, fz, fA int32
	var cs, fB, fC, fD, fE, fF, fG, fH, ct, fI, fJ, fK, cu, fL, bm, fM int32
	var fN, aw, ax, fO, fP, fQ, fR, fS, fT, ay, fU, fV, fW, fX, az, bn int32
	var bo, bp, fY, fZ, f0, f1, f2, f3, f4, f5, cv, cw, f6, f7, cx, f8 int32
	var f9, ga, gb, gc, gd, ge, aA, gf, gg, gh, cy, gi, cz, gj, gk, cA int32
	var A, B, x, gl, cB, bq, gm, cC, gn, gp, aB, gq, cD, gr, gs, gt int32
	var gu, gv, cE, gw, gx, aC, cF, gy, gz, gA, gB, gC, gD, gE, cG, gF int32
	var gG, aD, aE, gH, cH, gI, gJ, cI, gK, gL, gM, gN, gO, gP, gQ, cJ int32
	var gR, gS, gT, cK, gU, br, gV, gW, aF, T, gX, gY, gZ, g0, g1, g2 int32
	var aG, g3, g4, g5, g6, aH, bs, bt, bu, g7, g8, g9, ha, hb, hc, hd int32
	var he, cL, cM, hf, hg, cN, hh, hi, hj, hk, hl, hm, hn, aI, ho, hp int32
	var hq, cO, hr, bv, hs, C, p, cP, y, bw, ht, aJ, hu, cQ, cR, bx int32
	var by, hv, D, aK, E, hw, cS, hx, hy, hz, hA, hB, cT, hC, hD, aL int32
	var cU, hE, hF, hG, hH, hI, hJ, hK, cV, hL, hM, aM, aN, hN, cW, hO int32
	var hP, cX, hQ, hR, hS, hT, hU, hV, hW, cY, hX, hY, hZ, cZ, h0, bz int32
	var h1, h2, aO, U, h3, h4, h5, h6, h7, h8, aP, h9, ia, ib, ic, aQ int32
	var bA, bB, bC, id, ie, ig, ih, ii, ij, ik, il, c0, c1, im, in, c2 int32
	var io, ip, iq, ir, is, it, iu, aR, iv, iw, ix, c3, iy, bD, iz, l int32
	var F, bE, c4, iA, iB, V, iC, bF, iD, iE, c5, aS, iF, bG, c6, iG int32
	var iH, bH, c7, iI, iJ, bI, c8, iK, iL, c9, aT, iM, bJ, W, bK, iN int32
	var iO, da, db, iP, dc, dd, iQ, aU, q, r, s, iR, iS, X, aV, iT int32
	var de, iU, iV, aW, iW, aX, Y, iX, iY, iZ, bL, i0, aY, i1, i2, i3 int32
	var aZ, Z, i4, i5, i6, bM, i7, df, G, i8, dg, i9, dh, ja, aa, a0 int32
	var H, I, jb, di, jc, jd, je, jf, jg, dj, jh, ji, a1, dk, jj, jk int32
	var jl, jm, jn, jo, jp, dl, jq, jr, a2, a3, js, dm, jt, ju, dn, jv int32
	var jw, jx, jy, jz, jA, jB, do, jC, jD, jE, dp, jF, bN, jG, jH, ab int32
	var ac, jI, jJ, jK, jL, jM, jN, a4, jO, jP, jQ, jR, bO, bP, bQ, bR int32
	var jS, jT, jU, jV, jW, jX, jY, jZ, dq, dr, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, a5, j9, ka, kb, kc, kd, ke, kf, a6, kg, ds, kh, ki int32
	var bS, kj, J, K, L, N, O, kk, dt, du, dv, dw, dx, kl, km, bT int32
	var kn, ko, kp, e, f, g, h, i, j, kq, kr, ks, kt, ku, kv, z int32
	var kw, kx, ky int32
	_ = j0
	a7 = 0
	dy = m.G1
	if dy == 2 {
		goto v
	}
	bU = l0
	u = l1
	P = l2
	v = l3
	bV = l4
	bW = a7
	bX = a7
w:
	dK = m.G1
	if dK == 2 {
		goto x
	}
	d = a7
y:
	dR = m.G1
	if dR == 0 {
		goto z
	}
	ae = bU
	k = u
	c = bV
	n = bW
	af = bX
A:
	d2 = m.G1
	if d2 == 0 {
		goto B
	}
C:
	d4 = m.G1
	b7 = 0
	if base.B2i32(d4 == b7)|base.B2i32(d == b7) != 0 {
		goto D
	}
	cf = ae
E:
	ak = cf
g:
	eG = m.G1
	if eG == 0 {
		goto F
	}
	al = ak
	am = P
G:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	Q = al
I:
	fd = m.G1
	if fd == 0 {
		goto J
	}
	aq = am
K:
	fe = m.G1
	if fe == 0 {
		goto L
	}
	R = Q
	S = aq
	ar = v
M:
	ff = m.G1
	if ff == 0 {
		goto N
	}
	as = ar
O:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 2) != 0 {
		goto P
	}
	bm = S
Q:
	fM = m.G1
	if fM == 0 {
		goto R
	}
	aw = bm
	ax = as
S:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	cz = aw
U:
	gj = m.G1
	if gj == 0 {
		goto V
	}
	cA = n
W:
	A = cz
	B = ax
	x = cA
X:
	gl = m.G1
	if gl == 0 {
		goto Y
	}
	bq = R
Z:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(d == 4) != 0 {
		goto aa
	}
	aB = bq
ab:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
	br = aB
ad:
	gV = m.G1
	if gV == 0 {
		goto ae
	}
	aF = br
	T = k
af:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	bv = aF
ah:
	hs = m.G1
	if hs == 0 {
		J = bv
		K = T
		L = A
		N = B
		O = x
		goto b
	}
	C = bv
	p = T
	cP = A
	y = B
	bw = x
ai:
	ht = m.G1
	if ht != 0 {
		goto aj
	}
	aJ = base.B2i32(C == 2)
ak:
	hu = m.G1
	if hu == 0 {
		goto al
	}
	D = C
	aK = aJ
	E = bw
am:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
	bz = aK
ao:
	h1 = m.G1
	if h1 == 0 {
		goto ap
	}
	aO = p
	U = bz
aq:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	bD = aO
as:
	iz = m.G1
	if iz == 0 {
		goto at
	}
	l = D
	F = bD
	bE = U
	c4 = E
au:
	iA = m.G1
	if iA == 0 {
		goto av
	}
	aU = l
	q = bE
	r = y
	s = c4
aw:
	iR = m.G1
	if iR == 0 {
		goto ax
	}
	X = aU
	aV = F
ay:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 9) != 0 {
		goto az
	}
	aW = aV
aA:
	iW = m.G1
	if iW == 0 {
		goto aB
	}
	aX = X
	Y = aW
aC:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
	bL = aX
aE:
	i0 = m.G1
	if i0 != 0 {
		goto aF
	}
	aY = base.B2i32(bL == 0)
aG:
	i1 = m.G1
	if i1 == 0 {
		goto aH
	}
	aZ = aY
	Z = Y
aI:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
	bM = aZ
aK:
	i7 = m.G1
	if i7 == 0 {
		J = bM
		K = Z
		L = q
		N = r
		O = s
		goto b
	}
	df = bM
	G = Z
aL:
	i8 = m.G1
	if i8 == 0 {
		goto aM
	}
	aa = df
	a0 = q
	H = r
	I = s
aN:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(d == 12) != 0 {
		goto aO
	}
	bN = a0
aP:
	jG = m.G1
	if jG == 0 {
		goto aQ
	}
	ab = G
	ac = bN
aR:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
aT:
	kd = m.G1
	if kd == 0 {
		goto aU
	}
	a6 = aa
aV:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 14) != 0 {
		goto aW
	}
	bS = a6
aX:
	kj = m.G1
	if kj == 0 {
		goto aY
	}
aZ:
	J = bS
	K = ab
	L = ac
	N = H
	O = I
b:
	kk = m.G1
	if kk == 0 {
		goto a0
	}
	dt = J
	du = K
	dv = L
	dw = N
	dx = O
a1:
	kl = m.G1
	if kl == 0 {
		goto a2
	}
	bT = dt
a3:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 15) != 0 {
		goto a4
	}
a5:
	kp = m.G1
	if kp == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 28
	dC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bU = dD
	u = dJ
	P = dE
	v = dF
	bV = dG
	bW = dH
	bX = dI
	goto w
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = j
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = af
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 28
	m.StepsLeft = b
	return 0
x:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	d = dQ
	goto y
z:
	dS = m.G0
	bY = dS - 48
	m.G0 = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bZ&2048 != 0 {
		goto a7
	}
	a8 = 0
	dT = m.G0
	a9 = dT - 16
	m.G0 = a9
	b0 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b0 == a8 {
		goto a8
	}
	ad = b0
a9:
	if ad != 0 {
		goto ba
	}
bb:
	bb = ad
h:
	m.StepsLeft = b - 1
	dW = Fn5502(m, bb)
	a = m.M
	b = m.StepsLeft
	b2 = dW
bc:
	m.StepsLeft = b - 1
	Fn5627(m, b2, u)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + 16
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	b3 = dY
bd:
	if b3&8192 != 0 {
		goto be
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(u+20)))
	b4 = dZ
bf:
	bc = *(*int32)(unsafe.Add(a, _consts[46]))
	if bc&1 != 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	d0 = Fn9868(m, bc)
	a = m.M
	b = m.StepsLeft
	b5 = d0
bh:
	bd = *(*int32)(unsafe.Add(a, _consts[47]))
	if bd&1 != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	d1 = Fn9868(m, bd)
	a = m.M
	b = m.StepsLeft
	b6 = d1
bj:
	ae = 2
	k = b4
	c = bY
	n = b5
	af = b6
	goto A
a7:
	b3 = bZ
	goto bd
bk:
	dX = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	b2 = dX
	goto bc
a8:
	m.StepsLeft = b - 1
	ba = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ba
	if ba == 0 {
		bb = a8
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if b1 == 0 {
		bb = a8
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	ad = dU
	goto a9
ba:
	dV = *(*int32)(unsafe.Add(a, _consts[48]))
	if dV == 0 {
		goto bk
	}
	goto bb
be:
	b4 = u + 12
	goto bf
bg:
	b5 = bc<<8 | 14
	goto bh
bi:
	b6 = bd<<8 | 14
	goto bj
B:
	switch P {
	case 0:
		ak = ae
		goto g
	case 1:
		goto bl
	default:
	}
	goto C
bl:
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = d3
	goto g
D:
	be = 0
	d5 = m.G1
	if d5 == 2 {
		goto bm
	}
	w = P
	ah = v
	b8 = be
	bf = be
bn:
	ee = m.G1
	if ee == 2 {
		goto bo
	}
	bg = be
bp:
	el = m.G1
	if el == 0 {
		goto bq
	}
	ai = b8
br:
	en = m.G1
	b9 = 0
	if base.B2i32(en == b9)|base.B2i32(bg == b9) != 0 {
		goto bs
	}
	o = ai
bt:
	eq = m.G1
	if eq != 0 {
		goto bu
	}
	bh = base.B2i32(w <= 0)
bv:
	er = m.G1
	if er == 0 {
		goto bw
	}
bx:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(bg == 1) != 0 {
		goto by
	}
bz:
	eu = m.G1
	if eu == 0 {
		goto bA
	}
c:
	ev = m.G1
	if ev == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eF = m.G1
	if eF == 1 {
		e = ae
		f = k
		g = P
		h = v
		i = n
		j = 0
		goto a
	}
	cf = bi
	goto E
bm:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(ag)))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	w = ea
	ah = ed
	b8 = eb
	bf = ec
	goto bn
i:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ce
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cd
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	bi = 0
	goto d
bo:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bg = ek
	goto bp
bq:
	em = *(*int32)(unsafe.Add(a, _consts[49]))
	ai = em
	goto br
bs:
	m.StepsLeft = b - 1
	eo = Fn3887(m, ai, w)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		cc = ai
		cd = bf
		ce = 0
		goto i
	}
	o = eo
	goto bt
bu:
	bh = bf
	goto bv
bw:
	if bh != 0 {
		goto c
	}
	if ah == 0 {
		goto c
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3891(m, o, 0, w, ah, o)
	a = m.M
	b = m.StepsLeft
	ca = 1
	et = m.G1
	if et == ca {
		cc = o
		cd = bh
		ce = ca
		goto i
	}
	goto bz
bA:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if cb&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(o+12))) = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cb&-4161537 | w<<15
	bi = o
	goto d
bB:
	bi = o
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	al = eH
	am = c + 44
	goto G
H:
	eJ = m.G1
	if eJ == 2 {
		goto bC
	}
	ao = al
	bj = 3569
	bk = 1
	bl = am
bD:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bE
	}
	cg = 0
bF:
	if base.B2i32(eS == 0)|base.B2i32(cg == 0) != 0 {
		goto bG
	}
	ci = ao
bH:
	e2 = m.G1
	if e2 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ck = 1
	fc = m.G1
	if fc == ck {
		e = al
		f = k
		g = am
		h = v
		i = n
		j = ck
		goto a
	}
	Q = cj
	goto I
bC:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	eP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = eO
	bj = eP
	bk = eQ
	bl = eR
	goto bD
bJ:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bl
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	cj = 0
	goto j
bE:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cg = eZ
	goto bF
bG:
	ch = 1
	m.StepsLeft = b - 1
	e0 = Fn10770(m, ao, bj, bk, bl, ch)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == ch {
		goto bJ
	}
	ci = e0
	goto bH
bI:
	cj = ci
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	aq = base.B2i32(Q != n)
	goto K
L:
	if aq != 0 {
		C = Q
		p = k
		cP = aq
		y = v
		bw = n
		goto ai
	}
	cl = k + 4
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	R = cl
	S = cm
	ar = base.B2i32(cm == 2)
	goto M
N:
	if ar != 0 {
		A = S
		B = ar
		x = n
		goto X
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	as = fg
	goto O
P:
	cn = 0
	fi = m.G1
	if fi == 2 {
		goto bK
	}
	at = as
	cp = cn
bL:
	fp = m.G1
	if fp == 2 {
		goto bM
	}
	cq = cn
bN:
	fw = m.G1
	if fw == 0 {
		goto bO
	}
	av = cp
bP:
	fy = m.G1
	cr = 0
	if base.B2i32(fy == cr)|base.B2i32(cq == cr) != 0 {
		goto bQ
	}
	cs = at
bR:
	fB = m.G1
	if fB == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fL = m.G1
	if fL == 1 {
		e = R
		f = k
		g = S
		h = as
		i = n
		j = 2
		goto a
	}
	bm = cu
	goto Q
bK:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	fo = *(*int32)(unsafe.Add(a, uint32(co)+4))
	at = fn
	cp = fo
	goto bL
bT:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = at
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = av
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	cu = 0
	goto k
bM:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cq = fv
	goto bN
bO:
	fx = m.G0
	au = fx - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = S
	av = au
	goto bP
bQ:
	m.StepsLeft = b - 1
	fz = Fn3889(m, 2, av)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bT
	}
	cs = fz
	goto bR
bS:
	m.G0 = av + 16
	cu = cs
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	fN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aw = fN
	ax = c + 36
	goto S
T:
	fP = m.G1
	if fP == 2 {
		goto bU
	}
	az = aw
	bn = 136
	bo = 1
	bp = ax
bV:
	fY = m.G1
	fZ = m.G1
	if fZ == 2 {
		goto bW
	}
	cv = 0
bX:
	if base.B2i32(fY == 0)|base.B2i32(cv == 0) != 0 {
		goto bY
	}
	cx = az
bZ:
	f8 = m.G1
	if f8 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gi = m.G1
	if gi == 1 {
		e = R
		f = k
		g = aw
		h = ax
		i = n
		j = 3
		goto a
	}
	cz = cy
	goto U
bU:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 16
	fT = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(ay)))
	fV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = fU
	bn = fV
	bo = fW
	bp = fX
	goto bV
b1:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bp
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	cy = 0
	goto l
bW:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cv = f5
	goto bX
bY:
	cw = 1
	m.StepsLeft = b - 1
	f6 = Fn10770(m, az, bn, bo, bp, cw)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == cw {
		goto b1
	}
	cx = f6
	goto bZ
b0:
	cy = cx
	goto l
V:
	*(*int64)(unsafe.Add(a, uint32(R))) = 8589934594
	gk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cA = gk
	goto W
Y:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	bq = cB
	goto Z
aa:
	cC = 1
	m.StepsLeft = b - 1
	gn = Fn3889(m, cC, c)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == cC {
		e = bq
		f = k
		g = A
		h = B
		i = x
		j = 4
		goto a
	}
	aB = gn
	goto ab
ac:
	cD = 0
	gr = m.G1
	if gr == 2 {
		goto b2
	}
	aC = aB
	cF = cD
b3:
	gy = m.G1
	if gy == 2 {
		goto b4
	}
	cG = cD
b5:
	gF = m.G1
	if gF == 0 {
		goto b6
	}
	aE = cF
b7:
	gH = m.G1
	cH = 0
	if base.B2i32(gH == cH)|base.B2i32(cG == cH) != 0 {
		goto b8
	}
	cI = aC
b9:
	gK = m.G1
	if gK == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gU = m.G1
	if gU == 1 {
		e = aB
		f = k
		g = A
		h = B
		i = x
		j = 5
		goto a
	}
	br = cK
	goto ad
b2:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cE)))
	gx = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	aC = gw
	cF = gx
	goto b3
cb:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aC
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aE
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 8
	cK = 0
	goto m
b4:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cG = gE
	goto b5
b6:
	gG = m.G0
	aD = gG - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = x
	aE = aD
	goto b7
b8:
	m.StepsLeft = b - 1
	gI = Fn3889(m, 2, aE)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto cb
	}
	cI = gI
	goto b9
ca:
	m.G0 = aE + 16
	cK = cI
	goto m
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = br
	gW = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aF = gW
	T = c + 40
	goto af
ag:
	gY = m.G1
	if gY == 2 {
		goto cc
	}
	aH = aF
	bs = 136
	bt = 1
	bu = T
cd:
	g7 = m.G1
	g8 = m.G1
	if g8 == 2 {
		goto ce
	}
	cL = 0
cf:
	if base.B2i32(g7 == 0)|base.B2i32(cL == 0) != 0 {
		goto cg
	}
	cN = aH
ch:
	hh = m.G1
	if hh == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hr = m.G1
	if hr == 1 {
		e = aF
		f = T
		g = A
		h = B
		i = x
		j = 6
		goto a
	}
	bv = cO
	goto ah
cc:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 16
	g2 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = g3
	bs = g4
	bt = g5
	bu = g6
	goto cd
cj:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bu
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 16
	cO = 0
	goto n
ce:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	cL = he
	goto cf
cg:
	cM = 1
	m.StepsLeft = b - 1
	hf = Fn10770(m, aH, bs, bt, bu, cM)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == cM {
		goto cj
	}
	cN = hf
	goto ch
ci:
	cO = cN
	goto n
aj:
	aJ = cP
	goto ak
al:
	if aJ == 0 {
		goto ck
	}
	cR = aJ
cl:
	bx = p + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by == 2 {
		J = bx
		K = p
		L = cR
		N = y
		O = by
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(p+8)))
	D = bx
	aK = hv
	E = by
	goto am
ck:
	cQ = base.B2i32(C != af)
	if C != af {
		l = C
		F = p
		bE = cQ
		c4 = bw
		goto au
	}
	cR = cQ
	goto cl
an:
	cS = 0
	hx = m.G1
	if hx == 2 {
		goto cm
	}
	aL = aK
	cU = cS
cn:
	hE = m.G1
	if hE == 2 {
		goto co
	}
	cV = cS
cp:
	hL = m.G1
	if hL == 0 {
		goto cq
	}
	aN = cU
cr:
	hN = m.G1
	cW = 0
	if base.B2i32(hN == cW)|base.B2i32(cV == cW) != 0 {
		goto cs
	}
	cX = aL
ct:
	hQ = m.G1
	if hQ == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h0 = m.G1
	if h0 == 1 {
		e = D
		f = p
		g = aK
		h = y
		i = E
		j = 7
		goto a
	}
	bz = cZ
	goto ao
cm:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 8
	hB = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(cT)))
	hD = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	aL = hC
	cU = hD
	goto cn
cv:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = 0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aL
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = aN
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 8
	cZ = 0
	goto o
co:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	cV = hK
	goto cp
cq:
	hM = m.G0
	aM = hM - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	aN = aM
	goto cr
cs:
	m.StepsLeft = b - 1
	hO = Fn3889(m, 2, aN)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto cv
	}
	cX = hO
	goto ct
cu:
	m.G0 = aN + 16
	cZ = cX
	goto o
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bz
	h2 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aO = h2
	U = c + 40
	goto aq
ar:
	h4 = m.G1
	if h4 == 2 {
		goto cw
	}
	aQ = aO
	bA = 136
	bB = 1
	bC = U
cx:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto cy
	}
	c0 = 0
cz:
	if base.B2i32(id == 0)|base.B2i32(c0 == 0) != 0 {
		goto cA
	}
	c2 = aQ
cB:
	io = m.G1
	if io == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iy = m.G1
	if iy == 1 {
		e = D
		f = aO
		g = U
		h = y
		i = E
		j = 8
		goto a
	}
	bD = c3
	goto as
cw:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 16
	h8 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ia = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = h9
	bA = ia
	bB = ib
	bC = ic
	goto cx
cD:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = 0
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bC
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 16
	c3 = 0
	goto p
cy:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	c0 = il
	goto cz
cA:
	c1 = 1
	m.StepsLeft = b - 1
	im = Fn10770(m, aQ, bA, bB, bC, c1)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == c1 {
		goto cD
	}
	c2 = im
	goto cB
cC:
	c3 = c2
	goto p
at:
	*(*int64)(unsafe.Add(a, uint32(D))) = 8589934594
	J = D
	K = bD
	L = U
	N = y
	O = E
	goto b
av:
	if l&255 != 14 {
		goto cE
	}
cF:
	V = 0
	iC = m.G0
	bF = iC - 16
	if l == V {
		goto e
	}
	if l&3 != 0 {
		goto e
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l)))
	if iD&31 != 20 {
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l+16)))
	W = iE
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	bK = W + 16
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if iN&32 != 0 {
		goto cG
	}
	da = bK
cH:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	iP = base.B2i32(db == 95)
	if db == 95 {
		dt = iP
		du = F
		dv = bE
		dw = y
		dx = bK
		goto a1
	}
f:
	dc = F + 4
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aU = iQ
	q = dd
	r = base.B2i32(dd != 2)
	s = dc
	goto aw
cE:
	if l == 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)))
	if iB&31 != 20 {
		goto f
	}
	goto cF
e:
	if 44799 < uint32(l) {
		goto cI
	}
	c5 = 8
cJ:
	aS = int32(uint32(l) >> (uint(c5) % 32))
	if aS == 0 {
		bJ = V
		goto r
	}
	iF = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(iF) <= uint32(aS) {
		bJ = V
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = bG
	c6 = bG + 20
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bG+16))))
	if iG&1 == 0 {
		goto cK
	}
	bH = c6
cL:
	c7 = int32(uint32(aS) >> 9)
	iI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(iI) <= uint32(c7) {
		aT = V
		goto s
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(iJ+c7<<2)))
	if bI == 0 {
		aT = V
		goto s
	}
	c8 = bI + 20
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bI+16))))
	if iK&1 == 0 {
		goto cM
	}
	c9 = c8
cN:
	aT = c9 + aS&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bF + 12
	if aT == 0 {
		goto cO
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	bJ = iM
r:
	W = bJ
	goto q
cI:
	c5 = 12
	goto cJ
cK:
	iH = *(*int32)(unsafe.Add(a, uint32(c6)))
	bH = iH
	goto cL
cM:
	iL = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = iL
	goto cN
cO:
	W = 0
	goto q
cG:
	iO = *(*int32)(unsafe.Add(a, uint32(bK)))
	da = iO
	goto cH
ax:
	if r != 0 {
		aX = aU
		Y = F
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	iS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iS
	X = F + 8
	aV = c + 16
	goto ay
az:
	de = 1
	m.StepsLeft = b - 1
	iU = Fn3889(m, de, aV)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == de {
		e = X
		f = aV
		g = q
		h = r
		i = s
		j = 9
		goto a
	}
	aW = iU
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	J = X
	K = aW
	L = q
	N = r
	O = s
	goto b
aD:
	m.StepsLeft = b - 1
	iY = Fn4713(m, q, aX)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		e = aX
		f = Y
		g = q
		h = r
		i = s
		j = 10
		goto a
	}
	bL = iY
	goto aE
aF:
	aY = bL
	goto aG
aH:
	if aY != 0 {
		df = aY
		G = Y
		goto aL
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = i2
	Z = i3
	goto aI
aJ:
	m.StepsLeft = b - 1
	i5 = Fn3907(m, aZ, Z)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		e = aZ
		f = Z
		g = q
		h = r
		i = s
		j = 11
		goto a
	}
	bM = i5
	goto aK
aM:
	dg = G + 8
	i9 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = G + 4
	ja = *(*int32)(unsafe.Add(a, uint32(dh)))
	aa = dh
	a0 = ja
	H = i9
	I = dg
	goto aN
aO:
	di = 0
	jc = m.G1
	if jc == 2 {
		goto cP
	}
	a1 = H
	dk = di
cQ:
	jj = m.G1
	if jj == 2 {
		goto cR
	}
	dl = di
cS:
	jq = m.G1
	if jq == 0 {
		goto cT
	}
	a3 = dk
cU:
	js = m.G1
	dm = 0
	if base.B2i32(js == dm)|base.B2i32(dl == dm) != 0 {
		goto cV
	}
	dn = a1
cW:
	jv = m.G1
	if jv == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jF = m.G1
	if jF == 1 {
		e = aa
		f = G
		g = a0
		h = H
		i = I
		j = 12
		goto a
	}
	bN = dp
	goto aP
cP:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 8
	jg = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = *(*int32)(unsafe.Add(a, uint32(dj)))
	ji = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	a1 = jh
	dk = ji
	goto cQ
cY:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = 0
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a1
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = a3
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 8
	dp = 0
	goto t
cR:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	dl = jp
	goto cS
cT:
	jr = m.G0
	a2 = jr - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a0
	a3 = a2
	goto cU
cV:
	m.StepsLeft = b - 1
	jt = Fn3889(m, 2, a3)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		goto cY
	}
	dn = jt
	goto cW
cX:
	m.G0 = a3 + 16
	dp = dn
	goto t
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bN
	jH = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ab = jH
	ac = c + 36
	goto aR
aS:
	jJ = m.G1
	if jJ == 2 {
		goto cZ
	}
	bO = ab
	bP = 136
	bQ = 1
	bR = ac
c0:
	jS = m.G1
	jT = m.G1
	if jT == 2 {
		goto c1
	}
	dq = 0
c2:
	if base.B2i32(jS == 0)|base.B2i32(dq == 0) != 0 {
		goto c3
	}
c4:
	j2 = m.G1
	if j2 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kc = m.G1
	if kc == 1 {
		e = aa
		f = ab
		g = ac
		h = H
		i = I
		j = 13
		goto a
	}
	goto aT
cZ:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 16
	jN = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(a4)))
	jP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	bO = jO
	bP = jP
	bQ = jQ
	bR = jR
	goto c0
c5:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = 0
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bR
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 16
	goto u
c1:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	dq = jZ
	goto c2
c3:
	dr = 1
	m.StepsLeft = b - 1
	j0 = Fn10770(m, bO, bP, bQ, bR, dr)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == dr {
		goto c5
	}
	goto c4
aU:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kf
	a6 = c + 32
	goto aV
aW:
	ds = 1
	m.StepsLeft = b - 1
	kh = Fn3889(m, ds, a6)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == ds {
		e = a6
		f = ab
		g = ac
		h = H
		i = I
		j = 14
		goto a
	}
	bS = kh
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(I))) = bS
	goto aZ
a0:
	m.G0 = c + 48
	m.StepsLeft = b
	return 2
a2:
	km = *(*int32)(unsafe.Add(a, _consts[31]))
	bT = km
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4959(m, bT, 16897315, 0)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		e = bT
		f = du
		g = dv
		h = dw
		i = dx
		j = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5448(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fp, fq, fr, fs, ft, z, fu, fv, fw, fx, fy, fz, fA, t, c2 int32
	var U, V, o, W, c3, fB, fC, fD, fE, fF, fG, fH, d, fI, fJ, c4 int32
	var O, w, fK, fL, c5, c6, aE, bz, q, fM, X, c7, bA, bB, bC, fN int32
	var c8, fO, fP, r, c9, fQ, da, fR, bD, fS, F, Y, fT, db, fU, aF int32
	var fV, fW, fX, fY, fZ, aG, f0, f1, f2, f3, G, dc, dd, de, f4, f5 int32
	var f6, f7, f8, f9, ga, df, gb, gc, bE, dg, Z, gd, ge, bF, aH, bG int32
	var bH, gf, dh, gg, gh, aI, gi, di, gj, gk, bI, gl, gm, gn, gp, gq int32
	var gr, aJ, gs, gt, gu, dj, dk, gv, bJ, gw, aa, gx, aK, gy, gz, gA int32
	var gB, gC, ab, gD, gE, gF, gG, gH, bK, aL, dl, bL, dm, gI, gJ, gK int32
	var gL, gM, gN, gO, bM, gP, dn, bN, bO, bP, gQ, do, gR, gS, P, gT int32
	var dp, gU, gV, dq, bQ, gW, dr, gX, gY, ds, dt, du, gZ, g0, g1, g2 int32
	var g3, g4, ac, g5, g6, g7, dv, g8, bR, g9, e, aM, ha, dw, ad, hb int32
	var hc, hd, he, hf, ae, hg, hh, hi, hj, hk, aN, dx, dy, dz, dA, hl int32
	var hm, hn, ho, hp, hq, hr, aO, hs, ht, dB, dC, dD, bS, hu, hv, af int32
	var ag, ah, aP, hw, dE, aQ, hx, dF, hy, hz, ai, hA, dG, Q, dH, hB int32
	var dI, aR, hC, hD, dJ, hE, R, hF, bT, hG, aS, hH, hI, bU, hJ, hK int32
	var dK, hL, bV, bW, bX, bY, hM, hN, hO, hP, hQ, hR, aj, hS, hT, hU int32
	var dL, hV, ak, hW, hX, hY, c, hZ, aT, h0, h1, h2, h3, h4, aU, h5 int32
	var h6, h7, h8, H, dM, dN, dO, h9, ia, ib, ic, id, ie, ig, dP, ih int32
	var ii, bZ, dQ, al, ij, ik, b0, aV, b1, b2, il, dR, im, in, aW, io int32
	var dS, ip, iq, b3, ir, is, it, iu, iv, iw, aX, ix, iy, iz, dT, iA int32
	var aY, iB, dU, iC, iD, iE, iF, iG, b4, iH, iI, iJ, b5, am, b6, iK int32
	var iL, iM, iN, iO, iP, iQ, b7, iR, iS, aZ, iT, dV, dW, iU, iV, a0 int32
	var iW, iX, b8, iY, iZ, dX, i0, dY, i1, dZ, d0, d1, i2, i3, i4, i5 int32
	var i6, i7, b9, i8, i9, ja, d2, jb, ca, jc, d3, jd, je, cb, jf, d4 int32
	var jg, jh, ji, jj, jk, cc, jl, jm, jn, cd, an, ce, jo, jp, jq, jr int32
	var js, jt, ju, cf, jv, jw, a1, jx, d5, d6, jy, jz, a2, jA, jB, cg int32
	var jC, jD, d7, jE, d8, jF, d9, ea, eb, jG, jH, jI, jJ, jK, jL, ch int32
	var jM, jN, jO, ec, jP, ci, jQ, ed, jR, jS, cj, jT, jU, jV, I, jW int32
	var a3, jX, ee, jY, jZ, ef, j0, a4, j1, eg, j2, j3, j4, j5, j6, a5 int32
	var j7, j8, j9, ka, ck, cl, ao, eh, kb, kc, kd, ke, kf, kg, kh, ei int32
	var ki, kj, cm, cn, kk, ej, kl, km, ek, kn, ko, kp, kq, kr, ks, kt int32
	var a6, ku, kv, kw, el, kx, em, ky, en, eo, u, co, S, s, kz, kA int32
	var kB, ep, kC, kD, a7, kE, eq, kF, kG, kH, kI, kJ, cp, kK, kL, kM int32
	var cq, ap, cr, kN, kO, kP, kQ, kR, kS, kT, cs, kU, kV, a8, kW, er int32
	var es, kX, kY, a9, kZ, k0, ct, k1, k2, et, k3, eu, k4, ev, ew, ex int32
	var k5, k6, k7, k8, k9, la, cu, lb, lc, ld, ey, le, cv, lf, ez, lg int32
	var lh, eA, li, lj, ba, lk, ll, lm, A, ln, aq, lo, ar, lp, lq, lr int32
	var ls, lt, lu, lv, lw, lx, bb, ly, lz, lA, lB, lC, lD, lE, lF, eB int32
	var eC, lG, lH, eD, lI, lJ, lK, lL, lM, lN, eE, lO, lP, lQ, lR, lS int32
	var eF, lT, eG, as, lU, lV, eH, lW, lX, lY, lZ, l1, bc, l2, l3, l4 int32
	var l5, cw, cx, at, eI, l6, l7, l8, l9, ma, mb, mc, eJ, md, me, cy int32
	var cz, mf, eK, mg, mh, eL, mi, mj, mk, ml, mm, mn, mo, bd, mp, mq int32
	var mr, eM, ms, cA, mt, eN, B, mu, be, mv, eO, mw, mx, eP, my, bf int32
	var mz, eQ, mA, mB, mC, mD, mE, bg, mF, mG, mH, mI, cB, cC, au, eR int32
	var mJ, mK, mL, mM, mN, mO, mP, eS, mQ, mR, cD, cE, mS, eT, mT, mU int32
	var eU, mV, mW, mX, mY, mZ, m0, m1, bh, m2, m3, m4, eV, m5, cF, m6 int32
	var cG, av, m7, cH, m8, m9, na, nb, nc, cI, nd, ne, nf, bi, bj, aw int32
	var ng, nh, ni, nj, nk, nl, nm, C, nn, eW, cJ, no, np, bk, nq, nr int32
	var eX, ns, v, nt, nu, ax, nv, eY, nw, nx, ny, eZ, T, nz, nA, cK int32
	var nB, e0, e1, bl, nC, nD, nE, bm, nF, ay, cL, nG, nH, nI, az, nJ int32
	var nK, cM, nL, nM, nN, cN, nO, e2, e3, e4, nP, nQ, nR, e5, bn, nS int32
	var J, K, L, N, nT, nU, nV, nW, nX, nY, cO, nZ, n0, n1, e6, n2 int32
	var bo, n3, cP, n4, n5, n6, n7, n8, cQ, n9, oa, ob, cR, y, e7, oc int32
	var od, oe, of, og, oh, oi, cS, oj, ok, cT, e8, bp, ol, om, on, e9 int32
	var oo, op, cU, oq, cV, or, os, fa, ot, ou, fb, fc, ov, ow, ox, oy int32
	var oz, oA, cW, oB, oC, oD, oE, cX, aA, oF, fd, bq, fe, cY, cZ, c0 int32
	var oG, ff, oH, oI, fg, fh, fi, fj, c1, fk, fl, oJ, aB, br, bs, bt int32
	var bu, bv, oK, oL, oM, f, g, h, i, j, k, l, oN, oO, oP, oQ int32
	var oR, oS, D, oT, oU, oV int32
	var oW, p, oX, fm, bw, x, oY, fn, aC, bx, aD, fo, by, n int64
	_ = os
	E = 0
	fp = m.G1
	if fp == 2 {
		goto F
	}
	t = l0
	c2 = E
	U = E
	V = E
	o = E
	W = E
	c3 = E
	p = 0
G:
	fB = m.G1
	if fB == 2 {
		goto H
	}
	d = E
I:
	fI = m.G1
	if fI == 0 {
		goto J
	}
	O = c2
	w = c3
K:
	fK = m.G1
	if fK == 0 {
		goto L
	}
	aE = O
	bz = V
	q = W
M:
	fM = m.G1
	if fM == 0 {
		goto N
	}
	bB = U
	bC = bz
O:
	fN = m.G1
	c8 = 0
	if base.B2i32(fN == c8)|base.B2i32(d == c8) != 0 {
		goto P
	}
Q:
	fP = m.G1
	if fP == 0 {
		goto R
	}
	r = bB
	c9 = bC
S:
	fQ = m.G1
	if fQ == 0 {
		goto T
	}
	F = aE
	Y = c9
U:
	fT = m.G1
	if F != 0 {
		goto V
	}
	db = 1
W:
	if db != 0 {
		goto X
	}
	e = t
	aM = Y
Y:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	ak = F
aa:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
	c = aM
ac:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	aY = ak
ae:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	ca = aY
ag:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	cb = ca
ai:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
	ci = cb
ak:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 9) != 0 {
		goto al
	}
	cj = ci
am:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(d == 10) != 0 {
		goto an
	}
	I = q
ao:
	jW = m.G1
	if jW != 0 {
		goto ap
	}
	a3 = base.B2i32(I&1 == 0)
aq:
	jX = m.G1
	if a3|jX == 0 {
		goto ar
	}
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(d == 11) != 0 {
		goto as
	}
	fm = p
at:
	ef = a3
	bw = fm
au:
	j0 = m.G1
	if j0 == 0 {
		goto av
	}
	a4 = ef
aw:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(d == 12) != 0 {
		goto ax
	}
	em = a4
ay:
	ky = m.G1
	if ky == 0 {
		goto az
	}
	en = em
	eo = I
aA:
	u = en
	co = r
	S = o
	s = eo
	x = bw
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(d == 13) != 0 {
		goto aC
	}
	ep = co
aD:
	kC = m.G1
	if kC == 0 {
		goto aE
	}
	a7 = ep
aF:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 14) != 0 {
		goto aG
	}
	cv = a7
aH:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(d == 15) != 0 {
		goto aI
	}
	eA = cv
aJ:
	li = m.G1
	if li == 0 {
		goto aK
	}
	ba = eA
aL:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(d == 16) != 0 {
		goto aM
	}
	A = S
aN:
	ln = m.G1
	if ln != 0 {
		goto aO
	}
	aq = u - 2
aP:
	lo = m.G1
	if lo == 0 {
		goto aQ
	}
	ar = aq
aR:
	lp = m.G1
	if lp|ar != 0 {
		goto aS
	}
	as = A >> 1
aT:
	lU = m.G1
	if lU == 0 {
		goto aU
	}
aV:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(d == 18) != 0 {
		goto aW
	}
	cA = ar
aX:
	mt = m.G1
	if mt == 0 {
		cX = cA
		aA = as
		aD = x
		goto h
	}
	eN = cA
	B = as
aY:
	mu = m.G1
	if mu != 0 {
		goto aZ
	}
	be = base.B2i32(B&1 == 0)
a0:
	mv = m.G1
	if be|mv == 0 {
		goto a1
	}
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 19) != 0 {
		goto a2
	}
	fn = x
a3:
	eP = be
	aC = fn
a4:
	my = m.G1
	if my == 0 {
		goto a5
	}
	bf = eP
a6:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(d == 20) != 0 {
		goto a7
	}
	cF = bf
a8:
	m6 = m.G1
	if m6 == 0 {
		cX = cF
		aA = B
		aD = aC
		goto h
	}
	cG = cF
	av = B
	bx = aC
a9:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(d == 21) != 0 {
		goto ba
	}
	bo = cG
bb:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 22) != 0 {
		goto bc
	}
bd:
	cX = bo
	aA = av
	aD = bx
h:
	oF = m.G1
	if oF == 0 {
		goto be
	}
	cY = u
	cZ = cX
	c0 = s
bf:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(d == 23) != 0 {
		goto bg
	}
	fg = e
bh:
	fh = fg
	fi = cY
	fj = cZ
	c1 = c
	fk = aA
	fl = c0
	fo = aD
bi:
	oJ = m.G1
	if oJ == 0 {
		goto bj
	}
	aB = fh
	br = fi
	bs = fj
	bt = c1
	bu = fk
	bv = fl
	by = fo
e:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(d == 24) != 0 {
		goto bk
	}
bl:
	oM = m.G1
	if oM == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 36
	ft = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	fv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(z)+24))
	oW = *(*int64)(unsafe.Add(a, uint32(z)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	t = fu
	c2 = fA
	U = fv
	V = fw
	o = fy
	W = fx
	c3 = fz
	p = oW
	goto G
a:
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = l
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 4
	oS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = n
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 36
	m.StepsLeft = b
	return 0
H:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	d = fH
	goto I
J:
	fJ = m.G0
	c4 = fJ + -64
	m.G0 = c4
	O = base.B2i32(t == 0)
	w = c4
	goto K
L:
	if O != 0 {
		aB = t
		br = O
		bs = U
		bt = V
		bu = o
		bv = W
		by = p
		goto e
	}
	if t&3 != 0 {
		aB = t
		br = O
		bs = U
		bt = V
		bu = o
		bv = W
		by = p
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if fL&31 != 12 {
		aB = t
		br = O
		bs = U
		bt = V
		bu = o
		bv = W
		by = p
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	c6 = c5 & -2
	aE = c6
	bz = c6
	q = c5
	goto M
N:
	X = bz
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = base.B2i32(X == 19359240)
	if X == 19359240 {
		r = c7
		c9 = X
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if bA != 0 {
		X = bA
		goto bn
	}
	bB = c7
	bC = bA
	goto O
P:
	m.StepsLeft = b - 1
	Fn4999(m, aE, 19359240)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		f = t
		g = aE
		h = bB
		i = bC
		j = o
		k = q
		n = p
		l = 0
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	da = t + 20
	if q&1 == 0 {
		goto bo
	}
	bD = da
bp:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bD+144))))
	F = fS
	Y = bD
	goto U
bo:
	fR = *(*int32)(unsafe.Add(a, uint32(da)))
	bD = fR
	goto bp
V:
	db = fT
	goto W
X:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 1) != 0 {
		goto bq
	}
	bJ = t
br:
	gw = m.G1
	if gw == 0 {
		goto bs
	}
	aa = bJ
bt:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 2) != 0 {
		goto bu
	}
	bR = Y
bv:
	g9 = m.G1
	if g9 == 0 {
		fh = aa
		fi = F
		fj = r
		c1 = bR
		fk = o
		fl = q
		fo = p
		goto bi
	}
	e = aa
	aM = bR
	goto Y
bq:
	aF = 0
	fV = m.G1
	if fV == 2 {
		goto bw
	}
	G = t
	dc = aF
	dd = aF
	de = aF
bx:
	f4 = m.G1
	if f4 == 2 {
		goto by
	}
	df = aF
bz:
	gb = m.G1
	if gb == 0 {
		goto bA
	}
	bF = G
	aH = dc
	bG = dd
	bH = de
bB:
	gf = m.G1
	dh = 0
	if base.B2i32(gf == dh)|base.B2i32(df == dh) != 0 {
		goto bC
	}
	aI = aH
bD:
	gi = m.G1
	if gi == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dk = 1
	gv = m.G1
	if gv == dk {
		f = t
		g = F
		h = r
		i = Y
		j = o
		k = q
		n = p
		l = dk
		goto a
	}
	bJ = dj
	goto br
bw:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 16
	fZ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	G = f0
	dc = f1
	dd = f3
	de = f2
	goto bx
bF:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bG
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	dj = 0
	goto i
by:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	df = ga
	goto bz
bA:
	gc = m.G0
	bE = gc - 16
	m.G0 = bE
	if G == 0 {
		goto j
	}
	if G&3 != 0 {
		goto j
	}
	Z = G + 4
c:
	gd = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	ge = Fn7493(m, gd)
	a = m.M
	b = m.StepsLeft
	bF = 0
	aH = ge
	bG = bE + 15
	bH = bE
	goto bB
j:
	switch G {
	case 0:
		Z = 20116356
		goto c
	default:
	case 2:
		goto bG
	case 6:
		goto bH
	}
	if G&1 != 0 {
		goto bI
	}
	dg = 20117852
bJ:
	Z = dg
	goto c
bH:
	Z = 20116352
	goto c
bG:
	Z = 20116348
	goto c
bI:
	dg = 20116284
	goto bJ
bC:
	m.StepsLeft = b - 1
	gg = Fn10462(m, aH, bG, 4850)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bF
	}
	aI = gg
	goto bD
bE:
	if aI == 2 {
		bI = bF
		goto k
	}
	di = aI + 16
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if gj&32 == 0 {
		bI = di
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(di)))
	bI = gk
k:
	m.G0 = bH + 16
	dj = bI
	goto i
bs:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = bJ
	aa = w + 48
	goto bt
bu:
	aK = 0
	gy = m.G1
	if gy == 2 {
		goto bK
	}
	bK = 16941943
	aL = aa
	dl = aK
	bL = aK
	dm = aK
bL:
	gI = m.G1
	if gI == 2 {
		goto bM
	}
	bM = aK
bN:
	gP = m.G1
	if gP == 0 {
		goto bO
	}
	bO = dl
	bP = dm
bP:
	gQ = m.G1
	do = 0
	if base.B2i32(gQ == do)|base.B2i32(bM == do) != 0 {
		goto bQ
	}
	P = bO
bR:
	gT = m.G1
	if gT == 0 {
		goto bS
	}
	bQ = bL
bT:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bM == 1) != 0 {
		goto bU
	}
bV:
	gY = m.G1
	if gY == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g8 = m.G1
	if g8 == 1 {
		f = aa
		g = F
		h = r
		i = Y
		j = o
		k = q
		n = p
		l = 2
		goto a
	}
	bR = dv
	goto bv
bK:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 20
	gC = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(ab)))
	gE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bK = gD
	aL = gH
	dl = gE
	bL = gF
	dm = gG
	goto bL
m:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = du
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bP
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 20
	dv = 0
	goto l
bM:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bM = gO
	goto bN
bO:
	dn = m.G0
	bN = dn - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = aL
	bO = dn
	bP = bN
	goto bP
bQ:
	m.StepsLeft = b - 1
	gR = Fn9426(m, 120)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		ds = bO
		dt = bL
		du = 0
		goto m
	}
	P = gR
	goto bR
bS:
	dp = P + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if gU&32 != 0 {
		goto bX
	}
	dq = dp
bY:
	bQ = dq
	goto bT
bX:
	gV = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = gV
	goto bY
bU:
	m.StepsLeft = b - 1
	Fn9277(m, P, bQ, bK, aL)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gX = m.G1
	if gX == dr {
		ds = P
		dt = bQ
		du = dr
		goto m
	}
	goto bV
bW:
	m.G0 = bP + 16
	dv = P
	goto l
Z:
	dw = 2
	ad = 0
	hb = m.G1
	if hb == dw {
		goto bZ
	}
	aN = dw
	dx = ad
	dy = ad
	dz = ad
	dA = ad
b0:
	hl = m.G1
	if hl == 2 {
		goto b1
	}
	aO = ad
b2:
	hs = m.G1
	if hs == 0 {
		goto b3
	}
	af = dx
	ag = dy
	ah = dz
	aP = dA
b4:
	hw = m.G1
	if hw == 0 {
		goto b5
	}
	aQ = aN
b6:
	hx = m.G1
	dF = 0
	if base.B2i32(hx == dF)|base.B2i32(aO == dF) != 0 {
		goto b7
	}
	ai = af
b8:
	hA = m.G1
	if hA == 0 {
		goto b9
	}
	Q = aQ
	dH = ai
ca:
	hB = m.G1
	if hB == 0 {
		goto cb
	}
	aR = dH
cc:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(aO == 1) != 0 {
		goto cd
	}
	R = aR
ce:
	hF = m.G1
	if hF == 0 {
		goto cf
	}
	bT = ag
cg:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(aO == 2) != 0 {
		goto ch
	}
	bU = Q
ci:
	hJ = m.G1
	if hJ == 0 {
		goto cj
	}
ck:
	dK = R
cl:
	hL = m.G1
	if hL == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hV = m.G1
	if hV == 1 {
		f = e
		g = F
		h = r
		i = aM
		j = o
		k = q
		n = p
		l = 3
		goto a
	}
	ak = dL
	goto aa
bZ:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 20
	hf = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(ae)))
	hh = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aN = hg
	dx = hk
	dy = hh
	dz = hi
	dA = hj
	goto b0
f:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = bY
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = aP
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 20
	dL = 0
	goto n
b1:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	aO = hr
	goto b2
b3:
	ht = m.G0
	dB = ht - 16
	m.G0 = dB
	dC = aN + 17
	dD = 24
	if uint32(dD) < uint32(dC) {
		goto cn
	}
	bS = dD
co:
	m.StepsLeft = b - 1
	hu = Fn5675(m, bS)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, _consts[29]))
	af = base.B2i32(hu == 0)
	ag = bS
	ah = dB
	aP = hv
	goto b4
cn:
	bS = dC
	goto co
b5:
	if af != 0 {
		Q = aN
		dH = af
		goto ca
	}
	m.StepsLeft = b - 1
	dE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dE
	aQ = dE
	goto b6
b7:
	m.StepsLeft = b - 1
	hy = Fn5521(m, aQ, aP, 5, ag)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bV = aQ
		bW = af
		bX = ag
		bY = 0
		goto f
	}
	ai = hy
	goto b8
b9:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+16))) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = dG
	dK = ai
	goto cl
cb:
	m.StepsLeft = b - 1
	dI = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dI
	aR = dI
	goto cc
cd:
	m.StepsLeft = b - 1
	hD = Fn5521(m, aR, aP, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	hE = m.G1
	if hE == dJ {
		bV = Q
		bW = aR
		bX = ag
		bY = dJ
		goto f
	}
	R = hD
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(R+20))) = Q
	*(*int64)(unsafe.Add(a, uint32(R+12))) = 0
	bT = R + 16
	goto cg
ch:
	aS = 1
	m.StepsLeft = b - 1
	hH = Fn5723(m, aS, Q, aS, aS)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == aS {
		bV = Q
		bW = R
		bX = bT
		bY = 2
		goto f
	}
	bU = hH
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(hK)
	goto ck
cm:
	m.G0 = ah + 16
	dL = dK
	goto n
ab:
	m.StepsLeft = b - 1
	hX = Fn9433(m, ak, 16943548, 2)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		f = e
		g = ak
		h = r
		i = aM
		j = o
		k = q
		n = p
		l = 4
		goto a
	}
	c = hX
	goto ac
ad:
	aT = 0
	h0 = m.G1
	if h0 == 2 {
		goto cp
	}
	H = e
	dM = aT
	dN = aT
	dO = aT
cq:
	h9 = m.G1
	if h9 == 2 {
		goto cr
	}
	dP = aT
cs:
	ih = m.G1
	if ih == 0 {
		goto ct
	}
	b0 = H
	aV = dM
	b1 = dN
	b2 = dO
cu:
	il = m.G1
	dR = 0
	if base.B2i32(il == dR)|base.B2i32(dP == dR) != 0 {
		goto cv
	}
	aW = aV
cw:
	io = m.G1
	if io == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iA = m.G1
	if iA == 1 {
		f = e
		g = ak
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 5
		goto a
	}
	aY = dT
	goto ae
cp:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 16
	h4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	h6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	H = h5
	dM = h6
	dN = h8
	dO = h7
	goto cq
cy:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = 0
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = b0
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = b1
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	dT = 0
	goto o
cr:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	dP = ig
	goto cs
ct:
	ii = m.G0
	bZ = ii - 16
	m.G0 = bZ
	if H == 0 {
		goto p
	}
	if H&3 != 0 {
		goto p
	}
	al = H + 4
d:
	ij = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	ik = Fn7493(m, ij)
	a = m.M
	b = m.StepsLeft
	b0 = 0
	aV = ik
	b1 = bZ + 15
	b2 = bZ
	goto cu
p:
	switch H {
	case 0:
		al = 20116356
		goto d
	default:
	case 2:
		goto cz
	case 6:
		goto cA
	}
	if H&1 != 0 {
		goto cB
	}
	dQ = 20117852
cC:
	al = dQ
	goto d
cA:
	al = 20116352
	goto d
cz:
	al = 20116348
	goto d
cB:
	dQ = 20116284
	goto cC
cv:
	m.StepsLeft = b - 1
	im = Fn10462(m, aV, b1, 4850)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto cy
	}
	aW = im
	goto cw
cx:
	if aW == 2 {
		b3 = b0
		goto q
	}
	dS = aW + 16
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if ip&32 == 0 {
		b3 = dS
		goto q
	}
	iq = *(*int32)(unsafe.Add(a, uint32(dS)))
	b3 = iq
q:
	m.G0 = b2 + 16
	dT = b3
	goto o
af:
	dU = 0
	iC = m.G1
	if iC == 2 {
		goto cD
	}
	b5 = c
	am = aY
	b6 = dU
cE:
	iK = m.G1
	if iK == 2 {
		goto cF
	}
	b7 = dU
cG:
	iR = m.G1
	if iR == 0 {
		goto cH
	}
	aZ = b5
cI:
	iT = m.G1
	dV = 0
	if base.B2i32(iT == dV)|base.B2i32(b7 == dV) != 0 {
		goto cJ
	}
cK:
	iV = m.G1
	if iV == 0 {
		goto cL
	}
	a0 = aZ
cM:
	iW = m.G1
	if iW == 0 {
		goto cN
	}
	b8 = b6
cO:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(b7 == 1) != 0 {
		goto cP
	}
	dY = a0
cQ:
	i1 = m.G1
	if i1 == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jb = m.G1
	if jb == 1 {
		f = e
		g = aY
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 6
		goto a
	}
	ca = d2
	goto ag
cD:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 12
	iG = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(b4)))
	iI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	b5 = iH
	am = iI
	b6 = iJ
	goto cE
s:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = d1
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = d0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 12
	d2 = 0
	goto r
cF:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	b7 = iQ
	goto cG
cH:
	if am != 0 {
		a0 = b5
		goto cM
	}
	iS = *(*int32)(unsafe.Add(a, _consts[44]))
	aZ = iS
	goto cI
cJ:
	dW = 0
	m.StepsLeft = b - 1
	Fn4959(m, aZ, 16846072, dW)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		dZ = aZ
		d0 = b6
		d1 = dW
		goto s
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	iX = Fn12576(m, am)
	a = m.M
	b = m.StepsLeft
	b8 = iX
	goto cO
cP:
	m.StepsLeft = b - 1
	iZ = Fn9433(m, a0, am, b8)
	a = m.M
	b = m.StepsLeft
	dX = 1
	i0 = m.G1
	if i0 == dX {
		dZ = a0
		d0 = b8
		d1 = dX
		goto s
	}
	dY = iZ
	goto cQ
cR:
	d2 = dY
	goto r
ah:
	d3 = 1
	m.StepsLeft = b - 1
	jd = Fn9433(m, c, 16994912, d3)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == d3 {
		f = e
		g = ca
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 7
		goto a
	}
	cb = jd
	goto ai
aj:
	d4 = 0
	jg = m.G1
	if jg == 2 {
		goto cS
	}
	cd = c
	an = 16783947
	ce = d4
cT:
	jo = m.G1
	if jo == 2 {
		goto cU
	}
	cf = d4
cV:
	jv = m.G1
	if jv == 0 {
		goto cW
	}
	a1 = cd
cX:
	jx = m.G1
	d5 = 0
	if base.B2i32(jx == d5)|base.B2i32(cf == d5) != 0 {
		goto cY
	}
cZ:
	jz = m.G1
	if jz == 0 {
		goto c0
	}
	a2 = a1
c1:
	jA = m.G1
	if jA == 0 {
		goto c2
	}
	cg = ce
c3:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(cf == 1) != 0 {
		goto c4
	}
	d8 = a2
c5:
	jF = m.G1
	if jF == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jP = m.G1
	if jP == 1 {
		f = e
		g = cb
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 8
		goto a
	}
	ci = ec
	goto ak
cS:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 12
	jk = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(cc)))
	jm = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cd = jl
	an = jm
	ce = jn
	goto cT
u:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = eb
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = d9
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ea
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 12
	ec = 0
	goto t
cU:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	cf = ju
	goto cV
cW:
	if an != 0 {
		a2 = cd
		goto c1
	}
	jw = *(*int32)(unsafe.Add(a, _consts[44]))
	a1 = jw
	goto cX
cY:
	d6 = 0
	m.StepsLeft = b - 1
	Fn4959(m, a1, 16846072, d6)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		d9 = a1
		ea = ce
		eb = d6
		goto u
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	jB = Fn12576(m, an)
	a = m.M
	b = m.StepsLeft
	cg = jB
	goto c3
c4:
	m.StepsLeft = b - 1
	jD = Fn9433(m, a2, an, cg)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	jE = m.G1
	if jE == d7 {
		d9 = a2
		ea = cg
		eb = d7
		goto u
	}
	d8 = jD
	goto c5
c6:
	ec = d8
	goto t
al:
	ed = 1
	m.StepsLeft = b - 1
	jR = Fn9433(m, c, 16943540, ed)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == ed {
		f = e
		g = ci
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 9
		goto a
	}
	cj = jR
	goto am
an:
	m.StepsLeft = b - 1
	jU = Fn5431(m, e)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		f = e
		g = cj
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 10
		goto a
	}
	I = jU
	goto ao
ap:
	a3 = cj
	goto aq
ar:
	ee = I >> 1
	ef = ee
	bw = base.I64_extend_i32_s(ee)
	goto au
as:
	m.StepsLeft = b - 1
	oX = Fn7351(m, I)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		f = e
		g = a3
		h = r
		i = c
		j = o
		k = I
		n = p
		l = 11
		goto a
	}
	fm = oX
	goto at
av:
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = bw
	a4 = w + 32
	goto aw
ax:
	eg = 0
	j2 = m.G1
	if j2 == 2 {
		goto c7
	}
	ck = c
	cl = 16781748
	ao = a4
	eh = eg
c8:
	kb = m.G1
	if kb == 2 {
		goto c9
	}
	ei = eg
da:
	ki = m.G1
	if ki == 0 {
		goto db
	}
	cn = eh
dc:
	kk = m.G1
	ej = 0
	if base.B2i32(kk == ej)|base.B2i32(ei == ej) != 0 {
		goto dd
	}
	ek = ao
de:
	kn = m.G1
	if kn == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kx = m.G1
	if kx == 1 {
		f = e
		g = a4
		h = r
		i = c
		j = o
		k = I
		n = bw
		l = 12
		goto a
	}
	em = el
	goto ay
c7:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 16
	j6 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j8 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ck = j7
	cl = j8
	ao = j9
	eh = ka
	goto c8
dg:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = 0
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ck
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cn
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 16
	el = 0
	goto v
c9:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ei = kh
	goto da
db:
	kj = m.G0
	cm = kj - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ao
	cn = cm
	goto dc
dd:
	m.StepsLeft = b - 1
	kl = Fn9272(m, ck, cl, ao)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		goto dg
	}
	ek = kl
	goto de
df:
	m.G0 = cn + 16
	el = ek
	goto v
az:
	en = 1
	eo = 19359324
	goto aA
aC:
	m.StepsLeft = b - 1
	kA = Fn9433(m, c, 16994869, 2)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		f = e
		g = u
		h = co
		i = c
		j = S
		k = s
		n = x
		l = 13
		goto a
	}
	ep = kA
	goto aD
aE:
	kD = *(*int32)(unsafe.Add(a, uint32(s-4)))
	a7 = kD
	goto aF
aG:
	eq = 0
	kF = m.G1
	if kF == 2 {
		goto dh
	}
	cq = c
	ap = a7
	cr = eq
di:
	kN = m.G1
	if kN == 2 {
		goto dj
	}
	cs = eq
dk:
	kU = m.G1
	if kU == 0 {
		goto dl
	}
	a8 = cq
dm:
	kW = m.G1
	er = 0
	if base.B2i32(kW == er)|base.B2i32(cs == er) != 0 {
		goto dn
	}
do:
	kY = m.G1
	if kY == 0 {
		goto dp
	}
	a9 = a8
dq:
	kZ = m.G1
	if kZ == 0 {
		goto dr
	}
	ct = cr
ds:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(cs == 1) != 0 {
		goto dt
	}
	eu = a9
du:
	k4 = m.G1
	if k4 == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	le = m.G1
	if le == 1 {
		f = e
		g = u
		h = a7
		i = c
		j = S
		k = s
		n = x
		l = 14
		goto a
	}
	cv = ey
	goto aH
dh:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 12
	kJ = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(cp)))
	kL = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	cq = kK
	ap = kL
	cr = kM
	goto di
x:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = ex
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ev
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = ew
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 12
	ey = 0
	goto w
dj:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	cs = kT
	goto dk
dl:
	if ap != 0 {
		a9 = cq
		goto dq
	}
	kV = *(*int32)(unsafe.Add(a, _consts[44]))
	a8 = kV
	goto dm
dn:
	es = 0
	m.StepsLeft = b - 1
	Fn4959(m, a8, 16846072, es)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		ev = a8
		ew = cr
		ex = es
		goto x
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	m.StepsLeft = b - 1
	k0 = Fn12576(m, ap)
	a = m.M
	b = m.StepsLeft
	ct = k0
	goto ds
dt:
	m.StepsLeft = b - 1
	k2 = Fn9433(m, a9, ap, ct)
	a = m.M
	b = m.StepsLeft
	et = 1
	k3 = m.G1
	if k3 == et {
		ev = a9
		ew = ct
		ex = et
		goto x
	}
	eu = k2
	goto du
dv:
	ey = eu
	goto w
aI:
	ez = 1
	m.StepsLeft = b - 1
	lg = Fn9433(m, c, 16943540, ez)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == ez {
		f = e
		g = u
		h = cv
		i = c
		j = S
		k = s
		n = x
		l = 15
		goto a
	}
	eA = lg
	goto aJ
aK:
	lj = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = lj
	goto aL
aM:
	m.StepsLeft = b - 1
	ll = m.T0[ba].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		f = e
		g = u
		h = ba
		i = c
		j = S
		k = s
		n = x
		l = 16
		goto a
	}
	A = ll
	goto aN
aO:
	aq = ba
	goto aP
aQ:
	switch aq {
	case 0:
	default:
		cG = aq
		av = A
		bx = x
		goto a9
	case 4:
		eN = aq
		B = A
		goto aY
	}
	ar = base.B2i32(A&1 == 0)
	goto aR
aS:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(d == 17) != 0 {
		goto dw
	}
	eG = A
dx:
	as = eG
	goto aT
dw:
	lr = m.G1
	if lr == 2 {
		goto dy
	}
	bb = A
dz:
	ly = m.G1
	lz = m.G1
	if lz == 2 {
		goto dA
	}
	eB = 0
dB:
	if base.B2i32(ly == 0)|base.B2i32(eB == 0) != 0 {
		goto dC
	}
	eD = bb
dD:
	lI = m.G1
	if lI == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lT = m.G1
	if lT == 1 {
		f = e
		g = u
		h = ar
		i = c
		j = A
		k = s
		n = x
		l = 17
		goto a
	}
	eG = eF
	goto dx
dy:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	bb = lx
	goto dz
dF:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = eC
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	eE = 4
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + eE
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = bb
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + eE
	eF = 0
	goto y
dA:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	eB = lF
	goto dB
dC:
	eC = 0
	m.StepsLeft = b - 1
	lG = Fn7348(m, bb, eC)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dF
	}
	eD = lG
	goto dD
dE:
	eF = eD
	goto y
aU:
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	goto aV
aW:
	eH = 0
	lW = m.G1
	if lW == 2 {
		goto dG
	}
	cw = c
	cx = 16837446
	at = w
	eI = eH
dH:
	l6 = m.G1
	if l6 == 2 {
		goto dI
	}
	eJ = eH
dJ:
	md = m.G1
	if md == 0 {
		goto dK
	}
	cz = eI
dL:
	mf = m.G1
	eK = 0
	if base.B2i32(mf == eK)|base.B2i32(eJ == eK) != 0 {
		goto dM
	}
	eL = at
dN:
	mi = m.G1
	if mi == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ms = m.G1
	if ms == 1 {
		f = e
		g = u
		h = ar
		i = c
		j = as
		k = s
		n = x
		l = 18
		goto a
	}
	cA = eM
	goto aX
dG:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l1 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	l2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	l3 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	cw = l2
	cx = l3
	at = l4
	eI = l5
	goto dH
dP:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = 0
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cw
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cz
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 16
	eM = 0
	goto z
dI:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	eJ = mc
	goto dJ
dK:
	me = m.G0
	cy = me - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = at
	cz = cy
	goto dL
dM:
	m.StepsLeft = b - 1
	mg = Fn9272(m, cw, cx, at)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		goto dP
	}
	eL = mg
	goto dN
dO:
	m.G0 = cz + 16
	eM = eL
	goto z
aZ:
	be = eN
	goto a0
a1:
	eO = B >> 1
	eP = eO
	aC = base.I64_extend_i32_s(eO)
	goto a4
a2:
	m.StepsLeft = b - 1
	oY = Fn7351(m, B)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		f = e
		g = u
		h = be
		i = c
		j = B
		k = s
		n = x
		l = 19
		goto a
	}
	fn = oY
	goto a3
a5:
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aC
	bf = w + 16
	goto a6
a7:
	eQ = 0
	mA = m.G1
	if mA == 2 {
		goto dQ
	}
	cB = c
	cC = 16781748
	au = bf
	eR = eQ
dR:
	mJ = m.G1
	if mJ == 2 {
		goto dS
	}
	eS = eQ
dT:
	mQ = m.G1
	if mQ == 0 {
		goto dU
	}
	cE = eR
dV:
	mS = m.G1
	eT = 0
	if base.B2i32(mS == eT)|base.B2i32(eS == eT) != 0 {
		goto dW
	}
	eU = au
dX:
	mV = m.G1
	if mV == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m5 = m.G1
	if m5 == 1 {
		f = e
		g = u
		h = bf
		i = c
		j = B
		k = s
		n = aC
		l = 20
		goto a
	}
	cF = eV
	goto a8
dQ:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 16
	mE = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(bg)))
	mG = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cB = mF
	cC = mG
	au = mH
	eR = mI
	goto dR
dZ:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = 0
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cB
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cE
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 16
	eV = 0
	goto A
dS:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	eS = mP
	goto dT
dU:
	mR = m.G0
	cD = mR - 16
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = au
	cE = cD
	goto dV
dW:
	m.StepsLeft = b - 1
	mT = Fn9272(m, cB, cC, au)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		goto dZ
	}
	eU = mT
	goto dX
dY:
	m.G0 = cE + 16
	eV = eU
	goto A
ba:
	cH = 0
	m8 = m.G1
	if m8 == 2 {
		goto d0
	}
	bi = av
	bj = cH
	aw = cH
d1:
	ng = m.G1
	if ng == 2 {
		goto d2
	}
	C = cH
d3:
	nn = m.G1
	eW = 0
	if base.B2i32(nn == eW)|base.B2i32(C == eW) != 0 {
		goto d4
	}
	bk = bi
d5:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(C == 1) != 0 {
		goto d6
	}
	v = bk
d7:
	nt = m.G1
	if nt == 0 {
		goto d8
	}
	ax = bj
d9:
	nv = m.G1
	if ax != 0 {
		goto ea
	}
	eY = 1
eb:
	if eY != 0 {
		goto ec
	}
	T = ax
ed:
	nz = m.G1
	if nz == 0 {
		goto ee
	}
	cK = aw
ef:
	nB = m.G1
	if nB|cK == 0 {
		goto eg
	}
	bl = cK
eh:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(C == 3) != 0 {
		goto ei
	}
	bm = T
ej:
	nF = m.G1
	if nF == 0 {
		goto ek
	}
	ay = bm
	cL = bl
el:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(C == 4) != 0 {
		goto em
	}
	az = cL
en:
	nJ = m.G1
	if nJ == 0 {
		goto eo
	}
	cM = ay
ep:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(C == 5) != 0 {
		goto eq
	}
	cN = cM
er:
	nO = m.G1
	if cN != 0 {
		goto es
	}
	e2 = 1
et:
	if e2 == 0 {
		bn = v
		goto g
	}
	e3 = cN
	e4 = az
eu:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(C == 6) != 0 {
		goto ev
	}
	e5 = v
ew:
	bn = e5
g:
	nS = m.G1
	if nS == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	n2 = m.G1
	if n2 == 1 {
		f = e
		g = u
		h = cG
		i = c
		j = av
		k = s
		n = bx
		l = 21
		goto a
	}
	bo = e6
	goto bb
d0:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 12
	nc = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(cI)))
	ne = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bi = nd
	bj = nf
	aw = ne
	goto d1
b:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = N
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = J
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = L
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 12
	e6 = 0
	goto B
d2:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	C = nm
	goto d3
d4:
	cJ = 0
	m.StepsLeft = b - 1
	no = Fn10856(m, bi, 2865, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		J = bi
		K = bj
		L = aw
		N = cJ
		goto b
	}
	bk = no
	goto d5
d6:
	m.StepsLeft = b - 1
	nr = Fn9460(m, bk)
	a = m.M
	b = m.StepsLeft
	eX = 1
	ns = m.G1
	if ns == eX {
		J = bk
		K = bj
		L = aw
		N = eX
		goto b
	}
	v = nr
	goto d7
d8:
	m.StepsLeft = b - 1
	nu = Fn4546(m)
	a = m.M
	b = m.StepsLeft
	ax = nu
	goto d9
ea:
	eY = nv
	goto eb
ec:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(C == 2) != 0 {
		goto ey
	}
	eZ = ax
ez:
	T = eZ
	goto ed
ey:
	m.StepsLeft = b - 1
	nx = Fn4542(m)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		J = v
		K = ax
		L = aw
		N = 2
		goto b
	}
	eZ = nx
	goto ez
ee:
	nA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	cK = base.B2i32(nA != 1)
	goto ef
eg:
	m.StepsLeft = b - 1
	e0 = Fn4481(m, T)
	a = m.M
	b = m.StepsLeft
	e1 = base.B2i32(e0 == 0)
	if e0 == 0 {
		ay = T
		cL = e1
		goto el
	}
	bl = e1
	goto eh
ei:
	m.StepsLeft = b - 1
	nD = Fn9409(m, v)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		J = v
		K = T
		L = bl
		N = 3
		goto b
	}
	bm = nD
	goto ej
ek:
	if bm == 0 {
		e3 = bm
		e4 = bl
		goto eu
	}
	bn = v
	goto g
em:
	m.StepsLeft = b - 1
	nH = Fn4486(m, v)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		J = v
		K = ay
		L = cL
		N = 4
		goto b
	}
	az = nH
	goto en
eo:
	nK = base.B2i32(ay == az)
	if ay == az {
		bn = v
		goto g
	}
	cM = nK
	goto ep
eq:
	m.StepsLeft = b - 1
	nM = Fn9409(m, v)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		J = v
		K = cM
		L = az
		N = 5
		goto b
	}
	cN = nM
	goto er
es:
	e2 = nO
	goto et
ev:
	m.StepsLeft = b - 1
	nQ = Fn9554(m, v)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		J = v
		K = e3
		L = e4
		N = 6
		goto b
	}
	e5 = nQ
	goto ew
ex:
	e6 = bn
	goto B
bc:
	cP = 0
	n4 = m.G1
	if n4 == 2 {
		goto eA
	}
	cR = c
	y = bo
	e7 = cP
eB:
	oc = m.G1
	if oc == 2 {
		goto eC
	}
	cS = cP
eD:
	oj = m.G1
	if oj == 0 {
		goto eE
	}
	e8 = cP
	bp = e7
eF:
	ol = m.G1
	if ol == 0 {
		goto eG
	}
eH:
	on = m.G1
	e9 = 0
	if base.B2i32(on == e9)|base.B2i32(cS == e9) != 0 {
		goto eI
	}
	cU = y
eJ:
	oq = m.G1
	if oq == 0 {
		goto eK
	}
eL:
	cV = cU
eM:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(cS == 1) != 0 {
		goto eN
	}
eO:
	ou = m.G1
	if ou == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	oE = m.G1
	if oE == 1 {
		f = e
		g = u
		h = bo
		i = c
		j = av
		k = s
		n = bx
		l = 22
		goto a
	}
	goto bd
eA:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 12
	n8 = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	oa = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	cR = n9
	y = oa
	e7 = ob
	goto eB
D:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = fc
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cR
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fb
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = bp
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 12
	goto C
eC:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 4
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	cS = oi
	goto eD
eE:
	ok = m.G0
	cT = ok - 16
	m.G0 = cT
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = y
	e8 = base.B2i32(y == 0)
	bp = cT
	goto eF
eG:
	if e8 != 0 {
		goto E
	}
	if y&3 != 0 {
		goto E
	}
	om = *(*int32)(unsafe.Add(a, uint32(y)))
	if om&31 == 5 {
		cV = y
		goto eM
	}
E:
	goto eH
eI:
	m.StepsLeft = b - 1
	oo = Fn7537(m, y, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		fb = y
		fc = 0
		goto D
	}
	cU = oo
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cU
	goto eL
eN:
	m.StepsLeft = b - 1
	os = Fn9521(m, cR, cV)
	a = m.M
	b = m.StepsLeft
	fa = 1
	ot = m.G1
	if ot == fa {
		fb = cV
		fc = fa
		goto D
	}
	goto eO
eP:
	m.G0 = bp + 16
	goto C
be:
	fd = s + 8
	bq = u + 1
	fe = base.B2i32(bq != 13)
	if bq != 13 {
		u = bq
		co = fe
		S = aA
		s = fd
		x = aD
		goto aB
	}
	cY = bq
	cZ = fe
	c0 = fd
	goto bf
bg:
	ff = 1
	m.StepsLeft = b - 1
	oH = Fn9433(m, c, 16942691, ff)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == ff {
		f = e
		g = cY
		h = cZ
		i = c
		j = aA
		k = c0
		n = aD
		l = 23
		goto a
	}
	fg = oH
	goto bh
bj:
	m.G0 = w - -64
	m.StepsLeft = b
	return c1
bk:
	m.StepsLeft = b - 1
	Fn5000(m, aB, 16798746)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		f = aB
		g = br
		h = bs
		i = bt
		j = bu
		k = bv
		n = by
		l = 24
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5510(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, cH, cI, cJ, cK, cL, p, cM, cN, cO, cP, cQ, b, a3, a4, a5 int32
	var J, cR, cS, cT, cU, cV, cW, cX, k, cY, cZ, a6, c0, c1, a7, i int32
	var q, d, ao, K, a8, ap, a9, L, ba, N, bb, O, bc, bd, be, P int32
	var Q, R, aq, S, l, c2, c3, bf, j, r, e, ar, T, bg, as, bh int32
	var U, bi, V, bj, W, bk, bl, bm, X, Y, E, c4, at, c5, au, c6 int32
	var bn, av, c7, aw, ax, Z, c8, bo, bp, c9, bq, s, t, br, ay, bs int32
	var aa, bt, bu, bv, bw, az, bx, ab, da, aA, by, db, ac, aB, bz, dc int32
	var F, aC, dd, de, bA, df, dg, dh, di, bB, dj, bC, dk, bD, bE, dl int32
	var dm, dn, do, dp, bF, dq, dr, aD, ad, ds, dt, du, dv, dw, dx, dy int32
	var bG, dz, dA, bH, dB, bI, dC, dD, dE, dF, dG, dH, dI, dJ, bJ, dK int32
	var dL, dM, dN, dO, aE, aF, dP, bK, dQ, dR, dS, dT, dU, bL, dV, dW int32
	var aG, ae, dX, dY, dZ, d0, d1, d2, d3, bM, d4, d5, bN, d6, bO, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, bP, ef, eg, eh, bQ, ei, ej, aH, bR int32
	var bS, ek, bT, el, bU, bV, bW, bX, aI, em, bY, bZ, b0, aJ, aK, af int32
	var en, b1, eo, ep, b2, eq, b3, b4, n, ag, u, er, b5, v, b6, o int32
	var b7, ah, b8, ai, aL, es, et, eu, ev, ew, ex, b9, ey, f, ez, eA int32
	var eB, eC, eD, eE, eF, ca, eG, cb, eH, eI, cc, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, cd, eU, eV, eW, aj, eX, aM, eY, eZ, ce int32
	var aN, e0, aO, e1, e2, e3, e4, e5, cf, e6, e7, cg, ch, e8, e9, fa int32
	var fb, fc, fd, fe, aP, ff, fg, aQ, ak, h, fh, ci, fi, fj, aR, fk int32
	var aS, fl, aT, fm, cj, fn, fo, ck, cl, fp, fq, fr, fs, ft, fu, cm int32
	var fv, fw, fx, fy, fz, cn, al, aU, fA, aV, fB, fC, fD, fE, fF, co int32
	var fG, fH, aW, aX, fI, fJ, fK, fL, fM, fN, fO, aY, fP, cp, fQ, fR int32
	var aZ, fS, fT, cq, fU, w, fV, cr, cs, fW, fX, fY, fZ, f0, f1, ct int32
	var f2, f3, f4, cu, f5, a0, f6, G, H, f7, f8, f9, x, y, z, A int32
	var ga, gb, gc, gd, ge, gf, B, gg, gh, gi int32
	var gj, g, cv, gk, a1, gl, a2, cw, cx, cy, am, gm, gn, cz, gp, cA int64
	var gq, cB, cC, cD, cE, cF, an, gr, gs, gt, gu, gv, I, C int64
	var cG float64
	D = 0
	cH = m.G1
	if cH == 2 {
		goto u
	}
	b = l0
	a3 = D
	a4 = D
	a5 = D
	J = D
	g = 0
v:
	cR = m.G1
	if cR == 2 {
		goto w
	}
	k = D
x:
	cY = m.G1
	if cY == 0 {
		goto y
	}
	aq = a3
	S = a4
	l = a5
z:
	c2 = m.G1
	if c2|S == 0 {
		goto A
	}
	dk = m.G1
	bD = 0
	if base.B2i32(dk == bD)|base.B2i32(k == bD) != 0 {
		goto B
	}
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	aE = aq
	aF = S
E:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	aH = aE
	bR = aF
	bS = J
I:
	ek = m.G1
	if ek != 0 {
		goto J
	}
	bT = aH + 328
	el = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = bT
	bV = el
K:
	bW = bU
	bX = bS
	aI = bV
L:
	em = m.G1
	if em != 0 {
		goto M
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aI+16))))
	bZ = bY
	b0 = bY & 16384
N:
	aJ = bZ
	aK = bX
	af = b0
f:
	en = m.G1
	if en == 0 {
		goto O
	}
	n = af
	ag = aJ
	u = aK
P:
	er = m.G1
	if er == 0 {
		goto Q
	}
	ai = n
	aL = ag
R:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 2) != 0 {
		goto S
	}
	aM = aL
T:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	aN = aM
V:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(k == 3) != 0 {
		goto W
	}
	an = g
X:
	fz = m.G1
	if fz == 0 {
		goto Y
	}
	al = ai
	aU = aN
Z:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(k == 4) != 0 {
		goto aa
	}
	a0 = aU
ab:
	f6 = m.G1
	if f6 == 0 {
		goto ac
	}
	G = al
	H = a0
	I = an
b:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(k == 5) != 0 {
		goto ad
	}
ae:
	f9 = m.G1
	if f9 == 0 {
		goto af
	}
	m.StepsLeft = c
	return
u:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 28
	cL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gj = *(*int64)(unsafe.Add(a, uint32(p)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = cM
	a3 = cQ
	a4 = cP
	a5 = cN
	J = cO
	g = gj
	goto v
a:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = A
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = C
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 28
	m.StepsLeft = c
	return
w:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	k = cX
	goto x
y:
	cZ = m.G0
	a6 = cZ - 32
	m.G0 = a6
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(b+516))) = 65536
	c1 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c1
	a7 = 0
	i = 2728
	q = 3
	d = -256
	ao = a7
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if K != 0 {
		goto ah
	}
	a8 = i
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = a8
	ap = ao << 3
	if i != K {
		goto aj
	}
	a9 = 0
ak:
	if a9 == 0 {
		goto al
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if L != 0 {
		goto am
	}
	ba = i
an:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = ba
	if L == 0 {
		goto g
	}
	if i == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if N != 0 {
		goto ao
	}
	bb = i
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = bb
	if N == 0 {
		goto h
	}
	if i == N {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if O != 0 {
		goto aq
	}
	bc = i
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = bc
	if O == 0 {
		goto i
	}
	if i == O {
		goto i
	}
	bd = 4
	be = d + 32
	if be != 0 {
		q = q + bd
		d = be
		ao = ao + bd
		goto ag
	}
	R = -1
as:
	*(*int32)(unsafe.Add(a, uint32(b+1332))) = R
	aq = R
	S = base.B2i32(R == -1)
	l = a6
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = a7
	R = P
	goto as
g:
	P = q - 2
	Q = ap + 20124492
	goto c
h:
	P = q - 1
	Q = ap + 20124500
	goto c
i:
	P = q
	Q = d + 20124764
	goto c
ah:
	a8 = K
	goto ai
aj:
	a9 = K
	goto ak
al:
	P = q - 3
	Q = ap + 20124484
	goto c
am:
	ba = L
	goto an
ao:
	bb = N
	goto ap
aq:
	bc = O
	goto ar
A:
	c3 = *(*int32)(unsafe.Add(a, _consts[57]))
	if c3 == -1 {
		goto at
	}
au:
	at = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+84))) = at
	c5 = 32
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(c5)
	au = b + 168
	*(*int32)(unsafe.Add(a, uint32(b+172))) = au
	c6 = 64
	*(*uint16)(unsafe.Add(a, uint32(b+112))) = uint16(c6)
	bn = 256
	av = b + bn
	*(*int32)(unsafe.Add(a, uint32(b+260))) = av
	c7 = 128
	*(*uint16)(unsafe.Add(a, uint32(b+200))) = uint16(c7)
	aw = b + 344
	*(*int32)(unsafe.Add(a, uint32(b+348))) = aw
	*(*uint16)(unsafe.Add(a, uint32(b+288))) = uint16(bn)
	ax = b + 432
	*(*int32)(unsafe.Add(a, uint32(b+436))) = ax
	Z = b + 376
	c8 = 512
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(c8)
	*(*int32)(unsafe.Add(a, uint32(at))) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = av
	*(*int32)(unsafe.Add(a, uint32(aw))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = ax
	bo = *(*int32)(unsafe.Add(a, _consts[58]))
	if bo == 0 {
		goto av
	}
	bw = base.B2i32(b != bo)
	if bw == 0 {
		aJ = bw
		aK = Z
		af = 16384
		goto f
	}
	az = 0
	bx = *(*int32)(unsafe.Add(a, _consts[45]))
	if bx == az {
		goto aw
	}
	ac = bx
	aB = Z
ax:
	if ac != 0 {
		goto ay
	}
az:
	F = ac
	aC = aB
j:
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if dd == 1 {
		goto aA
	}
aB:
	if F == 0 {
		goto aC
	}
	bB = F + 328
aD:
	dj = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dj
aE:
	bW = F
	bX = aC
	aI = bC
	goto L
at:
	bf = 0
	j = 2729
	r = 3
	e = -256
	ar = bf
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	if T != 0 {
		goto aG
	}
	bg = j
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = bg
	as = ar << 3
	if j != T {
		goto aI
	}
	bh = 0
aJ:
	if bh == 0 {
		goto aK
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if U != 0 {
		goto aL
	}
	bi = j
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = bi
	if U == 0 {
		goto k
	}
	if j == U {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	if V != 0 {
		goto aN
	}
	bj = j
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = bj
	if V == 0 {
		goto l
	}
	if j == V {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if W != 0 {
		goto aP
	}
	bk = j
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = bk
	if W == 0 {
		goto m
	}
	if j == W {
		goto m
	}
	bl = 4
	bm = e + 32
	if bm != 0 {
		r = r + bl
		e = bm
		ar = ar + bl
		goto aF
	}
	E = -1
aR:
	*(*int32)(unsafe.Add(a, _consts[57])) = E
	c4 = base.B2i32(E == -1)
	if E == -1 {
		aE = E
		aF = c4
		goto E
	}
	goto au
d:
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = bf
	E = X
	goto aR
k:
	X = r - 2
	Y = as + 20124492
	goto d
l:
	X = r - 1
	Y = as + 20124500
	goto d
m:
	X = r
	Y = e + 20124764
	goto d
aG:
	bg = T
	goto aH
aI:
	bh = T
	goto aJ
aK:
	X = r - 3
	Y = as + 20124484
	goto d
aL:
	bi = U
	goto aM
aN:
	bj = V
	goto aO
aP:
	bk = W
	goto aQ
av:
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if bp == 0 {
		goto aS
	}
	bu = bp
	bv = Z
aT:
	*(*int64)(unsafe.Add(a, _consts[61])) = 1125899909464064
	aJ = bu
	aK = bv
	af = 16384
	goto f
aS:
	c9 = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(c9)
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = bq
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(bq)
	s = -60
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = s + 65
	if uint32(t) < 9 {
		ay = 1
		goto n
	}
	if uint32(t) < 17 {
		ay = 2
		goto n
	}
	if 32 < uint32(t) {
		goto aV
	}
	br = 3
aW:
	ay = br
n:
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[64]))) = uint8(ay)
	if uint32(t) < 8 {
		aa = 1
		goto o
	}
	if uint32(t) < 16 {
		aa = 2
		goto o
	}
	if 31 < uint32(t) {
		goto aX
	}
	bs = 3
aY:
	aa = bs
o:
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[65]))) = uint8(aa)
	bt = s + 2
	if bt != 0 {
		s = bt
		goto aU
	}
	bu = aa
	bv = s + 20112034
	goto aT
aV:
	br = 4
	goto aW
aX:
	bs = 4
	goto aY
aw:
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	da = base.B2i32(ab == 0)
	if ab == 0 {
		F = az
		aC = da
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	by = base.B2i32(aA == 0)
	if aA == 0 {
		F = az
		aC = by
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	ac = db
	aB = by
	goto ax
ay:
	bz = *(*int32)(unsafe.Add(a, _consts[48]))
	dc = base.B2i32(bz == 0)
	if bz == 0 {
		aH = ac
		bR = dc
		bS = aB
		goto I
	}
	goto az
aA:
	de = *(*int32)(unsafe.Add(a, _consts[66]))
	bA = de + 616
	df = *(*int32)(unsafe.Add(a, uint32(bA)))
	if df != 0 {
		bB = bA
		goto aD
	}
	goto aB
aC:
	dg = *(*int32)(unsafe.Add(a, _consts[66]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+32)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+328)))
	bC = di
	goto aE
B:
	bE = 0
	dl = m.G1
	if dl == 2 {
		goto aZ
	}
	aD = 16938093
	ad = bE
a0:
	ds = m.G1
	if ds == 2 {
		goto a1
	}
	bG = bE
a2:
	dz = m.G1
	if dz == 0 {
		goto a3
	}
a4:
	dB = m.G1
	bI = 0
	if base.B2i32(dB == bI)|base.B2i32(bG == bI) != 0 {
		goto a5
	}
a6:
	dD = m.G1
	if dD == 0 {
		goto a7
	}
a8:
	dN = m.G1
	if dN == 1 {
		x = aq
		y = S
		z = J
		C = g
		A = 0
		goto a
	}
	goto C
aZ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bF)))
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aD = dq
	ad = dr
	goto a0
a9:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aD
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = ad
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	goto a8
a1:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bG = dy
	goto a2
a3:
	dA = m.G0
	bH = dA - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = ad
	goto a4
a5:
	m.StepsLeft = c - 1
	Fn4987(m, aD, ad)
	a = m.M
	c = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto a9
	}
	goto a6
a7:
	m.StepsLeft = c - 1
	Fn4990(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bK = 0
	dQ = m.G1
	if dQ == 2 {
		goto ba
	}
	aG = 16885793
	ae = bK
bb:
	dX = m.G1
	if dX == 2 {
		goto bc
	}
	bM = bK
bd:
	d4 = m.G1
	if d4 == 0 {
		goto be
	}
bf:
	d6 = m.G1
	bO = 0
	if base.B2i32(d6 == bO)|base.B2i32(bM == bO) != 0 {
		goto bg
	}
bh:
	d8 = m.G1
	if d8 == 0 {
		goto bi
	}
bj:
	bQ = 1
	ei = m.G1
	if ei == bQ {
		x = aE
		y = aF
		z = J
		C = g
		A = bQ
		goto a
	}
	goto G
ba:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bL)))
	dW = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	aG = dV
	ae = dW
	goto bb
bk:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aG
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = ae
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	goto bj
bc:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bM = d3
	goto bd
be:
	d5 = m.G0
	bN = d5 - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = ae
	goto bf
bg:
	m.StepsLeft = c - 1
	Fn4987(m, aG, ae)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto bk
	}
	goto bh
bi:
	m.StepsLeft = c - 1
	Fn4990(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bU = bR
	bV = aH
	goto K
M:
	bZ = bW
	b0 = aI
	goto N
O:
	b1 = b + 16
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	ep = eo&49151 | af
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(ep)
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b+1328))) = b2
	*(*int32)(unsafe.Add(a, uint32(b+524))) = b2
	eq = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b+488))) = 2147483648500
	b3 = b + 496
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b3))) = cv
	*(*int64)(unsafe.Add(a, uint32(b+480))) = cv
	*(*int32)(unsafe.Add(a, uint32(b+812))) = eq
	m.StepsLeft = c - 1
	b4 = Fn12590(m, 2004)
	a = m.M
	c = m.StepsLeft
	n = b4
	ag = b3
	u = base.B2i32(b4 == 0)
	goto P
Q:
	if u != 0 {
		G = n
		H = ag
		I = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	b5 = b + 484
	*(*int32)(unsafe.Add(a, uint32(b5))) = n
	*(*int32)(unsafe.Add(a, uint32(n+2000))) = 0
	m.StepsLeft = c - 1
	v = Fn12590(m, 2004)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		G = n
		H = v
		I = g
		goto b
	}
	b6 = b + 496
	*(*int32)(unsafe.Add(a, uint32(b6))) = 2
	*(*int32)(unsafe.Add(a, uint32(b5))) = v
	*(*int32)(unsafe.Add(a, uint32(v+2000))) = n
	m.StepsLeft = c - 1
	o = Fn12590(m, 2004)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		G = o
		H = v
		I = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = 3
	b7 = b + 484
	*(*int32)(unsafe.Add(a, uint32(b7))) = o
	*(*int32)(unsafe.Add(a, uint32(o+2000))) = v
	m.StepsLeft = c - 1
	ah = Fn12590(m, 2004)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		G = o
		H = ah
		I = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b+496))) = 17179869188
	*(*int32)(unsafe.Add(a, uint32(b7))) = ah
	b8 = ah + 2000
	*(*int32)(unsafe.Add(a, uint32(b8))) = o
	ai = o
	aL = b8
	goto R
S:
	et = m.G1
	if et == 2 {
		goto bl
	}
	f = l
	a1 = 0
bm:
	ez = m.G1
	if ez == 2 {
		goto bn
	}
	ca = 0
bo:
	eG = m.G1
	if eG != 0 {
		goto bp
	}
	cb = 0
bq:
	eH = m.G1
	if eH == 0 {
		goto br
	}
bs:
	eI = m.G1
	cc = 0
	if base.B2i32(eI == cc)|base.B2i32(ca == cc) != 0 {
		goto bt
	}
	a2 = a1
bu:
	eK = m.G1
	if eK == 0 {
		goto bv
	}
bw:
	eM = m.G1
	if eM == 0 {
		goto bx
	}
by:
	eN = m.G1
	if eN == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eX = m.G1
	if eX == 1 {
		x = ai
		y = aL
		z = u
		C = g
		A = 2
		goto a
	}
	aM = aj
	goto T
bl:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(b9)))
	gk = *(*int64)(unsafe.Add(a, uint32(b9)+4))
	f = ey
	a1 = gk
	goto bm
bA:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = f
	*(*int64)(unsafe.Add(a, uint32(cd)+4)) = a1
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 12
	aj = 0
	goto e
bn:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	ca = eF
	goto bo
bp:
	cb = 1
	goto bq
br:
	switch cb {
	case 0:
	case 1:
		goto bw
	default:
		goto by
	}
	goto bs
bt:
	m.StepsLeft = c - 1
	gl = Fn12294(m)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bA
	}
	a2 = gl
	goto bu
bv:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cw
	cx = 1000000000
	cy = base.I64_div_u_s(a2, cx)
	*(*int64)(unsafe.Add(a, uint32(f))) = cy
	eL = base.I32_div_u_s(base.I32_wrap_i64(a2-cy*cx), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(eL)
	aj = 0
	goto e
bx:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(f))) = am
	aj = 0
	goto e
bz:
	*(*int32)(unsafe.Add(a, _consts[16])) = 28
	aj = -1
	goto e
U:
	if aM != 0 {
		goto bB
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gm = *(*int64)(unsafe.Add(a, uint32(l)))
	cG = base.F64_add(base.F64_mul(base.F64_convert_i32_s(eZ*1000), float64(1e-09)), base.F64_convert_i64_s(gm))
bC:
	ce = b + 600
	*(*float64)(unsafe.Add(a, uint32(ce))) = cG
	aN = ce
	goto V
bB:
	cG = float64(0)
	goto bC
W:
	aO = 0
	e1 = m.G1
	if e1 == 2 {
		goto bD
	}
	cg = aO
	ch = aO
bE:
	e8 = m.G1
	if e8 == 2 {
		goto bF
	}
	aP = aO
bG:
	ff = m.G1
	if ff == 0 {
		goto bH
	}
	ak = cg
	h = ch
bI:
	fh = m.G1
	ci = 0
	if base.B2i32(fh == ci)|base.B2i32(aP == ci) != 0 {
		goto bJ
	}
	aR = ak
bK:
	fk = m.G1
	if fk != 0 {
		goto bL
	}
	aS = base.B2i32(aR == 0)
bM:
	fl = m.G1
	if fl == 0 {
		goto bN
	}
	aT = aS
bO:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aP == 1) != 0 {
		goto bP
	}
p:
	fo = m.G1
	if fo == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fy = m.G1
	if fy == 1 {
		x = ai
		y = aN
		z = u
		C = g
		A = 3
		goto a
	}
	an = cF
	goto X
bD:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 8
	e5 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = e7
	ch = e6
	goto bE
r:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = cl
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = h
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ck
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 8
	cF = 0
	goto q
bF:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aP = fe
	goto bG
bH:
	fg = m.G0
	aQ = fg - 32
	m.G0 = aQ
	ak = aQ + 16
	h = aQ
	goto bI
bJ:
	m.StepsLeft = c - 1
	fi = Fn12331(m, 20056096, ak)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		ck = ak
		cl = 0
		goto r
	}
	aR = fi
	goto bK
bL:
	aS = aR
	goto bM
bN:
	if aS != 0 {
		goto p
	}
	aT = h + 16
	goto bO
bP:
	m.StepsLeft = c - 1
	Fn10219(m, aT)
	a = m.M
	c = m.StepsLeft
	cj = 1
	fn = m.G1
	if fn == cj {
		ck = aT
		cl = cj
		goto r
	}
	goto p
bQ:
	gn = *(*int64)(unsafe.Add(a, uint32(h)+16))
	cz = 0
	m.StepsLeft = c - 1
	Fn12614(m, h, gn, cz, 1000000000, cz)
	a = m.M
	c = m.StepsLeft
	gp = int64(*(*int32)(unsafe.Add(a, uint32(h)+24)))
	cA = *(*int64)(unsafe.Add(a, uint32(h)))
	gq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + 32
	cB = gp + cA
	cC = -1
	if uint64(cB) < uint64(cA) {
		goto bR
	}
	cD = cB
bS:
	if gq != 0 {
		goto bT
	}
	cE = cD
bU:
	cF = cE
	goto q
bR:
	cD = cC
	goto bS
bT:
	cE = cC
	goto bU
Y:
	*(*int32)(unsafe.Add(a, uint32(b+588))) = 4096
	cn = b + 608
	*(*int64)(unsafe.Add(a, uint32(cn))) = an
	al = b + 556
	aU = cn
	goto Z
aa:
	aV = 0
	fB = m.G1
	if fB == 2 {
		goto bV
	}
	aW = aV
	aX = aV
bW:
	fI = m.G1
	if fI == 2 {
		goto bX
	}
	aY = aV
bY:
	fP = m.G1
	cp = 0
	if base.B2i32(fP == cp)|base.B2i32(aY == cp) != 0 {
		goto bZ
	}
	aZ = aX
b0:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(aY == 1) != 0 {
		goto b1
	}
	w = aW
b2:
	fV = m.G1
	if fV == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f5 = m.G1
	if f5 == 1 {
		x = al
		y = aU
		z = u
		C = an
		A = 4
		goto a
	}
	a0 = cu
	goto ab
bV:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(co)))
	fH = *(*int32)(unsafe.Add(a, uint32(co)+4))
	aW = fG
	aX = fH
	goto bW
t:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cs
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aW
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cr
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	cu = 0
	goto s
bX:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aY = fO
	goto bY
bZ:
	m.StepsLeft = c - 1
	fQ = Fn5695(m, 48)
	a = m.M
	c = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		cr = aX
		cs = 0
		goto t
	}
	aZ = fQ
	goto b0
b1:
	m.StepsLeft = c - 1
	fT = Fn5695(m, 24)
	a = m.M
	c = m.StepsLeft
	cq = 1
	fU = m.G1
	if fU == cq {
		cr = aZ
		cs = cq
		goto t
	}
	w = fT
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aZ
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 19474032
	*(*int64)(unsafe.Add(a, uint32(w))) = 770
	cu = w
	goto s
ac:
	*(*int32)(unsafe.Add(a, uint32(al))) = a0
	gr = int64(*(*uint32)(unsafe.Add(a, uint32(b+616))))
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(b+620))))
	gt = int64(*(*uint32)(unsafe.Add(a, uint32(b+628))))
	gu = *(*int64)(unsafe.Add(a, uint32(b+720)))
	gv = *(*int64)(unsafe.Add(a, uint32(b+744)))
	*(*int64)(unsafe.Add(a, uint32(b+1392))) = gv
	*(*int64)(unsafe.Add(a, uint32(b+1384))) = gu
	*(*int64)(unsafe.Add(a, uint32(b+1376))) = gt
	*(*int64)(unsafe.Add(a, uint32(b+1368))) = gs
	*(*int64)(unsafe.Add(a, uint32(b+1360))) = gr
	m.G0 = l + 32
	m.StepsLeft = c
	return
ad:
	m.StepsLeft = c - 1
	Fn5507(m)
	a = m.M
	c = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		x = G
		y = H
		z = u
		C = I
		A = 5
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5788(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cI, cJ, cK, cL, cM, w, cN, cO, cP, cQ, cR, c, a4, ax, C int32
	var a5, cS, cT, cU, cV, cW, cX, cY, d, cZ, c0, a6, c1, K, x, c2 int32
	var a7, a8, ay, c3, a9, az, c4, c5, c6, c7, c8, ba, c9, da, bb, bc int32
	var db, dc, dd, de, df, dg, dh, aA, di, dj, aB, L, q, dk, bd, dl int32
	var dm, aC, dn, aD, do, aE, dp, be, dq, dr, bf, bg, ds, dt, du, dv int32
	var dw, dx, bh, dy, dz, dA, dB, dC, bi, bj, aF, dD, bk, dE, D, E int32
	var dF, bl, dG, dH, dI, dJ, dK, dL, bm, dM, p, dN, dO, dP, dQ, dR int32
	var dS, dT, bn, dU, bo, dV, dW, bp, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, bq, d8, d9, ea, N, br, eb, O, ec, ed, bs, aG, bt int32
	var bu, bv, bw, ee, aH, ef, u, v, eg, eh, ei, ej, P, ek, el, Q int32
	var em, bx, by, aI, en, aJ, eo, ep, eq, er, es, bz, et, eu, bA, bB int32
	var ev, ew, ex, ey, ez, eA, eB, aK, eC, eD, aL, R, r, eE, bC, eF int32
	var eG, aM, eH, aN, eI, aO, eJ, bD, eK, eL, bE, bF, eM, eN, eO, eP int32
	var eQ, eR, bG, eS, eT, eU, eV, S, eW, eX, eY, eZ, T, e0, bH, e1 int32
	var e2, e3, bI, e4, aP, bJ, bK, U, aQ, e5, aR, e6, e7, e8, e9, fa int32
	var bL, fb, fc, bM, bN, fd, fe, ff, fg, fh, fi, fj, aS, fk, fl, aT int32
	var V, s, fm, bO, fn, fo, aU, fp, aV, fq, aW, fr, bP, fs, ft, bQ int32
	var bR, fu, fv, fw, fx, fy, fz, bS, fA, fB, fC, fD, fE, bT, fF, aX int32
	var fG, bU, bV, W, k, fH, F, X, fI, fJ, bW, fK, Y, bX, bY, fL int32
	var fM, fN, fO, fP, fQ, bZ, fR, Z, aa, fS, ab, fT, fU, fV, fW, fX int32
	var b0, fY, b1, fZ, ac, ad, f0, ae, f1, f2, f3, f4, f5, b2, f6, b3 int32
	var f7, af, ag, f8, ah, f9, ga, gb, gc, gd, b4, ge, b5, gf, G, ai int32
	var gg, aj, gh, gi, gj, gk, gl, A, gm, gn, aY, ak, gp, gq, gr, al int32
	var y, gs, gt, gu, b6, gv, am, gw, gx, gy, b7, gz, an, gA, gB, gC int32
	var b8, gD, ao, gE, gF, gG, b9, gH, ap, gI, gJ, gK, aq, ar, gL, gM int32
	var gN, e, f, g, h, gO, gP, gQ, gR, gS, gT, z, gU, gV, gW int32
	var ca, gX, gY, H, o, gZ, cb, g0, cc, g1, cd, ce, cf, cg, ch, aZ int64
	var I, g2, a0, g3, a1, ci, cj, ck, as, g4, a2, cl, at, J, g5, cm int64
	var g6, cn, g7, co, cp, cq, cr, cs, ct, t, g8, cu, g9, cv, ha, cw int64
	var cx, cy, cz, cA, au, cB, a3, cC, cD, cE, av, aw, cF, cG, cH, l int64
	var n, i, j int64
	_, _, _, _, _, _ = fM, fU, f2, ga, gi, gJ
	B = 0
	ca = 0
	cI = m.G1
	if cI == 2 {
		goto u
	}
	c = l0
	a4 = B
	ax = B
	H = ca
	C = B
	o = ca
	a5 = B
v:
	cS = m.G1
	if cS == 2 {
		goto w
	}
	d = B
x:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
	K = a4
	x = a5
z:
	c2 = m.G1
	if c2 == 0 {
		goto A
	}
	ay = K
B:
	c3 = m.G1
	a9 = 0
	if base.B2i32(c3 == a9)|base.B2i32(d == a9) != 0 {
		goto C
	}
	aZ = H
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	bj = ay
F:
	aF = bj
	I = aZ
e:
	dD = m.G1
	if dD == 0 {
		goto G
	}
	D = aF
	E = ax
H:
	dF = m.G1
	if E != 0 {
		goto I
	}
	bl = 1
J:
	if bl != 0 {
		goto K
	}
	bv = E
	at = I
	bw = C
L:
	ee = m.G1
	if ee == 0 {
		goto M
	}
	u = bv
	v = bw
N:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
P:
	ei = m.G1
	if ei == 0 {
		goto Q
	}
	P = D
R:
	ek = m.G1
	if ek == 0 {
		goto S
	}
	Q = P
	J = at
T:
	em = m.G1
	if em == 0 {
		goto U
	}
	aI = Q
V:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 3) != 0 {
		goto W
	}
	ct = J
X:
	S = aI
	t = ct
f:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
Z:
	eY = m.G1
	if eY == 0 {
		goto aa
	}
	T = S
ab:
	e0 = m.G1
	if T != 0 {
		goto ac
	}
	bH = 1
ad:
	if bH != 0 {
		goto ae
	}
af:
	e3 = m.G1
	if e3 == 0 {
		goto ag
	}
	U = T
	aQ = v
ah:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
	au = o
aj:
	fE = m.G1
	if fE == 0 {
		goto ak
	}
	bU = U
	cG = t
	bV = aQ
	cH = au
al:
	W = bU
	l = cG
	k = bV
	n = cH
c:
	fH = m.G1
	if fH == 0 {
		goto am
	}
	F = W
	X = u
an:
	fI = m.G1
	fJ = m.G1
	if fJ != 0 {
		goto ao
	}
	if X != 0 {
		al = F
		y = X
		goto ap
	}
	bW = c + 88
	fK = *(*int32)(unsafe.Add(a, uint32(bW)))
	Y = bW
	bX = base.B2i32(fK == 0)
aq:
	if bX != 0 {
		goto ar
	}
	bY = 1
as:
	if bY != 0 {
		goto g
	}
at:
	fQ = m.G1
	if fQ == 0 {
		goto au
	}
	Z = F
	aa = Y
av:
	fS = m.G1
	if fS == 0 {
		goto aw
	}
	ab = aa
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 8) != 0 {
		goto ax
	}
ay:
	fW = m.G1
	if fW == 0 {
		goto az
	}
aA:
	b0 = ab
aB:
	fY = m.G1
	if fY == 0 {
		goto aC
	}
	ac = Z
	ad = b0
aD:
	f0 = m.G1
	if f0 == 0 {
		goto aE
	}
	ae = ad
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(d == 9) != 0 {
		goto aF
	}
aG:
	f4 = m.G1
	if f4 == 0 {
		goto aH
	}
aI:
	b2 = ae
aJ:
	f6 = m.G1
	if f6 == 0 {
		goto aK
	}
	af = ac
	ag = b2
aL:
	f8 = m.G1
	if f8 == 0 {
		goto aM
	}
	ah = ag
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 10) != 0 {
		goto aN
	}
aO:
	gc = m.G1
	if gc == 0 {
		goto aP
	}
aQ:
	b4 = ah
aR:
	ge = m.G1
	if ge == 0 {
		goto aS
	}
	G = af
	ai = b4
aT:
	gg = m.G1
	if gg == 0 {
		goto aU
	}
	aj = ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 11) != 0 {
		goto aV
	}
aW:
	gk = m.G1
	if gk == 0 {
		goto aX
	}
aY:
	A = aj
aZ:
	gm = m.G1
	if gm == 0 {
		goto a0
	}
	ak = G
a1:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(d == 12) != 0 {
		goto a2
	}
a3:
	gr = m.G1
	if gr == 0 {
		aq = ak
		ar = A
		goto d
	}
	al = ak
	y = A
ap:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 13) != 0 {
		goto a4
	}
	b6 = al
a5:
	gv = m.G1
	if gv != 0 {
		goto a6
	}
	am = c + 112
a7:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(d == 14) != 0 {
		goto a8
	}
	b7 = am
a9:
	gz = m.G1
	if gz != 0 {
		goto ba
	}
	an = c + 200
bb:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 15) != 0 {
		goto bc
	}
	b8 = an
bd:
	gD = m.G1
	if gD != 0 {
		goto be
	}
	ao = c + 288
bf:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 16) != 0 {
		goto bg
	}
	b9 = ao
bh:
	gH = m.G1
	if gH != 0 {
		goto bi
	}
	ap = c + 376
bj:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(d == 17) != 0 {
		goto bk
	}
bl:
	aq = ap
	ar = y
d:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 18) != 0 {
		goto bm
	}
bn:
	gN = m.G1
	if gN == 0 {
		goto bo
	}
bp:
	m.StepsLeft = b
	return
u:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 36
	cM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gX = *(*int64)(unsafe.Add(a, uint32(w)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gY = *(*int64)(unsafe.Add(a, uint32(w)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = cN
	a4 = cR
	ax = cO
	H = gX
	C = cP
	o = gY
	a5 = cQ
	goto v
a:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = h
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = j
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 36
	m.StepsLeft = b
	return
w:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	d = cY
	goto x
y:
	c0 = m.G0
	a6 = c0 - 32
	m.G0 = a6
	c1 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	K = base.B2i32(c1 == 0)
	x = a6
	goto z
A:
	if K != 0 {
		aF = K
		I = H
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+572)))
	a8 = base.B2i32(a7 == 0)
	if a7 == 0 {
		aF = a8
		I = H
		goto e
	}
	ay = a8
	goto B
C:
	az = 0
	c4 = m.G1
	if c4 == 2 {
		goto bq
	}
	bb = az
	bc = az
br:
	db = m.G1
	if db == 2 {
		goto bs
	}
	aA = az
bt:
	di = m.G1
	if di == 0 {
		goto bu
	}
	L = bb
	q = bc
bv:
	dk = m.G1
	bd = 0
	if base.B2i32(dk == bd)|base.B2i32(aA == bd) != 0 {
		goto bw
	}
	aC = L
bx:
	dn = m.G1
	if dn != 0 {
		goto by
	}
	aD = base.B2i32(aC == 0)
bz:
	do = m.G1
	if do == 0 {
		goto bA
	}
	aE = aD
bB:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aA == 1) != 0 {
		goto bC
	}
l:
	dr = m.G1
	if dr == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dB = m.G1
	if dB == 1 {
		e = ay
		f = ax
		i = H
		g = C
		j = o
		h = 0
		goto a
	}
	aZ = ch
	goto D
bq:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	da = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = da
	bc = c9
	goto br
n:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bg
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = q
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	ch = 0
	goto m
bs:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aA = dh
	goto bt
bu:
	dj = m.G0
	aB = dj - 32
	m.G0 = aB
	L = aB + 16
	q = aB
	goto bv
bw:
	m.StepsLeft = b - 1
	dl = Fn12331(m, 20056096, L)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		bf = L
		bg = 0
		goto n
	}
	aC = dl
	goto bx
by:
	aD = aC
	goto bz
bA:
	if aD != 0 {
		goto l
	}
	aE = q + 16
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn10219(m, aE)
	a = m.M
	b = m.StepsLeft
	be = 1
	dq = m.G1
	if dq == be {
		bf = aE
		bg = be
		goto n
	}
	goto l
bD:
	gZ = *(*int64)(unsafe.Add(a, uint32(q)+16))
	cb = 0
	m.StepsLeft = b - 1
	Fn12614(m, q, gZ, cb, 1000000000, cb)
	a = m.M
	b = m.StepsLeft
	g0 = int64(*(*int32)(unsafe.Add(a, uint32(q)+24)))
	cc = *(*int64)(unsafe.Add(a, uint32(q)))
	g1 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + 32
	cd = g0 + cc
	ce = -1
	if uint64(cd) < uint64(cc) {
		goto bE
	}
	cf = cd
bF:
	if g1 != 0 {
		goto bG
	}
	cg = cf
bH:
	ch = cg
	goto m
bE:
	cf = ce
	goto bF
bG:
	cg = ce
	goto bH
E:
	*(*int64)(unsafe.Add(a, uint32(c+664))) = 0
	bi = c + 704
	*(*int64)(unsafe.Add(a, uint32(bi))) = aZ
	bj = bi
	goto F
G:
	bk = c + 17
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	D = bk
	E = base.B2i32(dE&64 == 0)
	goto H
I:
	bl = dF
	goto J
K:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 1) != 0 {
		goto bI
	}
	O = E
bJ:
	ec = m.G1
	if ec == 0 {
		goto bK
	}
	bt = O
	cl = I
	bu = C
bL:
	bv = bt
	at = cl
	bw = bu
	goto L
bI:
	dH = m.G1
	if dH == 2 {
		goto bM
	}
	p = x
	a0 = 0
bN:
	dN = m.G1
	if dN == 2 {
		goto bO
	}
	bn = 0
bP:
	dU = m.G1
	if dU != 0 {
		goto bQ
	}
	bo = 0
bR:
	dV = m.G1
	if dV == 0 {
		goto bS
	}
bT:
	dW = m.G1
	bp = 0
	if base.B2i32(dW == bp)|base.B2i32(bn == bp) != 0 {
		goto bU
	}
	a1 = a0
bV:
	dY = m.G1
	if dY == 0 {
		goto bW
	}
bX:
	d0 = m.G1
	if d0 == 0 {
		goto bY
	}
bZ:
	d1 = m.G1
	if d1 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = 1
	eb = m.G1
	if eb == br {
		e = D
		f = E
		i = I
		g = C
		j = o
		h = br
		goto a
	}
	O = N
	goto bJ
bM:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bm)))
	g2 = *(*int64)(unsafe.Add(a, uint32(bm)+4))
	p = dM
	a0 = g2
	goto bN
b1:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = p
	*(*int64)(unsafe.Add(a, uint32(bq)+4)) = a0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	N = 0
	goto b
bO:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bn = dT
	goto bP
bQ:
	bo = 1
	goto bR
bS:
	switch bo {
	case 0:
	case 1:
		goto bX
	default:
		goto bZ
	}
	goto bT
bU:
	m.StepsLeft = b - 1
	g3 = Fn12294(m)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto b1
	}
	a1 = g3
	goto bV
bW:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ci
	cj = 1000000000
	ck = base.I64_div_u_s(a1, cj)
	*(*int64)(unsafe.Add(a, uint32(p))) = ck
	dZ = base.I32_div_u_s(base.I32_wrap_i64(a1-ck*cj), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(dZ)
	N = 0
	goto b
bY:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(p))) = as
	N = 0
	goto b
b0:
	*(*int32)(unsafe.Add(a, _consts[16])) = 28
	N = -1
	goto b
bK:
	ed = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(x)))
	if O != 0 {
		goto b2
	}
	a2 = g4
b3:
	*(*int64)(unsafe.Add(a, uint32(c+752))) = a2
	bs = ed * 1000
	if O != 0 {
		goto b4
	}
	aG = bs
b5:
	*(*int32)(unsafe.Add(a, uint32(c+760))) = aG
	bt = aG
	cl = a2
	bu = bs
	goto bL
b2:
	a2 = 0
	goto b3
b4:
	aG = 0
	goto b5
M:
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = aH
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	u = ef
	v = aH
	goto N
O:
	m.StepsLeft = b - 1
	Fn5792(m, c)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		e = D
		f = u
		i = at
		g = v
		j = o
		h = 2
		goto a
	}
	goto P
Q:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	P = base.B2i32(ej&1 == 0)
	goto R
S:
	if P != 0 {
		W = P
		l = at
		k = v
		n = o
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+560)))
	Q = base.B2i32(el == 0)
	J = 0
	goto T
U:
	if Q != 0 {
		S = Q
		t = J
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+572)))
	by = base.B2i32(bx == 0)
	if bx == 0 {
		S = by
		t = J
		goto f
	}
	aI = by
	goto V
W:
	aJ = 0
	eo = m.G1
	if eo == 2 {
		goto b6
	}
	bA = aJ
	bB = aJ
b7:
	ev = m.G1
	if ev == 2 {
		goto b8
	}
	aK = aJ
b9:
	eC = m.G1
	if eC == 0 {
		goto ca
	}
	R = bA
	r = bB
cb:
	eE = m.G1
	bC = 0
	if base.B2i32(eE == bC)|base.B2i32(aK == bC) != 0 {
		goto cc
	}
	aM = R
cd:
	eH = m.G1
	if eH != 0 {
		goto ce
	}
	aN = base.B2i32(aM == 0)
cf:
	eI = m.G1
	if eI == 0 {
		goto cg
	}
	aO = aN
ch:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aK == 1) != 0 {
		goto ci
	}
o:
	eL = m.G1
	if eL == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eV = m.G1
	if eV == 1 {
		e = aI
		f = u
		i = J
		g = v
		j = o
		h = 3
		goto a
	}
	ct = cs
	goto X
b6:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	eu = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = eu
	bB = et
	goto b7
q:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bF
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = r
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bE
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	cs = 0
	goto p
b8:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aK = eB
	goto b9
ca:
	eD = m.G0
	aL = eD - 32
	m.G0 = aL
	R = aL + 16
	r = aL
	goto cb
cc:
	m.StepsLeft = b - 1
	eF = Fn12331(m, 20056096, R)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bE = R
		bF = 0
		goto q
	}
	aM = eF
	goto cd
ce:
	aN = aM
	goto cf
cg:
	if aN != 0 {
		goto o
	}
	aO = r + 16
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn10219(m, aO)
	a = m.M
	b = m.StepsLeft
	bD = 1
	eK = m.G1
	if eK == bD {
		bE = aO
		bF = bD
		goto q
	}
	goto o
cj:
	g5 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	cm = 0
	m.StepsLeft = b - 1
	Fn12614(m, r, g5, cm, 1000000000, cm)
	a = m.M
	b = m.StepsLeft
	g6 = int64(*(*int32)(unsafe.Add(a, uint32(r)+24)))
	cn = *(*int64)(unsafe.Add(a, uint32(r)))
	g7 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + 32
	co = g6 + cn
	cp = -1
	if uint64(co) < uint64(cn) {
		goto ck
	}
	cq = co
cl:
	if g7 != 0 {
		goto cm
	}
	cr = cq
cn:
	cs = cr
	goto p
ck:
	cq = cp
	goto cl
cm:
	cr = cp
	goto cn
Y:
	m.StepsLeft = b - 1
	Fn5793(m, c)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		e = S
		f = u
		i = t
		g = v
		j = o
		h = 4
		goto a
	}
	goto Z
aa:
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	T = eZ
	goto ab
ac:
	bH = e0
	goto ad
ae:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 5) != 0 {
		goto co
	}
cp:
	goto af
co:
	m.StepsLeft = b - 1
	Fn5794(m, c)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		e = T
		f = u
		i = t
		g = v
		j = o
		h = 5
		goto a
	}
	goto cp
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(c+560)))
	e4 = base.B2i32(bI == 0)
	if bI == 0 {
		W = e4
		l = t
		k = v
		n = o
		goto c
	}
	aP = c + 572
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bK = base.B2i32(bJ == 0)
	if bJ == 0 {
		W = aP
		l = t
		k = bK
		n = o
		goto c
	}
	U = aP
	aQ = bK
	goto ah
ai:
	aR = 0
	e6 = m.G1
	if e6 == 2 {
		goto cq
	}
	bM = aR
	bN = aR
cr:
	fd = m.G1
	if fd == 2 {
		goto cs
	}
	aS = aR
ct:
	fk = m.G1
	if fk == 0 {
		goto cu
	}
	V = bM
	s = bN
cv:
	fm = m.G1
	bO = 0
	if base.B2i32(fm == bO)|base.B2i32(aS == bO) != 0 {
		goto cw
	}
	aU = V
cx:
	fp = m.G1
	if fp != 0 {
		goto cy
	}
	aV = base.B2i32(aU == 0)
cz:
	fq = m.G1
	if fq == 0 {
		goto cA
	}
	aW = aV
cB:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aS == 1) != 0 {
		goto cC
	}
r:
	ft = m.G1
	if ft == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fD = m.G1
	if fD == 1 {
		e = U
		f = u
		i = t
		g = aQ
		j = o
		h = 6
		goto a
	}
	au = cA
	goto aj
cq:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(bL)))
	fc = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = fc
	bN = fb
	goto cr
t:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bR
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = s
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	cA = 0
	goto s
cs:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aS = fj
	goto ct
cu:
	fl = m.G0
	aT = fl - 32
	m.G0 = aT
	V = aT + 16
	s = aT
	goto cv
cw:
	m.StepsLeft = b - 1
	fn = Fn12331(m, 20056096, V)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bQ = V
		bR = 0
		goto t
	}
	aU = fn
	goto cx
cy:
	aV = aU
	goto cz
cA:
	if aV != 0 {
		goto r
	}
	aW = s + 16
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn10219(m, aW)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fs = m.G1
	if fs == bP {
		bQ = aW
		bR = bP
		goto t
	}
	goto r
cD:
	g8 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	cu = 0
	m.StepsLeft = b - 1
	Fn12614(m, s, g8, cu, 1000000000, cu)
	a = m.M
	b = m.StepsLeft
	g9 = int64(*(*int32)(unsafe.Add(a, uint32(s)+24)))
	cv = *(*int64)(unsafe.Add(a, uint32(s)))
	ha = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + 32
	cw = g9 + cv
	cx = -1
	if uint64(cw) < uint64(cv) {
		goto cE
	}
	cy = cw
cF:
	if ha != 0 {
		goto cG
	}
	cz = cy
cH:
	cA = cz
	goto s
cE:
	cy = cx
	goto cF
cG:
	cz = cx
	goto cH
ak:
	cB = au - t
	if uint64(au) < uint64(cB) {
		goto cI
	}
	a3 = cB
cJ:
	bT = c + 664
	cC = *(*int64)(unsafe.Add(a, uint32(bT)))
	cD = a3 + cC
	if uint64(cD) < uint64(cC) {
		goto cK
	}
	cE = cD
cL:
	*(*int64)(unsafe.Add(a, uint32(bT))) = cE
	fF = *(*int32)(unsafe.Add(a, uint32(U)))
	aX = fF + 80
	av = *(*int64)(unsafe.Add(a, uint32(aX)))
	aw = av + a3
	fG = base.B2i32(uint64(aw) < uint64(av))
	if uint64(aw) < uint64(av) {
		goto cM
	}
	cF = aw
cN:
	*(*int64)(unsafe.Add(a, uint32(aX))) = cF
	bU = aX
	cG = aw
	bV = fG
	cH = av
	goto al
cI:
	a3 = 0
	goto cJ
cK:
	cE = -1
	goto cL
cM:
	cF = -1
	goto cN
am:
	F = c + 24
	X = base.B2i32(u&4 == 0)
	goto an
ao:
	Y = X
	bX = k
	goto aq
ar:
	bY = fI
	goto as
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 7) != 0 {
		goto cO
	}
cP:
	fO = m.G1
	if fO == 0 {
		goto cQ
	}
cR:
	goto at
cO:
	m.StepsLeft = b - 1
	fM = Fn5789(m, c, F)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		e = F
		f = Y
		i = l
		g = k
		j = n
		h = 7
		goto a
	}
	goto cP
cQ:
	fP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fP != 0 {
		goto g
	}
	goto cR
au:
	bZ = c + 176
	fR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Z = bZ
	aa = base.B2i32(fR == 0)
	goto av
aw:
	if aa != 0 {
		b0 = aa
		goto aB
	}
	ab = c + 112
	goto h
ax:
	m.StepsLeft = b - 1
	fU = Fn5789(m, c, ab)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		e = Z
		f = ab
		i = l
		g = k
		j = n
		h = 8
		goto a
	}
	goto ay
az:
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fX != 0 {
		goto h
	}
	goto aA
aC:
	b1 = c + 264
	fZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	ac = b1
	ad = base.B2i32(fZ == 0)
	goto aD
aE:
	if ad != 0 {
		b2 = ad
		goto aJ
	}
	ae = c + 200
	goto i
aF:
	m.StepsLeft = b - 1
	f2 = Fn5789(m, c, ae)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		e = ac
		f = ae
		i = l
		g = k
		j = n
		h = 9
		goto a
	}
	goto aG
aH:
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if f5 != 0 {
		goto i
	}
	goto aI
aK:
	b3 = c + 352
	f7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	af = b3
	ag = base.B2i32(f7 == 0)
	goto aL
aM:
	if ag != 0 {
		b4 = ag
		goto aR
	}
	ah = c + 288
	goto j
aN:
	m.StepsLeft = b - 1
	ga = Fn5789(m, c, ah)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = af
		f = ah
		i = l
		g = k
		j = n
		h = 10
		goto a
	}
	goto aO
aP:
	gd = *(*int32)(unsafe.Add(a, uint32(af)))
	if gd != 0 {
		goto j
	}
	goto aQ
aS:
	b5 = c + 440
	gf = *(*int32)(unsafe.Add(a, uint32(b5)))
	G = b5
	ai = base.B2i32(gf == 0)
	goto aT
aU:
	if ai != 0 {
		A = ai
		goto aZ
	}
	aj = c + 376
	goto k
aV:
	m.StepsLeft = b - 1
	gi = Fn5789(m, c, aj)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		e = G
		f = aj
		i = l
		g = k
		j = n
		h = 11
		goto a
	}
	goto aW
aX:
	gl = *(*int32)(unsafe.Add(a, uint32(G)))
	if gl != 0 {
		goto k
	}
	goto aY
a0:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if gn&3 == 0 {
		aq = G
		ar = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if aY != 0 {
		aq = aY
		ar = A
		goto d
	}
	ak = aY
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5790(m, c)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		e = ak
		f = A
		i = l
		g = k
		j = n
		h = 12
		goto a
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	gt = Fn5789(m, c, al)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		e = al
		f = y
		i = l
		g = k
		j = n
		h = 13
		goto a
	}
	b6 = gt
	goto a5
a6:
	am = b6
	goto a7
a8:
	m.StepsLeft = b - 1
	gx = Fn5789(m, c, am)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		e = am
		f = y
		i = l
		g = k
		j = n
		h = 14
		goto a
	}
	b7 = gx
	goto a9
ba:
	an = b7
	goto bb
bc:
	m.StepsLeft = b - 1
	gB = Fn5789(m, c, an)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		e = an
		f = y
		i = l
		g = k
		j = n
		h = 15
		goto a
	}
	b8 = gB
	goto bd
be:
	ao = b8
	goto bf
bg:
	m.StepsLeft = b - 1
	gF = Fn5789(m, c, ao)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		e = ao
		f = y
		i = l
		g = k
		j = n
		h = 16
		goto a
	}
	b9 = gF
	goto bh
bi:
	ap = b9
	goto bj
bk:
	m.StepsLeft = b - 1
	gJ = Fn5789(m, c, ap)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		e = ap
		f = y
		i = l
		g = k
		j = n
		h = 17
		goto a
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5791(m, c)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		e = aq
		f = ar
		i = l
		g = k
		j = n
		h = 18
		goto a
	}
	goto bn
bo:
	m.G0 = x + 32
	goto bp
}
func Fn6474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, eA, eB, eC, eD, eE, c, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, P, Q, cM, bz, bA, bB, cN, bC, bD, bE int32
	var bF, bG, cO, bH, bI, eU, eV, eW, eX, eY, eZ, e0, h, e1, e2, cP int32
	var cQ, e3, aO, d, W, e4, cR, cS, cT, I, R, X, Y, Z, aP, bJ int32
	var S, bK, an, ao, ap, e5, cU, cV, aQ, aq, ar, e6, cW, e7, cX, e8 int32
	var e9, bL, fa, fb, fc, bM, cY, cZ, c0, bN, aR, fd, bO, fe, ff, fg int32
	var fh, fi, bP, fj, fk, fl, as, c1, c2, fm, fn, fo, fp, fq, fr, fs int32
	var c3, ft, c4, fu, aS, aT, fv, c5, bQ, fw, fx, aa, fy, bR, c6, fz int32
	var c7, c8, fA, fB, fC, fD, fE, fF, bS, fG, fH, fI, c9, da, fJ, bT int32
	var fK, ab, aU, ac, T, fL, bU, fM, db, fN, aV, aW, ag, aX, ad, fO int32
	var bV, fP, fQ, N, fR, fS, aY, fT, fU, dc, bW, bX, fV, dd, de, fW int32
	var aZ, bY, fX, fY, fZ, f0, f1, f2, f3, f4, a0, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, df, gd, ge, dg, gf, gg, gh, gi, gj, gk, dh, gl, gm int32
	var gn, gp, gq, di, gr, bZ, gs, a1, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, J, K, gt, dt, du, dv, D, E, F, at, au, b0, b1, ah int32
	var av, aw, ax, ay, gu, gv, a2, a3, gw, b2, gx, gy, e, gz, dw, a4 int32
	var a5, gA, dx, dy, G, B, C, b3, j, O, b4, az, gB, gC, gD, k int32
	var gE, b5, gF, dz, gG, gH, a6, L, gI, dA, b6, gJ, gK, gL, gM, gN int32
	var a7, gO, gP, gQ, gR, U, ai, a8, b7, gS, gT, gU, gV, gW, gX, gY int32
	var aj, gZ, dB, b8, dC, g0, g1, dD, g2, dE, dF, b9, ca, g3, dG, g4 int32
	var g5, cb, a9, g6, g7, dH, g8, dI, g9, dJ, dK, dL, cc, ha, dM, cd int32
	var hb, hc, ba, hd, he, hf, ce, cf, hg, hh, hi, hj, cg, hk, hl, hm int32
	var aA, aB, aC, hn, ho, hp, hq, hr, hs, bb, ht, hu, hv, ch, hw, H int32
	var hx, aD, hy, dN, hz, bc, hA, hB, hC, ci, cj, hD, hE, hF, dO, bd int32
	var dP, V, hG, hH, dQ, dR, dS, dT, hI, ck, aE, be, hJ, bf, hK, hL int32
	var hM, hN, hO, bg, hP, hQ, hR, hS, bh, cl, cm, cn, hT, hU, hV, hW int32
	var hX, hY, hZ, co, h0, h1, bi, h2, dU, dV, h3, h4, aF, h5, h6, h7 int32
	var h8, cp, cq, cr, h9, ia, dW, ib, dX, ic, dY, dZ, d0, d1, d2, id int32
	var ie, ig, ih, ii, ij, bj, ik, il, im, d3, in, bk, io, d4, ip, iq int32
	var ir, is, it, cs, iu, iv, iw, ct, cu, d5, ix, iy, iz, iA, iB, iC int32
	var iD, cv, iE, iF, aG, iG, bl, bm, iH, d6, iI, iJ, d7, iK, bn, iL int32
	var cw, iM, iN, d8, iO, d9, ea, iP, iQ, iR, iS, iT, iU, cx, iV, iW int32
	var iX, eb, iY, cy, iZ, cz, aH, bo, bp, bq, i0, cA, ec, ed, ee, cB int32
	var br, i1, cC, i2, i3, i4, i5, i6, cD, i7, i8, i9, aI, ef, eg, ja int32
	var jb, jc, jd, je, jf, jg, eh, jh, ei, ji, bs, bt, jj, ej, cE, jk int32
	var jl, ae, jm, cF, ek, jn, el, em, jo, jp, jq, jr, js, jt, cG, ju int32
	var jv, jw, en, jx, cH, jy, bu, bv, af, cI, bw, cJ, bx, jz, aJ, eo int32
	var ep, eq, er, es, ak, al, cK, aK, am, aL, aM, aN, jA, jB, et, eu int32
	var jC, jD, cL, jE, jF, jG, jH, jI, jJ, jK, jL, by, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, ev, jU, jV, ew, jW, jX, jY, jZ, j0, j1, ex, j2 int32
	var j3, j4, j5, j6, ey, j7, ez, i, j8, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, j9, ka, kb, kc, kd, ke, f, kf int32
	var kg, kh int32
	g = 0
	eA = m.G1
	if eA == 2 {
		goto s
	}
	P = l0
	Q = l1
	cM = g
	bz = g
	bA = g
	bB = g
	cN = g
	bC = g
	bD = g
	bE = g
	bF = g
	bG = g
	cO = g
	bH = g
	bI = g
t:
	eU = m.G1
	if eU == 2 {
		goto u
	}
	h = g
v:
	e1 = m.G1
	if e1 == 0 {
		goto w
	}
	aO = cM
	d = cN
	W = cO
x:
	e4 = m.G1
	if e4 == 0 {
		goto y
	}
	cS = aO
	cT = bA
	I = bB
	R = bE
	X = bH
	Y = bI
z:
	Z = P
	aP = cS
	bJ = bz
	S = cT
	bK = bC
	an = bD
	ao = bF
	ap = bG
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = m.G1
	if e5 == 0 {
		goto A
	}
	aQ = aP
	aq = bJ
	ar = bK
B:
	e6 = m.G1
	if aq != 0 {
		goto C
	}
	cW = 1
D:
	if cW == 0 {
		ab = Z
		aU = aQ
		ac = S
		T = ar
		goto f
	}
	e7 = m.G1
	cX = 0
	if base.B2i32(e7 == cX)|base.B2i32(h == cX) != 0 {
		goto E
	}
	bL = aQ
F:
	fa = m.G1
	if fa == 0 {
		goto G
	}
	bN = Z
	aR = bL
H:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	bT = S
J:
	fK = m.G1
	if fK == 0 {
		i = bT
		goto a
	}
	ab = bN
	aU = aR
	ac = bT
	T = ar
f:
	fL = m.G1
	if fL == 0 {
		goto K
	}
	aV = aU
	aW = aq
	ag = an
	aX = ao
	ad = ap
L:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	N = aV
N:
	fR = m.G1
	if fR == 0 {
		goto O
	}
	bW = aW
	bX = aX
P:
	fV = m.G1
	if fV == 0 {
		goto Q
	}
	aZ = ab
	bY = Q
R:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	bZ = ac
T:
	gs = m.G1
	if gs == 0 {
		i = bZ
		goto a
	}
	a1 = aZ
	dj = bY
	dk = N
	dl = bW
	dm = bZ
	dn = I
	do = T
	dp = ag
	dq = R
	dr = bX
	ds = ad
	J = X
	K = Y
U:
	gt = m.G1
	if gt == 0 {
		goto V
	}
	du = dm
	dv = dp
	D = dq
	E = ds
	F = W
W:
	at = a1
	au = dj
	b0 = dk
	b1 = dl
	ah = du
	av = dn
	aw = do
	ax = dv
	ay = dr
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = m.G1
	if gu == 0 {
		goto X
	}
	a2 = b0
	a3 = b1
Y:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	e = ax
aa:
	gz = m.G1
	if gz == 0 {
		goto ab
	}
	a4 = a2
	a5 = a3
ac:
	gA = m.G1
	if gA == 0 {
		goto ad
	}
	dx = a4
	dy = av
ae:
	G = at
	B = au
	C = dx
	b3 = a5
	j = ah
	O = dy
	b4 = aw
	az = ay
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	k = b4
ah:
	gE = m.G1
	if gE != 0 {
		goto ai
	}
	b5 = base.B2i32(k <= 0)
aj:
	gF = m.G1
	if gF == 0 {
		goto ak
	}
	a6 = b5
	L = az
al:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
	H = O
an:
	hx = m.G1
	if hx != 0 {
		goto ao
	}
	aD = base.B2i32(H&-3 == 0)
ap:
	hy = m.G1
	if hy == 0 {
		goto aq
	}
	bc = G
ar:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 7) != 0 {
		goto as
	}
at:
	hC = m.G1
	if hC == 0 {
		goto au
	}
	ci = bc
	cj = aD
av:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(h == 8) != 0 {
		goto aw
	}
	dO = H
ax:
	bd = ci
	dP = cj
	V = dO
ay:
	hG = m.G1
	if hG == 0 {
		goto az
	}
	ck = bd
	aE = B
	be = dP
aA:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(h == 9) != 0 {
		goto aB
	}
	bk = ck
aC:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
	cy = j
aE:
	iZ = m.G1
	if iZ == 0 {
		i = cy
		goto a
	}
	cz = bk
	aH = aE
	bo = be
	bp = cy
	bq = V
h:
	i0 = m.G1
	if i0 == 0 {
		goto aF
	}
	cB = cz
	br = C
aG:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(h == 11) != 0 {
		goto aH
	}
	cH = bp
aI:
	jy = m.G1
	if jy == 0 {
		i = cH
		goto a
	}
	bu = cB
	bv = aH
	af = br
	cI = bo
	bw = cH
	cJ = bq
	bx = L
i:
	jz = m.G1
	if jz == 0 {
		goto aJ
	}
	eq = cI
	er = cJ
	es = k
aK:
	ak = bu
	al = bv
	cK = af
	aK = eq
	am = bw
	aL = er
	aM = es
	aN = bx
j:
	jA = m.G1
	if jA == 0 {
		goto aL
	}
	eu = cK
aM:
	jC = m.G1
	if jC == 0 {
		goto aN
	}
	cL = ak
aO:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(h == 12) != 0 {
		goto aP
	}
	ez = am
aQ:
	i = ez
a:
	j8 = m.G1
	if j8 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 60
	eE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = eF
	Q = eT
	cM = eG
	bz = eH
	bA = eJ
	bB = eI
	cN = eK
	bC = eL
	bD = eM
	bE = eN
	bF = eP
	bG = eO
	cO = eQ
	bH = eR
	bI = eS
	goto t
b:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = A
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = z
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 60
	m.StepsLeft = b
	return 0
u:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	h = e0
	goto v
w:
	e2 = m.G0
	cP = e2 - 1040
	m.G0 = cP
	cQ = P + 32
	e3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aO = base.B2i32(e3 == 0)
	d = cP
	W = cQ
	goto x
y:
	if aO != 0 {
		a1 = P
		dj = Q
		dk = aO
		dl = bz
		dm = bA
		dn = bB
		do = bC
		dp = bD
		dq = bE
		dr = bF
		ds = bG
		J = bH
		K = bI
		goto U
	}
	cR = 2
	cS = cR
	cT = cR
	I = P + 40
	R = P + 44
	X = P + 36
	Y = P + 104
	goto z
A:
	if aP != 2 {
		i = S
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	cV = *(*int32)(unsafe.Add(a, uint32(R)))
	aQ = cU
	aq = base.B2i32(cU != cV)
	ar = cV
	goto B
C:
	cW = e6
	goto D
E:
	m.StepsLeft = b - 1
	e8 = Fn6182(m, Z)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		l = Z
		n = Q
		o = aQ
		p = aq
		q = S
		r = I
		s = ar
		t = an
		u = R
		v = ao
		w = ap
		x = W
		y = X
		z = Y
		A = 0
		goto b
	}
	bL = e8
	goto F
G:
	if 0 <= bL {
		goto aS
	}
	if Q != 0 {
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, _consts[16]))
	cY = 0
	cZ = base.B2i32(bM+1073741824 < cY)
	if cZ == cY {
		goto aU
	}
	bN = cZ
	aR = bM
	goto H
aS:
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	fc = *(*int32)(unsafe.Add(a, uint32(I)))
	ab = Z
	aU = fc
	ac = S
	T = fb
	goto f
aT:
	i = 6
	goto a
aU:
	c0 = 1
	i = bM<<(uint(c0)%32) | c0
	goto a
I:
	bO = 0
	fe = m.G1
	if fe == 2 {
		goto aV
	}
	as = aR
	c1 = bO
	c2 = bO
aW:
	fm = m.G1
	if fm == 2 {
		goto aX
	}
	c3 = bO
aY:
	ft = m.G1
	if ft == 0 {
		goto aZ
	}
	aS = c1
	aT = c2
a0:
	fv = m.G1
	c5 = 0
	if base.B2i32(fv == c5)|base.B2i32(c3 == c5) != 0 {
		goto a1
	}
	aa = aS
a2:
	fy = m.G1
	if fy == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	da = 1
	fJ = m.G1
	if fJ == da {
		l = bN
		n = Q
		o = aR
		p = aq
		q = S
		r = I
		s = ar
		t = an
		u = R
		v = ao
		w = ap
		x = W
		y = X
		z = Y
		A = da
		goto b
	}
	bT = c9
	goto J
aV:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bP)))
	fk = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	as = fj
	c1 = fk
	c2 = fl
	goto aW
a4:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = as
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aT
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	c9 = 0
	goto k
aX:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	c3 = fs
	goto aY
aZ:
	c4 = as >> 31
	fu = *(*int32)(unsafe.Add(a, _consts[69]))
	aS = fu
	aT = c4 ^ as - c4
	goto a0
a1:
	bQ = 1
	m.StepsLeft = b - 1
	fw = Fn4097(m, aS, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == bQ {
		goto a4
	}
	aa = fw
	goto a2
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bR&16384 != 0 {
		goto a5
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aT
	c7 = bR
	c8 = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = c8
	if as < 0 {
		goto a7
	}
a8:
	c9 = aa
	goto k
a5:
	c6 = bR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	c7 = c6
	c8 = aT
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7 & -8193
	goto a8
K:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	fM = *(*int32)(unsafe.Add(a, uint32(X)))
	db = bU + fM + aU
	*(*int32)(unsafe.Add(a, uint32(d)+1036)) = db
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = T + bU
	aW = d + 1036
	ag = bU
	aX = fN
	ad = db
	goto L
M:
	bV = 0
	m.StepsLeft = b - 1
	fP = Fn10362(m, aX, bV, bV, aW, aV, bV)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		l = ab
		n = Q
		o = aV
		p = aW
		q = ac
		r = I
		s = T
		t = ag
		u = R
		v = aX
		w = ad
		x = W
		y = X
		z = Y
		A = 2
		goto b
	}
	N = fP
	goto N
O:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	aY = fS - ad
	fT = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aY + fT
	fU = base.B2i32(6 < uint32(N))
	if 6 < uint32(N) {
		Z = ab
		aP = N
		bJ = fU
		S = ac
		bK = T
		an = ag
		ao = aY
		ap = ad
		goto e
	}
	dc = base.B2i32(int32(1)<<(uint(N)%32)&67 == 0)
	if int32(1)<<(uint(N)%32)&67 == 0 {
		Z = ab
		aP = N
		bJ = dc
		S = ac
		bK = T
		an = ag
		ao = aY
		ap = ad
		goto e
	}
	bW = dc
	bX = aY
	goto P
Q:
	dd = 0
	de = base.B2i32(Q == dd)
	if de != dd {
		fW = *(*int32)(unsafe.Add(a, uint32(ab+104)))
		aZ = fW
		bY = de
		goto R
	}
	i = 6
	goto a
S:
	fY = m.G1
	if fY == 2 {
		goto a9
	}
	a0 = aZ
ba:
	f5 = m.G1
	f6 = m.G1
	if f6 == 2 {
		goto bb
	}
	df = 0
bc:
	if base.B2i32(f5 == 0)|base.B2i32(df == 0) != 0 {
		goto bd
	}
	dg = a0
be:
	gf = m.G1
	if gf == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gr = m.G1
	if gr == 1 {
		l = aZ
		n = bY
		o = N
		p = bW
		q = ac
		r = I
		s = T
		t = ag
		u = R
		v = bX
		w = ad
		x = W
		y = X
		z = Y
		A = 3
		goto b
	}
	bZ = di
	goto T
a9:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	a0 = f4
	goto ba
bg:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + dh
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = a0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + dh
	di = 0
	goto l
bb:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	df = gc
	goto bc
bd:
	m.StepsLeft = b - 1
	gd = Fn10374(m, a0)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto bg
	}
	dg = gd
	goto be
bf:
	di = dg
	goto l
V:
	dt = 2
	du = dt
	dv = dt
	D = d + 1024
	E = a1 + 8
	F = a1 + 104
	goto W
X:
	if ax != 2 {
		i = ah
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(d)+1036)) = d
	a2 = gv
	a3 = d + 1036
	goto Y
Z:
	b2 = 0
	m.StepsLeft = b - 1
	gx = Fn10362(m, a2, b2, b2, a3, D, b2)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		l = at
		n = au
		o = a2
		p = a3
		q = ah
		r = av
		s = aw
		t = ax
		u = D
		v = ay
		w = E
		x = F
		y = J
		z = K
		A = 4
		goto b
	}
	e = gx
	goto aa
ab:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	a4 = dw
	a5 = base.B2i32(d == dw)
	goto ac
ad:
	if a5 != 0 {
		ak = at
		al = au
		cK = a4
		aK = a5
		am = ah
		aL = av
		aM = aw
		aN = ay
		goto j
	}
	dx = d
	dy = a4 - d
	goto ae
ag:
	m.StepsLeft = b - 1
	gC = Fn6443(m, G, C, O)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		l = G
		n = B
		o = C
		p = b3
		q = j
		r = O
		s = b4
		t = e
		u = D
		v = az
		w = E
		x = F
		y = J
		z = K
		A = 5
		goto b
	}
	k = gC
	goto ah
ai:
	b5 = b3
	goto aj
ak:
	if b5 != 0 {
		gG = *(*int32)(unsafe.Add(a, _consts[16]))
		gH = *(*int32)(unsafe.Add(a, uint32(G)))
		a6 = gH
		L = gG
		goto al
	}
	dz = base.B2i32(O == k)
	if O == k {
		ak = G
		al = B
		cK = C
		aK = dz
		am = j
		aL = O
		aM = k
		aN = az
		goto j
	}
	bu = G
	bv = B
	af = C + k
	cI = dz
	bw = j
	cJ = O
	bx = az
	goto i
am:
	dA = 2
	b6 = 0
	gJ = m.G1
	if gJ == dA {
		goto bh
	}
	U = L
	ai = a6
	a8 = 5
	b7 = dA
bi:
	gS = m.G1
	if gS == 2 {
		goto bj
	}
	aj = b6
bk:
	gZ = m.G1
	if gZ == 0 {
		goto bl
	}
	b8 = b6
	dC = b6
bm:
	g0 = m.G1
	if g0 == 0 {
		goto bn
	}
	dD = b8
bo:
	g2 = m.G1
	if g2 == 0 {
		goto bp
	}
	b9 = U
	ca = ai
bq:
	g3 = m.G1
	dG = 0
	if base.B2i32(g3 == dG)|base.B2i32(aj == dG) != 0 {
		goto br
	}
bs:
	g5 = m.G1
	if g5 == 0 {
		goto bt
	}
	cb = b9
	a9 = ca
bu:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aj == 1) != 0 {
		goto bv
	}
	dI = a9
bw:
	g9 = m.G1
	if g9 == 0 {
		goto bx
	}
	dK = cb
by:
	dL = dK
	cc = dI
bz:
	ha = m.G1
	if ha == 0 {
		goto bA
	}
	dM = dL
	cd = cc
bB:
	hb = m.G1
	if hb == 0 {
		goto bC
	}
	ba = dM
bD:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(aj == 2) != 0 {
		goto bE
	}
bF:
	hf = m.G1
	if hf == 0 {
		goto bG
	}
	ce = ba
	cf = cd
bH:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(aj == 3) != 0 {
		goto bI
	}
bJ:
	hi = m.G1
	if hi == 0 {
		goto bK
	}
	cg = ce
bL:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aj == 4) != 0 {
		goto bM
	}
bN:
	hm = m.G1
	if hm == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hw = m.G1
	if hw == 1 {
		l = G
		n = B
		o = C
		p = a6
		q = j
		r = O
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 6
		goto b
	}
	H = ch
	goto an
bh:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 16
	gN = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	gP = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	U = gO
	ai = gP
	a8 = gQ
	b7 = gR
	goto bi
c:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = aC
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aA
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b7
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 16
	ch = 0
	goto d
bj:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	aj = gY
	goto bk
bl:
	dB = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	b8 = dB
	dC = base.B2i32(dB == 0)
	goto bm
bn:
	if dC != 0 {
		dM = U
		cd = ai
		goto bB
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	if g1 < 0 {
		ce = U
		cf = ai
		goto bH
	}
	dD = base.B2i32(U == 6)
	goto bo
bp:
	if dD != 0 {
		cb = U
		a9 = ai
		goto bu
	}
	dE = 2
	dF = base.B2i32(U != 27)
	if U != 27 {
		dL = dF
		cc = dE
		goto bz
	}
	b9 = dF
	ca = dE
	goto bq
br:
	m.StepsLeft = b - 1
	Fn10060(m)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		aA = b9
		aB = ca
		aC = 0
		goto c
	}
	goto bs
bt:
	ch = a8
	goto d
bv:
	m.StepsLeft = b - 1
	g7 = Fn6188(m, a9, a8, b7)
	a = m.M
	b = m.StepsLeft
	dH = 1
	g8 = m.G1
	if g8 == dH {
		aA = cb
		aB = a9
		aC = dH
		goto c
	}
	dI = g7
	goto bw
bx:
	m.StepsLeft = b - 1
	dJ = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 6
	dK = dJ
	goto by
bA:
	ch = cc
	goto d
bC:
	hc = *(*int32)(unsafe.Add(a, _consts[10]))
	ba = hc
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4959(m, ba, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		aA = ba
		aB = cd
		aC = 2
		goto c
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn10060(m)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aA = ce
		aB = cf
		aC = 3
		goto c
	}
	goto bJ
bK:
	hj = *(*int32)(unsafe.Add(a, _consts[10]))
	cg = hj
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4959(m, cg, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		aA = cg
		aB = cf
		aC = 4
		goto c
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aD = a6
	goto ap
aq:
	if aD == 0 {
		goto bP
	}
	if H != 0 {
		cz = G
		aH = B
		bo = aD
		bp = j
		bq = H
		goto h
	}
	hz = *(*int32)(unsafe.Add(a, _consts[70]))
	bc = hz
	goto ar
bP:
	dN = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		ci = G
		cj = dN
		goto av
	}
	bd = G
	dP = dN
	V = H >> 1
	goto ay
as:
	m.StepsLeft = b - 1
	Fn4959(m, bc, 16986934, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		l = bc
		n = B
		o = C
		p = aD
		q = j
		r = H
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 7
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	hE = Fn7322(m, H)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		l = ci
		n = B
		o = C
		p = cj
		q = j
		r = H
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 8
		goto b
	}
	dO = hE
	goto ax
az:
	hH = base.B2i32(V == 0)
	if V == 0 {
		cz = bd
		aH = B
		bo = hH
		bp = j
		bq = V
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	dR = base.B2i32(0 <= dQ)
	if 0 <= dQ {
		bu = bd
		bv = B
		af = C
		cI = dR
		bw = j
		cJ = V
		bx = L
		goto i
	}
	dS = 0
	dT = base.B2i32(B == dS)
	if dT != dS {
		hI = *(*int32)(unsafe.Add(a, _consts[10]))
		ck = dT
		aE = hI
		be = dR
		goto aA
	}
	i = 6
	goto a
aB:
	bf = 0
	hK = m.G1
	if hK == 2 {
		goto bQ
	}
	bh = 19360624
	cl = bf
	cm = bf
	cn = bf
bR:
	hT = m.G1
	if hT == 2 {
		goto bS
	}
	co = bf
bT:
	h0 = m.G1
	if h0 == 0 {
		goto bU
	}
	bi = bh
bV:
	h2 = m.G1
	dU = 0
	if base.B2i32(h2 == dU)|base.B2i32(co == dU) != 0 {
		goto bW
	}
bX:
	h4 = m.G1
	if h4 == 0 {
		goto bY
	}
	aF = bi
bZ:
	h5 = m.G1
	if h5 == 0 {
		goto b0
	}
	cp = cl
	cq = cm
	cr = cn
b1:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(co == 1) != 0 {
		goto b2
	}
	dX = aF
b3:
	ic = m.G1
	if ic == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	in = m.G1
	if in == 1 {
		l = ck
		n = aE
		o = C
		p = be
		q = j
		r = V
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 9
		goto b
	}
	bk = d3
	goto aC
bQ:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(bg)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = hP
	cl = hS
	cm = hQ
	cn = hR
	goto bR
n:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = d2
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dY
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dZ
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 16
	d3 = 0
	goto m
bS:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	co = hZ
	goto bT
bU:
	if bh != 0 {
		aF = bh
		goto bZ
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[44]))
	bi = h1
	goto bV
bW:
	dV = 0
	m.StepsLeft = b - 1
	Fn4959(m, bi, 16846072, dV)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		dY = bi
		dZ = cl
		d0 = cm
		d1 = cn
		d2 = dV
		goto n
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	h6 = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	h7 = Fn12576(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h8 = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	cp = h7
	cq = h8
	cr = h6
	goto b1
b2:
	m.StepsLeft = b - 1
	ia = Fn9388(m, cr, aF, cp, cq)
	a = m.M
	b = m.StepsLeft
	dW = 1
	ib = m.G1
	if ib == dW {
		dY = aF
		dZ = cp
		d0 = cq
		d1 = cr
		d2 = dW
		goto n
	}
	dX = ia
	goto b3
b4:
	d3 = dX
	goto m
aD:
	d4 = 0
	ip = m.G1
	if ip == 2 {
		goto b5
	}
	ct = aE
	cu = bk
	d5 = d4
b6:
	ix = m.G1
	if ix == 2 {
		goto b7
	}
	cv = d4
b8:
	iE = m.G1
	if iE == 0 {
		goto b9
	}
	bl = cu
	bm = d5
ca:
	iH = m.G1
	d6 = 0
	if base.B2i32(iH == d6)|base.B2i32(cv == d6) != 0 {
		goto cb
	}
	d7 = bl
cc:
	iK = m.G1
	if iK != 0 {
		goto cd
	}
	bn = bm + 8
ce:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(cv == 1) != 0 {
		goto cf
	}
	d8 = bn
cg:
	iO = m.G1
	if iO == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iY = m.G1
	if iY == 1 {
		l = bk
		n = aE
		o = C
		p = be
		q = j
		r = V
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 10
		goto b
	}
	cy = eb
	goto aE
b5:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cs)))
	iv = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = iu
	cu = iw
	d5 = iv
	goto b6
p:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ea
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ct
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bm
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 12
	eb = 0
	goto o
b7:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	cv = iD
	goto b8
b9:
	iF = m.G0
	aG = iF - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cu
	m.StepsLeft = b - 1
	iG = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = iG
	bl = aG + 8
	bm = aG
	goto ca
cb:
	m.StepsLeft = b - 1
	iI = Fn9482(m, bl)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		d9 = bl
		ea = 0
		goto p
	}
	d7 = iI
	goto cc
cd:
	bn = d7
	goto ce
cf:
	cw = 1
	m.StepsLeft = b - 1
	iM = Fn7528(m, cw, bn, ct)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == cw {
		d9 = bn
		ea = cw
		goto p
	}
	d8 = iM
	goto cg
ch:
	m.G0 = bm + 16
	eb = d8
	goto o
aF:
	if aH != 0 {
		goto ci
	}
	cA = *(*int32)(unsafe.Add(a, _consts[16]))
	ec = 0
	ed = base.B2i32(cA+1073741824 < ec)
	if ed == ec {
		goto cj
	}
	cB = ed
	br = cA
	goto aG
ci:
	i = 6
	goto a
cj:
	ee = 1
	i = cA<<(uint(ee)%32) | ee
	goto a
aH:
	cC = 0
	i2 = m.G1
	if i2 == 2 {
		goto ck
	}
	aI = br
	ef = cC
	eg = cC
cl:
	ja = m.G1
	if ja == 2 {
		goto cm
	}
	eh = cC
cn:
	jh = m.G1
	if jh == 0 {
		goto co
	}
	bs = ef
	bt = eg
cp:
	jj = m.G1
	ej = 0
	if base.B2i32(jj == ej)|base.B2i32(eh == ej) != 0 {
		goto cq
	}
	ae = bs
cr:
	jm = m.G1
	if jm == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jx = m.G1
	if jx == 1 {
		l = cB
		n = aH
		o = br
		p = bo
		q = bp
		r = bq
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 11
		goto b
	}
	cH = en
	goto aI
ck:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 12
	i6 = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cD)))
	i8 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	aI = i7
	ef = i8
	eg = i9
	goto cl
ct:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aI
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bt
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	en = 0
	goto q
cm:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	eh = jg
	goto cn
co:
	ei = aI >> 31
	ji = *(*int32)(unsafe.Add(a, _consts[69]))
	bs = ji
	bt = ei ^ aI - ei
	goto cp
cq:
	cE = 1
	m.StepsLeft = b - 1
	jk = Fn4097(m, bs, cE, cE)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == cE {
		goto ct
	}
	ae = jk
	goto cr
cs:
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cF&16384 != 0 {
		goto cu
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = bt
	el = cF
	em = 1
cv:
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = em
	if aI < 0 {
		goto cw
	}
cx:
	en = ae
	goto q
cu:
	ek = cF&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ae))) = ek
	el = ek
	em = bt
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(ae))) = el & -8193
	goto cx
aJ:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	eo = aJ - af
	ep = base.B2i32(af != aJ)
	if af != aJ {
		G = bu
		B = bv
		C = af
		b3 = ep
		j = bw
		O = eo
		b4 = aJ
		az = bx
		goto af
	}
	eq = ep
	er = eo
	es = aJ
	goto aK
aL:
	jB = base.B2i32(6 < uint32(e))
	if 6 < uint32(e) {
		at = ak
		au = al
		b0 = jB
		b1 = aK
		ah = am
		av = aL
		aw = aM
		ax = e
		ay = aN
		goto g
	}
	et = base.B2i32(int32(1)<<(uint(e)%32)&67 == 0)
	if int32(1)<<(uint(e)%32)&67 == 0 {
		at = ak
		au = al
		b0 = et
		b1 = aK
		ah = am
		av = aL
		aw = aM
		ax = e
		ay = aN
		goto g
	}
	eu = et
	goto aM
aN:
	if al == 0 {
		jD = *(*int32)(unsafe.Add(a, uint32(ak+104)))
		cL = jD
		goto aO
	}
	i = 6
	goto a
aP:
	jF = m.G1
	if jF == 2 {
		goto cy
	}
	by = cL
cz:
	jM = m.G1
	jN = m.G1
	if jN == 2 {
		goto cA
	}
	ev = 0
cB:
	if base.B2i32(jM == 0)|base.B2i32(ev == 0) != 0 {
		goto cC
	}
	ew = by
cD:
	jW = m.G1
	if jW == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j7 = m.G1
	if j7 == 1 {
		l = cL
		n = al
		o = eu
		p = aK
		q = am
		r = aL
		s = aM
		t = e
		u = D
		v = aN
		w = E
		x = F
		y = J
		z = K
		A = 12
		goto b
	}
	ez = ey
	goto aQ
cy:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	by = jL
	goto cz
cF:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	ex = 4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + ex
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = by
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + ex
	ey = 0
	goto r
cA:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	ev = jT
	goto cB
cC:
	m.StepsLeft = b - 1
	jU = Fn10374(m, by)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto cF
	}
	ew = jU
	goto cD
cE:
	ey = ew
	goto r
aR:
	m.G0 = d + 1040
	m.StepsLeft = b
	return i
}
func Fn6480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, eU, eV, eW, eX, eY, o, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, s, c, aC, cG, cH, cI, bs, bt, cJ, aD, e9, fa, fb, fc, fd int32
	var fe, ff, d, fg, fh, cK, cL, bu, bv, ae, fi, fj, fk, fl, cM, fm int32
	var bw, aE, fn, cN, fo, cO, cP, fp, aF, O, aG, p, q, fq, af, aH int32
	var cQ, cR, cS, D, P, Q, fr, cT, cU, fs, ft, E, fu, fv, cV, cW int32
	var fw, fx, fy, fz, fA, aI, fB, fC, fD, fE, R, bx, by, bz, fF, fG int32
	var fH, fI, fJ, fK, fL, ag, fM, cX, fN, fO, F, fP, cY, fQ, fR, cZ int32
	var fS, fT, c0, fU, fV, aJ, fW, fX, fY, c1, fZ, aK, aL, aM, f0, f1 int32
	var f2, f3, f4, f5, aN, f6, f7, f8, c2, c3, f9, aO, ga, gb, gc, gd int32
	var ge, gf, gg, gh, bA, gi, gj, gk, gl, gm, gn, gp, gq, c4, gr, gs int32
	var gt, gu, gv, gw, gx, c5, gy, gz, gA, gB, gC, gD, gE, bB, bC, bD int32
	var aP, bE, gF, c6, gG, c7, c8, S, bF, G, H, bG, gH, c9, gI, aQ int32
	var ah, gJ, gK, gL, aR, gM, gN, da, db, dc, dd, de, bH, df, bI, bJ int32
	var bK, gO, dg, bL, aS, bM, bN, aT, gP, gQ, dh, di, bO, bP, dj, gR int32
	var gS, dk, dl, dm, dn, T, aU, t, do, I, u, gT, aV, gU, aW, gV int32
	var gW, gX, gY, gZ, aX, g0, g1, g2, g3, aY, bQ, bR, bS, g4, g5, g6 int32
	var g7, g8, g9, ha, bT, hb, hc, aZ, hd, dp, dq, he, hf, ai, hg, hh int32
	var hi, hj, bU, bV, bW, hk, hl, dr, hm, ds, hn, dt, du, dv, dw, dx int32
	var ho, hp, hq, hr, hs, ht, a0, hu, hv, hw, dy, hx, bX, hy, hz, hA int32
	var a1, J, x, hB, hC, hD, K, hE, hF, dz, hG, hH, hI, hJ, hK, a2 int32
	var hL, hM, hN, hO, U, bY, bZ, b0, hP, hQ, hR, hS, hT, hU, hV, aj int32
	var hW, dA, hX, hY, L, hZ, dB, h0, h1, dC, h2, h3, dD, h4, h5, a3 int32
	var h6, h7, h8, dE, h9, a4, a5, a6, ia, ib, ic, id, ie, ig, a7, ih int32
	var ii, ij, dF, ik, a8, il, im, in, io, ip, iq, ir, is, b1, it, iu int32
	var iv, iw, ix, iy, iz, iA, dG, iB, iC, iD, iE, iF, iG, iH, dH, iI int32
	var iJ, iK, iL, iM, iN, iO, a9, b2, V, b3, ba, bb, bc, iP, dI, dJ int32
	var dK, dL, v, dM, dN, y, z, A, B, iQ, ak, b4, dO, dP, b5, b6 int32
	var W, iR, dQ, iS, iT, iU, iV, iW, dR, iX, iY, bd, dS, iZ, b7, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, dT, i8, i9, b8, ja, dU, jb, jc, b9 int32
	var jd, je, jf, jg, jh, ji, dV, jj, jk, jl, dW, jm, be, jn, jo, ca int32
	var dX, jp, jq, al, bf, jr, dY, js, jt, ju, jv, jw, dZ, jx, jy, bg int32
	var d0, jz, cb, jA, jB, jC, jD, jE, jF, jG, jH, d1, jI, jJ, cc, jK int32
	var d2, jL, jM, cd, jN, jO, jP, jQ, jR, jS, d3, jT, jU, jV, d4, jW int32
	var ce, jX, d5, cf, jY, jZ, j0, am, N, d6, d7, an, ao, ap, aq, j1 int32
	var d8, d9, cg, ea, eb, ec, j2, ed, ee, ch, bh, j3, ef, j4, j5, j6 int32
	var j7, j8, eg, j9, ka, bi, eh, kb, kc, kd, ke, kf, kg, kh, ei, ki int32
	var kj, ej, ar, kk, kl, ci, ek, km, cj, el, ck, kn, em, ko, kp, cl int32
	var kq, kr, ks, kt, ku, kv, kw, en, kx, ky, kz, eo, kA, as, kB, ep int32
	var eq, bj, bk, er, bl, cm, cn, co, cp, kC, kD, kE, bm, bn, kF, cq int32
	var kG, kH, kI, kJ, kK, X, kL, kM, kN, kO, kP, kQ, at, cr, bo, cs int32
	var es, et, kR, kS, kT, kU, kV, kW, kX, ct, kY, kZ, Y, bp, bq, cu int32
	var k0, eu, ev, k1, k2, cv, k3, k4, cw, k5, k6, ew, k7, ex, k8, ey int32
	var ez, eA, k9, la, lb, lc, ld, le, Z, lf, lg, lh, eB, li, eC, lj int32
	var C, au, av, aw, aa, ax, ay, az, lk, eD, cx, ll, br, lm, ln, lo int32
	var lp, lq, ab, lr, ls, lt, lu, lv, lw, cy, aA, cz, eE, eF, eG, lx int32
	var ly, lz, lA, lB, lC, lD, cA, lE, lF, eH, eI, lG, cB, ac, cC, lH int32
	var eJ, lI, lJ, aB, lK, eK, eL, lL, lM, eM, cD, cE, lN, lO, eN, lP int32
	var eO, lQ, eP, eQ, eR, lR, lS, lT, lU, lV, lW, ad, lX, lY, lZ, eS int32
	var l3, eT, l4, cF, l5, e, f, g, h, i, j, k, l, n, l6, l7 int32
	var l8, l9, ma, mb, r, mc, md, me int32
	w = 0
	eU = m.G1
	if eU == 2 {
		goto w
	}
	s = l0
	c = l1
	aC = l2
	cG = w
	cH = w
	cI = w
	bs = w
	bt = w
	cJ = w
	aD = w
x:
	e9 = m.G1
	if e9 == 2 {
		goto y
	}
	d = w
z:
	fg = m.G1
	if fg == 0 {
		goto A
	}
	bu = cG
	bv = cI
	ae = cJ
B:
	fi = m.G1
	if fi == 0 {
		goto C
	}
	bw = bu
	aE = bv
D:
	fn = m.G1
	if fn == 0 {
		goto E
	}
	aF = bw
	O = cH
	aG = aE
	p = bs
	q = bt
F:
	fq = m.G1
	if fq == 0 {
		goto G
	}
	D = aF
	P = aG
	Q = aD
H:
	fr = m.G1
	cT = 0
	if base.B2i32(fr == cT)|base.B2i32(d == cT) != 0 {
		goto I
	}
	E = O
J:
	fu = m.G1
	if fu == 0 {
		goto K
	}
L:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	aO = s
N:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
P:
	gE = m.G1
	if gE == 0 {
		goto Q
	}
	bB = aO
	bC = D
	bD = E
	aP = P
	bE = Q
R:
	gF = m.G1
	if gF == 0 {
		goto S
	}
	c7 = bC
	c8 = aP
T:
	S = bB
	bF = c7
	G = bD
	H = c8
	bG = bE
e:
	gH = m.G1
	if gH == 0 {
		goto U
	}
	aQ = bF
	ah = bG
V:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 3) != 0 {
		goto W
	}
	aR = aQ
X:
	gM = m.G1
	if gM == 0 {
		goto Y
	}
	dd = aR
	de = G
Z:
	bH = S
	df = dd
	bI = de
	bJ = H
	bK = ah
aa:
	gO = m.G1
	if gO == 0 {
		goto ab
	}
	bL = bH
	aS = df
	bM = bI
	bN = bJ
	aT = bK
ac:
	gP = m.G1
	if gP == 0 {
		goto ad
	}
	dh = bL
	di = aS
	bO = bM
	bP = bN
	dj = aT
ae:
	gR = m.G1
	if gR != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c+120))) = bO
	*(*int32)(unsafe.Add(a, uint32(c+116))) = q & -15732481
	gS = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	dk = 17014558
	dl = gS
	dm = dk
	dn = dk
ag:
	T = dh
	aU = dl
	t = dm
	do = bP
	I = dj
	u = dn
ah:
	gT = m.G1
	if gT != 0 {
		goto ai
	}
	aV = c + 108
aj:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 4) != 0 {
		goto ak
	}
	bX = aU
al:
	hy = m.G1
	if hy == 0 {
		goto am
	}
	a1 = bX
	J = aV
	x = q
an:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(d == 5) != 0 {
		goto ao
	}
	K = a1
ap:
	hE = m.G1
	if hE == 0 {
		goto aq
	}
ar:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(d == 6) != 0 {
		goto as
	}
	a8 = T
at:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	iO = m.G1
	if iO == 0 {
		goto aw
	}
	a9 = a8
	b2 = K
	V = t
	b3 = J
	ba = u
	bb = x
	bc = I
f:
	iP = m.G1
	if iP == 0 {
		goto ax
	}
	dK = b2
	dL = b3
ay:
	v = a9
	dM = dK
	dN = V
	y = dL
	z = ba
	A = bb
	B = bc
az:
	iQ = m.G1
	if iQ == 0 {
		goto aA
	}
	b5 = c
	b6 = dM
	W = dN
aB:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 8) != 0 {
		goto aC
	}
	be = b5
aD:
	jn = m.G1
	if jn == 0 {
		goto aE
	}
	al = be
	bf = b6
aF:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	ce = v
aH:
	jX = m.G1
	if jX == 0 {
		goto aI
	}
	cf = ce
aJ:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
aL:
	j0 = m.G1
	if j0 == 0 {
		goto aM
	}
	am = cf
	N = al
	d6 = bf
	d7 = W
	an = y
	ao = z
	ap = A
	aq = B
aN:
	j1 = m.G1
	if j1 == 0 {
		goto aO
	}
	ch = d6
	bh = d7
aP:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(d == 11) != 0 {
		goto aQ
	}
	as = bh
aR:
	kB = m.G1
	if kB == 0 {
		goto aS
	}
	eq = ch
aT:
	bj = am
	bk = N
	er = eq
	bl = as
	cm = an
	cn = ao
	co = ap
	cp = aq
aU:
	kC = m.G1
	if kC == 0 {
		goto aV
	}
	bm = bk
	bn = er
aW:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 12) != 0 {
		goto aX
	}
	eC = bj
aY:
	lj = m.G1
	if lj == 0 {
		goto aZ
	}
a0:
	C = eC
	au = bm
	av = bn
	aw = bl
	aa = cm
	ax = cn
	ay = co
	az = cp
b:
	lk = m.G1
	if lk == 0 {
		goto a1
	}
	cx = au
a2:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(d == 13) != 0 {
		goto a3
	}
	eT = C
a4:
	l4 = m.G1
	if l4 == 0 {
		goto a5
	}
a6:
	cF = eT
g:
	l5 = m.G1
	if l5 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 40
	eY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	e0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = eZ
	c = e8
	aC = e0
	cG = e1
	cH = e2
	cI = e3
	bs = e4
	bt = e5
	cJ = e6
	aD = e7
	goto x
a:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = n
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = l
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 40
	m.StepsLeft = b
	return 0
y:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	d = ff
	goto z
A:
	fh = m.G0
	cK = fh - 16
	m.G0 = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c+68)))
	bu = base.B2i32(cL == 0)
	bv = cL
	ae = cK
	goto B
C:
	if bu == 0 {
		goto a8
	}
a9:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if fk&16 != 0 {
		goto h
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c+77))))
	if fl&61951 == 0 {
		cF = s
		goto g
	}
h:
	cM = c + 112
	fm = *(*int32)(unsafe.Add(a, uint32(cM)))
	bw = base.B2i32(fm == 0)
	aE = cM
	goto D
a8:
	fj = *(*int32)(unsafe.Add(a, _consts[71]))
	if fj != bv {
		goto h
	}
	goto a9
E:
	if bw != 0 {
		*(*int32)(unsafe.Add(a, uint32(aE))) = 1
		cO = *(*int32)(unsafe.Add(a, uint32(c+68)))
		cP = *(*int32)(unsafe.Add(a, uint32(c+76)))
		fp = *(*int32)(unsafe.Add(a, uint32(c+80)))
		aF = cO
		O = fp
		aG = base.B2i32(cO == 0)
		p = cP & -3841
		q = cP
		goto F
	}
	cN = c + 104
	fo = *(*int32)(unsafe.Add(a, uint32(cN)))
	a9 = s
	b2 = cN
	V = fo
	b3 = aE
	ba = bs
	bb = bt
	bc = aD
	goto f
G:
	if aG == 0 {
		goto ba
	}
	cR = aG
	cS = aD
bb:
	*(*int64)(unsafe.Add(a, uint32(c+116))) = 8589934592
	D = c + 104
	P = cR
	Q = cS
	goto H
ba:
	af = *(*int32)(unsafe.Add(a, _consts[71]))
	aH = *(*int32)(unsafe.Add(a, uint32(c+72)))
	cQ = base.B2i32(aF != af)
	if aF != af {
		bB = s
		bC = cQ
		bD = O
		aP = aH
		bE = af
		goto R
	}
	if aH != 0 {
		S = s
		bF = cQ
		G = O
		H = aH
		bG = af
		goto e
	}
	cR = aH
	cS = af
	goto bb
I:
	cU = 17014558
	m.StepsLeft = b - 1
	fs = Fn10383(m, cU, cU, p, O)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = s
		f = c
		g = D
		h = O
		i = P
		j = p
		k = q
		l = Q
		n = 0
		goto a
	}
	E = fs
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		bH = s
		df = D
		bI = E
		bJ = P
		bK = Q
		goto aa
	}
	goto L
M:
	cV = 17014558
	cW = 0
	fw = m.G1
	if fw == 2 {
		goto bc
	}
	R = cV
	bx = cV
	by = p
	bz = cW
bd:
	fF = m.G1
	if fF == 2 {
		goto be
	}
	ag = cW
bf:
	fM = m.G1
	cX = 0
	if base.B2i32(fM == cX)|base.B2i32(ag == cX) != 0 {
		goto bg
	}
	F = bz
bh:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(ag == 1) != 0 {
		goto bi
	}
bj:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(ag == 2) != 0 {
		goto bk
	}
	c0 = R
bl:
	fU = m.G1
	if fU == 0 {
		goto bm
	}
	aJ = c0
bn:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(ag == 3) != 0 {
		goto bo
	}
	c1 = aJ
bp:
	fZ = m.G1
	if fZ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c3 = 1
	f9 = m.G1
	if f9 == c3 {
		e = s
		f = c
		g = D
		h = E
		i = P
		j = p
		k = q
		l = Q
		n = c3
		goto a
	}
	aO = c2
	goto N
bc:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 16
	fA = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(aI)))
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	R = fB
	bx = fE
	by = fC
	bz = fD
	goto bd
c:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = aM
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aL
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	c2 = 0
	goto i
be:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	ag = fL
	goto bf
bg:
	m.StepsLeft = b - 1
	fN = Fn9418(m, 16977547, 26)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aK = R
		aL = bz
		aM = 0
		goto c
	}
	F = fN
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn10379(m, R, bx, by, F)
	a = m.M
	b = m.StepsLeft
	cY = 1
	fQ = m.G1
	if fQ == cY {
		aK = R
		aL = F
		aM = cY
		goto c
	}
	goto bj
bk:
	cZ = 1
	m.StepsLeft = b - 1
	fS = Fn9433(m, F, 16977507, cZ)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == cZ {
		aK = R
		aL = F
		aM = 2
		goto c
	}
	c0 = fS
	goto bl
bm:
	fV = *(*int32)(unsafe.Add(a, _consts[72]))
	aJ = fV
	goto bn
bo:
	m.StepsLeft = b - 1
	fX = Fn4963(m, aJ, F)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aK = aJ
		aL = F
		aM = 3
		goto c
	}
	c1 = fX
	goto bp
bq:
	c2 = c1
	goto i
O:
	gb = m.G1
	if gb == 2 {
		goto br
	}
	bA = aO
bs:
	gi = m.G1
	gj = m.G1
	if gj == 2 {
		goto bt
	}
	c4 = 0
bu:
	if base.B2i32(gi == 0)|base.B2i32(c4 == 0) != 0 {
		goto bv
	}
bw:
	gs = m.G1
	if gs == 0 {
		goto bx
	}
by:
	gD = m.G1
	if gD == 1 {
		e = aO
		f = c
		g = D
		h = E
		i = P
		j = p
		k = q
		l = Q
		n = 2
		goto a
	}
	goto P
br:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	bA = gh
	goto bs
bz:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	c5 = 4
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + c5
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = bA
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + c5
	goto by
bt:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	c4 = gq
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5154(m, bA, 6, 10)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bz
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if aP != 0 {
		S = bB
		bF = bC
		G = bD
		H = aP
		bG = bE
		goto e
	}
	c6 = c + 68
	gG = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = c6
	c8 = gG
	goto T
U:
	c9 = H + 4
	gI = *(*int32)(unsafe.Add(a, uint32(c9)))
	aQ = gI
	ah = c9
	goto V
W:
	m.StepsLeft = b - 1
	gK = Fn10371(m, aQ)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		e = S
		f = c
		g = aQ
		h = G
		i = H
		j = p
		k = q
		l = ah
		n = 3
		goto a
	}
	aR = gK
	goto X
Y:
	if aR != 0 {
		bL = S
		aS = aR
		bM = G
		bN = H
		aT = ah
		goto ac
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c+78))))
	da = gN & 240
	if da != 0 {
		dh = S
		di = da
		bO = G
		bP = H
		dj = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c+120))) = G
	*(*int32)(unsafe.Add(a, uint32(c+116))) = p
	db = c + 104
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = db
	de = dc
	goto Z
ab:
	dg = c + 108
	*(*int32)(unsafe.Add(a, uint32(dg))) = 2
	a9 = bH
	b2 = dg
	V = bI
	b3 = bJ
	ba = p
	bb = q
	bc = bK
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(c+120))) = bM
	*(*int32)(unsafe.Add(a, uint32(c+116))) = q & -15732481
	gQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	T = bL
	aU = aS
	t = gQ
	do = bN
	I = aT
	u = aS
	goto ah
af:
	dl = di
	dm = bO
	dn = p
	goto ag
ai:
	aV = do
	goto aj
ak:
	aW = 0
	gV = m.G1
	if gV == 2 {
		goto bA
	}
	aY = aU
	bQ = aW
	bR = aW
	bS = aW
bB:
	g4 = m.G1
	if g4 == 2 {
		goto bC
	}
	bT = aW
bD:
	hb = m.G1
	if hb == 0 {
		goto bE
	}
	aZ = aY
bF:
	hd = m.G1
	dp = 0
	if base.B2i32(hd == dp)|base.B2i32(bT == dp) != 0 {
		goto bG
	}
bH:
	hf = m.G1
	if hf == 0 {
		goto bI
	}
	ai = aZ
bJ:
	hg = m.G1
	if hg == 0 {
		goto bK
	}
	bU = bQ
	bV = bR
	bW = bS
bL:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(bT == 1) != 0 {
		goto bM
	}
	ds = ai
bN:
	hn = m.G1
	if hn == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hx = m.G1
	if hx == 1 {
		e = T
		f = c
		g = aU
		h = t
		i = aV
		j = u
		k = q
		l = I
		n = 4
		goto a
	}
	bX = dy
	goto al
bA:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 16
	gZ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	g1 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = g0
	bQ = g3
	bR = g1
	bS = g2
	goto bB
k:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = dx
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dt
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = du
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 16
	dy = 0
	goto j
bC:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	bT = ha
	goto bD
bE:
	if aY != 0 {
		ai = aY
		goto bJ
	}
	hc = *(*int32)(unsafe.Add(a, _consts[44]))
	aZ = hc
	goto bF
bG:
	dq = 0
	m.StepsLeft = b - 1
	Fn4959(m, aZ, 16846072, dq)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		dt = aZ
		du = bQ
		dv = bR
		dw = bS
		dx = dq
		goto k
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	hh = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	hi = Fn12576(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hj = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	bU = hi
	bV = hj
	bW = hh
	goto bL
bM:
	m.StepsLeft = b - 1
	hl = Fn9388(m, bW, ai, bU, bV)
	a = m.M
	b = m.StepsLeft
	dr = 1
	hm = m.G1
	if hm == dr {
		dt = ai
		du = bU
		dv = bV
		dw = bW
		dx = dr
		goto k
	}
	ds = hl
	goto bN
bO:
	dy = ds
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bX
	hz = *(*int32)(unsafe.Add(a, uint32(c+76)))
	hA = *(*int32)(unsafe.Add(a, uint32(c+80)))
	a1 = hA
	J = c + 104
	x = hz & 15728895
	goto an
ao:
	m.StepsLeft = b - 1
	hC = Fn10383(m, u, t, x, a1)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		e = T
		f = c
		g = a1
		h = t
		i = J
		j = u
		k = x
		l = I
		n = 5
		goto a
	}
	K = hC
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		v = T
		dM = K
		dN = t
		y = J
		z = u
		A = x
		B = I
		goto az
	}
	goto ar
as:
	dz = 0
	hG = m.G1
	if hG == 2 {
		goto bP
	}
	U = u
	bY = t
	bZ = x
	b0 = dz
bQ:
	hP = m.G1
	if hP == 2 {
		goto bR
	}
	aj = dz
bS:
	hW = m.G1
	dA = 0
	if base.B2i32(hW == dA)|base.B2i32(aj == dA) != 0 {
		goto bT
	}
	L = b0
bU:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(aj == 1) != 0 {
		goto bV
	}
bW:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(aj == 2) != 0 {
		goto bX
	}
	dD = U
bY:
	h4 = m.G1
	if h4 == 0 {
		goto bZ
	}
	a3 = dD
b0:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aj == 3) != 0 {
		goto b1
	}
	dE = a3
b2:
	h9 = m.G1
	if h9 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ik = m.G1
	if ik == 1 {
		e = T
		f = c
		g = K
		h = t
		i = J
		j = u
		k = x
		l = I
		n = 6
		goto a
	}
	a8 = dF
	goto at
bP:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 16
	hK = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(a2)))
	hM = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	U = hL
	bY = hO
	bZ = hM
	b0 = hN
	goto bQ
d:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = a6
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a4
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a5
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 16
	dF = 0
	goto l
bR:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	aj = hV
	goto bS
bT:
	m.StepsLeft = b - 1
	hX = Fn9418(m, 16977547, 26)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		a4 = U
		a5 = b0
		a6 = 0
		goto d
	}
	L = hX
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn10379(m, U, bY, bZ, L)
	a = m.M
	b = m.StepsLeft
	dB = 1
	h0 = m.G1
	if h0 == dB {
		a4 = U
		a5 = L
		a6 = dB
		goto d
	}
	goto bW
bX:
	dC = 1
	m.StepsLeft = b - 1
	h2 = Fn9433(m, L, 16977507, dC)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == dC {
		a4 = U
		a5 = L
		a6 = 2
		goto d
	}
	dD = h2
	goto bY
bZ:
	h5 = *(*int32)(unsafe.Add(a, _consts[72]))
	a3 = h5
	goto b0
b1:
	m.StepsLeft = b - 1
	h7 = Fn4963(m, a3, L)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		a4 = a3
		a5 = L
		a6 = 3
		goto d
	}
	dE = h7
	goto b2
b3:
	dF = dE
	goto l
au:
	im = m.G1
	if im == 2 {
		goto b4
	}
	b1 = a8
b5:
	it = m.G1
	iu = m.G1
	if iu == 2 {
		goto b6
	}
	dG = 0
b7:
	if base.B2i32(it == 0)|base.B2i32(dG == 0) != 0 {
		goto b8
	}
b9:
	iC = m.G1
	if iC == 0 {
		goto ca
	}
cb:
	iN = m.G1
	if iN == 1 {
		e = a8
		f = c
		g = K
		h = t
		i = J
		j = u
		k = x
		l = I
		n = 7
		goto a
	}
	goto av
b4:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	b1 = is
	goto b5
cc:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + dH
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = b1
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + dH
	goto cb
b6:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dG = iA
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5154(m, b1, 6, 10)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto cc
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dI = c + 104
	dJ = base.B2i32(V == 0)
	if V == 0 {
		am = a9
		N = c
		d6 = dJ
		d7 = V
		an = dI
		ao = ba
		ap = bb
		aq = bc
		goto aN
	}
	dK = dJ
	dL = dI
	goto ay
aA:
	ak = *(*int32)(unsafe.Add(a, uint32(c+108)))
	b4 = base.B2i32(ak != 2)
	if ak != 2 {
		bj = v
		bk = c
		er = b4
		bl = ak
		cm = y
		cn = z
		co = A
		cp = B
		goto aU
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dP = base.B2i32(dO&4100 != 4096)
	if dO&4100 != 4096 {
		C = v
		au = dP
		av = b4
		aw = ak
		aa = y
		ax = z
		ay = A
		az = B
		goto b
	}
	b5 = dP
	b6 = b4
	W = ak
	goto aB
aC:
	dQ = 0
	iS = m.G1
	if iS == 2 {
		goto cd
	}
	bd = v
	dS = dQ
ce:
	iZ = m.G1
	if iZ != 0 {
		goto cf
	}
	b7 = 0
cg:
	i0 = m.G1
	i1 = m.G1
	if i1 == 2 {
		goto ch
	}
	dT = dQ
ci:
	if base.B2i32(i0 == 0)|base.B2i32(dT == 0) != 0 {
		goto cj
	}
	b8 = bd
ck:
	ja = m.G1
	if ja == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jm = m.G1
	if jm == 1 {
		e = v
		f = b5
		g = b6
		h = W
		i = y
		j = z
		k = A
		l = B
		n = 8
		goto a
	}
	be = dW
	goto aD
cm:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bd
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = b7
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 8
	dW = 0
	goto m
cd:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 8
	iW = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(dR)))
	iY = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	bd = iX
	dS = iY
	goto ce
cf:
	b7 = dS
	goto cg
ch:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	dT = i7
	goto ci
cj:
	m.StepsLeft = b - 1
	i8 = Fn4484(m, bd)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto cm
	}
	b8 = i8
	goto ck
cl:
	if b8 < 0 {
		b9 = b7
		goto n
	}
	dU = b8 & 16777215
	jb = *(*int32)(unsafe.Add(a, _consts[73]))
	if jb <= dU {
		b9 = 0
		goto n
	}
	jc = *(*int32)(unsafe.Add(a, uint32(dU<<4)+uint32(_consts[74])))
	b9 = jc
n:
	dW = b9
	goto m
aE:
	jo = *(*int32)(unsafe.Add(a, uint32(be+12)))
	ca = base.B2i32(jo != 1)
	if ca == 0 {
		goto cn
	}
co:
	jq = *(*int32)(unsafe.Add(a, _consts[44]))
	al = jq
	bf = ca
	goto aF
cn:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(be+71))))
	jp = base.B2i32(dX&1 == 0)
	if dX&1 == 0 {
		C = v
		au = jp
		av = ca
		aw = W
		aa = y
		ax = z
		ay = A
		az = B
		goto b
	}
	goto co
aG:
	dY = 0
	js = m.G1
	if js == 2 {
		goto cp
	}
	bg = v
	d0 = dY
cq:
	jz = m.G1
	if jz != 0 {
		goto cr
	}
	cb = 0
cs:
	jA = m.G1
	jB = m.G1
	if jB == 2 {
		goto ct
	}
	d1 = dY
cu:
	if base.B2i32(jA == 0)|base.B2i32(d1 == 0) != 0 {
		goto cv
	}
	cc = bg
cw:
	jK = m.G1
	if jK == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jW = m.G1
	if jW == 1 {
		e = v
		f = al
		g = bf
		h = W
		i = y
		j = z
		k = A
		l = B
		n = 9
		goto a
	}
	ce = d4
	goto aH
cy:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bg
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = cb
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 8
	d4 = 0
	goto o
cp:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 8
	jw = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(dZ)))
	jy = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	bg = jx
	d0 = jy
	goto cq
cr:
	cb = d0
	goto cs
ct:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	d1 = jH
	goto cu
cv:
	m.StepsLeft = b - 1
	jI = Fn4484(m, bg)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		goto cy
	}
	cc = jI
	goto cw
cx:
	if cc < 0 {
		cd = cb
		goto p
	}
	d2 = cc & 16777215
	jL = *(*int32)(unsafe.Add(a, _consts[73]))
	if jL <= d2 {
		cd = 0
		goto p
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d2<<4)+uint32(_consts[74])))
	cd = jM
p:
	d4 = cd
	goto o
aI:
	d5 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = d5
	cf = d5
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16816458, ae)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		e = cf
		f = al
		g = bf
		h = W
		i = y
		j = z
		k = A
		l = B
		n = 10
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	d8 = N + 72
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d9 == 0 {
		goto cz
	}
	ed = d8
	ee = d9
cA:
	ch = ed
	bh = ee
	goto aP
cz:
	cg = N + 68
	ea = *(*int32)(unsafe.Add(a, uint32(cg)))
	eb = *(*int32)(unsafe.Add(a, _consts[71]))
	ec = base.B2i32(ea == eb)
	if ea == eb {
		C = am
		au = N
		av = ec
		aw = cg
		aa = an
		ax = ao
		ay = ap
		az = aq
		goto b
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ed = ec
	ee = j2
	goto cA
aQ:
	ef = 0
	j4 = m.G1
	if j4 == 2 {
		goto cB
	}
	bi = bh
	eh = ef
cC:
	kb = m.G1
	if kb == 2 {
		goto cD
	}
	ei = ef
cE:
	ki = m.G1
	if ki == 0 {
		goto cF
	}
	ar = eh
cG:
	kk = m.G1
	if kk == 0 {
		goto cH
	}
	ck = bi
cI:
	kn = m.G1
	em = 0
	if base.B2i32(kn == em)|base.B2i32(ei == em) != 0 {
		goto cJ
	}
cK:
	kp = m.G1
	if kp == 0 {
		goto cL
	}
	cl = ck
q:
	kq = m.G1
	if kq == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kA = m.G1
	if kA == 1 {
		e = am
		f = N
		g = ch
		h = bh
		i = an
		j = ao
		k = ap
		l = aq
		n = 11
		goto a
	}
	as = eo
	goto aR
cB:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 8
	j8 = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(eg)))
	ka = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	bi = j9
	eh = ka
	goto cC
cN:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = 0
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ck
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = ar
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 8
	eo = 0
	goto r
cD:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ei = kh
	goto cE
cF:
	kj = m.G0
	ej = kj - 16
	m.G0 = ej
	ar = ej
	goto cG
cH:
	if bi == 0 {
		goto cO
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bi+68)))
	ci = kl & 16777215
	ek = base.B2i32(255 < uint32(ci))
	if ek == 0 {
		goto cP
	}
	el = ek
cQ:
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	ck = el
	goto cI
cO:
	cl = 2
	goto q
cP:
	km = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	cj = Fn3917(m, km, ci)
	a = m.M
	b = m.StepsLeft
	if cj != 2 {
		cl = cj
		goto q
	}
	el = cj
	goto cQ
cJ:
	m.StepsLeft = b - 1
	Fn4989(m, 16795147, ar)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		goto cN
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	m.G0 = ar + 16
	eo = cl
	goto r
aS:
	ep = base.B2i32(as == 2)
	if as == 2 {
		C = am
		au = N
		av = ep
		aw = as
		aa = an
		ax = ao
		ay = ap
		az = aq
		goto b
	}
	eq = ep
	goto aT
aV:
	kD = *(*int32)(unsafe.Add(a, uint32(bk+116)))
	kE = *(*int32)(unsafe.Add(a, uint32(bk+120)))
	bm = kE
	bn = kD
	goto aW
aX:
	cq = 0
	kG = m.G1
	if kG == 2 {
		goto cR
	}
	at = bj
	cr = bl
	bo = bn
	cs = bm
	es = cq
	et = cq
cS:
	kR = m.G1
	if kR == 2 {
		goto cT
	}
	ct = cq
cU:
	kY = m.G1
	if kY == 0 {
		goto cV
	}
	bp = cr
	bq = es
	cu = et
cW:
	k0 = m.G1
	eu = 0
	if base.B2i32(k0 == eu)|base.B2i32(ct == eu) != 0 {
		goto cX
	}
	cv = bp
cY:
	k3 = m.G1
	if k3 == 0 {
		goto cZ
	}
	cw = bo
c0:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(ct == 1) != 0 {
		goto c1
	}
	ex = at
c2:
	k8 = m.G1
	if k8 == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	li = m.G1
	if li == 1 {
		e = bj
		f = bm
		g = bn
		h = bl
		i = cm
		j = cn
		k = co
		l = cp
		n = 12
		goto a
	}
	eC = eB
	goto aY
cR:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 24
	kK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(X)))
	kM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(X)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(X)+20))
	kQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	at = kL
	cr = kQ
	bo = kM
	cs = kN
	es = kO
	et = kP
	goto cS
t:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = eA
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = at
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = cu
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 24
	eB = 0
	goto s
cT:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	ct = kX
	goto cU
cV:
	kZ = m.G0
	Y = kZ - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = at
	bp = Y + 12
	bq = Y
	cu = Y + 8
	goto cW
cX:
	ev = 1
	m.StepsLeft = b - 1
	k1 = Fn10385(m, ev, bp, cu, bo, cs)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == ev {
		ey = bp
		ez = bo
		eA = 0
		goto t
	}
	cv = k1
	goto cY
cZ:
	k4 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	cw = k4
	goto c0
c1:
	m.StepsLeft = b - 1
	k6 = Fn10386(m, cw, at, cv)
	a = m.M
	b = m.StepsLeft
	ew = 1
	k7 = m.G1
	if k7 == ew {
		ey = cv
		ez = cw
		eA = ew
		goto t
	}
	ex = k6
	goto c2
c3:
	m.G0 = bq + 16
	eB = ex
	goto s
aZ:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 1
	goto a0
a1:
	eD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if eD == 0 {
		cF = C
		goto g
	}
	cx = eD
	goto a2
a3:
	br = 0
	lm = m.G1
	if lm == 2 {
		goto c4
	}
	cy = cx
	aA = C
	cz = 131072
	eE = br
	eF = br
	eG = br
c5:
	lx = m.G1
	if lx == 2 {
		goto c6
	}
	cA = br
c7:
	lE = m.G1
	if lE == 0 {
		goto c8
	}
	cB = eE
	ac = eF
	cC = eG
c9:
	lH = m.G1
	eJ = 0
	if base.B2i32(lH == eJ)|base.B2i32(cA == eJ) != 0 {
		goto da
	}
	aB = aA
db:
	lK = m.G1
	if lK == 0 {
		goto dc
	}
	cD = aB
	cE = cB
dd:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(cA == 1) != 0 {
		goto de
	}
	eO = cD
df:
	lQ = m.G1
	if lQ == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	l3 = m.G1
	if l3 == 1 {
		e = C
		f = cx
		g = av
		h = aw
		i = aa
		j = ax
		k = ay
		l = az
		n = 13
		goto a
	}
	eT = eS
	goto a4
c4:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 24
	lq = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(ab)))
	ls = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	lv = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	lw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cy = lr
	aA = lw
	cz = ls
	eE = lt
	eF = lu
	eG = lv
	goto c5
v:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = eR
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = cC
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 24
	eS = 0
	goto u
c6:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	cA = lD
	goto c7
c8:
	lF = m.G0
	eH = lF - 16
	m.G0 = eH
	eI = aA + 12
	lG = *(*int32)(unsafe.Add(a, uint32(eI)))
	cB = eI
	ac = eH
	cC = lG
	goto c9
da:
	m.StepsLeft = b - 1
	lI = Fn9441(m, aA)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		eP = aA
		eQ = cB
		eR = 0
		goto v
	}
	aB = lI
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aB
	eK = aB + 16
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	lL = base.B2i32(eL&32 == 0)
	if eL&32 == 0 {
		goto dh
	}
	lM = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = lM
di:
	cD = lL
	cE = eM
	goto dd
dh:
	eM = eK
	goto di
de:
	m.StepsLeft = b - 1
	lO = Fn10373(m, cy, cE, cC, 2, cz)
	a = m.M
	b = m.StepsLeft
	eN = 1
	lP = m.G1
	if lP == eN {
		eP = cD
		eQ = cE
		eR = eN
		goto v
	}
	eO = lO
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ac + 12
	m.G0 = ac + 16
	eS = eO
	goto u
a5:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 1
	goto a6
a7:
	m.G0 = ae + 16
	m.StepsLeft = b
	return cF
}
func Fn6519(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dV, dW, dX, dY, dZ, t, d0, d1, d2, d3, d4, d5, n, A, bX int32
	var B, bY, C, d6, d7, d8, d9, ea, eb, ec, e, ed, ee, bZ, u, o int32
	var ef, eg, b0, b1, aV, X, D, eh, E, b2, aW, aX, aY, ei, b3, ej int32
	var ek, b4, f, el, b5, b6, em, b7, c, F, en, b8, b9, eo, ep, eq int32
	var er, es, aZ, et, eu, ev, Y, a0, ca, ew, ex, ey, ez, eA, eB, eC int32
	var cb, eD, eE, a1, eF, cc, cd, eG, eH, ce, eI, eJ, eK, eL, eM, eN int32
	var eO, a2, eP, eQ, eR, cf, cg, eS, d, eT, eU, Z, eV, aa, eW, eX int32
	var eY, eZ, e0, ab, e1, e2, e3, e4, a3, ch, ci, cj, e5, e6, e7, e8 int32
	var e9, fa, fb, a4, fc, fd, a5, fe, ac, ad, a6, ae, ff, ck, fg, fh int32
	var af, fi, fj, cl, cm, fk, fl, cn, fm, co, cp, fn, cq, cr, fo, fp int32
	var fq, fr, fs, ft, ag, fu, fv, fw, cs, fx, ah, fy, a7, fz, fA, fB int32
	var fC, fD, a8, fE, fF, fG, a9, r, ct, fH, fI, fJ, fK, fL, fM, fN int32
	var ba, fO, fP, bb, cu, ai, fQ, fR, fS, cv, fT, fU, bc, fV, aj, fW int32
	var fX, cw, fY, cx, fZ, cy, cz, f0, f1, f2, f3, f4, f5, bd, f6, f7 int32
	var f8, cA, f9, cB, ga, cC, ak, al, gb, gc, gd, cD, ge, cE, cF, be int32
	var G, gf, cG, gg, gh, gi, gj, gk, am, gl, gm, gn, gp, bf, bg, H int32
	var cH, gq, gr, gs, gt, gu, gv, gw, cI, gx, gy, bh, bi, gz, cJ, gA int32
	var gB, cK, gC, gD, gE, gF, gG, gH, gI, an, gJ, gK, gL, cL, gM, ao int32
	var gN, cM, gO, gP, gQ, cN, cO, gR, gS, cP, cQ, ap, aq, cR, cS, gT int32
	var gU, gV, cT, gW, gX, cU, I, gY, gZ, ar, cV, g0, g1, g2, cW, g3 int32
	var g4, cX, J, g5, g6, as, cY, g7, g8, g9, cZ, ha, hb, c0, K, hc int32
	var hd, at, c1, he, hf, hg, c2, hh, hi, c3, L, hj, hk, p, c4, hl int32
	var hm, hn, c5, ho, hp, c6, bj, hq, bk, hr, c7, c8, bl, hs, au, ht int32
	var hu, hv, hw, hx, av, hy, hz, hA, hB, aw, bm, c9, bn, hC, hD, hE int32
	var hF, hG, hH, hI, ax, hJ, hK, ay, hL, da, bo, v, w, x, hM, q int32
	var hN, db, dc, az, N, aA, bp, hO, aB, bq, br, hP, dd, hQ, hR, bs int32
	var hS, de, hT, aC, hU, bt, df, dg, bu, dh, di, dj, hV, dk, bv, bw int32
	var bx, hW, hX, aD, hY, dl, hZ, h0, O, aE, aF, aG, h1, h2, h3, by int32
	var bz, bA, bB, bC, h4, h5, h6, h7, h8, h9, aH, ia, ib, ic, dm, id int32
	var bD, ie, dn, do, bE, ig, ih, ii, dp, bF, ij, ik, P, il, dq, im int32
	var in, io, dr, bG, ip, aI, iq, ir, is, it, iu, aJ, iv, iw, ix, iy int32
	var bH, ds, dt, du, iz, iA, iB, iC, iD, iE, iF, bI, iG, iH, bJ, bK int32
	var iI, dv, bL, dw, dx, dy, iJ, dz, Q, bM, R, aK, bN, aL, iK, iL int32
	var dA, iM, iN, iO, dB, dC, bO, aM, bP, iP, aN, bQ, bR, iQ, dD, iR int32
	var iS, dE, iT, dF, bS, iU, bT, dG, iV, dH, aO, iW, dI, dJ, dK, dL int32
	var iX, iY, iZ, i0, i1, i2, aP, i3, i4, i5, S, i6, bU, i7, i8, T int32
	var dM, i9, ja, jb, dN, dO, jc, jd, U, je, dP, jf, jg, jh, dQ, dR int32
	var ji, aQ, y, jj, jk, jl, V, jm, dS, jn, jo, jp, dT, bV, jq, dU int32
	var jr, js, bW, jt, W, aR, aS, aT, aU, ju, jv, jw, g, h, i, j int32
	var k, l, jx, jy, jz, jA, jB, jC, z, jD, jE, jF int32
	s = 0
	dV = m.G1
	if dV == 2 {
		goto q
	}
	n = l0
	A = s
	bX = s
	B = s
	bY = s
	C = s
r:
	d6 = m.G1
	if d6 == 2 {
		goto s
	}
	e = s
t:
	ed = m.G1
	if ed == 0 {
		goto u
	}
	u = bX
	o = bY
v:
	ef = m.G1
	if ef == 0 {
		goto w
	}
	aV = A
	X = u
	D = B
x:
	eh = m.G1
	if eh == 0 {
		goto y
	}
	aX = aV
	aY = C
z:
	ei = m.G1
	b3 = 0
	if base.B2i32(ei == b3)|base.B2i32(e == b3) != 0 {
		goto A
	}
B:
	ek = m.G1
	if ek == 0 {
		goto C
	}
	b4 = aX
	f = aY
D:
	el = m.G1
	if el == 0 {
		goto E
	}
	c = b4
	F = X
F:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	d = D
H:
	eT = m.G1
	if eT == 0 {
		goto I
	}
	Z = n
J:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	ah = Z
L:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	cB = ah
N:
	ga = m.G1
	if ga == 0 {
		goto O
	}
	ak = cB
	al = F
P:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	cD = ak
R:
	ge = m.G1
	if ge == 0 {
		goto S
	}
	be = cD
	G = al
T:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	ao = be
V:
	gN = m.G1
	if G != 0 {
		goto W
	}
	cM = 1
X:
	if cM != 0 {
		goto Y
	}
	cO = ao
Z:
	gR = m.G1
	gS = m.G1
	if gS != 0 {
		goto aa
	}
	cP = c + 8
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ap = cQ
	aq = cP
	cR = base.B2i32(cQ&1 == 0)
ab:
	if cR != 0 {
		goto ac
	}
	cS = 1
ad:
	if cS != 0 {
		goto ae
	}
	I = ap
af:
	gY = m.G1
	gZ = m.G1
	if gZ != 0 {
		goto ag
	}
	ar = base.B2i32(I&2 == 0)
ah:
	if ar != 0 {
		goto ai
	}
	cV = 1
aj:
	if cV != 0 {
		goto ak
	}
	J = I
al:
	g5 = m.G1
	g6 = m.G1
	if g6 != 0 {
		goto am
	}
	as = base.B2i32(J&4 == 0)
an:
	if as != 0 {
		goto ao
	}
	cY = 1
ap:
	if cY != 0 {
		goto aq
	}
	K = J
ar:
	hc = m.G1
	hd = m.G1
	if hd != 0 {
		goto as
	}
	at = base.B2i32(K&256 == 0)
at:
	if at != 0 {
		goto au
	}
	c1 = 1
av:
	if c1 != 0 {
		goto aw
	}
	L = K
ax:
	hj = m.G1
	hk = m.G1
	if hk != 0 {
		goto ay
	}
	p = base.B2i32(L&8 == 0)
az:
	if p != 0 {
		goto aA
	}
	c4 = 1
aB:
	if c4 != 0 {
		goto aC
	}
	bj = L
aD:
	hq = m.G1
	if hq != 0 {
		goto aE
	}
	bk = base.B2i32(bj&512 == 0)
aF:
	hr = m.G1
	if bk|hr == 0 {
		goto aG
	}
	bl = bk
aH:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(e == 12) != 0 {
		goto aI
	}
	bD = bl
aJ:
	ie = m.G1
	if ie == 0 {
		goto aK
	}
	bE = bD
aL:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 13) != 0 {
		goto aM
	}
	dp = bE
aN:
	bF = dp
g:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	P = bF
aP:
	il = m.G1
	if P != 0 {
		goto aQ
	}
	dq = 1
aR:
	if dq != 0 {
		goto aS
	}
	bG = P
aT:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 15) != 0 {
		goto aU
	}
	bU = bG
aV:
	i7 = m.G1
	i8 = m.G1
	if i8 != 0 {
		goto aW
	}
	T = base.B2i32(bU == 0)
aX:
	if T != 0 {
		goto aY
	}
	dM = 1
aZ:
	if dM != 0 {
		goto a0
	}
	dO = T
a1:
	jc = m.G1
	if jc == 0 {
		goto a2
	}
	U = dO
a3:
	je = m.G1
	if U != 0 {
		goto a4
	}
	dP = 1
a5:
	if dP != 0 {
		goto a6
	}
	dR = U
a7:
	ji = m.G1
	if ji == 0 {
		goto a8
	}
	aQ = dR
	y = p
a9:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(e == 18) != 0 {
		goto ba
	}
	V = aQ
bb:
	jm = m.G1
	if V != 0 {
		goto bc
	}
	dS = 1
bd:
	if dS != 0 {
		goto be
	}
	bV = V
bf:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 20) != 0 {
		goto bg
	}
	bW = c
bh:
	jt = m.G1
	if jt == 0 {
		goto bi
	}
	W = bV
	aR = bW
	aS = y
	aT = d
	aU = f
c:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(e == 21) != 0 {
		goto bj
	}
bk:
	jw = m.G1
	if jw == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 24
	dZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	d1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = d0
	A = d5
	bX = d1
	B = d2
	bY = d3
	C = d4
	goto r
a:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = l
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 24
	m.StepsLeft = b
	return 0
s:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	e = ec
	goto t
u:
	ee = m.G0
	bZ = ee - 32
	m.G0 = bZ
	u = base.B2i32(n == 0)
	o = bZ
	goto v
w:
	if u != 0 {
		W = n
		aR = A
		aS = u
		aT = B
		aU = C
		goto c
	}
	if n&3 != 0 {
		W = n
		aR = A
		aS = u
		aT = B
		aU = C
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	if eg&31 != 12 {
		W = n
		aR = A
		aS = u
		aT = B
		aU = C
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	b1 = b0 & -2
	aV = b1
	X = b1
	D = b0
	goto x
y:
	E = aV
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = base.B2i32(E == 19360848)
	if E == 19360848 {
		b4 = E
		f = b2
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if aW != 0 {
		E = aW
		goto bm
	}
	aX = aW
	aY = b2
	goto z
A:
	m.StepsLeft = b - 1
	Fn4999(m, X, 19360848)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		g = n
		h = aX
		i = X
		j = D
		k = aY
		l = 0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b5 = n + 20
	b6 = D & 1
	if b6 != 0 {
		goto bn
	}
	em = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = em
bo:
	c = b7
	F = b6
	goto F
bn:
	b7 = b5
	goto bo
G:
	b8 = 2
	b9 = 0
	eo = m.G1
	if eo == b8 {
		goto bp
	}
	Y = 16943548
	a0 = b8
	ca = b9
bq:
	ew = m.G1
	if ew == 2 {
		goto br
	}
	cb = b9
bs:
	eD = m.G1
	if eD == 0 {
		goto bt
	}
	a1 = ca
bu:
	eF = m.G1
	cc = 0
	if base.B2i32(eF == cc)|base.B2i32(cb == cc) != 0 {
		goto bv
	}
	ce = Y
bw:
	eI = m.G1
	if eI == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cg = 1
	eS = m.G1
	if eS == cg {
		g = n
		h = c
		i = F
		j = D
		k = f
		l = cg
		goto a
	}
	d = cf
	goto H
bp:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	Y = et
	a0 = eu
	ca = ev
	goto bq
by:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cd
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Y
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	cf = 0
	goto h
br:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	cb = eC
	goto bs
bt:
	eE = *(*int32)(unsafe.Add(a, _consts[29]))
	a1 = eE
	goto bu
bv:
	cd = 0
	m.StepsLeft = b - 1
	eG = Fn9419(m, a1, Y, a0, cd)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto by
	}
	ce = eG
	goto bw
bx:
	cf = ce
	goto h
I:
	eU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Z = eU
	goto J
K:
	aa = 0
	eW = m.G1
	if eW == 2 {
		goto bz
	}
	a3 = Z
	ch = aa
	ci = aa
	cj = aa
bA:
	e5 = m.G1
	if e5 == 2 {
		goto bB
	}
	a4 = aa
bC:
	fc = m.G1
	if fc == 0 {
		goto bD
	}
	ac = a3
	ad = ch
	a6 = ci
	ae = cj
bE:
	ff = m.G1
	ck = 0
	if base.B2i32(ff == ck)|base.B2i32(a4 == ck) != 0 {
		goto bF
	}
	af = ac
bG:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto bH
	}
	cl = base.B2i32(af == 2)
bI:
	if cl != 0 {
		goto bJ
	}
	cm = 1
bK:
	if cm != 0 {
		goto bL
	}
	cp = ad
bM:
	fn = m.G1
	if fn == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fx = m.G1
	if fx == 1 {
		g = Z
		h = c
		i = F
		j = d
		k = f
		l = 2
		goto a
	}
	ah = cs
	goto L
bz:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a3 = e1
	ch = e3
	ci = e4
	cj = e2
	goto bA
j:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = cr
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 16
	cs = 0
	goto i
bB:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	a4 = fb
	goto bC
bD:
	fd = m.G0
	a5 = fd - 16
	m.G0 = a5
	m.StepsLeft = b - 1
	fe = Fn7493(m, a3)
	a = m.M
	b = m.StepsLeft
	ac = fe
	ad = 2
	a6 = a5
	ae = a5 + 15
	goto bE
bF:
	m.StepsLeft = b - 1
	fg = Fn10462(m, ac, ae, 4850)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		cq = ac
		cr = 0
		goto j
	}
	af = fg
	goto bG
bH:
	cl = ae
	goto bI
bJ:
	cm = fi
	goto bK
bL:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(a4 == 1) != 0 {
		goto bO
	}
	co = ad
bP:
	cp = co
	goto bM
bO:
	m.StepsLeft = b - 1
	fl = Fn9428(m, af)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fm = m.G1
	if fm == cn {
		cq = af
		cr = cn
		goto j
	}
	co = fl
	goto bP
bN:
	m.G0 = a6 + 16
	cs = cp
	goto i
M:
	a7 = 0
	fz = m.G1
	if fz == 2 {
		goto bQ
	}
	a9 = d
	r = ah
	ct = a7
bR:
	fH = m.G1
	if fH == 2 {
		goto bS
	}
	ba = a7
bT:
	fO = m.G1
	if fO == 0 {
		goto bU
	}
	cu = a7
	ai = ct
bV:
	fQ = m.G1
	if fQ == 0 {
		goto bW
	}
bX:
	fS = m.G1
	cv = 0
	if base.B2i32(fS == cv)|base.B2i32(ba == cv) != 0 {
		goto bY
	}
	bc = r
bZ:
	fV = m.G1
	if fV == 0 {
		goto b0
	}
b1:
	aj = bc
b2:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(ba == 1) != 0 {
		goto b3
	}
	cx = aj
b4:
	fZ = m.G1
	if fZ == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f9 = m.G1
	if f9 == 1 {
		g = ah
		h = c
		i = F
		j = d
		k = f
		l = 3
		goto a
	}
	cB = cA
	goto N
bQ:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 12
	fD = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	fF = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = fE
	r = fF
	ct = fG
	goto bR
l:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cz
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ai
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	cA = 0
	goto k
bS:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	ba = fN
	goto bT
bU:
	fP = m.G0
	bb = fP - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = r
	cu = base.B2i32(r == 0)
	ai = bb
	goto bV
bW:
	if cu != 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	fR = *(*int32)(unsafe.Add(a, uint32(r)))
	if fR&31 == 5 {
		aj = r
		goto b2
	}
m:
	goto bX
bY:
	m.StepsLeft = b - 1
	fT = Fn7537(m, r, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cy = r
		cz = 0
		goto l
	}
	bc = fT
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bc
	goto b1
b3:
	m.StepsLeft = b - 1
	fX = Fn9521(m, a9, aj)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fY = m.G1
	if fY == cw {
		cy = aj
		cz = cw
		goto l
	}
	cx = fX
	goto b4
b5:
	m.G0 = ai + 16
	cA = cx
	goto k
O:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cC
	ak = o + 16
	al = o + 20
	goto P
Q:
	m.StepsLeft = b - 1
	gc = Fn6516(m, c, al, ak)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		g = ak
		h = c
		i = al
		j = d
		k = f
		l = 4
		goto a
	}
	cD = gc
	goto R
S:
	cE = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cE
	be = cE
	G = cF
	goto T
U:
	cG = 0
	gg = m.G1
	if gg == 2 {
		goto b6
	}
	bf = d
	bg = 16891769
	H = o
	cH = cG
b7:
	gq = m.G1
	if gq == 2 {
		goto b8
	}
	cI = cG
b9:
	gx = m.G1
	if gx == 0 {
		goto ca
	}
	bi = cH
cb:
	gz = m.G1
	cJ = 0
	if base.B2i32(gz == cJ)|base.B2i32(cI == cJ) != 0 {
		goto cc
	}
	cK = H
cd:
	gC = m.G1
	if gC == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gM = m.G1
	if gM == 1 {
		g = be
		h = c
		i = G
		j = d
		k = f
		l = 5
		goto a
	}
	ao = cL
	goto V
b6:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 16
	gk = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(am)))
	gm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bf = gl
	bg = gm
	H = gn
	cH = gp
	goto b7
cf:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bf
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bi
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 16
	cL = 0
	goto n
b8:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cI = gw
	goto b9
ca:
	gy = m.G0
	bh = gy - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = H
	bi = bh
	goto cb
cc:
	m.StepsLeft = b - 1
	gA = Fn9272(m, bf, bg, H)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		goto cf
	}
	cK = gA
	goto cd
ce:
	m.G0 = bi + 16
	cL = cK
	goto n
W:
	cM = gN
	goto X
Y:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 6) != 0 {
		goto cg
	}
	cN = ao
ch:
	cO = cN
	goto Z
cg:
	m.StepsLeft = b - 1
	gP = Fn9433(m, d, 16926548, 5)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		g = ao
		h = c
		i = G
		j = d
		k = f
		l = 6
		goto a
	}
	cN = gP
	goto ch
aa:
	ap = cO
	aq = G
	cR = f
	goto ab
ac:
	cS = gR
	goto ad
ae:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 7) != 0 {
		goto ci
	}
	cT = ap
cj:
	gW = m.G1
	if gW != 0 {
		goto ck
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aq)))
	cU = gX
cl:
	I = cU
	goto af
ci:
	m.StepsLeft = b - 1
	gU = Fn9433(m, d, 16927382, 9)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		g = ap
		h = c
		i = aq
		j = d
		k = f
		l = 7
		goto a
	}
	cT = gU
	goto cj
ck:
	cU = cT
	goto cl
ag:
	ar = aq
	goto ah
ai:
	cV = gY
	goto aj
ak:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(e == 8) != 0 {
		goto cm
	}
	cW = I
cn:
	g3 = m.G1
	if g3 != 0 {
		goto co
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cX = g4
cp:
	J = cX
	goto al
cm:
	m.StepsLeft = b - 1
	g1 = Fn9433(m, d, 16927392, 9)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		g = I
		h = c
		i = ar
		j = d
		k = f
		l = 8
		goto a
	}
	cW = g1
	goto cn
co:
	cX = cW
	goto cp
am:
	as = ar
	goto an
ao:
	cY = g5
	goto ap
aq:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(e == 9) != 0 {
		goto cq
	}
	cZ = J
cr:
	ha = m.G1
	if ha != 0 {
		goto cs
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	c0 = hb
ct:
	K = c0
	goto ar
cq:
	m.StepsLeft = b - 1
	g8 = Fn9433(m, d, 16937376, 7)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		g = J
		h = c
		i = as
		j = d
		k = f
		l = 9
		goto a
	}
	cZ = g8
	goto cr
cs:
	c0 = cZ
	goto ct
as:
	at = as
	goto at
au:
	c1 = hc
	goto av
aw:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 10) != 0 {
		goto cu
	}
	c2 = K
cv:
	hh = m.G1
	if hh != 0 {
		goto cw
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c+8)))
	c3 = hi
cx:
	L = c3
	goto ax
cu:
	m.StepsLeft = b - 1
	hf = Fn9433(m, d, 16931316, 5)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		g = K
		h = c
		i = at
		j = d
		k = f
		l = 10
		goto a
	}
	c2 = hf
	goto cv
cw:
	c3 = c2
	goto cx
ay:
	p = at
	goto az
aA:
	c4 = hj
	goto aB
aC:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(e == 11) != 0 {
		goto cy
	}
	c5 = L
cz:
	ho = m.G1
	if ho != 0 {
		goto cA
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c+8)))
	c6 = hp
cB:
	bj = c6
	goto aD
cy:
	m.StepsLeft = b - 1
	hm = Fn9433(m, d, 16937353, 7)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		g = L
		h = c
		i = p
		j = d
		k = f
		l = 11
		goto a
	}
	c5 = hm
	goto cz
cA:
	c6 = c5
	goto cB
aE:
	bk = bj
	goto aF
aG:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c8 = base.B2i32(c7 == 2)
	if c7 == 2 {
		bF = c8
		goto g
	}
	bl = c8
	goto aH
aI:
	au = 0
	ht = m.G1
	if ht == 2 {
		goto cC
	}
	aw = c
	bm = au
	c9 = au
	bn = au
cD:
	hC = m.G1
	if hC == 2 {
		goto cE
	}
	ax = au
cF:
	hJ = m.G1
	if hJ == 0 {
		goto cG
	}
	ay = c9
cH:
	hL = m.G1
	if ay != 0 {
		goto cI
	}
	da = 1
cJ:
	if da != 0 {
		goto cK
	}
	bu = aw
	dh = bm
	di = ay
	dj = bn
cL:
	hV = m.G1
	if hV == 0 {
		goto cM
	}
	dk = bu
	bv = dh
	bw = di
	bx = dj
cN:
	hW = m.G1
	if hW == 0 {
		goto cO
	}
	aD = dk
cP:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(ax == 1) != 0 {
		goto cQ
	}
cR:
	h0 = m.G1
	if h0 == 0 {
		goto cS
	}
	O = aD
	aE = bv
	aF = bw
	aG = bx
d:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(ax == 2) != 0 {
		goto cT
	}
cU:
	h3 = m.G1
	if h3 == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	id = m.G1
	if id == 1 {
		g = bl
		h = c
		i = p
		j = d
		k = f
		l = 12
		goto a
	}
	bD = dm
	goto aJ
cC:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 16
	hx = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(av)))
	hz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = hy
	bm = hB
	c9 = hz
	bn = hA
	goto cD
e:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = bC
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = by
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bz
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 16
	dm = 0
	goto o
cE:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ax = hI
	goto cF
cG:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aw+9))))
	ay = base.B2i32(hK&2 == 0)
	goto cH
cI:
	da = hL
	goto cJ
cK:
	bo = aw
	v = bm
	w = ay
	x = bn
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto cX
	}
	az = bo
	N = v
	aA = w
	bp = x
cY:
	hO = m.G1
	if hO == 0 {
		goto cZ
	}
	br = bp
c0:
	hP = m.G1
	dd = 0
	if base.B2i32(hP == dd)|base.B2i32(ax == dd) != 0 {
		goto c1
	}
c2:
	hR = m.G1
	if hR == 0 {
		goto c3
	}
	bs = br
c4:
	hS = m.G1
	if hS == 0 {
		goto c5
	}
	df = az
	dg = aA
c6:
	bu = df
	dh = N
	di = dg
	dj = bs
	goto cL
cX:
	q = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	if q == 2 {
		dk = q
		bv = v
		bw = w
		bx = x
		goto cN
	}
	if q == 0 {
		O = q
		aE = v
		aF = w
		aG = x
		goto d
	}
	if q&3 != 0 {
		O = q
		aE = v
		aF = w
		aG = x
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(q)))
	if hN&31 != 12 {
		O = q
		aE = v
		aF = w
		aG = x
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(q+16)))
	dc = db & -2
	az = q
	N = db
	aA = dc
	bp = dc
	goto cY
cZ:
	aB = bp
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 19360848 {
		bs = aB
		goto c4
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if bq != 0 {
		aB = bq
		goto c7
	}
	br = bq
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn4999(m, aA, 19360848)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		by = az
		bz = N
		bA = aA
		bB = br
		bC = 0
		goto e
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	de = az + 20
	if N&1 == 0 {
		goto c8
	}
	aC = de
c9:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(aC+9))))
	bt = hU & 2
	if bt != 0 {
		bo = aC
		v = N
		w = bt
		x = bs
		goto cW
	}
	df = aC
	dg = bt
	goto c6
c8:
	hT = *(*int32)(unsafe.Add(a, uint32(de)))
	aC = hT
	goto c9
cM:
	dm = bu
	goto o
cO:
	hX = *(*int32)(unsafe.Add(a, _consts[76]))
	aD = hX
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn4959(m, aD, 16987112, 0)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hZ = m.G1
	if hZ == dl {
		by = aD
		bz = bv
		bA = bw
		bB = bx
		bC = dl
		goto e
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	Fn5000(m, O, 16829921)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		by = O
		bz = aE
		bA = aF
		bB = aG
		bC = 2
		goto e
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(bD+16)))
	do = base.B2i32(dn == 0)
	if dn == 0 {
		bF = do
		goto g
	}
	bE = do
	goto aL
aM:
	m.StepsLeft = b - 1
	ih = Fn9433(m, d, 16937475, 7)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		g = bE
		h = c
		i = p
		j = d
		k = f
		l = 13
		goto a
	}
	dp = ih
	goto aN
aO:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	P = base.B2i32(ik&64 == 0)
	goto aP
aQ:
	dq = il
	goto aR
aS:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(e == 14) != 0 {
		goto da
	}
	dr = P
db:
	bG = dr
	goto aT
da:
	m.StepsLeft = b - 1
	in = Fn9433(m, d, 16930203, 8)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		g = P
		h = c
		i = p
		j = d
		k = f
		l = 14
		goto a
	}
	dr = in
	goto db
aU:
	aI = 0
	iq = m.G1
	if iq == 2 {
		goto dc
	}
	bH = c
	ds = aI
	dt = aI
	du = aI
dd:
	iz = m.G1
	if iz == 2 {
		goto de
	}
	bI = aI
df:
	iG = m.G1
	if iG == 0 {
		goto dg
	}
	bJ = ds
	bK = du
dh:
	iI = m.G1
	if bK != 0 {
		goto di
	}
	dv = 1
dj:
	if dv == 0 {
		aO = bJ
		goto f
	}
	bL = bH
	dw = bJ
	dx = dt
	dy = bK
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = m.G1
	if iJ == 0 {
		goto dl
	}
	R = bL
	aK = dw
	bN = dx
	aL = dy
dm:
	iK = m.G1
	if iK == 0 {
		goto dn
	}
do:
	iL = m.G1
	dA = 0
	if base.B2i32(iL == dA)|base.B2i32(bI == dA) != 0 {
		goto dp
	}
dq:
	iN = m.G1
	if iN == 0 {
		goto dr
	}
ds:
	iO = m.G1
	if iO == 0 {
		goto dt
	}
	bO = aK
	aM = bN
	bP = aL
du:
	iP = m.G1
	if iP == 0 {
		goto dv
	}
	bR = bO
dw:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bI == 1) != 0 {
		goto dx
	}
dy:
	iS = m.G1
	if iS == 0 {
		goto dz
	}
	dE = bR
dA:
	iT = m.G1
	if iT == 0 {
		goto dB
	}
	dH = dE
dC:
	aO = dH
f:
	iW = m.G1
	if iW == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i6 = m.G1
	if i6 == 1 {
		g = bG
		h = c
		i = p
		j = d
		k = f
		l = 15
		goto a
	}
	bU = S
	goto aV
dc:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 16
	iu = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	iw = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bH = iv
	ds = iw
	dt = iy
	du = ix
	goto dd
p:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = dL
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = R
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dJ
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 16
	S = 0
	goto b
de:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	bI = iF
	goto df
dg:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bH+8))))
	bJ = 1
	bK = iH & 128
	goto dh
di:
	dv = iI
	goto dj
dl:
	dz = 0
	Q = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	if Q == 2 {
		aO = dz
		goto f
	}
	if Q == 0 {
		goto dE
	}
	if Q&3 != 0 {
		goto dF
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bM&2048 != 0 {
		goto dG
	}
	R = Q
	aK = dz
	bN = bM
	aL = bM&31 - 5
	goto dm
dE:
	S = 1
	goto b
dF:
	S = 1
	goto b
dG:
	S = 1
	goto b
dn:
	switch aL {
	case 0:
		aO = aK
		goto f
	default:
	case 7:
		goto ds
	}
	goto do
dp:
	m.StepsLeft = b - 1
	Fn5000(m, R, 16829921)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		dI = aK
		dJ = bN
		dK = aL
		dL = 0
		goto p
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	dB = *(*int32)(unsafe.Add(a, uint32(R+16)))
	dC = dB & -2
	bO = dC
	aM = dB
	bP = dC
	goto du
dv:
	aN = bO
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 19360848 {
		dE = aN
		goto dA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bQ != 0 {
		aN = bQ
		goto dH
	}
	bR = bQ
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn4999(m, bP, 19360848)
	a = m.M
	b = m.StepsLeft
	dD = 1
	iR = m.G1
	if iR == dD {
		dI = bR
		dJ = aM
		dK = bP
		dL = dD
		goto p
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	dF = R + 20
	bS = 1
	if aM&bS == 0 {
		goto dI
	}
	bT = dF
dJ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bT+8))))
	iV = base.B2i32(dG&128 == 0)
	if dG&128 == 0 {
		bL = bT
		dw = bS
		dx = aM
		dy = iV
		goto dk
	}
	dH = bS
	goto dC
dI:
	iU = *(*int32)(unsafe.Add(a, uint32(dF)))
	bT = iU
	goto dJ
dD:
	S = aO
	goto b
aW:
	T = bU
	goto aX
aY:
	dM = i7
	goto aZ
a0:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 16) != 0 {
		goto dK
	}
	dN = T
dL:
	dO = dN
	goto a1
dK:
	m.StepsLeft = b - 1
	ja = Fn9433(m, d, 16914551, 9)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		g = T
		h = c
		i = p
		j = d
		k = f
		l = 16
		goto a
	}
	dN = ja
	goto dL
a2:
	jd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = base.B2i32(jd == 2)
	goto a3
a4:
	dP = je
	goto a5
a6:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 17) != 0 {
		goto dM
	}
	dQ = U
dN:
	dR = dQ
	goto a7
dM:
	m.StepsLeft = b - 1
	jg = Fn9433(m, d, 16935956, 6)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		g = U
		h = c
		i = p
		j = d
		k = f
		l = 17
		goto a
	}
	dQ = jg
	goto dN
a8:
	aQ = o + 24
	y = o + 28
	goto a9
ba:
	m.StepsLeft = b - 1
	jk = Fn6516(m, c, y, aQ)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		g = aQ
		h = c
		i = y
		j = d
		k = f
		l = 18
		goto a
	}
	V = jk
	goto bb
bc:
	dS = jm
	goto bd
be:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(e == 19) != 0 {
		goto dO
	}
	dT = V
dP:
	bV = dT
	goto bf
dO:
	m.StepsLeft = b - 1
	jo = Fn9433(m, d, 16937097, 8)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		g = V
		h = c
		i = y
		j = d
		k = f
		l = 19
		goto a
	}
	dT = jo
	goto dP
bg:
	dU = 1
	m.StepsLeft = b - 1
	jr = Fn9433(m, d, 16942691, dU)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == dU {
		g = bV
		h = c
		i = y
		j = d
		k = f
		l = 20
		goto a
	}
	bW = jr
	goto bh
bi:
	m.G0 = o + 32
	m.StepsLeft = b
	return bW
bj:
	m.StepsLeft = b - 1
	Fn5000(m, W, 16829921)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = W
		h = aR
		i = aS
		j = aT
		k = aU
		l = 21
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ct, cu, cv, cw, cx, d, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, x, z, e, ba, bb, bc, ai, O, L, A, F int32
	var B, C, D, cM, cN, cO, cP, cQ, cR, cS, h, cT, cU, G, bd, cV int32
	var cW, b, aj, y, cX, be, cY, cZ, bf, c0, ak, c1, c2, al, H, c3 int32
	var c4, bg, c5, aP, c6, bh, c7, c8, am, c9, da, db, bi, an, aQ, dc int32
	var dd, de, bj, aR, P, df, dg, dh, di, bk, bl, dj, T, ao, Q, dk int32
	var dl, dm, dn, do, dp, dq, dr, ap, ds, dt, du, dv, dw, dx, dy, dz int32
	var bm, bn, dA, dB, bo, dC, dD, dE, dF, dG, dH, bp, dI, dJ, dK, dL int32
	var dM, bq, dN, i, dO, U, dP, br, dQ, dR, dS, dT, dU, aq, dV, dW int32
	var dX, dY, aS, aT, ar, bs, dZ, d0, d1, d2, d3, d4, d5, bt, d6, d7 int32
	var V, aU, aV, d8, bu, aW, d9, ea, bv, eb, ec, ed, ee, ef, eg, eh int32
	var as, ei, ej, ek, bw, el, bx, em, by, en, eo, bz, aX, at, I, ep int32
	var bA, bB, W, X, Y, bC, bD, bE, au, R, Z, eq, er, es, bF, bG int32
	var aa, av, aw, et, eu, ev, ew, ex, ey, ez, eA, eB, ax, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, bH, bI, eK, eL, bJ, eM, eN, eO, eP, eQ, eR int32
	var bK, eS, eT, eU, eV, eW, bL, eX, bM, ab, eY, E, bN, bO, bP, ac int32
	var J, aY, eZ, e0, e1, ay, ad, ae, e2, e3, e4, aZ, e5, bQ, a0, bR int32
	var bS, e6, e7, bT, a1, az, bU, aA, aB, aC, aD, aE, aF, e8, bV, e9 int32
	var aG, aH, fa, aI, fb, a2, fc, fd, fe, ff, fg, a3, fh, fi, fj, aJ int32
	var bW, bX, fk, fl, fm, fn, fo, fp, fq, bY, fr, bZ, aK, N, fs, b0 int32
	var a4, a5, a6, ft, b1, fu, fv, aL, fw, fx, b2, b3, b4, fy, b5, fz int32
	var b6, fA, fB, fC, fD, fE, fF, a7, fG, fH, fI, b7, fJ, aM, fK, fL int32
	var b8, b9, ca, fM, fN, af, aN, ag, fO, fP, fQ, cb, fR, cc, fS, cd int32
	var ce, cf, cg, fT, ch, ci, ah, cj, fU, ck, fV, fW, fX, cl, K, a8 int32
	var fY, cm, fZ, cn, f0, f1, f2, f3, f4, co, f5, f6, a9, aO, f7, f8 int32
	var f9, ga, gb, gc, gd, cp, ge, gf, cq, gg, cr, gh, gi, gj, gk, gl int32
	var gm, gn, gp, cs, gq, gr, gs, gt, gu, gv, gw, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, gx, gy, gz, gA, gB, gC, f, gD int32
	var gE, gF int32
	var S, gG, gH, gI, gJ, gK, gL, gM, gN int64
	g = 0
	ct = m.G1
	if ct == 2 {
		goto i
	}
	x = l0
	z = l1
	e = l2
	ba = g
	bb = g
	bc = g
	ai = g
	O = g
	L = g
	A = g
	F = g
	B = g
	C = g
	D = g
j:
	cM = m.G1
	if cM == 2 {
		goto k
	}
	h = g
l:
	cT = m.G1
	if cT == 0 {
		goto m
	}
	b = ba
	aj = bb
	y = bc
n:
	cX = m.G1
	be = 0
	if base.B2i32(cX == be)|base.B2i32(h == be) != 0 {
		goto o
	}
	bf = aj
p:
	c0 = m.G1
	if c0 != 0 {
		goto q
	}
	ak = base.B2i32(z == 0)
r:
	c1 = m.G1
	if c1 == 0 {
		goto s
	}
	al = ak
	H = ai
t:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	aP = al
v:
	c6 = m.G1
	if c6 == 0 {
		goto w
	}
	am = aP
x:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	bi = am
z:
	an = bi
	aQ = H
c:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	aR = z
	P = aQ
B:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	T = aR
	ao = an
	Q = O
F:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
	i = L
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	U = ao
J:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
	bx = T
L:
	em = m.G1
	if em == 0 {
		goto M
	}
	aX = bx
	at = y
	I = F
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	bA = Q
	bB = A
	W = B
	X = C
	Y = D
P:
	bC = aX
	bD = U
	bE = at
	au = P
	R = bA
	Z = bB
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eq = m.G1
	if eq == 0 {
		goto R
	}
	aa = bC
	av = bD
	aw = bE
S:
	et = m.G1
	if et|av == 0 {
		ab = aa >> 1
		goto T
	}
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
	bM = au
V:
	ab = bM
T:
	eY = m.G1
	if eY == 0 {
		goto W
	}
	ay = aa
	ad = av
	ae = aw
X:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(h == 7) != 0 {
		goto Y
	}
	aZ = ay
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	bR = R
	bS = Z
ab:
	e6 = m.G1
	if e6 == 0 {
		goto ac
	}
	bT = aZ
ad:
	a1 = bT
	az = ad
	bU = ae
	aA = ab
	aB = bR
	aC = bS
	aD = W
	aE = X
	aF = Y
ae:
	e8 = m.G1
	if e8 == 0 {
		goto af
	}
	aG = a1
	aH = bU
ag:
	fa = m.G1
	if fa == 0 {
		goto ah
	}
	aI = aG
ai:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
	aM = aI
ak:
	fK = m.G1
	if fK == 0 {
		goto al
	}
	af = e
	aN = aH
	ag = aA
am:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 9) != 0 {
		goto an
	}
	cb = aM
ao:
	fR = m.G1
	if fR == 0 {
		goto ap
	}
	cd = cb
	ce = af
	cf = aN
	cg = ag
aq:
	fT = m.G1
	if fT == 0 {
		goto ar
	}
as:
	ch = cd
	ci = ce
	ah = cf
	cj = cg
at:
	fU = m.G1
	if fU == 0 {
		goto au
	}
	K = ch
	a8 = ci
av:
	fY = m.G1
	if a8 != 0 {
		goto aw
	}
	cm = 1
ax:
	if cm != 0 {
		goto ay
	}
az:
	gv = m.G1
	if gv == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 56
	cx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = cy
	z = cL
	e = cz
	ba = cA
	bb = cB
	bc = cC
	ai = cD
	O = cE
	L = cF
	A = cG
	F = cH
	B = cI
	C = cJ
	D = cK
	goto j
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = w
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = v
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 56
	m.StepsLeft = c
	return 0
k:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	h = cS
	goto l
m:
	cU = m.G0
	G = cU + -64
	m.G0 = G
	S = 0
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(G))) = S
	bd = x + 12
	cV = *(*int32)(unsafe.Add(a, uint32(bd)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	b = G
	aj = cW
	y = bd
	goto n
o:
	m.StepsLeft = c - 1
	cY = Fn9433(m, aj, b, 48)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		j = z
		k = e
		l = aj
		n = y
		o = ai
		p = O
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 0
		goto a
	}
	bf = cY
	goto p
q:
	ak = bf
	goto r
s:
	if ak != 0 {
		an = ak
		aQ = ai
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	al = b + 48
	H = c2
	goto t
u:
	m.StepsLeft = c - 1
	c4 = Fn9298(m, H, z, al)
	a = m.M
	c = m.StepsLeft
	bg = 1
	c5 = m.G1
	if c5 == bg {
		j = z
		k = e
		l = al
		n = y
		o = H
		p = O
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = bg
		goto a
	}
	aP = c4
	goto v
w:
	if aP != 0 {
		goto aB
	}
aC:
	c8 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	am = c8
	goto x
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c7 = base.B2i32(0 <= bh)
	if 0 <= bh {
		an = c7
		aQ = H
		goto c
	}
	goto aC
y:
	m.StepsLeft = c - 1
	da = Fn9301(m, H, z, am)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = z
		k = e
		l = am
		n = y
		o = H
		p = O
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 2
		goto a
	}
	bi = da
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1112686937
	dd = 1132
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(dd)
	gG = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = gG
	de = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bj = de + 96
	gH = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = base.I64_rotr(gH, int64(32))
	aR = bj
	P = 0
	goto B
C:
	m.StepsLeft = c - 1
	Fn6679(m, x, b)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		j = aR
		k = e
		l = an
		n = y
		o = P
		p = O
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 3
		goto a
	}
	goto D
E:
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = *(*int32)(unsafe.Add(a, uint32(di+4)))
	bl = bk + 12
	dj = *(*int32)(unsafe.Add(a, uint32(bl)))
	T = bk
	ao = dj
	Q = bl
	goto F
G:
	dl = m.G1
	if dl == 2 {
		goto aD
	}
	ap = ao
aE:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aF
	}
	bm = 0
aG:
	if base.B2i32(ds == 0)|base.B2i32(bm == 0) != 0 {
		goto aH
	}
	bo = ap
aI:
	dC = m.G1
	if dC == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		j = T
		k = e
		l = ao
		n = y
		o = P
		p = Q
		q = L
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 4
		goto a
	}
	i = bq
	goto H
aD:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ap = dr
	goto aE
aK:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bn
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bp
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ap
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bp
	bq = 0
	goto d
aF:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bm = dz
	goto aG
aH:
	bn = 0
	m.StepsLeft = c - 1
	dA = Fn3887(m, bn, ap)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aK
	}
	bo = dA
	goto aI
aJ:
	bq = bo
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	U = b + 48
	goto J
K:
	br = 0
	dQ = m.G1
	if dQ == 2 {
		goto aL
	}
	aS = T
	aT = 3325
	ar = U
	bs = br
aM:
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	bt = br
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	aU = aT
	aV = bs
aQ:
	d8 = m.G1
	bu = 0
	if base.B2i32(d8 == bu)|base.B2i32(bt == bu) != 0 {
		goto aR
	}
	bv = ar
aS:
	eb = m.G1
	if eb == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	el = m.G1
	if el == 1 {
		j = T
		k = e
		l = U
		n = y
		o = P
		p = Q
		q = i
		r = A
		s = F
		t = B
		u = C
		v = D
		w = 5
		goto a
	}
	bx = bw
	goto L
aL:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aS = dV
	aT = dW
	ar = dX
	bs = dY
	goto aM
aU:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = aW
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aS
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aV
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	bw = 0
	goto e
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bt = d5
	goto aO
aP:
	d7 = m.G0
	V = d7 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aT
	aU = V + 8
	aV = V
	goto aQ
aR:
	aW = 0
	m.StepsLeft = c - 1
	d9 = Fn9318(m, aS, 4364, aW, aU, aW)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto aU
	}
	bv = d9
	goto aS
aT:
	m.G0 = aV + 16
	bw = bv
	goto e
M:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	en = *(*int32)(unsafe.Add(a, uint32(by)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	aX = by
	at = base.B2i32(bz == 0)
	I = bz
	goto N
O:
	if at != 0 {
		a1 = aX
		az = U
		bU = at
		aA = P
		aB = Q
		aC = A
		aD = B
		aE = C
		aF = D
		goto ae
	}
	bA = 0
	bB = I
	W = i + 12
	X = b - -64
	Y = i + 20
	goto P
R:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if er&32 != 0 {
		goto aV
	}
	es = *(*int32)(unsafe.Add(a, uint32(Y)))
	bF = es
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(bF+R)))
	aa = bG
	av = base.B2i32(bG&1 == 0)
	aw = au
	goto S
aV:
	bF = W
	goto aW
U:
	ev = m.G1
	if ev == 2 {
		goto aX
	}
	ax = aa
aY:
	eC = m.G1
	eD = m.G1
	if eD == 2 {
		goto aZ
	}
	bH = 0
a0:
	if base.B2i32(eC == 0)|base.B2i32(bH == 0) != 0 {
		goto a1
	}
	bJ = ax
a2:
	eM = m.G1
	if eM == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eX = m.G1
	if eX == 1 {
		j = aa
		k = e
		l = av
		n = aw
		o = au
		p = R
		q = i
		r = Z
		s = I
		t = W
		u = X
		v = Y
		w = 6
		goto a
	}
	bM = bL
	goto V
aX:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	ax = eB
	goto aY
a4:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bI
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bK
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ax
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + bK
	bL = 0
	goto f
aZ:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bH = eJ
	goto a0
a1:
	bI = 0
	m.StepsLeft = c - 1
	eK = Fn7348(m, ax, bI)
	a = m.M
	c = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto a4
	}
	bJ = eK
	goto a2
a3:
	bL = bJ
	goto f
W:
	E = ab - aw
	if uint32(E) < 128 {
		ac = E
		J = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(E)
	bN = int32(uint32(E) >> 8)
	if uint32(E) < 16384 {
		goto a5
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(bN)
	bO = int32(uint32(E) >> 16)
	if uint32(E) < 2097152 {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(bO)
	bP = int32(uint32(E) >> 24)
	if uint32(E) < 268435456 {
		goto a7
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bP)
	ac = 0
	J = 4
b:
	aY = 1
	eZ = (ac<<(uint(aY)%32) | aY) << (uint(J) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-J+63))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ay = J + aY
	ad = X + (J ^ -1)
	ae = e1
	goto X
a5:
	ac = bN
	J = 1
	goto b
a6:
	ac = bO
	J = 2
	goto b
a7:
	ac = bP
	J = 3
	goto b
Y:
	m.StepsLeft = c - 1
	e3 = Fn9433(m, ae, ad, ay)
	a = m.M
	c = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = ay
		k = e
		l = ad
		n = ae
		o = ab
		p = R
		q = i
		r = Z
		s = I
		t = W
		u = X
		v = Y
		w = 7
		goto a
	}
	aZ = e3
	goto Z
aa:
	bQ = R + 4
	a0 = Z - 1
	if a0 != 0 {
		bC = aZ
		bD = ad
		bE = ae
		au = ab
		R = bQ
		Z = a0
		goto Q
	}
	bR = bQ
	bS = a0
	goto ab
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	bT = e7
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e9
	aG = base.B2i32(e&-3 == 0)
	aH = bV
	goto ag
ah:
	if aG != 0 {
		cd = aG
		ce = e
		cf = aH
		cg = aA
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	aI = b + 48
	goto ai
aj:
	a2 = 0
	fc = m.G1
	if fc == 2 {
		goto a8
	}
	aJ = aI
	bW = a2
	bX = a2
a9:
	fk = m.G1
	if fk == 2 {
		goto ba
	}
	bY = a2
bb:
	fr = m.G1
	if fr == 0 {
		goto bc
	}
	aK = bW
	N = bX
bd:
	fs = m.G1
	if fs == 0 {
		goto be
	}
	a6 = aK
bf:
	ft = m.G1
	b1 = 0
	if base.B2i32(ft == b1)|base.B2i32(bY == b1) != 0 {
		goto bg
	}
	aL = N
bh:
	fw = m.G1
	if fw == 0 {
		goto bi
	}
	b2 = a6
bj:
	b3 = b2
	b4 = aL
bk:
	fy = m.G1
	if fy == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fJ = m.G1
	if fJ == 1 {
		j = aI
		k = e
		l = az
		n = aH
		o = aA
		p = aB
		q = i
		r = aC
		s = I
		t = aD
		u = aE
		v = aF
		w = 8
		goto a
	}
	aM = b7
	goto ak
a8:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	fi = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	aJ = fh
	bW = fj
	bX = fi
	goto a9
bm:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aJ
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a6
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	b7 = 0
	goto g
ba:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bY = fq
	goto bb
bc:
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = base.B2i32(bZ == 0)
	N = bZ
	goto bd
be:
	if aK != 0 {
		a5 = aK
		goto h
	}
	b0 = N & 3
	if b0 != 0 {
		a5 = b0
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a4&31 == 5 {
		b3 = a4
		b4 = N
		goto bk
	}
	a5 = a4
h:
	a6 = a5
	goto bf
bg:
	m.StepsLeft = c - 1
	fu = Fn7537(m, N, 5, 16861417, 3377)
	a = m.M
	c = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bm
	}
	aL = fu
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	fx = *(*int32)(unsafe.Add(a, uint32(aL)))
	b2 = fx
	goto bj
bl:
	b5 = b4 + 16
	if b3&8192 != 0 {
		goto bn
	}
	b6 = b5
bo:
	b7 = b6
	goto g
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = fz
	goto bo
al:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b8 = 12
	b9 = *(*int32)(unsafe.Add(a, uint32(fL+b8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = x + b8
	fM = *(*int32)(unsafe.Add(a, uint32(ca)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	af = fN
	aN = b9
	ag = ca
	goto am
an:
	m.StepsLeft = c - 1
	fP = Fn9433(m, af, aM, aN)
	a = m.M
	c = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		j = aM
		k = af
		l = az
		n = aN
		o = ag
		p = aB
		q = i
		r = aC
		s = I
		t = aD
		u = aE
		v = aF
		w = 9
		goto a
	}
	cb = fP
	goto ao
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	fS = *(*int32)(unsafe.Add(a, uint32(cc)))
	ch = cc
	ci = af
	ah = fS
	cj = ag
	goto at
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto as
au:
	ck = ah + 16
	fV = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if fW&32 != 0 {
		goto bp
	}
	cl = ck
bq:
	K = cl
	a8 = base.B2i32(47 < uint32(fV))
	goto av
bp:
	fX = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fX
	goto bq
aw:
	cm = fY
	goto ax
ay:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 10) != 0 {
		goto br
	}
bs:
	gu = m.G1
	if gu == 0 {
		goto bt
	}
	goto az
br:
	cn = 0
	f0 = m.G1
	if f0 == 2 {
		goto bu
	}
	a9 = 16783396
	aO = cn
bv:
	f7 = m.G1
	if f7 == 2 {
		goto bw
	}
	cp = cn
bx:
	ge = m.G1
	if ge == 0 {
		goto by
	}
bz:
	gg = m.G1
	cr = 0
	if base.B2i32(gg == cr)|base.B2i32(cp == cr) != 0 {
		goto bA
	}
bB:
	gi = m.G1
	if gi == 0 {
		goto bC
	}
bD:
	gt = m.G1
	if gt == 1 {
		j = K
		k = a8
		l = az
		n = ah
		o = cj
		p = aB
		q = i
		r = aC
		s = I
		t = aD
		u = aE
		v = aF
		w = 10
		goto a
	}
	goto bs
bu:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(co)))
	f6 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	a9 = f5
	aO = f6
	goto bv
bE:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = a9
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aO
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	goto bD
bw:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cp = gd
	goto bx
by:
	gf = m.G0
	cq = gf - 16
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = aO
	goto bz
bA:
	m.StepsLeft = c - 1
	Fn4987(m, a9, aO)
	a = m.M
	c = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bE
	}
	goto bB
bC:
	m.StepsLeft = c - 1
	Fn4990(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(K))) = gN
	gw = *(*int32)(unsafe.Add(a, uint32(x+4)))
	m.G0 = b - -64
	m.StepsLeft = c
	return gw
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bU, bV, bW, bX, bY, f, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, c, j, ad, k, X, C, a4, a5, ae, a6 int32
	var af, a7, Y, O, P, ce, cf, cg, ch, ci, cj, ck, h, cl, cm, a8 int32
	var a9, cn, ag, ah, F, i, co, ba, bb, cp, cq, cr, at, cs, ct, cu int32
	var au, ai, av, cv, cw, bc, cx, d, cy, aw, cz, bd, be, bf, ax, ay int32
	var cA, cB, az, bg, cC, cD, bh, aj, aA, G, I, aB, cE, cF, cG, e int32
	var cH, cI, bi, bj, bk, aC, cJ, bl, J, aD, aE, cK, bm, cL, cM, cN int32
	var cO, cP, aF, cQ, cR, cS, aG, aH, aI, cT, cU, cV, cW, cX, cY, cZ int32
	var bn, c0, ak, c1, bo, c2, c3, bp, c4, c5, c6, c7, c8, c9, da, aJ int32
	var db, dc, dd, bq, de, l, df, br, aK, dg, bs, dh, di, dj, dk, dl int32
	var aL, dm, dn, do, al, aM, bt, dp, dq, dr, ds, dt, du, dv, bu, dw int32
	var dx, aN, dy, bv, bw, dz, dA, bx, dB, dC, dD, dE, dF, dG, dH, aO int32
	var dI, dJ, dK, by, dL, am, dM, bz, dN, dO, an, ao, dP, dQ, dR, K int32
	var dS, dT, dU, bA, dV, T, bB, dW, bC, dX, aP, dY, dZ, ap, L, N int32
	var d0, d1, d2, Q, d3, d4, bD, d5, d6, aQ, d7, aR, bE, aS, aT, bF int32
	var aU, bG, d8, aV, bH, aW, R, U, V, d9, ea, eb, D, ec, aX, aY int32
	var ed, aZ, bI, ee, bJ, bK, ef, eg, a0, eh, ei, Z, bL, aa, ab, ej int32
	var bM, ek, a1, el, a2, S, a3, em, en, eo, ep, eq, er, es, et, aq int32
	var eu, ev, ew, ex, ey, ez, eA, eB, bN, bO, eC, eD, bP, eE, eF, eG int32
	var eH, eI, eJ, bQ, eK, eL, eM, eN, eO, bR, eP, H, eQ, eR, eS, W int32
	var ac, eT, eU, eV, ar, as, eW, eX, eY, eZ, e0, e1, e2, e3, e4, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, e5, e6 int32
	var e7, e8, e9, fa, g, fb, fc, fd int32
	var bS, bT int64
	_ = e2
	E = 0
	bU = m.G1
	if bU == 2 {
		goto j
	}
	c = l0
	j = l1
	ad = l2
	k = l3
	X = l4
	C = l5
	a4 = E
	a5 = E
	ae = E
	a6 = E
	af = E
	a7 = E
	Y = E
	O = E
	P = E
k:
	ce = m.G1
	if ce == 2 {
		goto l
	}
	h = E
m:
	cl = m.G1
	if cl == 0 {
		goto n
	}
	ag = a4
	ah = a5
	F = a6
	i = a7
o:
	co = m.G1
	ba = 0
	if base.B2i32(co == ba)|base.B2i32(h == ba) != 0 {
		goto p
	}
q:
	cq = m.G1
	if cq == 0 {
		goto r
	}
	at = ad
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	ai = at
	av = ah
u:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	d = X
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	aj = ai
	aA = ag
	G = av
	I = ae
	aB = af
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	e = aj
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	J = aA
	aD = aB
	aE = Y
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	l = aD
E:
	df = m.G1
	if df == 0 {
		goto F
	}
	aK = aE
G:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	am = O
I:
	dM = m.G1
	if dM == 0 {
		goto J
	}
	an = aK
	ao = P
K:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	K = am
M:
	dS = m.G1
	if dS == 0 {
		goto N
	}
	ap = I
	L = an
	N = ao
O:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
	Q = ap
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	aW = j
	R = k
	U = J
	V = G
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 7) != 0 {
		goto T
	}
	D = aW
U:
	ec = m.G1
	if ec == 0 {
		goto V
	}
	Z = e
	bL = d
	aa = C
	ab = i
W:
	ej = m.G1
	if ej == 0 {
		goto X
	}
	S = Z
	a3 = bL
Y:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 8) != 0 {
		goto Z
	}
	H = a3
aa:
	eQ = m.G1
	if eQ == 0 {
		goto ab
	}
ac:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 9) != 0 {
		goto ad
	}
ae:
	W = S
	ac = H
b:
	eT = m.G1
	if eT == 0 {
		goto af
	}
	ar = c
	as = ac
ag:
	eW = m.G1
	if eW == 0 {
		goto ah
	}
ai:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 10) != 0 {
		goto aj
	}
c:
	e0 = m.G1
	if e0 == 0 {
		goto ak
	}
al:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(h == 11) != 0 {
		goto am
	}
d:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
j:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 60
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bZ
	j = cd
	ad = b0
	k = b1
	X = b2
	C = b3
	a4 = b4
	a5 = b5
	ae = b6
	a6 = b7
	af = b8
	a7 = b9
	Y = ca
	O = cc
	P = cb
	goto k
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = B
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = z
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 60
	m.StepsLeft = b
	return
l:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	h = ck
	goto m
n:
	cm = m.G0
	a8 = cm - 32
	m.G0 = a8
	a9 = j + 12
	cn = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = a9
	ah = 0
	F = a8
	i = cn
	goto o
p:
	bb = 0
	m.StepsLeft = b - 1
	Fn6891(m, c, j, ad, k, X, bb)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		n = c
		o = j
		p = ad
		q = k
		r = X
		s = C
		t = ag
		u = ah
		v = ae
		w = af
		x = i
		y = Y
		z = O
		A = P
		B = bb
		goto a
	}
	goto q
r:
	cr = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = base.B2i32(cr == 0)
	goto s
t:
	if at != 0 {
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ct&16 != 0 {
		goto ap
	}
	au = ah
aq:
	ai = au + 44
	av = au
	goto u
ap:
	cu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = cu
	goto aq
v:
	m.StepsLeft = b - 1
	cw = Fn6656(m, ai, 36)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cx = m.G1
	if cx == bc {
		n = c
		o = j
		p = ai
		q = k
		r = X
		s = C
		t = ag
		u = av
		v = ae
		w = af
		x = i
		y = Y
		z = O
		A = P
		B = bc
		goto a
	}
	d = cw
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	aw = c + 8
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	bd = cz + 68
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	bS = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bS
	ax = 16
	*(*int64)(unsafe.Add(a, uint32(d+ax))) = bS
	*(*int32)(unsafe.Add(a, uint32(d+12))) = be
	ay = d + 32
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cB = cA & 192
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(cB)
	az = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cC = base.B2i32(bg&ax == az)
	if bg&ax == az {
		goto ar
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	bh = cD
as:
	aj = bh + 44
	aA = cC
	G = ay
	I = aw
	aB = bf
	goto y
ar:
	bh = az
	goto as
z:
	m.StepsLeft = b - 1
	cF = Fn6656(m, aj, 36)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = c
		o = j
		p = aj
		q = k
		r = d
		s = C
		t = aA
		u = G
		v = I
		w = aB
		x = i
		y = Y
		z = O
		A = P
		B = 2
		goto a
	}
	e = cF
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	bi = cI + 68
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk
	bT = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bT
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bj
	aC = e + 32
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bl = cJ & 192
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bl)
	J = aC
	aD = bl
	aE = bk
	goto C
D:
	bm = 0
	cL = m.G1
	if cL == 2 {
		goto at
	}
	aG = 4
	aH = bm
	aI = 16
au:
	cT = m.G1
	if cT == 2 {
		goto av
	}
	bn = bm
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
	ak = aG
ay:
	c1 = m.G1
	bo = 0
	if base.B2i32(c1 == bo)|base.B2i32(bn == bo) != 0 {
		goto az
	}
	bp = ak
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	de = m.G1
	if de == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = aD
		x = i
		y = aE
		z = O
		A = P
		B = 3
		goto a
	}
	l = bq
	goto E
at:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	cR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = cQ
	aH = cR
	aI = cS
	goto au
aC:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aI
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bq = 0
	goto e
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bn = cZ
	goto aw
ax:
	ak = aG<<12 | 0 | 26
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn5522(m, aH, ak, aI)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aC
	}
	bp = c2
	goto aA
aB:
	bq = bp
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	br = l + 8
	*(*int32)(unsafe.Add(a, uint32(br))) = 3328
	aK = br
	goto G
H:
	bs = 0
	dh = m.G1
	if dh == 2 {
		goto aD
	}
	al = 16988330
	aM = 17
	bt = bs
aE:
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	bu = bs
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	aN = bt
aI:
	dy = m.G1
	bv = 0
	if base.B2i32(dy == bv)|base.B2i32(bu == bv) != 0 {
		goto aJ
	}
	bx = al
aK:
	dB = m.G1
	if dB == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = l
		x = i
		y = aK
		z = O
		A = P
		B = 4
		goto a
	}
	am = by
	goto I
aD:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aL)))
	dn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	al = dm
	aM = dn
	bt = do
	goto aE
aM:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bw
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = al
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	by = 0
	goto f
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bu = dv
	goto aG
aH:
	dx = *(*int32)(unsafe.Add(a, _consts[29]))
	aN = dx
	goto aI
aJ:
	bw = 0
	m.StepsLeft = b - 1
	dz = Fn9419(m, aN, al, aM, bw)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aM
	}
	bx = dz
	goto aK
aL:
	by = bx
	goto f
J:
	bz = c + 4
	dN = *(*int32)(unsafe.Add(a, uint32(bz)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+32)))
	an = bz
	ao = dO
	goto K
L:
	m.StepsLeft = b - 1
	dQ = Fn9526(m, am, ao)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = l
		x = i
		y = an
		z = am
		A = ao
		B = 5
		goto a
	}
	K = dQ
	goto M
N:
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+28)))
	bA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bA+84))))
	if dV&64 != 0 {
		aP = 2
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if T == 0 {
		goto h
	}
	if T&3 != 0 {
		goto h
	}
	if bB&31 == 5 {
		aP = T
		goto g
	}
h:
	if bB&8192 != 0 {
		goto aN
	}
	dW = *(*int32)(unsafe.Add(a, uint32(T+20)))
	bC = dW
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	aP = dX
g:
	dY = *(*int32)(unsafe.Add(a, uint32(I)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+100)))
	ap = dZ
	L = dU
	N = aP
	goto O
aN:
	bC = T + 12
	goto aO
P:
	m.StepsLeft = b - 1
	d1 = Fn7024(m, l, K, L, N, 0, c, 4, ap)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = ap
		w = l
		x = i
		y = L
		z = K
		A = N
		B = 6
		goto a
	}
	Q = d1
	goto Q
R:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bD = 249
	d5 = d4&bD | 2
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aQ = 4
	d7 = d6&bD | aQ
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d7)
	aR = 8
	*(*int32)(unsafe.Add(a, uint32(d+aR))) = i
	bE = i + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(d+aQ))) = aS
	*(*int32)(unsafe.Add(a, uint32(aS+aR))) = d
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	aT = j + 12
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = e
	if bF == i {
		goto aP
	}
	aU = bF
aQ:
	*(*int32)(unsafe.Add(a, uint32(e+aR))) = aU
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = e
	if C != 0 {
		goto d
	}
	bG = k + 4
	d8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(F+16))) = d8 | aV
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e | aV
	bH = d | aV
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(F))) = 3
	aW = bH
	R = bG
	U = aS
	V = aT
	goto S
aP:
	aU = d
	goto aQ
T:
	m.StepsLeft = b - 1
	ea = Fn3889(m, 5, F)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		n = c
		o = aW
		p = e
		q = R
		r = d
		s = C
		t = U
		u = V
		v = Q
		w = l
		x = i
		y = L
		z = K
		A = N
		B = 7
		goto a
	}
	D = ea
	goto U
V:
	aX = 28
	aY = d + aX
	ed = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ed + aZ
	bI = d + 32
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	bJ = ee | 8
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bJ)
	bK = e + aX
	ef = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ef + aZ
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	a0 = eg + aX
	eh = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = eh + aZ
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Z = ei & 16
	bL = a0
	aa = bJ
	ab = aY
	goto W
X:
	if Z == 0 {
		goto aR
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	el = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	if el != 2 {
		W = Z
		ac = a1
		goto b
	}
	a2 = a1
aS:
	S = a2 + 4
	a3 = a2
	goto Y
aR:
	bM = 0
	ek = *(*int32)(unsafe.Add(a, 4))
	if ek == 2 {
		a2 = bM
		goto aS
	}
	W = Z
	ac = bM
	goto b
Z:
	en = m.G1
	if en == 2 {
		goto aT
	}
	aq = 3
aU:
	eu = m.G1
	ev = m.G1
	if ev == 2 {
		goto aV
	}
	bN = 0
aW:
	if base.B2i32(eu == 0)|base.B2i32(bN == 0) != 0 {
		goto aX
	}
	bP = aq
aY:
	eE = m.G1
	if eE == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eP = m.G1
	if eP == 1 {
		n = c
		o = D
		p = S
		q = R
		r = a3
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 8
		goto a
	}
	H = bR
	goto aa
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aq = et
	goto aU
a0:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bO
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bQ
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aq
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + bQ
	bR = 0
	goto i
aV:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bN = eB
	goto aW
aX:
	bO = 0
	m.StepsLeft = b - 1
	eC = Fn3887(m, bO, aq)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto a0
	}
	bP = eC
	goto aY
aZ:
	bR = bP
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	if H == 0 {
		W = S
		ac = H
		goto b
	}
	if H&3 != 0 {
		W = S
		ac = H
		goto b
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5526(m, c, H)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		n = c
		o = D
		p = S
		q = R
		r = H
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 9
		goto a
	}
	goto ae
af:
	eU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+4)))
	ar = base.B2i32(D == 0)
	as = eV
	goto ag
ah:
	if ar != 0 {
		goto c
	}
	if D&3 != 0 {
		goto c
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if eX&8 != 0 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10463(m, D)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		n = ar
		o = D
		p = W
		q = R
		r = as
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 10
		goto a
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 0
	goto al
am:
	m.StepsLeft = b - 1
	e2 = Fn3907(m, as, D)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		n = ar
		o = D
		p = W
		q = R
		r = as
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 11
		goto a
	}
	goto d
an:
	m.G0 = F + 32
	goto ao
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dI, dJ, dK, dL, dM, i, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, d, e, C, b8, b9, ca, ai, T, cb, G, H, dY, dZ, d0 int32
	var d1, d2, d3, d4, j, d5, cc, cd, ce, cf, A, U, I, cg, ch, d6 int32
	var N, aj, d7, bb, d8, ci, cj, ak, bc, bd, al, ck, cl, cm, d9, cn int32
	var co, be, cp, cq, cr, cs, ct, cu, bf, bg, bh, bi, bj, bk, bl, ea int32
	var am, V, W, X, f, an, Y, eb, ec, Z, ed, cv, bm, ee, ef, eg int32
	var eh, ei, ao, ej, ek, el, em, ap, O, cw, cx, en, eo, ep, eq, er int32
	var es, et, bn, eu, ev, cy, aq, ar, ew, cz, ex, ey, D, ez, cA, cB int32
	var eA, eB, cC, bo, bp, eC, eD, cD, eE, eF, eG, eH, cE, cF, cG, cH int32
	var eI, eJ, eK, eL, eM, eN, as, eO, eP, eQ, cI, eR, bq, eS, br, bs int32
	var eT, at, eU, eV, eW, eX, eY, au, eZ, e0, e1, e2, g, cJ, bt, aa int32
	var e3, e4, e5, e6, e7, e8, e9, av, fa, aw, fb, fc, cK, ax, ay, fd int32
	var cL, fe, ff, B, fg, az, fh, fi, cM, aA, aB, fj, fk, cN, fl, cO int32
	var fm, fn, cP, cQ, cR, cS, cT, fo, cU, cV, cW, cX, fp, fq, bu, fr int32
	var fs, ft, bv, bw, bx, by, bz, fu, fv, fw, fx, fy, fz, aC, fA, fB int32
	var fC, cY, cZ, fD, c0, c1, c, fE, aD, fF, c2, l, c3, c4, ab, c5 int32
	var E, n, fG, ac, aE, c6, J, aF, ad, bA, bB, c7, c8, c9, bC, bD int32
	var bE, da, db, dc, dd, de, bF, df, dg, fH, dh, di, bG, P, bH, ae int32
	var Q, dj, F, R, aG, aH, dk, dl, dm, bI, bJ, aI, dn, do, dp, dq int32
	var dr, ds, bK, dt, fI, du, dv, dw, bL, bM, bN, bO, bP, bQ, aJ, K int32
	var L, S, fJ, fK, fL, af, fM, fN, fO, ag, fP, fQ, fR, fS, aK, dx int32
	var dy, dz, aL, dA, aM, aN, aO, aP, aQ, fT, bR, fU, dB, aR, aS, fV int32
	var aT, fW, dC, fX, bS, bT, fY, fZ, ah, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, aU, f8, f9, ga, gb, gc, gd, ge, gf, dD, gg, gh, gi, gj, gk int32
	var gl, gm, dE, gn, gp, gq, gr, gs, dF, gt, dG, dH, gu, bU, aV, aW int32
	var aX, aY, aZ, a0, a1, gv, gw, a2, gx, gy, gz, bV, a3, a4, a5, a6 int32
	var a7, a8, a9, gA, gB, ba, gC, gD, gE, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, gF, gG, b7, gH, gI, gJ, o, p, q, r, s, t int32
	var u, v, w, x, y, z, gK, gL, gM, gN, gO, gP, k, gQ, gR, gS int32
	_, _ = eD, fQ
	h = 0
	dI = m.G1
	if dI == 2 {
		goto q
	}
	d = l0
	e = l1
	C = l2
	b8 = h
	b9 = h
	ca = h
	ai = h
	T = h
	cb = h
	G = h
	H = h
r:
	dY = m.G1
	if dY == 2 {
		goto s
	}
	j = h
t:
	d5 = m.G1
	if d5 == 0 {
		goto u
	}
	A = b8
	U = b9
	I = ca
	cg = h
	ch = h
v:
	d6 = m.G1
	if d6 == 0 {
		goto w
	}
	am = C
	V = A
	W = U
	X = I
	f = ai
	an = T
	Y = cb
x:
	eb = m.G1
	if eb == 0 {
		goto y
	}
	Z = am
z:
	ed = m.G1
	cv = 0
	if base.B2i32(ed == cv)|base.B2i32(j == cv) != 0 {
		goto A
	}
	bq = an
B:
	eS = m.G1
	if eS == 0 {
		c1 = Z
		c = bq
		goto C
	}
	br = Z
	bs = bq
D:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	c0 = bs
F:
	c1 = br
	c = c0
C:
	fE = m.G1
	if fE != 0 {
		goto G
	}
	aD = base.B2i32(f <= 0)
H:
	fF = m.G1
	if fF == 0 {
		goto I
	}
	c2 = G
	l = H
J:
	c3 = aD
	c4 = V
	ab = W
	c5 = X
	E = Y
	n = c2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = m.G1
	if fG == 0 {
		goto L
	}
	bQ = c3
	aJ = c4
	K = ab
	L = c5
	S = E
M:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
	af = bQ
O:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
	ag = aJ
Q:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
S:
	fS = m.G1
	if fS == 0 {
		goto T
	}
	dy = af
	dz = n
U:
	aL = dy
	dA = ag
	aM = K
	aN = L
	aO = S
	aP = dz
	aQ = l
V:
	fT = m.G1
	if fT == 0 {
		goto W
	}
	aR = d
	aS = dA
X:
	fV = m.G1
	if fV == 0 {
		goto Y
	}
	aT = aR
Z:
	fW = m.G1
	if fW == 0 {
		goto aa
	}
	bT = aT
ab:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
ad:
	ah = bT
b:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(j == 6) != 0 {
		goto ae
	}
	dG = ah
af:
	dH = dG
ag:
	gu = m.G1
	if gu == 0 {
		goto ah
	}
	bU = dH
	aV = aL
	aW = aS
	aX = aM
	aY = aN
	aZ = aO
	a0 = aP
	a1 = aQ
d:
	gv = m.G1
	if gv == 0 {
		goto ai
	}
	a2 = bU
aj:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
al:
	gz = m.G1
	if gz == 0 {
		goto am
	}
	bV = a2
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
e:
	gA = m.G1
	if gA == 0 {
		goto an
	}
	ba = bV
ao:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(j == 8) != 0 {
		goto ap
	}
aq:
	gE = m.G1
	if gE == 0 {
		goto ar
	}
	bW = ba
	bX = e
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = f
	b3 = c
	b4 = a7
	b5 = a8
	b6 = a9
f:
	gF = m.G1
	if gF == 0 {
		goto as
	}
	b7 = bW
at:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(j == 9) != 0 {
		goto au
	}
av:
	gJ = m.G1
	if gJ == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 44
	dM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dN
	e = dX
	C = dO
	b8 = dP
	b9 = dQ
	ca = dR
	ai = dS
	T = dT
	cb = dU
	G = dV
	H = dW
	goto r
a:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = z
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = y
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 44
	m.StepsLeft = b
	return 0
s:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	j = d4
	goto t
u:
	cc = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = cd + C
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	A = cf
	U = cf & 1
	I = cc
	cg = cd
	ch = ce
	goto v
w:
	if U == 0 {
		goto ax
	}
	bb = C + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(d8) < uint32(bb) {
		bW = d
		bX = e
		bY = C
		bZ = A
		b0 = U
		b1 = I
		b2 = ai
		b3 = T
		b4 = bb
		b5 = G
		b6 = H
		goto f
	}
	bg = A
	bh = U
	bi = I
	bj = int32(uint32(A) >> 1)
	bk = T
	bl = bb
g:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = base.B2i32(ea&64 == 0)
	V = bg
	W = bh
	X = bi
	f = bj
	an = bk
	Y = bl
	goto x
ay:
	ci = N - 1
	cj = 3
	ak = ci & cj
	bc = base.B2i32(uint32(cj) <= uint32(N-2))
	if bc == 0 {
		goto az
	}
	bd = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = bd + 4
	if ci&-4 != al {
		bd = al
		goto aA
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al+ch-3)))
	cl = 16711935
	cm = base.I32_rotr(ck&cl, int32(8)) | base.I32_rotr(ck, int32(24))&cl
	d9 = base.B2i32(ak == 0)
	if ak == 0 {
		bg = al
		bh = d9
		bi = ak
		bj = cm
		bk = bc
		bl = aj
		goto g
	}
	cn = cm
	co = bd + 5
aB:
	be = cg + (co + C)
	cp = ak
	cq = cn
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cs = cr | cq<<8
	ct = 1
	cu = be + ct
	bf = cp - ct
	if bf != 0 {
		be = cu
		cp = bf
		cq = cs
		goto aC
	}
	bg = cu
	bh = cr
	bi = bf
	bj = cs
	bk = bc
	bl = aj
	goto g
ax:
	if A != 0 {
		goto aD
	}
	N = 9
aE:
	aj = N + C
	d7 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(aj) <= uint32(d7) {
		goto ay
	}
	bW = d
	bX = e
	bY = C
	bZ = A
	b0 = N
	b1 = I
	b2 = ai
	b3 = T
	b4 = aj
	b5 = G
	b6 = H
	goto f
aD:
	N = base.I32_ctz(A) + 1
	goto aE
az:
	cn = int32(uint32(A) >> (uint(N) % 32))
	co = 1
	goto aB
y:
	if am != 0 {
		br = am
		bs = an
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, _consts[78]))
	Z = ec
	goto z
A:
	bm = 0
	ee = m.G1
	if ee == 2 {
		goto aF
	}
	ap = Z
	O = f
	cw = bm
	cx = bm
aG:
	en = m.G1
	if en == 2 {
		goto aH
	}
	bn = bm
aI:
	eu = m.G1
	if eu == 0 {
		goto aJ
	}
	aq = cw
	ar = cx
aK:
	ew = m.G1
	cz = 0
	if base.B2i32(ew == cz)|base.B2i32(bn == cz) != 0 {
		goto aL
	}
	D = ap
aM:
	ez = m.G1
	if ez == 0 {
		goto aN
	}
	cB = aq
aO:
	eA = m.G1
	if eA == 0 {
		goto aP
	}
	bo = cB
	bp = ar
aQ:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(bn == 1) != 0 {
		goto aR
	}
aS:
	eF = m.G1
	if eF == 0 {
		goto aT
	}
h:
	eH = m.G1
	if eH == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eR = m.G1
	if eR == 1 {
		o = d
		p = e
		q = Z
		r = V
		s = W
		t = X
		u = f
		v = an
		w = Y
		x = G
		y = H
		z = 0
		goto a
	}
	bq = cI
	goto B
aF:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ao)))
	ek = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	el = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = ej
	O = em
	cw = ek
	cx = el
	goto aG
j:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cH
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cE
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cG
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	cI = 0
	goto i
aH:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bn = et
	goto aI
aJ:
	ev = base.B2i32(uint32(O) < 5)
	if uint32(O) < 5 {
		goto aV
	}
	cy = 40
aW:
	aq = cy
	ar = ev
	goto aK
aV:
	cy = O<<3 + 20
	goto aW
aL:
	m.StepsLeft = b - 1
	ex = Fn5522(m, ap, 8, aq)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		cE = ap
		cF = aq
		cG = ar
		cH = 0
		goto j
	}
	D = ex
	goto aM
aN:
	cA = D + 12
	*(*int64)(unsafe.Add(a, uint32(cA))) = 2
	cB = cA
	goto aO
aP:
	if ar != 0 {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	if eB&16777216 != 0 {
		goto aX
	}
	cC = 19360000
aY:
	bo = cC
	bp = D + 16
	goto aQ
aX:
	cC = 19359888
	goto aY
aR:
	m.StepsLeft = b - 1
	eD = Fn9282(m, bp, bo, O)
	a = m.M
	b = m.StepsLeft
	cD = 1
	eE = m.G1
	if eE == cD {
		cE = D
		cF = bo
		cG = bp
		cH = cD
		goto j
	}
	goto aS
aT:
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = eG | 32768
	goto h
aU:
	cI = D
	goto i
E:
	at = 0
	eU = m.G1
	if eU == 2 {
		goto aZ
	}
	g = f
	cJ = at
	bt = at
	aa = at
a0:
	e3 = m.G1
	if e3 == 2 {
		goto a1
	}
	av = at
a2:
	fa = m.G1
	if fa != 0 {
		goto a3
	}
	aw = base.B2i32(g < 0)
a4:
	fb = m.G1
	if fb == 0 {
		goto a5
	}
	ax = aw
	ay = bt
a6:
	fd = m.G1
	cL = 0
	if base.B2i32(fd == cL)|base.B2i32(av == cL) != 0 {
		goto a7
	}
	B = ax
a8:
	fg = m.G1
	if fg == 0 {
		goto a9
	}
	az = ay
ba:
	fh = m.G1
	if fh == 0 {
		goto bb
	}
	aA = az
	aB = aa
bc:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(av == 1) != 0 {
		goto bd
	}
	cO = g
be:
	fm = m.G1
	if fm == 0 {
		goto bf
	}
	cQ = cO
bg:
	cR = cQ
	cS = aA
	cT = aB
bh:
	fo = m.G1
	if fo == 0 {
		goto bi
	}
	cU = cR
	cV = B
	cW = cS
	cX = cT
bj:
	fp = m.G1
	if fp == 0 {
		goto bk
	}
	bu = cU
bl:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(av == 2) != 0 {
		goto bm
	}
bn:
	ft = m.G1
	if ft == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cZ = 1
	fD = m.G1
	if fD == cZ {
		o = d
		p = e
		q = br
		r = V
		s = W
		t = X
		u = f
		v = bs
		w = Y
		x = G
		y = H
		z = cZ
		goto a
	}
	c0 = cY
	goto F
aZ:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(au)))
	e0 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g = eZ
	cJ = e2
	bt = e0
	aa = e1
	goto a0
c:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bz
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = by
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	cY = 0
	goto k
a1:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	av = e9
	goto a2
a3:
	aw = cJ
	goto a4
a5:
	if aw != 0 {
		cU = g
		cV = aw
		cW = bt
		cX = aa
		goto bj
	}
	fc = *(*int32)(unsafe.Add(a, _consts[78]))
	if 4 < uint32(g) {
		goto l
	}
	if uint32(g) <= 2 {
		goto l
	}
	cK = g<<3 + 20
bp:
	ax = fc
	ay = cK
	goto a6
l:
	cK = 40
	goto bp
a7:
	m.StepsLeft = b - 1
	fe = Fn5522(m, ax, 8, ay)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bv = g
		bw = ax
		bx = ay
		by = aa
		bz = 0
		goto c
	}
	B = fe
	goto a8
a9:
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 2
	az = base.B2i32(uint32(g) < 5)
	goto ba
bb:
	if az != 0 {
		cR = g
		cS = az
		cT = aa
		goto bh
	}
	fi = *(*int32)(unsafe.Add(a, uint32(B)))
	if fi&16777216 != 0 {
		goto bq
	}
	cM = 19360000
br:
	aA = B + 16
	aB = cM
	goto bc
bq:
	cM = 19359888
	goto br
bd:
	m.StepsLeft = b - 1
	fk = Fn9282(m, aA, aB, g)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fl = m.G1
	if fl == cN {
		bv = g
		bw = B
		bx = aA
		by = aB
		bz = cN
		goto c
	}
	cO = fk
	goto be
bf:
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = fn | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	cQ = cP
	goto bg
bi:
	cY = B
	goto k
bk:
	fq = *(*int32)(unsafe.Add(a, _consts[44]))
	bu = fq
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn4959(m, bu, 16967241, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		bv = bu
		bw = cV
		bx = cW
		by = cX
		bz = 2
		goto c
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aD = c1
	goto H
I:
	if aD != 0 {
		aL = aD
		dA = V
		aM = W
		aN = X
		aO = Y
		aP = G
		aQ = H
		goto V
	}
	c2 = 0
	l = d - -64
	goto J
L:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	c6 = aE + E
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if J&1 == 0 {
		goto bs
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	c7 = E + 1
	if uint32(bB) < uint32(c7) {
		bV = d
		a3 = bB
		a4 = J
		a5 = ab
		a6 = ac
		a7 = E
		a8 = n
		a9 = l
		goto e
	}
	P = bB
	bH = ab
	ae = int32(uint32(J) >> 1)
	Q = c7
m:
	dj = Q + aE
	F = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if F&1 == 0 {
		goto bt
	}
	aH = Q + 1
	dk = base.B2i32(uint32(P) < uint32(aH))
	if uint32(P) < uint32(aH) {
		bU = d
		aV = dk
		aW = F
		aX = bH
		aY = ae
		aZ = aH
		a0 = n
		a1 = l
		goto d
	}
	bM = dk
	bN = F
	bO = int32(uint32(F) >> 1)
	bP = aH
n:
	bQ = bM
	aJ = bN
	K = bO
	L = ae
	S = bP
	goto M
bu:
	c8 = ad - 1
	c9 = 3
	bC = c8 & c9
	if uint32(ad-2) < uint32(c9) {
		goto bv
	}
	bD = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bD + 4
	if c8&-4 != bE {
		bD = bE
		goto bw
	}
	da = *(*int32)(unsafe.Add(a, uint32(bE+c6-3)))
	db = 16711935
	dc = base.I32_rotr(da&db, int32(8)) | base.I32_rotr(da, int32(24))&db
	if bC == 0 {
		P = aF
		bH = bC
		ae = dc
		Q = bA
		goto m
	}
	dd = dc
	de = bD + 5
bx:
	bF = aE + (de + E)
	df = bC
	dg = dd
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dh = fH | dg<<8
	di = 1
	bG = df - di
	if bG != 0 {
		bF = bF + di
		df = bG
		dg = dh
		goto by
	}
	P = aF
	bH = bG
	ae = dh
	Q = bA
	goto m
bs:
	aF = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if J != 0 {
		goto bz
	}
	ad = 9
bA:
	bA = E + ad
	if uint32(bA) <= uint32(aF) {
		goto bu
	}
	bV = d
	a3 = aF
	a4 = J
	a5 = ab
	a6 = ac
	a7 = E
	a8 = n
	a9 = l
	goto e
bz:
	ad = base.I32_ctz(J) + 1
	goto bA
bv:
	dd = int32(uint32(J) >> (uint(ad) % 32))
	de = 1
	goto bx
bB:
	dl = R - 1
	dm = 3
	bI = dl & dm
	if uint32(R-2) < uint32(dm) {
		goto bC
	}
	bJ = 0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = bJ + 4
	if dl&-4 != aI {
		bJ = aI
		goto bD
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI+dj-3)))
	do = 16711935
	dp = base.I32_rotr(dn&do, int32(8)) | base.I32_rotr(dn, int32(24))&do
	if bI == 0 {
		bM = bI
		bN = aI
		bO = dp
		bP = aG
		goto n
	}
	dq = dp
	dr = bJ + 5
bE:
	ds = bI
	bK = aE + (dr + Q)
	dt = dq
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	du = fI | dt<<8
	dv = 1
	dw = bK + dv
	bL = ds - dv
	if bL != 0 {
		ds = bL
		bK = dw
		dt = du
		goto bF
	}
	bM = bL
	bN = dw
	bO = du
	bP = aG
	goto n
bt:
	if F != 0 {
		goto bG
	}
	R = 9
bH:
	aG = Q + R
	if uint32(aG) <= uint32(P) {
		goto bB
	}
	bU = d
	aV = P
	aW = F
	aX = R
	aY = ae
	aZ = aG
	a0 = n
	a1 = l
	goto d
bG:
	R = base.I32_ctz(F) + 1
	goto bH
bC:
	dq = int32(uint32(F) >> (uint(R) % 32))
	dr = 1
	goto bE
N:
	m.StepsLeft = b - 1
	fK = Fn6682(m, d, L)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		o = d
		p = e
		q = bQ
		r = aJ
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 2
		goto a
	}
	af = fK
	goto O
P:
	m.StepsLeft = b - 1
	fN = Fn6682(m, d, K)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		o = d
		p = e
		q = af
		r = aJ
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 3
		goto a
	}
	ag = fN
	goto Q
R:
	m.StepsLeft = b - 1
	fQ = Fn5910(m, c, af, ag)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		o = d
		p = e
		q = af
		r = ag
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 4
		goto a
	}
	goto S
T:
	aK = n + 1
	dx = base.B2i32(aK != f)
	if aK != f {
		c3 = dx
		c4 = ag
		ab = K
		c5 = L
		E = S
		n = aK
		goto K
	}
	dy = dx
	dz = aK
	goto U
W:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if bR < 0 {
		goto bI
	}
	dB = bR
bJ:
	aR = base.B2i32(dB&64 == 0)
	aS = bR
	goto X
bI:
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
o:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dB = fU
	goto bJ
Y:
	if aR != 0 {
		dH = aR
		goto ag
	}
	aT = base.B2i32(c == 0)
	goto Z
aa:
	if aT != 0 {
		ah = aT
		goto b
	}
	dC = c & 3
	if dC != 0 {
		ah = dC
		goto b
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bS = fX & 8
	if bS != 0 {
		ah = bS
		goto b
	}
	bT = bS
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn10463(m, c)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		o = bT
		p = e
		q = aL
		r = aS
		s = aM
		t = aN
		u = f
		v = c
		w = aO
		x = aP
		y = aQ
		z = 5
		goto a
	}
	goto ad
ae:
	f1 = m.G1
	if f1 == 2 {
		goto bK
	}
	aU = c
bL:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto bM
	}
	dD = 0
bN:
	if base.B2i32(f8 == 0)|base.B2i32(dD == 0) != 0 {
		goto bO
	}
bP:
	gh = m.G1
	if gh == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gt = m.G1
	if gt == 1 {
		o = ah
		p = e
		q = aL
		r = aS
		s = aM
		t = aN
		u = f
		v = c
		w = aO
		x = aP
		y = aQ
		z = 6
		goto a
	}
	dG = dF
	goto af
bK:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aU = f7
	goto bL
bR:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + dE
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = aU
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + dE
	dF = 0
	goto p
bM:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	dD = gf
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn8231(m, aU)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bR
	}
	goto bP
bQ:
	dF = aU
	goto p
ah:
	m.StepsLeft = b
	return c
ai:
	gw = *(*int32)(unsafe.Add(a, _consts[31]))
	a2 = gw
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4959(m, a2, 16889976, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		o = a2
		p = e
		q = aV
		r = aW
		s = aX
		t = aY
		u = f
		v = c
		w = aZ
		x = a0
		y = a1
		z = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	gB = *(*int32)(unsafe.Add(a, _consts[31]))
	ba = gB
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4959(m, ba, 16889976, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		o = ba
		p = e
		q = a3
		r = a4
		s = a5
		t = a6
		u = f
		v = c
		w = a7
		x = a8
		y = a9
		z = 8
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gG = *(*int32)(unsafe.Add(a, _consts[31]))
	b7 = gG
	goto at
au:
	m.StepsLeft = b - 1
	Fn4959(m, b7, 16889976, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		o = b7
		p = bX
		q = bY
		r = bZ
		s = b0
		t = b1
		u = b2
		v = b3
		w = b4
		x = b5
		y = b6
		z = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, fx, fy, fz, fA, fB, Y, fC, fD, fE, fF, fG, fH, fI, bI, aK int32
	var dj, bJ, bK, dk, bL, fJ, fK, fL, fM, fN, fO, fP, bM, fQ, fR, dl int32
	var aL, bN, fS, dm, d, j, dn, do, f, e, c, dp, fT, fU, dq, k int32
	var F, g, fV, dr, aM, ds, aN, aj, aO, fW, dt, fX, fY, aP, fZ, f0 int32
	var p, du, dv, f1, dw, ar, as, f2, dx, f3, f4, dy, f5, aQ, f6, dz int32
	var dA, f7, aR, dB, f8, dC, dD, bO, dE, f9, dF, dG, bP, aS, bQ, ga int32
	var dH, aT, dI, Z, aU, gb, gc, aV, gd, aW, ge, L, gf, gg, gh, gi int32
	var gj, G, gk, gl, gm, gn, gp, gq, gr, gs, gt, l, at, bR, aX, bS int32
	var dJ, dK, dL, bT, gu, gv, gw, gx, gy, gz, gA, bU, gB, gC, dM, gD int32
	var gE, gF, dN, dO, gG, gH, aY, aZ, bV, bW, gI, dP, gJ, gK, dQ, gL int32
	var dR, gM, gN, dS, gO, gP, gQ, a0, bX, bY, bZ, gR, gS, dT, gT, dU int32
	var gU, dV, dW, dX, dY, dZ, gV, gW, gX, gY, gZ, g0, H, g1, g2, g3 int32
	var g4, g5, ak, g6, g7, a1, g8, g9, ha, aa, hb, b0, b1, b2, d0, d1 int32
	var d2, d3, b3, au, b4, hc, d4, b5, d5, b6, b7, ab, hd, a2, d6, d7 int32
	var d8, N, d9, a3, ac, he, ea, hf, hg, a4, hh, hi, hj, O, hk, b8 int32
	var b9, ca, cb, cc, cd, hl, av, eb, ec, a5, ad, hm, ed, a6, a7, hn int32
	var ee, ef, eg, a8, ce, ho, P, hp, hq, hr, hs, ht, I, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, n, aw, cf, a9, cg, eh, ei, ej, ch, hD int32
	var hE, hF, hG, hH, hI, hJ, ci, hK, hL, ek, hM, hN, hO, el, em, hP int32
	var hQ, ba, bb, cj, ck, hR, en, hS, hT, eo, hU, ep, hV, hW, eq, hX int32
	var hY, hZ, bc, cl, cm, cn, h0, h1, er, h2, es, h3, et, eu, ev, ew int32
	var ex, h4, h5, h6, h7, h8, h9, J, ia, ib, ic, id, ie, ax, ey, ig int32
	var ez, ih, eA, eB, al, eC, bd, ae, ii, ij, be, ik, il, im, am, in int32
	var an, co, cp, eD, eE, cq, cr, cs, ct, io, bf, eF, eG, bg, bh, ip int32
	var eH, iq, bi, cu, ir, eI, cv, cw, bj, is, it, bk, iu, iv, iw, bl int32
	var ix, cx, cy, cz, eJ, eK, eL, cA, cB, cC, iy, iz, cD, cE, cF, cG int32
	var cH, iA, iB, ay, eM, cI, Q, af, iC, bm, cJ, eN, eO, az, bn, cK int32
	var iD, iE, iF, ag, iG, eP, eQ, iH, bo, eR, cL, eS, eT, iI, ao, cM int32
	var eU, cN, cO, eV, eW, eX, cP, bp, cQ, bq, eY, iJ, cR, iK, iL, aA int32
	var br, aB, eZ, iM, cS, e0, iN, e1, e2, e3, iO, bs, e4, iP, e5, cT int32
	var iQ, aC, bt, ap, cU, cV, cW, iR, iS, aD, bu, aE, e6, iT, cX, e7 int32
	var iU, e8, e9, iV, bv, fa, iW, fb, cY, cZ, iX, c0, iY, fc, fd, iZ int32
	var i0, c1, i1, aF, c2, c3, i2, c4, c5, bw, c6, c7, c8, c9, da, i3 int32
	var fe, R, K, S, T, U, V, W, X, i4, ff, q, r, s, t, u int32
	var v, o, w, i5, bx, fg, fh, fi, db, fj, by, fk, i6, i7, i8, dc int32
	var bz, bA, i9, bB, ja, jb, jc, jd, je, aG, jf, jg, jh, ji, jj, bC int32
	var bD, bE, aH, fl, jk, jl, jm, jn, jo, jp, jq, dd, jr, js, fm, jt int32
	var ju, aq, fn, jv, jw, fo, fp, jx, jy, de, jz, jA, jB, df, dg, dh int32
	var jC, di, jD, jE, jF, fq, fr, fs, ft, fu, jG, jH, jI, jJ, jK, jL int32
	var aI, jM, jN, jO, jP, jQ, bF, bG, aJ, bH, fv, jR, fw, h, i, jS int32
	var x, y, z, A, B, C, D, E, jT, jU, jV, jW, jX, jY, ah, jZ int32
	var j0, j1 int32
	_ = jD
	ai = 0
	fx = m.G1
	if fx == 2 {
		goto x
	}
	bI = l0
	aK = l1
	dj = ai
	bJ = ai
	bK = ai
	dk = ai
	bL = ai
y:
	fJ = m.G1
	if fJ == 2 {
		goto z
	}
	bM = ai
A:
	fQ = m.G1
	if fQ == 0 {
		goto B
	}
	aL = dj
	bN = dk
C:
	fS = m.G1
	if fS == 0 {
		goto D
	}
	dm = bK
E:
	d = bI
	j = aK
	dn = aL
	do = bJ
	f = dm
	e = bM
	c = bN
	dp = bL
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = m.G1
	if fT == 0 {
		goto G
	}
	k = dn
	F = do
	g = dp
H:
	fV = m.G1
	if fV == 0 {
		goto I
	}
	aN = j
	aj = k
	aO = F
J:
	fW = m.G1
	dt = 0
	if base.B2i32(fW == dt)|base.B2i32(e == dt) != 0 {
		goto K
	}
	aP = aN
L:
	fZ = m.G1
	if fZ == 0 {
		goto M
	}
	p = aP
	du = aj
	dv = aO
N:
	f1 = m.G1
	if f1 == 0 {
		goto O
	}
	ar = du
	as = dv
P:
	f2 = m.G1
	if as != 0 {
		goto Q
	}
	dx = 1
R:
	if dx != 0 {
		goto S
	}
	dA = ar
T:
	f7 = m.G1
	if f7 == 0 {
		goto U
	}
	dC = dA
	dD = as
V:
	bO = dC
	dE = dD
W:
	f9 = m.G1
	if f9 == 0 {
		goto X
	}
	bP = bO
	aS = dE
	bQ = f
Y:
	ga = m.G1
	if aS != 0 {
		goto Z
	}
	dH = 1
aa:
	if dH != 0 {
		goto ab
	}
	d3 = bP
	b3 = aS
	au = bQ
	b4 = g
ac:
	hc = m.G1
	if hc == 0 {
		goto ad
	}
	b5 = p
	d5 = d3
	b6 = b3
	b7 = au
	ab = b4
ae:
	hd = m.G1
	if hd == 0 {
		goto af
	}
	d7 = b5
	d8 = d5
ag:
	N = d7
	d9 = d8
	a3 = b6
	ac = b7
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = m.G1
	if he == 0 {
		goto ai
	}
	a4 = d9
aj:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(e == 4) != 0 {
		goto ak
	}
	O = a4
al:
	hk = m.G1
	if hk == 0 {
		goto am
	}
	cb = N
	cc = a3
	cd = ac
an:
	hl = m.G1
	if hl == 0 {
		q = d
		r = cb
		s = O
		t = cc
		u = cd
		v = e
		o = c
		w = ab
		goto c
	}
	av = cb
	eb = O
	ec = cc
	a5 = cd
	ad = ab
ao:
	hm = m.G1
	if hm == 0 {
		goto ap
	}
	a6 = eb
	a7 = ec
aq:
	hn = m.G1
	if hn == 0 {
		goto ar
	}
	a8 = a6
	ce = a7
as:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 5) != 0 {
		goto at
	}
au:
	ie = m.G1
	if ie == 0 {
		h = a8
		i = c
		goto a
	}
	ax = a8
	ey = ce
av:
	ig = m.G1
	if ig == 0 {
		goto aw
	}
	eA = av
	eB = ey
ax:
	al = eA
	eC = ax
	bd = eB
	ae = a5
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = m.G1
	if ii == 0 {
		goto az
	}
	be = eC
aA:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(e == 6) != 0 {
		goto aB
	}
	am = be
aC:
	in = m.G1
	if in == 0 {
		goto aD
	}
	cq = al
	cr = am
	cs = bd
	ct = ae
aE:
	io = m.G1
	if io == 0 {
		R = d
		K = cq
		S = cr
		T = cs
		U = ct
		V = e
		W = c
		X = ad
		goto d
	}
	bf = cq
	eF = cr
	eG = cs
	bg = ct
	bh = ad
aF:
	ip = m.G1
	if ip == 0 {
		goto aG
	}
	bi = eF
	cu = eG
aH:
	ir = m.G1
	if bi != 0 {
		goto aI
	}
	eI = 1
aJ:
	if eI != 0 {
		goto aK
	}
	cA = bf
	cB = bi
	cC = cu
aL:
	iy = m.G1
	if iy == 0 {
		goto aM
	}
	cD = cA
	cE = cB
	cF = cC
	cG = bg
	cH = bh
aN:
	iA = m.G1
	if iA == 0 {
		goto aO
	}
	ay = cD
	eM = cE
	cI = cF
	Q = cG
	af = cH
aP:
	iC = m.G1
	if iC == 0 {
		goto aQ
	}
	az = ay
	bn = eM
	cK = cI
aR:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(e == 8) != 0 {
		goto aS
	}
	ag = bn
aT:
	iG = m.G1
	if iG == 0 {
		goto aU
	}
	bo = az
	eR = ag
	cL = cK
	eS = Q
	eT = af
aV:
	iI = m.G1
	if iI == 0 {
		goto aW
	}
	c4 = d
	c5 = bo
	bw = eR
	c6 = cL
	c7 = eS
	c8 = e
	c9 = c
	da = eT
j:
	i3 = m.G1
	if i3 != 0 {
		goto aX
	}
	fe = bw
aY:
	R = c4
	K = fe
	S = bw
	T = c6
	U = c7
	V = c8
	W = c9
	X = da
d:
	i4 = m.G1
	if K != 0 {
		goto aZ
	}
	ff = 1
a0:
	if ff == 0 {
		d = R
		j = K
		dn = S
		do = T
		f = U
		e = V
		c = W
		dp = X
		goto F
	}
	q = R
	r = K
	s = S
	t = T
	u = U
	v = V
	o = W
	w = X
c:
	i5 = m.G1
	if i5 == 0 {
		goto a1
	}
	bx = q
	fg = r
	fh = s
	fi = t
	db = u
	fj = v
	by = o
	fk = w
a2:
	i6 = m.G1
	if i6 == 0 {
		goto a3
	}
	dc = bx
	bz = fg
	bA = fh
a4:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(fj == 9) != 0 {
		goto a5
	}
a6:
	jQ = m.G1
	if jQ == 0 {
		h = bA
		i = by
		goto a
	}
	bF = bz
	bG = bA
	aJ = db
	bH = by
g:
	if aJ != 0 {
		goto a7
	}
	fv = bF
a8:
	jR = m.G1
	if jR != 0 {
		goto a9
	}
	fw = fv
ba:
	h = fw
	i = bH
a:
	jS = m.G1
	if jS == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 28
	fB = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(Y)))
	fD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	fI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bI = fC
	aK = fI
	dj = fD
	bJ = fE
	bK = fF
	dk = fG
	bL = fH
	goto y
b:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = E
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = D
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 28
	m.StepsLeft = b
	return 0
z:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bM = fP
	goto A
B:
	fR = m.G0
	dl = fR - 16
	m.G0 = dl
	aL = base.B2i32(aK == 0)
	bN = dl
	goto C
D:
	if aL != 0 {
		bx = bI
		fg = aK
		fh = aL
		fi = bJ
		db = bK
		fj = bM
		by = bN
		fk = bL
		goto a2
	}
	dm = 0
	goto E
G:
	fU = *(*int32)(unsafe.Add(a, uint32(j)))
	dq = int32(uint32(fU)>>8) & 127
	k = 0
	F = dq
	g = dq - 1
	goto H
I:
	switch g {
	case 0:
		bf = j
		eF = k
		eG = F
		bg = f
		bh = g
		goto aF
	case 1, 2:
		ay = j
		eM = k
		cI = F
		Q = f
		af = g
		goto aP
	case 3, 4:
		b5 = j
		d5 = k
		b6 = F
		b7 = f
		ab = g
		goto ae
	case 5:
		av = j
		eb = k
		ec = F
		a5 = f
		ad = g
		goto ao
	default:
		h = k
		i = c
		goto a
	case 13, 14, 15, 16, 45:
		bF = j
		bG = k
		aJ = f
		bH = c
		goto g
	case 17:
		cD = j
		cE = k
		cF = F
		cG = f
		cH = g
		goto aN
	case 18:
		p = j
		du = k
		dv = F
		goto N
	case 20:
	case 23, 24, 25:
		bo = j
		eR = k
		cL = F
		eS = f
		eT = g
		goto aV
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+24)))
	ds = base.B2i32(aM == 0)
	if aM == 0 {
		c4 = d
		c5 = aM
		bw = dr
		c6 = ds
		c7 = f
		c8 = e
		c9 = c
		da = g
		goto j
	}
	aN = aM
	aj = dr
	aO = ds
	goto J
K:
	m.StepsLeft = b - 1
	fX = Fn7849(m, d, aN)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		x = d
		y = aN
		z = aj
		A = aO
		B = f
		C = c
		D = g
		E = 0
		goto b
	}
	aP = fX
	goto L
M:
	f0 = base.B2i32(aP == 0)
	if aP == 0 {
		c4 = d
		c5 = f0
		bw = aj
		c6 = aO
		c7 = f
		c8 = e
		c9 = c
		da = g
		goto j
	}
	bF = aj
	bG = aj
	aJ = f
	bH = c
	goto g
O:
	dw = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ar = dw
	as = base.B2i32(dw == 0)
	goto P
Q:
	dx = f2
	goto R
S:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 1) != 0 {
		goto bc
	}
	aQ = ar
bd:
	f6 = m.G1
	if aQ != 0 {
		goto be
	}
	dz = 1
bf:
	if dz == 0 {
		bO = aQ
		dE = as
		goto W
	}
	dA = aQ
	goto T
bc:
	m.StepsLeft = b - 1
	f4 = Fn7849(m, d, ar)
	a = m.M
	b = m.StepsLeft
	dy = 1
	f5 = m.G1
	if f5 == dy {
		x = d
		y = p
		z = ar
		A = as
		B = f
		C = c
		D = g
		E = dy
		goto b
	}
	aQ = f4
	goto bd
be:
	dz = f6
	goto bf
U:
	aR = 0
	dB = *(*int32)(unsafe.Add(a, uint32(p+32)))
	f8 = base.B2i32(dB == aR)
	if dB == aR {
		h = aR
		i = c
		goto a
	}
	dC = aR
	dD = f8
	goto V
X:
	if f != 0 {
		goto bg
	}
	dF = bO
bh:
	dG = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bP = dG
	aS = base.B2i32(dG == 0)
	bQ = dF
	goto Y
bg:
	dF = f
	goto bh
Z:
	dH = ga
	goto aa
ab:
	aT = bP
	dI = aS
	Z = bQ
	aU = g
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = m.G1
	if gb == 0 {
		goto bj
	}
	aV = dI
bk:
	gd = m.G1
	if gd == 0 {
		goto bl
	}
	aW = aT
bm:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 2) != 0 {
		goto bn
	}
bo:
	g5 = m.G1
	if g5 == 0 {
		h = aW
		i = c
		goto a
	}
	ak = aW
bp:
	g6 = m.G1
	if g6 == 0 {
		goto bq
	}
	a1 = aV
br:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(e == 3) != 0 {
		goto bs
	}
	aa = a1
bt:
	hb = m.G1
	if hb == 0 {
		goto bu
	}
	d0 = ak
	d1 = Z
	d2 = aU
bv:
	d3 = d0
	b3 = aa
	au = d1
	b4 = d2
	goto ac
bj:
	gc = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = base.B2i32(gc&32512 == 5120)
	goto bk
bl:
	if aV != 0 {
		ak = aT
		goto bp
	}
	aW = 0
	goto bm
bn:
	L = 0
	gf = m.G1
	if gf == 2 {
		goto bw
	}
	l = d
	at = L
	bR = 16886094
	aX = L
	bS = L
	dJ = L
	dK = L
	dL = L
	bT = L
bx:
	gu = m.G1
	if gu == 2 {
		goto by
	}
	bU = L
bz:
	gB = m.G1
	if gB == 0 {
		goto bA
	}
	aY = at
	aZ = dJ
	bV = dK
	bW = dL
bB:
	gI = m.G1
	dP = 0
	if base.B2i32(gI == dP)|base.B2i32(bU == dP) != 0 {
		goto bC
	}
	dQ = aY
bD:
	gL = m.G1
	if gL == 0 {
		goto bE
	}
	a0 = l
	bX = dQ
	bY = bS
	bZ = bT
bF:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(bU == 1) != 0 {
		goto bG
	}
	dU = a0
bH:
	gU = m.G1
	if gU == 0 {
		goto bI
	}
k:
	g4 = m.G1
	if g4 == 1 {
		x = d
		y = p
		z = aW
		A = aV
		B = Z
		C = c
		D = aU
		E = 2
		goto b
	}
	goto bo
bw:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 36
	gj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(G)))
	gl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gr = *(*int32)(unsafe.Add(a, uint32(G)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(G)+32))
	gt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = gk
	at = gt
	bR = gl
	aX = gm
	bS = gn
	dJ = gp
	dK = gq
	dL = gr
	bT = gs
	goto bx
l:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = dZ
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = bW
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = dY
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 36
	goto k
by:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	bU = gA
	goto bz
bA:
	gC = m.G0
	dM = gC - 16
	m.G0 = dM
	if at != 0 {
		goto bJ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l+40)))
	gF = *(*int32)(unsafe.Add(a, uint32(l+36)))
	dN = gE - gF
	dO = l + 144
bK:
	gG = *(*int32)(unsafe.Add(a, uint32(dO)))
	gH = *(*int32)(unsafe.Add(a, uint32(l+180)))
	aY = gH
	aZ = dM
	bV = dN
	bW = gG
	goto bB
bJ:
	gD = *(*int32)(unsafe.Add(a, uint32(at+12)))
	dN = gD
	dO = at + 8
	goto bK
bC:
	m.StepsLeft = b - 1
	gJ = Fn6198(m, aY)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		dV = l
		dW = aY
		dX = bS
		dY = bT
		dZ = 0
		goto l
	}
	dQ = gJ
	goto bD
bE:
	dR = l + 240
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	gN = gM | 4096
	*(*uint16)(unsafe.Add(a, uint32(dR))) = uint16(gN)
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aX
	dS = l + 260
	gO = *(*int32)(unsafe.Add(a, uint32(dS)))
	gP = *(*int32)(unsafe.Add(a, uint32(l+152)))
	gQ = *(*int32)(unsafe.Add(a, uint32(l+156)))
	a0 = gQ
	bX = dS
	bY = gO
	bZ = gP
	goto bF
bG:
	m.StepsLeft = b - 1
	gS = Fn4958(m, bY, bZ, bW, bV, a0, bR, aX)
	a = m.M
	b = m.StepsLeft
	dT = 1
	gT = m.G1
	if gT == dT {
		dV = a0
		dW = bX
		dX = bY
		dY = bZ
		dZ = dT
		goto l
	}
	dU = gS
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(bX))) = dU
	m.G0 = aZ + 16
	goto k
bq:
	g7 = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	a1 = g7
	goto br
bs:
	m.StepsLeft = b - 1
	g9 = Fn7849(m, d, a1)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		x = d
		y = p
		z = ak
		A = a1
		B = Z
		C = c
		D = aU
		E = 3
		goto b
	}
	aa = g9
	goto bt
bu:
	b0 = base.B2i32(aa == 0)
	if aa == 0 {
		q = d
		r = p
		s = ak
		t = aa
		u = Z
		v = e
		o = c
		w = b0
		goto c
	}
	if Z != 0 {
		goto bL
	}
	b1 = aa
bM:
	b2 = *(*int32)(unsafe.Add(a, uint32(ak+36)))
	if b2 != 0 {
		aT = b2
		dI = aa
		Z = b1
		aU = b0
		goto bi
	}
	d0 = b2
	d1 = b1
	d2 = b0
	goto bv
bL:
	b1 = Z
	goto bM
ad:
	d4 = *(*int32)(unsafe.Add(a, uint32(p+32)))
	if d4 != 0 {
		R = d
		K = d4
		S = au
		T = b3
		U = au
		V = e
		W = c
		X = b4
		goto d
	}
	h = au
	i = c
	goto a
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	d6 = base.B2i32(a2 == 0)
	if a2 == 0 {
		q = d
		r = a2
		s = d6
		t = b6
		u = b7
		v = e
		o = c
		w = ab
		goto c
	}
	d7 = a2
	d8 = d6
	goto ag
ai:
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	hf = base.B2i32(ea&32512 != 1792)
	if ea&32512 != 1792 {
		R = d
		K = N
		S = hf
		T = a3
		U = ac
		V = e
		W = c
		X = ab
		goto d
	}
	hg = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a4 = hg
	goto aj
ak:
	m.StepsLeft = b - 1
	hi = Fn7849(m, d, a4)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		x = d
		y = N
		z = a4
		A = a3
		B = ac
		C = c
		D = ab
		E = 4
		goto b
	}
	O = hi
	goto al
am:
	b8 = base.B2i32(O == 0)
	if O == 0 {
		q = d
		r = N
		s = O
		t = b8
		u = ac
		v = e
		o = c
		w = ab
		goto c
	}
	if ac != 0 {
		goto bN
	}
	b9 = O
bO:
	ca = *(*int32)(unsafe.Add(a, uint32(N+32)))
	if ca != 0 {
		N = ca
		d9 = O
		a3 = b8
		ac = b9
		goto ah
	}
	cb = ca
	cc = b8
	cd = b9
	goto an
bN:
	b9 = ac
	goto bO
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(av+28)))
	a6 = ed
	a7 = base.B2i32(ed == 0)
	goto aq
ar:
	if a7 == 0 {
		goto bP
	}
	eg = a7
bQ:
	a8 = 0
	ce = eg
	goto as
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(a6)))
	ef = base.B2i32(ee&32512 == 2048)
	if ee&32512 == 2048 {
		ax = a6
		ey = ef
		goto av
	}
	eg = ef
	goto bQ
at:
	P = 0
	hp = m.G1
	if hp == 2 {
		goto bR
	}
	n = d
	aw = P
	cf = 16886094
	a9 = P
	cg = P
	eh = P
	ei = P
	ej = P
	ch = P
bS:
	hD = m.G1
	if hD == 2 {
		goto bT
	}
	ci = P
bU:
	hK = m.G1
	if hK == 0 {
		goto bV
	}
	ba = aw
	bb = eh
	cj = ei
	ck = ej
bW:
	hR = m.G1
	en = 0
	if base.B2i32(hR == en)|base.B2i32(ci == en) != 0 {
		goto bX
	}
	eo = ba
bY:
	hU = m.G1
	if hU == 0 {
		goto bZ
	}
	bc = n
	cl = eo
	cm = cg
	cn = ch
b0:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(ci == 1) != 0 {
		goto b1
	}
	es = bc
b2:
	h3 = m.G1
	if h3 == 0 {
		goto b3
	}
m:
	id = m.G1
	if id == 1 {
		x = d
		y = av
		z = a8
		A = ce
		B = a5
		C = c
		D = ad
		E = 5
		goto b
	}
	goto au
bR:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 36
	ht = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(I)))
	hv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(I)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(I)+24))
	hA = *(*int32)(unsafe.Add(a, uint32(I)+28))
	hB = *(*int32)(unsafe.Add(a, uint32(I)+32))
	hC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = hu
	aw = hC
	cf = hv
	a9 = hw
	cg = hx
	eh = hy
	ei = hz
	ej = hA
	ch = hB
	goto bS
n:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = ex
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ev
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = cj
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = ck
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = ew
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 36
	goto m
bT:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	ci = hJ
	goto bU
bV:
	hL = m.G0
	ek = hL - 16
	m.G0 = ek
	if aw != 0 {
		goto b4
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n+40)))
	hO = *(*int32)(unsafe.Add(a, uint32(n+36)))
	el = hN - hO
	em = n + 144
b5:
	hP = *(*int32)(unsafe.Add(a, uint32(em)))
	hQ = *(*int32)(unsafe.Add(a, uint32(n+180)))
	ba = hQ
	bb = ek
	cj = el
	ck = hP
	goto bW
b4:
	hM = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	el = hM
	em = aw + 8
	goto b5
bX:
	m.StepsLeft = b - 1
	hS = Fn6198(m, ba)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		et = n
		eu = ba
		ev = cg
		ew = ch
		ex = 0
		goto n
	}
	eo = hS
	goto bY
bZ:
	ep = n + 240
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	hW = hV | 4096
	*(*uint16)(unsafe.Add(a, uint32(ep))) = uint16(hW)
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	eq = n + 260
	hX = *(*int32)(unsafe.Add(a, uint32(eq)))
	hY = *(*int32)(unsafe.Add(a, uint32(n+152)))
	hZ = *(*int32)(unsafe.Add(a, uint32(n+156)))
	bc = hZ
	cl = eq
	cm = hX
	cn = hY
	goto b0
b1:
	m.StepsLeft = b - 1
	h1 = Fn4958(m, cm, cn, ck, cj, bc, cf, a9)
	a = m.M
	b = m.StepsLeft
	er = 1
	h2 = m.G1
	if h2 == er {
		et = bc
		eu = cl
		ev = cm
		ew = cn
		ex = er
		goto n
	}
	es = h1
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(cl))) = es
	m.G0 = bb + 16
	goto m
aw:
	ez = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	ih = base.B2i32(ez == 0)
	if ez == 0 {
		bF = av
		bG = ax
		aJ = a5
		bH = c
		goto g
	}
	eA = ax
	eB = ih
	goto ax
az:
	ij = *(*int32)(unsafe.Add(a, uint32(al+28)))
	be = ij
	goto aA
aB:
	m.StepsLeft = b - 1
	il = Fn7849(m, d, be)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		x = d
		y = al
		z = be
		A = bd
		B = ae
		C = c
		D = ad
		E = 6
		goto b
	}
	am = il
	goto aC
aD:
	if am == 0 {
		q = d
		r = al
		s = am
		t = bd
		u = ae
		v = e
		o = c
		w = ad
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(al+32)))
	co = base.B2i32(an == 0)
	if an == 0 {
		q = d
		r = an
		s = am
		t = co
		u = ae
		v = e
		o = c
		w = ad
		goto c
	}
	if ae != 0 {
		goto b6
	}
	cp = am
b7:
	eD = *(*int32)(unsafe.Add(a, uint32(an)))
	eE = base.B2i32(eD&32512 == 2048)
	if eD&32512 == 2048 {
		al = an
		eC = eE
		bd = co
		ae = cp
		goto ay
	}
	cq = an
	cr = eE
	cs = co
	ct = cp
	goto aE
b6:
	cp = ae
	goto b7
aG:
	eH = bf + 32
	iq = *(*int32)(unsafe.Add(a, uint32(eH)))
	bi = base.B2i32(iq == 0)
	cu = eH
	goto aH
aI:
	eI = ir
	goto aJ
aK:
	cv = bf
	cw = bi
	bj = cu
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = m.G1
	if is == 0 {
		goto b9
	}
	bk = cv
ca:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(e == 7) != 0 {
		goto cb
	}
	bl = cw
cc:
	ix = m.G1
	if ix == 0 {
		goto cd
	}
	eJ = bk
	eK = bl
	eL = bj
ce:
	cA = eJ
	cB = eK
	cC = eL
	goto aL
b9:
	it = *(*int32)(unsafe.Add(a, uint32(cv+24)))
	bk = it
	goto ca
cb:
	m.StepsLeft = b - 1
	iv = Fn7849(m, d, bk)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		x = d
		y = bk
		z = cw
		A = bj
		B = bg
		C = c
		D = bh
		E = 7
		goto b
	}
	bl = iv
	goto cc
cd:
	if bl != 0 {
		h = bl
		i = c
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bj)))
	cy = cx + 32
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz != 0 {
		cv = cx
		cw = cz
		bj = cy
		goto b8
	}
	eJ = cx
	eK = cz
	eL = cy
	goto ce
aM:
	iz = *(*int32)(unsafe.Add(a, uint32(cA+24)))
	R = d
	K = iz
	S = cB
	T = cC
	U = bg
	V = e
	W = c
	X = bh
	goto d
aO:
	iB = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	R = d
	K = iB
	S = cE
	T = cF
	U = cG
	V = e
	W = c
	X = cH
	goto d
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bm == 0 {
		q = d
		r = ay
		s = bm
		t = cI
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	cJ = ay + 32
	eN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	eO = base.B2i32(eN == 0)
	if eN == 0 {
		q = d
		r = cJ
		s = bm
		t = eO
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	az = cJ
	bn = bm
	cK = eO
	goto aR
aS:
	m.StepsLeft = b - 1
	iE = Fn7849(m, d, bn)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		x = d
		y = az
		z = bn
		A = cK
		B = Q
		C = c
		D = af
		E = 8
		goto b
	}
	ag = iE
	goto aT
aU:
	eP = base.B2i32(ag == 0)
	if ag == 0 {
		q = d
		r = az
		s = ag
		t = eP
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	if Q != 0 {
		goto cf
	}
	eQ = ag
cg:
	iH = *(*int32)(unsafe.Add(a, uint32(az)))
	R = d
	K = iH
	S = ag
	T = eP
	U = eQ
	V = e
	W = c
	X = af
	goto d
cf:
	eQ = Q
	goto cg
aW:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	switch cL - 25 {
	case 0:
		goto ch
	case 1:
		goto ci
	default:
		h = ao
		i = c
		goto a
	}
o:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c3 == 0 {
		h = ao
		i = c
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = i2 | -2147483648
	h = ao
	i = c
	goto a
ci:
	ap = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	cU = c + 12
	cV = *(*int32)(unsafe.Add(a, uint32(d+128)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	if 2 <= uint32(cW) {
		goto cj
	}
	fc = cW
ck:
	fd = 0
	if fc != 1 {
		aF = fd
		goto e
	}
	if uint32(ap) < 3904 {
		goto p
	}
	if ap&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(ap)>>4)-253) {
		aF = fd
		goto e
	}
p:
	iZ = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	i0 = Fn6675(m, ap, iZ)
	a = m.M
	b = m.StepsLeft
	c2 = i0
q:
	if c2 == 0 {
		h = ao
		i = c
		goto a
	}
	goto o
ch:
	cM = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	eU = c + 12
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(d+128)))
	eV = *(*int32)(unsafe.Add(a, uint32(cO)))
	eW = *(*int32)(unsafe.Add(a, uint32(cO+8)))
	eX = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	if eX == cN {
		goto cl
	}
	cP = eV
	bp = eW
	cQ = eX
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if 2 <= uint32(bq) {
		goto cn
	}
	if bq != 1 {
		aA = cP
		br = bp
		aB = cQ
		goto h
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	iL = Fn6676(m, cM, iK)
	a = m.M
	b = m.StepsLeft
	bt = iL
i:
	if bt != 0 {
		goto o
	}
	h = ao
	i = c
	goto a
h:
	if uint32(aA) < 2 {
		goto r
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if eZ <= 0 {
		goto r
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aA)))
	cS = iM
	e0 = eZ
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cM == iN {
		goto cp
	}
	e1 = e0 - 1
	if e1 != 0 {
		cS = cS + 4
		e0 = e1
		goto co
	}
r:
	e2 = 0
	if uint32(aB) < 2 {
		aC = e2
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if e3 <= 0 {
		aC = e2
		goto f
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	bs = 0
	e4 = e3
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bs+iO)))
	if iP == cM {
		goto cr
	}
	e5 = e4 - 1
	if e5 != 0 {
		bs = bs + 4
		e4 = e5
		goto cq
	}
	bt = 0
	goto i
cl:
	aA = eV
	br = eW
	aB = cN
	goto h
cn:
	eY = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	if bp != 0 {
		goto cs
	}
	cR = 0
ct:
	if bq != 0 {
		cP = eY
		bp = cR
		cQ = bq
		goto cm
	}
	aA = eY
	br = cR
	aB = cN
	goto h
cs:
	iJ = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	cR = iJ
	goto ct
cp:
	bt = 1
	goto i
f:
	bt = aC
	goto i
cr:
	cT = 1
	if eU == 0 {
		aC = cT
		goto f
	}
	if br == 0 {
		aC = cT
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = iQ + bs
	aC = cT
	goto f
e:
	c2 = aF
	goto q
cu:
	c1 = 1
	if cU == 0 {
		aF = c1
		goto e
	}
	if aD == 0 {
		aF = c1
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = i1 + bv
	aF = c1
	goto e
cj:
	iR = *(*int32)(unsafe.Add(a, uint32(cV+8)))
	iS = *(*int32)(unsafe.Add(a, uint32(cV)))
	aD = iR
	bu = cW
	aE = iS
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE) < 2 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if e6 <= 0 {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aE)))
	cX = iT
	e7 = e6
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ap == iU {
		goto cx
	}
	e8 = e7 - 1
	if e8 != 0 {
		cX = cX + 4
		e7 = e8
		goto cw
	}
s:
	e9 = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if 0 < e9 {
		goto cy
	}
cz:
	cY = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	cZ = 0
	if cU == cZ {
		c0 = cZ
		goto t
	}
	if aD == 0 {
		c0 = cZ
		goto t
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	c0 = iX
t:
	iY = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if 1 < uint32(cY) {
		aD = c0
		bu = cY
		aE = iY
		goto cv
	}
	fc = cY
	goto ck
cx:
	c2 = 1
	goto q
cy:
	iV = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = 0
	fa = e9
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bv+iV)))
	if iW == ap {
		goto cu
	}
	fb = fa - 1
	if fb != 0 {
		bv = bv + 4
		fa = fb
		goto cA
	}
	goto cz
aX:
	fe = c5
	goto aY
aZ:
	ff = i4
	goto a0
a1:
	h = 0
	i = o
	goto a
a3:
	i7 = *(*int32)(unsafe.Add(a, uint32(bx+148)))
	i8 = *(*int32)(unsafe.Add(a, uint32(bx+144)))
	dc = i8
	bz = i7
	bA = 0
	goto a4
a5:
	bB = 0
	ja = m.G1
	if ja == 2 {
		goto cB
	}
	bC = bz
	bD = dc
	bE = 16843430
	aH = bB
	fl = bB
cC:
	jk = m.G1
	if jk == 2 {
		goto cD
	}
	dd = bB
cE:
	jr = m.G1
	if jr == 0 {
		goto cF
	}
	aq = fl
	fn = bB
cG:
	jv = m.G1
	if jv == 0 {
		goto cH
	}
cI:
	jw = m.G1
	fo = 0
	if base.B2i32(jw == fo)|base.B2i32(dd == fo) != 0 {
		goto cJ
	}
	de = aH
cK:
	jz = m.G1
	if jz == 0 {
		goto cL
	}
	df = bC
	dg = bD
	dh = bE
cM:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(dd == 1) != 0 {
		goto cN
	}
u:
	jF = m.G1
	if jF == 0 {
		goto cO
	}
v:
	jP = m.G1
	if jP == 1 {
		x = dc
		y = bz
		z = bA
		A = fi
		B = db
		C = by
		D = fk
		E = 9
		goto b
	}
	goto a6
cB:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 20
	je = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(aG)))
	jg = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	bC = jf
	bD = jg
	bE = jh
	aH = ji
	fl = jj
	goto cC
w:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = fu
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fq
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = aq
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 20
	goto v
cD:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	dd = jq
	goto cE
cF:
	js = m.G0
	fm = js - 16
	m.G0 = fm
	m.StepsLeft = b - 1
	jt = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	aq = fm
	fn = base.B2i32(ju&-3 == 0)
	goto cG
cH:
	if fn != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aH
	goto cI
cJ:
	fp = 0
	m.StepsLeft = b - 1
	jx = Fn4967(m, fp, bC, bD, bE, aH)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		fq = bC
		fr = bD
		fs = bE
		ft = aH
		fu = fp
		goto w
	}
	de = jx
	goto cK
cL:
	jA = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = de
	jB = *(*int32)(unsafe.Add(a, _consts[80]))
	df = jB
	dg = aq + 12
	dh = jA
	goto cM
cN:
	di = 1
	m.StepsLeft = b - 1
	jD = Fn10856(m, dh, df, di, dg)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == di {
		fq = df
		fr = dg
		fs = dh
		ft = de
		fu = di
		goto w
	}
	goto u
cO:
	m.G0 = aq + 16
	goto v
a7:
	fv = aJ
	goto a8
a9:
	fw = bG
	goto ba
bb:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
}
func Fn7930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, b, G, an, A, W, bi, bj, H, l, i, bk, k, ci int32
	var cj, ck, cl, cm, cn, co, n, cp, bl, aK, aL, I, X, Y, aM, cq int32
	var cr, cs, ct, cu, cv, B, ao, J, K, L, cw, bm, aN, cx, cy, cz int32
	var cA, cB, aO, cC, cD, cE, ap, aP, bn, cF, cG, cH, cI, cJ, cK, cL int32
	var bo, cM, cN, N, cO, bp, cP, cQ, aQ, cR, cS, cT, cU, cV, cW, cX int32
	var aR, cY, cZ, c0, bq, c1, Z, c2, c3, aq, c4, c5, br, c6, f, c7 int32
	var aS, aT, c8, bs, bt, bu, bv, aU, bw, aa, c9, da, db, dc, dd, de int32
	var C, ar, O, ab, P, df, aV, dg, dh, di, dj, dk, aW, dl, dm, dn int32
	var as, aX, bx, do, dp, dq, dr, ds, dt, du, by, dv, dw, Q, dx, bz int32
	var dy, dz, aY, dA, dB, dC, dD, dE, dF, dG, aZ, dH, dI, dJ, bA, dK int32
	var ac, dL, dM, at, dN, dO, dP, g, dQ, a0, a1, dR, bB, bC, bD, ad int32
	var ae, bE, bF, bG, dS, dT, dU, dV, dW, dX, D, au, R, E, S, dY int32
	var a2, dZ, d0, d1, d2, d3, a3, d4, d5, d6, av, a4, bH, d7, d8, d9 int32
	var ea, eb, ec, ed, bI, ee, ef, T, eg, bJ, eh, ei, a5, ej, ek, el int32
	var em, en, eo, ep, a6, eq, er, es, bK, et, af, eu, ev, aw, ew, ex int32
	var ey, d, ez, a7, a8, eA, bL, ag, bM, ah, ai, bN, aj, bO, bP, eB int32
	var eC, eD, eE, eF, eG, ax, F, U, ak, al, eH, a9, eI, eJ, eK, eL int32
	var eM, ba, eN, eO, eP, ay, bb, bQ, eQ, eR, eS, eT, eU, eV, eW, bR int32
	var eX, eY, V, eZ, bS, e0, e1, bc, e2, e3, e4, e5, e6, e7, e8, bd int32
	var e9, fa, fb, bT, fc, az, fd, fe, aA, ff, fg, fh, e, fi, bU, be int32
	var bf, fj, bV, bW, aB, am, aC, aD, aE, aF, aG, aH, aI, aJ, fk, fl int32
	var fm, bg, fn, fo, bh, fp, fq, fr, fs, o, p, q, r, s, t, u int32
	var v, w, x, y, ft, fu, fv, fw, fx, fy, j, fz, fA, fB int32
	var bX, bY, bZ, b0 int64
	_ = fq
	z = 0
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	b = l0
	G = l1
	an = l2
	A = l3
	W = l4
	bi = z
	bj = z
	H = z
	l = z
	i = z
	bk = z
	k = z
m:
	ci = m.G1
	if ci == 2 {
		goto n
	}
	n = z
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	I = an
	X = bi
	Y = bj
	aM = bk
q:
	cq = m.G1
	if cq == 0 {
		goto r
	}
	B = G
	ao = I
	J = W
	K = X
	L = Y
s:
	cw = m.G1
	bm = 0
	if base.B2i32(cw == bm)|base.B2i32(n == bm) != 0 {
		goto t
	}
	Z = H
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	aq = ao
w:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	f = aq
y:
	c7 = m.G1
	if c7 == 0 {
		goto z
	}
	bt = B
	bu = f
	bv = J
	aU = K
	bw = L
	aa = Z
A:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	C = bt
	ar = bu
	O = A
	ab = bv
	P = bw
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ac = aU
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	at = ar
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	g = at
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	bC = C
	bD = g
	ad = O
	ae = ab
	bE = ac
	bF = P
	bG = aa
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	D = bC
	au = bD
	R = bE
	E = bF
	S = bG
M:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	af = l
O:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	aw = au
Q:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(n == 5) != 0 {
		goto R
	}
	d = aw
S:
	ez = m.G1
	if ez == 0 {
		goto T
	}
	ag = D
	bM = d
	ah = ad
	ai = ae
	bN = R
	aj = E
	bO = S
	bP = af
U:
	eB = m.G1
	if eB == 0 {
		goto V
	}
	ax = bM
	F = bN
	U = bO
	ak = bP
	al = k
W:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(n == 6) != 0 {
		goto X
	}
	az = i
Y:
	fd = m.G1
	if fd == 0 {
		goto Z
	}
	aA = ax
aa:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 7) != 0 {
		goto ab
	}
	e = aA
ac:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	bV = ag
	bW = ah
ae:
	aB = bV
	am = e
	aC = bW
	aD = ai
	aE = F
	aF = aj
	aG = U
	aH = ak
	aI = az
	aJ = al
b:
	fk = m.G1
	if fk == 0 {
		goto af
	}
	bg = aB
ag:
	fn = m.G1
	if fn == 0 {
		goto ah
	}
	bh = bg
ai:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(n == 8) != 0 {
		goto aj
	}
c:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 48
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = b6
	G = ch
	an = b7
	A = b8
	W = b9
	bi = ca
	bj = cb
	H = cc
	l = cd
	i = cg
	bk = ce
	k = cf
	goto m
a:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = y
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = w
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 48
	m.StepsLeft = c
	return 0
n:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	n = co
	goto o
p:
	bl = an & 1
	if bl != 0 {
		goto al
	}
	aK = G
am:
	if 2 <= uint32(an) {
		goto an
	}
	aL = aK
ao:
	I = aL - 314
	X = aK
	Y = bl
	aM = aL
	goto q
al:
	aK = 316
	goto am
an:
	aL = 317
	goto ao
r:
	switch I - 1 {
	case 0:
		bt = G
		bu = I
		bv = W
		aU = X
		bw = Y
		aa = H
		goto A
	case 1:
		bC = G
		bD = I
		ad = A
		ae = W
		bE = X
		bF = Y
		bG = H
		goto K
	case 2:
		ag = G
		bM = I
		ah = A
		ai = W
		bN = X
		aj = Y
		bO = H
		bP = l
		goto U
	default:
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+48)))
	cs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ct = *(*int32)(unsafe.Add(a, uint32(b+36)))
	cu = *(*int32)(unsafe.Add(a, uint32(b+124)))
	cv = *(*int32)(unsafe.Add(a, uint32(b+144)))
	B = cv
	ao = cu
	J = ct
	K = cs
	L = cr
	goto s
t:
	aN = 0
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	ap = ao
	aP = aN
	bn = aN
aq:
	cF = m.G1
	if cF == 2 {
		goto ar
	}
	bo = aN
as:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	N = bn
au:
	cO = m.G1
	bp = 0
	if base.B2i32(cO == bp)|base.B2i32(bo == bp) != 0 {
		goto av
	}
	aQ = aP
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c1 = m.G1
	if c1 == 1 {
		o = B
		p = ao
		q = A
		r = J
		s = K
		t = L
		u = H
		v = l
		w = i
		x = k
		y = 0
		goto a
	}
	Z = bq
	goto u
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ap = cC
	aP = cE
	bn = cD
	goto aq
ay:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ap
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aP
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bq = 0
	goto d
ar:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	bo = cL
	goto as
at:
	m.StepsLeft = c - 1
	cN = Fn12576(m, ap)
	a = m.M
	c = m.StepsLeft
	N = cN + 1
	goto au
av:
	m.StepsLeft = c - 1
	cP = Fn5695(m, N)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ay
	}
	aQ = cP
	goto aw
ax:
	if N == 0 {
		goto e
	}
	if N == 0 {
		goto e
	}
	base.MemoryCopy(m, aQ, ap, N)
e:
	bq = aQ
	goto d
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aq = c3
	goto w
x:
	m.StepsLeft = c - 1
	c5 = Fn7281(m, aq, 59, 36, 4)
	a = m.M
	c = m.StepsLeft
	br = 1
	c6 = m.G1
	if c6 == br {
		o = B
		p = aq
		q = A
		r = J
		s = K
		t = L
		u = Z
		v = l
		w = i
		x = k
		y = br
		goto a
	}
	f = c5
	goto y
z:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bX
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bX
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 15104
	*(*int32)(unsafe.Add(a, uint32(f+16))) = K - J
	*(*int32)(unsafe.Add(a, uint32(f+12))) = B
	*(*int32)(unsafe.Add(a, uint32(f+8))) = L - J
	*(*int32)(unsafe.Add(a, uint32(f+4))) = B
	*(*int32)(unsafe.Add(a, uint32(f+32))) = A
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = Z
	aS = b + 208
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aT
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c8&32767 | B<<15
	bs = aT + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bs
	aB = bs
	am = f
	aC = aS
	aD = aT
	aE = K
	aF = L
	aG = Z
	aH = l
	aI = i
	aJ = k
	goto b
B:
	da = *(*int32)(unsafe.Add(a, uint32(b+48)))
	db = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dc = *(*int32)(unsafe.Add(a, uint32(b+36)))
	dd = *(*int32)(unsafe.Add(a, uint32(b+124)))
	de = *(*int32)(unsafe.Add(a, uint32(b+144)))
	C = de
	ar = dd
	O = dc
	ab = da
	P = db
	goto C
D:
	aV = 0
	dg = m.G1
	if dg == 2 {
		goto az
	}
	as = ar
	aX = aV
	bx = aV
aA:
	do = m.G1
	if do == 2 {
		goto aB
	}
	by = aV
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	Q = bx
aE:
	dx = m.G1
	bz = 0
	if base.B2i32(dx == bz)|base.B2i32(by == bz) != 0 {
		goto aF
	}
	aY = aX
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dK = m.G1
	if dK == 1 {
		o = C
		p = ar
		q = O
		r = ab
		s = aU
		t = P
		u = aa
		v = l
		w = i
		x = k
		y = 2
		goto a
	}
	ac = bA
	goto E
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aW)))
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	as = dl
	aX = dn
	bx = dm
	goto aA
aI:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = as
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aX
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	bA = 0
	goto f
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	by = du
	goto aC
aD:
	m.StepsLeft = c - 1
	dw = Fn12576(m, as)
	a = m.M
	c = m.StepsLeft
	Q = dw + 1
	goto aE
aF:
	m.StepsLeft = c - 1
	dy = Fn5695(m, Q)
	a = m.M
	c = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aI
	}
	aY = dy
	goto aG
aH:
	if Q == 0 {
		goto g
	}
	if Q == 0 {
		goto g
	}
	base.MemoryCopy(m, aY, as, Q)
g:
	bA = aY
	goto f
F:
	dM = *(*int32)(unsafe.Add(a, uint32(b+204)))
	at = dM
	goto G
H:
	m.StepsLeft = c - 1
	dO = Fn7281(m, at, 60, 32, 4)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = C
		p = at
		q = O
		r = ab
		s = ac
		t = P
		u = aa
		v = l
		w = i
		x = k
		y = 3
		goto a
	}
	g = dO
	goto I
J:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = bY
	*(*int64)(unsafe.Add(a, uint32(g+12))) = bY
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 15360
	*(*int32)(unsafe.Add(a, uint32(g+16))) = P - O
	*(*int32)(unsafe.Add(a, uint32(g+12))) = C
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ab - O
	*(*int32)(unsafe.Add(a, uint32(g+4))) = C
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = ac
	a0 = b + 208
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = a1
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dR&32767 | C<<15
	bB = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB
	aB = bB
	am = g
	aC = a0
	aD = a1
	aE = ac
	aF = P
	aG = aa
	aH = l
	aI = i
	aJ = k
	goto b
L:
	dT = *(*int32)(unsafe.Add(a, uint32(b+48)))
	dU = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	dW = *(*int32)(unsafe.Add(a, uint32(b+124)))
	dX = *(*int32)(unsafe.Add(a, uint32(b+144)))
	D = dX
	au = dW
	R = dT
	E = dV
	S = dU
	goto M
N:
	a2 = 0
	dZ = m.G1
	if dZ == 2 {
		goto aJ
	}
	av = au
	a4 = a2
	bH = a2
aK:
	d7 = m.G1
	if d7 == 2 {
		goto aL
	}
	bI = a2
aM:
	ee = m.G1
	if ee == 0 {
		goto aN
	}
	T = bH
aO:
	eg = m.G1
	bJ = 0
	if base.B2i32(eg == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aP
	}
	a5 = a4
aQ:
	ej = m.G1
	if ej == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	et = m.G1
	if et == 1 {
		o = D
		p = au
		q = ad
		r = ae
		s = R
		t = E
		u = S
		v = l
		w = i
		x = k
		y = 4
		goto a
	}
	af = bK
	goto O
aJ:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	av = d4
	a4 = d6
	bH = d5
	goto aK
aS:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = av
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a4
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bK = 0
	goto h
aL:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bI = ed
	goto aM
aN:
	m.StepsLeft = c - 1
	ef = Fn12576(m, av)
	a = m.M
	c = m.StepsLeft
	T = ef + 1
	goto aO
aP:
	m.StepsLeft = c - 1
	eh = Fn5695(m, T)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aS
	}
	a5 = eh
	goto aQ
aR:
	if T == 0 {
		goto i
	}
	if T == 0 {
		goto i
	}
	base.MemoryCopy(m, a5, av, T)
i:
	bK = a5
	goto h
P:
	ev = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aw = ev
	goto Q
R:
	m.StepsLeft = c - 1
	ex = Fn7281(m, aw, 61, 40, 4)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		o = D
		p = aw
		q = ad
		r = ae
		s = R
		t = E
		u = S
		v = af
		w = i
		x = k
		y = 5
		goto a
	}
	d = ex
	goto S
T:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bZ
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bZ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 15616
	*(*int32)(unsafe.Add(a, uint32(d+16))) = S - E
	*(*int32)(unsafe.Add(a, uint32(d+12))) = D
	*(*int32)(unsafe.Add(a, uint32(d+8))) = R - E
	*(*int32)(unsafe.Add(a, uint32(d+4))) = D
	*(*int32)(unsafe.Add(a, uint32(d+36))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+32))) = ad
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = af
	a7 = b + 208
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = a8
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eA&32767 | D<<15
	bL = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = bL
	aB = bL
	am = d
	aC = a7
	aD = a8
	aE = R
	aF = E
	aG = S
	aH = af
	aI = i
	aJ = k
	goto b
V:
	eC = *(*int32)(unsafe.Add(a, uint32(b+48)))
	eD = *(*int32)(unsafe.Add(a, uint32(b+144)))
	eE = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	eG = *(*int32)(unsafe.Add(a, uint32(b+124)))
	ax = eG
	F = eD
	U = eF
	ak = eC
	al = eE
	goto W
X:
	a9 = 0
	eI = m.G1
	if eI == 2 {
		goto aT
	}
	ay = ax
	bb = a9
	bQ = a9
aU:
	eQ = m.G1
	if eQ == 2 {
		goto aV
	}
	bR = a9
aW:
	eX = m.G1
	if eX == 0 {
		goto aX
	}
	V = bQ
aY:
	eZ = m.G1
	bS = 0
	if base.B2i32(eZ == bS)|base.B2i32(bR == bS) != 0 {
		goto aZ
	}
	bc = bb
a0:
	e2 = m.G1
	if e2 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fc = m.G1
	if fc == 1 {
		o = ag
		p = ax
		q = ah
		r = ai
		s = F
		t = aj
		u = U
		v = ak
		w = i
		x = al
		y = 6
		goto a
	}
	az = bT
	goto Y
aT:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 12
	eM = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ba)))
	eO = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ay = eN
	bb = eP
	bQ = eO
	goto aU
a2:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ay
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bb
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 12
	bT = 0
	goto j
aV:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bR = eW
	goto aW
aX:
	m.StepsLeft = c - 1
	eY = Fn12576(m, ay)
	a = m.M
	c = m.StepsLeft
	V = eY + 1
	goto aY
aZ:
	m.StepsLeft = c - 1
	e0 = Fn5695(m, V)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a2
	}
	bc = e0
	goto a0
a1:
	if V == 0 {
		goto k
	}
	if V == 0 {
		goto k
	}
	base.MemoryCopy(m, bc, ay, V)
k:
	bT = bc
	goto j
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aA = fe
	goto aa
ab:
	m.StepsLeft = c - 1
	fg = Fn7281(m, aA, 62, 44, 4)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		o = ag
		p = aA
		q = ah
		r = ai
		s = F
		t = aj
		u = U
		v = ak
		w = az
		x = al
		y = 7
		goto a
	}
	e = fg
	goto ac
ad:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b0
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 15872
	*(*int32)(unsafe.Add(a, uint32(e+16))) = al - U
	*(*int32)(unsafe.Add(a, uint32(e+12))) = F
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ak - U
	*(*int32)(unsafe.Add(a, uint32(e+4))) = F
	if aj != 0 {
		goto a3
	}
	bU = base.B2i32(ag == 315)
a4:
	*(*int32)(unsafe.Add(a, uint32(e+40))) = bU
	*(*int32)(unsafe.Add(a, uint32(e+36))) = ai
	*(*int32)(unsafe.Add(a, uint32(e+32))) = ah
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = az
	be = b + 208
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bf
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fj&32767 | F<<15
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + 1
	bV = be
	bW = bf
	goto ae
a3:
	bU = 2
	goto a4
af:
	fl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = am
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	bg = base.B2i32(fm&1 == 0)
	goto ag
ah:
	if bg != 0 {
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	bh = fo
	goto ai
aj:
	m.StepsLeft = c - 1
	fq = Fn7679(m, b, bh, 2, 9347)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		o = bh
		p = am
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		w = aI
		x = aJ
		y = 8
		goto a
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = 2
	m.StepsLeft = c
	return aM
}
func Fn8209(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, Q, R, S, T, U, V, W, H, X, Y, Z, aa, ab, ac, ad int32
	var c, ae, K, af, ag, f, ah, ai, aj, L, ak, g, al, am, an, ao int32
	var h, ap, aq, N, ar, as, i, at, au, av, aw, j, ax, ay, az, aA int32
	var k, aB, aC, aD, aE, l, aF, aG, aH, aI, n, aJ, aK, aL, aM, o int32
	var aN, aO, aP, aQ, p, aR, aS, aT, aU, q, aV, aW, aX, aY, r, aZ int32
	var a0, a1, a2, s, a3, a4, a5, a6, t, a7, a8, a9, ba, u, bb, bc int32
	var bd, be, v, bf, bg, bh, bi, w, bj, bk, O, bl, bm, x, bn, bo int32
	var bp, bq, y, br, bs, bt, bu, z, bv, bw, bx, by, A, bz, bA, bB int32
	var bC, B, bD, bE, bF, bG, C, bH, bI, bJ, bK, D, bL, bM, bN, bO int32
	var E, bP, bQ, bR, bS, F, bT, bU, bV, bW, G, bX, bY, bZ, b0, I int32
	var b1, b2, b3, d, e, b4, b5, b6, b7, b8, P, b9, ca, cb, cc, cd int32
	J = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	H = J
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	c = J
f:
	ae = m.G1
	K = 0
	if base.B2i32(ae == K)|base.B2i32(c == K) != 0 {
		goto g
	}
	f = H
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
j:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(c == 1) != 0 {
		goto k
	}
	g = f
l:
	al = m.G1
	if al == 0 {
		goto m
	}
n:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(c == 2) != 0 {
		goto o
	}
	h = g
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
r:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(c == 3) != 0 {
		goto s
	}
	i = h
t:
	at = m.G1
	if at == 0 {
		goto u
	}
v:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(c == 4) != 0 {
		goto w
	}
	j = i
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
z:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(c == 5) != 0 {
		goto A
	}
	k = j
B:
	aB = m.G1
	if aB == 0 {
		goto C
	}
D:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(c == 6) != 0 {
		goto E
	}
	l = k
F:
	aF = m.G1
	if aF == 0 {
		goto G
	}
H:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(c == 7) != 0 {
		goto I
	}
	n = l
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
L:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(c == 8) != 0 {
		goto M
	}
	o = n
N:
	aN = m.G1
	if aN == 0 {
		goto O
	}
P:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(c == 9) != 0 {
		goto Q
	}
	p = o
R:
	aR = m.G1
	if aR == 0 {
		goto S
	}
T:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(c == 10) != 0 {
		goto U
	}
	q = p
V:
	aV = m.G1
	if aV == 0 {
		goto W
	}
X:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(c == 11) != 0 {
		goto Y
	}
	r = q
Z:
	aZ = m.G1
	if aZ == 0 {
		goto aa
	}
ab:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(c == 12) != 0 {
		goto ac
	}
	s = r
ad:
	a3 = m.G1
	if a3 == 0 {
		goto ae
	}
af:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(c == 13) != 0 {
		goto ag
	}
	t = s
ah:
	a7 = m.G1
	if a7 == 0 {
		goto ai
	}
aj:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(c == 14) != 0 {
		goto ak
	}
	u = t
al:
	bb = m.G1
	if bb == 0 {
		goto am
	}
an:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(c == 15) != 0 {
		goto ao
	}
	v = u
ap:
	bf = m.G1
	if bf == 0 {
		goto aq
	}
ar:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(c == 16) != 0 {
		goto as
	}
	w = v
at:
	bj = m.G1
	if bj == 0 {
		goto au
	}
av:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(c == 17) != 0 {
		goto aw
	}
	x = w
ax:
	bn = m.G1
	if bn == 0 {
		goto ay
	}
az:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(c == 18) != 0 {
		goto aA
	}
	y = x
aB:
	br = m.G1
	if br == 0 {
		goto aC
	}
aD:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(c == 19) != 0 {
		goto aE
	}
	z = y
aF:
	bv = m.G1
	if bv == 0 {
		goto aG
	}
aH:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(c == 20) != 0 {
		goto aI
	}
	A = z
aJ:
	bz = m.G1
	if bz == 0 {
		goto aK
	}
aL:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(c == 21) != 0 {
		goto aM
	}
	B = A
aN:
	bD = m.G1
	if bD == 0 {
		goto aO
	}
aP:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(c == 22) != 0 {
		goto aQ
	}
	C = B
aR:
	bH = m.G1
	if bH == 0 {
		goto aS
	}
aT:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(c == 23) != 0 {
		goto aU
	}
	D = C
aV:
	bL = m.G1
	if bL == 0 {
		goto aW
	}
aX:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(c == 24) != 0 {
		goto aY
	}
	E = D
aZ:
	bP = m.G1
	if bP == 0 {
		goto a0
	}
a1:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(c == 25) != 0 {
		goto a2
	}
	F = E
a3:
	bT = m.G1
	if bT == 0 {
		goto a4
	}
a5:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(c == 26) != 0 {
		goto a6
	}
	G = F
a7:
	bX = m.G1
	if bX == 0 {
		goto a8
	}
a9:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(c == 27) != 0 {
		goto ba
	}
	I = G
bb:
	b1 = m.G1
	if b1 == 0 {
		goto bc
	}
bd:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(c == 28) != 0 {
		goto be
	}
b:
	m.StepsLeft = b
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	H = W
	goto d
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = e
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + P
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = d
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + P
	m.StepsLeft = b
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = ad
	goto f
g:
	m.StepsLeft = b - 1
	af = Fn9860(m, 16845754, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		d = H
		e = 0
		goto a
	}
	f = af
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[81])) = f
	goto j
k:
	m.StepsLeft = b - 1
	aj = Fn9860(m, 16786040, 3)
	a = m.M
	b = m.StepsLeft
	L = 1
	ak = m.G1
	if ak == L {
		d = f
		e = L
		goto a
	}
	g = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[82])) = g
	goto n
o:
	m.StepsLeft = b - 1
	an = Fn9860(m, 16820484, 3)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		d = g
		e = 2
		goto a
	}
	h = an
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[83])) = h
	goto r
s:
	N = 3
	m.StepsLeft = b - 1
	ar = Fn9860(m, 16895704, N)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		d = h
		e = N
		goto a
	}
	i = ar
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[84])) = i
	goto v
w:
	m.StepsLeft = b - 1
	av = Fn9860(m, 16895670, 3)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		d = i
		e = 4
		goto a
	}
	j = av
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[85])) = j
	goto z
A:
	m.StepsLeft = b - 1
	az = Fn9860(m, 16895990, 3)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		d = j
		e = 5
		goto a
	}
	k = az
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[86])) = k
	goto D
E:
	m.StepsLeft = b - 1
	aD = Fn9860(m, 16873173, 5)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		d = k
		e = 6
		goto a
	}
	l = aD
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[87])) = l
	goto H
I:
	m.StepsLeft = b - 1
	aH = Fn9860(m, 16894293, 5)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		d = l
		e = 7
		goto a
	}
	n = aH
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[88])) = n
	goto L
M:
	m.StepsLeft = b - 1
	aL = Fn9860(m, 16804904, 15)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		d = n
		e = 8
		goto a
	}
	o = aL
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[89])) = o
	goto P
Q:
	m.StepsLeft = b - 1
	aP = Fn9860(m, 16825768, 5)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		d = o
		e = 9
		goto a
	}
	p = aP
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[90])) = p
	goto T
U:
	m.StepsLeft = b - 1
	aT = Fn9860(m, 16853070, 5)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		d = p
		e = 10
		goto a
	}
	q = aT
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[91])) = q
	goto X
Y:
	m.StepsLeft = b - 1
	aX = Fn9860(m, 16804920, 12)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		d = q
		e = 11
		goto a
	}
	r = aX
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[92])) = r
	goto ab
ac:
	m.StepsLeft = b - 1
	a1 = Fn9860(m, 16893122, 10)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		d = r
		e = 12
		goto a
	}
	s = a1
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[93])) = s
	goto af
ag:
	m.StepsLeft = b - 1
	a5 = Fn9860(m, 16893110, 11)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		d = s
		e = 13
		goto a
	}
	t = a5
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[94])) = t
	goto aj
ak:
	m.StepsLeft = b - 1
	a9 = Fn9860(m, 16893139, 11)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		d = t
		e = 14
		goto a
	}
	u = a9
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[95])) = u
	goto an
ao:
	m.StepsLeft = b - 1
	bd = Fn9860(m, 16893167, 6)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		d = u
		e = 15
		goto a
	}
	v = bd
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[96])) = v
	goto ar
as:
	m.StepsLeft = b - 1
	bh = Fn9860(m, 16893104, 17)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		d = v
		e = 16
		goto a
	}
	w = bh
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[97])) = w
	goto av
aw:
	O = 17
	m.StepsLeft = b - 1
	bl = Fn9860(m, 16893133, O)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		d = w
		e = O
		goto a
	}
	x = bl
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[98])) = x
	goto az
aA:
	m.StepsLeft = b - 1
	bp = Fn9860(m, 16893161, 12)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		d = x
		e = 18
		goto a
	}
	y = bp
	goto aB
aC:
	*(*int32)(unsafe.Add(a, _consts[99])) = y
	goto aD
aE:
	m.StepsLeft = b - 1
	bt = Fn9860(m, 16931055, 33)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		d = y
		e = 19
		goto a
	}
	z = bt
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[100])) = z
	goto aH
aI:
	m.StepsLeft = b - 1
	bx = Fn9860(m, 16931089, 25)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		d = z
		e = 20
		goto a
	}
	A = bx
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, _consts[101])) = A
	goto aL
aM:
	m.StepsLeft = b - 1
	bB = Fn9860(m, 16931100, 14)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		d = A
		e = 21
		goto a
	}
	B = bB
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[102])) = B
	goto aP
aQ:
	m.StepsLeft = b - 1
	bF = Fn9860(m, 16938014, 15)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		d = B
		e = 22
		goto a
	}
	C = bF
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[103])) = C
	goto aT
aU:
	m.StepsLeft = b - 1
	bJ = Fn9860(m, 16938002, 27)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		d = C
		e = 23
		goto a
	}
	D = bJ
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[104])) = D
	goto aX
aY:
	m.StepsLeft = b - 1
	bN = Fn9860(m, 16936725, 36)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		d = D
		e = 24
		goto a
	}
	E = bN
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, _consts[105])) = E
	goto a1
a2:
	m.StepsLeft = b - 1
	bR = Fn9860(m, 16936799, 40)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		d = E
		e = 25
		goto a
	}
	F = bR
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[106])) = F
	goto a5
a6:
	m.StepsLeft = b - 1
	bV = Fn9860(m, 16936762, 36)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		d = F
		e = 26
		goto a
	}
	G = bV
	goto a7
a8:
	*(*int32)(unsafe.Add(a, _consts[107])) = G
	goto a9
ba:
	m.StepsLeft = b - 1
	bZ = Fn9860(m, 16777392, 5)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		d = G
		e = 27
		goto a
	}
	I = bZ
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	goto bd
be:
	m.StepsLeft = b - 1
	Fn8147(m)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		d = I
		e = 28
		goto a
	}
	goto b
	goto b
}
func Fn8944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b3, b4, b5, b6, b7, c, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, g, o, h, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, cn, co, cp, cq, cr, cs, ct, x, cu, cv, i int32
	var a5, a6, a7, cw, a8, a9, ap, cx, aq, G, H, I, cy, J, cz, cA int32
	var cB, cC, cD, cE, cF, ba, y, bb, K, L, N, cG, O, cH, cI, cJ int32
	var cK, cL, cM, cN, bc, ar, cO, cP, P, Q, bd, be, cQ, z, cR, cS int32
	var bf, cT, bg, cU, cV, bh, cW, bi, cX, cY, bj, cZ, as, c0, c1, bk int32
	var R, A, B, c2, c3, c4, bl, c5, bm, bn, bo, bp, at, S, bq, c6 int32
	var T, c7, br, c8, c9, au, da, db, bs, dc, dd, av, bt, bu, de, aw int32
	var p, C, q, f, r, s, U, t, D, E, F, V, df, W, dg, dh int32
	var X, di, bv, ax, dj, dk, ay, dl, az, Y, dm, Z, dn, do, bw, dp int32
	var j, dq, bx, by, aa, k, dr, aA, aB, bz, ds, bA, bB, bC, bD, bE int32
	var ab, u, v, bF, bG, bH, dt, du, bI, dv, l, ac, w, dw, ad, dx int32
	var bJ, dy, dz, ae, dA, bK, bL, bM, dB, aC, bN, bO, bP, aD, aE, aF int32
	var aG, aH, dC, aI, aJ, aK, aL, aM, aN, dD, bQ, dE, bR, bS, bT, bU int32
	var af, bV, bW, bX, bY, dF, aO, dG, bZ, dH, dI, b0, aP, dJ, dK, dL int32
	var n, dM, aQ, aR, b1, aS, dN, b2, ag, dO, ah, ai, aj, ak, al, am int32
	var an, ao, dP, dQ, dR, dS, dT, dU, d, dV, dW, dX int32
	e = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	g = l0
	o = l1
	h = l2
	aT = e
	aU = e
	aV = e
	aW = e
	aX = e
	aY = e
	aZ = e
	a0 = e
	a1 = e
	a2 = e
	a3 = e
	a4 = e
h:
	cn = m.G1
	if cn == 2 {
		goto i
	}
	x = e
j:
	cu = m.G1
	if cu == 0 {
		goto k
	}
	aw = o
	p = aT
	C = aU
	q = aV
	f = aW
	r = aX
	s = aY
	U = aZ
	t = a0
	D = a1
	E = a2
	F = a3
	V = a4
l:
	df = m.G1
	if df == 0 {
		goto m
	}
	W = aw
n:
	dg = m.G1
	if dg == 0 {
		goto o
	}
	X = W
p:
	di = m.G1
	bv = 0
	if base.B2i32(di == bv)|base.B2i32(x == bv) != 0 {
		goto q
	}
	ay = p
r:
	dl = m.G1
	if dl == 0 {
		n = ay
		goto b
	}
	az = X
	Y = ay
d:
	dm = m.G1
	if dm != 0 {
		goto s
	}
	Z = f + 92
t:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(x == 1) != 0 {
		goto u
	}
	j = Y
v:
	dq = m.G1
	if dq == 0 {
		goto w
	}
	aa = Z
	k = U
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	bB = aa
	bC = j
	bD = C
	bE = r
z:
	ab = bB
	u = bC
	v = bD
	bF = q
	bG = bE
	bH = s
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = m.G1
	if dt == 0 {
		goto B
	}
	l = bF
	ac = bG
	w = bH
C:
	dw = m.G1
	if dw == 0 {
		goto D
	}
	ad = ac
E:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(x == 2) != 0 {
		goto F
	}
	ae = u
G:
	dA = m.G1
	if ae != 0 {
		goto H
	}
	bK = 1
I:
	if bK == 0 {
		aP = ae
		goto e
	}
	bL = ae
	bM = ad
J:
	dB = m.G1
	if dB == 0 {
		goto K
	}
	aE = ab
	aF = bL
	aG = v
	aH = bM
L:
	dC = m.G1
	if dC == 0 {
		bU = aE
		af = aF
		bV = aG
		bW = l
		bX = aH
		bY = w
		goto M
	}
	aI = aE
	aJ = aF
	aK = aG
	aL = l
	aM = aH
	aN = w
f:
	dD = m.G1
	if dD == 0 {
		goto N
	}
	bS = aI
	bT = aJ
O:
	bU = bS
	af = bT
	bV = aK
	bW = aL
	bX = aM
	bY = aN
M:
	dF = m.G1
	if dF != 0 {
		goto P
	}
	aO = f + 12
Q:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(x == 3) != 0 {
		goto R
	}
	b0 = af
S:
	aP = b0
e:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
U:
	n = aP
b:
	dM = m.G1
	if dM == 0 {
		goto V
	}
	b2 = n
W:
	ag = b2
c:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 60
	b7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = b8
	o = cm
	h = b9
	aT = ca
	aU = cb
	aV = cc
	aW = cd
	aX = ce
	aY = cf
	aZ = cg
	a0 = ch
	a1 = ci
	a2 = cj
	a3 = ck
	a4 = cl
	goto h
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ao
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = V
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 60
	m.StepsLeft = b
	return 0
i:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	x = ct
	goto j
k:
	cv = m.G0
	i = cv - 96
	m.G0 = i
	a5 = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(h+a5)))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = 0
	a7 = 4
	cw = *(*int32)(unsafe.Add(a, uint32(o+a7)))
	a8 = 1
	a9 = cw & a8
	ap = g + a5
	cx = *(*int32)(unsafe.Add(a, uint32(g+a7)))
	aq = cx & a8
	if aq != 0 {
		goto Y
	}
	y = ap
Z:
	bb = 40
	if a9 != 0 {
		goto aa
	}
	ar = o + 8
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(o+bb)))
	cP = *(*int32)(unsafe.Add(a, uint32(g+bb)))
	P = -32
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + y
	bd = 32
	be = Q + bd
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	z = P + ar
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(z+bd))))
	cS = cQ & cR
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cS)
	bf = 33
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(z+bf))))
	bg = Q + bf
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cV = cT & cU
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(cV)
	bh = 34
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(z+bh))))
	bi = Q + bh
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cY = cW & cX
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(cY)
	bj = 35
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(z+bj))))
	as = Q + bj
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	c1 = cZ & c0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(c1)
	bk = P + 4
	if bk != 0 {
		P = bk
		goto ac
	}
	if ap != y {
		goto ad
	}
	bn = as
	bo = z
	bp = ap
ae:
	if aq != 0 {
		goto af
	}
	bt = bn
	bu = bo
ag:
	de = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	aw = base.B2i32(de == 1)
	p = 0
	C = bt
	q = bu
	f = i
	r = bp
	s = y
	U = ar
	t = cP
	D = a6
	E = aq
	F = a9
	V = cO
	goto l
Y:
	G = -32
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = i + 48 + G
	I = g + G
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(I+40))))
	J = -1
	cz = cy ^ J
	*(*uint8)(unsafe.Add(a, uint32(H+32))) = uint8(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(I+41))))
	cB = cA ^ J
	*(*uint8)(unsafe.Add(a, uint32(H+33))) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(I+42))))
	cD = cC ^ J
	*(*uint8)(unsafe.Add(a, uint32(H+34))) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(I+43))))
	cF = cE ^ J
	*(*uint8)(unsafe.Add(a, uint32(H+35))) = uint8(cF)
	ba = G + 4
	if ba != 0 {
		G = ba
		goto ah
	}
	y = i + 48
	goto Z
aa:
	K = -32
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = i + 16 + K
	N = o + K
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(N+40))))
	O = -1
	cH = cG ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+32))) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(N+41))))
	cJ = cI ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+33))) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(N+42))))
	cL = cK ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+34))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(N+43))))
	cN = cM ^ O
	*(*uint8)(unsafe.Add(a, uint32(L+35))) = uint8(cN)
	bc = K + 4
	if bc != 0 {
		K = bc
		goto ai
	}
	ar = i + 16
	goto ab
ad:
	R = -32
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = g + R
	B = R + y
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(B+32))))
	*(*uint8)(unsafe.Add(a, uint32(A+40))) = uint8(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(B+33))))
	*(*uint8)(unsafe.Add(a, uint32(A+41))) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(B+34))))
	*(*uint8)(unsafe.Add(a, uint32(A+42))) = uint8(c4)
	bl = A + 43
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+35))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c5)
	bm = R + 4
	if bm != 0 {
		R = bm
		goto aj
	}
	bn = A
	bo = B
	bp = bl
	goto ae
af:
	at = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = g + at
	bq = S + 8
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	T = -1
	c7 = c6 ^ T
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(c7)
	br = S + 9
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	c9 = c8 ^ T
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(c9)
	au = S + 10
	da = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	db = da ^ T
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(db)
	bs = S + 11
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dd = dc ^ T
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(dd)
	av = at + 4
	if av != 32 {
		at = av
		goto ak
	}
	bt = av
	bu = au
	goto ag
m:
	if aw != 0 {
		ag = p
		goto c
	}
	W = base.B2i32(E == 0)
	goto n
o:
	if W != 0 {
		az = W
		Y = p
		goto d
	}
	dh = base.B2i32(F == 0)
	if F == 0 {
		az = dh
		Y = p
		goto d
	}
	X = f + 92
	goto p
q:
	ax = 0
	m.StepsLeft = b - 1
	dj = Fn8952(m, D, t, ax, V, ax, X, h)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		ah = X
		ai = p
		aj = C
		ak = q
		al = r
		am = s
		an = U
		ao = ax
		goto a
	}
	ay = dj
	goto r
s:
	Z = az
	goto t
u:
	m.StepsLeft = b - 1
	do = Fn8953(m, t, E, V, F, Z, h)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dp = m.G1
	if dp == bw {
		ah = Z
		ai = Y
		aj = C
		ak = q
		al = r
		am = s
		an = U
		ao = bw
		goto a
	}
	j = do
	goto v
w:
	if E == 0 {
		n = j
		goto b
	}
	if j != 0 {
		n = j
		goto b
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+92))
	aa = base.B2i32(by == bx)
	k = by
	goto x
y:
	if aa != 0 {
		aI = aa
		aJ = j
		aK = C
		aL = q
		aM = r
		aN = s
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB <= 0 {
		aI = aB
		aJ = j
		aK = aA
		aL = q
		aM = r
		aN = s
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ds = base.B2i32(1 < bz)
	if 1 < bz {
		goto al
	}
	bA = 128
am:
	bB = aB
	bC = bA
	bD = aA + 8
	bE = ds
	goto z
al:
	bA = 0
	goto am
B:
	du = *(*int32)(unsafe.Add(a, uint32(v-4)))
	bI = du - 1
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	l = dv
	ac = base.B2i32(uint32(bI) < uint32(u))
	w = bI
	goto C
D:
	if ac != 0 {
		bL = u
		bM = ac
		goto J
	}
	ad = f + 12
	goto E
F:
	bJ = 1
	m.StepsLeft = b - 1
	dy = Fn8937(m, ad, h, u, w, bJ)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bJ {
		ah = ab
		ai = u
		aj = v
		ak = l
		al = ad
		am = w
		an = k
		ao = 2
		goto a
	}
	ae = dy
	goto G
H:
	bK = dA
	goto I
K:
	aC = base.B2i32(l != -1)
	if aC == 0 {
		goto an
	}
	bN = v + 8
	bO = 1
	bP = l + bO
	aD = ab - bO
	if aD != 0 {
		ab = aD
		u = bP
		v = bN
		bF = l
		bG = aC
		bH = w
		goto A
	}
	aE = aD
	aF = bP
	aG = bN
	aH = aC
	goto L
an:
	aP = 0
	goto e
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(D+12)))
	dE = base.B2i32(1 < bQ)
	if 1 < bQ {
		goto ao
	}
	bR = 128
ap:
	bS = dE
	bT = bR
	goto O
ao:
	bR = 0
	goto ap
P:
	aO = bU
	goto Q
R:
	bZ = 1
	m.StepsLeft = b - 1
	dH = Fn8937(m, aO, h, af, -1, bZ)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bZ {
		ah = aO
		ai = af
		aj = bV
		ak = bW
		al = bX
		am = bY
		an = k
		ao = 3
		goto a
	}
	b0 = dH
	goto S
T:
	if k != 0 {
		goto aq
	}
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = dL
	goto U
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn12593(m, dK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12593(m, k)
	a = m.M
	b = m.StepsLeft
	goto ar
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if n != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g+40))) = aQ
	aR = 0
	if t == aR {
		ag = aR
		goto c
	}
	b1 = aR
	aS = t
at:
	dN = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b - 1
	Fn12593(m, dN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12593(m, aS)
	a = m.M
	b = m.StepsLeft
	b2 = b1
	goto W
as:
	if aQ != 0 {
		b1 = n
		aS = aQ
		goto at
	}
	ag = n
	goto c
X:
	m.G0 = f + 96
	m.StepsLeft = b
	return ag
}
func Fn9391(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, ch, ci, cj, ck, cl, j, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, b, c, bi, aJ, O, aK, ap, i, h, g, cw, cx, cy, cz, cA int32
	var cB, cC, n, cD, aq, cE, bj, bk, ar, ad, ae, cF, bl, cG, bm, aL int32
	var cH, cI, cJ, cK, cL, cM, cN, o, cO, cP, cQ, cR, cS, cT, cU, as int32
	var cV, bn, aM, bo, cW, cX, bp, cY, cZ, bq, c0, c1, c2, aN, c3, c4 int32
	var c5, c6, c7, br, c8, c9, da, db, dc, dd, de, af, df, aO, bs, bt int32
	var bu, bv, bw, bx, P, aP, aQ, K, dg, dh, e, aR, ag, di, by, bz int32
	var at, au, dj, bA, dk, dl, bB, dm, bC, av, dn, bD, bE, do, dp, aS int32
	var bF, dq, bG, bH, aT, f, dr, ds, aU, bI, bJ, aw, L, x, dt, ax int32
	var bK, du, ah, bL, dv, dw, bM, ay, dx, ai, az, dy, dz, dA, aA, aj int32
	var dB, aV, aB, bN, dC, aW, bO, dD, dE, bP, bQ, bR, aX, aY, bS, dF int32
	var ak, aZ, dG, aC, Q, al, R, dH, am, dI, dJ, dK, S, dL, bT, y int32
	var aD, dM, bU, bV, bW, dN, bX, a0, T, U, N, V, dO, dP, bY, bZ int32
	var aE, b0, b1, dQ, dR, dS, b2, aF, dT, b3, b4, dU, dV, a1, dW, b5 int32
	var a2, dX, an, dY, dZ, d0, aG, d1, a3, aH, a4, a5, a6, a7, d2, W int32
	var X, Y, Z, aa, ab, ac, d3, d4, ao, d5, b6, p, q, r, s, t int32
	var u, v, w, d6, a8, a9, ba, bb, bc, bd, be, bf, bg, d7, d8, aI int32
	var d9, ea, eb, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ec, ed, bh int32
	var ee, ef, eg, z, A, B, C, D, E, F, G, H, I, J, eh, ei int32
	var ej, ek, el, em, k, en, eo, ep int32
	l = 0
	ch = m.G1
	if ch == 2 {
		goto o
	}
	b = l0
	c = l1
	bi = l
	aJ = l
	O = l
	aK = l
	ap = l
	i = l
	h = l
	g = l
p:
	cw = m.G1
	if cw == 2 {
		goto q
	}
	n = l
r:
	cD = m.G1
	if cD != 0 {
		goto s
	}
	aq = base.B2i32(c < 0)
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	ar = aq
	ad = aJ
	ae = aK
v:
	cF = m.G1
	if ad != 0 {
		goto w
	}
	bl = 1
x:
	if bl == 0 {
		P = ar
		aP = ad
		aQ = O
		K = ae
		goto h
	}
	cG = m.G1
	bm = 0
	if base.B2i32(cG == bm)|base.B2i32(n == bm) != 0 {
		goto y
	}
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	bu = ar
	bv = ad
	bw = O
	bx = ae
B:
	P = bu
	aP = bv
	aQ = bw
	K = bx
h:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	e = aP
	aR = aQ
	ag = ap
D:
	di = m.G1
	if di == 0 {
		goto E
	}
	at = P
	au = aR
F:
	dj = m.G1
	if at != 0 {
		goto G
	}
	bA = 1
H:
	if bA != 0 {
		goto I
	}
	av = au
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	bG = at
	bH = av
L:
	aT = bG
	f = bH
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	L = aT
	x = ag
O:
	dt = m.G1
	if dt == 0 {
		goto P
	}
	ai = L
	az = K
Q:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(n == 2) != 0 {
		goto R
	}
S:
	dA = m.G1
	if dA == 0 {
		W = ai
		X = e
		Y = az
		Z = x
		aa = i
		ab = h
		ac = g
		goto e
	}
	aA = ai
	aj = az
T:
	dB = m.G1
	if dB == 0 {
		goto U
	}
	aC = aA
	Q = aj
	al = x
	R = i
V:
	dH = m.G1
	if dH == 0 {
		goto W
	}
	am = aC
X:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(n == 3) != 0 {
		goto Y
	}
Z:
	dK = m.G1
	if dK == 0 {
		W = am
		X = e
		Y = Q
		Z = al
		aa = R
		ab = h
		ac = g
		goto e
	}
	S = am
aa:
	dL = m.G1
	if dL == 0 {
		goto ab
	}
	y = Q
	aD = al
ac:
	dM = m.G1
	if dM == 0 {
		goto ad
	}
	a0 = e
	T = aD
	U = R
	N = h
	V = g
ae:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto af
	}
	if V != 0 {
		a2 = a0
		goto ag
	}
	bY = 127
	bZ = int32(uint32(N)>>22) & bY
	aE = bZ
	b0 = base.B2i32(bZ != bY)
ah:
	if b0 != 0 {
		goto ai
	}
	b1 = 1
aj:
	if b1 != 0 {
		goto ak
	}
	aF = aE
al:
	dT = m.G1
	if dT == 0 {
		goto am
	}
	b5 = aF
an:
	a2 = b5
ag:
	dX = m.G1
	if dX != 0 {
		goto ao
	}
	an = a2 + y
ap:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(n == 5) != 0 {
		goto aq
	}
	aG = S
ar:
	d1 = m.G1
	if d1 == 0 {
		goto as
	}
	a3 = aG
	aH = an
	a4 = T
	a5 = U
	a6 = N
	a7 = V
at:
	d2 = m.G1
	if base.B2i32(d2 == 0)&base.B2i32(c == aH) != 0 {
		p = c
		q = a3
		r = aH
		s = y
		t = a4
		u = a5
		v = a6
		w = a7
		goto a
	}
	W = a3
	X = aH
	Y = y
	Z = a4
	aa = a5
	ab = a6
	ac = a7
e:
	d3 = m.G1
	if d3 == 0 {
		goto au
	}
	b6 = c
av:
	p = b6
	q = W
	r = X
	s = Y
	t = Z
	u = aa
	v = ab
	w = ac
a:
	d6 = m.G1
	if d6 == 0 {
		goto aw
	}
	a8 = p
	a9 = q
	ba = r
	bb = f
	bc = s
	bd = t
	be = u
	bf = v
	bg = w
ax:
	d7 = m.G1
	if d7 == 0 {
		goto ay
	}
	aI = b
az:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 6) != 0 {
		goto aA
	}
aB:
	eb = m.G1
	if eb == 0 {
		goto aC
	}
	b7 = aI
	b8 = a8
	b9 = a9
	ca = ba
	cb = bb
	cc = bc
	cd = bd
	ce = be
	cf = bf
	cg = bg
aD:
	ec = m.G1
	if ec == 0 {
		goto aE
	}
	bh = b7
aF:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(n == 7) != 0 {
		goto aG
	}
aH:
	eg = m.G1
	if eg == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 40
	cl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = cm
	c = cv
	bi = cn
	aJ = co
	O = cp
	aK = cq
	ap = cr
	i = cs
	h = ct
	g = cu
	goto p
b:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = J
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = I
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 40
	m.StepsLeft = d
	return 0
q:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	n = cC
	goto r
s:
	aq = bi
	goto t
u:
	if aq != 0 {
		a8 = c
		a9 = aq
		ba = aJ
		bb = O
		bc = aK
		bd = ap
		be = i
		bf = h
		bg = g
		goto ax
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = bk
	ad = base.B2i32(bk&1074288640 == bj)
	ae = bj
	goto v
w:
	bl = cF
	goto x
y:
	aL = 0
	cH = m.G1
	if cH == 2 {
		goto aJ
	}
	o = b
aK:
	cO = m.G1
	if cO == 2 {
		goto aL
	}
	as = aL
aM:
	cV = m.G1
	if cV == 0 {
		goto aN
	}
	aM = aL
	bo = aL
aO:
	cW = m.G1
	if cW == 0 {
		goto aP
	}
aQ:
	cX = m.G1
	bp = 0
	if base.B2i32(cX == bp)|base.B2i32(as == bp) != 0 {
		goto aR
	}
c:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(as == 1) != 0 {
		goto aS
	}
aT:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(as == 2) != 0 {
		goto aU
	}
f:
	dd = m.G1
	if dd == 1 {
		z = b
		A = c
		B = ar
		C = ad
		D = O
		E = ae
		F = ap
		G = i
		H = h
		I = g
		J = 0
		goto b
	}
	goto z
aJ:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	o = cN
	goto aK
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aN
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + br
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = o
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + br
	goto f
aL:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	as = cU
	goto aM
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn&542720 == 0 {
		goto f
	}
	aM = bn
	bo = base.B2i32(o == 0)
	goto aO
aP:
	if bo != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	if aM&16415 != 16389 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM & -16411
	goto aQ
aR:
	m.StepsLeft = d - 1
	Fn5102(m, o)
	a = m.M
	d = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		aN = 0
		goto g
	}
	goto c
aS:
	m.StepsLeft = d - 1
	Fn9471(m, o)
	a = m.M
	d = m.StepsLeft
	bq = 1
	c0 = m.G1
	if c0 == bq {
		aN = bq
		goto g
	}
	goto aT
aU:
	m.StepsLeft = d - 1
	Fn9472(m, o)
	a = m.M
	d = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aN = 2
		goto g
	}
	goto f
A:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	df = base.B2i32(af&8192 == 0)
	if af&8192 == 0 {
		P = af
		aP = df
		aQ = O
		K = ae
		goto h
	}
	aO = 0
	bs = base.B2i32(b != aO) & base.B2i32(af&1073745920 != aO)
	bt = base.B2i32(b&3 == aO)
	bu = af
	bv = bs
	bw = bt
	bx = bs & bt
	goto B
C:
	dh = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e = dh
	aR = 1
	ag = base.B2i32(uint32(P&532676608) < 12582912)
	goto D
E:
	if ag != 0 {
		aT = P
		f = aR
		goto M
	}
	by = 127
	bz = int32(uint32(P)>>22) & by
	at = base.B2i32(bz != by)
	au = bz
	goto F
G:
	bA = dj
	goto H
I:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(n == 1) != 0 {
		goto aV
	}
	bC = au
aW:
	av = bC
	goto J
aV:
	m.StepsLeft = d - 1
	dl = Fn4484(m, b)
	a = m.M
	d = m.StepsLeft
	bB = 1
	dm = m.G1
	if dm == bB {
		z = b
		A = c
		B = at
		C = e
		D = au
		E = K
		F = ag
		G = i
		H = h
		I = g
		J = bB
		goto b
	}
	bC = dl
	goto aW
K:
	bD = 0
	if av < bD {
		aS = bD
		goto i
	}
	bE = av & 16777215
	do = *(*int32)(unsafe.Add(a, _consts[73]))
	if do <= bE {
		aS = 0
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bE<<4)+uint32(_consts[74])))
	aS = dp
i:
	bF = aS + 12
	dq = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = bF
	bH = dq
	goto L
N:
	if f^2147483647 < c {
		b7 = b
		b8 = c
		b9 = aT
		ca = e
		cb = f
		cc = K
		cd = ag
		ce = i
		cf = h
		cg = g
		goto aD
	}
	if c < e {
		goto aX
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 1 {
		aw = aU
		goto j
	}
	if c <= e {
		aw = aU
		goto j
	}
	bI = aU
aY:
	bJ = bI & -3145729
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	aw = bJ
j:
	L = aw
	x = aw & 8192
	goto O
aX:
	ds = *(*int32)(unsafe.Add(a, uint32(b)))
	bI = ds
	goto aY
P:
	if x != 0 {
		aA = L
		aj = K
		goto T
	}
	if c == e {
		p = c
		q = L
		r = e
		s = K
		t = x
		u = i
		v = h
		w = g
		goto a
	}
	ax = c + f
	if b == 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	if L&31 != 26 {
		goto d
	}
	if L&118810 == 53274 {
		goto d
	}
	if L&131072 != 0 {
		goto aZ
	}
	bK = 1610612736
a0:
	ah = bK
a1:
	bL = 66584576
	if ah&bL != bL {
		goto a2
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv+16))))
	bM = dw
a3:
	if ax <= bM-16 {
		goto a4
	}
	ai = c - e
	az = ax
	goto Q
d:
	du = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ah = du
	goto a1
aZ:
	bK = 1879048193
	goto a0
a2:
	bM = int32(uint32(ah)>>17)&508 + 12
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	ay = b + c + 16
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(dx)
	if f < 2 {
		p = ay
		q = ah
		r = e
		s = ax
		t = x
		u = i
		v = h
		w = g
		goto a
	}
	if f == 0 {
		p = ay
		q = ah
		r = e
		s = ax
		t = x
		u = i
		v = h
		w = g
		goto a
	}
	base.MemoryFill(m, ay, int32(0), f)
	m.StepsLeft = d
	return b
R:
	m.StepsLeft = d - 1
	Fn9378(m, b, e, ai, f)
	a = m.M
	d = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		z = b
		A = c
		B = ai
		C = e
		D = f
		E = az
		F = x
		G = i
		H = h
		I = g
		J = 2
		goto b
	}
	goto S
U:
	aV = 0
	aB = base.B2i32(b&3 == aV) & base.B2i32(b != aV)
	if aB == aV {
		goto k
	}
	if aA&31 != 26 {
		goto k
	}
	if aA&131072 != 0 {
		goto a5
	}
	bN = 1610612736
a6:
	aW = bN
a7:
	bO = 66584576
	if aW&bO != bO {
		goto a8
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(dD+16))))
	bP = dE
a9:
	bQ = c + f
	bR = base.B2i32(bP-16 < bQ)
	if bR == 0 {
		goto ba
	}
	aC = bQ
	Q = base.B2i32(aj == 0)
	al = aB
	R = bR
	goto V
k:
	dC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aW = dC
	goto a7
a5:
	bN = 1879048193
	goto a6
a8:
	bP = int32(uint32(aW)>>17)&508 + 12
	goto a9
ba:
	aX = b + 16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	bS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aB != 0 {
		goto bb
	}
bc:
	if e < c {
		goto bd
	}
	ak = c
be:
	if ak <= 0 {
		goto l
	}
	if ak == 0 {
		goto l
	}
	base.MemoryCopy(m, aX, aY, ak)
l:
	aZ = c + aX
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(dG)
	if f < 2 {
		goto m
	}
	if f == 0 {
		goto m
	}
	base.MemoryFill(m, aZ, int32(0), f)
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	if aj != 0 {
		p = c
		q = aZ
		r = ak
		s = aj
		t = aB
		u = aY
		v = bS
		w = g
		goto a
	}
	m.StepsLeft = d - 1
	Fn5720(m, aY, f+bS)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d
	return b
bb:
	dF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dF & -1073754113
	goto bc
bd:
	ak = e
	goto be
W:
	if Q != 0 {
		S = aC
		goto aa
	}
	if c == e {
		p = c
		q = aC
		r = e
		s = Q
		t = al
		u = R
		v = h
		w = g
		goto a
	}
	am = c - e
	goto X
Y:
	m.StepsLeft = d - 1
	Fn9378(m, b, e, am, f)
	a = m.M
	d = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		z = b
		A = c
		B = am
		C = e
		D = f
		E = Q
		F = al
		G = R
		H = h
		I = g
		J = 3
		goto b
	}
	goto Z
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	y = bT
	aD = base.B2i32(bT < c)
	goto ac
ad:
	if aD == 0 {
		goto bf
	}
bg:
	bW = b + 16
	dN = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = 1
	T = bW
	U = dN
	N = bX
	V = base.B2i32(uint32(bX&532676608) < 12582912)
	goto ae
bf:
	bU = 1024
	if uint32(bU) <= uint32(c) {
		goto bh
	}
	bV = c
bi:
	if y-c <= bV {
		a3 = S
		aH = e
		a4 = aD
		a5 = R
		a6 = h
		a7 = g
		goto at
	}
	goto bg
bh:
	bV = bU
	goto bi
af:
	aE = a0
	b0 = N
	goto ah
ai:
	b1 = dO
	goto aj
ak:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(n == 4) != 0 {
		goto bj
	}
	b2 = aE
bk:
	aF = b2
	goto al
bj:
	m.StepsLeft = d - 1
	dR = Fn4484(m, b)
	a = m.M
	d = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		z = b
		A = c
		B = S
		C = aE
		D = f
		E = y
		F = T
		G = U
		H = N
		I = V
		J = 4
		goto b
	}
	b2 = dR
	goto bk
am:
	b3 = 0
	if aF < b3 {
		a1 = b3
		goto n
	}
	b4 = aF & 16777215
	dU = *(*int32)(unsafe.Add(a, _consts[73]))
	if dU <= b4 {
		a1 = 0
		goto n
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b4<<4)+uint32(_consts[74])))
	a1 = dV
n:
	dW = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	b5 = dW
	goto an
ao:
	an = a2
	goto ap
aq:
	m.StepsLeft = d - 1
	dZ = Fn5715(m, U, S, an)
	a = m.M
	d = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		z = b
		A = c
		B = S
		C = an
		D = f
		E = y
		F = T
		G = U
		H = N
		I = V
		J = 5
		goto b
	}
	aG = dZ
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(T))) = aG
	W = aG
	X = an
	Y = y
	Z = T
	aa = U
	ab = N
	ac = V
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	d4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ao = d4 + c
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(d5)
	if f < 2 {
		p = ao
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		goto a
	}
	if f == 0 {
		p = ao
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		goto a
	}
	base.MemoryFill(m, ao, int32(0), f)
	b6 = ao
	goto av
aw:
	m.StepsLeft = d
	return b
ay:
	d8 = *(*int32)(unsafe.Add(a, _consts[44]))
	aI = d8
	goto az
aA:
	m.StepsLeft = d - 1
	Fn4959(m, aI, 16967278, 0)
	a = m.M
	d = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		z = aI
		A = a8
		B = a9
		C = ba
		D = bb
		E = bc
		F = bd
		G = be
		H = bf
		I = bg
		J = 6
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ed = *(*int32)(unsafe.Add(a, _consts[44]))
	bh = ed
	goto aF
aG:
	m.StepsLeft = d - 1
	Fn4959(m, bh, 16863316, 0)
	a = m.M
	d = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		z = bh
		A = b8
		B = b9
		C = ca
		D = cb
		E = cc
		F = cd
		G = ce
		H = cf
		I = cg
		J = 7
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, eg, eh, ei, ej, ek, u, el, em, en, eo, ep, eq, er, es, c int32
	var Z, b6, s, r, g, b7, e, et, eu, ev, ew, ex, ey, ez, f, eA int32
	var eB, b8, J, K, eC, eD, aa, eE, b9, eF, eG, bg, eH, ca, cb, eI int32
	var eJ, cc, ak, al, eK, bh, eL, eM, eN, eO, eP, L, eQ, eR, eS, eT int32
	var eU, eV, bi, am, an, ao, cd, ce, eW, eX, eY, eZ, e0, e1, e2, bj int32
	var e3, e4, bk, cf, e5, e6, e7, ap, aq, bl, e8, cg, ch, e9, fa, v int32
	var fb, fc, ci, ar, as, bm, fd, cj, ck, cl, fe, cm, cn, co, cp, ff int32
	var cq, fg, fh, cr, cs, ct, cu, fi, fj, fk, fl, fm, fn, N, fo, fp int32
	var fq, cv, cw, fr, C, fs, cx, cy, at, ft, fu, fv, fw, fx, fy, cz int32
	var fz, fA, bn, au, fB, fC, fD, fE, fF, fG, fH, bo, fI, cA, fJ, fK int32
	var bp, fL, fM, cB, fN, cC, cD, fO, fP, fQ, fR, fS, fT, cE, fU, fV int32
	var fW, fX, fY, O, cF, fZ, ab, f0, f1, f2, f3, cG, d, f4, cH, av int32
	var aw, f5, cI, cJ, f6, f7, cK, cL, cM, cN, cO, f8, ax, P, Q, f9 int32
	var cP, ay, ga, bq, gb, gc, gd, ge, gf, R, gg, gh, gi, gj, gk, gl int32
	var br, az, aA, aB, cQ, cR, gm, gn, gp, gq, gr, gs, gt, bs, gu, gv int32
	var bt, cS, gw, gx, gy, aC, aD, bu, gz, cT, cU, gA, gB, w, gC, gD int32
	var cV, aE, aF, bv, gE, cW, cX, cY, gF, cZ, c0, c1, c2, gG, c3, gH int32
	var gI, c4, c5, c6, c7, gJ, gK, gL, gM, gN, gO, S, gP, gQ, gR, c8 int32
	var gS, D, gT, bw, c9, ac, gU, gV, aG, da, db, gW, dc, aH, gX, bx int32
	var gY, gZ, g0, g1, g2, T, g3, g4, g5, g6, g7, g8, by, aI, aJ, aK int32
	var dd, de, g9, ha, hb, hc, hd, he, hf, bz, hg, hh, bA, df, hi, hj int32
	var hk, aL, aM, bB, hl, dg, dh, hm, hn, x, ho, hp, di, aN, aO, bC int32
	var hq, dj, dk, dl, hr, dm, dn, do, dp, hs, dq, ht, hu, dr, ds, dt int32
	var du, hv, hw, hx, hy, hz, hA, U, hB, hC, hD, dv, hE, V, hF, aP int32
	var hG, ad, ae, hH, hI, hJ, hK, hL, aQ, hM, hN, hO, hP, E, dw, dx int32
	var aR, hQ, hR, hS, hT, hU, hV, hW, aS, hX, hY, dy, hZ, bD, t, dz int32
	var h0, dA, bE, aT, h1, bF, h2, dB, h3, h4, aU, h5, bG, h6, h7, bH int32
	var h8, dC, dD, h9, ia, ib, bI, bJ, bK, ic, id, ie, ig, ih, ii, aV int32
	var ij, ik, il, dE, im, bL, in, F, bM, af, ag, io, dF, aW, ip, iq int32
	var ir, is, it, iu, dG, iv, iw, bN, aX, ix, iy, iz, iA, iB, iC, iD int32
	var bO, iE, dH, iF, iG, bP, iH, iI, dI, iJ, dJ, dK, iK, iL, iM, iN int32
	var iO, iP, dL, iQ, iR, iS, iT, iU, aY, G, aZ, ah, iV, iW, dM, a0 int32
	var H, a1, iX, iY, dN, dO, a2, dP, dQ, iZ, i0, i1, dR, a3, i2, dS int32
	var dT, i3, i4, bQ, i5, i6, dU, dV, bR, y, i7, i8, dW, dX, a4, ai int32
	var W, q, i9, dY, ja, jb, jc, dZ, a5, jd, d0, d1, je, jf, bS, a6 int32
	var jg, jh, ji, I, jj, d2, jk, jl, z, d3, X, jm, jn, d4, bT, Y int32
	var bU, a7, a8, a9, bV, jo, bW, bX, bY, jp, jq, ba, aj, bb, bc, bd int32
	var be, jr, bZ, b0, b1, b2, b3, b4, js, jt, bf, ju, jv, jw, d5, d6 int32
	var d7, d8, d9, ea, eb, jx, jy, b5, jz, jA, jB, h, i, j, k, l int32
	var n, o, p, jC, jD, jE, jF, jG, jH, A, jI, jJ, jK int32
	var ec, ed, ee, ef int64
	_, _ = fM, iI
	B = 0
	eg = m.G1
	if eg == 2 {
		goto A
	}
	c = l0
	Z = l1
	b6 = B
	s = B
	r = B
	g = B
	b7 = B
	e = B
B:
	et = m.G1
	if et == 2 {
		goto C
	}
	f = B
D:
	eA = m.G1
	if eA == 0 {
		goto E
	}
	J = b6
	K = b7
F:
	eC = m.G1
	if eC == 0 {
		goto G
	}
	aa = Z
H:
	eE = m.G1
	b9 = 0
	if base.B2i32(eE == b9)|base.B2i32(f == b9) != 0 {
		goto I
	}
	bg = J
J:
	eH = m.G1
	if eH == 0 {
		ba = aa
		aj = bg
		bb = s
		bc = r
		bd = g
		be = e
		goto b
	}
	ca = aa
	cb = bg
K:
	eI = m.G1
	if eI == 0 {
		goto L
	}
	ak = ca
	al = cb
M:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
	C = al
O:
	fs = m.G1
	if fs == 0 {
		goto P
	}
	at = ak
Q:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
S:
	fY = m.G1
	if fY == 0 {
		ba = at
		aj = C
		bb = s
		bc = r
		bd = g
		be = e
		goto b
	}
	O = at
	cF = C
T:
	fZ = m.G1
	if fZ != 0 {
		goto U
	}
	ab = base.B2i32(O&1 == 0)
V:
	f0 = m.G1
	if ab|f0 != 0 {
		goto W
	}
	d = O >> 1
X:
	f4 = m.G1
	if f4 == 0 {
		goto Y
	}
	av = ab
	aw = s
Z:
	f5 = m.G1
	if f5 == 0 {
		goto aa
	}
	ax = av
	P = aw
	Q = r
ab:
	f9 = m.G1
	if f9 == 0 {
		goto ac
	}
	ay = ax
ad:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 4) != 0 {
		goto ae
	}
	D = ay
af:
	gT = m.G1
	if gT == 0 {
		goto ag
	}
	db = D
ah:
	gW = m.G1
	if gW == 0 {
		goto ai
	}
	aH = db
aj:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 5) != 0 {
		goto ak
	}
	V = aH
al:
	hF = m.G1
	if hF == 0 {
		goto am
	}
	aP = P
an:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
	bL = Q
ap:
	in = m.G1
	if in == 0 {
		goto aq
	}
ar:
	F = V
	bM = aP
	af = bL
	ag = g
h:
	io = m.G1
	if io == 0 {
		goto as
	}
	aW = bM
at:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 7) != 0 {
		goto au
	}
av:
	iU = m.G1
	if iU == 0 {
		ba = d
		aj = F
		bb = aW
		bc = af
		bd = ag
		be = e
		goto b
	}
	aY = F
	G = aW
	aZ = af
	ah = ag
i:
	iV = m.G1
	if iV == 0 {
		goto aw
	}
	a0 = aY
	H = aZ
	a1 = e
ax:
	iX = m.G1
	iY = m.G1
	if iY != 0 {
		goto ay
	}
	if H != 0 {
		bR = a0
		y = a1
		goto az
	}
	dN = 127
	dO = int32(uint32(a0)>>22) & dN
	a2 = dO
	dP = base.B2i32(dO != dN)
aA:
	if dP != 0 {
		goto aB
	}
	dQ = 1
aC:
	if dQ != 0 {
		goto aD
	}
	a3 = a2
aE:
	i2 = m.G1
	if i2 == 0 {
		goto aF
	}
	dU = a3
	dV = a1
aG:
	bR = dU
	y = dV
az:
	i7 = m.G1
	if i7 == 0 {
		goto aH
	}
	a4 = d
	ai = bR
	W = G
	q = ah
aI:
	i9 = m.G1
	if ai != 0 {
		goto aJ
	}
	dY = 1
aK:
	if dY != 0 {
		goto aL
	}
	a5 = a4
aM:
	jd = m.G1
	if jd == 0 {
		goto aN
	}
	a6 = a5
aO:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	I = ai
aQ:
	jj = m.G1
	if jj == 0 {
		goto aR
	}
	bW = a6
	bX = W
	bY = H
aS:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(f == 11) != 0 {
		goto aT
	}
aU:
	ba = bW
	aj = I
	bb = bX
	bc = bY
	bd = q
	be = y
b:
	jr = m.G1
	if jr == 0 {
		goto aV
	}
	bZ = ba
	b0 = aj
	b1 = bb
	b2 = bc
	b3 = bd
	b4 = be
aW:
	js = m.G1
	if js == 0 {
		goto aX
	}
	bf = c
aY:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
a0:
	jw = m.G1
	if jw == 0 {
		goto a1
	}
	d5 = bf
	d6 = bZ
	d7 = b0
	d8 = b1
	d9 = b2
	ea = b3
	eb = b4
a2:
	jx = m.G1
	if jx == 0 {
		goto a3
	}
	b5 = d5
a4:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(f == 13) != 0 {
		goto a5
	}
a6:
	jB = m.G1
	if jB == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 32
	ek = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(u)))
	em = *(*int32)(unsafe.Add(a, uint32(u)+8))
	en = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(u)+24))
	er = *(*int32)(unsafe.Add(a, uint32(u)+28))
	es = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = el
	Z = es
	b6 = em
	s = en
	r = eo
	g = ep
	b7 = eq
	e = er
	goto B
a:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = p
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = o
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 32
	m.StepsLeft = b
	return 0
C:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	f = ez
	goto D
E:
	eB = m.G0
	b8 = eB - 16
	m.G0 = b8
	J = Z - 1
	K = b8
	goto F
G:
	switch J {
	case 0:
		ca = Z
		cb = J
		goto K
	default:
		O = Z
		cF = J
		goto T
	case 2:
	}
	eD = *(*int32)(unsafe.Add(a, _consts[29]))
	aa = eD
	goto H
I:
	m.StepsLeft = b - 1
	eF = Fn9425(m, aa, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		h = c
		i = aa
		j = J
		k = s
		l = r
		n = g
		o = e
		p = 0
		goto a
	}
	bg = eF
	goto J
L:
	eJ = *(*int32)(unsafe.Add(a, _consts[29]))
	cc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cc
	ak = eJ
	al = cc
	goto M
N:
	bh = 0
	eL = m.G1
	if eL == 2 {
		goto a8
	}
	bi = al
	am = ak
	an = 5
	ao = 24
	cd = bh
	ce = bh
a9:
	eW = m.G1
	if eW == 2 {
		goto ba
	}
	bj = bh
bb:
	e3 = m.G1
	if e3 == 0 {
		goto bc
	}
	ap = bi
	aq = cd
	bl = ce
bd:
	e8 = m.G1
	cg = 0
	if base.B2i32(e8 == cg)|base.B2i32(bj == cg) != 0 {
		goto be
	}
	v = ap
bf:
	fb = m.G1
	fc = m.G1
	if fc != 0 {
		goto bg
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if v&3 != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if ar&31 != 26 {
		goto c
	}
	if ar&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ar & -131078
	ck = ar
	cl = ci
bh:
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	cm = ck
	cn = cl
	co = base.B2i32(fe&64 == 0)
bi:
	if co != 0 {
		goto bj
	}
	cp = 1
bk:
	if cp != 0 {
		goto bl
	}
bm:
	fh = m.G1
	if fh == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = 1
	fr = m.G1
	if fr == cw {
		h = c
		i = ak
		j = al
		k = s
		l = r
		n = g
		o = e
		p = cw
		goto a
	}
	C = cv
	goto O
a8:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 24
	eP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(L)))
	eR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(L)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bi = eQ
	am = eV
	an = eR
	ao = eS
	cd = eT
	ce = eU
	goto a9
k:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cu
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cr
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bl
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	cv = 0
	goto j
ba:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bj = e2
	goto bb
bc:
	e4 = m.G0
	bk = e4 - 16
	m.G0 = bk
	cf = 12
	e5 = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+cf)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+328)))
	ap = e7
	aq = bk
	bl = bk + cf
	goto bd
be:
	ch = 1
	m.StepsLeft = b - 1
	e9 = Fn5519(m, ap, am, an, ch, ao, bl)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == ch {
		cr = ap
		cs = an
		ct = ao
		cu = 0
		goto k
	}
	v = e9
	goto bf
bg:
	cm = an
	cn = ao
	co = am
	goto bi
c:
	as = int32(uint32(ci-12) >> 2)
	bm = 127
	fd = base.B2i32(uint32(as) < uint32(bm))
	if uint32(as) < uint32(bm) {
		goto bo
	}
	cj = bm
bp:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = cj<<19 | 1610612736
	ck = fd
	cl = as
	goto bh
bo:
	cj = as
	goto bp
bj:
	cp = fb
	goto bk
bl:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(bj == 1) != 0 {
		goto bq
	}
br:
	goto bm
bq:
	m.StepsLeft = b - 1
	Fn5520(m, v)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fg = m.G1
	if fg == cq {
		cr = v
		cs = cm
		ct = cn
		cu = cq
		goto k
	}
	goto br
bn:
	m.G0 = aq + 16
	cv = v
	goto j
P:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(C+16))) = uint8(cx)
	cy = C + 12
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx
	at = cy
	goto Q
R:
	fu = m.G1
	if fu == 2 {
		goto bs
	}
	bn = C
	au = c
bt:
	fB = m.G1
	if fB == 2 {
		goto bu
	}
	bo = 0
bv:
	fI = m.G1
	cA = 0
	if base.B2i32(fI == cA)|base.B2i32(bo == cA) != 0 {
		goto bw
	}
	bp = au
bx:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(bo == 1) != 0 {
		goto by
	}
l:
	fX = m.G1
	if fX == 1 {
		h = c
		i = at
		j = C
		k = s
		l = r
		n = g
		o = e
		p = 2
		goto a
	}
	goto S
bs:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 8
	fy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(cz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	bn = fz
	au = fA
	goto bt
m:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = cD
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bn
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 8
	goto l
bu:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	bo = fH
	goto bv
bw:
	m.StepsLeft = b - 1
	fJ = Fn4484(m, au)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		cC = au
		cD = 0
		goto m
	}
	bp = fJ
	goto bx
by:
	m.StepsLeft = b - 1
	fM = Fn4516(m, bn, bp)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fN = m.G1
	if fN == cB {
		cC = bp
		cD = cB
		goto m
	}
	goto l
U:
	ab = cF
	goto V
W:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 3) != 0 {
		goto bz
	}
	cG = O
bA:
	d = cG
	goto X
bz:
	m.StepsLeft = b - 1
	f2 = Fn7322(m, O)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		h = c
		i = O
		j = ab
		k = s
		l = r
		n = g
		o = e
		p = 3
		goto a
	}
	cG = f2
	goto bA
Y:
	if d < 0 {
		bZ = d
		b0 = ab
		b1 = s
		b2 = r
		b3 = g
		b4 = e
		goto aW
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = base.B2i32(cH != 1)
	aw = cH
	goto Z
aa:
	if av != 0 {
		aY = av
		G = aw
		aZ = r
		ah = g
		goto i
	}
	cI = c + 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	f6 = base.B2i32(cJ&32 == 0)
	if cJ&32 == 0 {
		goto bB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = f7
bC:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if cL != 0 {
		aY = cL
		G = aw
		aZ = f6
		ah = g
		goto i
	}
	cM = 7
	if uint32(d) <= uint32(cM) {
		goto bD
	}
	cN = d
bE:
	cO = cN + 17
	f8 = *(*int32)(unsafe.Add(a, _consts[29]))
	ax = base.B2i32(base.B2i32(uint32(cO) < 513) == 0)
	P = f8
	Q = cO
	goto ab
bB:
	cK = cI
	goto bC
bD:
	cN = cM
	goto bE
ac:
	if ax != 0 {
		db = ax
		goto ah
	}
	cP = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cP
	ay = cP
	goto ad
ae:
	bq = 0
	gb = m.G1
	if gb == 2 {
		goto bF
	}
	br = ay
	az = P
	aA = 5
	aB = Q
	cQ = bq
	cR = bq
bG:
	gm = m.G1
	if gm == 2 {
		goto bH
	}
	bs = bq
bI:
	gu = m.G1
	if gu == 0 {
		goto bJ
	}
	aC = br
	aD = cQ
	bu = cR
bK:
	gz = m.G1
	cT = 0
	if base.B2i32(gz == cT)|base.B2i32(bs == cT) != 0 {
		goto bL
	}
	w = aC
bM:
	gC = m.G1
	gD = m.G1
	if gD != 0 {
		goto bN
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if w&3 != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE&31 != 26 {
		goto d
	}
	if aE&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE & -131078
	cX = aE
	cY = cV
bO:
	gF = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	cZ = cX
	c0 = cY
	c1 = base.B2i32(gF&64 == 0)
bP:
	if c1 != 0 {
		goto bQ
	}
	c2 = 1
bR:
	if c2 != 0 {
		goto bS
	}
bT:
	gI = m.G1
	if gI == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
		h = c
		i = d
		j = ay
		k = P
		l = Q
		n = g
		o = e
		p = 4
		goto a
	}
	D = c8
	goto af
bF:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 24
	gf = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	gh = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(R)+20))
	gl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	br = gg
	az = gl
	aA = gh
	aB = gi
	cQ = gj
	cR = gk
	goto bG
o:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = c7
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c4
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c6
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = bu
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 24
	c8 = 0
	goto n
bH:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bs = gt
	goto bI
bJ:
	gv = m.G0
	bt = gv - 16
	m.G0 = bt
	cS = 12
	gw = *(*int32)(unsafe.Add(a, uint32(br+28)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+cS)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+328)))
	aC = gy
	aD = bt
	bu = bt + cS
	goto bK
bL:
	cU = 1
	m.StepsLeft = b - 1
	gA = Fn5519(m, aC, az, aA, cU, aB, bu)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == cU {
		c4 = aC
		c5 = aA
		c6 = aB
		c7 = 0
		goto o
	}
	w = gA
	goto bM
bN:
	cZ = aA
	c0 = aB
	c1 = az
	goto bP
d:
	aF = int32(uint32(cV-12) >> 2)
	bv = 127
	gE = base.B2i32(uint32(aF) < uint32(bv))
	if uint32(aF) < uint32(bv) {
		goto bV
	}
	cW = bv
bW:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = cW<<19 | 1610612736
	cX = gE
	cY = aF
	goto bO
bV:
	cW = aF
	goto bW
bQ:
	c2 = gC
	goto bR
bS:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bs == 1) != 0 {
		goto bX
	}
bY:
	goto bT
bX:
	m.StepsLeft = b - 1
	Fn5520(m, w)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	gH = m.G1
	if gH == c3 {
		c4 = w
		c5 = cZ
		c6 = c0
		c7 = c3
		goto o
	}
	goto bY
bU:
	m.G0 = aD + 16
	c8 = w
	goto n
ag:
	bw = D + 16
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(D+12))) = c9
	ac = d + 1
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if gU&32 != 0 {
		goto bZ
	}
	aG = bw
b0:
	da = base.B2i32(ac == 0)
	if ac == 0 {
		F = D
		bM = aG
		af = ac
		ag = da
		goto h
	}
	base.MemoryFill(m, aG, int32(0), ac)
	F = D
	bM = aG
	af = ac
	ag = da
	goto h
bZ:
	gV = *(*int32)(unsafe.Add(a, uint32(bw)))
	aG = gV
	goto b0
ai:
	dc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dc
	aH = dc
	goto aj
ak:
	bx = 0
	gY = m.G1
	if gY == 2 {
		goto b1
	}
	by = aH
	aI = P
	aJ = 8197
	aK = 24
	dd = bx
	de = bx
b2:
	g9 = m.G1
	if g9 == 2 {
		goto b3
	}
	bz = bx
b4:
	hg = m.G1
	if hg == 0 {
		goto b5
	}
	aL = by
	aM = dd
	bB = de
b6:
	hl = m.G1
	dg = 0
	if base.B2i32(hl == dg)|base.B2i32(bz == dg) != 0 {
		goto b7
	}
	x = aL
b8:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto b9
	}
	di = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if x&3 != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if aN&31 != 26 {
		goto e
	}
	if aN&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN & -131078
	dk = aN
	dl = di
ca:
	hr = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	dm = dk
	dn = dl
	do = base.B2i32(hr&64 == 0)
cb:
	if do != 0 {
		goto cc
	}
	dp = 1
cd:
	if dp != 0 {
		goto ce
	}
cf:
	hu = m.G1
	if hu == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hE = m.G1
	if hE == 1 {
		h = c
		i = d
		j = aH
		k = P
		l = Q
		n = g
		o = e
		p = 5
		goto a
	}
	V = dv
	goto al
b1:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 24
	g2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(T)))
	g4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	by = g3
	aI = g8
	aJ = g4
	aK = g5
	dd = g6
	de = g7
	goto b2
q:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = du
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dr
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = bB
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 24
	dv = 0
	goto p
b3:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	bz = hf
	goto b4
b5:
	hh = m.G0
	bA = hh - 16
	m.G0 = bA
	df = 12
	hi = *(*int32)(unsafe.Add(a, uint32(by+28)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+df)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj+328)))
	aL = hk
	aM = bA
	bB = bA + df
	goto b6
b7:
	dh = 1
	m.StepsLeft = b - 1
	hm = Fn5519(m, aL, aI, aJ, dh, aK, bB)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == dh {
		dr = aL
		ds = aJ
		dt = aK
		du = 0
		goto q
	}
	x = hm
	goto b8
b9:
	dm = aJ
	dn = aK
	do = aI
	goto cb
e:
	aO = int32(uint32(di-12) >> 2)
	bC = 127
	hq = base.B2i32(uint32(aO) < uint32(bC))
	if uint32(aO) < uint32(bC) {
		goto ch
	}
	dj = bC
ci:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = dj<<19 | 1610612736
	dk = hq
	dl = aO
	goto ca
ch:
	dj = aO
	goto ci
cc:
	dp = ho
	goto cd
ce:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bz == 1) != 0 {
		goto cj
	}
ck:
	goto cf
cj:
	m.StepsLeft = b - 1
	Fn5520(m, x)
	a = m.M
	b = m.StepsLeft
	dq = 1
	ht = m.G1
	if ht == dq {
		dr = x
		ds = dm
		dt = dn
		du = dq
		goto q
	}
	goto ck
cg:
	m.G0 = aM + 16
	dv = x
	goto p
am:
	*(*int32)(unsafe.Add(a, uint32(V+20))) = d
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 0
	aP = V + 16
	goto an
ao:
	ad = 1
	ae = 0
	hH = m.G1
	if hH == 2 {
		goto cl
	}
	E = d
	dw = ae
	dx = ae
	aR = ae
cm:
	hQ = m.G1
	if hQ == 2 {
		goto cn
	}
	aS = ae
co:
	hX = m.G1
	if hX == 0 {
		goto cp
	}
	bD = dw
	t = dx
	dz = ae
	ed = 0
cq:
	h0 = m.G1
	if h0 == 0 {
		goto cr
	}
	bF = aR
cs:
	h2 = m.G1
	dB = 0
	if base.B2i32(h2 == dB)|base.B2i32(aS == dB) != 0 {
		goto ct
	}
cu:
	h4 = m.G1
	if h4 == 0 {
		goto cv
	}
	aU = bF
cw:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(aS == 1) != 0 {
		goto cx
	}
	bH = E
cy:
	h8 = m.G1
	if h8 == 0 {
		goto cz
	}
	dC = bH
	dD = aU
cA:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(aS == 2) != 0 {
		goto cB
	}
cC:
	ib = m.G1
	if ib == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	im = m.G1
	if im == 1 {
		h = c
		i = d
		j = V
		k = aP
		l = Q
		n = g
		o = e
		p = 6
		goto a
	}
	bL = dE
	goto ap
cl:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 16
	hL = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hN = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	E = hM
	dw = hP
	dx = hN
	aR = hO
	goto cm
f:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bK
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bI
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bD
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 16
	dE = 0
	goto r
cn:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	aS = hW
	goto co
cp:
	hY = m.G0
	dy = hY - 32
	m.G0 = dy
	ec = base.I64_extend_i32_u(E) * base.I64_extend_i32_u(ad)
	hZ = *(*int32)(unsafe.Add(a, _consts[44]))
	bD = hZ
	t = dy
	dz = base.I32_wrap_i64(int64(uint64(ec) >> 32))
	ed = ec
	goto cq
cr:
	if dz != 0 {
		aT = aR
		goto s
	}
	ee = base.I64_extend_i32_u(ad)
	ef = ee * ee
	if base.I32_wrap_i64(int64(uint64(ef)>>32)) != 0 {
		aT = aR
		goto s
	}
	dA = base.I32_wrap_i64(ed)
	bE = dA + base.I32_wrap_i64(ef)
	if uint32(dA) <= uint32(bE) {
		aU = bE
		goto cw
	}
	aT = bE
s:
	m.StepsLeft = b - 1
	h1 = Fn5505(m)
	a = m.M
	b = m.StepsLeft
	if h1 != 0 {
		dC = E
		dD = aT
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(t+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	bF = aT
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5506(m, bD, 16891817, t)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		bI = E
		bJ = bF
		bK = 0
		goto f
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	bG = 1
	m.StepsLeft = b - 1
	h6 = Fn5534(m, aU, bG)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == bG {
		bI = E
		bJ = aU
		bK = bG
		goto f
	}
	bH = h6
	goto cy
cz:
	m.G0 = t + 32
	dE = bH
	goto r
cB:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		bI = dC
		bJ = dD
		bK = 2
		goto f
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bL
	goto ar
as:
	dF = F + 12
	*(*int32)(unsafe.Add(a, uint32(dF))) = d
	aW = dF
	goto at
au:
	iq = m.G1
	if iq == 2 {
		goto cE
	}
	bN = F
	aX = c
cF:
	ix = m.G1
	if ix == 2 {
		goto cG
	}
	bO = 0
cH:
	iE = m.G1
	dH = 0
	if base.B2i32(iE == dH)|base.B2i32(bO == dH) != 0 {
		goto cI
	}
	bP = aX
cJ:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bO == 1) != 0 {
		goto cK
	}
t:
	iT = m.G1
	if iT == 1 {
		h = c
		i = d
		j = F
		k = aW
		l = af
		n = ag
		o = e
		p = 7
		goto a
	}
	goto av
cE:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 8
	iu = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(dG)))
	iw = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	bN = iv
	aX = iw
	goto cF
u:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = dK
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bN
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dJ
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	goto t
cG:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	bO = iD
	goto cH
cI:
	m.StepsLeft = b - 1
	iF = Fn4484(m, aX)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		dJ = aX
		dK = 0
		goto u
	}
	bP = iF
	goto cJ
cK:
	m.StepsLeft = b - 1
	iI = Fn4516(m, bN, bP)
	a = m.M
	b = m.StepsLeft
	dI = 1
	iJ = m.G1
	if iJ == dI {
		dJ = bP
		dK = dI
		goto u
	}
	goto t
aw:
	if d != 0 {
		goto cL
	}
cM:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = dM
	H = base.B2i32(uint32(dM&532676608) < 12582912)
	a1 = 1
	goto ax
cL:
	iW = base.I32_div_u_s(int32(2147483647), d)
	if iW < G {
		d5 = c
		d6 = d
		d7 = aY
		d8 = G
		d9 = aZ
		ea = ah
		eb = e
		goto a2
	}
	goto cM
ay:
	a2 = a0
	dP = H
	goto aA
aB:
	dQ = iX
	goto aC
aD:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(f == 8) != 0 {
		goto cN
	}
	dR = a2
cO:
	a3 = dR
	goto aE
cN:
	m.StepsLeft = b - 1
	i0 = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		h = c
		i = d
		j = a2
		k = G
		l = H
		n = ah
		o = a1
		p = 8
		goto a
	}
	dR = i0
	goto cO
aF:
	dS = 0
	if a3 < dS {
		bQ = dS
		goto v
	}
	dT = a3 & 16777215
	i3 = *(*int32)(unsafe.Add(a, _consts[73]))
	if i3 <= dT {
		bQ = 0
		goto v
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(dT<<4)+uint32(_consts[74])))
	bQ = i4
v:
	i5 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	dU = i6
	dV = i5
	goto aG
aH:
	i8 = *(*int32)(unsafe.Add(a, _consts[29]))
	dW = 127
	dX = int32(uint32(bR)>>22) & dW
	a4 = dX
	ai = base.B2i32(dX != dW)
	W = i8
	q = d * G
	goto aI
aJ:
	dY = i9
	goto aK
aL:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(f == 9) != 0 {
		goto cP
	}
	dZ = a4
cQ:
	a5 = dZ
	goto aM
cP:
	m.StepsLeft = b - 1
	jb = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		h = c
		i = a4
		j = ai
		k = W
		l = H
		n = q
		o = y
		p = 9
		goto a
	}
	dZ = jb
	goto cQ
aN:
	d0 = 0
	if a5 < d0 {
		bS = d0
		goto w
	}
	d1 = a5 & 16777215
	je = *(*int32)(unsafe.Add(a, _consts[73]))
	if je <= d1 {
		bS = 0
		goto w
	}
	jf = *(*int32)(unsafe.Add(a, uint32(d1<<4)+uint32(_consts[74])))
	bS = jf
w:
	a6 = bS
	goto aO
aP:
	m.StepsLeft = b - 1
	jh = Fn9388(m, W, 0, q, a6)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		h = c
		i = a6
		j = ai
		k = W
		l = H
		n = q
		o = y
		p = 10
		goto a
	}
	I = jh
	goto aQ
aR:
	d2 = I + 16
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if jk&32 != 0 {
		goto cR
	}
	z = d2
cS:
	if q == 0 {
		a9 = W
		goto g
	}
	d3 = c + 16
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jm&32 != 0 {
		goto cT
	}
	d4 = d3
cU:
	if X == 0 {
		goto x
	}
	if X == 0 {
		goto x
	}
	base.MemoryCopy(m, z, d4, X)
x:
	bT = base.I32_div_s(q, int32(2))
	if X <= bT {
		goto cV
	}
	a7 = X
cW:
	if a7 == q {
		a9 = bT
		goto g
	}
	a8 = q - a7
	if a8 == 0 {
		a9 = a8
		goto g
	}
	base.MemoryCopy(m, a7+z, z, a8)
	a9 = a8
g:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = q
	bV = z + q
	jo = 0
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(jo)
	if y < 2 {
		goto y
	}
	if y == 0 {
		goto y
	}
	base.MemoryFill(m, bV, int32(0), y)
y:
	bW = bV
	bX = a9
	bY = z
	goto aS
cR:
	jl = *(*int32)(unsafe.Add(a, uint32(d2)))
	z = jl
	goto cS
cT:
	jn = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = jn
	goto cU
cV:
	Y = X
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto z
	}
	if Y == 0 {
		goto z
	}
	base.MemoryCopy(m, Y+z, z, Y)
z:
	bU = Y << 1
	if bU <= bT {
		Y = bU
		goto cX
	}
	a7 = bU
	goto cW
aT:
	m.StepsLeft = b - 1
	Fn9485(m, I, c)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		h = c
		i = bW
		j = I
		k = bX
		l = bY
		n = q
		o = y
		p = 11
		goto a
	}
	goto aU
aV:
	m.G0 = K + 16
	m.StepsLeft = b
	return aj
aX:
	jt = *(*int32)(unsafe.Add(a, _consts[44]))
	bf = jt
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4959(m, bf, 16790824, 0)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		h = bf
		i = bZ
		j = b0
		k = b1
		l = b2
		n = b3
		o = b4
		p = 12
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	jy = *(*int32)(unsafe.Add(a, _consts[44]))
	b5 = jy
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4959(m, b5, 16863115, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		h = b5
		i = d6
		j = d7
		k = d8
		l = d9
		n = ea
		o = eb
		p = 13
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, eR, eS, eT, eU, eV, t, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, d, a2, a3, cb, cc, cd, a4, a5, ce, cf, a6, a7, e8 int32
	var e9, fa, fb, fc, fd, fe, e, ff, cg, z, ch, ci, cj, ck, fg, a8 int32
	var cl, fh, fi, af, s, c, a9, u, P, x, fj, ag, fk, cm, Q, fl int32
	var fm, fn, fo, fp, ah, fq, fr, fs, ft, ai, cn, co, cp, fu, fv, fw int32
	var fx, fy, fz, fA, cq, fB, fC, ba, cr, cs, ct, cu, cv, fD, aj, fE int32
	var cw, ak, cx, al, fF, cy, fG, cz, cA, cB, cC, cD, fH, bb, bc, fI int32
	var cE, bd, fJ, fK, fL, fM, fN, fO, fP, fQ, am, fR, fS, fT, fU, cF int32
	var fV, cG, cH, fW, be, cI, cJ, cK, bf, fX, cL, cM, fY, bg, bh, an int32
	var J, F, ao, f, fZ, f0, cN, f1, C, f2, f3, cO, f4, f5, f6, f7 int32
	var f8, cP, f9, ga, ap, cQ, gb, gc, bi, gd, ge, gf, gg, gh, gi, gj int32
	var gk, cR, gl, gm, cS, gn, gp, gq, gr, gs, gt, gu, cT, gv, gw, gx int32
	var cU, gy, g, gz, aq, gA, gB, ar, gC, R, gD, gE, gF, gG, gH, as int32
	var gI, gJ, gK, gL, S, cV, cW, cX, gM, gN, gO, gP, gQ, gR, gS, cY int32
	var gT, gU, cZ, c0, c1, c2, gV, c3, c4, c5, gW, gX, gY, bj, c6, bk int32
	var bl, bm, c7, c8, bn, gZ, c9, g0, g1, g2, g3, g4, g5, g6, g7, at int32
	var g8, g9, ha, da, hb, bo, hc, hd, db, dc, he, dd, hf, au, bp, bq int32
	var hg, av, hh, hi, hj, hk, hl, T, hm, hn, ho, hp, hq, U, aw, de int32
	var br, df, hr, hs, ht, hu, hv, hw, hx, V, hy, dg, dh, ax, ay, hz int32
	var di, hA, hB, G, hC, hD, dj, hE, H, hF, dk, dl, dm, dn, hG, bs int32
	var do, az, hH, hI, hJ, hK, hL, aA, aB, aC, aD, hM, hN, hO, hP, hQ int32
	var hR, W, hS, hT, hU, dp, hV, bt, hW, hX, hY, dq, dr, ds, K, bu int32
	var X, Y, hZ, dt, h0, bv, h1, du, bw, bx, dv, h2, Z, h3, h4, aE int32
	var h5, dw, h6, h7, aF, by, h8, bz, aG, dx, aH, bA, aI, h9, ia, ib int32
	var bB, aJ, aK, ic, dy, dz, D, id, dA, ie, ig, bC, ih, dB, ii, dC int32
	var bD, ij, ik, bE, dD, dE, dF, bF, il, dG, dH, im, bG, bH, aL, L int32
	var A, I, B, in, io, ip, v, iq, ir, dI, is, it, iu, iv, iw, dJ int32
	var ix, iy, aM, dK, iz, iA, bI, iB, iC, iD, iE, iF, iG, iH, iI, dL int32
	var iJ, iK, dM, iL, iM, iN, iO, iP, iQ, iR, dN, iS, iT, iU, dO, iV int32
	var aN, iW, iX, aO, iY, aa, iZ, i0, i1, i2, i3, aP, i4, i5, i6, i7 int32
	var ab, dP, dQ, dR, i8, i9, ja, jb, jc, jd, je, dS, jf, jg, dT, dU int32
	var dV, dW, jh, dX, dY, dZ, ji, jj, jk, bJ, d0, bK, bL, bM, d1, d2 int32
	var bN, jl, d3, jm, jn, jo, jp, jq, jr, js, jt, aQ, ju, jv, jw, d4 int32
	var jx, N, jy, jz, d5, jA, bO, jB, d6, bP, bQ, d7, jC, ac, jD, jE int32
	var aR, jF, jG, aS, O, jH, aT, jI, ad, jJ, jK, jL, jM, jN, aU, jO int32
	var jP, jQ, jR, aV, d8, d9, ea, jS, jT, jU, jV, jW, jX, jY, eb, jZ int32
	var j0, bR, ec, ed, ee, ef, eg, j1, aW, j2, eh, aX, ei, aY, j3, ej int32
	var j4, ek, el, em, en, eo, j5, bS, bT, j6, ep, bU, j7, j8, j9, ka int32
	var kb, kc, kd, ke, aZ, kf, kg, kh, ki, eq, kj, kk, bV, bW, kl, ae int32
	var a0, er, es, km, kn, ko, et, eu, ev, kp, ew, ex, E, kq, ey, kr int32
	var ks, bX, kt, ez, ku, eA, bY, kv, kw, kx, ky, kz, kA, kB, kC, bZ int32
	var kD, kE, kF, kG, kH, kI, kJ, eB, kK, eC, kL, b0, kM, eD, eE, kN int32
	var kO, kP, kQ, kR, kS, kT, eF, kU, kV, kW, kX, kY, kZ, k0, b1, b2 int32
	var b3, b4, a1, b5, b6, k1, k2, k3, k4, k5, k6, k7, k8, b7, k9, la int32
	var lb, lc, ld, le, lf, eG, lg, eH, lh, b8, li, eI, eJ, lj, lk, ll int32
	var lm, ln, lo, lp, eK, lq, lr, ls, lt, lu, lv, lw, eL, eM, eN, eO int32
	var eP, b9, eQ, lx, ca, ly, lz, lA, h, i, j, k, l, n, o, p int32
	var q, r, lB, lC, lD, lE, lF, lG, w, lH, lI, lJ int32
	y = 0
	eR = m.G1
	if eR == 2 {
		goto y
	}
	d = l0
	a2 = l1
	a3 = l2
	cb = y
	cc = y
	cd = y
	a4 = y
	a5 = y
	ce = y
	cf = y
	a6 = y
	a7 = y
z:
	e8 = m.G1
	if e8 == 2 {
		goto A
	}
	e = y
B:
	ff = m.G1
	if ff == 0 {
		goto C
	}
	af = a2
	s = a3
	c = cb
	a9 = cc
	u = cd
	P = ce
	x = cf
D:
	fj = m.G1
	if fj == 0 {
		goto E
	}
	ag = af
F:
	fk = m.G1
	cm = 0
	if base.B2i32(fk == cm)|base.B2i32(e == cm) != 0 {
		goto G
	}
H:
	cF = ag
I:
	fV = m.G1
	if fV == 0 {
		goto J
	}
	bh = cF
	an = a9
	J = a4
	F = a5
	ao = a6
	f = a7
K:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	C = bh
M:
	f2 = m.G1
	if f2 == 0 {
		goto N
	}
O:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	g = ao
Q:
	gz = m.G1
	if gz != 0 {
		goto R
	}
	aq = base.B2i32(g == 0)
S:
	gA = m.G1
	if gA == 0 {
		goto T
	}
	ar = aq
U:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	bo = J
W:
	hc = m.G1
	if hc == 0 {
		goto X
	}
	db = ar
	dc = bo
Y:
	he = m.G1
	if he == 0 {
		goto Z
	}
	au = C
	bp = db
	bq = dc
aa:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
	bt = au
ac:
	hW = m.G1
	if hW == 0 {
		goto ad
	}
	dq = bt
	dr = bp
	ds = F
ae:
	K = dq
	bu = dr
	X = bq
	Y = ds
af:
	hZ = m.G1
	if hZ == 0 {
		goto ag
	}
	aF = K
	by = bu
ah:
	h8 = m.G1
	if h8 == 0 {
		goto ai
	}
	aH = aF
	bA = by
	aI = u
aj:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 5) != 0 {
		goto ak
	}
al:
	ib = m.G1
	if ib == 0 {
		goto am
	}
an:
	bB = aH
	aJ = bA
	aK = aI
g:
	ic = m.G1
	if ic == 0 {
		goto ao
	}
	bD = bB
ap:
	ij = m.G1
	if ij == 0 {
		goto aq
	}
	bH = bD
	aL = aJ
	L = aK
	A = X
	I = Y
	B = x
ar:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	v = bH
at:
	iq = m.G1
	if iq == 0 {
		goto au
	}
av:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(e == 7) != 0 {
		goto aw
	}
	aN = aL
ax:
	iW = m.G1
	if iW == 0 {
		goto ay
	}
	aO = aN
az:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 8) != 0 {
		goto aA
	}
	N = L
aB:
	jy = m.G1
	if jy == 0 {
		goto aC
	}
	aS = v
	O = aO
aD:
	jH = m.G1
	if jH == 0 {
		goto aE
	}
	aT = aS
aF:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(e == 9) != 0 {
		goto aG
	}
aH:
	eq = aT
aI:
	kj = m.G1
	kk = m.G1
	if kk != 0 {
		goto aJ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+328)))
	bW = P + 332
	kl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == kl {
		goto aK
	}
aL:
	ae = bV
	a0 = bW
	er = base.B2i32(bV == 0)
aM:
	if er != 0 {
		goto aN
	}
	es = 1
aO:
	if es != 0 {
		goto aP
	}
	ev = d
aQ:
	kp = m.G1
	if kp == 0 {
		goto aR
	}
	bY = ev
aS:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(e == 11) != 0 {
		goto aT
	}
aU:
	k0 = m.G1
	if k0 == 0 {
		goto aV
	}
	b1 = bY
	b2 = ae
	b3 = O
	b4 = N
	a1 = A
	b5 = a0
	b6 = B
aW:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(e == 12) != 0 {
		goto aX
	}
aY:
	lw = m.G1
	if lw == 0 {
		goto aZ
	}
	eL = b1
	eM = b2
	eN = b3
	eO = b4
	eP = a1
	b9 = b5
	eQ = b6
a0:
	lx = m.G1
	if lx == 0 {
		goto a1
	}
	ca = eL
a2:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(e == 13) != 0 {
		goto a3
	}
a4:
	lA = m.G1
	if lA == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 48
	eV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(t)))
	eX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+44))
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = eW
	a2 = e7
	a3 = eX
	cb = eY
	cc = eZ
	cd = e0
	a4 = e1
	a5 = e2
	ce = e3
	cf = e4
	a6 = e5
	a7 = e6
	goto z
a:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = r
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = q
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 48
	m.StepsLeft = b
	return 0
A:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	e = fe
	goto B
C:
	cg = m.G0
	z = cg + -64
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	ch = *(*int32)(unsafe.Add(a, _consts[45]))
	if ch != 0 {
		a8 = ch
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = ci
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	if ck == cj {
		a8 = cj
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	a8 = fg
h:
	cl = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = cl
	fh = *(*int32)(unsafe.Add(a, uint32(d+328)))
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = 10
	fi = *(*int32)(unsafe.Add(a, _consts[45]))
	af = fi
	s = cl
	c = z
	a9 = cg
	u = fh
	P = a8
	x = 1
	goto D
E:
	if af != 0 {
		cF = af
		goto I
	}
	ag = c + 56
	goto F
G:
	Q = 0
	fl = m.G1
	if fl == 2 {
		goto a6
	}
	ai = ag
	cn = Q
	co = Q
	cp = Q
a7:
	fu = m.G1
	if fu == 2 {
		goto a8
	}
	cq = Q
a9:
	fB = m.G1
	if fB == 0 {
		goto ba
	}
	cw = Q
	ak = cn
	cx = co
	al = cp
bb:
	fF = m.G1
	if fF == 0 {
		goto bc
	}
	bc = cx
bd:
	fI = m.G1
	cE = 0
	if base.B2i32(fI == cE)|base.B2i32(cq == cE) != 0 {
		goto be
	}
i:
	fK = m.G1
	if fK == 0 {
		goto bf
	}
j:
	fU = m.G1
	if fU == 1 {
		h = d
		i = ag
		j = a9
		k = u
		l = a4
		n = a5
		o = x
		p = a6
		q = a7
		r = 0
		goto a
	}
	goto H
a6:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	fr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = fq
	cn = ft
	co = fr
	cp = fs
	goto a7
bg:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bd
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ak
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	goto j
a8:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cq = fA
	goto a9
ba:
	fC = m.G0
	ba = fC - 16
	m.G0 = ba
	cr = *(*int32)(unsafe.Add(a, _consts[66]))
	cs = *(*int32)(unsafe.Add(a, _consts[45]))
	if cs != 0 {
		aj = cs
		goto k
	}
	m.StepsLeft = b - 1
	ct = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ct
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	if cv == cu {
		aj = cu
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	aj = fD
k:
	fE = *(*int32)(unsafe.Add(a, uint32(cr+44)))
	cw = base.B2i32(aj != fE)
	ak = ba
	cx = aj
	al = cr
	goto bb
bc:
	if cw == 0 {
		goto bh
	}
	cA = *(*int32)(unsafe.Add(a, _consts[45]))
	if cA != 0 {
		bb = cA
		goto l
	}
	m.StepsLeft = b - 1
	cB = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cB
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	if cD == cC {
		bb = cC
		goto l
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	bb = fH
l:
	bc = bb
	goto bd
bh:
	cy = al + 48
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fG + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	*(*int32)(unsafe.Add(a, uint32(ai))) = cz
	goto i
be:
	bd = 0
	m.StepsLeft = b - 1
	Fn11339(m, bc, al, bd, bd, ai)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bg
	}
	goto i
bf:
	m.G0 = ak + 16
	goto j
J:
	if x != 0 {
		goto bi
	}
bj:
	cG = u + 16
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	fW = cH | 8
	*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = be
	cI = 12
	cJ = *(*int32)(unsafe.Add(a, uint32(s+cI)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	fX = *(*int32)(unsafe.Add(a, uint32(bf+44)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+cI)))
	cM = base.B2i32(fX != cL)
	if cM == be {
		goto bk
	}
	bg = be
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	bh = bg
	an = cM
	J = cL
	F = cJ
	ao = bf
	f = cH << 28 >> 31 & 6
	goto K
bi:
	*(*int32)(unsafe.Add(a, uint32(P+332))) = u
	goto bj
bk:
	fY = *(*int32)(unsafe.Add(a, uint32(bf+48)))
	bg = fY
	goto bl
L:
	m.StepsLeft = b - 1
	f0 = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	cN = 1
	f1 = m.G1
	if f1 == cN {
		h = d
		i = bh
		j = an
		k = u
		l = J
		n = F
		o = x
		p = ao
		q = f
		r = cN
		goto a
	}
	C = f0
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	goto O
P:
	cO = 0
	f4 = m.G1
	if f4 == 2 {
		goto bm
	}
	ap = C
	cQ = cO
bn:
	gb = m.G0
	gc = m.G1
	if gc != 0 {
		goto bo
	}
	bi = gb
bp:
	gd = m.G1
	ge = m.G1
	if ge == 2 {
		goto bq
	}
	cR = cO
br:
	if base.B2i32(gd == 0)|base.B2i32(cR == 0) != 0 {
		goto bs
	}
	cS = ap
bt:
	gn = m.G1
	if gn == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gy = m.G1
	if gy == 1 {
		h = d
		i = C
		j = an
		k = u
		l = J
		n = F
		o = x
		p = ao
		q = f
		r = 2
		goto a
	}
	g = cU
	goto Q
bv:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ap
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bi
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 8
	cU = 0
	goto m
bm:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 8
	f8 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cP)))
	ga = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	ap = f9
	cQ = ga
	goto bn
bo:
	bi = cQ
	goto bp
bq:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cR = gk
	goto br
bs:
	m.StepsLeft = b - 1
	gl = Fn12260(m, ap)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bv
	}
	cS = gl
	goto bt
bu:
	m.G0 = bi
	cU = cS
	goto m
R:
	aq = an
	goto S
T:
	if aq != 0 {
		db = aq
		dc = J
		goto Y
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ar = gB
	goto U
V:
	R = 0
	gD = m.G1
	if gD == 2 {
		goto bw
	}
	S = ar
	cV = R
	cW = R
	cX = R
bx:
	gM = m.G1
	if gM == 2 {
		goto by
	}
	cY = R
bz:
	gT = m.G1
	gU = m.G1
	if gU != 0 {
		goto bA
	}
	cZ = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(S+cZ)))
	c1 = 16
	c2 = c0 + c1
	gV = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(S+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+c1)))
	gW = *(*int32)(unsafe.Add(a, uint32(c5+44)))
	gX = *(*int32)(unsafe.Add(a, uint32(c4+cZ)))
	if gW == gX {
		goto bB
	}
	bj = c3
bC:
	c6 = *(*int32)(unsafe.Add(a, uint32(c0+20)))
	bk = gV
	bl = c6
	bm = bj
	c7 = base.B2i32(bj == c6)
bD:
	if c7 != 0 {
		goto bE
	}
	c8 = 1
bF:
	bn = 0
	gZ = m.G1
	if base.B2i32(gZ == bn)|base.B2i32(cY == bn) != 0 {
		goto bG
	}
	c9 = bn
bH:
	if c9 != 0 {
		goto bI
	}
bJ:
	g1 = m.G1
	if g1 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hb = m.G1
	if hb == 1 {
		h = d
		i = C
		j = ar
		k = u
		l = J
		n = F
		o = x
		p = g
		q = f
		r = 3
		goto a
	}
	bo = da
	goto W
bw:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 16
	gH = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(as)))
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(as)+12))
	S = gI
	cV = gL
	cW = gJ
	cX = gK
	goto bx
bL:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(at))) = S
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bk
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 16
	da = 0
	goto n
by:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	cY = gS
	goto bz
bA:
	bk = cV
	bl = cW
	bm = cX
	c7 = R
	goto bD
bB:
	gY = *(*int32)(unsafe.Add(a, uint32(c5+48)))
	bj = gY
	goto bC
bE:
	c8 = gT
	goto bF
bG:
	c9 = c8
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn11346(m, S, bl, bm)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto bL
	}
	goto bJ
bK:
	da = bk
	goto n
X:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K = C
	bu = hd
	X = bo
	Y = F
	goto af
Z:
	dd = c + 28
	*(*int32)(unsafe.Add(a, uint32(s+12))) = dd
	hf = *(*int32)(unsafe.Add(a, _consts[111]))
	au = hf
	bp = dd
	bq = 0
	goto aa
ab:
	av = 0
	hh = m.G1
	if hh == 2 {
		goto bM
	}
	U = au
	aw = u
	de = av
	br = av
	df = av
bN:
	hr = m.G1
	if hr == 2 {
		goto bO
	}
	V = av
bP:
	hy = m.G1
	if hy == 0 {
		goto bQ
	}
	ax = de
	ay = df
bR:
	hz = m.G1
	di = 0
	if base.B2i32(hz == di)|base.B2i32(V == di) != 0 {
		goto bS
	}
	G = br
bT:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(V == 1) != 0 {
		goto bU
	}
	H = U
bV:
	hF = m.G1
	if hF == 0 {
		goto bW
	}
	az = ax
bX:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(V == 2) != 0 {
		goto bY
	}
bZ:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(V == 3) != 0 {
		goto b0
	}
b1:
	hL = m.G1
	if hL == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hV = m.G1
	if hV == 1 {
		h = d
		i = au
		j = bp
		k = u
		l = bq
		n = F
		o = x
		p = g
		q = f
		r = 4
		goto a
	}
	bt = dp
	goto ac
bM:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 20
	hl = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(T)))
	hn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = hm
	aw = hq
	de = hn
	br = hp
	df = ho
	goto bN
b:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aD
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aA
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aC
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 20
	dp = 0
	goto o
bO:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	V = hx
	goto bP
bQ:
	dg = m.G0
	dh = dg - 16
	m.G0 = dh
	ax = dg
	ay = dh
	goto bR
bS:
	m.StepsLeft = b - 1
	hA = Fn5535(m, aw, U, 264, 19480624)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aA = U
		aB = ax
		aC = br
		aD = 0
		goto b
	}
	G = hA
	goto bT
bU:
	m.StepsLeft = b - 1
	hD = Fn5004(m, G, 19480624)
	a = m.M
	b = m.StepsLeft
	dj = 1
	hE = m.G1
	if hE == dj {
		aA = U
		aB = ax
		aC = G
		aD = dj
		goto b
	}
	H = hD
	goto bV
bW:
	dk = *(*int32)(unsafe.Add(a, _consts[45]))
	if dk != 0 {
		bs = dk
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = dl
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(dl+28)))
	if dn == dm {
		bs = dm
		goto p
	}
	hG = *(*int32)(unsafe.Add(a, uint32(dn+12)))
	bs = hG
p:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = bs
	do = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = do
	az = do
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn11073(m, H, G, az)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		aA = H
		aB = az
		aC = G
		aD = 2
		goto b
	}
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4745(m, H, aw)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		aA = H
		aB = az
		aC = G
		aD = 3
		goto b
	}
	goto b1
b2:
	m.G0 = ay + 16
	dp = G
	goto o
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bt
	hX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dq = hY
	dr = s
	ds = hX
	goto ae
ag:
	dt = bu + 12
	*(*int32)(unsafe.Add(a, uint32(dt))) = Y
	h0 = m.G0
	bv = h0 - 16
	m.G0 = bv
	if K == 0 {
		goto e
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[66]))
	if h1 != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	Fn12592(m, K)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = bv + 16
	if f == 0 {
		goto b4
	}
b5:
	aF = base.B2i32(g == 0)
	by = dt
	goto ah
b3:
	du = *(*int32)(unsafe.Add(a, _consts[45]))
	if du == 0 {
		goto b6
	}
	Z = du
b7:
	if Z == 0 {
		aE = Z
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if h3 != 0 {
		aE = Z
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(Z+328)))
	m.StepsLeft = b - 1
	Fn5620(m, h4, K)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	h5 = Fn5502(m, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, h5, K)
	a = m.M
	b = m.StepsLeft
	goto e
b6:
	m.StepsLeft = b - 1
	bw = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bw
	bx = 0
	if bw == bx {
		aE = bx
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	if dv == 0 {
		aE = bx
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	Z = h2
	goto b7
b4:
	dw = u + 16
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	h7 = h6 & 65527
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(h7)
	goto b5
ai:
	if aF != 0 {
		bB = aF
		aJ = by
		aK = u
		goto g
	}
	if x != 0 {
		goto b8
	}
b9:
	bz = d + 328
	aG = *(*int32)(unsafe.Add(a, uint32(bz)))
	dx = base.B2i32(aG == 0)
	if aG == 0 {
		bB = bz
		aJ = dx
		aK = aG
		goto g
	}
	aH = bz
	bA = dx
	aI = aG
	goto aj
b8:
	*(*int32)(unsafe.Add(a, uint32(P+332))) = 0
	goto b9
ak:
	m.StepsLeft = b - 1
	Fn5651(m, aI)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		h = d
		i = aH
		j = bA
		k = aI
		l = X
		n = Y
		o = x
		p = g
		q = f
		r = 5
		goto a
	}
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	goto an
ao:
	dy = *(*int32)(unsafe.Add(a, _consts[45]))
	if dy == 0 {
		goto ca
	}
	dC = dy
cb:
	bD = dC
	goto ap
ca:
	dz = c + 56
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	id = *(*int32)(unsafe.Add(a, uint32(D+184)))
	dA = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if id != dA {
		goto q
	}
	ie = *(*int32)(unsafe.Add(a, uint32(D+188)))
	ig = *(*int32)(unsafe.Add(a, uint32(D+48)))
	if ie != ig {
		goto q
	}
	m.StepsLeft = b - 1
	Fn9966(m, D, dA)
	a = m.M
	b = m.StepsLeft
q:
	bC = D + 48
	ih = *(*int32)(unsafe.Add(a, uint32(bC)))
	dB = ih - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dB
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB
	ii = *(*int32)(unsafe.Add(a, uint32(bC)))
	if ii == 0 {
		goto cc
	}
cd:
	dC = dz
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(D+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, D+40)
	a = m.M
	b = m.StepsLeft
	goto cd
aq:
	if X != 0 {
		b1 = d
		b2 = bD
		b3 = aJ
		b4 = aK
		a1 = X
		b5 = Y
		b6 = x
		goto aW
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bE
	dD = 12
	dE = *(*int32)(unsafe.Add(a, uint32(s+dD)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(dF+16)))
	il = *(*int32)(unsafe.Add(a, uint32(bF+44)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+dD)))
	dH = base.B2i32(il != dG)
	if dH == bE {
		goto ce
	}
	bG = bE
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bG
	bH = bG
	aL = dH
	L = dG
	A = dE
	I = ik
	B = bF
	goto ar
ce:
	im = *(*int32)(unsafe.Add(a, uint32(bF+48)))
	bG = im
	goto cf
as:
	m.StepsLeft = b - 1
	io = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		h = d
		i = bH
		j = aL
		k = L
		l = A
		n = I
		o = B
		p = g
		q = f
		r = 6
		goto a
	}
	v = io
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	goto av
aw:
	dI = 0
	is = m.G1
	if is == 2 {
		goto cg
	}
	aM = v
	dK = dI
ch:
	iz = m.G0
	iA = m.G1
	if iA != 0 {
		goto ci
	}
	bI = iz
cj:
	iB = m.G1
	iC = m.G1
	if iC == 2 {
		goto ck
	}
	dL = dI
cl:
	if base.B2i32(iB == 0)|base.B2i32(dL == 0) != 0 {
		goto cm
	}
	dM = aM
cn:
	iL = m.G1
	if iL == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iV = m.G1
	if iV == 1 {
		h = d
		i = v
		j = aL
		k = L
		l = A
		n = I
		o = B
		p = g
		q = f
		r = 7
		goto a
	}
	aN = dO
	goto ax
cp:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = 0
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aM
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = bI
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 8
	dO = 0
	goto r
cg:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 8
	iw = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(dJ)))
	iy = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aM = ix
	dK = iy
	goto ch
ci:
	bI = dK
	goto cj
ck:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	dL = iI
	goto cl
cm:
	m.StepsLeft = b - 1
	iJ = Fn12260(m, aM)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		goto cp
	}
	dM = iJ
	goto cn
co:
	m.G0 = bI
	dO = dM
	goto r
ay:
	if aN == 0 {
		eL = d
		eM = v
		eN = aN
		eO = L
		eP = A
		b9 = I
		eQ = B
		goto a0
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aO = iX
	goto az
aA:
	aa = 0
	iZ = m.G1
	if iZ == 2 {
		goto cq
	}
	ab = aO
	dP = aa
	dQ = aa
	dR = aa
cr:
	i8 = m.G1
	if i8 == 2 {
		goto cs
	}
	dS = aa
ct:
	jf = m.G1
	jg = m.G1
	if jg != 0 {
		goto cu
	}
	dT = 12
	dU = *(*int32)(unsafe.Add(a, uint32(ab+dT)))
	dV = 16
	dW = dU + dV
	jh = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+dV)))
	ji = *(*int32)(unsafe.Add(a, uint32(dZ+44)))
	jj = *(*int32)(unsafe.Add(a, uint32(dY+dT)))
	if ji == jj {
		goto cv
	}
	bJ = dX
cw:
	d0 = *(*int32)(unsafe.Add(a, uint32(dU+20)))
	bK = jh
	bL = d0
	bM = bJ
	d1 = base.B2i32(bJ == d0)
cx:
	if d1 != 0 {
		goto cy
	}
	d2 = 1
cz:
	bN = 0
	jl = m.G1
	if base.B2i32(jl == bN)|base.B2i32(dS == bN) != 0 {
		goto cA
	}
	d3 = bN
cB:
	if d3 != 0 {
		goto cC
	}
cD:
	jn = m.G1
	if jn == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jx = m.G1
	if jx == 1 {
		h = d
		i = v
		j = aO
		k = L
		l = A
		n = I
		o = B
		p = g
		q = f
		r = 8
		goto a
	}
	N = d4
	goto aB
cq:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 16
	i3 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	i5 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	ab = i4
	dP = i7
	dQ = i5
	dR = i6
	goto cr
cF:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ab
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bK
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 16
	d4 = 0
	goto s
cs:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dS = je
	goto ct
cu:
	bK = dP
	bL = dQ
	bM = dR
	d1 = aa
	goto cx
cv:
	jk = *(*int32)(unsafe.Add(a, uint32(dZ+48)))
	bJ = jk
	goto cw
cy:
	d2 = jf
	goto cz
cA:
	d3 = d2
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn11346(m, ab, bL, bM)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cF
	}
	goto cD
cE:
	d4 = bK
	goto s
aC:
	jz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d5 = jz + 12
	*(*int32)(unsafe.Add(a, uint32(d5))) = A
	jA = m.G0
	bO = jA - 16
	m.G0 = bO
	if v == 0 {
		goto f
	}
	jB = *(*int32)(unsafe.Add(a, _consts[66]))
	if jB != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn12592(m, v)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = bO + 16
	jG = *(*int32)(unsafe.Add(a, _consts[45]))
	aS = jG
	O = d5
	goto aD
cG:
	d6 = *(*int32)(unsafe.Add(a, _consts[45]))
	if d6 == 0 {
		goto cH
	}
	ac = d6
cI:
	if ac == 0 {
		aR = ac
		goto d
	}
	jD = *(*int32)(unsafe.Add(a, _consts[48]))
	if jD != 0 {
		aR = ac
		goto d
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	m.StepsLeft = b - 1
	Fn5620(m, jE, v)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	m.StepsLeft = b - 1
	jF = Fn5502(m, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, jF, v)
	a = m.M
	b = m.StepsLeft
	goto f
cH:
	m.StepsLeft = b - 1
	bP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bP
	bQ = 0
	if bP == bQ {
		aR = bQ
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if d7 == 0 {
		aR = bQ
		goto d
	}
	jC = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	ac = jC
	goto cI
aE:
	if aS != 0 {
		eq = aS
		goto aI
	}
	aT = c + 28
	goto aF
aG:
	ad = 0
	jJ = m.G1
	if jJ == 2 {
		goto cJ
	}
	aV = aT
	d8 = ad
	d9 = ad
	ea = ad
cK:
	jS = m.G1
	if jS == 2 {
		goto cL
	}
	eb = ad
cM:
	jZ = m.G1
	if jZ == 0 {
		goto cN
	}
	eh = ad
	aX = d8
	ei = d9
	aY = ea
cO:
	j3 = m.G1
	if j3 == 0 {
		goto cP
	}
	bT = ei
cQ:
	j6 = m.G1
	ep = 0
	if base.B2i32(j6 == ep)|base.B2i32(eb == ep) != 0 {
		goto cR
	}
t:
	j8 = m.G1
	if j8 == 0 {
		goto cS
	}
u:
	ki = m.G1
	if ki == 1 {
		h = d
		i = aT
		j = O
		k = N
		l = A
		n = I
		o = B
		p = g
		q = f
		r = 9
		goto a
	}
	goto aH
cJ:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 16
	jN = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(aU)))
	jP = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = jO
	d8 = jR
	d9 = jP
	ea = jQ
	goto cK
cT:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = bU
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aX
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 16
	goto u
cL:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	eb = jY
	goto cM
cN:
	j0 = m.G0
	bR = j0 - 16
	m.G0 = bR
	ec = *(*int32)(unsafe.Add(a, _consts[66]))
	ed = *(*int32)(unsafe.Add(a, _consts[45]))
	if ed != 0 {
		aW = ed
		goto v
	}
	m.StepsLeft = b - 1
	ee = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = ee
	ef = 0
	eg = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	if eg == ef {
		aW = ef
		goto v
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(eg+12)))
	aW = j1
v:
	j2 = *(*int32)(unsafe.Add(a, uint32(ec+44)))
	eh = base.B2i32(aW != j2)
	aX = bR
	ei = aW
	aY = ec
	goto cO
cP:
	if eh == 0 {
		goto cU
	}
	el = *(*int32)(unsafe.Add(a, _consts[45]))
	if el != 0 {
		bS = el
		goto w
	}
	m.StepsLeft = b - 1
	em = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = em
	en = 0
	eo = *(*int32)(unsafe.Add(a, uint32(em+28)))
	if eo == en {
		bS = en
		goto w
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	bS = j5
w:
	bT = bS
	goto cQ
cU:
	ej = aY + 48
	j4 = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = j4 + 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	*(*int32)(unsafe.Add(a, uint32(aV))) = ek
	goto t
cR:
	bU = 0
	m.StepsLeft = b - 1
	Fn11339(m, bT, aY, bU, bU, aV)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto cT
	}
	goto t
cS:
	m.G0 = aX + 16
	goto u
aJ:
	ae = eq
	a0 = I
	er = O
	goto aM
aK:
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	goto aL
aN:
	es = kj
	goto aO
aP:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(e == 10) != 0 {
		goto cV
	}
cW:
	ko = m.G1
	if ko == 0 {
		goto cX
	}
	eu = d
cY:
	ev = eu
	goto aQ
cV:
	m.StepsLeft = b - 1
	Fn5651(m, ae)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		h = d
		i = ae
		j = O
		k = N
		l = A
		n = a0
		o = B
		p = g
		q = f
		r = 10
		goto a
	}
	goto cW
cX:
	et = d + 328
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = et
	goto cY
aR:
	ew = *(*int32)(unsafe.Add(a, _consts[45]))
	if ew == 0 {
		goto cZ
	}
	eA = ew
c0:
	bY = eA
	goto aS
cZ:
	ex = c + 28
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	kq = *(*int32)(unsafe.Add(a, uint32(E+184)))
	ey = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if kq != ey {
		goto x
	}
	kr = *(*int32)(unsafe.Add(a, uint32(E+188)))
	ks = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if kr != ks {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9966(m, E, ey)
	a = m.M
	b = m.StepsLeft
x:
	bX = E + 48
	kt = *(*int32)(unsafe.Add(a, uint32(bX)))
	ez = kt - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ez
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez
	ku = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ku == 0 {
		goto c1
	}
c2:
	eA = ex
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(E+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, E+40)
	a = m.M
	b = m.StepsLeft
	goto c2
aT:
	kw = m.G1
	if kw == 2 {
		goto c3
	}
	bZ = s
c4:
	kD = m.G1
	if kD == 2 {
		goto c5
	}
	eB = 0
c6:
	kK = m.G1
	if kK == 0 {
		goto c7
	}
	b0 = bZ
c8:
	kM = m.G1
	eD = 0
	if base.B2i32(kM == eD)|base.B2i32(eB == eD) != 0 {
		goto c9
	}
da:
	kO = m.G1
	if kO == 0 {
		goto db
	}
dc:
	kZ = m.G1
	if kZ == 1 {
		h = bY
		i = ae
		j = O
		k = N
		l = A
		n = a0
		o = B
		p = g
		q = f
		r = 11
		goto a
	}
	goto aU
c3:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	bZ = kC
	goto c4
dd:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = 0
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	eF = 4
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + eF
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = b0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + eF
	goto dc
c5:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	eB = kJ
	goto c6
c7:
	eC = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	*(*int32)(unsafe.Add(a, uint32(eC+16))) = N
	kL = *(*int32)(unsafe.Add(a, uint32(eC+8)))
	b0 = kL
	goto c8
c9:
	eE = 1
	m.StepsLeft = b - 1
	Fn12261(m, b0, eE)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == eE {
		goto dd
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	k2 = m.G1
	if k2 == 2 {
		goto de
	}
	b7 = s
df:
	k9 = m.G1
	if k9 == 2 {
		goto dg
	}
	eG = 0
dh:
	lg = m.G1
	if lg == 0 {
		goto di
	}
	b8 = b7
dj:
	li = m.G1
	eI = 0
	if base.B2i32(li == eI)|base.B2i32(eG == eI) != 0 {
		goto dk
	}
dl:
	lk = m.G1
	if lk == 0 {
		goto dm
	}
dn:
	lv = m.G1
	if lv == 1 {
		h = b1
		i = b2
		j = b3
		k = b4
		l = a1
		n = b5
		o = b6
		p = g
		q = f
		r = 12
		goto a
	}
	goto aY
de:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	b7 = k8
	goto df
do:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	eK = 4
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + eK
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = b8
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + eK
	goto dn
dg:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	eG = lf
	goto dh
di:
	eH = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	*(*int32)(unsafe.Add(a, uint32(eH+16))) = a1
	lh = *(*int32)(unsafe.Add(a, uint32(eH+8)))
	b8 = lh
	goto dj
dk:
	eJ = 1
	m.StepsLeft = b - 1
	Fn12261(m, b8, eJ)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == eJ {
		goto do
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = c + 28
	ca = c + 8
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn10051(m, b9, ca)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		h = ca
		i = eM
		j = eN
		k = eO
		l = eP
		n = b9
		o = eQ
		p = g
		q = f
		r = 13
		goto a
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bB, fc, fd, fe, ff, fg, U, fh, fi, fj, fk, fl, ae, af, u, cR int32
	var cS, fm, fn, fo, fp, fq, fr, fs, d, ft, fu, cT, aL, D, fv, aM int32
	var v, fw, ag, fx, ah, ai, fy, fz, cU, fA, fB, cV, w, fC, cW, aN int32
	var fD, fE, fF, fG, fH, fI, cX, fJ, fK, aO, bC, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, cY, fT, fU, cZ, fV, fW, fX, fY, fZ, f0, f1, c0, f2 int32
	var f3, f4, c1, c2, f5, aP, f6, c3, f7, f8, f9, ga, gb, bD, gc, gd int32
	var ge, aQ, bE, c4, gf, gg, gh, gi, gj, gk, gl, c5, gm, gn, bF, gp int32
	var c6, gq, gr, c7, gs, gt, gu, gv, gw, gx, gy, bG, gz, gA, gB, c8 int32
	var gC, c9, aj, V, c, gD, ak, gE, gF, gG, gH, gI, al, gJ, gK, gL int32
	var gM, gN, x, am, an, da, db, gO, gP, gQ, gR, gS, gT, gU, aR, gV int32
	var gW, dc, W, ao, gX, gY, dd, de, bH, ap, aq, gZ, aS, bI, bJ, g0 int32
	var df, g1, g2, dg, g3, dh, g4, aT, g5, ar, as, at, g6, di, g7, g8 int32
	var dj, dk, dl, g9, ha, hb, bK, hc, hd, he, bL, bM, bN, bO, hf, hg int32
	var hh, hi, hj, hk, au, hl, hm, hn, dm, ho, k, hp, aU, hq, dn, do int32
	var bP, hr, dp, hs, ht, hu, hv, hw, bQ, hx, dq, hy, hz, hA, hB, hC int32
	var hD, hE, dr, hF, ds, hG, aV, hH, dt, du, hI, hJ, y, hK, dv, dw int32
	var dx, hL, dy, hM, hN, hO, hP, hQ, hR, hS, bR, hT, hU, hV, bS, hW int32
	var bT, hX, dz, hY, dA, N, hZ, aW, h0, bU, bV, bW, dB, dC, dD, bX int32
	var h1, bY, h2, h3, h4, h5, h6, aX, h7, h8, h9, ia, p, E, dE, dF int32
	var ib, ic, id, ie, ig, ih, ii, av, ij, ik, bZ, aY, aZ, il, dG, dH int32
	var dI, b0, im, dJ, in, io, b1, ip, r, a0, iq, aw, ir, is, a1, it int32
	var b2, iu, iv, b3, iw, O, ix, iy, iz, b4, iA, iB, iC, dK, b5, iD int32
	var a2, a3, a4, a5, iE, iF, iG, iH, iI, iJ, a6, iK, iL, iM, dL, iN int32
	var dM, dN, q, iO, b6, iP, iQ, dO, iR, iS, l, dP, dQ, iT, dR, dS int32
	var dT, n, b7, iU, b8, iV, iW, iX, iY, iZ, b9, i0, i1, i2, a7, X int32
	var dU, i3, i4, i5, i6, i7, i8, i9, dV, ja, jb, dW, Y, jc, dX, jd int32
	var je, F, jf, dY, dZ, jg, jh, ca, d0, a8, cb, ax, cc, d1, d2, ji int32
	var cd, jj, d3, ce, jk, jl, jm, jn, jo, jp, cf, jq, jr, js, d4, jt int32
	var a9, ju, jv, ba, jw, d5, jx, jy, Z, jz, d6, jA, d7, s, z, jB int32
	var ay, G, jC, bb, jD, d8, d9, cg, jE, ea, jF, jG, jH, jI, jJ, ch int32
	var jK, eb, jL, jM, jN, jO, jP, jQ, jR, ec, jS, ed, jT, bc, jU, ee int32
	var ef, jV, jW, A, jX, eg, eh, ei, jY, ej, jZ, j0, j1, j2, j3, j4 int32
	var j5, ci, j6, j7, j8, cj, j9, ck, ka, ek, kb, el, az, kc, bd, kd int32
	var ke, kf, kg, kh, be, ki, kj, kk, kl, o, aa, em, bf, km, kn, ko int32
	var kp, kq, kr, ks, bg, kt, ku, en, cl, aA, kv, aB, cm, cn, aC, bh int32
	var eo, ep, eq, ab, kw, kx, ky, er, kz, kA, co, kB, aD, kC, kD, cp int32
	var kE, kF, es, bi, aE, kG, et, eu, kH, kI, kJ, cq, cr, cs, kK, kL int32
	var kM, kN, kO, kP, bj, kQ, kR, kS, ev, kT, H, kU, kV, kW, kX, kY int32
	var kZ, ew, k0, k1, bk, ct, k2, k3, k4, k5, k6, k7, k8, k9, ex, la int32
	var lb, ey, lc, ld, le, lf, lg, lh, li, ez, lj, lk, ll, eA, lm, bl int32
	var ln, bm, lo, eB, cu, eC, cv, eD, bn, bo, lp, cw, lq, lr, ls, lt int32
	var lu, cx, lv, lw, lx, aF, eE, eF, ly, lz, lA, lB, lC, lD, lE, eG int32
	var lF, eH, lG, bp, bq, lH, eI, cy, lI, lJ, P, lK, cz, eJ, lL, eK int32
	var eL, lM, lN, lO, lP, lQ, lR, cA, lS, lT, lU, eM, lV, cB, lW, Q int32
	var eN, lX, br, lY, eO, eP, eQ, bs, lZ, l3, l4, cC, l5, ac, aG, l6 int32
	var l7, eR, l8, l9, eS, R, aH, ma, mb, bt, mc, eT, md, me, cD, mf int32
	var bu, cE, cF, cG, mg, eU, mh, mi, mj, mk, ml, cH, mm, mn, mo, bv int32
	var cI, cJ, mp, mq, mr, ms, mt, mu, mv, cK, mw, eV, mx, my, cL, mz int32
	var eW, mA, mB, eX, eY, mC, mD, mE, mF, mG, mH, cM, mI, mJ, mK, mL int32
	var mM, eZ, e0, e1, e2, mN, mO, cN, mP, mQ, mR, e, f, g, h, i int32
	var mS, mT, mU, mV, mW, mX, ad, mY, mZ, m0 int32
	var m1, I, e3, bw, bx, aI, m2, m3, S, e4, e5, J, cO, t, aJ, by int64
	var e6, bz, e7, B, e8, K, bA, aK, m4, m5, T, e9, fa, L, cP, C int64
	var cQ, fb, j int64
	bB = 0
	fc = m.G1
	if fc == 2 {
		goto H
	}
	ae = l0
	af = l1
	u = l2
	I = 0
	cR = bB
	cS = bB
I:
	fm = m.G1
	if fm == 2 {
		goto J
	}
	d = bB
K:
	ft = m.G1
	if ft == 0 {
		goto L
	}
	aL = cR
	D = cS
M:
	fv = m.G1
	if fv == 0 {
		goto N
	}
	aM = ae
	v = aL
O:
	fw = m.G1
	if fw == 0 {
		goto P
	}
	ah = aM
	ai = af
Q:
	fy = m.G1
	if fy|ai == 0 {
		w = ah >> 1
		goto R
	}
	fz = m.G1
	cU = 0
	if base.B2i32(fz == cU)|base.B2i32(d == cU) != 0 {
		goto S
	}
	cV = ah
T:
	w = cV
R:
	fC = m.G1
	if fC == 0 {
		goto U
	}
	aN = ai
V:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 1) != 0 {
		goto W
	}
	aP = w
X:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 2) != 0 {
		goto Y
	}
	c9 = v
Z:
	aj = aP
	V = aN
	c = c9
f:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
	k = u
ab:
	hp = m.G1
	if hp == 0 {
		goto ac
	}
	aU = aj
	bw = I
ad:
	hq = m.G1
	if hq == 0 {
		goto ae
	}
	bP = aU
	aI = bw
af:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(d == 4) != 0 {
		goto ag
	}
	bT = bP
ah:
	hX = m.G1
	if hX == 0 {
		N = bT
		t = aI
		goto r
	}
	dz = bT
	cO = aI
ai:
	hY = m.G1
	if hY != 0 {
		goto aj
	}
	dA = base.I32_wrap_i64(cO)
ak:
	N = dA
	t = cO
r:
	hZ = m.G1
	if hZ != 0 {
		goto al
	}
	aW = base.B2i32(N&1 == 0)
am:
	h0 = m.G1
	if h0 == 0 {
		goto an
	}
	bX = aW
ao:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 5) != 0 {
		goto ap
	}
	dM = N
aq:
	dN = bX
	q = dM
ar:
	iO = m.G1
	if iO != 0 {
		goto as
	}
	b6 = base.B2i32(q == 0)
at:
	iP = m.G1
	if iP == 0 {
		goto au
	}
	n = q
	b7 = b6
av:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
	a9 = b7
ax:
	ju = m.G1
	if ju == 0 {
		goto ay
	}
	ba = a9
	aJ = t
az:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
	Z = ba
aB:
	jz = m.G1
	if jz == 0 {
		goto aC
	}
	s = n
	z = Z
	B = aJ
b:
	jB = m.G1
	if jB != 0 {
		goto aD
	}
	e8 = base.I64_extend_i32_u(s)
aE:
	ay = s
	G = z
	K = e8
c:
	jC = m.G1
	if jC != 0 {
		goto aF
	}
	bb = base.B2i32(K&1 == 0)
aG:
	jD = m.G1
	if jD == 0 {
		goto aH
	}
	cg = bb
	aK = K
aI:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 8) != 0 {
		goto aJ
	}
	ck = cg
aK:
	ka = m.G1
	if ka == 0 {
		az = ck
		C = aK
		goto s
	}
	ek = ck
	cP = aK
aL:
	kb = m.G1
	if kb != 0 {
		goto aM
	}
	el = base.I32_wrap_i64(cP)
aN:
	az = el
	C = cP
s:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(d == 9) != 0 {
		goto aO
	}
	H = az
aP:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(d == 10) != 0 {
		goto aQ
	}
	bl = G
aR:
	ln = m.G1
	if ln == 0 {
		goto aS
	}
	bm = bl
aT:
	lo = m.G1
	if lo == 0 {
		goto aU
	}
	bn = H
	bo = bm
aV:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 11) != 0 {
		goto aW
	}
	cB = bn
aX:
	lW = m.G1
	if lW == 0 {
		R = cB
		aH = bo
		goto d
	}
	Q = cB
	eN = bo
aY:
	lX = m.G1
	if lX != 0 {
		goto aZ
	}
	br = base.B2i32(c == 0)
a0:
	lY = m.G1
	if lY == 0 {
		goto a1
	}
	bs = br
a2:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(d == 12) != 0 {
		goto a3
	}
	cC = Q
a4:
	l5 = m.G1
	if l5 == 0 {
		R = cC
		aH = bs
		goto d
	}
	ac = cC
	aG = bs
g:
	l6 = m.G1
	if l6 == 0 {
		goto a5
	}
a6:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(d == 13) != 0 {
		goto a7
	}
	eS = ac
a8:
	R = eS
	aH = aG
d:
	ma = m.G1
	if ma == 0 {
		goto a9
	}
	bt = aH
ba:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 14) != 0 {
		goto bb
	}
	cD = R
bc:
	mf = m.G1
	if mf == 0 {
		goto bd
	}
	bu = cD
	cE = bt
	cF = k
	cQ = C
	cG = c
be:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(d == 15) != 0 {
		goto bf
	}
bg:
	mM = m.G1
	if mM == 0 {
		goto bh
	}
	eZ = bu
	e0 = cE
	e1 = cF
	fb = cQ
	e2 = cG
bi:
	mN = m.G1
	if mN == 0 {
		goto bj
	}
	cN = eZ
bk:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(d == 16) != 0 {
		goto bl
	}
bm:
	mR = m.G1
	if mR == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 28
	fg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(U)))
	fi = *(*int32)(unsafe.Add(a, uint32(U)+8))
	m1 = *(*int64)(unsafe.Add(a, uint32(U)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(U)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ae = fh
	af = fl
	u = fi
	I = m1
	cR = fj
	cS = fk
	goto I
a:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = i
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ad)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = D
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 28
	m.StepsLeft = b
	return 0
J:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	d = fs
	goto K
L:
	fu = m.G0
	cT = fu - 16
	m.G0 = cT
	aL = base.B2i32(2 <= uint32(ae))
	D = cT
	goto M
N:
	if aL != 0 {
		bu = ae
		cE = af
		cF = u
		cQ = I
		cG = aL
		goto be
	}
	aM = base.B2i32(ae == 0)
	v = 3
	goto O
P:
	if aM != 0 {
		aj = aM
		V = af
		c = v
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	fx = base.B2i32(ag == 2)
	if ag == 2 {
		aj = ag
		V = fx
		c = v
		goto f
	}
	ah = ag
	ai = base.B2i32(ag&1 == 0)
	goto Q
S:
	m.StepsLeft = b - 1
	fA = Fn7322(m, ah)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = ah
		f = ai
		g = u
		j = I
		h = v
		i = 0
		goto a
	}
	cV = fA
	goto T
U:
	if w < 0 {
		eZ = w
		e0 = ai
		e1 = u
		fb = I
		e2 = v
		goto bi
	}
	cW = base.B2i32(w == 0)
	if w == 0 {
		aj = w
		V = cW
		c = v
		goto f
	}
	aN = cW
	goto V
W:
	fE = m.G1
	if fE == 2 {
		goto bo
	}
	aO = 10
	bC = w
bp:
	fL = m.G1
	fM = m.G1
	if fM == 2 {
		goto bq
	}
	cY = 0
br:
	if base.B2i32(fL == 0)|base.B2i32(cY == 0) != 0 {
		goto bs
	}
	cZ = aO
bt:
	fV = m.G1
	if fV == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c2 = 1
	f5 = m.G1
	if f5 == c2 {
		e = w
		f = aN
		g = u
		j = I
		h = v
		i = c2
		goto a
	}
	aP = c1
	goto X
bo:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 8
	fI = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	fK = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aO = fJ
	bC = fK
	goto bp
bv:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bC
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	c1 = 0
	goto t
bq:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cY = fS
	goto br
bs:
	m.StepsLeft = b - 1
	fT = Fn7330(m, aO, bC)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bv
	}
	cZ = fT
	goto bt
bu:
	c1 = cZ
	goto t
Y:
	c3 = 0
	f7 = m.G1
	if f7 == 2 {
		goto bw
	}
	aQ = 3
	bE = aP
	c4 = c3
bx:
	gf = m.G1
	if gf == 2 {
		goto by
	}
	c5 = c3
bz:
	gm = m.G1
	if gm == 0 {
		goto bA
	}
	bF = c4
bB:
	gp = m.G1
	c6 = 0
	if base.B2i32(gp == c6)|base.B2i32(c5 == c6) != 0 {
		goto bC
	}
	c7 = aQ
bD:
	gs = m.G1
	if gs == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gC = m.G1
	if gC == 1 {
		e = aP
		f = aN
		g = u
		j = I
		h = v
		i = 2
		goto a
	}
	c9 = c8
	goto Z
bw:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 12
	gb = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	gd = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aQ = gc
	bE = gd
	c4 = ge
	goto bx
bF:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bF
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	c8 = 0
	goto u
by:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	c5 = gl
	goto bz
bA:
	gn = *(*int32)(unsafe.Add(a, _consts[112]))
	bF = gn
	goto bB
bC:
	m.StepsLeft = b - 1
	gq = Fn8532(m, bF, aQ, bE)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bF
	}
	c7 = gq
	goto bD
bE:
	c8 = c7
	goto u
aa:
	ak = 0
	gE = m.G1
	if gE == 2 {
		goto bG
	}
	x = u
	am = ak
	an = ak
	da = ak
	db = ak
bH:
	gO = m.G1
	if gO == 2 {
		goto bI
	}
	aR = ak
bJ:
	gV = m.G1
	if gV == 0 {
		goto bK
	}
	W = da
	ao = db
bL:
	gX = m.G1
	if gX == 0 {
		goto bM
	}
	bH = am
	ap = an
	aq = W
bN:
	gZ = m.G1
	if gZ == 0 {
		goto bO
	}
	bJ = bH
bP:
	g0 = m.G1
	df = 0
	if base.B2i32(g0 == df)|base.B2i32(aR == df) != 0 {
		goto bQ
	}
bR:
	g2 = m.G1
	if g2 == 0 {
		goto bS
	}
	dg = bJ
bT:
	g3 = m.G1
	if g3 == 0 {
		goto bU
	}
	ar = dg
	as = ap
	at = aq
h:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aR == 1) != 0 {
		goto bV
	}
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
	dj = ar
	dk = as
	dl = at
bY:
	g9 = m.G1
	if g9 == 0 {
		goto bZ
	}
	bK = dj
b0:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(aR == 2) != 0 {
		goto b1
	}
b2:
	he = m.G1
	if he == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ho = m.G1
	if ho == 1 {
		e = aj
		f = V
		g = u
		j = I
		h = c
		i = 3
		goto a
	}
	k = dm
	goto ab
bG:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 20
	gI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(al)))
	gK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(al)+16))
	x = gJ
	am = gK
	an = gN
	da = gL
	db = gM
	goto bH
i:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bO
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bM
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 20
	dm = 0
	goto v
bI:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aR = gU
	goto bJ
bK:
	gW = m.G0
	dc = gW - 16
	m.G0 = dc
	W = base.B2i32(x == 0)
	ao = dc
	goto bL
bM:
	if W != 0 {
		ar = am
		as = an
		at = W
		goto h
	}
	if x&3 != 0 {
		ar = am
		as = an
		at = W
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(x)))
	if gY&31 != 12 {
		ar = am
		as = an
		at = W
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(x+16)))
	de = dd & -2
	bH = de
	ap = dd
	aq = de
	goto bN
bO:
	aS = bH
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == 19477072 {
		dg = aS
		goto bT
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aS+52)))
	if bI != 0 {
		aS = bI
		goto b4
	}
	bJ = bI
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn4999(m, aq, 19477072)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bL = bJ
		bM = ap
		bN = aq
		bO = 0
		goto i
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	dh = x + 20
	if ap&1 == 0 {
		goto b5
	}
	aT = dh
b6:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(aT+28))))
	if g5&14336 == 6144 {
		dj = aT
		dk = ap
		dl = aq
		goto bY
	}
	m.G0 = ao + 16
	dm = aT
	goto v
b5:
	g4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	aT = g4
	goto b6
bV:
	m.StepsLeft = b - 1
	Fn5000(m, x, 16877973)
	a = m.M
	b = m.StepsLeft
	di = 1
	g7 = m.G1
	if g7 == di {
		bL = ar
		bM = as
		bN = at
		bO = di
		goto i
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	ha = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	hb = Fn7494(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao))) = hb
	bK = ha
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4959(m, bK, 16996858, ao)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		bL = bK
		bM = dk
		bN = dl
		bO = 2
		goto i
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	e3 = *(*int64)(unsafe.Add(a, uint32(k)))
	aU = base.B2i32(e3&1 == 0)
	bw = e3
	goto ad
ae:
	if aU != 0 {
		dz = aU
		cO = bw
		goto ai
	}
	bx = bw >> 1
	dn = base.B2i32(2147483647 < uint64(bx+1073741824))
	if dn != 0 {
		bP = dn
		aI = bx
		goto af
	}
	do = 1
	N = base.I32_wrap_i64(bx)<<(uint(do)%32) | do
	t = bx
	goto r
ag:
	dp = 0
	hs = m.G1
	if hs == 2 {
		goto b7
	}
	S = aI
	dq = dp
	e4 = 0
b8:
	hy = m.G1
	if hy == 2 {
		goto b9
	}
	dr = dp
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
	aV = dq
	J = e4
cc:
	hH = m.G1
	dt = 0
	if base.B2i32(hH == dt)|base.B2i32(dr == dt) != 0 {
		goto cd
	}
	y = aV
ce:
	hK = m.G1
	if hK == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hW = m.G1
	if hW == 1 {
		e = bP
		f = V
		g = k
		j = aI
		h = c
		i = 4
		goto a
	}
	bT = bS
	goto ah
b7:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 20
	hw = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hw)))
	m2 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	m3 = *(*int64)(unsafe.Add(a, uint32(bQ)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	S = m2
	dq = hx
	e4 = m3
	goto b8
cg:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = S
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(bR)+12)) = J
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 20
	bS = 0
	goto j
b9:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	dr = hE
	goto ca
cb:
	if !(uint64(S+1073741824) <= 2147483647) {
		e5 = S >> 63
		hG = *(*int32)(unsafe.Add(a, _consts[69]))
		aV = hG
		J = e5 ^ S - e5
		goto cc
	}
	ds = 1
	bS = base.I32_wrap_i64(S)<<(uint(ds)%32) | ds
	goto j
cd:
	du = 1
	m.StepsLeft = b - 1
	hI = Fn4097(m, aV, 2, du)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == du {
		goto cg
	}
	y = hI
	goto ce
cf:
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if dv&16384 != 0 {
		goto ch
	}
	hL = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int64)(unsafe.Add(a, uint32(hL))) = J
	if 4294967296 <= uint64(J) {
		goto ci
	}
	dy = base.B2i32(base.I32_wrap_i64(J) != 0)
cj:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = dy
ck:
	if S < 0 {
		goto cl
	}
cm:
	bS = y
	goto j
ch:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = J
	if base.I32_wrap_i64(J) != 0 {
		goto cn
	}
	dw = 0
co:
	if 4294967296 <= uint64(J) {
		goto cp
	}
	dx = dw
cq:
	*(*int32)(unsafe.Add(a, uint32(y))) = dv&-16744449 | dx
	goto ck
cn:
	dw = 32768
	goto co
cp:
	dx = 65536
	goto cq
ci:
	dy = 2
	goto cj
cl:
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = hM & -8193
	goto cm
aj:
	dA = dz
	goto ak
al:
	aW = V
	goto am
an:
	if aW != 0 {
		dD = aW
		goto w
	}
	bU = N >> 1
	bV = 1000000000
	bW = base.I32_div_s(bU, bV)
	dB = base.B2i32(bW*bV != bU)
	if bW*bV != bU {
		dD = dB
		goto w
	}
	dC = 1
	dN = dB
	q = bW<<(uint(dC)%32) | dC
	goto ar
w:
	bX = dD
	goto ao
ap:
	bY = 0
	h2 = m.G1
	if h2 == 2 {
		goto cr
	}
	p = N
	E = 2000000001
	dE = bY
	dF = bY
cs:
	ib = m.G1
	if ib == 2 {
		goto ct
	}
	av = bY
cu:
	ij = m.G1
	if ij == 0 {
		goto cv
	}
	aY = dE
	aZ = dF
cw:
	il = m.G1
	if il == 0 {
		goto cx
	}
	b0 = aY
cy:
	im = m.G1
	dJ = 0
	if base.B2i32(im == dJ)|base.B2i32(av == dJ) != 0 {
		goto cz
	}
	b1 = E
cA:
	ip = m.G1
	if ip == 0 {
		b5 = b1
		goto x
	}
	r = b1
	a0 = b0
k:
	iq = m.G1
	if iq != 0 {
		goto cB
	}
	aw = base.B2i32(r == 0)
cC:
	ir = m.G1
	if ir == 0 {
		goto cD
	}
	a1 = r
cE:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(av == 1) != 0 {
		goto cF
	}
	b3 = a1
cG:
	iw = m.G1
	if iw == 0 {
		b5 = b3
		goto x
	}
	O = b3
l:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(av == 2) != 0 {
		goto cH
	}
	b4 = p
cI:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(av == 3) != 0 {
		goto cJ
	}
	dK = O
cK:
	b5 = dK
x:
	iD = m.G1
	if iD == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iN = m.G1
	if iN == 1 {
		e = N
		f = bX
		g = k
		j = t
		h = c
		i = 5
		goto a
	}
	dM = dL
	goto aq
cr:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 16
	h6 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	p = h7
	E = ia
	dE = h8
	dF = h9
	goto cs
e:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = a5
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = aZ
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	dL = 0
	goto y
ct:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	av = ii
	goto cu
cv:
	ik = m.G0
	bZ = ik - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = E
	aY = base.B2i32(p == 0)
	aZ = bZ
	goto cw
cx:
	if aY != 0 {
		r = E
		a0 = aY
		goto k
	}
	dG = p & 3
	if dG != 0 {
		r = E
		a0 = dG
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	dI = base.B2i32(dH&31 != 14)
	if dH&31 != 14 {
		r = E
		a0 = dI
		goto k
	}
	b0 = dI
	goto cy
cz:
	m.StepsLeft = b - 1
	in = Fn4407(m, p, E)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		a2 = p
		a3 = E
		a4 = b0
		a5 = 0
		goto e
	}
	b1 = in
	goto cA
cB:
	aw = a0
	goto cC
cD:
	if aw != 0 {
		O = r
		goto l
	}
	if r&3 != 0 {
		O = r
		goto l
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if is&31 != 4 {
		O = r
		goto l
	}
	a1 = aZ + 12
	goto cE
cF:
	b2 = 1
	m.StepsLeft = b - 1
	iu = Fn10856(m, p, 3729, b2, a1)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == b2 {
		a2 = p
		a3 = a1
		a4 = aw
		a5 = b2
		goto e
	}
	b3 = iu
	goto cG
cH:
	m.StepsLeft = b - 1
	iy = Fn7535(m, p, 15, 16852538, 16832093)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		a2 = p
		a3 = O
		a4 = aw
		a5 = 2
		goto e
	}
	b4 = iy
	goto cI
cJ:
	m.StepsLeft = b - 1
	iB = Fn8542(m, b4, O)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		a2 = b4
		a3 = O
		a4 = aw
		a5 = 3
		goto e
	}
	dK = iB
	goto cK
cL:
	m.G0 = aZ + 16
	dL = b5
	goto y
as:
	b6 = dN
	goto at
au:
	if b6 != 0 {
		l = q
		goto m
	}
	if q&3 != 0 {
		l = q
		goto m
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if iQ&31 != 15 {
		l = q
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q+16)))
	iR = base.B2i32(dO != 3)
	if dO != 3 {
		s = q
		z = iR
		B = t
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(q+12)))
	l = iS
m:
	dP = 0
	dQ = base.B2i32(l&1 == dP)
	if dQ == dP {
		goto cM
	}
	iT = base.B2i32(l == 0)
	if l == 0 {
		s = l
		z = iT
		B = t
		goto b
	}
	dR = l & 2
	if dR != 0 {
		s = l
		z = dR
		B = t
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	dT = base.B2i32(dS&31 != 10)
	if dS&31 != 10 {
		s = l
		z = dT
		B = t
		goto b
	}
	n = l
	b7 = dT
	goto av
cM:
	ay = l
	G = dQ
	K = base.I64_extend_i32_s(l)
	goto c
aw:
	b8 = 0
	iV = m.G1
	if iV == 2 {
		goto cN
	}
	a7 = n
	X = b8
	dU = b8
cO:
	i3 = m.G1
	if i3 == 2 {
		goto cP
	}
	dV = b8
cQ:
	ja = m.G1
	if ja == 0 {
		goto cR
	}
	Y = dU
cS:
	jc = m.G1
	dX = 0
	if base.B2i32(jc == dX)|base.B2i32(dV == dX) != 0 {
		goto cT
	}
	F = a7
cU:
	jf = m.G1
	if jf == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jt = m.G1
	if jt == 1 {
		e = n
		f = b7
		g = k
		j = t
		h = c
		i = 6
		goto a
	}
	a9 = d4
	goto ax
cN:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b9)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	a7 = i0
	X = i2
	dU = i1
	goto cO
cW:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = 0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = a7
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = Y
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 12
	d4 = 0
	goto z
cP:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	dV = i9
	goto cQ
cR:
	jb = m.G0
	dW = jb - 16
	m.G0 = dW
	Y = dW
	goto cS
cT:
	m.StepsLeft = b - 1
	jd = Fn7542(m, a7)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		goto cW
	}
	F = jd
	goto cU
cV:
	if F&1 != 0 {
		goto cX
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if dZ&16384 == 0 {
		goto cY
	}
	ca = F + 12
	d0 = int32(uint32(dZ)>>15) & 511
cZ:
	a8 = ca
	cb = d0<<2 + ca
c0:
	ax = cb
	cc = a8 - cb
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax) <= uint32(a8) {
		goto c2
	}
	d1 = 4
	d2 = ax - d1
	ji = *(*int32)(unsafe.Add(a, uint32(d2)))
	if ji == 0 {
		ax = d2
		cc = cc + d1
		goto c1
	}
c2:
	if ax == a8 {
		goto c3
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	d3 = base.I32_clz(jj)
	if X != 0 {
		goto c4
	}
c5:
	ce = 0 - (cc + int32(uint32(d3)>>3))
A:
	m.G0 = Y + 16
	d4 = ce
	goto z
cX:
	dY = F >> 31
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = F>>1 ^ dY - dY
	a8 = Y + 12
	cb = Y + 16
	goto c0
cY:
	jg = *(*int32)(unsafe.Add(a, uint32(F+16)))
	jh = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ca = jg
	d0 = jh
	goto cZ
c3:
	cd = 0
	if X == cd {
		ce = cd
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	ce = cd
	goto A
c4:
	*(*int32)(unsafe.Add(a, uint32(X))) = d3 & 7
	goto c5
ay:
	jv = base.B2i32(8 < uint32(a9))
	if 8 < uint32(a9) {
		s = n
		z = jv
		B = t
		goto b
	}
	ba = D + 8
	aJ = 1
	goto az
aA:
	d5 = 1
	m.StepsLeft = b - 1
	jx = Fn4122(m, n, ba, d5, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == d5 {
		e = n
		f = ba
		g = k
		j = aJ
		h = c
		i = 7
		goto a
	}
	Z = jx
	goto aB
aC:
	switch Z + 1 {
	case 0:
		goto c6
	case 1:
		ay = n
		G = Z
		K = aJ
		goto c
	default:
	}
	jA = base.B2i32(Z != 1)
	if Z != 1 {
		s = n
		z = jA
		B = aJ
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(D)+8))
	d7 = base.B2i32(4611686018427387903 < uint64(bz))
	if 4611686018427387903 < uint64(bz) {
		s = n
		z = d7
		B = bz
		goto b
	}
	e7 = 1
	ay = n
	G = d7
	K = bz<<(uint(e7)%64) | e7
	goto c
c6:
	by = *(*int64)(unsafe.Add(a, uint32(D)+8))
	d6 = base.B2i32(4611686018427387904 < uint64(by))
	if 4611686018427387904 < uint64(by) {
		s = n
		z = d6
		B = by
		goto b
	}
	e6 = 1
	ay = n
	G = d6
	K = e6 - by<<(uint(e6)%64)
	goto c
aD:
	e8 = B
	goto aE
aF:
	bb = ay
	goto aG
aH:
	if bb != 0 {
		ek = bb
		cP = K
		goto aL
	}
	bA = K >> 1
	d8 = base.B2i32(2147483647 < uint64(bA+1073741824))
	if d8 != 0 {
		cg = d8
		aK = bA
		goto aI
	}
	d9 = 1
	az = base.I32_wrap_i64(bA)<<(uint(d9)%32) | d9
	C = bA
	goto s
aJ:
	ea = 0
	jF = m.G1
	if jF == 2 {
		goto c7
	}
	T = aK
	eb = ea
	e9 = 0
c8:
	jL = m.G1
	if jL == 2 {
		goto c9
	}
	ec = ea
da:
	jS = m.G1
	if jS == 0 {
		goto db
	}
	bc = eb
	L = e9
dc:
	jU = m.G1
	ee = 0
	if base.B2i32(jU == ee)|base.B2i32(ec == ee) != 0 {
		goto dd
	}
	A = bc
de:
	jX = m.G1
	if jX == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j9 = m.G1
	if j9 == 1 {
		e = cg
		f = G
		g = k
		j = aK
		h = c
		i = 8
		goto a
	}
	ck = cj
	goto aK
c7:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 20
	jJ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(jJ)))
	m4 = *(*int64)(unsafe.Add(a, uint32(ch)))
	m5 = *(*int64)(unsafe.Add(a, uint32(ch)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	T = m4
	eb = jK
	e9 = m5
	goto c8
dg:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = 0
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = T
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(ci)+12)) = L
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 20
	cj = 0
	goto n
c9:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	ec = jR
	goto da
db:
	if !(uint64(T+1073741824) <= 2147483647) {
		fa = T >> 63
		jT = *(*int32)(unsafe.Add(a, _consts[69]))
		bc = jT
		L = fa ^ T - fa
		goto dc
	}
	ed = 1
	cj = base.I32_wrap_i64(T)<<(uint(ed)%32) | ed
	goto n
dd:
	ef = 1
	m.StepsLeft = b - 1
	jV = Fn4097(m, bc, 2, ef)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == ef {
		goto dg
	}
	A = jV
	goto de
df:
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if eg&16384 != 0 {
		goto dh
	}
	jY = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int64)(unsafe.Add(a, uint32(jY))) = L
	if 4294967296 <= uint64(L) {
		goto di
	}
	ej = base.B2i32(base.I32_wrap_i64(L) != 0)
dj:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = ej
dk:
	if T < 0 {
		goto dl
	}
dm:
	cj = A
	goto n
dh:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = L
	if base.I32_wrap_i64(L) != 0 {
		goto dn
	}
	eh = 0
do:
	if 4294967296 <= uint64(L) {
		goto dp
	}
	ei = eh
dq:
	*(*int32)(unsafe.Add(a, uint32(A))) = eg&-16744449 | ei
	goto dk
dn:
	eh = 32768
	goto do
dp:
	ei = 65536
	goto dq
di:
	ej = 2
	goto dj
dl:
	jZ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jZ & -8193
	goto dm
aM:
	el = ek
	goto aN
aO:
	bd = 0
	kd = m.G1
	if kd == 2 {
		goto dr
	}
	o = az
	aa = c
	em = bd
	bf = bd
ds:
	km = m.G1
	if km == 2 {
		goto dt
	}
	bg = bd
du:
	kt = m.G1
	if kt == 0 {
		goto dv
	}
	cl = bd
	aA = em
dw:
	kv = m.G1
	if kv == 0 {
		goto dx
	}
	eq = cl
	ab = bf
dy:
	kw = m.G1
	if kw == 0 {
		goto dz
	}
dA:
	ky = m.G1
	er = 0
	if base.B2i32(ky == er)|base.B2i32(bg == er) != 0 {
		goto dB
	}
	co = ab
dC:
	kB = m.G1
	if kB == 0 {
		bi = o
		aE = co
		goto o
	}
	aD = co
p:
	kC = m.G1
	if kC == 0 {
		goto dD
	}
dE:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(bg == 1) != 0 {
		goto dF
	}
	es = aD
dG:
	bi = o
	aE = es
o:
	kG = m.G1
	if kG == 0 {
		goto dH
	}
	et = bi
	eu = aE
dI:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(bg == 2) != 0 {
		goto dJ
	}
dK:
	kJ = m.G1
	if kJ == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kT = m.G1
	if kT == 1 {
		e = az
		f = G
		g = k
		j = C
		h = c
		i = 9
		goto a
	}
	H = ev
	goto aP
dr:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 16
	kh = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(be)))
	kj = *(*int32)(unsafe.Add(a, uint32(be)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(be)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(be)+12))
	o = ki
	aa = kj
	em = kl
	bf = kk
	goto ds
q:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = cs
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cq
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = aA
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 16
	ev = 0
	goto B
dt:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	bg = ks
	goto du
dv:
	ku = m.G0
	en = ku - 16
	m.G0 = en
	cl = base.B2i32(aa&1 == 0)
	aA = en
	goto dw
dx:
	if cl != 0 {
		ep = bf
		goto C
	}
	aB = aa >> 1
	if aB == 0 {
		et = o
		eu = bf
		goto dI
	}
	cm = 1
	if o&cm == 0 {
		ep = cm
		goto C
	}
	cn = o >> 1
	if base.B2i32(cn == -1073741824)&base.B2i32(aB == -1) != 0 {
		bi = cn
		aE = cm
		goto o
	}
	aC = base.I32_rem_s(cn, aB)
	if 0 < aB {
		goto dM
	}
	if aC <= 0 {
		bh = aC
		goto D
	}
dN:
	bh = aC + aB
D:
	eo = 1
	bi = bh
	aE = bh<<(uint(eo)%32) | eo
	goto o
C:
	eq = base.B2i32(o == 0)
	ab = ep
	goto dy
dM:
	if aC < 0 {
		goto dN
	}
	bh = aC
	goto D
dz:
	if eq != 0 {
		aD = ab
		goto p
	}
	if o&3 != 0 {
		aD = ab
		goto p
	}
	kx = *(*int32)(unsafe.Add(a, uint32(o)))
	if kx&31 != 10 {
		aD = ab
		goto p
	}
	goto dA
dB:
	m.StepsLeft = b - 1
	kz = Fn4184(m, o, aa)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		cq = o
		cr = ab
		cs = 0
		goto q
	}
	co = kz
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aa
	goto dE
dF:
	cp = 1
	m.StepsLeft = b - 1
	kE = Fn10737(m, o, 37, cp, aA)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == cp {
		cq = o
		cr = aD
		cs = cp
		goto q
	}
	es = kE
	goto dG
dH:
	m.G0 = aA + 16
	ev = aE
	goto B
dJ:
	m.StepsLeft = b - 1
	Fn7294(m)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		cq = et
		cr = eu
		cs = 2
		goto q
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	kV = m.G1
	if kV == 2 {
		goto dO
	}
	bk = H
	ct = 1
dP:
	k2 = m.G1
	k3 = m.G1
	if k3 == 2 {
		goto dQ
	}
	ex = 0
dR:
	if base.B2i32(k2 == 0)|base.B2i32(ex == 0) != 0 {
		goto dS
	}
	ey = bk
dT:
	lc = m.G1
	if lc == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lm = m.G1
	if lm == 1 {
		e = H
		f = G
		g = k
		j = C
		h = c
		i = 10
		goto a
	}
	bl = eA
	goto aR
dO:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 8
	kZ = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(ew)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	bk = k0
	ct = k1
	goto dP
dV:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bk
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = ct
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	eA = 0
	goto E
dQ:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	ex = k9
	goto dR
dS:
	m.StepsLeft = b - 1
	la = Fn7488(m, bk, ct)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto dV
	}
	ey = la
	goto dT
dU:
	eA = ey
	goto E
aS:
	if bl != 0 {
		R = H
		aH = bl
		goto d
	}
	bm = base.B2i32(H&c&1 == 0)
	goto aT
aU:
	if bm != 0 {
		Q = H
		eN = bm
		goto aY
	}
	eB = 1
	cu = c>>(uint(eB)%32) - H>>(uint(eB)%32)
	eC = 0
	cv = base.B2i32(cu+1073741824 < eC)
	if cv != eC {
		bn = cu
		bo = cv
		goto aV
	}
	eD = 1
	R = cu<<(uint(eD)%32) | eD
	aH = cv
	goto d
aW:
	cw = 0
	lq = m.G1
	if lq == 2 {
		goto dW
	}
	aF = bn
	eE = cw
	eF = cw
dX:
	ly = m.G1
	if ly == 2 {
		goto dY
	}
	eG = cw
dZ:
	lF = m.G1
	if lF == 0 {
		goto d0
	}
	bp = eE
	bq = eF
d1:
	lH = m.G1
	eI = 0
	if base.B2i32(lH == eI)|base.B2i32(eG == eI) != 0 {
		goto d2
	}
	P = bp
d3:
	lK = m.G1
	if lK == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lV = m.G1
	if lV == 1 {
		e = bn
		f = bo
		g = k
		j = C
		h = c
		i = 11
		goto a
	}
	cB = eM
	goto aX
dW:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 12
	lu = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(cx)))
	lw = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	aF = lv
	eE = lw
	eF = lx
	goto dX
d5:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aF
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = bq
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 12
	eM = 0
	goto F
dY:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	eG = lE
	goto dZ
d0:
	eH = aF >> 31
	lG = *(*int32)(unsafe.Add(a, _consts[69]))
	bp = lG
	bq = eH ^ aF - eH
	goto d1
d2:
	cy = 1
	m.StepsLeft = b - 1
	lI = Fn4097(m, bp, cy, cy)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == cy {
		goto d5
	}
	P = lI
	goto d3
d4:
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if cz&16384 != 0 {
		goto d6
	}
	lL = *(*int32)(unsafe.Add(a, uint32(P+16)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = bq
	eK = cz
	eL = 1
d7:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = eL
	if aF < 0 {
		goto d8
	}
d9:
	eM = P
	goto F
d6:
	eJ = cz&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(P))) = eJ
	eK = eJ
	eL = bq
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(P))) = eK & -8193
	goto d9
aZ:
	br = eN
	goto a0
a1:
	if br != 0 {
		ac = Q
		aG = br
		goto g
	}
	eO = c & 3
	if eO != 0 {
		ac = Q
		aG = eO
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	eQ = base.B2i32(eP&31 != 10)
	if eP&31 != 10 {
		ac = Q
		aG = eQ
		goto g
	}
	bs = eQ
	goto a2
a3:
	m.StepsLeft = b - 1
	l3 = Fn4176(m, c, Q)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		e = Q
		f = bs
		g = k
		j = C
		h = c
		i = 12
		goto a
	}
	cC = l3
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	goto a6
a7:
	eR = 1
	m.StepsLeft = b - 1
	l8 = Fn10737(m, c, 45, eR, D)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == eR {
		e = ac
		f = aG
		g = k
		j = C
		h = c
		i = 13
		goto a
	}
	eS = l8
	goto a8
a9:
	mb = *(*int32)(unsafe.Add(a, _consts[114]))
	bt = mb
	goto ba
bb:
	eT = 1
	m.StepsLeft = b - 1
	md = Fn10310(m, bt, k, R, eT)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == eT {
		e = R
		f = bt
		g = k
		j = C
		h = c
		i = 14
		goto a
	}
	cD = md
	goto bc
bd:
	m.G0 = D + 16
	m.StepsLeft = b
	return cD
bf:
	eU = 0
	mh = m.G1
	if mh == 2 {
		goto ea
	}
	bv = bu
	cI = eU
	cJ = 1
eb:
	mp = m.G1
	if mp == 2 {
		goto ec
	}
	cK = eU
ed:
	mw = m.G1
	eV = 0
	if base.B2i32(mw == eV)|base.B2i32(cK == eV) != 0 {
		goto ee
	}
	cL = bv
ef:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(cK == 1) != 0 {
		goto eg
	}
eh:
	mB = m.G1
	if mB == 0 {
		goto ei
	}
ej:
	mL = m.G1
	if mL == 1 {
		e = bu
		f = cE
		g = cF
		j = cQ
		h = cG
		i = 15
		goto a
	}
	goto bg
ea:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 12
	ml = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(cH)))
	mn = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	bv = mm
	cI = mn
	cJ = mo
	goto eb
G:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = eY
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eX
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cJ
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 12
	goto ej
ec:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	cK = mv
	goto ed
ee:
	m.StepsLeft = b - 1
	mx = Fn10703(m, bv, cI, cJ)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		eX = bv
		eY = 0
		goto G
	}
	cL = mx
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn5130(m, cL)
	a = m.M
	b = m.StepsLeft
	eW = 1
	mA = m.G1
	if mA == eW {
		eX = cL
		eY = eW
		goto G
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	mO = *(*int32)(unsafe.Add(a, _consts[44]))
	cN = mO
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4959(m, cN, 16845984, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		e = cN
		f = e0
		g = e1
		j = fb
		h = e2
		i = 16
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ek, el, em, en, eo, d, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, H, bn, aO, aP, aQ, cs, ct, cu, cv, aR int32
	var cw, cx, cy, cz, cA, eE, eF, eG, eH, eI, eJ, eK, l, eL, eM, cB int32
	var bo, bp, cC, cD, cE, cF, aS, I, ax, Y, J, bq, K, s, eN, eO int32
	var cG, eP, br, cH, aT, n, eQ, bs, aU, aV, aW, bt, cI, cJ, cK, cL int32
	var cM, cN, cO, c, aX, L, aY, N, o, p, eR, bu, cP, ay, aZ, eS int32
	var cQ, eT, cR, eU, eV, bv, bw, t, a0, a1, O, eW, cS, eX, cT, a2 int32
	var eY, eZ, e0, e1, e2, bx, e3, e4, e5, P, cU, cV, e6, e7, e8, e9 int32
	var fa, fb, fc, by, fd, cW, cX, fe, ff, bz, fg, bA, az, cY, fh, fi int32
	var fj, a3, fk, cZ, bB, fl, c0, fm, fn, fo, bC, fp, fq, c1, fr, a4 int32
	var fs, ft, fu, c2, fv, c3, c4, fw, c5, c6, fx, fy, fz, fA, fB, fC int32
	var bD, fD, fE, fF, c7, fG, c8, fH, fI, c9, Z, aA, fJ, da, bE, bF int32
	var a5, fK, aa, ab, ac, ad, ae, fL, fM, db, fN, aB, fO, bG, fP, fQ int32
	var fR, fS, fT, af, fU, fV, fW, fX, fY, fZ, bH, aC, aD, bI, bJ, dc int32
	var f0, f1, f2, f3, f4, f5, f6, bK, f7, a6, f8, f9, a7, ga, dd, de int32
	var gb, gc, a8, gd, ge, bL, bM, bN, gf, gg, df, gh, dg, gi, dh, di int32
	var dj, dk, dl, gj, gk, gl, gm, gn, gp, ag, gq, gr, gs, dm, gt, bO int32
	var gu, a9, bP, bQ, dn, do, dp, bR, gv, bS, gw, bT, bU, bV, ah, gx int32
	var dq, dr, gy, bW, ds, gz, dt, du, bX, gA, dv, dw, dx, dy, dz, dA int32
	var Q, bY, aE, aF, aG, ba, R, S, u, gB, dB, gC, gD, aH, v, dC int32
	var dD, bb, aI, ai, dE, dF, dG, dH, dI, dJ, bZ, b0, b1, b2, b3, aj int32
	var b4, b5, b6, gE, gF, b7, bc, gG, dK, gH, dL, gI, b8, gJ, dM, T int32
	var aJ, gK, dN, gL, gM, bd, gN, dO, gO, gP, q, be, dP, ak, al, U int32
	var am, i, V, e, h, j, gQ, b9, gR, gS, f, gT, aK, gU, ca, bf int32
	var bg, gV, cb, gW, gX, gY, gZ, g0, dQ, g1, g2, an, dR, g3, g4, g5 int32
	var g6, g7, g8, g9, cc, ha, dS, bh, dT, hb, bi, hc, dU, hd, he, cd int32
	var hf, aL, dV, hg, hh, ce, hi, hj, dW, hk, dX, hl, dY, dZ, d0, hm int32
	var hn, ho, hp, hq, hr, d1, hs, ht, hu, cf, hv, W, hw, bj, hx, hy int32
	var hz, hA, hB, r, cg, hC, hD, aM, w, aN, d2, hE, ch, d3, bk, X int32
	var ci, bl, cj, ck, hF, d4, hG, hH, d5, d6, cl, d7, d8, d9, ea, eb int32
	var ec, ed, hI, ao, ap, aq, ar, as, at, au, av, aw, hJ, ee, ef, hK int32
	var hL, hM, hN, hO, cm, hP, hQ, hR, bm, cn, co, hS, hT, hU, hV, hW int32
	var hX, hY, cp, hZ, eg, h0, h1, cq, h2, eh, h3, h4, ei, ej, h5, h6 int32
	var h7, h8, h9, ia, cr, ib, ic, id, ie, ig, x, y, z, A, B, C int32
	var D, E, F, G, ih, ii, ij, ik, il, im, g, in, io, ip int32
	var iq int64
	k = 0
	ek = m.G1
	if ek == 2 {
		goto v
	}
	H = l0
	bn = l1
	aO = l2
	aP = l3
	aQ = l4
	cs = k
	ct = k
	cu = k
	cv = k
	aR = k
	cw = k
	cx = k
	cy = k
	cz = k
	cA = k
w:
	eE = m.G1
	if eE == 2 {
		goto x
	}
	l = k
y:
	eL = m.G1
	if eL == 0 {
		goto z
	}
	aS = cs
	I = ct
	ax = cu
	Y = cv
	J = cw
	bq = cx
	K = cy
	s = cA
A:
	eN = m.G1
	if eN == 0 {
		goto B
	}
	cK = aS
	cL = I
	cM = aR
	cN = bq
	cO = cz
C:
	c = cK
	aX = cL
	L = ax
	aY = Y
	N = cM
	o = cN
	p = cO
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = m.G1
	if eR == 0 {
		goto D
	}
	ay = aX
	aZ = aY
E:
	eS = m.G1
	if eS == 0 {
		goto F
	}
	t = ay
	a0 = L
	a1 = aZ
	O = N
G:
	eW = m.G1
	if a1 != 0 {
		goto H
	}
	cS = 1
I:
	if cS != 0 {
		goto J
	}
	Z = a0
	aA = o
K:
	fJ = m.G1
	if fJ == 0 {
		goto L
	}
	aa = t
	ab = Z
	ac = a1
	ad = O
	ae = aA
k:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
	aB = H
N:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
	bO = c
P:
	gu = m.G1
	if gu == 0 {
		d6 = aB
		cl = bO
		d7 = aa
		d8 = ab
		d9 = ac
		ea = ad
		eb = ae
		ec = p
		ed = s
		goto Q
	}
	a9 = aB
	bP = bO
	bQ = aa
	dn = ab
	do = ac
	dp = ad
	bR = ae
R:
	gv = m.G1
	if gv == 0 {
		goto S
	}
	dv = bP
	dw = bQ
	dx = dn
	dy = do
	dz = dp
	dA = s
T:
	Q = a9
	bY = dv
	aE = dw
	aF = dx
	aG = dy
	ba = dz
	R = bR
	S = p
	u = dA
l:
	gB = m.G1
	if gB == 0 {
		goto U
	}
	dF = bY
	dG = aE
	dH = aF
	dI = aG
	dJ = ba
V:
	bZ = Q
	b0 = dF
	b1 = dG
	b2 = dH
	b3 = dI
	aj = dJ
	b4 = R
	b5 = S
	b6 = u
m:
	gE = m.G1
	if gE == 0 {
		goto W
	}
	dP = b2
X:
	ak = bZ
	al = b0
	U = b1
	am = dP
	i = b3
	V = aj
	e = b4
	h = b5
	j = b6
e:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(l == 3) != 0 {
		goto Y
	}
	f = am
Z:
	gT = m.G1
	if gT != 0 {
		goto aa
	}
	aK = base.B2i32(e == 0)
ab:
	gU = m.G1
	if gU == 0 {
		goto ac
	}
	bf = aK
	bg = al
ad:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(l == 4) != 0 {
		goto ae
	}
	W = bg
af:
	hw = m.G1
	if hw == 0 {
		goto ag
	}
	bj = bf
ah:
	hx = m.G1
	if hx == 0 {
		goto ai
	}
aj:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
f:
	hA = m.G1
	if hA == 0 {
		goto al
	}
am:
	r = bj
	cg = W
n:
	hC = m.G1
	if hC == 0 {
		goto an
	}
	bl = cg
	cj = U
	ck = V
ao:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(l == 6) != 0 {
		goto ap
	}
	d5 = bl
aq:
	d6 = r
	cl = d5
	d7 = cj
	d8 = f
	d9 = i
	ea = ck
	eb = e
	ec = h
	ed = j
Q:
	hI = m.G1
	if hI == 0 {
		goto ar
	}
	ao = d6
	ap = cl
	aq = d7
	ar = d8
	as = d9
	at = ea
	au = eb
	av = ec
	aw = ed
c:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(l == 7) != 0 {
		goto as
	}
at:
	ig = m.G1
	if ig == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 60
	eo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = ep
	bn = eD
	aO = eq
	aP = er
	aQ = es
	cs = et
	ct = eu
	cu = ev
	cv = ew
	aR = ex
	cw = ey
	cx = ez
	cy = eA
	cz = eB
	cA = eC
	goto w
a:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = G
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = F
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 60
	m.StepsLeft = b
	return 0
x:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	l = eK
	goto y
z:
	eM = m.G0
	cB = 16
	bo = eM - cB
	m.G0 = bo
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	cC = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+cB)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = cE & 2147418113
	aS = base.B2i32(cF == 858980353)
	I = cF
	ax = cE
	Y = cD
	J = bo
	bq = 0
	K = bp
	s = cC
	goto A
B:
	if aS != 0 {
		aU = aS
		aV = I
		aW = aR
		goto g
	}
	eO = base.B2i32(I == 1145307137)
	if I == 1145307137 {
		aU = eO
		aV = I
		aW = aR
		goto g
	}
	if ax&2 == 0 {
		goto av
	}
	aT = Y
	n = I
aw:
	eQ = base.B2i32(n == 1145307137)
	if n == 1145307137 {
		aU = aT
		aV = n
		aW = eQ
		goto g
	}
	bs = base.B2i32(n != 858980353)
	if n != 858980353 {
		goto ax
	}
	aU = aT
	aV = n
	aW = bs
g:
	Q = H
	bY = aU
	aE = aV
	aF = ax
	aG = Y
	ba = aW
	R = bq
	S = 0
	u = s
	goto l
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(aT-4)))
	if bt == 0 {
		goto ay
	}
	cJ = 0
	cK = bt
	cL = n
	cM = bs
	cN = cJ
	cO = cJ
	goto C
av:
	cG = Y
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cG-4)))
	br = eP & -4
	cH = *(*int32)(unsafe.Add(a, uint32(br)))
	if cH&2 == 0 {
		cG = br
		goto az
	}
	aT = br
	n = cH & 2147418113
	goto aw
ay:
	cI = 0
	Q = H
	bY = bt
	aE = n
	aF = ax
	aG = Y
	ba = bs
	R = cI
	S = cI
	u = s
	goto l
D:
	bu = c & 3
	cP = bu - 1
	switch cP {
	case 0, 2:
		a9 = H
		bP = c
		bQ = bu
		dn = L
		do = cP
		dp = N
		bR = o
		goto R
	default:
	}
	ay = bu
	aZ = base.B2i32(c&255 == 14)
	goto E
F:
	if aZ != 0 {
		aa = ay
		ab = L
		ac = aZ
		ad = N
		ae = o
		goto k
	}
	if c == 0 {
		goto o
	}
	if ay != 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = base.B2i32(cQ&31 == 20)
	if cQ&31 == 20 {
		aa = ay
		ab = L
		ac = eT
		ad = N
		ae = o
		goto k
	}
o:
	cR = c + 20
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if eU&1 == 0 {
		goto aA
	}
	bv = cR
aB:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	t = bv
	a0 = bw
	a1 = base.B2i32(bw&2048 == 0)
	O = int32(uint32(bw) >> 9)
	goto G
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(cR)))
	bv = eV
	goto aB
H:
	cS = eW
	goto I
J:
	eX = m.G1
	cT = 0
	if base.B2i32(eX == cT)|base.B2i32(l == cT) != 0 {
		goto aC
	}
	c8 = o
aD:
	fH = m.G1
	if fH != 0 {
		goto aE
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	c9 = fI
aF:
	Z = c9
	aA = c8
	goto K
aC:
	a2 = 0
	eY = m.G1
	if eY == 2 {
		goto aG
	}
	P = c
	cU = a2
	cV = a2
aH:
	e6 = m.G1
	if e6 == 2 {
		goto aI
	}
	by = a2
aJ:
	fd = m.G1
	if fd == 0 {
		goto aK
	}
	bA = cU
	az = cV
	cY = a2
aL:
	fh = m.G1
	if fh == 0 {
		goto aM
	}
	a3 = bA
aN:
	fk = m.G1
	if a3 != 0 {
		goto aO
	}
	cZ = 1
aP:
	bB = 0
	fl = m.G1
	if base.B2i32(fl == bB)|base.B2i32(by == bB) != 0 {
		goto aQ
	}
	c0 = bB
aR:
	if c0 != 0 {
		goto aS
	}
aT:
	fn = m.G1
	if fn == 0 {
		goto aU
	}
	bC = az
aV:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(by == 1) != 0 {
		goto aW
	}
	a4 = P
aX:
	fs = m.G1
	if fs == 0 {
		goto aY
	}
	c3 = a3
aZ:
	c4 = c3
a0:
	fw = m.G1
	if fw == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fG = m.G1
	if fG == 1 {
		x = H
		y = c
		z = t
		A = a0
		B = a1
		C = O
		D = o
		E = p
		F = s
		G = 0
		goto a
	}
	c8 = c7
	goto aD
aG:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	P = e3
	cU = e5
	cV = e4
	goto aH
q:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = c6
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = P
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = a3
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	c7 = 0
	goto p
aI:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	by = fc
	goto aJ
aK:
	cW = P + 20
	cX = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if fe&1 == cX {
		goto a2
	}
	bz = cW
a3:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	bA = cX
	az = bz
	cY = base.B2i32(fg&8 == 0)
	goto aL
a2:
	ff = *(*int32)(unsafe.Add(a, uint32(cW)))
	bz = ff
	goto a3
aM:
	if cY != 0 {
		c4 = bA
		goto a0
	}
	fi = *(*int32)(unsafe.Add(a, uint32(az+12)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+2)))
	a3 = fj & 64
	goto aN
aO:
	cZ = fk
	goto aP
aQ:
	c0 = cZ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn7956(m, P, az)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		c5 = az
		c6 = 0
		goto q
	}
	goto aT
aU:
	fo = *(*int32)(unsafe.Add(a, _consts[115]))
	bC = fo
	goto aV
aW:
	m.StepsLeft = b - 1
	fq = Fn10548(m, P, bC)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fr = m.G1
	if fr == c1 {
		c5 = bC
		c6 = c1
		goto q
	}
	a4 = fq
	goto aX
aY:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if ft&32 != 0 {
		goto a4
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	c2 = fu
a5:
	fv = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	c3 = fv
	goto aZ
a4:
	c2 = a4 + 12
	goto a5
a1:
	c7 = c4
	goto p
aE:
	c9 = a0
	goto aF
L:
	da = 1
	bE = O & da
	bF = t + 4
	a5 = Z & 255
	switch a5 - da {
	case 0:
		goto a6
	case 1, 2:
		goto a7
	default:
	}
	c = bF | 1
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
a7:
	fK = *(*int32)(unsafe.Add(a, uint32(bF)))
	c = fK
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
a6:
	c = bF | 3
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
M:
	m.StepsLeft = b - 1
	fM = Fn9850(m, c)
	a = m.M
	b = m.StepsLeft
	db = 1
	fN = m.G1
	if fN == db {
		x = H
		y = c
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = p
		F = s
		G = db
		goto a
	}
	aB = fM
	goto N
O:
	bG = 0
	fP = m.G1
	if fP == 2 {
		goto a8
	}
	bH = aB
	aC = aO
	aD = aP
	bI = aQ
	bJ = bG
	dc = bG
a9:
	f0 = m.G1
	if f0 == 2 {
		goto ba
	}
	bK = bG
bb:
	f7 = m.G1
	if f7 != 0 {
		goto bc
	}
	a6 = base.B2i32(0 < aC)
bd:
	f8 = m.G1
	if f8 == 0 {
		goto be
	}
	a7 = bH
bf:
	ga = m.G1
	dd = 0
	if base.B2i32(ga == dd)|base.B2i32(bK == dd) != 0 {
		goto bg
	}
bh:
	gc = m.G1
	if gc == 0 {
		goto bi
	}
	a8 = a7
bj:
	gd = m.G1
	if gd == 0 {
		goto bk
	}
	bL = aC
	bM = aD
	bN = a6
bl:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(bK == 1) != 0 {
		goto bm
	}
	dg = a8
bn:
	gi = m.G1
	if gi == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gt = m.G1
	if gt == 1 {
		x = aB
		y = c
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = p
		F = s
		G = 2
		goto a
	}
	bO = dm
	goto P
a8:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 24
	fT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(af)))
	fV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bH = fU
	aC = fV
	aD = fW
	bI = fX
	bJ = fY
	dc = fZ
	goto a9
s:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = dl
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = dk
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 24
	dm = 0
	goto r
ba:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	bK = f6
	goto bb
bc:
	a6 = dc
	goto bd
be:
	if a6 != 0 {
		a8 = bH
		goto bj
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[44]))
	a7 = f9
	goto bf
bg:
	de = 0
	m.StepsLeft = b - 1
	Fn4959(m, a7, 16846054, de)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		dh = a7
		di = aC
		dj = aD
		dk = a6
		dl = de
		goto s
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ge = *(*int32)(unsafe.Add(a, uint32(aD)))
	bL = aC - 1
	bM = aD + 4
	bN = ge
	goto bl
bm:
	m.StepsLeft = b - 1
	gg = Fn10932(m, bN, a8, bL, bM, bJ, bI)
	a = m.M
	b = m.StepsLeft
	df = 1
	gh = m.G1
	if gh == df {
		dh = a8
		di = bL
		dj = bM
		dk = bN
		dl = df
		goto s
	}
	dg = gg
	goto bn
bo:
	dm = dg
	goto r
S:
	bS = bP & -4
	iq = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(J))) = iq
	gw = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	bU = bQ | J
	bV = *(*int32)(unsafe.Add(a, uint32(K+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dq = gx & 2
	if dq == 0 {
		goto bp
	}
	dt = ah
	du = dq
bq:
	bX = dt - 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	if bT != 0 {
		bZ = a9
		b0 = bX
		b1 = bU
		b2 = du
		b3 = ah
		aj = bT
		b4 = bR
		b5 = p
		b6 = bV
		goto m
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	dv = bX
	dw = bU
	dx = gA
	dy = ah
	dz = bT
	dA = bV
	goto T
bp:
	dr = ah
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dr-4)))
	bW = gy & -4
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	gz = base.B2i32(ds&2 == 0)
	if ds&2 == 0 {
		dr = bW
		goto br
	}
	dt = bW
	du = gz
	goto bq
U:
	dB = aF & 128
	if dB == 0 {
		goto bs
	}
	gC = *(*int32)(unsafe.Add(a, uint32(K)))
	gD = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aH = gC + gD<<2
	v = u + 44
	dC = aE
	dD = ba
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 0
	if uint32(aH) <= uint32(v-16) {
		ak = Q
		al = v
		U = dC
		am = bb
		i = aH
		V = dD
		e = R
		h = S
		j = u
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ai&128 != 0 {
		goto bu
	}
	if v == 16 {
		ak = Q
		al = v
		U = ai
		am = bb
		i = aH
		V = aI
		e = R
		h = S
		j = u
		goto e
	}
	dF = v
	dG = ai
	dH = bb
	dI = aH
	dJ = aI
	goto V
bs:
	bZ = Q
	b0 = dB
	b1 = aE
	b2 = aF
	b3 = aG
	aj = aG
	b4 = R
	b5 = S
	b6 = u
	goto m
bu:
	dE = v + 28
	if ai&2048 != 0 {
		v = dE
		dC = ai
		dD = aI
		goto bt
	}
	ak = Q
	al = dE
	U = ai
	am = bb
	i = aH
	V = aI
	e = R
	h = S
	j = u
	goto e
W:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if gF&2 == 0 {
		goto bv
	}
	dM = aj
bw:
	T = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(dM-8)))
	if aJ == T {
		q = T
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	switch int32(uint32(gK)>>12)&31 - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
		q = T
	case 5:
		goto bz
	}
b:
	be = q
h:
	dP = be
	goto X
bv:
	b7 = aj
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b7-8)))
	if bc == 0 {
		goto i
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bc)))
	switch int32(uint32(gG)>>12)&31 - 1 {
	case 0:
		q = bc
		goto b
	default:
	case 5:
		goto bB
	}
i:
	gI = *(*int32)(unsafe.Add(a, uint32(b7-4)))
	b8 = gI & -4
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if gJ&2 == 0 {
		b7 = b8
		goto bA
	}
	dM = b8
	goto bw
bB:
	dK = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if gH&15 != 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	if dL != 0 {
		q = dL
		goto b
	}
	goto i
by:
	bd = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if bd == 0 {
		q = T
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bd)))
	switch int32(uint32(gN)>>12)&31 - 1 {
	case 0:
		goto bC
	default:
		q = T
		goto b
	case 5:
		goto bD
	}
bx:
	be = aJ
	goto h
bz:
	dN = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if gL&15 != 0 {
		q = T
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	be = gM
	goto h
bC:
	q = bd
	goto b
bD:
	dO = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if gO&15 != 0 {
		q = T
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	be = gP
	goto h
Y:
	b9 = 1
	m.StepsLeft = b - 1
	gR = Fn10686(m, ak, b9, 0, am, b9, bn)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == b9 {
		x = ak
		y = al
		z = U
		A = am
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 3
		goto a
	}
	f = gR
	goto Z
aa:
	aK = ak
	goto ab
ac:
	if aK != 0 {
		r = aK
		cg = al
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ca == 2 {
		r = aK
		cg = ca
		goto n
	}
	bf = f + 4
	bg = ca
	goto ad
ae:
	cb = 0
	gW = m.G1
	if gW == 2 {
		goto bE
	}
	an = bg
	dR = cb
bF:
	g3 = m.G1
	if g3 == 2 {
		goto bG
	}
	cc = cb
bH:
	ha = m.G1
	if ha == 0 {
		goto bI
	}
	bh = dR
	dT = cb
bJ:
	hb = m.G1
	if hb == 0 {
		goto bK
	}
	bi = bh
bL:
	hc = m.G1
	dU = 0
	if base.B2i32(hc == dU)|base.B2i32(cc == dU) != 0 {
		goto bM
	}
	cd = an
bN:
	hf = m.G1
	if hf == 0 {
		goto bO
	}
	aL = cd
	dV = bi
bP:
	hg = m.G1
	if hg == 0 {
		goto bQ
	}
	ce = dV
bR:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(cc == 1) != 0 {
		goto bS
	}
	dX = aL
bT:
	hl = m.G1
	if hl == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hv = m.G1
	if hv == 1 {
		x = bf
		y = bg
		z = U
		A = f
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 4
		goto a
	}
	W = cf
	goto af
bE:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 8
	g0 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	an = g1
	dR = g2
	goto bF
t:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = d0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = dY
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 8
	cf = 0
	goto j
bG:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cc = g9
	goto bH
bI:
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	bh = dS
	dT = dS & 32768
	goto bJ
bK:
	if dT != 0 {
		aL = an
		dV = bh
		goto bP
	}
	bi = int32(uint32(bh)>>16) & 15
	goto bL
bM:
	m.StepsLeft = b - 1
	hd = Fn5876(m, an, bi)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		dY = an
		dZ = bi
		d0 = 0
		goto t
	}
	cd = hd
	goto bN
bO:
	cf = cd
	goto j
bQ:
	hh = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	ce = hh
	goto bR
bS:
	m.StepsLeft = b - 1
	hj = Fn5876(m, aL, ce)
	a = m.M
	b = m.StepsLeft
	dW = 1
	hk = m.G1
	if hk == dW {
		dY = aL
		dZ = ce
		d0 = dW
		goto t
	}
	dX = hj
	goto bT
bU:
	cf = dX
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bf))) = W
	bj = base.B2i32(W == 0)
	goto ah
ai:
	if bj != 0 {
		goto f
	}
	if W&3 != 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5526(m, f, W)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		x = bj
		y = W
		z = U
		A = f
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 5
		goto a
	}
	goto f
al:
	hB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hB | 8388608
	goto am
an:
	hD = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(hD+16)))
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = w & 2147418113
	if aN == 858980353 {
		ao = r
		ap = aM
		aq = aN
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if aN == 1145307137 {
		ao = r
		ap = aM
		aq = aN
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if w&2 == 0 {
		goto bV
	}
	bk = aM
	X = aN
bW:
	if X == 858980353 {
		ao = r
		ap = bk
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if X == 1145307137 {
		ao = r
		ap = bk
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bk-4)))
	if ci == 0 {
		ao = r
		ap = ci
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	bl = ci
	cj = X
	ck = w
	goto ao
bV:
	d2 = aM
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d2-4)))
	ch = hE & -4
	d3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if d3&2 == 0 {
		d2 = ch
		goto bX
	}
	bk = ch
	X = d3 & 2147418113
	goto bW
ap:
	d4 = 0
	m.StepsLeft = b - 1
	hG = Fn10935(m, K, bl, aO, aP, aQ, d4, f, h, d4)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		x = r
		y = bl
		z = cj
		A = f
		B = i
		C = ck
		D = e
		E = h
		F = j
		G = 6
		goto a
	}
	d5 = hG
	goto aq
ar:
	m.G0 = J + 16
	m.StepsLeft = b
	return cl
as:
	ee = 2
	ef = 0
	hK = m.G1
	if hK == ee {
		goto bY
	}
	bm = 16846149
	cn = ee
	co = ef
bZ:
	hS = m.G1
	if hS == 2 {
		goto b0
	}
	cp = ef
b1:
	hZ = m.G1
	eg = 0
	if base.B2i32(hZ == eg)|base.B2i32(cp == eg) != 0 {
		goto b2
	}
	cq = bm
b3:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(cp == 1) != 0 {
		goto b4
	}
b5:
	h4 = m.G1
	if h4 == 0 {
		goto b6
	}
b7:
	ie = m.G1
	if ie == 1 {
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = 7
		goto a
	}
	goto at
bY:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 12
	hO = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(cm)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bm = hP
	cn = hQ
	co = hR
	goto bZ
u:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = ej
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ei
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = co
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto b7
b0:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	cp = hY
	goto b1
b2:
	m.StepsLeft = b - 1
	h0 = Fn11034(m, bm, cn, co)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		ei = bm
		ej = 0
		goto u
	}
	cq = h0
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5130(m, cq)
	a = m.M
	b = m.StepsLeft
	eh = 1
	h3 = m.G1
	if h3 == eh {
		ei = cq
		ej = eh
		goto u
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var k, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, c, U, l, i, d, a0, a1, a2, O, P int32
	var V, W, X, Y, Z, ch, ci, cj, ck, cl, cm, cn, o, co, a3, a4 int32
	var cp, cq, Q, aa, b, n, cr, a5, cs, a6, a7, ct, cu, p, cv, cw int32
	var cx, cy, ab, ac, ad, ae, cz, a8, cA, aC, aD, aE, aF, cB, cC, a9 int32
	var cD, ba, cE, bb, bc, af, ag, ah, ai, aj, s, t, u, v, cF, ak int32
	var cG, cH, e, cI, bd, al, aG, am, be, cJ, cK, cL, cM, w, cN, bf int32
	var bg, bh, cO, cP, cQ, bi, bj, bk, aH, cR, bl, bm, cS, bn, cT, bo int32
	var bp, cU, an, R, aI, ao, ap, cV, bq, cW, aq, ar, cX, cY, cZ, br int32
	var c0, bs, c1, c2, as, at, au, av, c3, aJ, c4, c5, c6, c7, c8, x int32
	var c9, da, db, dc, dd, de, aw, aK, aL, aM, aN, bt, df, dg, dh, di int32
	var dj, dk, dl, bu, dm, bv, q, bw, dn, do, aO, bx, by, ax, dp, bz int32
	var dq, dr, bA, r, ds, dt, du, dv, dw, dx, dy, dz, y, dA, dB, dC int32
	var bB, dD, bC, bD, bE, bF, aP, dE, bG, bH, dF, dG, bI, dH, dI, aQ int32
	var bJ, bK, bL, dJ, bM, bN, bO, dK, aR, aS, S, bP, T, bQ, dL, dM int32
	var dN, ay, aT, aU, aV, dO, dP, dQ, dR, dS, dT, az, dU, dV, dW, dX int32
	var aA, aW, aX, aY, dY, dZ, d0, d1, d2, d3, d4, d5, bR, bS, d6, d7 int32
	var bT, d8, d9, ea, eb, ec, ed, ee, aB, ef, eg, eh, bU, ei, aZ, ej int32
	var bV, ek, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var el, em, en, eo, ep, eq, h, er, es, et int32
	var j, bW, eu, ev, ew, ex, ey, ez int64
	k = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	c = l0
	U = l1
	l = l2
	i = l3
	d = l4
	a0 = k
	a1 = k
	a2 = k
	O = k
	P = k
	V = k
	W = k
	X = k
	Y = k
	Z = k
i:
	ch = m.G1
	if ch == 2 {
		goto j
	}
	o = k
k:
	co = m.G1
	if co == 0 {
		goto l
	}
	Q = U
	aa = a0
	b = a1
	n = a2
m:
	cr = m.G1
	if Q != 0 {
		goto n
	}
	a5 = 1
o:
	if a5 == 0 {
		aC = Q
		aD = aa
		aE = O
		aF = P
		goto c
	}
	cs = m.G1
	a6 = 0
	if base.B2i32(cs == a6)|base.B2i32(o == a6) != 0 {
		goto p
	}
	p = Q
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	ab = p
	ac = aa
	ad = O
	ae = P
s:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	aC = ab
	aD = ac
	aE = ad
	aF = ae
c:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	af = aC
	ag = aD
	ah = aE
	ai = aF
	aj = V
	s = W
	t = X
	u = Y
	v = Z
w:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	e = af
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	an = ag
	R = n
	aI = ah
	ao = ai
	ap = aj
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	aq = an
	ar = aI
C:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	as = aq
	at = R
	au = ar
	av = ao
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(o == 4) != 0 {
		goto H
	}
	bC = at
I:
	bD = as
	bE = au
	bF = av
	aP = bC
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	aR = l
	aS = i
	S = d
	bP = bD
	T = aP
	bQ = bE
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	ay = aS
	aT = bP
	aU = bQ
	aV = bF
N:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 5) != 0 {
		goto O
	}
	aZ = ay
P:
	ej = m.G1
	if ej == 0 {
		goto Q
	}
R:
	bV = aZ
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 60
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b2
	U = cg
	l = b3
	i = b4
	d = b5
	a0 = b6
	a1 = b7
	a2 = b8
	O = b9
	P = ca
	V = cb
	W = cc
	X = cd
	Y = ce
	Z = cf
	goto i
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = N
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = L
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 60
	m.StepsLeft = f
	return 0
j:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	o = cn
	goto k
l:
	a3 = m.G0
	a4 = a3 - 112
	m.G0 = a4
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Q = base.B2i32(cq == 4)
	aa = a3
	b = a4
	n = cp
	goto m
n:
	a5 = cr
	goto o
p:
	a7 = 1
	m.StepsLeft = f - 1
	ct = Fn11978(m, c, n, a7)
	a = m.M
	f = m.StepsLeft
	cu = m.G1
	if cu == a7 {
		z = Q
		A = l
		B = i
		C = d
		D = aa
		E = n
		F = O
		G = P
		H = V
		I = W
		J = X
		K = Y
		L = Z
		N = 0
		goto a
	}
	p = ct
	goto q
r:
	cw = base.B2i32(p == 0)
	if p == 0 {
		aC = p
		aD = cw
		aE = O
		aF = P
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cy = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ab = cy
	ac = c + 4
	ad = c + 276
	ae = cx
	goto s
t:
	m.StepsLeft = f - 1
	Fn11531(m, ac, ad, ae, ab, 295)
	a = m.M
	f = m.StepsLeft
	a8 = 1
	cA = m.G1
	if cA == a8 {
		z = ab
		A = l
		B = i
		C = d
		D = ac
		E = n
		F = ad
		G = ae
		H = V
		I = W
		J = X
		K = Y
		L = Z
		N = a8
		goto a
	}
	goto u
v:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	a9 = c + 28
	cD = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cD + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	bb = 32
	if cC == 134 {
		goto U
	}
	bc = 0
V:
	af = bc
	ag = ba
	ah = cE
	ai = b + 56
	aj = b + 48
	s = b + 40
	t = b + bb
	u = b + 24
	v = b + 16
	goto w
U:
	bc = bb
	goto V
x:
	ak = 0
	m.StepsLeft = f - 1
	cG = Fn11597(m, ah, ag, af, ai, ak, aj, ak, s, t, ak, u, v, ak)
	a = m.M
	f = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		z = af
		A = l
		B = i
		C = d
		D = ag
		E = n
		F = ah
		G = ai
		H = aj
		I = s
		J = t
		K = u
		L = v
		N = 2
		goto a
	}
	e = cG
	goto y
z:
	bd = 8
	al = *(*int32)(unsafe.Add(a, uint32(n+bd)))
	*(*int32)(unsafe.Add(a, uint32(e+bd))) = al
	aG = *(*int32)(unsafe.Add(a, uint32(d+32)))
	am = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if am != 0 {
		goto W
	}
	if aG != 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cM == 0 {
		goto Y
	}
	w = d + 16
b:
	if w == 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bg = w
	bh = cN
Z:
	cO = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bh + (cO - al)
	cP = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bj = cP
aa:
	bk = e + 20
	aH = 8
	cR = *(*int32)(unsafe.Add(a, uint32(l+aH)))
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(l+bl)))
	bW = 32
	*(*int64)(unsafe.Add(a, uint32(bk))) = base.I64_extend_i32_u(cR-bm)<<(uint(bW)%64) | base.I64_extend_i32_u(bm-bj)
	*(*int32)(unsafe.Add(a, uint32(e+16))) = n
	cS = *(*int32)(unsafe.Add(a, uint32(i+aH)))
	bn = *(*int32)(unsafe.Add(a, uint32(i+bl)))
	cT = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bo = bn - cT
	*(*int64)(unsafe.Add(a, uint32(e+32))) = base.I64_extend_i32_u(cS-bn)<<(uint(bW)%64) | base.I64_extend_i32_u(bo)
	eu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = eu
	bp = d + aH
	cU = *(*int32)(unsafe.Add(a, uint32(bp)))
	an = cU
	R = bp
	aI = bo
	ao = bk
	ap = al
	goto A
d:
	cQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cQ - (al + bi)
	bj = bi
	goto aa
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bf == 0 {
		goto d
	}
	bg = d
	bh = bf
	goto Z
W:
	if aG != 0 {
		goto ab
	}
ac:
	w = am + 8
	goto b
ab:
	be = d + 28
	cJ = *(*int32)(unsafe.Add(a, uint32(be)))
	cK = *(*int32)(unsafe.Add(a, uint32(am+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if uint32(cK+cL) < uint32(cJ+aG) {
		w = be
		goto b
	}
	goto ac
X:
	w = d + 28
	goto b
B:
	bq = 0
	if an == bq {
		bD = an
		bE = aI
		bF = ao
		aP = bq
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = c + 156
	ar = cW
	goto C
D:
	m.StepsLeft = f - 1
	Fn11574(m, aq, ar, R)
	a = m.M
	f = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		z = e
		A = l
		B = i
		C = d
		D = aq
		E = R
		F = ar
		G = ao
		H = ap
		I = s
		J = t
		K = u
		L = v
		N = 3
		goto a
	}
	goto E
F:
	br = c + 28
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ev = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ew
	as = bs
	at = b + 8
	au = c1
	av = c2
	goto G
H:
	aJ = 0
	c4 = m.G1
	if c4 == 2 {
		goto ad
	}
	aw = av
	aK = as
	aL = au
	aM = at
	aN = b
	bt = aJ
ae:
	df = m.G1
	if df == 2 {
		goto af
	}
	bu = aJ
ag:
	dm = m.G1
	if dm == 0 {
		goto ah
	}
	q = bt
	bw = aJ
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
ak:
	dp = m.G1
	bz = 0
	if base.B2i32(dp == bz)|base.B2i32(bu == bz) != 0 {
		goto al
	}
	bA = q
am:
	r = bA
an:
	ds = m.G1
	if ds == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dD = m.G1
	if dD == 1 {
		z = e
		A = l
		B = i
		C = d
		D = as
		E = at
		F = au
		G = av
		H = ap
		I = s
		J = t
		K = u
		L = v
		N = 4
		goto a
	}
	bC = bB
	goto I
ad:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 24
	c8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	da = *(*int32)(unsafe.Add(a, uint32(x)+8))
	db = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+20))
	de = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aw = c9
	aK = de
	aL = da
	aM = db
	aN = dc
	bt = dd
	goto ae
ap:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	bB = 0
	goto e
af:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bu = dl
	goto ag
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = bv
	bw = base.B2i32(bv == 0)
	goto ai
aj:
	if bw != 0 {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bx = do - aO
	by = q + aO
	ax = (-12 - by) & 3
	if uint32(bx) < uint32(ax) {
		goto f
	}
	if !(uint32(bx-ax) < 24) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = ax + aO + 24
		r = ax + (by + 12)
		goto an
	}
f:
	goto ak
al:
	m.StepsLeft = f - 1
	dq = Fn11465(m, aw, 24, 4)
	a = m.M
	f = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto ap
	}
	bA = dq
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aK
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aL)
	dt = 5
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dt)
	ex = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ey
	bB = r
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = aP
	bG = d + 28
	ez = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(e+52))) = ez
	bH = e + 68
	dF = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if dG == 23 {
		goto aq
	}
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(bK != 157)&base.B2i32(bK != 27) == 0 {
		goto as
	}
	bN = aQ
at:
	bO = c + 32
	dK = *(*int32)(unsafe.Add(a, uint32(bO)))
	aR = bO
	aS = base.B2i32(bJ != dK)
	S = bN
	bP = bH
	T = bJ
	bQ = bG
	goto L
aq:
	bI = e + 2
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	dI = dH | 4
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(dI)
	goto ar
as:
	bL = aQ - 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dJ == 64 {
		goto au
	}
	bM = aQ
av:
	bN = bM
	goto at
au:
	bM = bL
	goto av
M:
	if aS != 0 {
		goto aw
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if S == dM {
		dN = *(*int32)(unsafe.Add(a, uint32(c+40)))
		bV = dN
		goto S
	}
aw:
	ay = c + 4
	aT = c + 40
	aU = c + 364
	aV = S - T
	goto N
O:
	dP = m.G1
	if dP == 2 {
		goto ax
	}
	aA = ay
	aW = aU
	aX = T
	aY = aV
ay:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto az
	}
	bR = 0
aA:
	if base.B2i32(dY == 0)|base.B2i32(bR == 0) != 0 {
		goto aB
	}
	bT = aA
aC:
	d8 = m.G1
	if d8 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ei = m.G1
	if ei == 1 {
		z = e
		A = aR
		B = ay
		C = S
		D = aT
		E = T
		F = aU
		G = aV
		H = ap
		I = s
		J = t
		K = u
		L = v
		N = 5
		goto a
	}
	aZ = bU
	goto P
ax:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	dV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = dU
	aW = dV
	aX = dW
	aY = dX
	goto ay
aE:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bS
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aY
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bU = 0
	goto g
az:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bR = d5
	goto aA
aB:
	bS = 0
	m.StepsLeft = f - 1
	d6 = Fn11519(m, aA, aW, aX, aY, bS)
	a = m.M
	f = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aE
	}
	bT = d6
	goto aC
aD:
	bU = bT
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c+36))) = S
	*(*int32)(unsafe.Add(a, uint32(aR))) = T
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = bV
	m.G0 = b + 112
	m.StepsLeft = f
	return e
}
