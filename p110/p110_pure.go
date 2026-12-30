package p110

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p100"
	"math"
	"unsafe"
)

func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bu, bv, bw, bx, by, k, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var g, d, c, P, aC, aD, ai, q, r, bI, bJ, bK, bL, bM, bN, bO int32
	var l, bP, bQ, aE, bR, Q, n, bS, aF, aj, bT, bU, bV, bW, bX, R int32
	var bY, bZ, b0, b1, ak, S, aG, aH, b2, b3, b4, b5, b6, b7, b8, aI int32
	var b9, ca, al, aJ, am, an, cb, aK, aL, cc, cd, aM, ce, cf, cg, ch int32
	var ci, cj, ck, T, cl, cm, cn, aN, co, h, cp, s, cq, cr, G, cs int32
	var aO, ct, aP, cu, cv, cw, aQ, e, cx, cy, aR, aS, ao, i, j, cz int32
	var U, ap, aq, cA, cB, cC, aT, cD, aU, cE, ar, cF, cG, E, o, cH int32
	var aV, cI, cJ, f, cK, as, cL, V, W, cM, aW, cN, aX, cO, cP, cQ int32
	var cR, cS, aY, cT, cU, D, aZ, cV, cW, cX, cY, cZ, c0, c1, a0, c2 int32
	var c3, at, c4, c5, au, c6, a1, a2, c7, c8, a3, a4, c9, da, db, dc int32
	var dd, de, df, a5, dg, dh, di, a6, dj, X, dk, dl, a7, av, Y, dm int32
	var a8, dn, a9, ba, Z, aa, t, do, dp, dq, bb, ab, bc, bd, dr, ds int32
	var dt, du, be, aw, dv, dw, dx, bf, dy, bg, bh, bi, bj, bk, bl, dz int32
	var H, I, F, J, K, L, dA, dB, dC, ac, ad, N, ae, af, ag, dD int32
	var bm, dE, dF, dG, dH, dI, ax, dJ, dK, dL, O, ay, bn, dM, dN, dO int32
	var dP, dQ, dR, dS, az, dT, dU, ah, bo, dV, bp, bq, dW, dX, dY, dZ int32
	var aA, d0, br, d1, d2, bs, bt, d3, d4, d5, d6, d7, d8, aB, d9, ea int32
	var eb, ec, ed, u, v, w, x, y, z, A, B, ee, ef, eg, eh, ei int32
	var ej, p, ek, el, em int32
	C = 0
	bu = m.G1
	if bu == 2 {
		goto g
	}
	g = l0
	d = l1
	c = l2
	P = C
	aC = C
	aD = C
	ai = C
	q = C
	r = C
h:
	bI = m.G1
	if bI == 2 {
		goto i
	}
	l = C
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	Q = aC
	n = aD
l:
	bS = m.G1
	aF = 0
	if base.B2i32(bS == aF)|base.B2i32(l == aF) != 0 {
		goto m
	}
	h = ai
n:
	cp = m.G1
	if cp != 0 {
		goto o
	}
	s = base.B2i32(h == 0)
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	G = P
r:
	cs = m.G1
	if G != 0 {
		goto s
	}
	aO = 1
t:
	if aO != 0 {
		goto u
	}
	e = G
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	ao = s
	i = q
	j = r
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	aq = ao
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	aT = aq
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
	E = d
	o = aT
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	f = e
H:
	cK = m.G1
	if cK == 0 {
		goto I
	}
	V = E
	W = c
J:
	cM = m.G1
	if W != 0 {
		goto K
	}
	aW = 1
L:
	if aW != 0 {
		goto M
	}
	av = V
	Y = f
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	Z = av
	aa = W
	t = Y
P:
	do = m.G1
	dp = m.G1
	if dp != 0 {
		goto Q
	}
	if Z != 0 {
		bf = Z
		goto R
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = bb
	bc = base.B2i32(uint32(t) <= uint32(dq-bb))
S:
	if bc != 0 {
		goto T
	}
	bd = 1
U:
	if bd != 0 {
		goto V
	}
	aw = ab
W:
	dv = m.G1
	if dv == 0 {
		goto X
	}
Y:
	bf = aw
R:
	dy = m.G1
	if dy == 0 {
		goto Z
	}
aa:
	bg = bf
	bh = aa
	bi = t
	bj = o
	bk = i
	bl = j
ab:
	dz = m.G1
	if dz == 0 {
		goto ac
	}
	H = bg
	I = bh
	F = bi
	J = bj
	K = bk
	L = bl
b:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
ae:
	dC = m.G1
	if dC == 0 {
		goto af
	}
	ac = H
	ad = I
	N = F
	ae = J
	af = K
	ag = L
c:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 7) != 0 {
		goto ag
	}
ah:
	ed = m.G1
	if ed == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 36
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = bz
	d = bH
	c = bA
	P = bB
	aC = bC
	aD = bD
	ai = bE
	q = bF
	r = bG
	goto h
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = B
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = A
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 36
	m.StepsLeft = b
	return 0
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto j
k:
	bQ = m.G0
	aE = bQ - 16
	m.G0 = aE
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bR
	n = aE
	goto l
m:
	aj = 0
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	ak = c
	S = Q
	aG = aj
	aH = aj
ak:
	b2 = m.G1
	if b2 == 2 {
		goto al
	}
	aI = aj
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	am = aG
	an = aH
ao:
	cb = m.G1
	aK = 0
	if base.B2i32(cb == aK)|base.B2i32(aI == aK) != 0 {
		goto ap
	}
	aM = S
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	co = m.G1
	if co == 1 {
		u = d
		v = c
		w = P
		x = Q
		y = ai
		z = q
		A = r
		B = 0
		goto a
	}
	h = aN
	goto n
aj:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ak = bY
	S = bZ
	aG = b1
	aH = b0
	goto ak
as:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aL
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ak
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = am
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aN = 0
	goto d
al:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aI = b8
	goto am
an:
	ca = m.G0
	al = ca - 16
	m.G0 = al
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aJ
	am = aJ
	an = al
	goto ao
ap:
	aL = 0
	m.StepsLeft = b - 1
	cc = Fn10785(m, am, ak, S, aL)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto as
	}
	aM = cc
	goto aq
ar:
	m.G0 = an + 16
	aN = aM
	goto d
o:
	s = Q
	goto p
q:
	if s != 0 {
		bg = d
		bh = c
		bi = P
		bj = s
		bk = q
		bl = r
		goto ab
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = cr
	goto r
s:
	aO = cs
	goto t
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 1) != 0 {
		goto at
	}
au:
	cv = m.G1
	if cv != 0 {
		goto av
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = cw
aw:
	e = aQ
	goto v
at:
	m.StepsLeft = b - 1
	Fn229(m, d)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cu = m.G1
	if cu == aP {
		u = d
		v = c
		w = G
		x = s
		y = h
		z = q
		A = r
		B = aP
		goto a
	}
	goto au
av:
	aQ = G
	goto aw
w:
	if e == 0 {
		H = d
		I = c
		F = e
		J = s
		K = q
		L = r
		goto b
	}
	if e&3 != 0 {
		H = d
		I = c
		F = e
		J = s
		K = q
		L = r
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if cy&31 != 12 {
		H = d
		I = c
		F = e
		J = s
		K = q
		L = r
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = aR & -2
	ao = aS
	i = aR
	j = aS
	goto x
y:
	U = ao
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 17199632 {
		aT = U
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if ap != 0 {
		U = ap
		goto ax
	}
	aq = ap
	goto z
A:
	m.StepsLeft = b - 1
	Fn5019(m, j, 17199632)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		u = d
		v = c
		w = e
		x = aq
		y = h
		z = i
		A = j
		B = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aU = e + 20
	if i&1 == 0 {
		goto ay
	}
	ar = aU
az:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	E = cG
	o = ar
	goto F
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(aU)))
	ar = cE
	goto az
G:
	aV = 1
	m.StepsLeft = b - 1
	cI = Fn10772(m, c, E, aV, n)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aV {
		u = E
		v = c
		w = e
		x = o
		y = h
		z = i
		A = j
		B = 3
		goto a
	}
	f = cI
	goto H
I:
	if f == 0 {
		ac = E
		ad = c
		N = f
		ae = o
		af = i
		ag = j
		goto c
	}
	if f&3 != 0 {
		ac = E
		ad = c
		N = f
		ae = o
		af = i
		ag = j
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&31 != 5 {
		ac = as
		ad = c
		N = f
		ae = o
		af = i
		ag = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	cL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	V = as
	W = base.B2i32(cL == 0)
	goto J
K:
	aW = cM
	goto L
M:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 4) != 0 {
		goto aA
	}
	X = f
aB:
	dk = m.G1
	if dk != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	dl = *(*int32)(unsafe.Add(a, uint32(X)))
	a7 = dl
aD:
	av = a7
	Y = X
	goto N
aA:
	aX = 0
	cO = m.G1
	if cO == 2 {
		goto aE
	}
	D = f
	aZ = aX
aF:
	cV = m.G1
	if cV == 2 {
		goto aG
	}
	a0 = aX
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
	at = aZ
aJ:
	c4 = m.G1
	if c4 == 0 {
		goto aK
	}
	au = at
aL:
	c6 = m.G1
	a1 = 0
	if base.B2i32(c6 == a1)|base.B2i32(a0 == a1) != 0 {
		goto aM
	}
	a3 = D
aN:
	a4 = a3
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dj = m.G1
	if dj == 1 {
		u = V
		v = W
		w = f
		x = o
		y = h
		z = i
		A = j
		B = 4
		goto a
	}
	X = a6
	goto aB
aE:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	cU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	D = cT
	aZ = cU
	goto aF
aQ:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = D
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	a6 = 0
	goto e
aG:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a0 = c1
	goto aH
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	at = base.B2i32(c3&18432 == 2048)
	goto aJ
aK:
	if at != 0 {
		a4 = D
		goto aO
	}
	m.StepsLeft = b - 1
	c5 = Fn7518(m, D)
	a = m.M
	b = m.StepsLeft
	au = c5
	goto aL
aM:
	a2 = 1
	m.StepsLeft = b - 1
	c7 = Fn9419(m, au, D, a2)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == a2 {
		goto aQ
	}
	a3 = c7
	goto aN
aP:
	a6 = a4
	goto e
aC:
	a7 = V
	goto aD
O:
	a8 = Y + 16
	if av&8192 != 0 {
		goto aR
	}
	a9 = a8
aS:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = base.B2i32(ba == 0)
	aa = a9
	t = ba
	goto P
aR:
	dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dn
	goto aS
Q:
	ab = Z
	bc = o
	goto S
T:
	bd = do
	goto U
V:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 5) != 0 {
		goto aT
	}
aU:
	dt = m.G1
	if dt != 0 {
		goto aV
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	be = du
aW:
	aw = be
	goto W
aT:
	m.StepsLeft = b - 1
	Fn214(m, g, t)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		u = ab
		v = aa
		w = t
		x = o
		y = h
		z = i
		A = j
		B = 5
		goto a
	}
	goto aU
aV:
	be = ab
	goto aW
X:
	if t != 0 {
		goto aX
	}
aY:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t + dx
	goto Y
aX:
	dw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, dw+aw, aa, t)
	goto aY
Z:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	goto aa
ac:
	m.G0 = n + 16
	m.StepsLeft = b
	return base.B2i32(h != 0)
ad:
	m.StepsLeft = b - 1
	Fn5020(m, F, 16869803)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		u = H
		v = I
		w = F
		x = J
		y = h
		z = K
		A = L
		B = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bm = 0
	dE = m.G1
	if dE == 2 {
		goto aZ
	}
	O = N
	ay = 5
	bn = bm
a0:
	dM = m.G1
	if dM == 2 {
		goto a1
	}
	az = bm
a2:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto a3
	}
	ah = base.B2i32(O != 10)
a4:
	if ah != 0 {
		goto a5
	}
	bo = 1
a6:
	if bo != 0 {
		goto a7
	}
a8:
	dY = m.G1
	if dY == 0 {
		goto a9
	}
	aA = ah
ba:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(az == 1) != 0 {
		goto bb
	}
bc:
	d2 = m.G1
	if d2 == 0 {
		goto bd
	}
be:
	ec = m.G1
	if ec == 1 {
		u = ac
		v = ad
		w = N
		x = ae
		y = h
		z = af
		A = ag
		B = 7
		goto a
	}
	goto ah
aZ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	dK = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	O = dJ
	ay = dK
	bn = dL
	goto a0
f:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bt
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bs
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto be
a1:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	az = dS
	goto a2
a3:
	ah = bn
	goto a4
a5:
	bo = dT
	goto a6
a7:
	dV = m.G1
	bp = 0
	if base.B2i32(dV == bp)|base.B2i32(az == bp) != 0 {
		goto bf
	}
bg:
	dX = m.G1
	if dX == 0 {
		goto bh
	}
	goto a8
bf:
	bq = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891836, bq)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bs = ah
		bt = bq
		goto f
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	dZ = Fn5023(m, O)
	a = m.M
	b = m.StepsLeft
	aA = dZ
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5022(m, O, aA, ay)
	a = m.M
	b = m.StepsLeft
	br = 1
	d1 = m.G1
	if d1 == br {
		bs = aA
		bt = br
		goto f
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	a9 = Fn10772(m, i, 60, al, I)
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
	aa = 20086792
ab:
	bT = *(*float64)(unsafe.Add(a, uint32(aa)))
	J = aa
	p = bT
	goto b
aa:
	aa = 20086784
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
	bV = *(*float64)(unsafe.Add(a, _consts[2]))
	an = s
	aE = bV
	goto v
ac:
	bU = *(*float64)(unsafe.Add(a, _consts[3]))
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
	bf = Fn498(m, g, q, D, h, E, l, f+28, r)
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
	Fn457(m, K, j, F)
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
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bp = Fn10772(m, c, L, aw, f)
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
	Fn453(m, i, W, Q, k)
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
	Fn453(m, i, X, S, k)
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
	bE = Fn498(m, bD, ae, D, X, E, af, F, r)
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
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cl, cm, cn, co, cp, s, cq, cr, cs, ct, cu, cv, cw, d, z int32
	var c, aZ, a0, f, r, cx, cy, cz, cA, cB, cC, cD, g, cE, cF, a1 int32
	var e, ak, cG, cH, al, cI, a2, am, an, cJ, a3, a4, cK, cL, cM, cN int32
	var cO, ao, cP, cQ, cR, I, ap, aq, cS, cT, cU, cV, cW, cX, cY, ar int32
	var cZ, a5, c0, c1, as, c2, a6, c3, c4, a7, a8, c5, c6, c7, c8, c9 int32
	var da, at, db, dc, dd, de, df, a9, au, dg, ba, av, dh, J, di, aw int32
	var dj, dk, dl, dm, dn, bb, do, dp, K, bc, dq, dr, ds, dt, du, dv int32
	var dw, bd, dx, be, t, bf, dy, dz, dA, bg, dB, dC, ax, dD, bh, dE int32
	var dF, dG, dH, dI, dJ, dK, bi, dL, dM, dN, bj, bk, dO, bl, dP, bm int32
	var L, N, dQ, ay, dR, dS, dT, dU, dV, bn, dW, dX, O, bo, dY, dZ int32
	var d0, d1, d2, d3, d4, bp, d5, bq, u, br, d6, d7, d8, bs, d9, ea int32
	var az, eb, bt, ec, ed, ee, ef, eg, eh, ei, bu, ej, ek, el, bv, em int32
	var bw, en, eo, P, ep, bx, eq, er, es, et, eu, by, ev, ew, Q, bz int32
	var ex, aA, ey, ez, eA, eB, eC, eD, eE, eF, bA, eG, eH, aB, eI, bB int32
	var eJ, eK, aC, eL, eM, eN, eO, eP, eQ, bC, eR, eS, eT, bD, eU, w int32
	var eV, eW, A, eX, eY, R, bE, eZ, e0, bF, e1, S, B, p, q, e2 int32
	var e3, T, e4, U, e5, bG, V, e6, aD, x, bH, bI, bJ, bK, aE, bL int32
	var bM, bN, aF, bO, bP, e7, C, bQ, W, e8, bR, e9, fa, fb, fc, fd int32
	var bS, fe, ff, X, bT, fg, aG, fh, fi, fj, fk, fl, fm, fn, fo, bU int32
	var fp, fq, aH, fr, bV, fs, ft, aI, fu, fv, fw, fx, fy, fz, bW, fA int32
	var fB, fC, bX, fD, aJ, fE, bY, D, fF, fG, Y, fH, bZ, fI, fJ, fK int32
	var fL, fM, b0, fN, fO, Z, b1, fP, aK, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, b2, fY, fZ, aL, f0, b3, f1, f2, aM, f3, f4, f5, f6, f7, f8 int32
	var b4, f9, ga, gb, b5, gc, E, gd, ge, gf, b6, gg, gh, aa, ab, gi int32
	var gj, gk, b7, gl, aN, b8, gm, b9, ca, gn, cb, gp, cc, cd, ce, F int32
	var G, H, aO, gq, cf, gr, gs, gt, gu, gv, gw, gx, cg, gy, gz, gA int32
	var gB, gC, gD, gE, ch, gF, gG, ac, gH, ci, gI, gJ, aP, gK, gL, gM int32
	var gN, gO, gP, cj, gQ, gR, gS, gT, gU, ck, gV, ad, gW, gX, gY, aQ int32
	var gZ, aR, ae, af, ag, ah, ai, g0, g1, aj, g2, g3, g4, aS, aT, aU int32
	var aV, aW, aX, g5, g6, aY, g7, g8, g9, h, i, j, k, l, n, o int32
	var ha, hb, hc, hd, he, hf, v, hg, hh, hi int32
	y = 0
	cl = m.G1
	if cl == 2 {
		goto r
	}
	d = l0
	z = l1
	c = l2
	aZ = y
	a0 = y
	f = y
	r = y
s:
	cx = m.G1
	if cx == 2 {
		goto t
	}
	g = y
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	e = aZ
	ak = a0
w:
	cG = m.G1
	if cG|ak == 0 {
		goto x
	}
	am = z
	an = ak
y:
	cJ = m.G1
	a3 = 0
	if base.B2i32(cJ == a3)|base.B2i32(g == a3) != 0 {
		goto z
	}
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	a9 = am
	au = an
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	ba = a9
	av = au
E:
	dh = m.G1
	if dh != 0 {
		goto F
	}
	J = e + 12
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	bl = J
I:
	dP = m.G1
	if dP != 0 {
		goto J
	}
	bm = e + 8
K:
	L = av
	N = bm
L:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	bw = N
N:
	en = m.G1
	if en == 0 {
		goto O
	}
	P = bw
P:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	w = P
R:
	eV = m.G1
	if eV == 0 {
		goto S
	}
	A = L
T:
	eX = m.G1
	if eX == 0 {
		goto U
	}
	S = d
	B = w
	p = A
	q = r
V:
	e2 = m.G1
	if e2 == 0 {
		goto W
	}
	W = S
X:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	aJ = B
Z:
	fE = m.G1
	if fE == 0 {
		F = W
		G = aJ
		H = c
		aO = f
		goto aa
	}
	bY = W
	D = aJ
ab:
	fF = m.G1
	if fF == 0 {
		goto ac
	}
	Y = bY
ad:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	E = Y
af:
	gd = m.G1
	if gd == 0 {
		goto ag
	}
	aa = E
	ab = D
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	b7 = ab
aj:
	gl = m.G1
	if gl == 0 {
		goto ak
	}
	cc = aa
	cd = c
	ce = f
al:
	F = cc
	G = b7
	H = cd
	aO = ce
aa:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	ad = aO
an:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(g == 8) != 0 {
		goto ao
	}
	aQ = F
ap:
	gZ = m.G1
	if gZ == 0 {
		goto aq
	}
	aR = aQ
	ae = G
	af = H
	ag = p
	ah = ad
	ai = q
d:
	g0 = m.G1
	if g0 == 0 {
		goto ar
	}
	aj = aR
as:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 9) != 0 {
		goto at
	}
au:
	g4 = m.G1
	if g4 == 0 {
		goto av
	}
	aS = aj
	aT = ae
	aU = af
	aV = ag
	aW = ah
	aX = ai
e:
	g5 = m.G1
	if g5 == 0 {
		goto aw
	}
	aY = aS
ax:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 10) != 0 {
		goto ay
	}
az:
	g9 = m.G1
	if g9 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cq
	z = cw
	c = cr
	aZ = cs
	a0 = ct
	f = cu
	r = cv
	goto s
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = o
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 28
	m.StepsLeft = b
	return 0
t:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	g = cD
	goto u
v:
	cF = m.G0
	a1 = cF - 16
	m.G0 = a1
	e = a1
	ak = base.B2i32(d <= 0)
	goto w
x:
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cH
	al = base.B2i32(d == 1)
	if d == 1 {
		a9 = z
		au = al
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cI
	a2 = base.B2i32(d == 2)
	if d == 2 {
		ba = a2
		av = al
		goto E
	}
	am = a2
	an = al
	goto y
z:
	a4 = 2
	cK = m.G1
	if cK == a4 {
		goto aB
	}
	I = d
	ap = 1
	aq = a4
aC:
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	ar = 0
aE:
	cZ = m.G1
	a5 = 0
	if base.B2i32(cZ == a5)|base.B2i32(ar == a5) != 0 {
		goto aF
	}
	as = I
aG:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ar == 1) != 0 {
		goto aH
	}
aI:
	c4 = m.G1
	if c4 == 0 {
		goto aJ
	}
aK:
	de = m.G1
	if de == 1 {
		h = d
		i = am
		j = c
		k = an
		l = f
		n = r
		o = 0
		goto a
	}
	goto A
aB:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	I = cP
	ap = cQ
	aq = cR
	goto aC
f:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = a8
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a7
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	goto aK
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	ar = cY
	goto aE
aF:
	m.StepsLeft = b - 1
	c0 = Fn10738(m, I, ap, aq)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		a7 = I
		a8 = 0
		goto f
	}
	as = c0
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5150(m, as)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c3 = m.G1
	if c3 == a6 {
		a7 = as
		a8 = a6
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	L = au
	N = e + 12
	goto L
F:
	J = ba
	goto G
H:
	aw = 0
	dj = m.G1
	if dj == 2 {
		goto aL
	}
	K = J
	bc = aw
aM:
	dq = m.G1
	if dq == 2 {
		goto aN
	}
	bd = aw
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
	t = bc
	bf = aw
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
aS:
	dA = m.G1
	bg = 0
	if base.B2i32(dA == bg)|base.B2i32(bd == bg) != 0 {
		goto aT
	}
	ax = t
aU:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
aW:
	bh = ax
aX:
	dE = m.G1
	if dE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = 1
	dO = m.G1
	if dO == bk {
		h = d
		i = J
		j = c
		k = av
		l = f
		n = r
		o = bk
		goto a
	}
	bl = bj
	goto I
aL:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bb)))
	dp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	K = do
	bc = dp
	goto aM
aZ:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = K
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = t
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	bj = 0
	goto g
aN:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bd = dw
	goto aO
aP:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	t = be
	bf = base.B2i32(be == 0)
	goto aQ
aR:
	if bf != 0 {
		goto h
	}
	if t&3 != 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	if dz&31 == 5 {
		bh = t
		goto aX
	}
h:
	goto aS
aT:
	m.StepsLeft = b - 1
	dB = Fn7561(m, t, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aZ
	}
	ax = dB
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(K))) = ax
	goto aW
aY:
	bj = bh
	goto g
J:
	bm = bl
	goto K
M:
	ay = 0
	dR = m.G1
	if dR == 2 {
		goto a0
	}
	O = N
	bo = ay
a1:
	dY = m.G1
	if dY == 2 {
		goto a2
	}
	bp = ay
a3:
	d5 = m.G1
	if d5 == 0 {
		goto a4
	}
	u = bo
	br = ay
a5:
	d6 = m.G1
	if d6 == 0 {
		goto a6
	}
a7:
	d8 = m.G1
	bs = 0
	if base.B2i32(d8 == bs)|base.B2i32(bp == bs) != 0 {
		goto a8
	}
	az = u
a9:
	eb = m.G1
	if eb == 0 {
		goto ba
	}
bb:
	bt = az
bc:
	ec = m.G1
	if ec == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		h = d
		i = N
		j = c
		k = L
		l = f
		n = r
		o = 2
		goto a
	}
	bw = bv
	goto N
a0:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bn)))
	dX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	O = dW
	bo = dX
	goto a1
be:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = O
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = u
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	bv = 0
	goto i
a2:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bp = d4
	goto a3
a4:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	u = bq
	br = base.B2i32(bq == 0)
	goto a5
a6:
	if br != 0 {
		goto j
	}
	if u&3 != 0 {
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if d7&31 == 5 {
		bt = u
		goto bc
	}
j:
	goto a7
a8:
	m.StepsLeft = b - 1
	d9 = Fn7561(m, u, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto be
	}
	az = d9
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	goto bb
bd:
	bv = bt
	goto i
O:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = eo
	goto P
Q:
	bx = 0
	eq = m.G1
	if eq == 2 {
		goto bf
	}
	Q = P
	bz = bx
bg:
	ex = m.G1
	if ex != 0 {
		goto bh
	}
	aA = 0
bi:
	ey = m.G1
	ez = m.G1
	if ez == 2 {
		goto bj
	}
	bA = bx
bk:
	if base.B2i32(ey == 0)|base.B2i32(bA == 0) != 0 {
		goto bl
	}
	aB = Q
bm:
	eI = m.G1
	if eI == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eU = m.G1
	if eU == 1 {
		h = d
		i = P
		j = c
		k = L
		l = f
		n = r
		o = 3
		goto a
	}
	w = bD
	goto R
bo:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = Q
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aA
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	bD = 0
	goto k
bf:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(by)))
	ew = *(*int32)(unsafe.Add(a, uint32(by)+4))
	Q = ev
	bz = ew
	goto bg
bh:
	aA = bz
	goto bi
bj:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bA = eF
	goto bk
bl:
	m.StepsLeft = b - 1
	eG = Fn4504(m, Q)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bo
	}
	aB = eG
	goto bm
bn:
	if aB < 0 {
		aC = aA
		goto l
	}
	bB = aB & 16777215
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if eJ <= bB {
		aC = 0
		goto l
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bB<<4)+uint32(_consts[6])))
	aC = eK
l:
	bD = aC
	goto k
S:
	eW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	A = base.B2i32(eW != 1)
	goto T
U:
	if A != 0 {
		aR = d
		ae = w
		af = c
		ag = A
		ah = f
		ai = r
		goto d
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(w+71))))
	if eY&1 != 0 {
		aR = d
		ae = w
		af = c
		ag = A
		ah = f
		ai = r
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = R + 16
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if eZ&32 != 0 {
		goto bp
	}
	bF = bE
bq:
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = base.B2i32(d != 1)
	B = R
	p = bF
	q = e1
	goto V
bp:
	e0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = e0
	goto bq
W:
	if S != 0 {
		bY = S
		D = B
		goto ab
	}
	if c&3 == 0 {
		x = c
		goto b
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e3 == 0 {
		goto br
	}
	T = c + 1
	if T&3 == 0 {
		x = T
		goto b
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if e4 == 0 {
		C = T
		goto c
	}
	U = c + 2
	if U&3 == 0 {
		x = U
		goto b
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if e5 == 0 {
		C = U
		goto c
	}
	bG = 3
	V = c + bG
	if V&bG == 0 {
		x = V
		goto b
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if e6 == 0 {
		C = V
		goto c
	}
	aD = c + 4
	if aD&3 != 0 {
		C = aD
		goto c
	}
	x = aD
b:
	bH = x - 5
	bI = x - 4
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	aE = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(aE)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = aE
		goto bs
	}
	bN = bK
	aF = aE
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e7 != 0 {
		bN = bP
		aF = aF + bO
		goto bt
	}
	C = bP
c:
	bQ = C - c
bu:
	W = bQ
	goto X
br:
	bQ = 0
	goto bu
Y:
	bR = 0
	e9 = m.G1
	if e9 == 2 {
		goto bv
	}
	X = B
	bT = bR
bw:
	fg = m.G1
	if fg != 0 {
		goto bx
	}
	aG = 0
by:
	fh = m.G1
	fi = m.G1
	if fi == 2 {
		goto bz
	}
	bU = bR
bA:
	if base.B2i32(fh == 0)|base.B2i32(bU == 0) != 0 {
		goto bB
	}
	aH = X
bC:
	fr = m.G1
	if fr == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		h = W
		i = B
		j = c
		k = p
		l = f
		n = q
		o = 4
		goto a
	}
	aJ = bX
	goto Z
bE:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = X
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aG
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	bX = 0
	goto m
bv:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bS)))
	ff = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	X = fe
	bT = ff
	goto bw
bx:
	aG = bT
	goto by
bz:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bU = fo
	goto bA
bB:
	m.StepsLeft = b - 1
	fp = Fn4504(m, X)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bE
	}
	aH = fp
	goto bC
bD:
	if aH < 0 {
		aI = aG
		goto n
	}
	bV = aH & 16777215
	fs = *(*int32)(unsafe.Add(a, _consts[5]))
	if fs <= bV {
		aI = 0
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bV<<4)+uint32(_consts[6])))
	aI = ft
n:
	bX = aI
	goto m
ac:
	fG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = fG
	goto ad
ae:
	bZ = 0
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	Z = Y
	b1 = bZ
bG:
	fP = m.G1
	if fP != 0 {
		goto bH
	}
	aK = 0
bI:
	fQ = m.G1
	fR = m.G1
	if fR == 2 {
		goto bJ
	}
	b2 = bZ
bK:
	if base.B2i32(fQ == 0)|base.B2i32(b2 == 0) != 0 {
		goto bL
	}
	aL = Z
bM:
	f0 = m.G1
	if f0 == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gc = m.G1
	if gc == 1 {
		h = Y
		i = D
		j = c
		k = p
		l = f
		n = q
		o = 5
		goto a
	}
	E = b5
	goto af
bO:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = Z
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aK
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	b5 = 0
	goto o
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(b0)))
	fO = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	Z = fN
	b1 = fO
	goto bG
bH:
	aK = b1
	goto bI
bJ:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	b2 = fX
	goto bK
bL:
	m.StepsLeft = b - 1
	fY = Fn4504(m, Z)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bO
	}
	aL = fY
	goto bM
bN:
	if aL < 0 {
		aM = aK
		goto p
	}
	b3 = aL & 16777215
	f1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if f1 <= b3 {
		aM = 0
		goto p
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b3<<4)+uint32(_consts[6])))
	aM = f2
p:
	b5 = aM
	goto o
ag:
	ge = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ge != 1 {
		aS = E
		aT = D
		aU = c
		aV = p
		aW = f
		aX = q
		goto e
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(E+71))))
	b6 = gf & 1
	if b6 != 0 {
		aS = b6
		aT = D
		aU = c
		aV = p
		aW = f
		aX = q
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = gh
	ab = gg
	goto ah
ai:
	m.StepsLeft = b - 1
	gj = Fn4541(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		h = aa
		i = ab
		j = c
		k = p
		l = f
		n = q
		o = 6
		goto a
	}
	b7 = gj
	goto aj
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b8 = aN + 16
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	b9 = 0
	ca = base.B2i32(gm&32 == b9)
	if ca == b9 {
		goto bP
	}
	cb = b8
bQ:
	gp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	cc = gp
	cd = cb
	ce = ca
	goto al
bP:
	gn = *(*int32)(unsafe.Add(a, uint32(b8)))
	cb = gn
	goto bQ
am:
	cf = 0
	gr = m.G1
	if gr == 2 {
		goto bR
	}
	cg = cf
bS:
	gy = m.G1
	if gy == 2 {
		goto bT
	}
	ch = cf
bU:
	gF = m.G1
	if gF == 0 {
		goto bV
	}
	ac = cg
bW:
	gH = m.G1
	ci = 0
	if base.B2i32(gH == ci)|base.B2i32(ch == ci) != 0 {
		goto bX
	}
	aP = ac
bY:
	gK = m.G1
	if gK == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gV = m.G1
	if gV == 1 {
		h = F
		i = G
		j = H
		k = p
		l = aO
		n = q
		o = 7
		goto a
	}
	ad = ck
	goto an
bR:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cg = gx
	goto bS
b0:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + cj
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = ac
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + cj
	ck = 0
	goto q
bT:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ch = gE
	goto bU
bV:
	gG = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = gG
	goto bW
bX:
	m.StepsLeft = b - 1
	gI = Fn5542(m, ac, 8, 40)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto b0
	}
	aP = gI
	goto bY
bZ:
	*(*int64)(unsafe.Add(a, uint32(aP+12))) = 2
	ck = aP
	goto q
ao:
	m.StepsLeft = b - 1
	gX = Fn570(m, p, q, H, F, ad, G)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		h = F
		i = G
		j = H
		k = p
		l = ad
		n = q
		o = 8
		goto a
	}
	aQ = gX
	goto ap
aq:
	m.G0 = e + 16
	m.StepsLeft = b
	return aQ
ar:
	g1 = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = g1
	goto as
at:
	m.StepsLeft = b - 1
	Fn4979(m, aj, 16863071, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		h = aj
		i = ae
		j = af
		k = ag
		l = ah
		n = ai
		o = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	g6 = *(*int32)(unsafe.Add(a, _consts[8]))
	aY = g6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4979(m, aY, 16863021, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		h = aY
		i = aT
		j = aU
		k = aV
		l = aW
		n = aX
		o = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, bd, be, bf, bg, bh, g, bi, bj, bk, bl, bm, bn, bo, b, d int32
	var e, aE, aF, aG, w, bp, bq, br, bs, bt, bu, bv, h, bw, bx, aH int32
	var aa, i, by, D, bz, ab, x, bA, ac, aI, bB, bC, ad, aJ, bD, bE int32
	var ae, aK, bF, bG, aL, E, bH, af, F, aM, bI, bJ, aN, bK, bL, G int32
	var k, bM, aO, aP, bN, bO, ag, bP, H, bQ, aQ, bR, ah, bS, aR, bT int32
	var bU, aS, ai, aj, ak, al, bV, I, am, y, l, an, bW, aT, bX, bY int32
	var bZ, b0, b1, J, b2, b3, b4, b5, K, ao, ap, aU, b6, b7, b8, b9 int32
	var ca, cb, cc, aV, cd, ce, aq, cf, aW, cg, ch, aX, ci, cj, ck, cl int32
	var cm, cn, co, L, cp, cq, cr, aY, aZ, cs, ar, ct, cu, cv, N, O int32
	var P, cw, a0, cx, cy, a1, cz, cA, cB, z, f, a2, a3, Q, cC, cD int32
	var A, B, cE, a4, R, cF, a5, cG, cH, as, cI, cJ, cK, at, au, av int32
	var cL, n, S, C, aw, cM, a6, cN, cO, cP, cQ, cR, T, cS, cT, cU int32
	var cV, U, ax, ay, a7, cW, cX, cY, cZ, c0, c1, c2, a8, c3, c4, az int32
	var c5, a9, c6, c7, ba, c8, c9, da, db, dc, dd, de, V, df, dg, dh int32
	var bb, di, aA, dj, dk, dl, W, X, dm, bc, dn, do, dp, dq, dr, Y int32
	var aB, aC, Z, ds, dt, aD, du, dv, dw, dx, o, p, q, r, s, t int32
	var u, dy, dz, dA, dB, dC, dD, j, dE, dF, dG int32
	_, _ = dn, dv
	v = 0
	bd = m.G1
	if bd == 2 {
		goto k
	}
	b = l0
	d = l1
	e = l2
	aE = v
	aF = v
	aG = v
	w = v
l:
	bp = m.G1
	if bp == 2 {
		goto m
	}
	h = v
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	aa = aF
	i = aG
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	G = aE
	k = aa
r:
	bM = m.G1
	aO = 0
	if base.B2i32(bM == aO)|base.B2i32(h == aO) != 0 {
		goto s
	}
	ag = G
t:
	bP = m.G1
	if bP != 0 {
		goto u
	}
	H = base.B2i32(ag == 0)
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	I = d
	am = e
	y = H
	l = k
	an = w
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ar = I
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	N = ar
	O = am
	P = an
B:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	a1 = N
D:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	z = a1
	f = O
	a2 = y
	a3 = l
	Q = P
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	A = a2
	B = a3
H:
	cE = m.G1
	if cE == 0 {
		goto I
	}
	n = z
	S = f
	C = A
	aw = B
J:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	aA = S
L:
	dj = m.G1
	if dj == 0 {
		goto M
	}
	W = aA
	X = aw
N:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	Y = n
	aB = W
	aC = C
	Z = X
d:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	aD = b
S:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
a:
	dx = m.G1
	if dx == 0 {
		goto U
	}
V:
	m.StepsLeft = c
	return
k:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = bi
	d = bo
	e = bj
	aE = bl
	aF = bk
	aG = bm
	w = bn
	goto l
b:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = u
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 28
	m.StepsLeft = c
	return
m:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	h = bv
	goto n
o:
	bx = m.G0
	aH = bx - 32
	m.G0 = aH
	aa = base.B2i32(d == 3889)
	i = aH
	goto p
q:
	if aa != 0 {
		goto a
	}
	if uint32(d) < 175 {
		goto c
	}
	if d&14 != 0 {
		goto c
	}
	D = 0
	bz = m.G0
	ab = bz - 16
	if 174 < uint32(d) {
		goto W
	}
	x = d
X:
	if x == 0 {
		af = D
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bA) <= uint32(x) {
		af = D
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	aI = ac + 20
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if bB&1 == 0 {
		goto Y
	}
	ad = aI
Z:
	aJ = int32(uint32(x) >> 9)
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bD) <= uint32(aJ) {
		E = D
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bE+aJ<<2)))
	if ae == 0 {
		E = D
		goto f
	}
	aK = ae + 20
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if bF&1 == 0 {
		goto aa
	}
	aL = aK
ab:
	E = aL + x&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	if E == 0 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E+4)))
	af = bH
e:
	F = af
ad:
	if F == 0 {
		goto c
	}
	aM = F + 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bI&32 != 0 {
		goto ae
	}
	aN = aM
af:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bK == 95 {
		goto a
	}
c:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	G = bL
	k = 0
	goto r
W:
	x = int32(uint32(d) >> 4)
	goto X
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(aI)))
	ad = bC
	goto Z
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bG
	goto ab
ac:
	F = 0
	goto ad
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bJ
	goto af
s:
	aP = 0
	m.StepsLeft = c - 1
	bN = Fn9322(m, G, d, aP)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = b
		p = d
		q = e
		r = G
		s = k
		t = w
		u = aP
		goto b
	}
	ag = bN
	goto t
u:
	H = ag
	goto v
w:
	if H != 0 {
		z = d
		f = e
		a2 = H
		a3 = k
		Q = w
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ != bR {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah != aQ {
		ai = e
		aj = 0
		ak = k
		al = ah
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS + aR
	ai = aS
	aj = bS
	ak = bU
	al = ah
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	I = bV
	am = ai
	y = aj
	l = ak
	an = al
	goto x
ag:
	ai = e
	aj = 0
	ak = k
	al = w
	goto g
y:
	aT = 0
	bX = m.G1
	if bX == 2 {
		goto ah
	}
	K = 16879741
	ao = 24
	ap = I
	aU = aT
ai:
	b6 = m.G1
	if b6 == 2 {
		goto aj
	}
	aV = aT
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	aq = aU
am:
	cf = m.G1
	aW = 0
	if base.B2i32(cf == aW)|base.B2i32(aV == aW) != 0 {
		goto an
	}
	aX = K
ao:
	ci = m.G1
	if ci == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = 1
	cs = m.G1
	if cs == aZ {
		o = b
		p = I
		q = am
		r = y
		s = l
		t = an
		u = aZ
		goto b
	}
	ar = aY
	goto z
ah:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = b2
	ao = b3
	ap = b4
	aU = b5
	goto ai
aq:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aq
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aY = 0
	goto h
aj:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aV = cc
	goto ak
al:
	ce = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = ce
	goto am
an:
	m.StepsLeft = c - 1
	cg = Fn9412(m, aq, K, ao, ap)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aq
	}
	aX = cg
	goto ao
ap:
	aY = aX
	goto h
A:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ar
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	N = cv
	O = cu
	P = i + 16
	goto B
C:
	a0 = 1
	m.StepsLeft = c - 1
	cx = Fn10772(m, O, N, a0, P)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == a0 {
		o = b
		p = N
		q = O
		r = y
		s = l
		t = P
		u = 2
		goto b
	}
	a1 = cx
	goto D
E:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	cB = cA | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(cB)
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	goto a
G:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	A = base.B2i32(z == 0)
	B = cD
	goto H
I:
	if A != 0 {
		Y = z
		aB = f
		aC = A
		Z = B
		goto d
	}
	if B&268435456 == 0 {
		Y = z
		aB = f
		aC = A
		Z = B
		goto d
	}
	a4 = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != cF {
		goto ar
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cG = base.B2i32(a5 != R)
	if a5 != R {
		at = a4
		au = 0
		av = cG
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as + cK
	at = cJ
	au = cH
	av = as
i:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	n = at
	S = cL
	C = au
	aw = av
	goto J
ar:
	at = a4
	au = 0
	av = R
	goto i
K:
	a6 = 0
	cN = m.G1
	if cN == 2 {
		goto as
	}
	U = 16838707
	ax = 39
	ay = S
	a7 = a6
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	a8 = a6
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	az = a7
ax:
	c5 = m.G1
	a9 = 0
	if base.B2i32(c5 == a9)|base.B2i32(a8 == a9) != 0 {
		goto ay
	}
	ba = U
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	di = m.G1
	if di == 1 {
		o = b
		p = n
		q = S
		r = C
		s = aw
		t = Q
		u = 3
		goto b
	}
	aA = bb
	goto L
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cS
	ax = cT
	ay = cU
	a7 = cV
	goto at
aB:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	bb = 0
	goto j
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a8 = c2
	goto av
aw:
	c4 = *(*int32)(unsafe.Add(a, _consts[11]))
	az = c4
	goto ax
ay:
	m.StepsLeft = c - 1
	c6 = Fn9412(m, az, U, ax, ay)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aB
	}
	ba = c6
	goto az
aA:
	bb = ba
	goto j
M:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	dl = *(*int32)(unsafe.Add(a, _consts[12]))
	W = dl
	X = dk
	goto N
O:
	bc = 1
	m.StepsLeft = c - 1
	dn = Fn10772(m, X, W, bc, i)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == bc {
		o = b
		p = n
		q = W
		r = C
		s = X
		t = Q
		u = 4
		goto b
	}
	goto P
Q:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	dr = dq | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(dr)
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z | 536870912
	dt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aD = dt
	goto S
T:
	m.StepsLeft = c - 1
	dv = Fn9325(m, aD, Y, 0)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = aD
		p = Y
		q = aB
		r = aC
		s = Z
		t = Q
		u = 5
		goto b
	}
	goto a
U:
	m.G0 = i + 32
	goto V
}
func Fn1763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a8 = base.B2i32(J == 19316216)
	if J == 19316216 {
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
	Fn5019(m, U, 19316216)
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
	Fn1836(m, p)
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
	b8 = Fn1699(m, q, s, r)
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
	Fn9453(m, ac, ad)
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
	Fn9453(m, x, C)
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
	R = 16922058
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
	cD = Fn10914(m)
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
	cH = Fn11036(m, af)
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
	cM = Fn4987(m, 0, ag, ah, R, E)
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
	cP = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aH
	cQ = *(*int32)(unsafe.Add(a, _consts[14]))
	aI = cP
	aJ = cQ
	aK = u + 12
	goto aT
aU:
	bt = 1
	m.StepsLeft = b - 1
	cS = Fn10891(m, aI, aJ, bt, aK)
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
	Fn1836(m, t)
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
	Fn1826(m, ai, aj)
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
	df = *(*int32)(unsafe.Add(a, _consts[15]))
	ak = df
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4979(m, ak, 16802885, 0)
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
	dk = *(*int32)(unsafe.Add(a, _consts[16]))
	al = dk
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4979(m, al, 16780975, 0)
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
	Fn5020(m, T, 16849292)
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
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, aO, Z, n, d int32
	var aa, ab, q, aP, aQ, aR, aS, aT, aU, aV, e, aW, aX, ac, ad, ae int32
	var aY, c, af, N, x, aZ, a0, y, a1, ag, a2, a3, o, a4, ah, O int32
	var ai, aj, a5, a6, z, a7, a8, ak, a9, v, ba, A, bb, bc, bd, be int32
	var B, bf, bg, bh, C, bi, al, am, P, Q, bj, D, bk, R, bl, bm int32
	var bn, bo, bp, S, bq, br, bs, E, an, ao, bt, bu, bv, bw, bx, by int32
	var bz, ap, bA, bB, F, T, G, bC, aq, ar, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, U, bM, bN, bO, bP, bQ, bR, p, f, as, bS, bT, s int32
	var H, bU, at, bV, bW, V, bX, t, bY, bZ, b0, au, av, b1, b2, I int32
	var b3, b4, b5, J, b6, aw, ax, ay, W, b7, b8, K, b9, ca, cb, X int32
	var cc, L, az, aA, aB, aC, cd, ce, cf, aD, cg, ch, Y, ci, g, h int32
	var i, j, k, l, cj, ck, cl, cm, cn, co, u, cp, cq, cr int32
	var cs, ct, cu int64
	_ = bD
	w = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	Z = l0
	n = l1
	d = l2
	aa = w
	ab = w
	q = w
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	e = w
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	c = Z
	af = aa
j:
	N = af
	x = ab
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	y = N
l:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(e == ag) != 0 {
		goto m
	}
	o = y
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	z = x
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	v = z
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	A = o
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	B = A
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	C = B
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	am = C
B:
	P = am
	Q = v
C:
	bj = m.G1
	if bj != 0 {
		goto D
	}
	D = c + 72
E:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	p = D
	f = P
	as = Q
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	s = as
	H = q
K:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	V = H
M:
	bX = m.G1
	if bX == 0 {
		goto N
	}
	t = V
O:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	au = s
Q:
	av = au
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto S
	}
	I = av
T:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	J = I
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
	ay = J
X:
	W = ay
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	K = d
aa:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
	X = K
ac:
	cc = m.G1
	if cc == 0 {
		goto ad
	}
	aD = f
ae:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 9) != 0 {
		goto af
	}
ag:
	Y = p
c:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = aJ
	n = aO
	d = aK
	aa = aL
	ab = aM
	q = aN
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = l
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	m.StepsLeft = b
	return 0
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto h
i:
	aX = m.G0
	ac = aX - 80
	m.G0 = ac
	ad = 0
	ae = base.B2i32(n == ad)
	if ae == ad {
		goto ai
	}
aj:
	aY = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(aY)
	c = ac
	af = ae
	goto j
ai:
	base.MemoryFill(m, d, int32(0), n)
	goto aj
k:
	a0 = *(*int32)(unsafe.Add(a, _consts[18]))
	y = a0
	goto l
m:
	m.StepsLeft = b - 1
	a2 = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, 16848882, 67108864, 420)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		g = n
		h = d
		i = y
		j = x
		k = q
		l = 0
		goto a
	}
	o = a2
	goto n
o:
	ah = 0
	O = base.B2i32(ah <= o)
	if O == ah {
		goto ak
	}
	a5 = base.B2i32(2 < uint32(o))
	if 2 < uint32(o) {
		p = n
		f = o
		as = a5
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[19]))
	z = a6
	goto p
ak:
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	aj = base.B2i32(ai == 27)
	if ai == 27 {
		N = aj
		x = O
		goto b
	}
	P = aj
	Q = O
	goto C
q:
	m.StepsLeft = b - 1
	a8 = m.T0[z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a9 = m.G1
	if a9 == ak {
		g = n
		h = d
		i = o
		j = z
		k = q
		l = ak
		goto a
	}
	v = a8
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16848882
	A = c - -64
	goto t
u:
	m.StepsLeft = b - 1
	Fn2179(m, 28, 16906491, A)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = n
		h = d
		i = A
		j = v
		k = q
		l = 2
		goto a
	}
	goto v
w:
	be = *(*int32)(unsafe.Add(a, _consts[18]))
	B = be
	goto x
y:
	m.StepsLeft = b - 1
	bg = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, 16850200, 67108864, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		g = n
		h = d
		i = B
		j = v
		k = q
		l = 3
		goto a
	}
	C = bg
	goto z
A:
	al = base.B2i32(0 <= C)
	if 0 <= C {
		N = al
		x = v
		goto b
	}
	am = al
	goto B
D:
	D = n
	goto E
F:
	R = 0
	bl = m.G1
	if bl == 2 {
		goto al
	}
	E = D
	an = R
	ao = R
am:
	bt = m.G1
	if bt == 2 {
		goto an
	}
	ap = R
ao:
	bA = m.G1
	if bA == 0 {
		goto ap
	}
	T = an
	G = ao
aq:
	bC = m.G1
	aq = 0
	if base.B2i32(bC == aq)|base.B2i32(ap == aq) != 0 {
		goto ar
	}
as:
	bF = m.G1
	if bF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		g = D
		h = d
		i = P
		j = Q
		k = q
		l = 4
		goto a
	}
	goto G
al:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	br = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(S)+8))
	E = bq
	an = bs
	ao = br
	goto am
au:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ar
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(U))) = E
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	goto d
an:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ap = bz
	goto ao
ap:
	bB = m.G0
	F = bB - 16
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	T = F + 8
	G = F
	goto aq
ar:
	ar = 0
	m.StepsLeft = b - 1
	bD = Fn12389(m, ar, 1000000000, T)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto au
	}
	goto as
at:
	cs = *(*int64)(unsafe.Add(a, uint32(G)+8))
	ct = base.I64_div_u_s(cs, int64(1000000000))
	if E != 0 {
		goto av
	}
aw:
	m.G0 = G + 16
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(E))) = ct
	goto aw
H:
	cu = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(d))) = cu
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	Y = 12
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bT = *(*int32)(unsafe.Add(a, _consts[21]))
	s = bT
	H = c + 48
	goto K
L:
	at = 1
	m.StepsLeft = b - 1
	bV = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, at, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == at {
		g = p
		h = d
		i = f
		j = s
		k = H
		l = 5
		goto a
	}
	V = bV
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V | 1
	t = c + 32
	goto O
P:
	m.StepsLeft = b - 1
	bZ = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, 2, t)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = p
		h = d
		i = f
		j = s
		k = t
		l = 6
		goto a
	}
	au = bZ
	goto Q
S:
	b2 = *(*int32)(unsafe.Add(a, _consts[22]))
	I = b2
	goto T
U:
	m.StepsLeft = b - 1
	b4 = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, d, p)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		g = p
		h = d
		i = f
		j = I
		k = t
		l = 7
		goto a
	}
	J = b4
	goto V
W:
	if 0 <= J {
		W = J
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	ax = base.B2i32(aw == 27)
	if aw == 27 {
		av = ax
		goto R
	}
	ay = ax
	goto X
Z:
	b8 = *(*int32)(unsafe.Add(a, _consts[19]))
	K = b8
	goto aa
ab:
	m.StepsLeft = b - 1
	ca = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = p
		h = K
		i = f
		j = W
		k = t
		l = 8
		goto a
	}
	X = ca
	goto ac
ad:
	if X == 0 {
		Y = p
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[20]))
	az = *(*int32)(unsafe.Add(a, _consts[23]))
	if az == 0 {
		goto ax
	}
	aB = az
ay:
	if uint32(L) <= 76 {
		goto az
	}
	aC = 0
aA:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[24]))))
	ce = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	m.StepsLeft = b - 1
	cf = Fn12498(m, cd+20056592, ce)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17014971
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16873508
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 49066
	aD = L
	goto ae
ax:
	aA = 20323268
	*(*int32)(unsafe.Add(a, _consts[23])) = aA
	aB = aA
	goto ay
az:
	aC = L
	goto aA
af:
	m.StepsLeft = b - 1
	Fn2179(m, 4106, 16819714, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		g = p
		h = X
		i = aD
		j = W
		k = t
		l = 9
		goto a
	}
	goto ag
ah:
	m.G0 = c + 80
	m.StepsLeft = b
	return Y
}
func Fn2303(m *base.Module, l0 int32, l1 int32) int32 {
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
	cY = Fn2280(m, j, z, aJ, br)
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
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aV = Fn2210(m, w, 20)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[25]))
	C = base.B2i32(aZ == 0)
	goto u
v:
	if C != 0 {
		ao = C
		W = g
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(a6) <= 19 {
		goto ac
	}
ad:
	aq = *(*int64)(unsafe.Add(a, _consts[28]))
	if aq <= 0 {
		goto e
	}
	ar = base.I64_extend_i32_s(s)
	as = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if aq-ar <= as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
e:
	a7 = *(*int32)(unsafe.Add(a, _consts[31]))
	x = a7
	goto A
ac:
	*(*int32)(unsafe.Add(a, _consts[27])) = 20
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	at = *(*int64)(unsafe.Add(a, _consts[32]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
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
	bh = 20091080
	bi = *(*int32)(unsafe.Add(a, _consts[29]))
	V = bi + U
	*(*int32)(unsafe.Add(a, _consts[29])) = V
	bj = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(bj) < uint32(V) {
		goto af
	}
ag:
	bk = 20091116
	bl = *(*int32)(unsafe.Add(a, _consts[35]))
	y = bl + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = y
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(y) <= uint32(bm) {
		e = h
		Y = y
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = y
	e = h
	Y = y
	goto f
af:
	*(*int32)(unsafe.Add(a, _consts[34])) = V
	goto ag
J:
	bo = *(*int32)(unsafe.Add(a, _consts[31]))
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
func Fn2728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	br = Fn2713(m, c)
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
	bC = Fn2713(m, c)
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
	Fn2247(m, j)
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
	b7 = Fn2739(m, c, av)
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
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cs = Fn2783(m, h, K, x)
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
	cF = Fn2783(m, h, V, U)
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
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, au, av, aw, ax, ay, n, az, aA, aB, o, E, F, aC, aD, aE int32
	var aF, aG, aH, aI, G, aJ, aK, H, I, p, q, r, aL, J, aM, g int32
	var s, K, L, N, aN, O, h, P, aO, aP, Q, R, S, t, u, v int32
	var w, aQ, T, aR, i, x, U, V, W, aS, X, j, Y, aT, aU, Z int32
	var aa, aV, ab, ac, y, z, A, aW, ad, aX, k, B, ae, af, ag, aY int32
	var ah, l, ai, aZ, a0, aj, ak, a1, al, am, C, d, e, an, c, a2 int32
	var ao, ap, aq, a3, ar, a4, a5, as, at, a6, a7, a8, a9, ba, bb, bc int32
	var D, bd, be, bf int32
	f = 0
	au = m.G1
	if au == 2 {
		goto m
	}
	o = l0
	E = f
	F = f
n:
	aC = m.G1
	if aC == 2 {
		goto o
	}
	G = f
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	e = E
	an = f
	c = F
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
t:
	a3 = m.G1
	ar = 0
	if base.B2i32(a3 == ar)|base.B2i32(G == ar) != 0 {
		goto u
	}
v:
	a5 = m.G1
	if a5 != 0 {
		goto w
	}
	as = 1
x:
	at = as
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = az
	E = aB
	F = aA
	goto n
A:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = b
	return 0
o:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	G = aI
	goto p
q:
	aK = m.G0
	H = aK - 32
	m.G0 = H
	I = 0
	if l1 == I {
		d = I
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q * 3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[37]))))
	if p != aL {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto b
	}
	if p == 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[38]))))
	g = aM + 19339728
	s = J
	K = p + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if L == 0 {
		goto D
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[39]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[39]))))
	if N != O {
		Q = N
		R = O
		goto g
	}
	h = 1
	P = K - h
	if uint32(h) < uint32(P) {
		g = g + h
		s = s + h
		K = P
		goto C
	}
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[40]))))
	if l2 == 0 {
		d = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v * 3
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[37]))))
	if u != aQ {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T == 0 {
		goto c
	}
	if u == 0 {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[38]))))
	i = aR + 19339728
	x = T
	U = u + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == 0 {
		goto G
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[39]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[39]))))
	if W != X {
		Z = W
		aa = X
		goto i
	}
	j = 1
	Y = U - j
	if uint32(j) < uint32(Y) {
		i = i + j
		x = x + j
		U = Y
		goto F
	}
h:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[40]))))
	ab = t | aV
	ac = ab & 255
	if l3 == 0 {
		d = ac
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z * 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[37]))))
	if y != aW {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ad == 0 {
		goto d
	}
	if y == 0 {
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[38]))))
	k = aX + 19339728
	B = ad
	ae = y + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if af == 0 {
		goto J
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[39]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[39]))))
	if ag != ah {
		aj = ag
		ak = ah
		goto k
	}
	l = 1
	ai = ae - l
	if uint32(l) < uint32(ai) {
		k = k + l
		B = B + l
		ae = ai
		goto I
	}
j:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[40]))))
	d = a1 | ab&255
a:
	e = d
	an = base.B2i32(d&56 == 32)
	c = H
	goto r
e:
	d = C | 128
	goto a
K:
	C = 0
	goto e
b:
	S = q + 1
	if S != 7 {
		q = S
		goto B
	}
	goto K
g:
	if Q == R {
		goto f
	}
	goto b
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[39]))))
	Q = 0
	R = aP
	goto g
L:
	C = t
	goto e
c:
	am = v + 1
	if am != 7 {
		v = am
		goto E
	}
	goto L
i:
	if Z != aa {
		goto c
	}
	goto h
G:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[39]))))
	Z = 0
	aa = aU
	goto i
M:
	C = ac
	goto e
d:
	al = z + 1
	if al != 7 {
		z = al
		goto H
	}
	goto M
k:
	if aj != ak {
		goto d
	}
	goto j
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39]))))
	aj = 0
	ak = a0
	goto k
s:
	if an != 0 {
		goto l
	}
	ao = 33
	if e&ao == ao {
		goto l
	}
	if e&128 == 0 {
		at = e
		goto y
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l3 != 0 {
		goto N
	}
	ap = 16995326
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	if l2 != 0 {
		goto P
	}
	aq = 16995326
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	goto t
N:
	ap = 16995325
	goto O
P:
	aq = 16995325
	goto Q
u:
	m.StepsLeft = b - 1
	Fn2254(m, o, 16918786, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto A
	}
	goto v
w:
	as = e
	goto x
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return at
}
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bi, bj, bk, bl, bm, g, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var z, A, S, B, au, av, aw, ax, ay, bw, bx, by, bz, bA, bB, bC int32
	var u, bD, az, T, e, bE, U, bF, i, j, C, bG, aA, aB, aC, p int32
	var bH, aD, aE, aF, aG, bI, bJ, bK, aH, aI, v, D, q, V, r, aJ int32
	var bL, bM, bN, aK, aL, bO, aM, bP, E, F, W, X, bQ, aN, bR, bS int32
	var c, bT, bU, bV, G, k, Y, bW, aO, bX, aP, bY, bZ, Z, aQ, H int32
	var s, b0, b1, b2, b3, aa, b4, b5, b6, b7, b8, ab, b9, ca, cb, d int32
	var aR, aS, cc, cd, ce, cf, cg, ch, ci, ac, cj, aT, l, ad, ck, I int32
	var cl, cm, cn, aU, aV, aW, ae, J, co, aX, aY, cp, cq, af, cr, aZ int32
	var cs, ct, cu, cv, cw, a0, a1, w, ag, cx, cy, cz, cA, cB, cC, a2 int32
	var cD, ah, cE, cF, a3, ai, cG, cH, cI, a4, a5, a6, cJ, cK, cL, cM int32
	var cN, cO, aj, cP, cQ, cR, cS, cT, cU, a7, K, cV, a8, ak, cW, al int32
	var am, cX, cY, L, x, cZ, a9, ba, y, n, an, c0, c1, c2, ao, bb int32
	var ap, bc, bd, c3, be, aq, bf, ar, bg, c4, c5, c6, f, c7, N, O int32
	var P, Q, R, c8, c9, da, db, dc, dd, h, de, df, dg int32
	var dh, di, bh, dj, dk, as, t int64
	var at float64
	o = 0
	bi = m.G1
	if bi == 2 {
		goto p
	}
	z = l0
	A = l1
	S = l2
	B = l3
	au = o
	av = o
	aw = o
	ax = o
	ay = o
q:
	bw = m.G1
	if bw == 2 {
		goto r
	}
	u = o
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	T = au
	e = aw
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	U = T
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	v = z
	D = S
	q = U
	V = av
	r = e
	aJ = ax
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	E = q
	F = V
	W = aJ
	X = ay
A:
	bQ = m.G1
	aN = 0
	if base.B2i32(bQ == aN)|base.B2i32(u == aN) != 0 {
		goto B
	}
	c = E
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	G = F
	k = r
	Y = W
E:
	bW = m.G1
	if G != 0 {
		goto F
	}
	aO = 1
G:
	if aO != 0 {
		goto H
	}
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	H = G
	s = Y
K:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
M:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(u == 2) != 0 {
		goto N
	}
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	a7 = s
Q:
	K = a7
f:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	am = k
S:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(u == 3) != 0 {
		goto T
	}
U:
	L = c
	x = am
d:
	cZ = m.G1
	if cZ == 0 {
		goto V
	}
	bb = v
	ap = D
	bc = L
	bd = x
W:
	c3 = m.G1
	if c3 != 0 {
		goto X
	}
	be = base.B2i32(ap == 0)
Y:
	aq = bb
	bf = bc
	ar = bd
	bg = be
Z:
	c4 = m.G1
	if c4 == 0 {
		goto aa
	}
	f = ar
a:
	c7 = m.G1
	if c7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 36
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = bn
	A = bv
	S = bo
	B = bp
	au = bq
	av = br
	aw = bs
	ax = bt
	ay = bu
	goto q
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = R
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = X
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 36
	m.StepsLeft = b
	return 0
r:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	u = bC
	goto s
t:
	az = 0
	T = base.B2i32(z == az)
	e = az
	goto u
v:
	if T != 0 {
		f = e
		goto a
	}
	U = 1
	goto w
x:
	i = z
	j = S
	C = U
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if bG&8 != 0 {
		bb = i
		ap = j
		bc = C
		bd = e
		goto W
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aB = aA - 173
	switch aB {
	case 0:
		goto ad
	case 1:
		aE = i
		goto g
	default:
	}
	if j == 0 {
		f = e
		goto a
	}
	if aA != 157 {
		f = e
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bI == 0 {
		f = e
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+34)))
	if bK&128 != 0 {
		f = e
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(j)+260))
	v = i
	D = j
	q = aI
	V = base.B2i32(aI == aH)
	r = aH
	aJ = aB
	goto y
ae:
	m.StepsLeft = b
	return 0
g:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aG != 0 {
		i = aG
		j = aF
		C = aF - C
		goto ac
	}
	goto ae
ad:
	aC = i
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if p == 0 {
		f = e
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if bH&8 != 0 {
		aq = p
		bf = C
		ar = e
		bg = 1
		goto Z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD == 173 {
		aC = p
		goto af
	}
	if aD != 174 {
		f = e
		goto a
	}
	aE = p
	goto g
z:
	if V != 0 {
		L = q
		x = r
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)+100))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(v)+32)))
	aK = bM + bN*40
	aL = aK - 24
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = bO & 1
	if aM != 0 {
		L = q
		x = r
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	E = bP
	F = aK
	W = aM
	X = aL
	goto A
B:
	m.StepsLeft = b - 1
	bR = Fn2271(m, E)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		N = E
		O = F
		P = r
		Q = W
		R = 0
		goto b
	}
	c = bR
	goto C
D:
	bU = base.B2i32(c == 0)
	if c == 0 {
		L = c
		x = r
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	G = base.B2i32(bV&144 == 0)
	k = F - 40
	Y = bU
	goto E
F:
	aO = bW
	goto G
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(u == 1) != 0 {
		goto ag
	}
ah:
	goto I
ag:
	m.StepsLeft = b - 1
	Fn2259(m, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bY = m.G1
	if bY == aP {
		N = c
		O = G
		P = k
		Q = Y
		R = aP
		goto b
	}
	goto ah
J:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	dh = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c))) = di
	aQ = Z & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aQ)
	H = base.B2i32(Z&18 == 0)
	s = aQ
	goto K
L:
	if H != 0 {
		K = s
		goto f
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if b1&32 != 0 {
		K = s
		goto f
	}
	b2 = s | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b2)
	goto M
N:
	aa = 0
	b4 = m.G1
	if b4 == 2 {
		goto ai
	}
	d = c
	aR = aa
	aS = aa
aj:
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	ac = aa
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	l = aR
	ad = aS
an:
	ck = m.G1
	if ck == 0 {
		goto ao
	}
	I = ad
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	ae = l
	J = I
ar:
	co = m.G1
	aX = 0
	if base.B2i32(co == aX)|base.B2i32(ac == aX) != 0 {
		goto as
	}
	af = J
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	a1 = ae
av:
	w = a1
	ag = af
h:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
ax:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ac == 1) != 0 {
		goto ay
	}
	ah = w
az:
	cE = m.G1
	if cE == 0 {
		goto aA
	}
	a3 = ah
aB:
	ai = a3
i:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
e:
	cI = m.G1
	if cI == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cS = m.G1
	if cS == 1 {
		N = c
		O = H
		P = k
		Q = s
		R = 2
		goto b
	}
	goto O
ai:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 12
	b8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d = b9
	aR = cb
	aS = ca
	goto aj
k:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = a6
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a5
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	goto j
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ac = ci
	goto al
am:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	l = aT
	ad = base.B2i32(aT&18 == 0)
	goto an
ao:
	if ad != 0 {
		ai = l
		goto i
	}
	I = base.B2i32(l&1024 == 0)
	goto ap
aq:
	if I != 0 {
		w = l
		ag = I
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = cm + cn
	if aU <= 0 {
		goto aD
	}
	aW = aU
aE:
	ae = 7
	J = aW
	goto ar
aD:
	aV = 1
	if l&16 == 0 {
		w = l
		ag = aV
		goto h
	}
	aW = aV
	goto aE
as:
	aY = 1
	m.StepsLeft = b - 1
	cp = Fn2255(m, d, J, aY)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aY {
		a4 = ae
		a5 = J
		a6 = 0
		goto k
	}
	af = cp
	goto at
au:
	if af != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ != 0 {
		goto aF
	}
aG:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu + cv
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	a0 = cw & -1537
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(a0)
	a1 = a0
	goto av
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, cs+ct, int32(0), aZ)
	goto aG
aw:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cy != 0 {
		goto aH
	}
aI:
	goto ax
aH:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cz == cA {
		ai = w
		goto i
	}
	goto aI
ay:
	m.StepsLeft = b - 1
	cC = Fn2341(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cD = m.G1
	if cD == a2 {
		a4 = w
		a5 = ag
		a6 = a2
		goto k
	}
	ah = cC
	goto az
aA:
	if ah != 0 {
		goto e
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	a3 = cF
	goto aB
aC:
	cH = ai & 49151
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cH)
	goto e
P:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a7 = cU
	goto Q
R:
	a8 = 0
	if int64(1)<<(uint(base.I64_extend_i32_u(K))%64)&1347440720 == 0 {
		al = a8
		goto l
	}
	bh = 0
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if ak&36 != 0 {
		goto aJ
	}
	if ak&8 != 0 {
		goto aK
	}
	if ak&18 == 0 {
		as = bh
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW == 0 {
		as = bh
		goto m
	}
	m.StepsLeft = b - 1
	dk = Fn2201(m, c)
	a = m.M
	b = m.StepsLeft
	as = dk
m:
	t = as
c:
	if 2147483647 < uint64(t) {
		al = a8
		goto l
	}
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(t)
	al = 1
l:
	am = al
	goto S
aJ:
	dj = *(*int64)(unsafe.Add(a, uint32(c)))
	t = dj
	goto c
aK:
	at = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(at, float64(-9.223372036854775e+18)) != 0 {
		goto aL
	}
	if base.F64_gt(at, float64(9.223372036854775e+18)) != 0 {
		goto aM
	}
	t = base.I64_trunc_sat_f64_s(at)
	goto c
aL:
	t = int64(-9223372036854775807 - 1)
	goto c
aM:
	t = 9223372036854775807
	goto c
T:
	m.StepsLeft = b - 1
	Fn2322(m, c)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		N = c
		O = H
		P = am
		Q = K
		R = 3
		goto b
	}
	goto U
V:
	a9 = 1
	ba = int32(*(*int16)(unsafe.Add(a, uint32(v)+32)))
	if 31 < ba {
		goto aN
	}
	y = a9 << (uint(ba-a9) % 32)
aO:
	n = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if B != 0 {
		goto aP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+224))
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = c1 & (y ^ -1)
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+220))
	ao = c2
n:
	*(*int32)(unsafe.Add(a, uint32(n)+220)) = ao | y
	f = x
	goto a
aN:
	y = -2147483648
	goto aO
aP:
	an = *(*int32)(unsafe.Add(a, uint32(n)+220))
	if y&an != 0 {
		ao = an
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+224))
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = y | c0
	ao = an
	goto n
X:
	be = ap
	goto Y
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = c5 * bf
	if B == 0 {
		goto o
	}
	if bg == 0 {
		goto o
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	if c6 != 0 {
		f = ar
		goto a
	}
o:
	m.StepsLeft = b
	return 1
ab:
	m.StepsLeft = b
	return f
}
func Fn3135(m *base.Module, l0 int32) {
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
	bh = Fn2425(m, d, 56, w, o, l)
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
	Fn2989(m, e, 0, z, A, 114)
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
	bv = Fn2412(m, d)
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
func Fn3306(m *base.Module, l0 int32) int64 {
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
	aX = Fn3338(m, L, n)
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
	aY = Fn3338(m, L, o)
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
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aQ, aR, aS, aT, aU, l, aV, aW, aX, aY, aZ, z, K, F, aa int32
	var ab, a0, a1, a2, a3, a4, a5, a6, h, a7, a8, ac, L, e, N, a9 int32
	var i, G, ba, bb, ad, A, bc, bd, be, bf, ae, af, O, n, o, ag int32
	var P, bg, Q, R, bh, ah, bi, p, bj, q, bk, bl, bm, ai, bn, f int32
	var bo, aj, bp, ak, bq, br, bs, bt, bu, al, bv, bw, r, S, bx, by int32
	var bz, bA, bB, bC, bD, T, bE, bF, am, bG, B, an, ao, bH, ap, bI int32
	var bJ, bK, bL, bM, U, bN, aq, bO, d, V, bP, bQ, bR, bS, ar, bT int32
	var as, W, bU, at, bV, bW, au, av, C, bX, aw, ax, ay, az, bY, bZ int32
	var b0, b1, b2, b3, aA, b4, b5, b6, b7, b8, b9, ca, cb, H, cc, cd int32
	var I, ce, cf, cg, X, ch, ci, cj, ck, cl, aB, aC, aD, cm, cn, J int32
	var co, cp, cq, aE, aF, cr, cs, aG, ct, s, aH, aI, cu, cv, cw, cx int32
	var cy, cz, cA, cB, t, u, v, cC, cD, cE, cF, cG, cH, w, cI, cJ int32
	var cK int32
	var aJ, cL, cM, g, aK, Y, aL, aM, cN int64
	var cO, j, x, k, aN, Z, cP, cQ, aO, c, cR, aP, D, y float64
	_, _, _, _ = bf, ca, ci, ck
	E = 0
	aJ = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	z = l0
	K = l1
	F = l2
	aa = E
	j = float64(0)
	ab = E
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	h = E
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	L = K
	e = aa
	N = ab
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	n = L
	o = F
	Z = j
	ag = E
	P = N
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	R = o
q:
	bh = m.G1
	ah = 0
	if base.B2i32(bh == ah)|base.B2i32(h == ah) != 0 {
		goto r
	}
	aO = Z
s:
	p = R
	c = aO
e:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	q = n
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	f = p
y:
	bo = m.G1
	if f != 0 {
		goto z
	}
	aj = 1
A:
	if aj != 0 {
		goto B
	}
C:
	b9 = m.G1
	if b9 == 0 {
		goto D
	}
	H = q
E:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	I = H
G:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	X = I
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	aC = X
K:
	aD = aC
L:
	cm = m.G1
	if cm == 0 {
		goto M
	}
	J = aD
N:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	cq = m.G1
	if cq == 0 {
		goto Q
	}
	aP = c
R:
	aE = J
	aF = f
	D = aP
S:
	cr = m.G1
	cs = m.G1
	if cs != 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+17)))
	s = aG
	aH = base.B2i32(ct&144 == 0)
U:
	if aH != 0 {
		goto V
	}
	aI = 1
W:
	if aI != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
f:
	cz = m.G1
	if cz == 0 {
		goto aa
	}
d:
	cB = m.G1
	if cB == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cO = *(*float64)(unsafe.Add(a, uint32(l)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	z = aV
	K = aW
	F = aX
	aa = aZ
	j = cO
	ab = aY
	goto i
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = v
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(w)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = e
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = b
	return
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	h = a6
	goto k
l:
	a8 = m.G0
	ac = a8 - 32
	m.G0 = ac
	L = base.B2i32(K != 2)
	e = ac
	N = 0
	goto m
n:
	if L == 0 {
		goto ad
	}
	aN = j
	ae = N
ae:
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(af)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(O))%64)&-6148914691236517206 != 0 {
		goto d
	}
	n = af
	o = O
	Z = aN
	ag = base.B2i32(O&8 == 0)
	P = ae
	goto o
ad:
	i = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(G))%64)&-6148914691236517206 != 0 {
		goto d
	}
	if G&36 != 0 {
		goto af
	}
	if G&8 != 0 {
		goto ag
	}
	if G&18 == 0 {
		k = j
		g = aJ
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ba == 0 {
		k = j
		g = aJ
		goto b
	}
	bb = m.G0
	ad = 16
	A = bb - ad
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	m.StepsLeft = b - 1
	bf = Fn2403(m, bc, A+8, bd, be)
	a = m.M
	b = m.StepsLeft
	cM = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + ad
	k = j
	g = cM
b:
	aK = 0
	if aK < g {
		goto ah
	}
	Y = aK
ai:
	aL = 30
	if Y < aL {
		goto aj
	}
	aM = aL
ak:
	aN = k
	ae = base.I32_wrap_i64(aM)
	goto ae
af:
	cL = *(*int64)(unsafe.Add(a, uint32(i)))
	k = j
	g = cL
	goto b
ag:
	x = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(x, float64(-9.223372036854775e+18)) != 0 {
		goto al
	}
	if base.F64_gt(x, float64(9.223372036854775e+18)) != 0 {
		goto am
	}
	k = x
	g = base.I64_trunc_sat_f64_s(x)
	goto b
al:
	k = x
	g = int64(-9223372036854775807 - 1)
	goto b
am:
	k = x
	g = 9223372036854775807
	goto b
ah:
	Y = g
	goto ai
aj:
	aM = Y
	goto ak
p:
	if ag == 0 {
		goto an
	}
	if o&36 != 0 {
		goto ao
	}
	Q = o & 18
	if Q == 0 {
		p = Q
		c = float64(0)
		goto e
	}
	R = Q
	goto q
an:
	cP = *(*float64)(unsafe.Add(a, uint32(n)))
	p = o
	c = cP
	goto e
ao:
	cN = *(*int64)(unsafe.Add(a, uint32(n)))
	p = o
	c = base.F64_convert_i64_s(cN)
	goto e
r:
	m.StepsLeft = b - 1
	cQ = Fn2202(m, n)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = n
		u = R
		y = Z
		v = 0
		goto a
	}
	aO = cQ
	goto s
t:
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = c
	q = base.F64_gt(base.F64_abs(c), float64(4.503599627370496e+15))
	goto u
v:
	if q != 0 {
		aE = q
		aF = p
		D = c
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	goto w
x:
	m.StepsLeft = b - 1
	bm = Fn2215(m, 16864903, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		t = q
		u = p
		y = c
		v = ai
		goto a
	}
	f = bm
	goto y
z:
	aj = bo
	goto A
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 2) != 0 {
		goto ap
	}
aq:
	b8 = m.G1
	if b8 == 0 {
		goto d
	}
	goto C
ap:
	ak = 0
	bq = m.G1
	if bq == 2 {
		goto ar
	}
	r = z
	S = ak
as:
	bx = m.G1
	if bx == 2 {
		goto at
	}
	T = ak
au:
	bE = m.G1
	bF = m.G1
	if bF != 0 {
		goto av
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	B = am
	an = base.B2i32(bG&144 == 0)
aw:
	if an != 0 {
		goto ax
	}
	ao = 1
ay:
	if ao != 0 {
		goto az
	}
aA:
	bL = m.G1
	if bL == 0 {
		goto aB
	}
aC:
	U = B
aD:
	bN = m.G1
	if bN == 0 {
		goto aE
	}
	d = r
	V = U
aF:
	bP = m.G1
	if bP == 0 {
		goto aG
	}
	W = V
aH:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
aJ:
	bW = m.G1
	if bW == 0 {
		goto aK
	}
c:
	b7 = m.G1
	if b7 == 1 {
		t = q
		u = f
		y = c
		v = 2
		goto a
	}
	goto aq
ar:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	bw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r = bv
	S = bw
	goto as
g:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto c
at:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	T = bD
	goto au
av:
	B = S
	an = S
	goto aw
ax:
	ao = bE
	goto ay
az:
	bH = m.G1
	ap = 0
	if base.B2i32(bH == ap)|base.B2i32(T == ap) != 0 {
		goto aL
	}
aM:
	bJ = m.G1
	if bJ == 0 {
		goto aN
	}
	goto aA
aL:
	m.StepsLeft = b - 1
	Fn2259(m, B)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ax = r
		ay = B
		az = 0
		goto g
	}
	goto aM
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	U = bK
	goto aD
aB:
	bM = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(bM)
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 7
	aq = *(*int32)(unsafe.Add(a, uint32(U)+20))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+83)))
	d = aq
	V = bO
	goto aF
aG:
	if V != 0 {
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bQ != 0 {
		goto c
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bS {
		goto aO
	}
aP:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ar)
	bT = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bT + 1
	as = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if as == ar {
		goto c
	}
	W = as
	goto aH
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aP
aI:
	m.StepsLeft = b - 1
	Fn2254(m, W, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	at = 1
	bV = m.G1
	if bV == at {
		ax = d
		ay = W
		az = at
		goto g
	}
	goto aJ
aK:
	au = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 7
	av = *(*int32)(unsafe.Add(a, uint32(au)+164))
	if av == 0 {
		goto c
	}
	C = av
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 7
	bX = *(*int32)(unsafe.Add(a, uint32(C)+40))
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = bX + 1
	aw = *(*int32)(unsafe.Add(a, uint32(C)+164))
	if aw != 0 {
		C = aw
		goto aQ
	}
	goto c
D:
	m.StepsLeft = b - 1
	ca = Fn2519(m, f, e+24)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, _consts[25]))
	H = base.B2i32(cb == 0)
	goto E
F:
	if H != 0 {
		aD = H
		goto L
	}
	cd = *(*int32)(unsafe.Add(a, _consts[33]))
	I = cd
	goto G
H:
	m.StepsLeft = b - 1
	cf = m.T0[I].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		t = I
		u = f
		y = c
		v = 3
		goto a
	}
	X = cf
	goto I
J:
	ci = 20091080
	cj = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = cj - X
	ck = 20091116
	cl = *(*int32)(unsafe.Add(a, _consts[35]))
	aB = cl - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aB
	aC = aB
	goto K
M:
	cn = *(*int32)(unsafe.Add(a, _consts[41]))
	J = cn
	goto N
O:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		t = J
		u = f
		y = c
		v = 4
		goto a
	}
	goto P
Q:
	cR = *(*float64)(unsafe.Add(a, uint32(e)+24))
	aP = cR
	goto R
T:
	s = aF
	aH = z
	goto U
V:
	aI = cr
	goto W
X:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
aS:
	cw = m.G1
	if cw == 0 {
		goto f
	}
	goto Y
aR:
	m.StepsLeft = b - 1
	Fn2259(m, s)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		t = aE
		u = s
		y = D
		v = 5
		goto a
	}
	goto aS
Z:
	cy = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cy)
	goto f
aa:
	if base.F64_ne(D, D) != 0 {
		goto d
	}
	cA = 8
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cA)
	*(*float64)(unsafe.Add(a, uint32(s))) = D
	goto d
ab:
	m.G0 = e + 32
	goto ac
}
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bt = Fn3533(m, c, S, ay)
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
	bB = Fn2203(m, A, ak)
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
	bH = Fn2215(m, 16923536, I)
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
	bN = Fn2258(m, W, e, -1, aE, -1)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[25]))
	X = base.B2i32(bQ == 0)
	goto N
O:
	if X != 0 {
		aK = X
		Z = B
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, _consts[33]))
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
	bX = 20091080
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = aG - am
	bY = 20091116
	bZ = *(*int32)(unsafe.Add(a, _consts[35]))
	aH = bZ - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aH
	aI = aH
	aJ = aG
	goto T
V:
	b1 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn2259(m, N)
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
	Fn2254(m, ar, 16779118, 0)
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
	cR = Fn2846(m, d, a3, ab, a3)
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
	Fn2858(m, y, s, j)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(c0&15<<2)+uint32(_consts[42])))
	ae = c1
	goto am
an:
	a5 = 1
	m.StepsLeft = b - 1
	Fn2343(m, P, ae, -1, a5, 0)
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
	Fn2887(m, d)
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
func Fn3623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, g, i, O, Y, Z, aa, ab, P, ac, ad, ae, aN, aO, aP int32
	var aQ, aR, aS, aT, j, aU, aV, af, aW, aX, aY, aZ, ag, a0, Q, ah int32
	var a1, x, y, e, k, z, A, R, a2, ai, a3, aj, a4, a5, F, a6 int32
	var l, a7, ak, B, a8, a9, al, ba, c, bb, am, S, an, ao, ap, G int32
	var w, bc, bd, be, C, bf, bg, H, bh, bi, bj, I, bk, T, bl, aq int32
	var ar, D, E, bm, bn, J, bo, bp, bq, as, br, bs, K, bt, bu, L int32
	var bv, bw, bx, U, by, bz, bA, bB, bC, at, au, av, V, bD, bE, W int32
	var bF, bG, bH, aw, N, bI, o, p, q, r, s, t, u, bJ, bK, bL int32
	var bM, bN, bO, f, bP, bQ, bR int32
	var bS, X, n, v int64
	_, _ = bz, bB
	h = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	g = l0
	i = l1
	O = l2
	Y = h
	Z = h
	aa = h
	ab = h
	P = h
	ac = h
	ad = h
	X = 0
	ae = h
e:
	aN = m.G1
	if aN == 2 {
		goto f
	}
	j = h
g:
	aU = m.G1
	if aU == 0 {
		goto h
	}
	x = Y
	y = Z
	e = aa
	k = ab
	z = ac
	A = ad
	R = ae
i:
	a2 = m.G1
	if z != 0 {
		goto j
	}
	ai = 1
k:
	if ai == 0 {
		l = z
		goto c
	}
	a3 = m.G1
	aj = 0
	if base.B2i32(a3 == aj)|base.B2i32(j == aj) != 0 {
		goto l
	}
	F = z
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	l = F
c:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	B = P
	n = X
p:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	c = y
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	G = x
	w = B
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	C = k
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	H = G
z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	I = C
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	aq = g
D:
	ar = aq
	D = H
	E = I
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	J = ar
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
	as = J
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	K = as
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	L = K
M:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
	U = D
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	au = L
Q:
	av = au
	V = U
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	W = av
T:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	aw = V
X:
	N = aw
b:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 52
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bS = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aC
	i = aM
	O = aD
	Y = aE
	Z = aF
	aa = aG
	ab = aH
	P = aI
	ac = aK
	ad = aJ
	X = bS
	ae = aL
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = u
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = R
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 52
	m.StepsLeft = b
	return 0
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	j = aT
	goto g
h:
	aV = m.G0
	af = aV - 32
	m.G0 = af
	aW = *(*int32)(unsafe.Add(a, uint32(i)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if ag != 0 {
		goto Z
	}
	Q = 0
aa:
	ah = 2
	a1 = base.I32_div_s(Q+ah, ah)
	x = Q
	y = a1
	e = af
	k = aZ
	z = aY
	A = aX
	R = aW
	goto i
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	Q = a0
	goto aa
j:
	ai = a2
	goto k
l:
	m.StepsLeft = b - 1
	a4 = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		o = g
		p = x
		q = y
		r = k
		s = P
		t = z
		v = X
		u = 0
		goto a
	}
	F = a4
	goto m
n:
	if F == 0 {
		l = F
		goto c
	}
	N = 7
	goto b
o:
	ak = y<<3 + 20
	B = ak
	n = base.I64_extend_i32_u(ak)
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn2194(m, n)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		o = g
		p = x
		q = y
		r = k
		s = B
		t = l
		v = n
		u = al
		goto a
	}
	c = a9
	goto r
s:
	if c == 0 {
		goto ab
	}
	if B != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	am = *(*int32)(unsafe.Add(a, uint32(A)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if O != 0 {
		goto ae
	}
	an = 16938201
af:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = an
	if k != 0 {
		goto ag
	}
	ao = 17014971
ah:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ao
	if k != 0 {
		goto ai
	}
	ap = 17014971
aj:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	G = S
	w = am
	goto t
ab:
	N = 7
	goto b
ac:
	base.MemoryFill(m, c, int32(0), B)
	goto ad
ae:
	an = 16938132
	goto af
ag:
	ao = k
	goto ah
ai:
	ap = 16995282
	goto aj
u:
	m.StepsLeft = b - 1
	bd = Fn3703(m, c, A, e, e)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		o = g
		p = G
		q = c
		r = k
		s = w
		t = l
		v = n
		u = 2
		goto a
	}
	C = bd
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = c
	goto x
y:
	if C != 0 {
		ar = g
		D = G
		E = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = i
	H = 0
	goto z
A:
	m.StepsLeft = b - 1
	bi = Fn3626(m, i)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = g
		p = H
		q = c
		r = C
		s = w
		t = l
		v = n
		u = 3
		goto a
	}
	I = bi
	goto B
C:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = T
	bl = base.B2i32(I == T)
	if I == T {
		N = H
		goto b
	}
	aq = bl
	goto D
F:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bn
	goto G
H:
	m.StepsLeft = b - 1
	bp = Fn2248(m, J)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		o = J
		p = D
		q = c
		r = E
		s = w
		t = l
		v = n
		u = 4
		goto a
	}
	as = bp
	goto I
J:
	bs = *(*int32)(unsafe.Add(a, _consts[25]))
	K = base.B2i32(bs == 0)
	goto K
L:
	if K != 0 {
		av = K
		V = D
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, _consts[33]))
	L = bu
	goto M
N:
	m.StepsLeft = b - 1
	bw = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = L
		p = D
		q = c
		r = E
		s = w
		t = l
		v = n
		u = 5
		goto a
	}
	U = bw
	goto O
P:
	bz = 20091080
	bA = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bA - U
	bB = 20091116
	bC = *(*int32)(unsafe.Add(a, _consts[35]))
	at = bC - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = at
	au = at
	goto Q
S:
	bE = *(*int32)(unsafe.Add(a, _consts[41]))
	W = bE
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = W
		p = V
		q = c
		r = E
		s = w
		t = l
		v = n
		u = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	aw = E
	goto X
Y:
	m.G0 = e + 32
	m.StepsLeft = b
	return N
}
func Fn3645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aA, aB, aC, aD, aE, n, aF, aG, aH, aI, aJ, aK, aL, o, T int32
	var U, V, W, X, Y, aM, aN, aO, aP, aQ, aR, aS, e, aT, Z, aa int32
	var aU, ab, ac, aV, aW, aX, z, c, s, d, f, O, aY, ad, ae, aZ int32
	var a0, t, a1, af, A, g, a2, ag, a3, ah, a4, B, a5, a6, ai, a7 int32
	var C, a8, aj, ak, al, am, an, ao, u, v, a9, ba, bb, ap, aq, ar int32
	var as, bc, bd, at, P, D, w, p, be, bf, bg, E, bh, bi, F, bj int32
	var bk, G, H, bl, bm, bn, I, bo, au, av, x, bp, bq, J, br, bs int32
	var K, bt, bu, bv, L, bw, aw, ax, bx, by, bz, N, bA, bB, bC, y int32
	var bD, ay, bE, bF, bG, Q, bH, R, S, az, bI, bJ, bK, q, bL, h int32
	var i, j, k, bM, bN, bO, bP, bQ, bR, r, bS, bT, bU int32
	var bV, bW int64
	_ = bJ
	l = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	o = l0
	T = l
	U = l
	V = l
	W = l
	X = l
	Y = l
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	e = l
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	z = T
	c = U
	s = V
	d = W
	f = X
	O = Y
i:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(e == ad) != 0 {
		goto j
	}
	t = z
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	A = t
	g = s
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	B = A
o:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	C = B
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	an = C
	ao = f
s:
	u = an
	v = ao
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	ap = u
u:
	aq = ap
	ar = g
	as = v
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	D = aq
	w = ar
	p = as
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	E = D
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	F = E
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	G = F
	H = w
D:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
	I = G
F:
	bo = m.G1
	if I != 0 {
		goto G
	}
	au = 1
H:
	if au == 0 {
		q = I
		goto b
	}
	av = I
	x = H
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	J = av
K:
	br = m.G1
	if br == 0 {
		goto L
	}
	K = J
M:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	L = K
O:
	bw = m.G1
	if L != 0 {
		goto P
	}
	aw = 1
Q:
	if aw == 0 {
		q = L
		goto b
	}
	ax = L
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	N = ax
T:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	y = N
V:
	bD = m.G1
	if y != 0 {
		goto W
	}
	ay = 1
X:
	if ay == 0 {
		q = y
		goto b
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
	Q = y
Z:
	bH = m.G1
	if bH == 0 {
		q = Q
		goto b
	}
	R = Q
	S = x
	az = p
aa:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	q = R
b:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aF
	T = aL
	U = aG
	V = aH
	W = aI
	X = aJ
	Y = aK
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = k
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = O
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 28
	m.StepsLeft = b
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto g
h:
	Z = m.G0
	aa = Z + -64
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	aW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	z = aX
	c = aa
	s = aW
	d = aU
	f = aV
	O = Z + -4
	goto i
j:
	ae = 0
	m.StepsLeft = b - 1
	aZ = Fn2404(m, f, s, z, 16855725, 10, ae, O)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		h = z
		i = s
		j = f
		k = ae
		goto a
	}
	t = aZ
	goto k
l:
	switch t {
	case 0:
	case 1:
		aq = t
		ar = s
		as = f
		goto v
	default:
		q = t
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	A = base.B2i32(af == 0)
	g = af
	goto m
n:
	if A != 0 {
		u = A
		v = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = base.B2i32(ag == 0)
	if ag == 0 {
		u = a3
		v = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = base.B2i32(ah < 4)
	if ah < 4 {
		u = a4
		v = f
		goto c
	}
	B = c + 56
	goto o
p:
	m.StepsLeft = b - 1
	a6 = Fn2434(m, g, B, 4, 0, 1505)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a7 = m.G1
	if a7 == ai {
		h = B
		i = g
		j = f
		k = ai
		goto a
	}
	C = a6
	goto q
r:
	if C != 0 {
		R = C
		S = g
		az = f
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ak = 16711935
	al = base.I32_rotr(aj&ak, int32(8))
	am = al | base.I32_rotr(aj, int32(24))&ak
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = am
	an = am
	ao = al
	goto s
t:
	m.StepsLeft = b - 1
	ba = Fn2432(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		h = u
		i = g
		j = v
		k = 2
		goto a
	}
	ap = ba
	goto u
w:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	D = c + 32
	w = bd
	p = P
	goto x
y:
	m.StepsLeft = b - 1
	bf = Fn3607(m, w, 0, 16944171, D)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = D
		i = w
		j = p
		k = 3
		goto a
	}
	E = bf
	goto z
A:
	if E != 0 {
		q = E
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+56))
	F = base.B2i32(bi == 0)
	goto B
C:
	if F != 0 {
		av = F
		x = w
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bV
	G = bk
	H = c + 16
	goto D
E:
	m.StepsLeft = b - 1
	bm = Fn3607(m, G, 0, 16944472, H)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		h = G
		i = H
		j = p
		k = 4
		goto a
	}
	I = bm
	goto F
G:
	au = bo
	goto H
J:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	J = base.B2i32(bq != 3)
	goto K
L:
	if J != 0 {
		ax = J
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bW
	K = bs
	goto M
N:
	m.StepsLeft = b - 1
	bu = Fn3607(m, K, 0, 16944259, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = K
		i = x
		j = p
		k = 5
		goto a
	}
	L = bu
	goto O
P:
	aw = bw
	goto Q
S:
	by = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = bz
	goto T
U:
	m.StepsLeft = b - 1
	bB = Fn3682(m, N)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = N
		i = x
		j = p
		k = 6
		goto a
	}
	y = bB
	goto V
W:
	ay = bD
	goto X
Y:
	m.StepsLeft = b - 1
	bF = Fn3659(m, o, 16844817, 0, 4)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = y
		i = x
		j = p
		k = 7
		goto a
	}
	Q = bF
	goto Z
ab:
	m.StepsLeft = b - 1
	bJ = Fn2432(m, S)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = R
		i = S
		j = az
		k = 8
		goto a
	}
	goto ac
ad:
	m.G0 = c - -64
	m.StepsLeft = b
	return q
}
func Fn3730(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, b9, ca, cb, cc, cd, d, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, q, b, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, cr, cs, ct, cu, cv, cw, cx, V, cy, cz, aI, W, aJ, X, cA int32
	var Y, aK, Z, aL, aM, c, aa, ab, r, cB, cC, aN, cD, aO, aP, aQ int32
	var aR, v, ac, aS, o, aT, aU, aV, p, A, cE, h, B, aW, C, cF int32
	var aX, aY, aZ, a0, i, ad, a1, a2, a3, ae, a4, w, a5, D, a6, af int32
	var a7, a8, ag, E, a9, ba, bb, bc, bd, be, cG, bf, j, cH, F, G int32
	var s, k, ah, bg, bh, bi, ai, bj, x, bk, H, bl, aj, bm, bn, ak int32
	var I, bo, bp, bq, br, bs, bt, cI, bu, l, bv, cJ, t, al, J, u int32
	var K, cK, cL, y, cM, bw, cN, bx, cO, cP, L, cQ, by, N, cR, bz int32
	var O, cS, cT, bA, cU, P, cV, bB, bC, bD, bE, cW, am, bF, an, cX int32
	var bG, bH, bI, cY, Q, bJ, cZ, bK, R, c0, c1, S, c2, n, c3, c4 int32
	var c5, bL, bM, bN, ao, bO, c6, bP, ap, c7, c8, c9, T, bQ, aq, bR int32
	var bS, bT, da, db, ar, as, at, bU, bV, dc, z, bW, bX, bY, dd, de int32
	var df, dg, dh, di, e, dj, dk, dl int32
	var bZ, dm, dn, b0, b1, b2, b3, U, b4, do, dp, b5, au, av, dq, b6 int64
	var aw, b7, b8 int64
	g = 0
	bZ = 0
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	q = l0
	b = l1
	ax = g
	ay = g
	az = g
	aA = g
	aB = g
	aC = g
	aD = g
	aE = g
	b0 = bZ
	aF = g
	aG = g
	b1 = bZ
	aH = g
k:
	cr = m.G1
	if cr == 2 {
		goto l
	}
	V = g
m:
	cy = m.G1
	if cy == 0 {
		goto n
	}
	Z = ax
	aL = ay
	aM = aA
	c = aC
	aa = aD
	ab = aE
	b3 = b0
	r = aF
o:
	cB = m.G1
	if cB == 0 {
		goto p
	}
	aP = Z
	aQ = aa
	aR = ab
	v = aG
	ac = aH
q:
	aS = aP
	o = aL
	aT = az
	aU = aM
	aV = aB
	p = aQ
	A = aR
	U = b3
	b4 = b1
r:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	cE = m.G1
	if cE == 0 {
		goto s
	}
	t = aS
	al = o
	J = aT
	u = aU
	K = aV
	au = b4
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	y = J
v:
	cM = m.G1
	if y != 0 {
		goto w
	}
	bw = 1
x:
	if bw != 0 {
		goto y
	}
	N = y
z:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	O = u
	av = U
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(V == 1) != 0 {
		goto C
	}
	P = t
D:
	cV = m.G1
	if P != 0 {
		goto E
	}
	bB = 1
F:
	if bB == 0 {
		am = P
		bF = N
		an = O
		goto G
	}
	bC = P
	bD = N
	bE = O
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	am = bC
	bF = bD
	an = bE
G:
	cX = m.G1
	if cX != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	dq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b6 = dq
K:
	bG = am
	bH = bF
	bI = an
	aw = b6
L:
	cY = m.G1
	if cY == 0 {
		goto M
	}
	bK = p
N:
	R = bK
d:
	c0 = m.G1
	if c0 == 0 {
		goto O
	}
P:
	m.StepsLeft = f
	return
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 68
	cd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dm = *(*int64)(unsafe.Add(a, uint32(d)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	co = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dn = *(*int64)(unsafe.Add(a, uint32(d)+56))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = ce
	b = cq
	ax = cf
	ay = cg
	az = ch
	aA = ci
	aB = cj
	aC = ck
	aD = cl
	aE = cm
	b0 = dm
	aF = cn
	aG = co
	b1 = dn
	aH = cp
	goto k
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bY
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b8
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ac
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 68
	m.StepsLeft = f
	return
l:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	V = cx
	goto m
n:
	cz = m.G0
	aI = cz - 16
	m.G0 = aI
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cA = base.B2i32(X < W)
	if X < W {
		goto Q
	}
	Y = W
R:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aK = base.I32_wrap_i64(b2)
	Z = base.B2i32(Y <= aK)
	aL = aK
	aM = cA
	c = aI
	aa = 0
	ab = aJ
	b3 = b2
	r = Y
	goto o
Q:
	Y = X
	goto R
p:
	if Z != 0 {
		R = aa
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	aN = 0
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(cD)+68))
	aP = aO
	aQ = aN
	aR = aN
	v = cC
	ac = base.B2i32(aO != 1)
	goto q
s:
	h = o + v
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aW = base.I32_extend8_s(B)
	if ac == 0 {
		goto S
	}
	if 0 <= aW {
		F = 1
		G = B
		goto e
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	aZ = aY & 255
	if 0 <= aY {
		goto T
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= a0 {
		goto U
	}
	i = c + 8
	ad = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= ad {
		goto V
	}
	a1 = 255
	a2 = ad & a1
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	ae = a3 & a1
	if 0 <= a3 {
		goto W
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	w = (a4&127 | a2<<14) & 2080895
	if 0 <= a4 {
		goto X
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	D = (ae<<14 | a5&127) & 2080895
	if 0 <= a5 {
		goto Y
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	af = a6 | w<<14
	a7 = base.I32_extend8_s(a6)
	if 0 <= a7 {
		goto Z
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	ag = a8&255 | D<<14
	E = D | w<<7
	if 0 <= a8 {
		goto aa
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	ba = a9&255 | af<<14
	if 0 <= a9 {
		goto ab
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	bd = bc&255 | ag<<14
	be = ba & 2080895
	if 0 <= bc {
		goto ac
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bf = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bd<<8&532709120|(cG|be<<(uint(bf)%32))) | base.I64_extend_i32_u(int32(uint32(a7)>>3)&bf|E<<4)<<32
	j = 9
a:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = j
	G = cH & 2147483647
e:
	s = o + F + int32(uint32(G)>>1)
f:
	if r <= s {
		R = p
		goto d
	}
	k = s + v
	ah = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= ah {
		goto ad
	}
	bg = 255
	bh = ah & bg
	bi = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	ai = bi & bg
	if 0 <= bi {
		goto ae
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	x = (bj&127 | bh<<14) & 2080895
	if 0 <= bj {
		goto af
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	H = (ai<<14 | bk&127) & 2080895
	if 0 <= bk {
		goto ag
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	aj = bl | x<<14
	bm = base.I32_extend8_s(bl)
	if 0 <= bm {
		goto ah
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	ak = bn&255 | H<<14
	I = H | x<<7
	if 0 <= bn {
		goto ai
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	bp = bo&255 | aj<<14
	if 0 <= bo {
		goto aj
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	bs = br&255 | ak<<14
	bt = bp & 2080895
	if 0 <= br {
		goto ak
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	bu = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(bs<<8&532709120|(cI|bt<<(uint(bu)%32))) | base.I64_extend_i32_u(int32(uint32(bm)>>3)&bu|I<<4)<<32
	l = 9
b:
	do = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dp = *(*int64)(unsafe.Add(a, uint32(c)))
	b5 = do + dp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = cJ
	al = s
	J = base.B2i32(bv <= p)
	u = bv
	K = l
	au = b5
	goto t
S:
	if aW != 0 {
		s = o
		goto f
	}
	C = o + 1
	if r <= C {
		goto al
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(C+v))))
	if cF != 0 {
		goto am
	}
	aX = o + 2
an:
	s = aX
	goto f
al:
	s = C
	goto f
am:
	aX = C
	goto an
T:
	F = 2
	G = aZ | B<<7&16256
	goto e
U:
	F = 3
	G = aZ<<7&16256 | B<<14&2080768 | a0
	goto e
V:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ad) & 255
	j = 1
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(a2<<7&16256 | ae)
	j = 2
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(w | ae<<7&16256)
	j = 3
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(D | w<<7)
	j = 4
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(af|D<<7) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	j = 5
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ag|af<<7&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	j = 6
	goto a
ab:
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ba&-266354561|ag<<(uint(bb)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>11))<<32
	j = bb
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bd&-266354561|be<<7) | base.I64_extend_i32_u(int32(uint32(E)>>4))<<32
	j = 8
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ah) & 255
	l = 1
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(bh<<7&16256 | ai)
	l = 2
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(x | ai<<7&16256)
	l = 3
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(H | x<<7)
	l = 4
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aj|H<<7) | base.I64_extend_i32_u(int32(uint32(x)>>18))<<32
	l = 5
	goto b
ai:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ak|aj<<7&266354560) | base.I64_extend_i32_u(int32(uint32(I)>>18))<<32
	l = 6
	goto b
aj:
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(bp&-266354561|ak<<(uint(bq)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(I)>>11))<<32
	l = bq
	goto b
ak:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(bs&-266354561|bt<<7) | base.I64_extend_i32_u(int32(uint32(I)>>4))<<32
	l = 8
	goto b
u:
	if J == 0 {
		bG = t
		bH = J
		bI = u
		aw = U
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, _consts[43]))
	y = cL
	goto v
w:
	bw = cM
	goto x
y:
	cN = m.G1
	bx = 0
	if base.B2i32(cN == bx)|base.B2i32(V == bx) != 0 {
		goto ao
	}
	L = y
ap:
	cQ = m.G1
	if L != 0 {
		goto aq
	}
	by = 1
ar:
	if by == 0 {
		bC = t
		bD = L
		bE = u
		goto H
	}
	N = L
	goto z
ao:
	m.StepsLeft = f - 1
	cO = Fn2190(m)
	a = m.M
	f = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		bW = y
		bX = u
		b8 = U
		bY = 0
		goto g
	}
	L = cO
	goto ap
aq:
	by = cQ
	goto ar
A:
	bz = u + 8
	O = bz
	av = base.I64_extend_i32_s(bz) << 2
	goto B
C:
	m.StepsLeft = f - 1
	cT = Fn2197(m, t, av)
	a = m.M
	f = m.StepsLeft
	bA = 1
	cU = m.G1
	if cU == bA {
		bW = N
		bX = O
		b8 = av
		bY = bA
		goto g
	}
	P = cT
	goto D
E:
	bB = cV
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 7
	R = p
	goto d
J:
	b6 = au
	goto K
M:
	Q = al + K
	b7 = base.I64_extend_i32_s(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*uint32)(unsafe.Add(a, uint32(bG+A))) = uint32(aw)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bJ = p + 1
	cZ = base.B2i32(Q < r)
	if Q < r {
		aS = cZ
		o = Q
		aT = bH
		aU = bI
		aV = K
		p = bJ
		A = A + 4
		U = b7
		b4 = aw
		goto r
	}
	bK = bJ
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	c1 = m.G0
	S = c1 - 16
	m.G0 = S
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if c2 == 0 {
		goto as
	}
at:
	m.G0 = S + 16
	m.G0 = c + 16
	goto P
as:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+68))
	if c4 == 1 {
		goto au
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	T = c9 + n
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aq = bQ & 255
	if 0 <= bQ {
		goto av
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	bS = bR & 255
	if 0 <= bR {
		goto aw
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	if 0 <= bT {
		goto ax
	}
	m.StepsLeft = f - 1
	da = Fn3721(m, T, S+8)
	a = m.M
	f = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ar = da
	as = db & 2147483647
h:
	at = as
	bU = ar + n
ay:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(at) >> (uint(bV) % 32))
	dc = at & bV
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(dc)
	z = bU
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(z)
	goto at
au:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bL < bN {
		goto az
	}
	ao = bN
aA:
	if ao <= n {
		goto aB
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bM)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bO+n))))
	if c6 != 0 {
		goto aC
	}
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bP)
	ap = n + bP
	if ao <= ap {
		goto i
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bO))))
	if c7 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	z = n + 2
	goto c
az:
	ao = bL
	goto aA
aB:
	z = n
	goto c
aC:
	z = n
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	z = ap
	goto c
av:
	at = aq
	bU = n + 1
	goto ay
aw:
	ar = 2
	as = aq<<7&16256 | bS
	goto h
ax:
	ar = 3
	as = bS<<7&16256 | aq<<14&2080768 | bT
	goto h
}
func Fn4068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a5
	b9 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	ca = Fn10719(m, b9)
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
	y = 16899792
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
	cx = Fn10914(m)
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
	cB = Fn11036(m, H)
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
	cG = Fn4987(m, 0, I, J, y, o)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	cK = *(*int32)(unsafe.Add(a, _consts[14]))
	al = cJ
	am = cK
	an = g + 12
	goto ao
ap:
	bd = 1
	m.StepsLeft = b - 1
	cM = Fn10891(m, al, am, bd, an)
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
	c5 = Fn10772(m, C, 141, av, v)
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
	dp = Fn10738(m, N, aF, aG)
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
	Fn5150(m, aI)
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
	dM = Fn10971(m, Q)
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
func Fn4156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[44])))
	E = bN
	F = aI
	e = aJ
	n = aK + 20091696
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
	bQ = *(*int32)(unsafe.Add(a, _consts[45]))
	T = bQ
	goto t
u:
	aN = 1
	m.StepsLeft = b - 1
	bS = Fn4117(m, T, 2, aN)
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
	aO = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[46])))
	bm = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[47])))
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
	bY = Fn4156(m, U, G, H)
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
	b1 = Fn4199(m, V)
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
	Fn4128(m, o, aa)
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
	*(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[48]))) = K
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
	a3 = *(*int32)(unsafe.Add(a, _consts[49]))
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
	av = Fn12633(m, cs, au<<2)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5009(m, 16778800, a8)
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
	cF = *(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[48])))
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
	aD = 16970109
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
	Fn5007(m, aD, af)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aK
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5010(m)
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
func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bb = Fn7566(m, p)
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
	bj = *(*int32)(unsafe.Add(a, _consts[50]))
	B = bj
	Y = aI
	goto u
v:
	m.StepsLeft = b - 1
	Fn4979(m, B, 16863570, 0)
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
	bs = Fn4211(m, E, aa, ab, F)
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
func Fn4358(m *base.Module, l0 int32) int32 {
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
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aQ
	fm = *(*int64)(unsafe.Add(a, _consts[52]))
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
	cz = Fn5715(m, 48)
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
	cC = Fn5715(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 19474448
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	aY = B
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	goto s
t:
	an = 1
	m.StepsLeft = b - 1
	cR = Fn9325(m, F, d, an)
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
	Fn4359(m, T, c)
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
	Fn5740(m, c7, int32(int64(be)+int64(int32(12)<<(uint(as)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = c9
	goto H
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(as<<3)+uint32(_consts[53])))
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
	dq = *(*int32)(unsafe.Add(a, _consts[54]))
	at = dq
	goto aI
aJ:
	m.StepsLeft = b - 1
	ds = Fn3907(m, at, W)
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
	dW = Fn9308(m, 19474448, Y)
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
	ec = Fn9325(m, C, d, bs)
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
	bu = *(*int32)(unsafe.Add(a, _consts[49]))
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
	ei = Fn5522(m, ay)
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
	ax = Fn11031(m)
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
	eh = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn4359(m, ad, c)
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
	bL = *(*int32)(unsafe.Add(a, _consts[49]))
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
	eA = Fn5522(m, aJ)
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
	aI = Fn11031(m)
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
	ez = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aL = 16801685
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
	Fn5007(m, aL, ag)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bq
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5010(m)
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
	Fn5740(m, fa, int32(int64(bV)+int64(int32(12)<<(uint(aN)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, aM, 24)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = b
	return fc
br:
	fb = *(*int32)(unsafe.Add(a, uint32(aN<<3)+uint32(_consts[53])))
	bV = fb << 2
	goto bs
}
func Fn4456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bk, bl, bm, bn, bo, G, bp, bq, br, bs, j, e, aD, x, bt int32
	var bu, bv, bw, bx, by, bz, h, bA, H, bB, aE, aF, bC, aG, bD, bE int32
	var I, y, bF, aH, bG, bH, J, bI, aI, bJ, bK, K, L, bL, bM, aJ int32
	var bN, aj, bO, aK, d, c, N, k, bP, bQ, O, bR, bS, bT, ak, bU int32
	var P, bV, aL, Q, bW, aM, bX, R, al, bY, am, bZ, b0, b1, b2, b3 int32
	var aN, b4, b5, an, aO, b6, b7, b8, b9, ca, cb, cc, aP, cd, l, aQ int32
	var ce, cf, cg, u, S, aR, ch, v, aS, ci, cj, ao, ap, ck, aT, aU int32
	var cl, cm, aV, cn, aW, aq, co, cp, cq, cr, cs, ct, cu, aX, cv, cw int32
	var cx, z, cy, T, cz, aY, U, cA, cB, V, cC, aZ, cD, cE, W, cF int32
	var a0, X, cG, cH, cI, ar, cJ, a1, n, A, cK, cL, g, Y, cM, cN int32
	var cO, as, cP, a2, at, f, cQ, au, cR, cS, cT, a3, Z, cU, a4, cV int32
	var av, aw, B, cW, aa, cX, cY, cZ, c0, c1, C, c2, c3, c4, c5, c6 int32
	var w, ab, a5, a6, a7, c7, c8, c9, da, db, dc, dd, ax, de, df, t int32
	var a8, D, ac, ad, dg, a9, dh, di, E, dj, ay, dk, az, ae, dl, dm int32
	var ba, af, bb, dn, aA, do, dp, aB, dq, bc, bd, be, dr, bf, bg, bh int32
	var ds, dt, du, dv, dw, dx, F, dy, dz, dA, bi, dB, bj, dC, aC, dD int32
	var ag, dE, i, dF, o, p, q, r, s, dG, dH, dI, dJ, dK, dL, ah int32
	var dM, dN, dO int32
	var dP, dQ float64
	ai = 0
	bk = m.G1
	if bk == 2 {
		goto s
	}
	j = l0
	e = l1
	aD = ai
	x = ai
t:
	bt = m.G1
	if bt == 2 {
		goto u
	}
	h = ai
v:
	bA = m.G1
	if bA != 0 {
		goto w
	}
	H = base.B2i32(e == 0)
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	I = H
	y = x
z:
	bF = m.G1
	aH = 0
	if base.B2i32(bF == aH)|base.B2i32(h == aH) != 0 {
		goto A
	}
	J = I
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	K = j
	L = e
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aj = K
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	d = aj
	c = L
	N = J
	k = y
f:
	bP = m.G1
	if bP == 0 {
		goto H
	}
	O = N
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	ak = O
K:
	bU = m.G1
	if bU != 0 {
		goto L
	}
	P = base.B2i32(ak == 0)
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	Q = P
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	al = Q
Q:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	T = al
S:
	cz = m.G1
	if cz == 0 {
		goto T
	}
	U = T
g:
	cA = m.G1
	if cA == 0 {
		goto U
	}
	V = U
V:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
	W = V
X:
	cF = m.G1
	if W != 0 {
		goto Y
	}
	a0 = 1
Z:
	if a0 == 0 {
		n = d
		A = W
		goto d
	}
	X = W
i:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 5) != 0 {
		goto aa
	}
	ar = d
ab:
	cJ = m.G1
	if cJ == 0 {
		goto ac
	}
	n = ar
	A = X
d:
	cK = m.G1
	if cK == 0 {
		goto ad
	}
	g = A
	Y = k
ae:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
	as = c
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
	at = n
	f = as
ai:
	cQ = m.G1
	if cQ == 0 {
		goto aj
	}
	aw = at
	B = g
ak:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 7) != 0 {
		goto al
	}
	bj = aw
am:
	dC = m.G1
	if dC == 0 {
		goto an
	}
	aC = B
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
aq:
	ag = aC
h:
	dE = m.G1
	if dE == 0 {
		goto ar
	}
	i = ag
a:
	dF = m.G1
	if dF == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	br = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = bp
	e = bs
	aD = bq
	x = br
	goto t
b:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = s
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = r
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	m.StepsLeft = b
	return 0
u:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto v
w:
	H = aD
	goto x
y:
	if H != 0 {
		d = j
		c = e
		N = H
		k = x
		goto f
	}
	aE = e & 3
	if aE != 0 {
		d = j
		c = e
		N = aE
		k = x
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = base.B2i32(aF&31 != 14)
	if aF&31 != 14 {
		d = j
		c = e
		N = bC
		k = x
		goto f
	}
	aG = 12
	bD = *(*int32)(unsafe.Add(a, uint32(e+aG)))
	bE = *(*int32)(unsafe.Add(a, uint32(j+aG)))
	I = bE
	y = bD
	goto z
A:
	m.StepsLeft = b - 1
	bG = Fn4432(m, I, y)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = j
		p = e
		q = I
		r = y
		s = 0
		goto b
	}
	J = bG
	goto B
C:
	if J != 0 {
		aI = 16
		bJ = *(*int32)(unsafe.Add(a, uint32(e+aI)))
		bK = *(*int32)(unsafe.Add(a, uint32(j+aI)))
		K = bK
		L = bJ
		goto D
	}
	m.StepsLeft = b
	return 0
E:
	m.StepsLeft = b - 1
	bM = Fn4432(m, K, L)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bN = m.G1
	if bN == aJ {
		o = K
		p = L
		q = J
		r = y
		s = aJ
		goto b
	}
	aj = bM
	goto F
G:
	if aj != 0 {
		goto at
	}
	aK = 0
au:
	m.StepsLeft = b
	return aK
at:
	aK = 6
	goto au
H:
	bQ = *(*int32)(unsafe.Add(a, _consts[56]))
	O = bQ
	goto I
J:
	m.StepsLeft = b - 1
	bS = Fn7537(m, c, O)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = d
		p = c
		q = O
		r = k
		s = 2
		goto b
	}
	ak = bS
	goto K
L:
	P = ak
	goto M
N:
	if P != 0 {
		X = P
		goto i
	}
	aL = c & 1
	if aL != 0 {
		n = d
		A = aL
		goto d
	}
	Q = base.B2i32(c == 0)
	goto O
P:
	if Q != 0 {
		U = Q
		goto g
	}
	aM = c & 2
	if aM != 0 {
		U = aM
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bX&31 - 4
	switch R {
	case 0, 6, 11:
		n = d
		A = R
		goto d
	default:
		U = R
		goto g
	case 10:
	}
	al = R
	goto Q
R:
	am = 0
	bZ = m.G1
	if bZ == 2 {
		goto av
	}
	an = c
	aO = am
aw:
	b6 = m.G1
	if b6 == 2 {
		goto ax
	}
	aP = am
ay:
	cd = m.G1
	if cd == 0 {
		goto az
	}
	u = an
	S = aO
	aR = am
aA:
	ch = m.G1
	if ch == 0 {
		goto aB
	}
	ap = S
aC:
	ck = m.G1
	aT = 0
	if base.B2i32(ck == aT)|base.B2i32(aP == aT) != 0 {
		goto aD
	}
	aV = u
aE:
	cn = m.G1
	if cn != 0 {
		goto aF
	}
	aW = base.B2i32(aV != 0)
aG:
	aq = aW
j:
	co = m.G1
	if co == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cy = m.G1
	if cy == 1 {
		o = d
		p = c
		q = al
		r = k
		s = 3
		goto b
	}
	T = z
	goto S
av:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	an = b4
	aO = b5
	goto aw
aI:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = u
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ap
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	z = 0
	goto c
ax:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aP = cc
	goto ay
az:
	l = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if l&1 != 0 {
		goto k
	}
	aQ = l & 2
	if l == 0 {
		goto l
	}
	if aQ != 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	switch ce&31 - 4 {
	case 0:
		goto aJ
	default:
	case 6:
		goto k
	case 11:
		goto aK
	}
l:
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	u = l
	S = cg & 32
	aR = aQ
	goto aA
aK:
	cf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	z = base.B2i32(cf == 1)
	goto c
aJ:
	dP = *(*float64)(unsafe.Add(a, uint32(l+12)))
	z = base.F64_eq(dP, float64(0))
	goto c
k:
	z = base.B2i32(l == 1)
	goto c
aB:
	if S != 0 {
		ao = S
		goto m
	}
	v = 0
	if base.B2i32(aR == v) == base.B2i32(u == v) {
		aq = v
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	if aS == ci {
		ao = v
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, _consts[58]))
	if cj == aS {
		aq = v
		goto j
	}
	ao = v
m:
	ap = ao
	goto aC
aD:
	aU = 1
	m.StepsLeft = b - 1
	cl = Fn10770(m, u, aU)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aU {
		goto aI
	}
	aV = cl
	goto aE
aF:
	aW = ap
	goto aG
aH:
	z = aq
	goto c
T:
	aY = base.B2i32(T == 0)
	if T == 0 {
		X = aY
		goto i
	}
	n = d
	A = aY
	goto d
U:
	cB = *(*int32)(unsafe.Add(a, _consts[59]))
	V = cB
	goto V
W:
	aZ = 0
	m.StepsLeft = b - 1
	cD = Fn10772(m, c, V, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		o = d
		p = c
		q = V
		r = k
		s = 4
		goto b
	}
	W = cD
	goto X
Y:
	a0 = cF
	goto Z
aa:
	m.StepsLeft = b - 1
	cH = Fn4432(m, c, d)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		o = d
		p = c
		q = X
		r = k
		s = 5
		goto b
	}
	ar = cH
	goto ab
ac:
	if ar != 0 {
		goto aL
	}
	a1 = 0
aM:
	i = a1
	goto a
aL:
	a1 = 6
	goto aM
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(n+12)))
	g = 0
	Y = cL
	goto ae
af:
	m.StepsLeft = b - 1
	cN = Fn4432(m, Y, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		o = n
		p = c
		q = g
		r = Y
		s = 6
		goto b
	}
	as = cN
	goto ag
ah:
	if as == 0 {
		i = g
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	at = a2 & 1
	f = a2
	goto ai
aj:
	if at != 0 {
		goto n
	}
	au = f & 2
	if f == 0 {
		goto o
	}
	if au != 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cR&31 - 4 {
	case 0:
		aC = g
		goto ao
	default:
	case 6:
		goto n
	case 11:
		goto aN
	}
o:
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if cT&32 != 0 {
		av = au
		goto p
	}
	a3 = 0
	if base.B2i32(au == a3) == base.B2i32(f == a3) {
		i = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cU = *(*int32)(unsafe.Add(a, _consts[11]))
	if Z == cU {
		av = Z
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[58]))
	cV = base.B2i32(a4 == Z)
	if a4 == Z {
		i = 0
		goto a
	}
	av = cV
p:
	aw = av
	B = 0
	goto ak
aN:
	cS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cS == 1 {
		ag = g
		goto h
	}
	i = g
	goto a
n:
	if f == 1 {
		ag = g
		goto h
	}
	i = g
	goto a
al:
	aa = 0
	cX = m.G1
	if cX == 2 {
		goto aO
	}
	w = f
	ab = 1
	a5 = aa
	a6 = aa
	a7 = aa
aP:
	c7 = m.G1
	if c7 == 2 {
		goto aQ
	}
	ax = aa
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	D = a5
	ac = a6
	ad = a7
aT:
	dg = m.G1
	a9 = 0
	if base.B2i32(dg == a9)|base.B2i32(ax == a9) != 0 {
		goto aU
	}
	E = ac
aV:
	dj = m.G1
	if dj != 0 {
		goto aW
	}
	ay = base.B2i32(E == 0)
aX:
	dk = m.G1
	if dk == 0 {
		goto aY
	}
	bb = E
aZ:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ax == 1) != 0 {
		goto a0
	}
	aB = w
a1:
	dq = m.G1
	if dq != 0 {
		goto a2
	}
	if aB&-3 != 0 {
		goto a3
	}
	bc = 0
a4:
	bd = bc
a5:
	be = bd
a6:
	dr = m.G1
	if dr == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dB = m.G1
	if dB == 1 {
		o = aw
		p = f
		q = B
		r = Y
		s = 7
		goto b
	}
	bj = bi
	goto am
aO:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 20
	c1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	w = c2
	ab = c6
	a5 = c3
	a6 = c4
	a7 = c5
	goto aP
r:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(F))) = w
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bg
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	bi = 0
	goto q
aQ:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ax = dd
	goto aR
aS:
	df = m.G0
	t = df - 32
	m.G0 = t
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 303130
	D = t
	ac = a8
	ad = t + 8
	goto aT
aU:
	m.StepsLeft = b - 1
	dh = Fn10771(m, ac, w, 140, ad)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		bf = ac
		bg = ad
		bh = 0
		goto r
	}
	E = dh
	goto aV
aW:
	ay = ad
	goto aX
aY:
	if ay != 0 {
		af = E
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if az == 0 {
		af = az
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(az+8)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dl&15 != 1 {
		af = ae
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if dm != 3633 {
		af = ae
		goto e
	}
	if w == ab {
		goto a8
	}
	ba = 0
a9:
	be = ba
	goto a6
e:
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	bb = af
	goto aZ
a8:
	ba = 6
	goto a9
a0:
	aA = 1
	m.StepsLeft = b - 1
	do = Fn10772(m, w, 140, aA, D)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == aA {
		bf = bb
		bg = ay
		bh = aA
		goto r
	}
	aB = do
	goto a1
a2:
	bd = aB
	goto a5
a3:
	bc = 6
	goto a4
a7:
	m.G0 = D + 32
	bi = be
	goto q
an:
	if bj != 0 {
		ag = B
		goto h
	}
	i = B
	goto a
ap:
	dQ = *(*float64)(unsafe.Add(a, uint32(f+12)))
	if base.F64_ne(dQ, float64(0)) != 0 {
		i = aC
		goto a
	}
	goto aq
ar:
	m.StepsLeft = b
	return 6
as:
	m.StepsLeft = b
	return i
}
func Fn4491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, H, p, c, q, r, ak, al, am, I, J, s, an, g, K, t int32
	var ao, ap, aq, L, ar, N, O, P, d, u, v, as, at, au, Q, R int32
	var w, av, h, S, e, aw, ax, T, ay, x, U, y, az, V, aA, W int32
	var X, aB, z, Y, Z, f, A, B, aC, aD, aE, aa, ab, C, aF, i int32
	var ac, D, aG, aH, aI, ad, aJ, ae, af, ag, E, j, F, aK, aL, aM int32
	var ah, ai, G, aN, k, aO, aj, aP, l, n int32
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p != 46 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = 46
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + L
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = ar + L
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((P-58)&255) < 246 {
		l = N
		goto a
	}
	d = P
	u = O
	v = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((d-58)&255) <= 245 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(d)
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = au
	R = 0
o:
	w = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = av
	u = w
	v = R
	goto m
b:
	m.StepsLeft = b
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - 1
	n = o
	goto b
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = aP
	goto a
d:
	if e&223 != 69 {
		D = e
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(e)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax + T
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = ay + T
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch y - 43 {
	case 0, 2:
		goto p
	default:
		z = y
		Y = U
		Z = x
	}
q:
	if uint32((z-58)&255) < 246 {
		l = Z
		goto a
	}
	f = z
	A = Y
	B = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((f-58)&255) <= 245 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(f)
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = aE
	ab = 0
t:
	C = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	f = aF
	A = C
	B = ab
	goto r
k:
	if uint32((p-58)&255) < 246 {
		n = o
		goto b
	}
	c = p
	q = H
	r = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((c-58)&255) <= 245 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c)
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = am
	J = 0
w:
	s = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	c = an
	q = s
	r = J
	goto u
f:
	if t&255 != 46 {
		e = t
		goto d
	}
	goto l
g:
	g = q - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K == 95 {
		g = g - 1
		goto x
	}
	t = K
	goto f
y:
	if r == 0 {
		t = c
		goto f
	}
	goto g
v:
	if c&255 != 95 {
		goto y
	}
	if r == 0 {
		I = q
		J = 1
		goto w
	}
	if l1 == 0 {
		goto g
	}
	n = o
	goto b
h:
	h = u - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 95 {
		h = h - 1
		goto z
	}
	e = S
	goto d
A:
	if l1 != 0 {
		goto c
	}
	goto h
B:
	if v == 0 {
		e = d
		goto d
	}
	goto h
n:
	if d&255 != 95 {
		goto B
	}
	if v != 0 {
		goto A
	}
	Q = u
	R = 1
	goto o
e:
	if D&255 != 47 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = 47
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + ad
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = aJ + ad
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((ag-58)&255) < 246 {
		l = ae
		goto a
	}
	E = af
	j = ag
	F = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((j-58)&255) <= 245 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(j)
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = aM
	ai = 0
F:
	G = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	E = G
	j = aN
	F = ai
	goto D
p:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = az + V
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = aA + V
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	z = aB
	Y = X
	Z = W
	goto q
i:
	i = A - 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 95 {
		i = i - 1
		goto G
	}
	D = ac
	goto e
H:
	if B == 0 {
		D = f
		goto e
	}
	goto i
s:
	if f&255 != 95 {
		goto H
	}
	if B == 0 {
		aa = A
		ab = 1
		goto t
	}
	if l1 == 0 {
		goto i
	}
	goto c
C:
	m.StepsLeft = b
	return 1
j:
	k = E - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = 1
	if aO == 95 {
		k = k - aj
		goto I
	}
	n = aj
	goto b
J:
	if l1 != 0 {
		goto c
	}
	goto j
K:
	if F != 0 {
		goto j
	}
	m.StepsLeft = b
	return 1
E:
	if j&255 != 95 {
		goto K
	}
	if F != 0 {
		goto J
	}
	ah = E
	ai = 1
	goto F
}
func Fn4540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var g, j, o, h, aD, aE, aF, aG, aH, bJ, bK, bL, bM, bN, bO, bP int32
	var y, bQ, aI, U, V, bR, W, aJ, bS, bT, z, aK, bU, bV, A, aL int32
	var bW, bX, X, t, bY, bZ, B, C, d, e, D, q, b0, aM, b1, Y int32
	var b2, aN, aO, b3, b4, aP, aQ, Z, E, aa, b5, aR, b6, b7, ab, b8 int32
	var p, u, f, b9, F, ca, cb, cc, cd, aS, aT, ac, aU, v, ce, ad int32
	var cf, G, w, cg, aV, ch, H, ci, cj, ck, cl, cm, I, cn, co, cp int32
	var cq, k, aW, aX, ae, cr, cs, ct, cu, cv, cw, cx, af, cy, cz, aY int32
	var aZ, J, ag, cA, a0, ah, cB, a1, cC, cD, ai, cE, a2, cF, cG, cH int32
	var cI, a3, K, aj, ak, cJ, cK, a4, cL, al, cM, cN, a5, a6, a7, a8 int32
	var cO, cP, cQ, cR, cS, cT, L, cU, cV, cW, a9, ba, cX, bb, s, cY int32
	var am, cZ, an, c0, x, N, c1, bc, c2, O, c3, c4, c5, c6, c7, P int32
	var c8, c9, da, db, l, bd, be, ao, dc, dd, de, df, dg, dh, di, ap int32
	var dj, dk, bf, bg, Q, aq, dl, bh, ar, dm, bi, dn, do, as, dp, bj int32
	var dq, dr, ds, dt, bk, R, at, au, du, dv, bl, dw, av, dx, dy, bm int32
	var bn, bo, bp, dz, dA, dB, dC, dD, dE, S, dF, dG, dH, bq, dI, br int32
	var aw, dJ, bs, dK, bt, T, dL, bu, c, dM, ax, ay, az, aA, aB, aC int32
	var dN, dO, dP, dQ, dR, dS, n, dT, dU, dV int32
	r = 0
	bv = m.G1
	if bv == 2 {
		goto l
	}
	g = l0
	j = l1
	o = l2
	h = l3
	aD = r
	aE = r
	aF = r
	aG = r
	aH = r
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	y = r
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	U = aD
	V = aE
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	C = U
	d = V
	e = aF
	D = aG
	q = aH
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	Z = g
	E = C
	aa = D
u:
	b5 = m.G1
	aR = 0
	if base.B2i32(b5 == aR)|base.B2i32(y == aR) != 0 {
		goto v
	}
	ab = Z
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	p = ab
	u = E
	f = aa
b:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	ac = o
	aU = h
	v = u
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	G = ac
	w = aU
B:
	cg = m.G1
	if w != 0 {
		goto C
	}
	aV = 1
D:
	if aV != 0 {
		goto E
	}
	s = w
F:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	am = base.B2i32(f&q == 0)
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	x = am
	N = v
J:
	c1 = m.G1
	if x != 0 {
		goto K
	}
	bc = 1
L:
	if bc != 0 {
		goto M
	}
	aw = x
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
	bs = N
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	bt = bs
R:
	T = bt
d:
	dL = m.G1
	if dL != 0 {
		goto S
	}
	bu = 0
T:
	c = bu
a:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 36
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = bA
	j = bI
	o = bB
	h = bC
	aD = bD
	aE = bE
	aF = bF
	aG = bG
	aH = bH
	goto m
e:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aC
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = q
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 36
	m.StepsLeft = b
	return 0
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	y = bP
	goto o
p:
	aI = 0
	U = aI
	V = base.B2i32(o|h < aI)
	goto q
r:
	if V != 0 {
		c = U
		goto a
	}
	if o == h {
		goto V
	}
	z = 0
	if o < z {
		A = z
		goto f
	}
	aK = o & 16777215
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	if bU <= aK {
		A = 0
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[6])))
	A = bV
f:
	if h < 0 {
		X = z
		goto g
	}
	aL = h & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[5]))
	if bW <= aL {
		X = z
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[6])))
	X = bX
g:
	t = 0
	if j == t {
		B = t
		goto c
	}
	if j&3 != 0 {
		B = t
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if bY&31 != 5 {
		B = t
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bZ != 0 {
		B = 1
		goto c
	}
	m.StepsLeft = b
	return A
V:
	W = 0
	if h < W {
		c = W
		goto a
	}
	aJ = h & 16777215
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	if bS <= aJ {
		c = W
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[6])))
	m.StepsLeft = b
	return bT
c:
	C = base.B2i32(g == 0)
	d = A
	e = X
	D = t
	q = B
	goto s
t:
	if C != 0 {
		p = g
		u = C
		f = D
		goto b
	}
	aM = g & 3
	if aM != 0 {
		p = g
		u = aM
		f = D
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = base.B2i32(b1&31 == 5)
	b2 = base.B2i32(q&Y == 0)
	if q&Y == 0 {
		p = g
		u = b2
		f = Y
		goto b
	}
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO != 0 {
		p = g
		u = aO
		f = aN
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if b3 != 1 {
		goto W
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	aP = 0
	aQ = base.B2i32(b4&1 == aP)
	if aQ == aP {
		goto X
	}
	Z = aQ
	E = d
	aa = aN
	goto u
W:
	m.StepsLeft = b
	return e
X:
	m.StepsLeft = b
	return e
v:
	m.StepsLeft = b - 1
	b6 = Fn9433(m, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = Z
		ay = o
		az = h
		aA = E
		aB = aa
		aC = 0
		goto e
	}
	ab = b6
	goto w
x:
	if ab != 0 {
		c = E
		goto a
	}
	m.StepsLeft = b
	return e
y:
	F = 0
	ca = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ca != 1 {
		c = F
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if cb&1 != 0 {
		c = F
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cc != 1 {
		c = F
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if cd&1 != 0 {
		c = F
		goto a
	}
	aS = base.B2i32(q == 0)
	if aS&base.B2i32(h == 2) != 0 {
		goto Y
	}
	aT = base.B2i32(f == 0)
	if aT&base.B2i32(o == 2) != 0 {
		goto Z
	}
	ac = base.B2i32(f|q == 0)
	aU = aT
	v = aS
	goto z
Y:
	m.StepsLeft = b
	return d
Z:
	m.StepsLeft = b
	return e
A:
	if ac != 0 {
		T = v
		goto d
	}
	if f != 0 {
		goto aa
	}
	ad = j
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	G = ad
	w = cf & 3145728
	goto B
aa:
	ad = p
	goto ab
C:
	aV = cg
	goto D
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(y == 1) != 0 {
		goto ac
	}
	bb = w
ad:
	s = bb
	goto F
ac:
	H = 0
	ci = m.G1
	if ci == 2 {
		goto ae
	}
	k = G
	aW = H
	aX = H
	ae = H
af:
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	af = H
ah:
	cy = m.G1
	if cy == 0 {
		goto ai
	}
	J = aW
	ag = aX
aj:
	cA = m.G1
	if J != 0 {
		goto ak
	}
	a0 = 1
al:
	ah = 0
	cB = m.G1
	if base.B2i32(cB == ah)|base.B2i32(af == ah) != 0 {
		goto am
	}
	a1 = ah
an:
	if a1 != 0 {
		goto ao
	}
	ai = ag
ap:
	cE = m.G1
	if cE == 0 {
		goto aq
	}
	K = J
	aj = ai
	ak = ae
ar:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(af == 1) != 0 {
		goto as
	}
	al = K
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = 1
	cX = m.G1
	if cX == ba {
		ax = p
		ay = G
		az = w
		aA = v
		aB = f
		aC = ba
		goto e
	}
	bb = a9
	goto ad
ae:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	co = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k = cn
	aW = cq
	aX = co
	ae = cp
	goto af
i:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = a8
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a7
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	a9 = 0
	goto h
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	af = cx
	goto ah
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = 127
	aZ = int32(uint32(cz)>>22) & aY
	J = base.B2i32(aZ != aY)
	ag = aZ
	goto aj
ak:
	a0 = cA
	goto al
am:
	a1 = a0
	goto an
ao:
	m.StepsLeft = b - 1
	cC = Fn4504(m, k)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		a5 = J
		a6 = ag
		a7 = ae
		a8 = 0
		goto i
	}
	ai = cC
	goto ap
aq:
	a2 = k + 16
	m.StepsLeft = b - 1
	cF = Fn4511(m, ai)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cH&32 != 0 {
		goto av
	}
	a3 = a2
aw:
	K = a3
	aj = cF
	ak = cG
	goto ar
av:
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cI
	goto aw
as:
	m.StepsLeft = b - 1
	cK = Fn9431(m, K, ak, aj)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cL = m.G1
	if cL == a4 {
		a5 = K
		a6 = aj
		a7 = ak
		a8 = a4
		goto i
	}
	al = cK
	goto at
au:
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cN&-3145729 | al
	a9 = al
	goto h
G:
	am = G
	goto H
I:
	if am != 0 {
		bs = v
		goto P
	}
	if f != 0 {
		goto ax
	}
	an = p
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	x = c0 & 3145728
	N = an
	goto J
ax:
	an = j
	goto ay
K:
	bc = c1
	goto L
M:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(y == 2) != 0 {
		goto az
	}
	br = x
aA:
	aw = br
	goto N
az:
	O = 0
	c3 = m.G1
	if c3 == 2 {
		goto aB
	}
	l = N
	bd = O
	be = O
	ao = O
aC:
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	ap = O
aE:
	dj = m.G1
	if dj == 0 {
		goto aF
	}
	Q = bd
	aq = be
aG:
	dl = m.G1
	if Q != 0 {
		goto aH
	}
	bh = 1
aI:
	ar = 0
	dm = m.G1
	if base.B2i32(dm == ar)|base.B2i32(ap == ar) != 0 {
		goto aJ
	}
	bi = ar
aK:
	if bi != 0 {
		goto aL
	}
	as = aq
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	R = Q
	at = as
	au = ao
aO:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ap == 1) != 0 {
		goto aP
	}
	av = R
aQ:
	dx = m.G1
	if dx == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dI = m.G1
	if dI == 1 {
		ax = p
		ay = x
		az = s
		aA = N
		aB = f
		aC = 2
		goto e
	}
	br = bq
	goto aA
aB:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	da = *(*int32)(unsafe.Add(a, uint32(P)+12))
	db = *(*int32)(unsafe.Add(a, uint32(P)+4))
	l = c8
	bd = db
	be = c9
	ao = da
	goto aC
k:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bp
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bo
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	bq = 0
	goto j
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ap = di
	goto aE
aF:
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = 127
	bg = int32(uint32(dk)>>22) & bf
	Q = base.B2i32(bg != bf)
	aq = bg
	goto aG
aH:
	bh = dl
	goto aI
aJ:
	bi = bh
	goto aK
aL:
	m.StepsLeft = b - 1
	dn = Fn4504(m, l)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bm = Q
		bn = aq
		bo = ao
		bp = 0
		goto k
	}
	as = dn
	goto aM
aN:
	bj = l + 16
	m.StepsLeft = b - 1
	dq = Fn4511(m, as)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ds&32 != 0 {
		goto aS
	}
	bk = bj
aT:
	R = bk
	at = dq
	au = dr
	goto aO
aS:
	dt = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dt
	goto aT
aP:
	m.StepsLeft = b - 1
	dv = Fn9431(m, R, au, at)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dw = m.G1
	if dw == bl {
		bm = R
		bn = at
		bo = au
		bp = bl
		goto k
	}
	av = dv
	goto aQ
aR:
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dy&-3145729 | av
	bq = av
	goto j
O:
	if aw != s {
		goto aU
	}
	if s != 1048576 {
		T = d
		goto d
	}
	c = d
	goto a
aU:
	if s == 1048576 {
		c = e
		goto a
	}
	if aw != 1048576 {
		T = d
		goto d
	}
	c = d
	goto a
Q:
	if s == 1048576 {
		c = e
		goto a
	}
	bt = e
	goto R
S:
	bu = T
	goto T
U:
	m.StepsLeft = b
	return c
}
func Fn5265(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cv, cw, cx, cy, cz, v, cA, cB, cC, cD, cE, cF, c, bh, T int32
	var bi, r, s, cG, cH, cI, cJ, cK, cL, cM, h, cN, cO, bj, U, d int32
	var cP, bk, V, bl, E, W, cQ, bm, aw, cR, bn, cS, cT, X, cU, cV int32
	var cW, cX, cY, Y, cZ, c0, c1, c2, t, w, F, bo, c3, c4, c5, c6 int32
	var c7, c8, c9, ax, da, x, db, dc, bp, bq, br, Z, aa, dd, ay, bs int32
	var de, bt, df, dg, dh, bu, di, bv, ab, ac, dj, dk, az, dl, bw, dm int32
	var dn, bx, by, bz, bA, do, dp, dq, dr, ds, dt, ad, du, dv, dw, bB int32
	var bC, dx, i, dy, bD, dz, dA, bE, aA, bF, dB, bG, aB, aC, bH, e int32
	var f, aD, dC, dD, aE, ae, dE, dF, dG, bI, dH, aF, bJ, aG, bK, aH int32
	var af, aI, dI, dJ, dK, G, H, I, J, dL, dM, dN, aJ, aK, aL, aM int32
	var dO, bL, dP, dQ, dR, dS, dT, dU, dV, bM, dW, dX, dY, dZ, d0, d1 int32
	var d2, bN, d3, d4, aN, d5, bO, bP, d6, d7, d8, d9, ea, eb, ec, bQ int32
	var ed, ee, ef, eg, eh, ei, ej, ag, K, ah, aO, ek, ai, el, aP, L int32
	var em, aQ, bR, en, eo, aR, bS, ep, eq, aS, bT, er, es, bU, aj, et int32
	var aT, aU, ak, aV, eu, ev, ew, y, z, g, N, O, ex, ey, aW, bV int32
	var ez, bW, eA, eB, aX, bX, eC, al, am, an, ao, eD, aY, eE, eF, eG int32
	var eH, eI, A, eJ, eK, eL, eM, eN, eO, aZ, a0, a1, ap, bY, bZ, eP int32
	var eQ, eR, eS, eT, eU, eV, b0, eW, eX, a2, b1, a3, a4, eY, b2, eZ int32
	var e0, b3, e1, e2, e3, e4, e5, e6, e7, B, e8, e9, fa, b4, fb, q int32
	var fc, aq, fd, P, fe, ar, ff, as, fg, at, fh, a5, C, b5, b6, b7 int32
	var b8, a6, b9, ca, cb, a7, cc, cd, fi, Q, ce, fj, au, R, S, fk int32
	var fl, fm, a8, fn, cf, a9, ba, fo, cg, bb, ch, ci, bc, cj, ck, cl int32
	var fp, cm, cn, bd, co, fq, fr, fs, ft, fu, fv, cp, fw, fx, av, be int32
	var fy, fz, fA, fB, fC, fD, fE, bf, fF, cq, fG, fH, bg, fI, cr, fJ int32
	var fK, cs, ct, fL, fM, fN, fO, fP, fQ, cu, fR, fS, fT, fU, fV, j int32
	var k, l, n, o, p, fW, fX, fY, fZ, f0, f1, D, f2, f3, f4 int32
	u = 0
	cv = m.G1
	if cv == 2 {
		goto m
	}
	c = l0
	bh = u
	T = u
	bi = u
	r = u
	s = u
n:
	cG = m.G1
	if cG == 2 {
		goto o
	}
	h = u
p:
	cN = m.G1
	if cN == 0 {
		goto q
	}
	U = bh
	d = bi
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	E = U
	W = T
t:
	cQ = m.G1
	if E != 0 {
		goto u
	}
	bm = 1
v:
	aw = 0
	cR = m.G1
	if base.B2i32(cR == aw)|base.B2i32(h == aw) != 0 {
		goto w
	}
	bn = aw
x:
	if bn != 0 {
		goto y
	}
z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	i = W
B:
	dy = m.G1
	if dy == 0 {
		goto C
	}
	e = E
	f = r
	aD = s
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	ae = aD
F:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	dG = m.G1
	if dG == 0 {
		y = c
		z = e
		g = i
		N = f
		O = ae
		goto b
	}
	bI = ae
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	aH = i
	af = f
	aI = bI
K:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	G = e
	H = aH
	I = af
	J = aI
e:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	aJ = G
	aK = H
	aL = I
	aM = J
R:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	ej = m.G1
	if ej == 0 {
		goto U
	}
	ag = aJ
	K = aK
	ah = aL
	aO = aM
V:
	ek = m.G1
	if ek == 0 {
		goto W
	}
	ak = c
	aV = K
X:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	ew = m.G1
	if ew == 0 {
		goto aa
	}
	y = ak
	z = ag
	g = aV
	N = ah
	O = aO
b:
	ex = m.G1
	if ex == 0 {
		goto ab
	}
	al = y
	am = z
	an = N
	ao = O
ac:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
	q = al
ae:
	fc = m.G1
	if fc != 0 {
		goto af
	}
	aq = base.B2i32(q == 0)
ag:
	fd = m.G1
	if fd == 0 {
		goto ah
	}
	au = q
	R = aq
	S = ao
ai:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
	a8 = au
ak:
	fn = m.G1
	if fn == 0 {
		bc = a8
		cj = R
		ck = g
		cl = S
		goto al
	}
	cf = a8
	a9 = R
	ba = S
am:
	fo = m.G1
	if fo == 0 {
		goto an
	}
	ch = cf
	ci = g
ao:
	bc = ch
	cj = a9
	ck = ci
	cl = ba
al:
	fp = m.G1
	if fp == 0 {
		goto ap
	}
	cm = bc
	cn = cj
	bd = ck
	co = cl
aq:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 9) != 0 {
		goto ar
	}
as:
	fV = m.G1
	if fV == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cA
	bh = cF
	T = cE
	bi = cB
	r = cC
	s = cD
	goto n
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = p
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 24
	m.StepsLeft = b
	return 0
o:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	h = cM
	goto p
q:
	cO = m.G0
	bj = cO - 48
	m.G0 = bj
	U = base.B2i32(c == 0)
	d = bj
	goto r
s:
	if U != 0 {
		G = U
		H = T
		I = r
		J = s
		goto e
	}
	bk = c & 3
	if bk != 0 {
		G = bk
		H = T
		I = r
		J = s
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = V & 2048
	if bl != 0 {
		G = bl
		H = V
		I = r
		J = s
		goto e
	}
	E = base.B2i32(V&16415 != 16389)
	W = V
	goto t
u:
	bm = cQ
	goto v
w:
	bn = bm
	goto x
y:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = c
		k = E
		l = W
		n = r
		o = s
		p = 0
		goto a
	}
	goto z
A:
	X = 0
	cU = m.G1
	if cU == 2 {
		goto au
	}
	t = c
	w = 19359568
	F = X
	bo = X
av:
	c3 = m.G1
	if c3 == 2 {
		goto aw
	}
	ax = X
ax:
	da = m.G1
	if da != 0 {
		goto ay
	}
	x = base.B2i32(t == 0)
az:
	db = m.G1
	if db == 0 {
		goto aA
	}
	br = X
	Z = F
	aa = x
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
aD:
	de = m.G1
	bt = 0
	if base.B2i32(de == bt)|base.B2i32(ax == bt) != 0 {
		goto aE
	}
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
aH:
	dh = m.G1
	if dh == 0 {
		goto aI
	}
	ab = Z
	ac = aa
f:
	dj = m.G1
	if dj == 0 {
		goto aJ
	}
	az = w
aK:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ax == 1) != 0 {
		goto aL
	}
aM:
	dn = m.G1
	if dn == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = 1
	dx = m.G1
	if dx == bC {
		j = c
		k = E
		l = W
		n = r
		o = s
		p = bC
		goto a
	}
	i = bB
	goto B
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = cZ
	w = c0
	F = c2
	bo = c1
	goto av
h:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bA
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = by
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	bB = 0
	goto g
aw:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ax = c9
	goto ax
ay:
	x = bo
	goto az
aA:
	if x != 0 {
		ab = F
		ac = x
		goto f
	}
	if t&3 != 0 {
		ab = F
		ac = x
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	if dc&31 != 12 {
		ab = F
		ac = x
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bq = bp & -2
	br = bq
	Z = bp
	aa = bq
	goto aB
aC:
	ay = br
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == ay {
		goto aH
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if bs != 0 {
		ay = bs
		goto aO
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5019(m, aa, w)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bx = w
		by = Z
		bz = aa
		bA = 0
		goto h
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bu = t + 20
	if Z&1 != 0 {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = di
aQ:
	bB = bv
	goto g
aP:
	bv = bu
	goto aQ
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	az = dk
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5020(m, t, az)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dm = m.G1
	if dm == bw {
		bx = az
		by = ab
		bz = ac
		bA = bw
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	dz = base.B2i32(bD == 0)
	if bD == 0 {
		aJ = dz
		aK = i
		aL = r
		aM = s
		goto R
	}
	dA = m.G0
	bE = 16
	aA = dA - bE
	m.G0 = aA
	m.StepsLeft = b - 1
	bF = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bF
	dB = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	bG = *(*int32)(unsafe.Add(a, uint32(dB+8)))
	m.G0 = aA + bE
	aB = i + 8
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 0 {
		goto aR
	}
	bH = bG
aS:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	e = aC
	f = bG
	aD = aB
	goto D
aR:
	bH = aC
	goto aS
E:
	if e != 0 {
		bI = aD
		goto I
	}
	dD = base.B2i32(f == 0)
	if f == 0 {
		y = c
		z = e
		g = i
		N = f
		O = dD
		goto b
	}
	aE = f & 3
	if aE != 0 {
		y = c
		z = e
		g = i
		N = f
		O = aE
		goto b
	}
	ae = aE
	goto F
G:
	m.StepsLeft = b - 1
	Fn5546(m, c, f)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = c
		k = e
		l = i
		n = f
		o = ae
		p = 2
		goto a
	}
	goto H
J:
	aF = base.B2i32(e == f)
	if e == f {
		y = c
		z = e
		g = i
		N = f
		O = aF
		goto b
	}
	bJ = i + 16
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[60]))
	if aG != 0 {
		ag = e
		K = aG
		ah = bK
		aO = aF
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	aH = aG
	af = bK
	aI = aF
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, af, 16996173, d)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		j = c
		k = e
		l = aH
		n = af
		o = aI
		p = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		j = c
		k = G
		l = H
		n = I
		o = J
		p = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bL = 0
	dP = m.G1
	if dP == 2 {
		goto aT
	}
	bM = bL
aU:
	dW = m.G1
	if dW == 2 {
		goto aV
	}
	bN = bL
aW:
	d3 = m.G1
	if d3 == 0 {
		goto aX
	}
	aN = bM
aY:
	d5 = m.G1
	bO = 0
	if base.B2i32(d5 == bO)|base.B2i32(bN == bO) != 0 {
		goto aZ
	}
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
a2:
	ei = m.G1
	if ei == 1 {
		j = c
		k = aJ
		l = aK
		n = aL
		o = aM
		p = 5
		goto a
	}
	goto T
aT:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bM = dV
	goto aU
a3:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bP
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bQ
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aN
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bQ
	goto a2
aV:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bN = d2
	goto aW
aX:
	d4 = *(*int32)(unsafe.Add(a, _consts[60]))
	aN = d4
	goto aY
aZ:
	bP = 0
	m.StepsLeft = b - 1
	Fn4979(m, aN, 16778589, bP)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ai = 0
	el = m.G0
	aP = el - 16
	if 174 < uint32(K) {
		goto a4
	}
	L = K
a5:
	if L == 0 {
		aT = ai
		goto i
	}
	em = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(em) <= uint32(L) {
		aT = ai
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	bR = aQ + 20
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if en&1 == 0 {
		goto a6
	}
	aR = bR
a7:
	bS = int32(uint32(L) >> 9)
	ep = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ep) <= uint32(bS) {
		aj = ai
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(eq+bS<<2)))
	if aS == 0 {
		aj = ai
		goto j
	}
	bT = aS + 20
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if er&1 == 0 {
		goto a8
	}
	bU = bT
a9:
	aj = bU + L&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aP + 12
	if aj == 0 {
		goto ba
	}
	et = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aT = et
i:
	aU = aT
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	ak = d + 16
	aV = aU
	goto X
a4:
	L = int32(uint32(K) >> 4)
	goto a5
a6:
	eo = *(*int32)(unsafe.Add(a, uint32(bR)))
	aR = eo
	goto a7
a8:
	es = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = es
	goto a9
ba:
	aU = 0
	goto bb
Y:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 16996321, ak)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		j = ak
		k = ag
		l = aV
		n = ah
		o = aO
		p = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ey = m.G0
	aW = ey - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	bV = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bV
	ez = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	bW = Fn10743(m, ez)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto bc
	}
	aX = 0
bd:
	m.G0 = aW + 16
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g
	bX = g + 16
	*(*int32)(unsafe.Add(a, uint32(bX))) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = eC
	al = d + 28
	am = d + 36
	an = aX
	ao = bX
	goto ac
bc:
	eA = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+32)))
	aX = eB
	goto bd
ad:
	aY = 0
	eE = m.G1
	if eE == 2 {
		goto be
	}
	aZ = 2586
	a0 = al
	a1 = 2587
	ap = am
	bY = aY
	bZ = aY
bf:
	eP = m.G1
	if eP == 2 {
		goto bg
	}
	b0 = aY
bh:
	eW = m.G1
	if eW == 0 {
		goto bi
	}
	a3 = bY
	a4 = bZ
bj:
	eY = m.G1
	b2 = 0
	if base.B2i32(eY == b2)|base.B2i32(b0 == b2) != 0 {
		goto bk
	}
	b3 = ap
bl:
	e1 = m.G1
	if e1 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		j = al
		k = am
		l = g
		n = an
		o = ao
		p = 7
		goto a
	}
	q = b4
	goto ae
be:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 24
	eI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	eK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aZ = eJ
	a0 = eK
	a1 = eL
	ap = eM
	bY = eO
	bZ = eN
	goto bf
bn:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a3
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	b4 = 0
	goto k
bg:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	b0 = eV
	goto bh
bi:
	eX = m.G0
	a2 = eX - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	b1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b1
	a3 = b1
	a4 = a2
	goto bj
bk:
	m.StepsLeft = b - 1
	eZ = Fn5193(m, a3, aZ, a0, a1, ap)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bn
	}
	b3 = eZ
	goto bl
bm:
	m.G0 = a4 + 16
	b4 = b3
	goto k
af:
	aq = am
	goto ag
ah:
	if aq != 0 {
		cf = q
		a9 = aq
		ba = ao
		goto am
	}
	P = q + 9
	if P&3 == 0 {
		C = P
		goto c
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if fe == 0 {
		goto bo
	}
	ar = q + 10
	if ar&3 == 0 {
		C = ar
		goto c
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if ff == 0 {
		Q = ar
		goto d
	}
	as = q + 11
	if as&3 == 0 {
		C = as
		goto c
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fg == 0 {
		Q = as
		goto d
	}
	at = q + 12
	if at&3 == 0 {
		C = at
		goto c
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if fh == 0 {
		Q = at
		goto d
	}
	a5 = q + 13
	if a5&3 != 0 {
		Q = a5
		goto d
	}
	C = a5
c:
	b5 = C - 5
	b6 = C - 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 4
	b8 = b5 + b7
	a6 = b6 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ca = -2139062144
	if (16843008-b9|b9)&ca == ca {
		b5 = b8
		b6 = a6
		goto bp
	}
	cb = b8
	a7 = a6
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 1
	cd = cb + cc
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if fi != 0 {
		cb = cd
		a7 = a7 + cc
		goto bq
	}
	Q = cd
d:
	ce = Q - P
br:
	fj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	au = P
	R = ce
	S = fj
	goto ai
bo:
	ce = 0
	goto br
aj:
	m.StepsLeft = b - 1
	fl = Fn9459(m, au, R, S)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		j = au
		k = R
		l = g
		n = an
		o = S
		p = 8
		goto a
	}
	a8 = fl
	goto ak
an:
	cg = 2
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bb != 0 {
		cm = cg
		cn = a9
		bd = bb
		co = ba
		goto aq
	}
	ch = cg
	ci = bb
	goto ao
ap:
	m.G0 = d + 48
	m.StepsLeft = b
	return bc
ar:
	fr = m.G1
	if fr == 2 {
		goto bs
	}
	av = bd
	be = 16825984
bt:
	fy = m.G1
	if fy == 2 {
		goto bu
	}
	bf = 0
bv:
	fF = m.G1
	cq = 0
	if base.B2i32(fF == cq)|base.B2i32(bf == cq) != 0 {
		goto bw
	}
	bg = av
bx:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(bf == 1) != 0 {
		goto by
	}
bz:
	fK = m.G1
	if fK == 0 {
		goto bA
	}
bB:
	fU = m.G1
	if fU == 1 {
		j = cm
		k = cn
		l = bd
		n = an
		o = co
		p = 9
		goto a
	}
	goto as
bs:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(cp)))
	fx = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	av = fw
	be = fx
	goto bt
l:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ct
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cs
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = be
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	goto bB
bu:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bf = fE
	goto bv
bw:
	m.StepsLeft = b - 1
	fG = Fn5105(m, av, be)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		cs = av
		ct = 0
		goto l
	}
	bg = fG
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5150(m, bg)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fJ = m.G1
	if fJ == cr {
		cs = bg
		ct = cr
		goto l
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cM, cN, cO, cP, cQ, y, cR, cS, cT, cU, cV, c, d, bB, bC int32
	var ab, cW, cX, cY, cZ, c0, c1, c2, f, c3, c4, aT, s, g, c5, ac int32
	var ad, ae, c6, bD, aU, c7, bE, c8, c9, af, da, bF, bG, bH, aV, db int32
	var z, A, dc, bI, dd, de, bJ, df, aW, dg, B, dh, aX, di, dj, dk int32
	var dl, dm, C, dn, do, dp, dq, dr, ag, aY, aZ, a0, a1, ds, dt, du int32
	var dv, dw, dx, dy, dz, bK, bL, dA, dB, bM, dC, dD, dE, dF, dG, dH int32
	var dI, D, dJ, dK, dL, bN, dM, a2, dN, ah, dO, a3, dP, dQ, dR, dS int32
	var dT, bO, dU, dV, ai, bP, dW, dX, dY, dZ, d0, d1, d2, bQ, d3, bR int32
	var o, bS, d4, d5, d6, bT, d7, d8, a4, d9, bU, ea, eb, ec, ed, ee int32
	var ef, eg, bV, eh, ei, ej, bW, ek, bX, el, em, bY, aj, a5, p, en int32
	var ak, eo, ep, eq, er, es, al, et, eu, ev, ew, e, bZ, b0, E, ex int32
	var ey, ez, eA, eB, eC, eD, t, eE, eF, b1, b2, am, a6, eG, b3, a7 int32
	var eH, b4, eI, eJ, n, eK, an, eL, ao, b5, b6, F, a8, eM, eN, b7 int32
	var eO, G, eP, eQ, eR, ap, aq, eS, eT, eU, b8, q, u, v, w, eV int32
	var eW, eX, ar, eY, eZ, e0, b9, e1, H, I, J, K, L, e2, e3, e4 int32
	var e5, e6, e7, as, e8, e9, fa, ca, fb, a9, fc, at, au, ba, fd, av int32
	var fe, ff, fg, fh, fi, bb, fj, fk, fl, N, cb, cc, fm, fn, fo, fp int32
	var fq, fr, fs, O, ft, fu, cd, ce, r, cf, P, fv, fw, fx, cg, fy int32
	var fz, bc, fA, aw, fB, Q, fC, fD, ch, fE, ax, fF, ci, fG, ay, fH int32
	var fI, fJ, bd, fK, be, fL, fM, fN, az, aA, aB, fO, fP, fQ, fR, fS int32
	var fT, bf, fU, fV, fW, cj, fX, aC, fY, x, fZ, aD, f0, f1, f2, f3 int32
	var f4, R, f5, f6, f7, f8, f9, S, bg, ck, cl, aE, ga, gb, gc, gd int32
	var ge, gf, gg, aF, gh, gi, cm, aG, T, gj, U, gk, cn, co, gl, gm int32
	var bh, gn, aH, cp, gp, gq, aI, aJ, gr, gs, cq, gt, cr, aK, cs, ct int32
	var gu, cu, bi, bj, gv, gw, aL, gx, gy, gz, cv, cw, gA, bk, bl, bm int32
	var bn, gB, gC, gD, gE, gF, gG, V, gH, gI, gJ, cx, gK, aM, gL, cy int32
	var gM, cz, cA, bo, aN, aO, gN, aP, bp, bq, gO, gP, gQ, cB, gR, cC int32
	var gS, br, cD, gT, W, X, Y, gU, gV, gW, cE, bs, bt, gX, gY, gZ int32
	var aQ, aR, g0, g1, g2, g3, g4, g5, bu, g6, g7, g8, aS, bv, bw, g9 int32
	var ha, hb, hc, hd, he, hf, bx, hg, cF, hh, hi, by, hj, cG, hk, hl int32
	var cH, cI, hm, hn, ho, hp, hq, hr, bz, hs, ht, hu, hv, hw, bA, cJ int32
	var cK, cL, hx, hy, hz, h, i, j, k, l, hA, hB, hC, hD, hE, hF int32
	var Z, hG, hH, hI int32
	aa = 0
	cM = m.G1
	if cM == 2 {
		goto p
	}
	c = l0
	d = l1
	bB = aa
	bC = aa
	ab = aa
q:
	cW = m.G1
	if cW == 2 {
		goto r
	}
	f = aa
s:
	c3 = m.G1
	if c3 == 0 {
		goto t
	}
	s = bB
	g = bC
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	ad = s
	ae = ab
w:
	c6 = m.G1
	if ad != 0 {
		goto x
	}
	bD = 1
y:
	aU = 0
	c7 = m.G1
	if base.B2i32(c7 == aU)|base.B2i32(f == aU) != 0 {
		goto z
	}
	bE = aU
A:
	if bE != 0 {
		goto B
	}
C:
	c9 = m.G1
	if c9 != 0 {
		goto D
	}
	af = base.B2i32(d == 0)
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	z = af
	A = ae
G:
	dc = m.G1
	if A != 0 {
		goto H
	}
	bI = 1
I:
	if bI != 0 {
		goto J
	}
	B = A
K:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	a2 = d
M:
	dN = m.G1
	if dN == 0 {
		goto N
	}
	ah = a2
O:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	bX = ah
Q:
	el = m.G1
	if el == 0 {
		goto R
	}
	bY = bX
S:
	aj = bY
	a5 = z
	p = B
T:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	a9 = aj
V:
	fc = m.G1
	if fc == 0 {
		goto W
	}
	au = a9
	ba = a5
X:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	aC = au
Z:
	fY = m.G1
	if fY != 0 {
		goto aa
	}
	x = g + 8
ab:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	aM = aC
ad:
	gL = m.G1
	if gL == 0 {
		goto ae
	}
	bo = aM
	aN = x
	aO = p
af:
	gN = m.G1
	if gN == 0 {
		goto ag
	}
	bq = bo
ah:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	cB = bq
al:
	gR = m.G1
	if gR == 0 {
		goto am
	}
	W = cB
	X = aN
	Y = aO
e:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	gW = m.G1
	if gW == 0 {
		goto ap
	}
	cE = W
	bs = X
	bt = Y
aq:
	gX = m.G1
	if gX == 0 {
		goto ar
	}
	aQ = c
	aR = cE
as:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	hw = m.G1
	if hw == 0 {
		goto av
	}
	bA = aQ
	cJ = aR
	cK = bs
	cL = bt
aw:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	hz = m.G1
	if hz == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = cR
	d = cV
	bB = cS
	bC = cT
	ab = cU
	goto q
a:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = l
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = k
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 20
	m.StepsLeft = b
	return 0
r:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	f = c2
	goto s
t:
	c4 = m.G0
	aT = c4 - 160
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+156)) = d
	s = base.B2i32(c == 0)
	g = aT
	goto u
v:
	if s != 0 {
		W = d
		X = s
		Y = ab
		goto e
	}
	if c&3 != 0 {
		W = d
		X = s
		Y = ab
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&2048 != 0 {
		W = d
		X = s
		Y = ac
		goto e
	}
	ad = base.B2i32(ac&16415 != 16389)
	ae = ac
	goto w
x:
	bD = c6
	goto y
z:
	bE = bD
	goto A
B:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = c
		i = d
		j = ad
		k = ae
		l = 0
		goto a
	}
	goto C
D:
	af = ad
	goto E
F:
	if af != 0 {
		aV = af
		goto g
	}
	bF = d & 3
	if bF != 0 {
		aV = bF
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = base.B2i32(bG&31 == 5)
	if bG&31 == 5 {
		aj = d
		a5 = bH
		p = ae
		goto T
	}
	aV = bH
g:
	db = *(*int32)(unsafe.Add(a, _consts[61]))
	z = aV
	A = db
	goto G
H:
	bI = dc
	goto I
J:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 1) != 0 {
		goto aA
	}
	aW = A
aB:
	dg = m.G1
	if dg == 0 {
		goto aC
	}
aD:
	B = aW
	goto K
aA:
	m.StepsLeft = b - 1
	de = Fn9884(m, 16857542, 7)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	df = m.G1
	if df == bJ {
		h = c
		i = d
		j = z
		k = A
		l = bJ
		goto a
	}
	aW = de
	goto aB
aC:
	*(*int32)(unsafe.Add(a, _consts[61])) = aW
	goto aD
L:
	aX = 0
	di = m.G1
	if di == 2 {
		goto aE
	}
	ag = d
	aY = B
	aZ = aX
	a0 = aX
	a1 = d
aF:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	bK = aX
aH:
	if base.B2i32(ds == 0)|base.B2i32(bK == 0) != 0 {
		goto aI
	}
	bM = ag
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		h = c
		i = d
		j = z
		k = B
		l = 2
		goto a
	}
	a2 = bN
	goto M
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	do = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ag = dn
	aY = do
	aZ = dp
	a0 = dq
	a1 = dr
	goto aF
aL:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bL
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a1
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	bN = 0
	goto h
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bK = dz
	goto aH
aI:
	bL = 0
	m.StepsLeft = b - 1
	dA = Fn10787(m, ag, aY, aZ, a0, a1, bL)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aL
	}
	bM = dA
	goto aJ
aK:
	bN = bM
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2
	ah = g + 8
	goto O
P:
	a3 = 0
	dP = m.G1
	if dP == 2 {
		goto aM
	}
	ai = ah
	bP = a3
aN:
	dW = m.G1
	if dW == 2 {
		goto aO
	}
	bQ = a3
aP:
	d3 = m.G1
	if d3 == 0 {
		goto aQ
	}
	o = bP
	bS = a3
aR:
	d4 = m.G1
	if d4 == 0 {
		goto aS
	}
aT:
	d6 = m.G1
	bT = 0
	if base.B2i32(d6 == bT)|base.B2i32(bQ == bT) != 0 {
		goto aU
	}
	a4 = o
aV:
	d9 = m.G1
	if d9 == 0 {
		goto aW
	}
aX:
	bU = a4
aY:
	ea = m.G1
	if ea == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ek = m.G1
	if ek == 1 {
		h = c
		i = ah
		j = z
		k = B
		l = 3
		goto a
	}
	bX = bW
	goto Q
aM:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bO)))
	dV = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ai = dU
	bP = dV
	goto aN
a0:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ai
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = o
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bW = 0
	goto i
aO:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bQ = d2
	goto aP
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = bR
	bS = base.B2i32(bR == 0)
	goto aR
aS:
	if bS != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d5&31 == 5 {
		bU = o
		goto aY
	}
j:
	goto aT
aU:
	m.StepsLeft = b - 1
	d7 = Fn7561(m, o, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto a0
	}
	a4 = d7
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4
	goto aX
aZ:
	bW = bU
	goto i
R:
	em = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = em
	goto S
U:
	ak = 0
	eo = m.G1
	if eo == 2 {
		goto a1
	}
	e = aj
	bZ = ak
	b0 = ak
	E = ak
a2:
	ex = m.G1
	if ex == 2 {
		goto a3
	}
	t = ak
a4:
	eE = m.G1
	if eE == 0 {
		goto a5
	}
	am = bZ
	a6 = b0
a6:
	eG = m.G1
	if am != 0 {
		goto a7
	}
	b3 = 1
a8:
	a7 = 0
	eH = m.G1
	if base.B2i32(eH == a7)|base.B2i32(t == a7) != 0 {
		goto a9
	}
	b4 = a7
ba:
	if b4 != 0 {
		goto bb
	}
	n = a6
bc:
	eK = m.G1
	if eK != 0 {
		goto bd
	}
	an = base.B2i32(n&-3 == 0)
be:
	eL = m.G1
	if eL == 0 {
		goto bf
	}
	F = an
	a8 = E
bg:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(t == 1) != 0 {
		goto bh
	}
	G = a8
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	ap = F
	aq = n
bk:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(t == 2) != 0 {
		goto bl
	}
	b8 = e
bm:
	q = b8
	u = ap
	v = aq
	w = G
c:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(t == 3) != 0 {
		goto bn
	}
	ar = q
bo:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(t == 4) != 0 {
		goto bp
	}
	b9 = ar
bq:
	e1 = m.G1
	if e1 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		h = c
		i = aj
		j = a5
		k = p
		l = 4
		goto a
	}
	a9 = ca
	goto V
a1:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	eu = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(al)+4))
	e = et
	bZ = ew
	b0 = ev
	E = eu
	goto a2
b:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = L
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = K
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 16
	ca = 0
	goto k
a3:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	t = eD
	goto a4
a5:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = 127
	b2 = int32(uint32(eF)>>22) & b1
	am = base.B2i32(b2 != b1)
	a6 = b2
	goto a6
a7:
	b3 = eG
	goto a8
a9:
	b4 = b3
	goto ba
bb:
	m.StepsLeft = b - 1
	eI = Fn4504(m, e)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		H = e
		I = am
		J = a6
		K = E
		L = 0
		goto b
	}
	n = eI
	goto bc
bd:
	an = am
	goto be
bf:
	if an != 0 {
		q = e
		u = an
		v = n
		w = E
		goto c
	}
	m.StepsLeft = b - 1
	ao = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if ao == n {
		q = e
		u = ao
		v = n
		w = E
		goto c
	}
	m.StepsLeft = b - 1
	b5 = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	b6 = base.B2i32(b5 == 0)
	if b5 == 0 {
		q = e
		u = ao
		v = n
		w = b6
		goto c
	}
	F = ao
	a8 = b6
	goto bg
bh:
	m.StepsLeft = b - 1
	eN = Fn9433(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eO = m.G1
	if eO == b7 {
		H = e
		I = F
		J = n
		K = a8
		L = b7
		goto b
	}
	G = eN
	goto bi
bj:
	if G != 0 {
		q = e
		u = F
		v = n
		w = G
		goto c
	}
	m.StepsLeft = b - 1
	eQ = Fn4511(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn4511(m, F)
	a = m.M
	b = m.StepsLeft
	ap = eR
	aq = eQ
	goto bk
bl:
	m.StepsLeft = b - 1
	eT = Fn9458(m, e, aq, ap)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		H = e
		I = ap
		J = aq
		K = G
		L = 2
		goto b
	}
	b8 = eT
	goto bm
bn:
	m.StepsLeft = b - 1
	eW = Fn5338(m, q)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		H = q
		I = u
		J = v
		K = w
		L = 3
		goto b
	}
	ar = eW
	goto bo
bp:
	m.StepsLeft = b - 1
	eZ = Fn9465(m, ar)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		H = ar
		I = u
		J = v
		K = w
		L = 4
		goto b
	}
	b9 = eZ
	goto bq
br:
	ca = b9
	goto k
W:
	at = g + 156
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(at))) = a9
	au = at
	ba = at
	goto X
Y:
	av = 0
	fe = m.G1
	if fe == 2 {
		goto bs
	}
	N = au
	cb = av
	cc = av
bt:
	fm = m.G1
	if fm == 2 {
		goto bu
	}
	O = av
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	r = cb
	cf = av
	P = cc
bx:
	fv = m.G1
	if fv == 0 {
		goto by
	}
bz:
	fx = m.G1
	cg = 0
	if base.B2i32(fx == cg)|base.B2i32(O == cg) != 0 {
		goto bA
	}
	bc = r
bB:
	fA = m.G1
	if fA == 0 {
		goto bC
	}
bD:
	aw = bc
bE:
	fB = m.G1
	if fB != 0 {
		goto bF
	}
	Q = P + 12
bG:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(O == 1) != 0 {
		goto bH
	}
	ax = aw
bI:
	fF = m.G1
	if fF == 0 {
		goto bJ
	}
	ay = ax
bK:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(O == 2) != 0 {
		goto bL
	}
bM:
	fJ = m.G1
	if fJ == 0 {
		goto bN
	}
	bd = ay
bO:
	fK = m.G1
	if fK == 0 {
		goto bP
	}
	be = bd
bQ:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(O == 3) != 0 {
		goto bR
	}
bS:
	fN = m.G1
	if fN == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fX = m.G1
	if fX == 1 {
		h = c
		i = au
		j = ba
		k = p
		l = 5
		goto a
	}
	aC = cj
	goto Z
bs:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	fk = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	N = fj
	cb = fk
	cc = fl
	goto bt
d:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aB
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = az
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = P
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cj = 0
	goto l
bu:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	O = fs
	goto bv
bw:
	fu = m.G0
	cd = fu - 16
	m.G0 = cd
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	r = ce
	cf = base.B2i32(ce == 0)
	P = cd
	goto bx
by:
	if cf != 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(r)))
	if fw&31 == 5 {
		aw = r
		goto bE
	}
m:
	goto bz
bA:
	m.StepsLeft = b - 1
	fy = Fn7561(m, r, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		az = N
		aA = r
		aB = 0
		goto d
	}
	bc = fy
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	goto bD
bF:
	Q = N
	goto bG
bH:
	m.StepsLeft = b - 1
	fD = Fn9516(m, aw, Q)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fE = m.G1
	if fE == ch {
		az = Q
		aA = aw
		aB = ch
		goto d
	}
	ax = fD
	goto bI
bJ:
	if ax != 0 {
		bd = ax
		goto bO
	}
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if fG != 0 {
		be = ci
		goto bQ
	}
	ay = ci
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4979(m, ay, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		az = Q
		aA = ay
		aB = 2
		goto d
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.G0 = P + 16
	cj = bd
	goto l
bR:
	m.StepsLeft = b - 1
	Fn4979(m, be, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		az = Q
		aA = be
		aB = 3
		goto d
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	x = ba
	goto ab
ac:
	aD = 0
	f0 = m.G1
	if f0 == 2 {
		goto bU
	}
	S = aC
	bg = x
	ck = aD
	cl = aD
	aE = aD
bV:
	ga = m.G1
	if ga == 2 {
		goto bW
	}
	aF = aD
bX:
	gh = m.G1
	if gh == 0 {
		goto bY
	}
	aG = ck
	T = cl
bZ:
	gj = m.G1
	if gj == 0 {
		goto b0
	}
	U = aG
b1:
	gk = m.G1
	cn = 0
	if base.B2i32(gk == cn)|base.B2i32(aF == cn) != 0 {
		goto b2
	}
	bh = S
b3:
	gn = m.G1
	if gn == 0 {
		aK = bh
		cs = U
		ct = aE
		goto b4
	}
	aH = bh
	cp = U
b5:
	gp = m.G1
	if gp == 0 {
		goto b6
	}
	aI = cp
	aJ = aE
b7:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aF == 1) != 0 {
		goto b8
	}
	cr = aH
b9:
	aK = cr
	cs = aI
	ct = aJ
b4:
	gu = m.G1
	if gu == 0 {
		goto ca
	}
	bi = cs
	bj = ct
cb:
	gv = m.G1
	if gv == 0 {
		goto cc
	}
	aL = bi
cd:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aF == 2) != 0 {
		goto ce
	}
	cv = aL
cf:
	cw = cv
cg:
	gA = m.G1
	if gA == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gK = m.G1
	if gK == 1 {
		h = c
		i = aC
		j = x
		k = p
		l = 6
		goto a
	}
	aM = cx
	goto ad
bU:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 20
	f4 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)))
	f6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = f5
	bg = f9
	ck = f6
	cl = f7
	aE = f8
	goto bV
f:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bn
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bm
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 20
	cx = 0
	goto n
bW:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	aF = gg
	goto bX
bY:
	gi = m.G0
	cm = gi - 16
	m.G0 = cm
	aG = 0
	T = cm
	goto bZ
b0:
	if aG != 0 {
		aH = S
		cp = aG
		goto b5
	}
	U = T + 12
	goto b1
b2:
	co = 1
	m.StepsLeft = b - 1
	gl = Fn12442(m, S, U, 20323220, 20323224, co)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == co {
		bk = S
		bl = U
		bm = aE
		bn = 0
		goto f
	}
	bh = gl
	goto b3
b6:
	gq = *(*int32)(unsafe.Add(a, _consts[62]))
	aI = T + 12
	aJ = gq
	goto b7
b8:
	m.StepsLeft = b - 1
	gs = Fn12469(m, aH, aI, 20323220, aJ)
	a = m.M
	b = m.StepsLeft
	cq = 1
	gt = m.G1
	if gt == cq {
		bk = aH
		bl = aI
		bm = aJ
		bn = cq
		goto f
	}
	cr = gs
	goto b9
ca:
	cu = -1
	bi = cu
	bj = base.B2i32(aK != cu)
	goto cb
cc:
	if bj != 0 {
		gw = *(*int32)(unsafe.Add(a, _consts[63]))
		aL = gw
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 44
	cw = bi
	goto cg
ce:
	m.StepsLeft = b - 1
	gy = Fn12429(m, aK, aL, bg, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bk = aK
		bl = aL
		bm = bj
		bn = 2
		goto f
	}
	cv = gy
	goto cf
ch:
	m.G0 = T + 16
	cx = cw
	goto n
ae:
	cy = base.B2i32(aM == -1)
	if aM == -1 {
		cE = cy
		bs = x
		bt = p
		goto aq
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if gM&31 != 12 {
		bA = c
		cJ = cy
		cK = x
		cL = p
		goto aw
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cA = cz & -2
	bo = cA
	aN = cA
	aO = cz
	goto af
ag:
	aP = bo
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 19359656 {
		cB = aP
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aP+52)))
	if bp != 0 {
		aP = bp
		goto ci
	}
	bq = bp
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5019(m, aN, 19359656)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		h = c
		i = bq
		j = aN
		k = aO
		l = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cC = c + 20
	if aO&1 == 0 {
		goto cj
	}
	br = cC
ck:
	cD = 144
	base.MemoryCopy(m, br, g+8, cD)
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(br+cD))) = uint8(gT)
	m.G0 = g + 160
	m.StepsLeft = b
	return 2
cj:
	gS = *(*int32)(unsafe.Add(a, uint32(cC)))
	br = gS
	goto ck
an:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		h = c
		i = W
		j = X
		k = Y
		l = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	gY = *(*int32)(unsafe.Add(a, _consts[20]))
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+156))
	aQ = gY
	aR = gZ
	goto as
at:
	g1 = m.G1
	if g1 == 2 {
		goto cl
	}
	aS = 16794325
	bv = aQ
	bw = aR
cm:
	g9 = m.G1
	if g9 == 2 {
		goto cn
	}
	bx = 0
co:
	hg = m.G1
	cF = 0
	if base.B2i32(hg == cF)|base.B2i32(bx == cF) != 0 {
		goto cp
	}
	by = aS
cq:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bx == 1) != 0 {
		goto cr
	}
cs:
	hl = m.G1
	if hl == 0 {
		goto ct
	}
cu:
	hv = m.G1
	if hv == 1 {
		h = aQ
		i = aR
		j = bs
		k = bt
		l = 9
		goto a
	}
	goto au
cl:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 12
	g5 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	aS = g6
	bv = g7
	bw = g8
	goto cm
o:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = cI
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cH
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bw
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 12
	goto cu
cn:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	bx = hf
	goto co
cp:
	m.StepsLeft = b - 1
	hh = Fn5113(m, aS, bv, bw)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		cH = aS
		cI = 0
		goto o
	}
	by = hh
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn5150(m, by)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hk = m.G1
	if hk == cG {
		cH = by
		cI = cG
		goto o
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5020(m, bA, 16798913)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		h = bA
		i = cJ
		j = cK
		k = cL
		l = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5571(m *base.Module, l0 int32, l1 int32) {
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
	b3 = Fn9336(m, y, S, T)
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
	Fn5795(m, B, C, A)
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
	Z = 16893362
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
	Fn5007(m, Z, H)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ae
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5010(m)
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
func Fn5787(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, b9, ca, cb, cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, a7, ax, a8, ay, X, k, l, n, o, p, q, r, cq int32
	var cr, cs, ct, cu, cv, cw, j, cx, cy, a9, L, f, cz, ba, E, cA int32
	var cB, cC, cD, cE, N, cF, cG, cH, cI, cJ, Y, bb, bc, bd, be, cK int32
	var cL, cM, cN, cO, cP, cQ, Z, cR, cS, bf, bg, bh, az, cT, cU, O int32
	var P, Q, aa, cV, bi, ab, cW, bj, cX, cY, R, cZ, bk, F, bl, c0 int32
	var bm, ac, c1, c2, bn, c3, G, c4, aA, c5, ad, c6, c7, aB, c8, c9 int32
	var bo, da, aC, aD, aE, aF, db, dc, dd, de, df, dg, S, dh, di, dj int32
	var bp, dk, h, dl, bq, ae, dm, aG, br, dn, af, aH, do, ag, aI, dp int32
	var dq, bs, dr, ds, dt, du, bt, dv, bu, dw, bv, aJ, dx, c, aK, bw int32
	var dy, bx, dz, ah, i, dA, ai, dB, dC, dD, dE, dF, T, dG, dH, dI int32
	var dJ, dK, aL, aj, by, aM, bz, dL, dM, dN, dO, dP, dQ, dR, aN, dS int32
	var bA, aO, aP, aQ, dT, bB, dU, dV, H, dW, bC, dX, dY, bD, aR, dZ int32
	var bE, d0, d1, bF, bG, bH, d2, d3, d4, d5, d6, d7, U, d8, d9, ea int32
	var bI, bJ, eb, ak, ec, ed, ee, aS, ef, bK, eg, eh, ei, ej, ek, aT int32
	var el, em, en, al, aU, bL, eo, ep, eq, er, es, et, eu, bM, ev, ew int32
	var aV, ex, bN, bO, ey, ez, bP, eA, eB, eC, eD, eE, eF, eG, aW, eH int32
	var eI, eJ, bQ, eK, am, eL, eM, eN, bR, eO, bS, an, ao, ap, aq, ar int32
	var as, at, bT, I, eP, eQ, eR, bU, eS, eT, eU, aX, au, bV, eV, bW int32
	var bX, aY, J, eW, av, eX, eY, eZ, e0, e1, V, e2, e3, e4, e5, e6 int32
	var aZ, aw, bY, a0, bZ, e7, e8, e9, fa, fb, fc, fd, a1, fe, b0, a2 int32
	var a3, a4, ff, b1, fg, fh, K, fi, b2, fj, fk, b3, a5, fl, b4, fm int32
	var fn, b5, b6, b7, fo, fp, fq, fr, fs, ft, W, fu, fv, fw, b8, fx int32
	var a6, fy, fz, fA, fB, fC, fD, s, t, u, v, w, x, y, z, A int32
	var B, C, D, fE, fF, fG, fH, fI, fJ, g, fK, fL, fM int32
	var fN, fO float64
	var fP int64
	_ = fz
	d = 0
	b9 = m.G1
	if b9 == 2 {
		goto l
	}
	a7 = l0
	ax = d
	a8 = d
	ay = d
	X = d
	k = d
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
m:
	cq = m.G1
	if cq == 2 {
		goto n
	}
	j = d
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	L = a7
	f = a8
q:
	cz = m.G1
	ba = 0
	if base.B2i32(cz == ba)|base.B2i32(j == ba) != 0 {
		goto r
	}
	h = ay
s:
	dl = m.G1
	if dl == 0 {
		goto t
	}
	c = L
	aK = ax
	bw = X
u:
	dy = m.G1
	if dy == 0 {
		goto v
	}
	ah = aK
	i = bw
w:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	ak = ah
y:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aS = ak
A:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	am = aS
C:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
	bR = am
E:
	eO = m.G1
	if eO == 0 {
		goto F
	}
	bS = bR
	an = k
	ao = l
	ap = n
	aq = o
	ar = p
	as = q
	at = r
G:
	bT = c
	I = bS
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto I
	}
	aY = bT
	J = I
J:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(j == 5) != 0 {
		goto K
	}
	a6 = aY
L:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(j == 6) != 0 {
		goto M
	}
N:
	fB = m.G1
	if fB == 0 {
		goto O
	}
b:
	fD = m.G1
	if fD == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 48
	cd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	co = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = ce
	ax = cp
	a8 = cf
	ay = cg
	X = ch
	k = ci
	l = cj
	n = ck
	o = cl
	p = cm
	q = cn
	r = co
	goto m
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = D
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = C
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 48
	m.StepsLeft = b
	return 0
n:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	j = cw
	goto o
p:
	cy = m.G0
	a9 = cy + -64
	m.G0 = a9
	L = 0
	f = a9
	goto q
r:
	E = 0
	cA = m.G1
	if cA == 2 {
		goto Q
	}
	Y = E
	bb = E
	bc = E
	bd = E
	be = E
R:
	cK = m.G1
	if cK == 2 {
		goto S
	}
	Z = E
T:
	cR = m.G1
	if cR == 0 {
		goto U
	}
	O = bb
	P = bc
	Q = bd
	aa = be
V:
	cV = m.G1
	if cV == 0 {
		goto W
	}
	ab = Y
X:
	cW = m.G1
	bj = 0
	if base.B2i32(cW == bj)|base.B2i32(Z == bj) != 0 {
		goto Y
	}
	R = O
Z:
	cZ = m.G1
	if cZ == 0 {
		goto aa
	}
	F = ab
	bl = R
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ac = bl
ad:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(Z == 1) != 0 {
		goto ae
	}
	G = ac
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	aA = P
ah:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(Z == 2) != 0 {
		goto ai
	}
	aB = F
aj:
	c8 = m.G1
	if c8 == 0 {
		goto ak
	}
al:
	bo = G
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		s = L
		t = ax
		u = ay
		v = X
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 0
		goto a
	}
	h = bp
	goto s
Q:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	cG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Y = cF
	bb = cJ
	bc = cG
	bd = cH
	be = cI
	goto R
c:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aa
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bp = 0
	goto d
S:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	Z = cQ
	goto T
U:
	cS = m.G0
	bf = cS - 16
	m.G0 = bf
	bg = Y + 17
	bh = 24
	if uint32(bh) < uint32(bg) {
		goto ao
	}
	az = bh
ap:
	m.StepsLeft = b - 1
	cT = Fn5695(m, az)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[11]))
	O = base.B2i32(cT == 0)
	P = az
	Q = bf
	aa = cU
	goto V
ao:
	az = bg
	goto ap
W:
	if O != 0 {
		F = Y
		bl = O
		goto ab
	}
	m.StepsLeft = b - 1
	bi = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bi
	ab = bi
	goto X
Y:
	m.StepsLeft = b - 1
	cX = Fn5541(m, ab, aa, 5, P)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		aC = ab
		aD = O
		aE = P
		aF = 0
		goto c
	}
	R = cX
	goto Z
aa:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(R+16))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(R+12))) = bk
	bo = R
	goto am
ac:
	m.StepsLeft = b - 1
	bm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bm
	ac = bm
	goto ad
ae:
	m.StepsLeft = b - 1
	c2 = Fn5541(m, ac, aa, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c3 = m.G1
	if c3 == bn {
		aC = F
		aD = ac
		aE = P
		aF = bn
		goto c
	}
	G = c2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(G+20))) = F
	*(*int64)(unsafe.Add(a, uint32(G+12))) = 0
	aA = G + 16
	goto ah
ai:
	ad = 1
	m.StepsLeft = b - 1
	c6 = Fn5743(m, ad, F, ad, ad)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == ad {
		aC = F
		aD = G
		aE = aA
		aF = 2
		goto c
	}
	aB = c6
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(c9)
	goto al
an:
	m.G0 = Q + 16
	bp = bo
	goto d
t:
	bq = *(*int32)(unsafe.Add(a, _consts[49]))
	if bq == 0 {
		goto aq
	}
	af = bq
	aH = X
ar:
	if af != 0 {
		goto as
	}
at:
	ag = af
	aI = aH
e:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if dp == 1 {
		goto au
	}
av:
	if ag == 0 {
		goto aw
	}
	bt = ag + 328
ax:
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dv
ay:
	bv = aI
	aJ = bu
az:
	dx = *(*int32)(unsafe.Add(a, uint32(aJ+560)))
	c = aJ
	aK = base.B2i32(dx == 0)
	bw = bv
	goto u
aA:
	dw = *(*int32)(unsafe.Add(a, uint32(af+328)))
	bv = aH
	aJ = dw
	goto az
aq:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ae
	dm = base.B2i32(ae == 0)
	if ae == 0 {
		ag = L
		aI = dm
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	br = base.B2i32(aG == 0)
	if aG == 0 {
		ag = L
		aI = br
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	af = dn
	aH = br
	goto ar
as:
	do = *(*int32)(unsafe.Add(a, _consts[55]))
	if do == 0 {
		goto aA
	}
	goto at
au:
	dq = *(*int32)(unsafe.Add(a, _consts[65]))
	bs = dq + 616
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dr != 0 {
		bt = bs
		goto ax
	}
	goto av
aw:
	ds = *(*int32)(unsafe.Add(a, _consts[65]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+32)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+328)))
	bu = du
	goto ay
v:
	if aK != 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+584)))
	if bx == 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+712)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dz
	ah = f + 48
	i = bx
	goto w
x:
	ai = 0
	dB = m.G1
	if dB == 2 {
		goto aB
	}
	aL = 17010253
	aj = ah
	by = ai
	aM = ai
	bz = ai
aC:
	dL = m.G1
	if dL == 2 {
		goto aD
	}
	aN = ai
aE:
	dS = m.G1
	if dS == 0 {
		goto aF
	}
	aP = by
	aQ = bz
aG:
	dT = m.G1
	bB = 0
	if base.B2i32(dT == bB)|base.B2i32(aN == bB) != 0 {
		goto aH
	}
	H = aP
aI:
	dW = m.G1
	if dW == 0 {
		goto aJ
	}
	aR = aM
aK:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aN == 1) != 0 {
		goto aL
	}
aM:
	d1 = m.G1
	if d1 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = 1
	eb = m.G1
	if eb == bJ {
		s = c
		t = ah
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = bJ
		goto a
	}
	ak = bI
	goto y
aB:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	dH = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aL = dG
	aj = dK
	by = dH
	aM = dI
	bz = dJ
	goto aC
g:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bH
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aQ
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	bI = 0
	goto f
aD:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aN = dR
	goto aE
aF:
	bA = m.G0
	aO = bA - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aj
	aP = bA
	aQ = aO
	goto aG
aH:
	m.StepsLeft = b - 1
	dU = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bF = aP
		bG = aM
		bH = 0
		goto g
	}
	H = dU
	goto aI
aJ:
	bC = H + 16
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if dX&32 != 0 {
		goto aO
	}
	bD = bC
aP:
	aR = bD
	goto aK
aO:
	dY = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dY
	goto aP
aL:
	m.StepsLeft = b - 1
	Fn9301(m, H, aR, aL, aj)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d0 = m.G1
	if d0 == bE {
		bF = H
		bG = aR
		bH = bE
		goto g
	}
	goto aM
aN:
	m.G0 = aQ + 16
	bI = H
	goto f
z:
	m.StepsLeft = b - 1
	ed = Fn9545(m, h, ak)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = c
		t = ak
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 2
		goto a
	}
	aS = ed
	goto A
B:
	bK = 0
	eg = m.G1
	if eg == 2 {
		goto aQ
	}
	al = 17011771
	aU = 120
	bL = bK
aR:
	eo = m.G1
	if eo == 2 {
		goto aS
	}
	bM = bK
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
	aV = bL
aV:
	ex = m.G1
	bN = 0
	if base.B2i32(ex == bN)|base.B2i32(bM == bN) != 0 {
		goto aW
	}
	bP = al
aX:
	eA = m.G1
	if eA == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eK = m.G1
	if eK == 1 {
		s = c
		t = aS
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 3
		goto a
	}
	am = bQ
	goto C
aQ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aT)))
	em = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	al = el
	aU = em
	bL = en
	goto aR
aZ:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bO
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = al
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	bQ = 0
	goto h
aS:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bM = eu
	goto aT
aU:
	ew = *(*int32)(unsafe.Add(a, _consts[11]))
	aV = ew
	goto aV
aW:
	bO = 0
	m.StepsLeft = b - 1
	ey = Fn9443(m, aV, al, aU, bO)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aZ
	}
	bP = ey
	goto aX
aY:
	bQ = bP
	goto h
D:
	m.StepsLeft = b - 1
	eM = Fn9545(m, h, am)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = c
		t = am
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 4
		goto a
	}
	bR = eM
	goto E
F:
	bS = 0
	an = c + 568
	ao = c + 588
	ap = f + 24
	aq = f + 32
	ar = c + 580
	as = c + 584
	at = c + 576
	goto G
I:
	eQ = *(*int32)(unsafe.Add(a, uint32(an)))
	eR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if eR == 0 {
		aX = I
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	eS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bU != eS {
		aX = I
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(at)))
	eU = base.I32_rem_u_s(eT+I, bU)
	aX = eU
i:
	au = eQ + aX*104
	bV = 16
	fN = *(*float64)(unsafe.Add(a, uint32(au+bV)))
	fO = *(*float64)(unsafe.Add(a, uint32(au+8)))
	fP = *(*int64)(unsafe.Add(a, uint32(au+92)))
	eV = *(*int32)(unsafe.Add(a, uint32(au+88)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = eV
	bW = f + bV
	*(*int64)(unsafe.Add(a, uint32(bW))) = fP
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_mul(fO, float64(1000))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = fN
	bX = I + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	aY = bW
	J = bX
	goto J
K:
	av = 0
	eX = m.G1
	if eX == 2 {
		goto a0
	}
	aZ = 17004255
	aw = f
	bY = av
	a0 = av
	bZ = av
a1:
	e7 = m.G1
	if e7 == 2 {
		goto a2
	}
	a1 = av
a3:
	fe = m.G1
	if fe == 0 {
		goto a4
	}
	a3 = bY
	a4 = bZ
a5:
	ff = m.G1
	b1 = 0
	if base.B2i32(ff == b1)|base.B2i32(a1 == b1) != 0 {
		goto a6
	}
	K = a3
a7:
	fi = m.G1
	if fi == 0 {
		goto a8
	}
	a5 = a0
a9:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(a1 == 1) != 0 {
		goto ba
	}
bb:
	fn = m.G1
	if fn == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fx = m.G1
	if fx == 1 {
		s = aY
		t = J
		u = h
		v = i
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		D = 5
		goto a
	}
	a6 = b8
	goto L
a0:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 20
	e1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(V)))
	e3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aZ = e2
	aw = e6
	bY = e3
	a0 = e4
	bZ = e5
	goto a1
k:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = b7
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a4
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	b8 = 0
	goto j
a2:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	a1 = fd
	goto a3
a4:
	b0 = m.G0
	a2 = b0 - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = aw
	a3 = b0
	a4 = a2
	goto a5
a6:
	m.StepsLeft = b - 1
	fg = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		b5 = a3
		b6 = a0
		b7 = 0
		goto k
	}
	K = fg
	goto a7
a8:
	b2 = K + 16
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fj&32 != 0 {
		goto bd
	}
	b3 = b2
be:
	a5 = b3
	goto a9
bd:
	fk = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = fk
	goto be
ba:
	m.StepsLeft = b - 1
	Fn9301(m, K, a5, aZ, aw)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fm = m.G1
	if fm == b4 {
		b5 = K
		b6 = a5
		b7 = b4
		goto k
	}
	goto bb
bc:
	m.G0 = a4 + 16
	b8 = K
	goto j
M:
	m.StepsLeft = b - 1
	fz = Fn9545(m, h, a6)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		s = a6
		t = J
		u = h
		v = i
		w = an
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		D = 6
		goto a
	}
	goto N
O:
	fC = base.B2i32(J != i)
	if J != i {
		bT = fC
		I = J
		goto H
	}
	goto b
P:
	m.G0 = f - -64
	m.StepsLeft = b
	return h
}
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cv, cw, cx, cy, cz, l, cA, cB, cC, cD, cE, cF, cG, cH, c int32
	var s, x, be, aw, ax, bf, y, cI, cJ, cK, cL, cM, cN, cO, e, cP int32
	var cQ, bg, cR, U, E, cS, bh, cT, bi, cU, cV, ay, cW, d, cX, az int32
	var F, cY, V, cZ, bj, aA, bk, c0, bl, c1, bm, aB, bn, c2, bo, aC int32
	var aD, W, X, c3, Y, c4, c5, c6, c7, c8, G, c9, da, db, dc, dd int32
	var t, H, bp, bq, br, de, df, dg, dh, di, dj, dk, I, dl, dm, dn int32
	var do, bs, Z, n, aa, aE, dp, bt, dq, dr, o, ds, J, dt, du, bu int32
	var dv, dw, bv, aF, dx, dy, dz, ab, dA, dB, dC, ac, ad, ae, af, dD int32
	var dE, dF, dG, dH, dI, K, dJ, dK, dL, bw, bx, dM, by, aG, ag, L int32
	var u, dN, aH, bz, bA, aI, aJ, aK, dO, bB, bC, bD, bE, bF, bG, dP int32
	var bH, ah, aL, aM, aN, dQ, bI, dR, dS, dT, dU, dV, aO, dW, dX, dY int32
	var ai, aP, aQ, dZ, d0, d1, d2, d3, d4, d5, aR, d6, bJ, d7, d8, aS int32
	var d9, bK, ea, eb, bL, bM, ec, ed, ee, ef, eg, eh, aT, ei, ej, ek int32
	var el, em, aU, bN, p, v, en, eo, N, ep, bO, eq, er, es, aV, et int32
	var aj, eu, ak, ev, bP, ew, ex, bQ, ey, bR, al, am, ez, bS, eA, eB int32
	var eC, aW, eD, an, eE, O, eF, eG, bT, bU, bV, bW, aX, P, eH, ao int32
	var eI, eJ, eK, eL, eM, z, eN, eO, eP, eQ, eR, eS, A, ap, aq, bX int32
	var bY, bZ, eT, eU, eV, eW, eX, eY, eZ, aY, e0, e1, ar, b0, b1, e2 int32
	var e3, e4, as, Q, aZ, e5, b2, b3, e6, e7, q, e8, e9, b4, B, a0 int32
	var at, a1, fa, b5, b6, b7, b8, fb, b9, ca, cb, cc, cd, fc, ce, fd int32
	var fe, cf, cg, ch, ci, cj, ff, fg, fh, fi, fj, fk, C, fl, fm, fn int32
	var ck, fo, D, fp, fq, cl, a2, cm, fr, fs, au, ft, cn, fu, fv, fw int32
	var fx, fy, R, fz, fA, fB, fC, fD, a3, a4, a5, a6, co, fE, fF, fG int32
	var fH, fI, fJ, fK, cp, fL, fM, cq, a7, a8, cr, fN, fO, fP, cs, fQ int32
	var a9, fR, ct, fS, fT, fU, fV, fW, fX, fY, fZ, f0, S, f1, f2, f3 int32
	var f4, f5, T, ba, bb, bc, bd, f6, f7, f8, cu, av, f9, f, g, h int32
	var i, j, k, ga, gb, gc, gd, ge, gf, r, gg, gh, gi int32
	_ = fS
	w = 0
	cv = m.G1
	if cv == 2 {
		goto o
	}
	c = l0
	s = l1
	x = l2
	be = w
	aw = w
	ax = w
	bf = w
	y = w
p:
	cI = m.G1
	if cI == 2 {
		goto q
	}
	e = w
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	U = be
	E = bf
t:
	cS = m.G1
	if U != 0 {
		goto u
	}
	bh = 1
v:
	if bh != 0 {
		goto w
	}
	d = x
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	az = U
	F = aw
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	aC = az
	aD = F
	W = ax
	X = y
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	by = W
D:
	aG = aC
	ag = aD
	L = X
	u = by
E:
	dN = m.G1
	if dN == 0 {
		goto F
	}
	bA = aG
	aI = ag
	aJ = u
	aK = L
G:
	dO = m.G1
	if dO == 0 {
		goto H
	}
	bC = bA
I:
	bD = bC
	bE = aI
	bF = aJ
	bG = aK
J:
	dP = m.G1
	if dP != 0 {
		goto K
	}
	bH = c
L:
	ah = bH
	aL = bE
	aM = bF
	aN = bG
M:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	em = m.G1
	if em == 0 {
		goto P
	}
	aU = ah
	bN = aL
	p = aM
	v = aN
Q:
	en = m.G1
	if en == 0 {
		goto R
	}
	N = bN
S:
	ep = m.G1
	if N != 0 {
		goto T
	}
	bO = 1
U:
	if bO != 0 {
		goto V
	}
	aj = N
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	ak = aU
Y:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
	bQ = ak
aa:
	ey = m.G1
	if ey == 0 {
		goto ab
	}
	al = bQ
	am = aj
ac:
	ez = m.G1
	if al != 0 {
		goto ad
	}
	bS = 1
ae:
	if bS != 0 {
		goto af
	}
	an = d
ag:
	eE = m.G1
	if eE == 0 {
		goto ah
	}
	aX = al
	P = am
ai:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	D = an
ak:
	fp = m.G1
	if fp == 0 {
		goto al
	}
	au = aX
am:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
ao:
	f5 = m.G1
	if f5 == 0 {
		av = D
		goto c
	}
	T = D
	ba = au
	bb = P
	bc = p
	bd = v
f:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	cu = T
aq:
	av = cu
c:
	f9 = m.G1
	if f9 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 32
	cz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = cA
	s = cH
	x = cB
	be = cC
	aw = cD
	ax = cE
	bf = cF
	y = cG
	goto p
a:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = k
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = j
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 32
	m.StepsLeft = b
	return 0
q:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	e = cO
	goto r
s:
	cQ = m.G0
	bg = cQ - 16
	m.G0 = bg
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	U = base.B2i32(cR == x)
	E = bg
	goto t
u:
	bh = cS
	goto v
w:
	cT = m.G1
	bi = 0
	if base.B2i32(cT == bi)|base.B2i32(e == bi) != 0 {
		goto as
	}
	ay = x
at:
	cW = m.G1
	if cW == 0 {
		av = ay
		goto c
	}
	d = ay
	goto x
as:
	m.StepsLeft = b - 1
	cU = Fn7550(m, c, s, x)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		f = x
		g = U
		h = aw
		i = ax
		j = y
		k = 0
		goto a
	}
	ay = cU
	goto at
y:
	az = base.B2i32(c <= 0)
	F = 1
	goto z
A:
	if az == 0 {
		goto au
	}
	aB = 0
	bn = 2
	if aB <= c {
		aG = aB
		ag = F
		L = y
		u = bn
		goto E
	}
	bD = aB
	bE = F
	bF = bn
	bG = y
	goto J
g:
	aC = c - 1
	aD = base.B2i32(uint32(c) < 3)
	W = V
	X = bo
	goto B
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bo = c2
	goto g
au:
	V = *(*int32)(unsafe.Add(a, uint32(c<<2+s-4)))
	cZ = m.G0
	bj = 16
	aA = cZ - bj
	m.G0 = aA
	m.StepsLeft = b - 1
	bk = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bk
	c0 = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	bl = Fn10718(m, c0)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + bj
	c1 = base.B2i32(bl == 0)
	if bl == 0 {
		bA = c1
		aI = F
		aJ = V
		aK = y
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	if bm&32768 != 0 {
		goto av
	}
	bo = int32(uint32(bm)>>16) & 15
	goto g
C:
	Y = 0
	c4 = m.G1
	if c4 == 2 {
		goto aw
	}
	t = W
	H = X
	bp = Y
	bq = Y
	br = Y
ax:
	de = m.G1
	if de == 2 {
		goto ay
	}
	I = Y
az:
	dl = m.G1
	if dl == 0 {
		goto aA
	}
	Z = H
	n = bp
	aa = bq
	aE = br
aB:
	dp = m.G1
	bt = 0
	if base.B2i32(dp == bt)|base.B2i32(I == bt) != 0 {
		goto aC
	}
	o = Z
aD:
	ds = m.G1
	if ds == 0 {
		goto aE
	}
	J = aa
aF:
	dt = m.G1
	if dt == 0 {
		goto aG
	}
aH:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(I == 1) != 0 {
		goto aI
	}
d:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	aF = n
aK:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(I == 2) != 0 {
		goto aL
	}
	ab = aF
aM:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(I == 3) != 0 {
		goto aN
	}
aO:
	dC = m.G1
	if dC == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bx = 1
	dM = m.G1
	if dM == bx {
		f = d
		g = aC
		h = aD
		i = W
		j = X
		k = bx
		goto a
	}
	by = bw
	goto D
aw:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	da = *(*int32)(unsafe.Add(a, uint32(G)+8))
	db = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	t = c9
	H = dd
	bp = da
	bq = db
	br = dc
	goto ax
b:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = af
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aE
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	bw = 0
	goto h
ay:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	I = dk
	goto az
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	dn = Fn7518(m, t)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if 4 < uint32(H) {
		goto i
	}
	if uint32(H) <= 2 {
		goto i
	}
	bs = H<<3 + 20
aQ:
	Z = bs
	n = do
	aa = dm&16384 | 8
	aE = dn
	goto aB
i:
	bs = 40
	goto aQ
aC:
	m.StepsLeft = b - 1
	dq = Fn5542(m, aE, aa, Z)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		ac = Z
		ad = n
		ae = aa
		af = 0
		goto b
	}
	o = dq
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = n
	J = base.B2i32(n == 0)
	goto aF
aG:
	if J != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5546(m, o, n)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dv = m.G1
	if dv == bu {
		ac = o
		ad = n
		ae = J
		af = bu
		goto b
	}
	goto d
aJ:
	bv = o + 16
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	aF = bv
	goto aK
aL:
	m.StepsLeft = b - 1
	dy = Fn5897(m, o, t)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		ac = o
		ad = aF
		ae = J
		af = 2
		goto b
	}
	ab = dy
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn10613(m, ab, t)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		ac = o
		ad = ab
		ae = J
		af = 3
		goto b
	}
	goto aO
aP:
	bw = ab
	goto h
F:
	aH = base.B2i32(ag == 0)
	if ag == 0 {
		ah = aG
		aL = aH
		aM = u
		aN = L
		goto M
	}
	bz = base.B2i32(u != 2)
	if u != 2 {
		aU = bz
		bN = aH
		p = u
		v = L
		goto Q
	}
	T = d
	ba = bz
	bb = aH
	bc = u
	bd = L
	goto f
H:
	bB = base.B2i32(c == 1)
	if c == 1 {
		T = d
		ba = bB
		bb = aI
		bc = aJ
		bd = aK
		goto f
	}
	bC = bB
	goto I
K:
	bH = bD
	goto L
N:
	bI = 0
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	ai = ah
	aP = bI
	aQ = 1
aS:
	dZ = m.G1
	if dZ == 2 {
		goto aT
	}
	aR = bI
aU:
	d6 = m.G1
	bJ = 0
	if base.B2i32(d6 == bJ)|base.B2i32(aR == bJ) != 0 {
		goto aV
	}
	aS = ai
aW:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aR == 1) != 0 {
		goto aX
	}
aY:
	eb = m.G1
	if eb == 0 {
		goto aZ
	}
a0:
	el = m.G1
	if el == 1 {
		f = d
		g = ah
		h = aL
		i = aM
		j = aN
		k = 2
		goto a
	}
	goto O
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aO)))
	dX = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ai = dW
	aP = dX
	aQ = dY
	goto aS
j:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bM
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aQ
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	goto a0
aT:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aR = d5
	goto aU
aV:
	m.StepsLeft = b - 1
	d7 = Fn10738(m, ai, aP, aQ)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bL = ai
		bM = 0
		goto j
	}
	aS = d7
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5150(m, aS)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ea = m.G1
	if ea == bK {
		bL = aS
		bM = bK
		goto j
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eo = *(*int32)(unsafe.Add(a, _consts[66]))
	N = eo
	goto S
T:
	bO = ep
	goto U
V:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 3) != 0 {
		goto a1
	}
	aV = N
a2:
	et = m.G1
	if et == 0 {
		goto a3
	}
a4:
	aj = aV
	goto W
a1:
	m.StepsLeft = b - 1
	er = Fn9884(m, 16778203, 8)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = d
		g = aU
		h = N
		i = p
		j = v
		k = 3
		goto a
	}
	aV = er
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[66])) = aV
	goto a4
X:
	*(*int32)(unsafe.Add(a, _consts[67])) = aj
	ak = E + 8
	goto Y
Z:
	bP = 1
	m.StepsLeft = b - 1
	ew = Fn4395(m, p, 20113232, 0, bP, ak)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bP {
		f = d
		g = ak
		h = aj
		i = p
		j = v
		k = 4
		goto a
	}
	bQ = ew
	goto aa
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	al = bR & 1
	am = bR
	goto ac
ad:
	bS = ez
	goto ae
af:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 5) != 0 {
		goto a5
	}
	aW = d
a6:
	eD = m.G1
	if eD == 0 {
		av = aW
		goto c
	}
	an = aW
	goto ag
a5:
	m.StepsLeft = b - 1
	eB = Fn7550(m, c, s, d)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = d
		g = al
		h = am
		i = p
		j = v
		k = 5
		goto a
	}
	aW = eB
	goto a6
ah:
	O = am >> 1
	eF = base.B2i32(4 < uint32(O))
	if 4 < uint32(O) {
		bU = eF
		goto k
	}
	eG = base.B2i32(uint32(O) <= 2)
	if uint32(O) <= 2 {
		bU = eG
		goto k
	}
	bT = O << 3
	bV = bT
	bW = bT + 20
a7:
	aX = bV
	P = bW
	goto ai
k:
	bV = bU
	bW = 40
	goto a7
aj:
	ao = 0
	eI = m.G1
	if eI == 2 {
		goto a8
	}
	A = an
	ap = 8
	aq = P
	bX = ao
	bY = ao
	bZ = ao
a9:
	eT = m.G1
	if eT == 2 {
		goto ba
	}
	aY = ao
bb:
	e0 = m.G1
	if e0 == 0 {
		goto bc
	}
	as = bX
	Q = bY
	aZ = bZ
bd:
	e5 = m.G1
	b2 = 0
	if base.B2i32(e5 == b2)|base.B2i32(aY == b2) != 0 {
		goto be
	}
	q = aq
bf:
	e8 = m.G1
	e9 = m.G1
	if e9 != 0 {
		goto bg
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if q&3 != 0 {
		a0 = A
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B&31 != 26 {
		a0 = B
		goto e
	}
	if B&127002 == 53274 {
		a0 = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B & -131078
	b6 = B
	b7 = b4
	b8 = Q
bh:
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	b9 = b6
	ca = b7
	cb = b8
	cc = base.B2i32(fb&64 == 0)
bi:
	if cc != 0 {
		goto bj
	}
	cd = 1
bk:
	if cd != 0 {
		goto bl
	}
bm:
	fe = m.G1
	if fe == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fo = m.G1
	if fo == 1 {
		f = an
		g = aX
		h = P
		i = p
		j = v
		k = 6
		goto a
	}
	D = ck
	goto ak
a8:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 24
	eM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(z)))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = eN
	ap = eS
	aq = eO
	bX = eP
	bY = eQ
	bZ = eR
	goto a9
m:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = cj
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aZ
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 24
	ck = 0
	goto l
ba:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aY = eZ
	goto bb
bc:
	e1 = m.G0
	ar = e1 - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	b0 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b0
	b1 = 12
	e2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+b1)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+328)))
	as = ar
	Q = e4
	aZ = ar + b1
	goto bd
be:
	b3 = 1
	m.StepsLeft = b - 1
	e6 = Fn5539(m, Q, A, ap, b3, aq, aZ)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == b3 {
		cf = A
		cg = ap
		ch = aq
		ci = Q
		cj = 0
		goto m
	}
	q = e6
	goto bf
bg:
	b9 = A
	ca = ap
	cb = Q
	cc = A
	goto bi
e:
	at = int32(uint32(b4-12) >> 2)
	a1 = 127
	fa = base.B2i32(uint32(at) < uint32(a1))
	if uint32(at) < uint32(a1) {
		goto bo
	}
	b5 = a1
bp:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = b5<<19 | 1610612736
	b6 = a0
	b7 = at
	b8 = fa
	goto bh
bo:
	b5 = at
	goto bp
bj:
	cd = e8
	goto bk
bl:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aY == 1) != 0 {
		goto bq
	}
br:
	goto bm
bq:
	m.StepsLeft = b - 1
	Fn5540(m, q)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fd = m.G1
	if fd == ce {
		cf = b9
		cg = ca
		ch = q
		ci = cb
		cj = ce
		goto m
	}
	goto br
bn:
	m.G0 = as + 16
	ck = q
	goto l
al:
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 2
	fq = m.G0
	cl = 16
	a2 = fq - cl
	m.G0 = a2
	m.StepsLeft = b - 1
	cm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cm
	fr = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	m.StepsLeft = b - 1
	fs = Fn10718(m, fr)
	a = m.M
	b = m.StepsLeft
	m.G0 = a2 + cl
	au = base.B2i32(fs != 0)
	goto am
an:
	cn = 0
	fu = m.G1
	if fu == 2 {
		goto bs
	}
	a3 = D
	a4 = c
	a5 = s
	a6 = au
	co = cn
bt:
	fE = m.G1
	if fE == 2 {
		goto bu
	}
	cp = cn
bv:
	fL = m.G1
	if fL == 0 {
		goto bw
	}
	a9 = co
bx:
	fR = m.G1
	ct = 0
	if base.B2i32(fR == ct)|base.B2i32(cp == ct) != 0 {
		goto by
	}
bz:
	fU = m.G1
	if fU == 0 {
		goto bA
	}
n:
	f4 = m.G1
	if f4 == 1 {
		f = D
		g = au
		h = P
		i = p
		j = v
		k = 7
		goto a
	}
	goto ao
bs:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 20
	fy = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(R)))
	fA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(R)+16))
	a3 = fz
	a4 = fA
	a5 = fB
	a6 = fC
	co = fD
	goto bt
bB:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = a9
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	goto n
bu:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cp = fK
	goto bv
bw:
	fM = m.G0
	cq = 16
	a7 = fM - cq
	m.G0 = a7
	m.StepsLeft = b - 1
	a8 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a8
	cr = a8 + 8
	fN = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.StepsLeft = b - 1
	fO = Fn10719(m, fN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8+80))) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(fP+cq)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fQ | 2048
	a9 = a7
	goto bx
by:
	m.StepsLeft = b - 1
	fS = Fn10960(m, a3, 3281, a4, a5, a6)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bB
	}
	goto bz
bA:
	m.G0 = a9 + 16
	goto n
ap:
	m.StepsLeft = b - 1
	f7 = Fn7550(m, c, s, T)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = T
		g = ba
		h = bb
		i = bc
		j = bd
		k = 8
		goto a
	}
	cu = f7
	goto aq
ar:
	m.G0 = E + 16
	m.StepsLeft = b
	return av
}
func Fn6100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bx, by, bz, bA, bB, u, bC, bD, bE, bF, bG, aD, c, d, f int32
	var aE, bH, bI, bJ, bK, bL, bM, bN, h, bO, bP, aF, F, v, bQ, aG int32
	var W, G, bR, aH, X, bS, aI, bT, bU, H, bV, I, bW, bX, bY, aJ int32
	var bZ, aK, g, b0, b1, Y, aL, aM, b2, b3, Z, aN, aO, aa, b4, aP int32
	var aQ, ab, b5, ac, b6, b7, b8, b9, ca, J, cb, cc, cd, ce, q, ad int32
	var aR, aS, cf, cg, ch, ci, cj, ck, cl, aT, cm, cn, aU, ae, af, co int32
	var aV, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, K, cz, cA, cB, cC int32
	var r, i, cD, cE, aW, ag, aX, cF, cG, L, cH, aY, aZ, ah, cI, a0 int32
	var cJ, cK, cL, cM, cN, cO, cP, a1, cQ, cR, cS, cT, cU, cV, cW, a2 int32
	var cX, cY, N, cZ, a3, a4, c0, c1, a5, c2, c3, c4, c5, c6, c7, a6 int32
	var c8, c9, da, db, dc, a7, dd, e, de, a8, df, dg, a9, dh, w, di int32
	var ba, dj, ai, dk, dl, dm, dn, do, aj, dp, dq, dr, O, bb, bc, ds int32
	var dt, du, dv, dw, dx, dy, bd, dz, dA, be, ak, bf, dB, dC, bg, P int32
	var Q, R, dD, bh, dE, dF, x, dG, bi, dH, al, dI, dJ, dK, dL, dM int32
	var dN, am, dO, dP, dQ, bj, dR, o, dS, S, dT, bk, bl, an, s, dU int32
	var dV, dW, bm, bn, t, bo, dX, dY, dZ, p, d0, ao, bp, bq, ap, aq int32
	var T, d1, d2, y, z, A, d3, B, C, D, d4, d5, d6, ar, as, at int32
	var d7, au, d8, d9, ea, eb, ec, av, ed, ee, ef, U, aw, ax, eg, eh int32
	var ei, ej, ek, el, em, ay, en, br, eo, ep, az, eq, bs, er, es, bt int32
	var bu, et, eu, ev, ew, ex, ey, aA, ez, eA, eB, eC, eD, bv, V, bw int32
	var eE, eF, aB, eG, eH, eI, j, k, l, n, eJ, eK, eL, eM, eN, eO int32
	var E, eP, eQ, eR int32
	_ = cp
	aC = 0
	bx = m.G1
	if bx == 2 {
		goto l
	}
	aD = l0
	c = l1
	d = l2
	f = l3
	aE = aC
m:
	bH = m.G1
	if bH == 2 {
		goto n
	}
	h = aC
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	F = aD
	v = aE
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	G = F
s:
	bR = m.G1
	if G != 0 {
		goto t
	}
	aH = 1
u:
	X = 0
	bS = m.G1
	if base.B2i32(bS == X)|base.B2i32(h == X) != 0 {
		goto v
	}
	aI = X
w:
	if aI != 0 {
		goto x
	}
y:
	bU = m.G1
	if bU != 0 {
		goto z
	}
	H = base.B2i32(f == 1)
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	I = H
C:
	bW = m.G1
	if bW|I != 0 {
		goto D
	}
	g = f >> 1
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	ab = I
G:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
I:
	r = ab
	i = g
b:
	cD = m.G1
	if cD == 0 {
		goto J
	}
	L = r
K:
	cH = m.G1
	if cH == 0 {
		goto L
	}
	ah = L
M:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	e = i
O:
	de = m.G1
	if de == 0 {
		goto P
	}
	w = ah
Q:
	di = m.G1
	if w != 0 {
		goto R
	}
	ba = 1
S:
	if ba == 0 {
		an = w
		s = d
		goto e
	}
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	o = d
U:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	bl = w
W:
	an = bl
	s = o
e:
	dU = m.G1
	if dU == 0 {
		goto X
	}
	bn = an
	t = s
	bo = e
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	bp = bn
	bq = bo
aa:
	ap = bp
	aq = t
	T = bq
ab:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
ad:
	y = ap
	z = aq
	A = T
c:
	d3 = m.G1
	if d3 == 0 {
		goto ae
	}
	B = y
	C = z
	D = A
d:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
ag:
	d6 = m.G1
	if d6 == 0 {
		goto ah
	}
	ar = B
	as = C
	at = D
ai:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 7) != 0 {
		goto aj
	}
ak:
	eD = m.G1
	if eD == 0 {
		goto al
	}
	bv = ar
	V = as
	bw = at
am:
	eE = m.G1
	if eE == 0 {
		goto an
	}
	aB = bv
ao:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
aq:
	eI = m.G1
	if eI == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aD = bC
	c = bG
	d = bD
	f = bE
	aE = bF
	goto m
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = n
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = v
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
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
	h = bN
	goto o
p:
	bP = m.G0
	aF = bP - 16
	m.G0 = aF
	F = base.B2i32(c == 0)
	v = aF
	goto q
r:
	if F != 0 {
		B = F
		C = d
		D = f
		goto d
	}
	aG = c & 3
	if aG != 0 {
		B = aG
		C = d
		D = f
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&2048 != 0 {
		B = W
		C = d
		D = f
		goto d
	}
	G = base.B2i32(W&16415 != 16389)
	goto s
t:
	aH = bR
	goto u
v:
	aI = aH
	goto w
x:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = G
		k = d
		l = f
		n = 0
		goto a
	}
	goto y
z:
	H = G
	goto A
B:
	if H != 0 {
		r = H
		i = f
		goto b
	}
	I = base.B2i32(f&1 == 0)
	goto C
D:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 1) != 0 {
		goto as
	}
	aK = f
at:
	g = aK
	goto E
as:
	m.StepsLeft = b - 1
	bY = Fn7346(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bZ = m.G1
	if bZ == aJ {
		j = I
		k = d
		l = f
		n = aJ
		goto a
	}
	aK = bY
	goto at
F:
	b1 = base.B2i32(g <= 0)
	if g <= 0 {
		r = b1
		i = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&1015808 != 0 {
		r = Y
		i = g
		goto b
	}
	if Y&31 == 26 {
		Z = 12
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aM = 66584576
	if aL&aM != aM {
		goto au
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+16))))
	Z = b3
f:
	aN = Z - 20
	aO = 39
	if uint32(aN) < uint32(aO) {
		goto av
	}
	aa = aO
aw:
	b4 = base.B2i32(uint32(g) <= uint32(int32(uint32(aa)>>3)))
	if uint32(g) <= uint32(int32(uint32(aa)>>3)) {
		r = b4
		i = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(33554431 < uint32(aP))
	if 33554431 < uint32(aP) {
		r = aQ
		i = g
		goto b
	}
	ab = aQ
	goto G
au:
	Z = int32(uint32(aL)>>17)&508 + 12
	goto f
av:
	aa = aN
	goto aw
H:
	ac = 0
	b6 = m.G1
	if b6 == 2 {
		goto ax
	}
	q = c
	ad = g
	aR = ac
	aS = ac
ay:
	cf = m.G1
	if cf == 2 {
		goto az
	}
	aT = ac
aA:
	cm = m.G1
	if cm == 0 {
		goto aB
	}
	ae = aR
	af = aS
aC:
	co = m.G1
	aV = 0
	if base.B2i32(co == aV)|base.B2i32(aT == aV) != 0 {
		goto aD
	}
aE:
	cr = m.G1
	if cr == 0 {
		goto aF
	}
g:
	cC = m.G1
	if cC == 1 {
		j = ab
		k = d
		l = g
		n = 2
		goto a
	}
	goto I
ax:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	cc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = cb
	ad = cc
	aR = ce
	aS = cd
	goto ay
aG:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	goto g
az:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aT = cl
	goto aA
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if cn&16777216 != 0 {
		goto aH
	}
	aU = 19360416
aI:
	ae = q + 16
	af = aU
	goto aC
aH:
	aU = 19360304
	goto aI
aD:
	m.StepsLeft = b - 1
	cp = Fn9306(m, ae, af, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aG
	}
	goto aE
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cs | 32768
	goto g
J:
	cE = m.G0
	aW = 16
	ag = cE - aW
	m.G0 = ag
	m.StepsLeft = b - 1
	aX = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aX
	cF = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cG = Fn10719(m, cF)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aW
	L = base.B2i32(base.B2i32(cG != 0) == 0)
	goto K
L:
	if L != 0 {
		bn = L
		t = d
		bo = i
		goto Y
	}
	aY = *(*int32)(unsafe.Add(a, _consts[69]))
	aZ = base.B2i32(d != aY)
	if d != aY {
		ar = aZ
		as = d
		at = i
		goto ai
	}
	ah = aZ
	goto M
N:
	a0 = 0
	cJ = m.G1
	if cJ == 2 {
		goto aJ
	}
	a1 = a0
aK:
	cQ = m.G1
	if cQ == 2 {
		goto aL
	}
	a2 = a0
aM:
	cX = m.G1
	if cX == 0 {
		goto aN
	}
	N = a1
aO:
	cZ = m.G1
	a3 = 0
	if base.B2i32(cZ == a3)|base.B2i32(a2 == a3) != 0 {
		goto aP
	}
	a5 = N
aQ:
	c2 = m.G1
	if c2 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		j = ah
		k = d
		l = i
		n = 3
		goto a
	}
	e = a7
	goto O
aJ:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a1 = cP
	goto aK
aS:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = a4
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + a6
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = N
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + a6
	a7 = 0
	goto h
aL:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a2 = cW
	goto aM
aN:
	cY = *(*int32)(unsafe.Add(a, _consts[70]))
	N = cY
	goto aO
aP:
	a4 = 0
	m.StepsLeft = b - 1
	c0 = Fn7992(m, N, a4)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aS
	}
	a5 = c0
	goto aQ
aR:
	a7 = a5
	goto h
P:
	a8 = e + 20
	df = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if df&1 == 0 {
		goto aT
	}
	a9 = a8
aU:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	w = base.B2i32(dh<<30>>31&6 == 0)
	goto Q
aT:
	dg = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dg
	goto aU
R:
	ba = di
	goto S
T:
	ai = 0
	dk = m.G1
	if dk == 2 {
		goto aV
	}
	O = e
	bb = ai
	bc = ai
aW:
	ds = m.G1
	if ds == 2 {
		goto aX
	}
	bd = ai
aY:
	dz = m.G1
	if dz == 0 {
		goto aZ
	}
	P = O
	Q = bb
	R = bc
a0:
	dD = m.G1
	bh = 0
	if base.B2i32(dD == bh)|base.B2i32(bd == bh) != 0 {
		goto a1
	}
	x = P
a2:
	dG = m.G1
	if dG == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = m.G1
	if dR == 1 {
		j = w
		k = d
		l = e
		n = 4
		goto a
	}
	o = bj
	goto U
aV:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	dq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	O = dp
	bb = dr
	bc = dq
	goto aW
a4:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(am))) = P
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = Q
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	bj = 0
	goto i
aX:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bd = dy
	goto aY
aZ:
	dA = m.G0
	be = 16
	ak = dA - be
	m.G0 = ak
	bf = O + 20
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(O+be))))
	if dB&1 == 0 {
		goto a5
	}
	bg = bf
a6:
	P = ak + 12
	Q = ak
	R = bg
	goto a0
a5:
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dC
	goto a6
a1:
	m.StepsLeft = b - 1
	dE = Fn8000(m, R, P)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto a4
	}
	x = dE
	goto a2
a3:
	bi = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if dH&2 != 0 {
		goto a7
	}
	if bi != -1 {
		al = x
		goto j
	}
a8:
	al = x ^ -1
j:
	m.G0 = Q + 16
	bj = al
	goto i
a7:
	if x != bi {
		goto a8
	}
	al = x
	goto j
V:
	S = 3
	dT = base.B2i32(uint32(o+S) < uint32(S))
	if uint32(o+S) < uint32(S) {
		an = dT
		s = o
		goto e
	}
	bk = base.B2i32(o != 2)
	if o != 2 {
		bv = bk
		V = o
		bw = e
		goto am
	}
	bl = bk
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dV | 16384
	dW = base.B2i32(e == 0)
	if e == 0 {
		y = dW
		z = s
		A = e
		goto c
	}
	bm = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		ap = bm
		aq = s
		T = e
		goto ab
	}
	y = bm
	z = s
	A = e
	goto c
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dY & -16385
	dZ = *(*int32)(unsafe.Add(a, _consts[69]))
	if dZ == t {
		goto a9
	}
	p = t
ba:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	d0 = base.B2i32(p == 0)
	if p == 0 {
		y = d0
		z = t
		A = p
		goto c
	}
	ao = p & 3
	if ao != 0 {
		y = ao
		z = t
		A = p
		goto c
	}
	bp = ao
	bq = p
	goto aa
a9:
	p = 2
	goto ba
ac:
	m.StepsLeft = b - 1
	Fn5546(m, c, T)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		j = ap
		k = aq
		l = T
		n = 5
		goto a
	}
	goto ad
ae:
	m.G0 = v + 16
	m.StepsLeft = b
	return c
af:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = B
		k = C
		l = D
		n = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	au = 0
	d8 = m.G1
	if d8 == 2 {
		goto bb
	}
	U = 1
	aw = au
	ax = au
bc:
	eg = m.G1
	if eg == 2 {
		goto bd
	}
	ay = au
be:
	en = m.G1
	br = 0
	if base.B2i32(en == br)|base.B2i32(ay == br) != 0 {
		goto bf
	}
	az = U
bg:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(ay == 1) != 0 {
		goto bh
	}
bi:
	es = m.G1
	if es == 0 {
		goto bj
	}
bk:
	eC = m.G1
	if eC == 1 {
		j = ar
		k = as
		l = at
		n = 7
		goto a
	}
	goto ak
bb:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(av)))
	ee = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(av)+8))
	U = ed
	aw = ee
	ax = ef
	goto bc
k:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bu
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	goto bk
bd:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ay = em
	goto be
bf:
	m.StepsLeft = b - 1
	eo = Fn10738(m, U, aw, ax)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bt = U
		bu = 0
		goto k
	}
	az = eo
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5150(m, az)
	a = m.M
	b = m.StepsLeft
	bs = 1
	er = m.G1
	if er == bs {
		bt = az
		bu = bs
		goto k
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(v))) = V ^ V>>31
	eF = *(*int32)(unsafe.Add(a, _consts[71]))
	aB = eF
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, aB, 16971025, v)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = aB
		k = V
		l = bw
		n = 8
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6213(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bN, bO, bP, bQ, bR, n, bS, bT, bU, bV, bW, bX, bY, bZ, F int32
	var aQ, al, am, aR, aS, an, ao, b0, b1, b2, b3, b4, b5, b6, i, b7 int32
	var b8, aT, aU, b9, aV, K, o, ca, aW, aX, cb, aY, aZ, h, L, N int32
	var O, c, e, P, cc, a0, a1, a2, z, Q, R, d, cd, ce, a3, cf int32
	var a4, A, ap, cg, a5, ch, ci, j, cj, ck, aq, a6, cl, a7, a8, ar int32
	var S, as, at, cm, cn, a9, co, ba, g, au, f, cp, cq, bb, cr, cs int32
	var ct, T, U, cu, bc, av, cv, cw, cx, cy, cz, V, cA, cB, cC, cD int32
	var p, D, W, aw, cE, cF, cG, cH, cI, cJ, cK, E, cL, bd, ax, be int32
	var cM, cN, bf, cO, bg, bh, ay, az, cP, bi, cQ, cR, aA, X, cS, cT int32
	var bj, cU, bk, cV, bl, bm, bn, aB, cW, bo, aC, cX, cY, Y, cZ, c0 int32
	var c1, aD, aE, c2, c3, c4, c5, aF, c6, c7, c8, G, H, I, c9, da int32
	var db, dc, dd, de, Z, df, dg, dh, aG, di, k, dj, B, dk, bp, bq int32
	var dl, aa, dm, dn, do, aH, dp, dq, dr, br, C, aI, ds, ab, aJ, bs int32
	var bt, ac, ad, dt, aK, du, dv, dw, dx, dy, bu, dz, dA, bv, bw, dB int32
	var dC, dD, dE, dF, dG, dH, bx, dI, dJ, aL, by, aM, aN, dK, bz, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, bA, dT, dU, dV, dW, dX, dY, ae, dZ int32
	var d0, d1, aO, bB, bC, d2, bD, d3, bE, bF, af, ag, ah, ai, aj, ak int32
	var J, d4, bG, bH, bI, bJ, bK, bL, bM, d5, d6, aP, d7, d8, d9, q int32
	var r, s, t, u, v, w, x, ea, eb, ec, ed, ee, ef, y, eg, eh int32
	var ei int32
	l = 0
	bN = m.G1
	if bN == 2 {
		goto h
	}
	F = l0
	aQ = l
	al = l
	am = l
	aR = l
	aS = l
	an = l
	ao = l
i:
	b0 = m.G1
	if b0 == 2 {
		goto j
	}
	i = l
k:
	b7 = m.G1
	if b7 == 0 {
		goto l
	}
	aV = aQ
	K = aR
	o = aS
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	aY = aV
	aZ = an
o:
	h = F
	L = aY
	N = al
	O = am
	c = K
	e = aZ
	P = ao
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = m.G1
	if cc == 0 {
		goto p
	}
	z = L
	Q = N
	R = O
	d = P
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	A = Q
	ap = R
s:
	cg = m.G1
	a5 = 0
	if base.B2i32(cg == a5)|base.B2i32(i == a5) != 0 {
		goto t
	}
	j = z
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	S = j
	as = A
	at = ap
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	ba = S
y:
	g = ba
	au = as
	f = at
f:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	T = g
	U = au
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	k = T
C:
	dj = m.G1
	if dj != 0 {
		goto D
	}
	B = base.B2i32(k&-3 == 0)
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	aa = h
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	do = m.G1
	if do == 0 {
		goto J
	}
	aH = aa
K:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	br = k
M:
	C = aH
	aI = br
N:
	ds = m.G1
	if ds == 0 {
		goto O
	}
	ac = aI
	ad = B
P:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	dX = m.G1
	if dX == 0 {
		goto S
	}
	ae = C
T:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	d1 = m.G1
	if d1 == 0 {
		goto W
	}
	aO = ae
	bB = ac
	bC = ad
X:
	d2 = m.G1
	if d2 != 0 {
		goto Y
	}
	bD = aO + 8
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = bD
	bF = d3
Z:
	af = bE
	ag = bC
	ah = f
	ai = c
	aj = e
	ak = d
	J = bF
d:
	d4 = m.G1
	if d4 == 0 {
		goto aa
	}
	bG = af
	bH = J
	bI = ag
	bJ = ah
	bK = ai
	bL = aj
	bM = ak
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	aP = bG
ad:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	d9 = m.G1
	if d9 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 32
	bR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = bS
	aQ = bZ
	al = bT
	am = bU
	aR = bV
	aS = bW
	an = bX
	ao = bY
	goto i
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = x
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = w
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 32
	m.StepsLeft = b
	return 0
j:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i = b6
	goto k
l:
	b8 = m.G0
	aT = b8 - 16
	m.G0 = aT
	aU = F + 8
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aU
	K = b9
	o = aT
	goto m
n:
	aW = 0
	if K == aW {
		af = F
		ag = al
		ah = am
		ai = K
		aj = an
		ak = ao
		J = aW
		goto d
	}
	aX = F + 4
	cb = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = cb
	goto o
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = a0 + 40
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	z = a0
	Q = a2
	R = base.B2i32(a2 == 0)
	d = a1
	goto q
r:
	if R != 0 {
		S = z
		as = Q
		at = R
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Q
	ce = *(*int32)(unsafe.Add(a, uint32(z+32)))
	a3 = z + 36
	cf = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = ce + cf
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	A = a3
	ap = a4
	goto s
t:
	m.StepsLeft = b - 1
	ch = Fn6486(m, z, o, 2)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = h
		r = z
		s = A
		t = ap
		u = c
		v = e
		w = d
		x = 0
		goto a
	}
	j = ch
	goto u
v:
	ck = base.B2i32(j < 0)
	if j < 0 {
		g = j
		au = A
		f = ck
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq <= j {
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = 0
	a8 = aq - j
	ar = cl + j
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	g = a7
	au = A
	f = ar
	goto f
ah:
	a6 = 0
	a7 = j - aq
	a8 = a6
	ar = a6
	goto ai
x:
	m.StepsLeft = b - 1
	cn = Fn6463(m, S, e, c)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	co = m.G1
	if co == a9 {
		q = h
		r = S
		s = as
		t = at
		u = c
		v = e
		w = d
		x = a9
		goto a
	}
	ba = cn
	goto y
z:
	cq = base.B2i32(g == 0)
	if g == 0 {
		L = g
		N = cq
		O = f
		P = d
		goto c
	}
	if !(0 < g) {
		cr = *(*int32)(unsafe.Add(a, _consts[20]))
		cs = *(*int32)(unsafe.Add(a, uint32(h)))
		ct = *(*int32)(unsafe.Add(a, uint32(cs)))
		T = cr
		U = ct
		goto A
	}
	bb = base.B2i32(g == c)
	if g == c {
		aO = h
		bB = g
		bC = bb
		goto X
	}
	L = g
	N = bb
	O = f
	c = c - g
	e = g + e
	P = d
	goto c
B:
	bc = 2
	av = 0
	cv = m.G1
	if cv == bc {
		goto aj
	}
	p = T
	D = U
	W = 5
	aw = bc
ak:
	cE = m.G1
	if cE == 2 {
		goto al
	}
	E = av
am:
	cL = m.G1
	if cL == 0 {
		goto an
	}
	ax = av
	be = av
ao:
	cM = m.G1
	if cM == 0 {
		goto ap
	}
	bf = ax
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	ay = p
	az = D
as:
	cP = m.G1
	bi = 0
	if base.B2i32(cP == bi)|base.B2i32(E == bi) != 0 {
		goto at
	}
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	aA = ay
	X = az
aw:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(E == 1) != 0 {
		goto ax
	}
	bk = X
ay:
	cV = m.G1
	if cV == 0 {
		goto az
	}
	bm = aA
aA:
	bn = bm
	aB = bk
aB:
	cW = m.G1
	if cW == 0 {
		goto aC
	}
	bo = bn
	aC = aB
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	Y = bo
aF:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(E == 2) != 0 {
		goto aG
	}
aH:
	c1 = m.G1
	if c1 == 0 {
		goto aI
	}
	aD = Y
	aE = aC
aJ:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(E == 3) != 0 {
		goto aK
	}
aL:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
	aF = aD
aN:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(E == 4) != 0 {
		goto aO
	}
aP:
	c8 = m.G1
	if c8 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	di = m.G1
	if di == 1 {
		q = h
		r = T
		s = U
		t = f
		u = c
		v = e
		w = d
		x = 2
		goto a
	}
	k = aG
	goto C
aj:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	cB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	p = cA
	D = cB
	W = cC
	aw = cD
	goto ak
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = I
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aw
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	aG = 0
	goto e
al:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	E = cK
	goto am
an:
	bd = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ax = bd
	be = base.B2i32(bd == 0)
	goto ao
ap:
	if be != 0 {
		bo = p
		aC = D
		goto aD
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if cN < 0 {
		aD = p
		aE = D
		goto aJ
	}
	bf = base.B2i32(p == 6)
	goto aq
ar:
	if bf != 0 {
		aA = p
		X = D
		goto aw
	}
	bg = 2
	bh = base.B2i32(p != 27)
	if p != 27 {
		bn = bh
		aB = bg
		goto aB
	}
	ay = bh
	az = bg
	goto as
at:
	m.StepsLeft = b - 1
	Fn10084(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		G = ay
		H = az
		I = 0
		goto b
	}
	goto au
av:
	aG = W
	goto e
ax:
	m.StepsLeft = b - 1
	cT = Fn6208(m, X, W, aw)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cU = m.G1
	if cU == bj {
		G = aA
		H = X
		I = bj
		goto b
	}
	bk = cT
	goto ay
az:
	m.StepsLeft = b - 1
	bl = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bl))) = 6
	bm = bl
	goto aA
aC:
	aG = aB
	goto e
aE:
	cY = *(*int32)(unsafe.Add(a, _consts[60]))
	Y = cY
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4979(m, Y, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		G = Y
		H = aC
		I = 2
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn10084(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		G = aD
		H = aE
		I = 3
		goto b
	}
	goto aL
aM:
	c5 = *(*int32)(unsafe.Add(a, _consts[60]))
	aF = c5
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4979(m, aF, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		G = aF
		H = aE
		I = 4
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	B = U
	goto E
F:
	if B == 0 {
		goto aR
	}
	bp = 0
	bq = base.B2i32(k == bp)
	if bq == bp {
		af = bq
		ag = B
		ah = f
		ai = c
		aj = e
		ak = d
		J = -1
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, _consts[72]))
	aa = dl
	goto G
aR:
	if k&1 == 0 {
		aH = h
		goto K
	}
	C = h
	aI = k >> 1
	goto N
H:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 16987347, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		q = aa
		r = k
		s = B
		t = f
		u = c
		v = e
		w = d
		x = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	dq = Fn7346(m, k)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		q = aH
		r = k
		s = B
		t = f
		u = c
		v = e
		w = d
		x = 4
		goto a
	}
	br = dq
	goto M
O:
	if aI == 0 {
		af = C
		ag = B
		ah = f
		ai = c
		aj = e
		ak = d
		J = -1
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	aJ = base.B2i32(ab == 0)
	if ab == 0 {
		bG = C
		bH = ab
		bI = aJ
		bJ = f
		bK = c
		bL = e
		bM = d
		goto ab
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	bt = base.B2i32(0 <= bs)
	if 0 <= bs {
		h = C
		L = bt
		N = aJ
		O = f
		P = d
		goto c
	}
	ac = bt
	ad = aJ
	goto P
Q:
	aK = 0
	du = m.G1
	if du == 2 {
		goto aS
	}
	bv = aK
	bw = aK
aT:
	dB = m.G1
	if dB == 2 {
		goto aU
	}
	bx = aK
aV:
	dI = m.G1
	if dI == 0 {
		goto aW
	}
	aM = bv
	aN = bw
aX:
	dK = m.G1
	bz = 0
	if base.B2i32(dK == bz)|base.B2i32(bx == bz) != 0 {
		goto aY
	}
aZ:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
g:
	dW = m.G1
	if dW == 1 {
		q = C
		r = ac
		s = ad
		t = f
		u = c
		v = e
		w = d
		x = 5
		goto a
	}
	goto R
aS:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bu)))
	dA = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = dA
	bw = dz
	goto aT
a1:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aN
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aM
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto g
aU:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bx = dH
	goto aV
aW:
	dJ = m.G0
	aL = dJ - 16
	m.G0 = aL
	m.StepsLeft = b - 1
	by = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = by
	aM = by
	aN = aL
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn10083(m, aM)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto a1
	}
	goto aZ
a0:
	m.G0 = aN + 16
	goto g
S:
	dY = *(*int32)(unsafe.Add(a, _consts[60]))
	ae = dY
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, ae, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		q = ae
		r = ac
		s = ad
		t = f
		u = c
		v = e
		w = d
		x = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bE = aO
	bF = bB
	goto Z
aa:
	m.G0 = o + 16
	m.StepsLeft = b
	return J
ac:
	d6 = *(*int32)(unsafe.Add(a, _consts[60]))
	aP = d6
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4979(m, aP, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		q = aP
		r = bH
		s = bI
		t = bJ
		u = bK
		v = bL
		w = bM
		x = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6267(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, e, am, p, h int32
	var an, a8, a9, ba, bb, bc, bd, be, i, bf, bg, ao, j, B, bh, bi int32
	var ap, bj, q, C, bk, aq, bl, ar, bm, bn, r, bo, D, bp, E, as int32
	var bq, br, at, X, au, bs, bt, F, G, H, bu, s, bv, bw, bx, by int32
	var bz, k, bA, bB, bC, bD, bE, bF, I, J, K, av, Y, aw, bG, bH int32
	var bI, bJ, bK, bL, bM, Z, bN, bO, ax, L, N, bP, ay, bQ, bR, t int32
	var bS, bT, az, aA, bU, bV, aB, bW, O, bX, aC, bY, aD, bZ, b0, aE int32
	var b1, aF, aa, b2, aG, aH, b3, b4, b5, b6, b7, b8, l, b9, ca, cb int32
	var aI, aJ, cc, aK, cd, ab, P, u, ce, cf, b, cg, ch, ci, Q, cj int32
	var ac, R, ad, ck, cl, cm, d, cn, ae, co, aL, S, aM, aN, cp, T int32
	var U, V, cq, aO, cr, cs, ct, cu, cv, af, cw, cx, cy, v, ag, aP int32
	var cz, cA, cB, cC, cD, cE, cF, ah, cG, cH, W, aQ, cI, aR, aS, cJ int32
	var cK, cL, cM, ai, cN, aT, cO, cP, aU, aV, cQ, cR, cS, cT, cU, cV int32
	var aj, cW, cX, cY, cZ, c0, w, x, y, z, c1, c2, c3, c4, c5, c6 int32
	var A, c7, c8, c9 int32
	var aW, f, ak, da, aX, g, al, db int64
	n = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	e = l0
	am = n
	p = n
	h = n
	an = n
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	i = n
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	j = am
	B = an
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	q = j
	C = p
o:
	bk = m.G1
	if q != 0 {
		goto p
	}
	aq = 1
q:
	if aq != 0 {
		goto r
	}
	ac = q
	R = C
	ad = h
s:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	d = ac
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	aL = ad
w:
	S = d
	aM = R
	aN = aL
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	T = S
	U = aM
	V = aN
b:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 4) != 0 {
		goto z
	}
A:
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = a3
	am = a7
	p = a4
	h = a5
	an = a6
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = z
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = B
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	m.StepsLeft = c
	return 0
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto k
l:
	bg = m.G0
	ao = bg - 16
	m.G0 = ao
	j = base.B2i32(e == 0)
	B = ao
	goto m
n:
	if j != 0 {
		T = j
		U = p
		V = h
		goto b
	}
	if e&3 != 0 {
		T = j
		U = p
		V = h
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi&31 != 11 {
		T = j
		U = p
		V = h
		goto b
	}
	ap = e + 12
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = base.B2i32(bj == 0)
	C = ap
	goto o
p:
	aq = bk
	goto q
r:
	bl = m.G1
	ar = 0
	if base.B2i32(bl == ar)|base.B2i32(i == ar) != 0 {
		goto C
	}
	r = q
D:
	bo = m.G1
	if bo != 0 {
		goto E
	}
	D = base.B2i32(r == 0)
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	F = r
	G = D
	H = h
H:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	aK = G
J:
	cd = m.G1
	if cd == 0 {
		goto K
	}
L:
	ab = F
	P = aK
	u = H
c:
	ce = m.G1
	if ce == 0 {
		goto M
	}
	b = ab
N:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	ac = b
	R = P
	ad = u
	goto s
C:
	m.StepsLeft = c - 1
	bm = Fn6247(m, e)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		w = q
		x = C
		y = h
		z = 0
		goto a
	}
	r = bm
	goto D
E:
	D = C
	goto F
G:
	if D != 0 {
		ab = r
		P = D
		u = h
		goto c
	}
	E = r + 16
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = base.B2i32(as == 0)
	if as == 0 {
		ab = E
		P = bq
		u = h
		goto c
	}
	br = m.G0
	at = 16
	X = br - at
	m.G0 = X
	m.StepsLeft = c - 1
	au = Fn11031(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	bs = *(*int32)(unsafe.Add(a, uint32(au+28)))
	*(*int32)(unsafe.Add(a, uint32(bs+144))) = 2
	m.G0 = X + at
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	F = E
	G = bt
	H = B + 12
	goto H
I:
	s = 0
	bv = m.G1
	if bv == 2 {
		goto R
	}
	I = G
	J = H
	K = s
	av = s
	Y = s
	aw = s
S:
	bG = m.G1
	if bG == 2 {
		goto T
	}
	Z = s
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = av
	N = aw
W:
	bP = m.G1
	ay = 0
	if base.B2i32(bP == ay)|base.B2i32(Z == ay) != 0 {
		goto X
	}
	t = K
Y:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto Z
	}
	az = base.B2i32(t == 2)
aa:
	if az != 0 {
		goto ab
	}
	aA = 1
ac:
	if aA == 0 {
		aa = L
		goto d
	}
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Z == 1) != 0 {
		goto ad
	}
	O = Y
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	aF = L
ag:
	aa = aF
d:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = 1
	cc = m.G1
	if cc == aJ {
		w = F
		x = G
		y = H
		z = aJ
		goto a
	}
	aK = aI
	goto J
R:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = bA
	J = bF
	K = bB
	av = bC
	Y = bE
	aw = bD
	goto S
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aH
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Y
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	aI = 0
	goto e
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	Z = bM
	goto U
V:
	bO = m.G0
	ax = bO - 16
	m.G0 = ax
	L = 0
	N = ax
	goto W
X:
	m.StepsLeft = c - 1
	bQ = Fn8128(m, I, K)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aG = K
		aH = 0
		goto f
	}
	t = bQ
	goto Y
Z:
	az = I
	goto aa
ab:
	aA = bS
	goto ac
ad:
	m.StepsLeft = c - 1
	bV = Fn5024(m, t, 19466540)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bW = m.G1
	if bW == aB {
		aG = t
		aH = aB
		goto f
	}
	O = bV
	goto ae
af:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if J != 0 {
		goto ai
	}
aj:
	aD = -1
	if aC == aD {
		goto ak
	}
	m.StepsLeft = c - 1
	aE = Fn11031(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aE
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	*(*int32)(unsafe.Add(a, uint32(b1+144))) = t
	aF = aC
	goto ag
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(O+4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	goto aj
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = c - 1
	b0 = Fn5242(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ
	aa = aD
	goto d
ah:
	m.G0 = N + 16
	aI = aa
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto L
M:
	cf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	b = cf
	goto N
O:
	m.StepsLeft = c - 1
	Fn6242(m, b)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		w = b
		x = P
		y = u
		z = 2
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = f
	ak = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b+20))) = ak
	*(*int64)(unsafe.Add(a, uint32(b+12))) = f
	*(*int64)(unsafe.Add(a, uint32(b+36))) = f
	*(*int64)(unsafe.Add(a, uint32(b+44))) = f
	*(*int64)(unsafe.Add(a, uint32(b+52))) = f
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+84))) = f
	*(*int64)(unsafe.Add(a, uint32(b+92))) = f
	*(*int64)(unsafe.Add(a, uint32(b+100))) = f
	*(*int64)(unsafe.Add(a, uint32(b+116))) = ak
	*(*int64)(unsafe.Add(a, uint32(b+108))) = aW
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = f
	*(*int64)(unsafe.Add(a, uint32(b+72))) = f
	*(*int64)(unsafe.Add(a, uint32(b+124))) = 8589934594
	Q = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+136))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+140))) = ak
	*(*int32)(unsafe.Add(a, uint32(Q))) = Q
	cj = *(*int32)(unsafe.Add(a, _consts[65]))
	da = *(*int64)(unsafe.Add(a, uint32(cj+192)))
	*(*int64)(unsafe.Add(a, uint32(b+152))) = da
	S = b
	aM = Q
	aN = u
	goto x
t:
	m.StepsLeft = c - 1
	cl = Fn5715(m, 160)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		w = ac
		x = R
		y = ad
		z = 3
		goto a
	}
	d = cl
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = aX
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = g
	al = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 2
	ae = d + 132
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = ae
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	co = *(*int32)(unsafe.Add(a, _consts[65]))
	db = *(*int64)(unsafe.Add(a, uint32(co+192)))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = db
	aL = ae
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	m.G0 = B + 16
	m.StepsLeft = c
	return S
z:
	aO = 0
	cr = m.G1
	if cr == 2 {
		goto al
	}
	v = e
	ag = 11
	aP = aO
am:
	cz = m.G1
	if cz == 2 {
		goto an
	}
	ah = aO
ao:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto ap
	}
	W = base.B2i32(v != 10)
aq:
	if W != 0 {
		goto ar
	}
	aQ = 1
as:
	if aQ != 0 {
		goto at
	}
au:
	cL = m.G1
	if cL == 0 {
		goto av
	}
	ai = W
aw:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
aA:
	cZ = m.G1
	if cZ == 1 {
		w = T
		x = U
		y = V
		z = 4
		goto a
	}
	goto A
al:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	cx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	v = cw
	ag = cx
	aP = cy
	goto am
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aV
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aU
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	goto aA
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ah = cF
	goto ao
ap:
	W = aP
	goto aq
ar:
	aQ = cG
	goto as
at:
	cI = m.G1
	aR = 0
	if base.B2i32(cI == aR)|base.B2i32(ah == aR) != 0 {
		goto aB
	}
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	goto au
aB:
	aS = 0
	m.StepsLeft = c - 1
	Fn5009(m, 16891836, aS)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aU = W
		aV = aS
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = c - 1
	cM = Fn5023(m, v)
	a = m.M
	c = m.StepsLeft
	ai = cM
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn5022(m, v, ai, ag)
	a = m.M
	c = m.StepsLeft
	aT = 1
	cO = m.G1
	if cO == aT {
		aU = ai
		aV = aT
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bj
	cH = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	aJ = Fn10718(m, cH)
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
	c0 = Fn5896(m, E, ac)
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
	c6 = Fn5896(m, N, aN)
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
	dl = *(*int32)(unsafe.Add(a, _consts[73]))
	ae = dl
	goto C
D:
	m.StepsLeft = b - 1
	Fn4979(m, ae, 16880971, 0)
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
	dM = Fn10952(m, g, 3345, aY, aY)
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
	d2 = Fn6446(m, B, A, x, d)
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
	eq = *(*int32)(unsafe.Add(a, _consts[61]))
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
	et = Fn9884(m, 16857542, 7)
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
	*(*int32)(unsafe.Add(a, _consts[61])) = a2
	goto bm
a7:
	bQ = 0
	m.StepsLeft = b - 1
	ex = Fn10953(m, h, U, bQ, bQ, h)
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
	eB = Fn9506(m, am)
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
	eG = Fn5337(m, an)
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
	Fn6257(m, ar, as, d, at, W, V)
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
	fe = Fn7372(m, av, b2)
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
	fx = Fn6262(m, B, aw, ax, az, ay, X)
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
	fR = Fn10738(m, aG, a9, ba)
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
	Fn5150(m, bc)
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
func Fn6606(m *base.Module, l0 int32) int32 {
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
	if J == 19361264 {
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
	Fn5019(m, I, 19361264)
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
	bl = Fn6536(m, K, k, C)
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
	bq = *(*int32)(unsafe.Add(a, _consts[74]))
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
	bs = Fn6530(m, 0, d, y)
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
	if P == 19361264 {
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
	Fn5019(m, N, 19361264)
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
	Fn5020(m, z, 16830111)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[75]))
	U = bQ
	goto O
P:
	m.StepsLeft = b - 1
	Fn4979(m, U, 16987714, 0)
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
	Fn5020(m, V, 16830111)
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
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bj = Fn6675(m, d, v, p, 30, 2, o)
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
	bq = Fn6675(m, d, y, z, 28, 2, e)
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
	Fn6688(m, d, c, R)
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
func Fn6874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bp, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, h, c, aI, n, o, p, aJ, aK, aL, aM, bE, bF, bG, bH, bI int32
	var bJ, bK, i, bL, aN, aO, aP, A, j, af, ag, ah, bM, aQ, aR, w int32
	var x, k, bN, B, aS, aT, bO, bP, Q, C, bQ, aU, aV, bR, bS, R int32
	var bT, aW, ai, aX, aY, bU, D, aZ, a0, bV, E, a1, bW, S, bX, bY int32
	var aj, ak, a2, a3, al, am, an, bZ, ao, b0, b1, ap, b2, F, a4, G int32
	var T, b3, b4, U, b5, b6, b7, V, b8, b9, ca, H, a5, I, W, cb int32
	var cc, X, cd, ce, cf, Y, cg, ch, ci, Z, aq, cj, ck, cl, ar, cm int32
	var as, J, K, at, cn, au, co, cp, cq, cr, cs, a6, ct, cu, a7, a8 int32
	var cv, cw, cx, cy, cz, cA, cB, a9, cC, cD, ba, cE, aa, L, cF, cG int32
	var bb, cH, cI, cJ, cK, cL, cM, cN, cO, cP, bc, cQ, cR, cS, bd, cT int32
	var av, cU, aw, cV, y, cW, cX, cY, cZ, c0, f, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, N, ab, ax, O, be, bf, bg, bh, bi, da, db, dc int32
	var dd, de, df, dg, ac, dh, di, ay, bj, dj, az, dk, bk, aA, aB, ad int32
	var aC, aD, dl, bl, bm, dm, dn, l, do, dp, ae, dq, dr, bn, ds, dt int32
	var du, dv, dw, dx, dy, aE, aF, aG, dz, dA, dB, dC, dD, dE, g, dF int32
	var dG, dH, dI, aH, dJ, bo, P, dK, q, r, s, t, u, v, dL, dM int32
	var dN, dO, dP, dQ, e, dR, dS, dT int32
	z = 0
	bp = m.G1
	if bp == 2 {
		goto j
	}
	h = l0
	c = l1
	aI = l2
	n = l3
	o = l4
	p = l5
	aJ = z
	aK = z
	aL = z
	aM = z
k:
	bE = m.G1
	if bE == 2 {
		goto l
	}
	i = z
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	aP = aJ
	A = aL
o:
	j = aI
	af = aP
	ag = aK
	ah = aM
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = m.G1
	if bM == 0 {
		goto p
	}
	w = af
	x = ag
	k = ah
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
s:
	B = j
	aS = w
	aT = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto u
	}
	Q = aS
	C = aT
v:
	bQ = m.G1
	aU = 0
	if base.B2i32(bQ == aU)|base.B2i32(i == aU) != 0 {
		goto w
	}
	R = Q
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	aX = B
	aY = R
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	D = aX
	aZ = aY
	a0 = C
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	al = aZ
	am = a0
	an = k
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	ap = am
F:
	b2 = m.G1
	if b2 == 0 {
		P = ap
		goto b
	}
	F = D
	a4 = al
	G = ap
	T = an
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
	U = a4
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	V = U
K:
	b8 = m.G1
	if b8 == 0 {
		goto L
	}
	H = F
	a5 = V
	I = G
	W = T
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	X = a5
O:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	Y = X
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	Z = H
	aq = Y
S:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	ar = I
U:
	cm = m.G1
	if cm == 0 {
		P = ar
		goto b
	}
	as = Z
	J = aq
	K = ar
	at = W
V:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	av = c
X:
	cU = m.G1
	if cU == 0 {
		goto Y
	}
	aw = av
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	aH = K
g:
	dJ = m.G1
	if dJ != 0 {
		goto ac
	}
	bo = 0
ad:
	P = bo
b:
	dK = m.G1
	if dK == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 40
	bt = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bu
	c = bD
	aI = bv
	n = bw
	o = bx
	p = by
	aJ = bz
	aK = bA
	aL = bB
	aM = bC
	goto k
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = v
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 40
	m.StepsLeft = b
	return 0
l:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	i = bK
	goto m
n:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	aP = aN
	A = aO
	goto o
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = int32(uint32(aQ)>>8) & 127
	w = aR
	x = aQ
	k = aR - 43
	goto q
r:
	switch k {
	case 0:
	default:
		as = j
		J = w
		K = x
		at = k
		goto V
	case 33:
		F = j
		a4 = w
		G = x
		T = k
		goto G
	case 34:
		H = j
		a5 = w
		I = x
		W = k
		goto M
	case 35:
		D = j
		aZ = w
		a0 = x
		goto B
	}
	goto s
u:
	bP = *(*int32)(unsafe.Add(a, uint32(B+24)))
	Q = bP
	C = 0
	goto v
w:
	aV = 0
	m.StepsLeft = b - 1
	bR = Fn6899(m, h, c, Q, n, o, p, aV)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = c
		r = B
		s = Q
		t = C
		u = k
		v = aV
		goto a
	}
	R = bR
	goto x
y:
	aW = base.B2i32(R == 0)
	if R == 0 {
		P = C
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B+32)))
	if ai != 0 {
		B = ai
		aS = aW
		aT = C
		goto t
	}
	aX = ai
	aY = aW
	goto z
A:
	P = 1
	goto b
C:
	E = *(*int32)(unsafe.Add(a, uint32(D+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	bW = base.B2i32(a1&32512 != 11008)
	if a1&32512 != 11008 {
		a2 = bW
		a3 = k
		goto af
	}
	S = E
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S+24)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aj = int32(uint32(bY)>>8)&127 - 59
	switch aj {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 52:
		goto ah
	default:
		a2 = S
		a3 = aj
	}
af:
	al = E
	am = a2
	an = a3
	goto D
ai:
	j = E
	af = E
	ag = ak
	ah = aj
	goto f
ah:
	ak = *(*int32)(unsafe.Add(a, uint32(S+32)))
	if ak != 0 {
		S = ak
		goto ag
	}
	goto ai
E:
	ao = 1
	m.StepsLeft = b - 1
	b0 = Fn6899(m, h, c, D, n, o, p, ao)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == ao {
		q = c
		r = D
		s = al
		t = am
		u = an
		v = ao
		goto a
	}
	ap = b0
	goto F
H:
	b4 = *(*int32)(unsafe.Add(a, uint32(F+24)))
	U = b4
	goto I
J:
	m.StepsLeft = b - 1
	b6 = Fn6874(m, h, c, U, n, o, p)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = c
		r = F
		s = U
		t = G
		u = T
		v = 2
		goto a
	}
	V = b6
	goto K
L:
	b9 = base.B2i32(V == 0)
	if V == 0 {
		aH = G
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F+28)))
	j = ca
	af = b9
	ag = G
	ah = T
	goto f
N:
	cc = *(*int32)(unsafe.Add(a, uint32(H+24)))
	X = cc
	goto O
P:
	m.StepsLeft = b - 1
	ce = Fn6874(m, h, c, X, n, o, p)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		q = c
		r = H
		s = X
		t = I
		u = W
		v = 3
		goto a
	}
	Y = ce
	goto Q
R:
	ch = base.B2i32(Y == 0)
	if Y == 0 {
		aH = I
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H+28)))
	Z = ci
	aq = ch
	goto S
T:
	m.StepsLeft = b - 1
	ck = Fn6899(m, h, c, Z, n, o, p, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		q = c
		r = Z
		s = aq
		t = I
		u = W
		v = 4
		goto a
	}
	ar = ck
	goto U
W:
	au = 0
	co = m.G1
	if co == 2 {
		goto aj
	}
	a7 = au
	a8 = au
ak:
	cv = m.G1
	if cv == 2 {
		goto al
	}
	a9 = au
am:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	aa = a7
	L = a8
ao:
	cF = m.G1
	if cF == 0 {
		goto ap
	}
aq:
	cG = m.G1
	bb = 0
	if base.B2i32(cG == bb)|base.B2i32(a9 == bb) != 0 {
		goto ar
	}
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		q = c
		r = as
		s = J
		t = K
		u = at
		v = 5
		goto a
	}
	av = bd
	goto X
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)))
	cu = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = cu
	a8 = ct
	goto ak
aw:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = L
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = aa
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	bd = 0
	goto h
al:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a9 = cB
	goto am
an:
	cD = m.G0
	ba = cD - 16
	m.G0 = ba
	m.StepsLeft = b - 1
	cE = Fn7303(m, J)
	a = m.M
	b = m.StepsLeft
	aa = cE
	L = ba
	goto ao
ap:
	if aa != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5009(m, 16908138, L)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aw
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = L + 16
	bd = aa
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	aw = K >> 15
	goto Z
aa:
	y = 0
	cW = m.G1
	if cW == 2 {
		goto ax
	}
	N = h
	ab = aw
	ax = 16963853
	O = A
	be = y
	bf = y
	bg = y
	bh = y
	bi = y
ay:
	da = m.G1
	if da == 2 {
		goto az
	}
	ac = y
aA:
	dh = m.G1
	if dh == 0 {
		goto aB
	}
	aA = be
	aB = bf
	ad = bg
	aC = bh
	aD = bi
aC:
	dl = m.G1
	bl = 0
	if base.B2i32(dl == bl)|base.B2i32(ac == bl) != 0 {
		goto aD
	}
	l = O
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	ae = ab
aG:
	dq = m.G1
	if dq == 0 {
		goto aH
	}
aI:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ac == 1) != 0 {
		goto aJ
	}
c:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ac == 2) != 0 {
		goto aK
	}
aL:
	dv = m.G1
	if dv == 0 {
		goto d
	}
aM:
	dw = m.G1
	if dw == 0 {
		goto aN
	}
d:
	dy = m.G1
	if dy == 0 {
		goto aO
	}
i:
	dI = m.G1
	if dI == 1 {
		q = aw
		r = as
		s = J
		t = K
		u = at
		v = 6
		goto a
	}
	goto ab
ax:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 36
	c0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = c1
	ab = c9
	ax = c2
	O = c3
	be = c4
	bf = c5
	bg = c6
	bh = c7
	bi = c8
	goto ay
e:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aG
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aD
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 36
	goto i
az:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	ac = dg
	goto aA
aB:
	di = m.G0
	ay = di - 16
	m.G0 = ay
	bj = N + 8
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	az = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.StepsLeft = b - 1
	dk = Fn7048(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = O
	if az != 6 {
		goto aP
	}
	bk = 0
aQ:
	aA = az
	aB = ay
	ad = bj
	aC = bk
	aD = dk
	goto aC
aP:
	bk = az
	goto aQ
aD:
	bm = 0
	m.StepsLeft = b - 1
	dm = Fn4978(m, aC, aD, ab, -1, bm, ax, O)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		aE = ab
		aF = O
		aG = bm
		goto e
	}
	l = dm
	goto aE
aF:
	switch aA {
	case 0:
		goto aM
	default:
		goto d
	case 2:
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = l
	ae = base.B2i32(l == 0)
	goto aG
aH:
	if ae != 0 {
		goto c
	}
	if l&3 != 0 {
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5546(m, N, l)
	a = m.M
	b = m.StepsLeft
	bn = 1
	ds = m.G1
	if ds == bn {
		aE = ae
		aF = l
		aG = bn
		goto e
	}
	goto c
aK:
	m.StepsLeft = b - 1
	Fn5208(m, l)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aE = ae
		aF = l
		aG = 2
		goto e
	}
	goto aL
aN:
	dx = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 6
	goto d
aO:
	m.G0 = aB + 16
	goto i
ac:
	bo = aH
	goto ad
ae:
	m.G0 = A + 16
	m.StepsLeft = b
	return P
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bb, bc, bd, be, bf, d, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, j, l, G, y, z, A, H, aD, aE, n, br, bs, bt int32
	var bu, bv, bw, bx, I, by, bz, J, B, aF, bA, bB, Y, bC, aG, bD int32
	var Z, aH, o, bE, aI, bF, aa, f, bG, aJ, bH, ab, ac, bI, ad, bJ int32
	var aK, bK, bL, aL, bM, p, K, bN, ae, g, bO, aM, bP, af, ag, bQ int32
	var ah, bR, aN, bS, bT, aO, bU, q, r, ai, aj, ak, h, bV, aP, bW int32
	var al, am, bX, an, bY, aQ, bZ, b0, aR, b1, s, L, N, aS, aT, C int32
	var O, D, E, aU, c, t, F, b2, b3, aV, ao, i, b4, aW, b5, ap int32
	var aq, b6, ar, b7, aX, b8, b9, aY, ca, u, P, aZ, as, v, cb, a0 int32
	var a1, cc, cd, ce, Q, R, at, cf, S, au, cg, a2, ch, a3, a4, ci int32
	var w, T, U, cj, ck, a5, cl, V, cm, a6, a7, a8, cn, co, av, W int32
	var aw, cp, X, cq, cr, cs, a9, ax, ay, ct, ba, cu, az, aA, aB, aC int32
	var cv, cw, cx, cy, cz, cA, e, cB, cC, cD int32
	x = 0
	bb = m.G1
	if bb == 2 {
		goto v
	}
	k = l0
	j = l1
	l = l2
	G = l3
	y = l4
	z = l5
	A = l6
	H = l7
	aD = x
	aE = x
	n = x
w:
	br = m.G1
	if br == 2 {
		goto x
	}
	I = x
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	aU = x
	c = aD
	t = aE
	F = n
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	v = t
C:
	cb = m.G1
	a0 = 0
	if base.B2i32(cb == a0)|base.B2i32(I == a0) != 0 {
		goto D
	}
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	T = j
	U = F
G:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(I == 1) != 0 {
		goto H
	}
	V = T
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	av = V
	W = v
	aw = U
n:
	cp = m.G1
	if cp != 0 {
		goto K
	}
	X = c + 28
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(I == 2) != 0 {
		goto M
	}
	a9 = X
N:
	ax = a9
	ay = W
o:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 44
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bg
	j = bq
	l = bh
	G = bi
	y = bj
	z = bk
	A = bl
	H = bm
	aD = bn
	aE = bo
	n = bp
	goto w
g:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aC
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aB
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 44
	m.StepsLeft = b
	return 0
x:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	I = bx
	goto y
z:
	bz = m.G0
	J = bz - 32
	m.G0 = J
	B = 1
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = B
	if k == 0 {
		D = B
		E = n
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if uint32(aF) < 2 {
		D = B
		E = n
		goto f
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if bA&96 != 32 {
		D = B
		E = n
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(bB+aF<<2-4)))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if bC != 91 {
		D = B
		E = n
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	if aG != 0 {
		goto P
	}
	aT = n
Q:
	C = 0
	O = aT
h:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = C
	D = C
	E = O
f:
	aU = base.B2i32(j == 0)
	c = J
	t = D
	F = E
	goto A
P:
	bD = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	Z = bD
	aH = aG
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	switch bE - 8 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		N = o
	}
i:
	aS = aH - 1
	if aS != 0 {
		Z = Z + 4
		aH = aS
		goto R
	}
	aT = N
	goto Q
T:
	ai = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = base.B2i32(ai == 0)
	if ai == 0 {
		N = aj
		goto i
	}
	ak = 0
	h = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	switch bV - 6 {
	case 0:
		goto U
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		s = ak
		goto a
	case 31:
		goto V
	case 64:
		goto W
	case 79:
		goto X
	case 80:
		goto Y
	case 81:
		goto Z
	}
	s = 1
a:
	L = s
j:
	if L == 0 {
		N = aj
		goto i
	}
	C = 1
	O = aj
	goto h
S:
	aI = 1
	bF = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aa = 0
	f = bF
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch bG - 6 {
	case 0:
		goto aa
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		p = aa
		goto b
	case 31:
		goto ab
	case 64:
		goto ac
	case 79:
		goto ad
	case 80:
		goto ae
	case 81:
		goto af
	}
	p = 1
b:
	K = p
k:
	if K != 0 {
		C = aI
		O = o
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ae = 0
	g = bN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch bO - 6 {
	case 0:
		goto ag
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		q = ae
		goto c
	case 31:
		goto ah
	case 64:
		goto ai
	case 79:
		goto aj
	case 80:
		goto ak
	case 81:
		goto al
	}
	q = 1
c:
	r = q
l:
	if r != 0 {
		C = aI
		O = r
		goto h
	}
	N = r
	goto i
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	f = bM
	goto q
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aL != 0 {
		f = aL
		goto q
	}
	p = aa
	goto b
ad:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	K = int32(uint32(bL&32) >> 5)
	goto k
af:
	aK = 2
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f+aK))))
	K = int32(uint32(bK&4) >> (uint(aK) % 32))
	goto k
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	K = base.B2i32(bJ&16 == 0)
	goto k
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aJ == 0 {
		p = aa
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ab = bH
	ac = aJ - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	ad = Fn6983(m, bI)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		p = ad
		goto b
	}
	if ac != 0 {
		ab = ab + 4
		ac = ac - 1
		goto am
	}
	p = ad
	goto b
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(g+16)))
	g = bU
	goto r
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aO != 0 {
		g = aO
		goto r
	}
	q = ae
	goto c
aj:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	r = int32(uint32(bT&32) >> 5)
	goto l
al:
	aN = 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g+aN))))
	r = int32(uint32(bS&4) >> (uint(aN) % 32))
	goto l
ak:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	r = base.B2i32(bR&16 == 0)
	goto l
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aM == 0 {
		q = ae
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g+20)))
	af = bP
	ag = aM - 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	ah = Fn6983(m, bQ)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		q = ah
		goto c
	}
	if ag != 0 {
		af = af + 4
		ag = ag - 1
		goto an
	}
	q = ah
	goto c
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	h = b1
	goto p
V:
	aR = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aR != 0 {
		h = aR
		goto p
	}
	s = ak
	goto a
X:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	L = int32(uint32(b0&32) >> 5)
	goto j
Z:
	aQ = 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+aQ))))
	L = int32(uint32(bZ&4) >> (uint(aQ) % 32))
	goto j
Y:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	L = base.B2i32(bY&16 == 0)
	goto j
U:
	aP = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aP == 0 {
		s = ak
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h+20)))
	al = bW
	am = aP - 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	an = Fn6983(m, bX)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		s = an
		goto a
	}
	if am != 0 {
		al = al + 4
		am = am - 1
		goto ao
	}
	s = an
	goto a
B:
	if aU != 0 {
		av = j
		W = t
		aw = F
		goto n
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if b3 != 12 {
		av = j
		W = t
		aw = F
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if aV == 0 {
		as = t
		goto s
	}
	ao = 0
	i = aV
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch b4 - 6 {
	case 0:
		goto ap
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		u = ao
		goto d
	case 31:
		goto aq
	case 64:
		goto ar
	case 79:
		goto as
	case 80:
		goto at
	case 81:
		goto au
	}
	u = 1
d:
	P = u
m:
	if P == 0 {
		as = t
		goto s
	}
	aZ = 3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	as = aZ
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	v = as
	goto C
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(i+16)))
	i = ca
	goto t
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aY != 0 {
		i = aY
		goto t
	}
	u = ao
	goto d
as:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	P = int32(uint32(b9&32) >> 5)
	goto m
au:
	aX = 2
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+aX))))
	P = int32(uint32(b8&4) >> (uint(aX) % 32))
	goto m
at:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	P = base.B2i32(b7&16 == 0)
	goto m
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aW == 0 {
		u = ao
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	ap = b5
	aq = aW - 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	ar = Fn6983(m, b6)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		u = ar
		goto d
	}
	if aq != 0 {
		ap = ap + 4
		aq = aq - 1
		goto av
	}
	u = ar
	goto d
D:
	a1 = 0
	m.StepsLeft = b - 1
	Fn6720(m, y, j, c, a1, A)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		az = j
		aA = v
		aB = F
		aC = a1
		goto g
	}
	goto E
F:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ce | 2
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R == 0 {
		w = Q
		goto e
	}
	at = R
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(at)))
	S = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if cf&-2 == 2 {
		goto ax
	}
	if S != 0 {
		at = S
		goto aw
	}
	w = Q
e:
	T = c + 28
	U = w
	goto G
ax:
	if S != 0 {
		goto ay
	}
az:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if ch != 2 {
		w = Q
		goto e
	}
	a3 = 0
	a4 = R + 12
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ci != 30 {
		w = a3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 32
	w = a3
	goto e
ay:
	au = S
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if cg&-2 == 2 {
		w = Q
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if a2 != 0 {
		au = a2
		goto aA
	}
	goto az
H:
	m.StepsLeft = b - 1
	ck = Fn6984(m, k, l, U, G, T, y, z, A, H)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cl = m.G1
	if cl == a5 {
		az = T
		aA = v
		aB = U
		aC = a5
		goto g
	}
	V = ck
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a6 == 0 {
		ax = V
		ay = v
		goto o
	}
	a7 = z + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = a6
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(co+8))) = a8
	ax = V
	ay = v
	goto o
K:
	X = av
	goto L
M:
	m.StepsLeft = b - 1
	cr = Fn6984(m, k, l, 0, G, X, y, z, A, H)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		az = X
		aA = W
		aB = aw
		aC = 2
		goto g
	}
	a9 = cr
	goto N
O:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba&1 == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ay == cu {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ba | 4096
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return ax
}
func Fn7600(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cw, cx, cy, cz, cA, t, cB, cC, cD, cE, cF, cG, f, a8, a9 int32
	var ba, ar, A, cH, cI, cJ, cK, cL, cM, cN, g, cO, cP, bb, cQ, I int32
	var B, d, cR, bc, as, cS, cT, cU, cV, cW, J, cX, cY, cZ, c0, K int32
	var at, au, av, c1, c2, c3, c4, c5, c6, c7, c8, bd, be, c9, da, bf int32
	var db, dc, dd, de, df, dg, dh, L, di, dj, dk, bg, dl, c, dm, dn int32
	var p, bh, do, dp, bi, dq, aw, dr, ax, ds, ay, dt, u, du, bj, bk int32
	var az, dv, bl, C, N, dw, bm, aA, dx, bn, bo, O, P, aB, dy, dz int32
	var dA, bp, bq, br, dB, bs, dC, bt, bu, bv, bw, bx, by, dD, bz, e int32
	var v, bA, q, dE, aC, Q, r, dF, bB, D, dG, R, dH, S, dI, dJ int32
	var dK, dL, dM, T, dN, dO, dP, dQ, aD, bC, bD, bE, dR, dS, dT, dU int32
	var dV, dW, dX, aE, dY, dZ, aF, d0, U, V, aG, W, d1, bF, d2, d3 int32
	var X, d4, d5, bG, bH, d6, d7, bI, d8, bJ, bK, d9, bL, bM, ea, eb int32
	var ec, ed, ee, ef, Y, eg, eh, ei, bN, ej, aH, ek, Z, el, aa, em int32
	var en, eo, ep, eq, E, er, es, et, eu, ev, aI, ab, bO, aJ, bP, ew int32
	var ex, ey, ez, eA, eB, eC, aK, eD, bQ, aL, aM, aN, eE, bR, eF, eG int32
	var w, eH, bS, eI, eJ, bT, aO, eK, bU, eL, eM, bV, bW, bX, eN, eO int32
	var eP, eQ, eR, eS, F, eT, eU, eV, bY, eW, ac, eX, ad, eY, bZ, eZ int32
	var e0, e1, e2, e3, ae, e4, e5, e6, e7, af, aP, aQ, b0, e8, e9, fa int32
	var fb, fc, fd, fe, b1, ff, fg, aR, fh, b2, aS, fi, fj, b3, fk, fl int32
	var fm, fn, fo, fp, fq, ag, fr, fs, ft, b4, fu, aT, fv, h, aU, b5 int32
	var fw, b6, x, fx, aV, ah, fy, ai, fz, fA, fB, fC, fD, aj, fE, fF int32
	var fG, fH, aW, b7, b8, b9, fI, fJ, fK, fL, fM, fN, fO, aX, fP, fQ int32
	var aY, fR, ak, al, aZ, am, fS, ca, fT, fU, an, fV, fW, cb, cc, fX int32
	var fY, cd, fZ, ce, cf, f0, cg, ch, f1, f2, f3, f4, f5, f6, ao, f7 int32
	var f8, f9, ci, ga, a0, gb, gc, ap, gd, ge, gf, gg, gh, G, gi, gj int32
	var gk, gl, gm, a1, aq, cj, a2, ck, gn, gp, gq, gr, gs, gt, gu, a3 int32
	var gv, cl, a4, a5, a6, gw, cm, gx, gy, y, gz, cn, gA, gB, co, a7 int32
	var gC, cp, gD, gE, cq, cr, cs, gF, gG, gH, gI, gJ, gK, H, gL, gM int32
	var gN, ct, gO, cu, cv, gP, i, j, k, l, n, o, gQ, gR, gS, gT int32
	var gU, gV, z, gW, gX, gY int32
	s = 0
	cw = m.G1
	if cw == 2 {
		goto q
	}
	f = l0
	a8 = s
	a9 = s
	ba = s
	ar = s
	A = s
r:
	cH = m.G1
	if cH == 2 {
		goto s
	}
	g = s
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	I = a8
	B = a9
	d = ba
v:
	cR = m.G1
	bc = 0
	if base.B2i32(cR == bc)|base.B2i32(g == bc) != 0 {
		goto w
	}
	c = I
x:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto y
	}
	p = base.B2i32(c&-9 != 2)
z:
	if p != 0 {
		goto A
	}
	bh = 1
B:
	if bh != 0 {
		goto C
	}
	ax = A
D:
	ds = m.G1
	if ds != 0 {
		goto E
	}
	ay = base.B2i32(c == 0)
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	O = f
	P = ay
	aB = p
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	bp = O
	bq = P
	br = aB
L:
	dB = m.G1
	if dB != 0 {
		goto M
	}
	bs = c + 12
	dC = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = bs
	bu = dC
N:
	bv = bp
	bw = bt
	bx = br
	by = bu
O:
	dD = m.G1
	if dD != 0 {
		goto P
	}
	bz = c
Q:
	e = bv
	v = bz
	bA = bx
	q = by
R:
	dE = m.G1
	if dE == 0 {
		goto S
	}
	Q = c
	r = bA
T:
	dF = m.G1
	if dF == 0 {
		goto U
	}
	R = Q
V:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 3) != 0 {
		goto W
	}
	aH = R
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	Z = aH
Z:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
	ac = Z
ab:
	eX = m.G1
	if eX == 0 {
		goto ac
	}
	ad = v
ad:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	aT = e
af:
	fv = m.G1
	if fv == 0 {
		cv = aT
		goto ag
	}
	h = aT
	aU = ac
	b5 = ad
ah:
	fw = m.G1
	if fw == 0 {
		goto ai
	}
	aV = aU
	ah = b5
aj:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	a0 = aV
al:
	gb = m.G1
	if gb == 0 {
		goto am
	}
an:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
	cu = h
ap:
	cv = cu
ag:
	gP = m.G1
	if gP == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = cB
	a8 = cG
	a9 = cC
	ba = cD
	ar = cE
	A = cF
	goto r
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = o
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 24
	m.StepsLeft = b
	return 0
s:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	g = cN
	goto t
u:
	cP = m.G0
	bb = cP - 48
	m.G0 = bb
	cQ = *(*int32)(unsafe.Add(a, _consts[76]))
	I = cQ
	B = 2
	d = bb
	goto v
w:
	as = 0
	cS = m.G1
	if cS == 2 {
		goto ar
	}
	K = f
	at = I
	au = as
	av = as
as:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto at
	}
	bd = as
au:
	if base.B2i32(c1 == 0)|base.B2i32(bd == 0) != 0 {
		goto av
	}
	bf = K
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		i = f
		j = I
		k = B
		l = ar
		n = A
		o = 0
		goto a
	}
	c = bg
	goto x
ar:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	cY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cX
	at = cY
	au = cZ
	av = c0
	goto as
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = be
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bg = 0
	goto f
at:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bd = c8
	goto au
av:
	be = 0
	m.StepsLeft = b - 1
	c9 = Fn10787(m, K, at, au, av, 10, be)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto ay
	}
	bf = c9
	goto aw
ax:
	bg = bf
	goto f
y:
	p = ar
	goto z
A:
	bh = dm
	goto B
C:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 1) != 0 {
		goto az
	}
	aw = A
aA:
	dr = m.G1
	if dr == 0 {
		e = f
		v = B
		bA = p
		q = aw
		goto R
	}
	ax = aw
	goto D
az:
	m.StepsLeft = b - 1
	dp = Fn10614(m, f)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dq = m.G1
	if dq == bi {
		i = f
		j = c
		k = B
		l = p
		n = A
		o = bi
		goto a
	}
	aw = dp
	goto aA
E:
	ay = B
	goto F
G:
	if ay != 0 {
		az = p
		goto e
	}
	if c&3 != 0 {
		az = p
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	du = base.B2i32(u&31 != 7)
	if u&31 != 7 {
		az = du
		goto e
	}
	bj = base.B2i32(u&8192 == 0)
	if u&8192 == 0 {
		bp = f
		bq = u
		br = bj
		goto L
	}
	bk = int32(uint32(u) >> 15)
	bv = f
	bw = bk
	bx = bj
	by = bk & 127
	goto O
e:
	dv = *(*int32)(unsafe.Add(a, _consts[71]))
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	C = c + 4
b:
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if N == 0 {
		goto aB
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if dw&8220 != 0 {
		goto aC
	}
	bn = N
aD:
	bo = bn
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bo
	O = dv
	P = d + 32
	aB = az
	goto H
g:
	switch c {
	case 0:
		C = 20116836
		goto b
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if c&1 != 0 {
		goto aH
	}
	bl = 20118364
aI:
	C = bl
	goto b
aG:
	C = 20116832
	goto b
aF:
	C = 20116828
	goto b
aH:
	bl = 20116764
	goto aI
aB:
	bo = 0
	goto aE
aC:
	bm = N
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bm+20)))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if dx&8220 != 0 {
		bm = aA
		goto aJ
	}
	bn = aA
	goto aD
I:
	m.StepsLeft = b - 1
	Fn4979(m, O, 16997315, P)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = O
		j = c
		k = P
		l = aB
		n = ax
		o = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bt = bq
	bu = ax
	goto N
P:
	bz = bw
	goto Q
S:
	aC = 0
	Q = base.B2i32(e == aC) | base.B2i32(e&3 != aC)
	r = base.B2i32(q == aC)
	goto T
U:
	if r != 0 {
		h = e
		aU = Q
		b5 = v
		goto ah
	}
	if Q == 0 {
		goto aK
	}
	switch e {
	case 0:
		D = 20116836
		goto c
	default:
	case 2:
		goto aL
	case 6:
		goto aM
	}
	if e&1 != 0 {
		goto aN
	}
	bB = 20118364
aO:
	D = bB
c:
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	R = dG
	goto V
aK:
	D = e + 4
	goto c
aM:
	D = 20116832
	goto c
aL:
	D = 20116828
	goto c
aN:
	bB = 20116764
	goto aO
W:
	S = 0
	dI = m.G1
	if dI == 2 {
		goto aP
	}
	aD = R
	bC = S
	bD = S
	bE = S
aQ:
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	aE = S
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	U = aD
	V = bC
	aG = bD
	W = bE
aU:
	d1 = m.G1
	bF = 0
	if base.B2i32(d1 == bF)|base.B2i32(aE == bF) != 0 {
		goto aV
	}
	X = U
aW:
	d4 = m.G1
	d5 = m.G1
	if d5 != 0 {
		goto aX
	}
	bG = base.B2i32(X == 2)
aY:
	if bG != 0 {
		goto aZ
	}
	bH = 1
a0:
	if bH != 0 {
		goto a1
	}
	bK = V
a2:
	d9 = m.G1
	if d9 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ej = m.G1
	if ej == 1 {
		i = e
		j = R
		k = v
		l = r
		n = q
		o = 3
		goto a
	}
	aH = bN
	goto X
aP:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aD = dN
	bC = dP
	bD = dQ
	bE = dO
	goto aQ
i:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bM
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	bN = 0
	goto h
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aE = dX
	goto aS
aT:
	dZ = m.G0
	aF = dZ - 16
	m.G0 = aF
	m.StepsLeft = b - 1
	d0 = Fn7517(m, aD)
	a = m.M
	b = m.StepsLeft
	U = d0
	V = 2
	aG = aF
	W = aF + 15
	goto aU
aV:
	m.StepsLeft = b - 1
	d2 = Fn10497(m, U, W, 4875)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bL = U
		bM = 0
		goto i
	}
	X = d2
	goto aW
aX:
	bG = W
	goto aY
aZ:
	bH = d4
	goto a0
a1:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aE == 1) != 0 {
		goto a4
	}
	bJ = V
a5:
	bK = bJ
	goto a2
a4:
	m.StepsLeft = b - 1
	d7 = Fn9452(m, X)
	a = m.M
	b = m.StepsLeft
	bI = 1
	d8 = m.G1
	if d8 == bI {
		bL = X
		bM = bI
		goto i
	}
	bJ = d7
	goto a5
a3:
	m.G0 = aG + 16
	bN = bK
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	Z = d + 16
	goto Z
aa:
	aa = 0
	em = m.G1
	if em == 2 {
		goto a6
	}
	aI = 16835364
	ab = Z
	bO = aa
	aJ = aa
	bP = aa
a7:
	ew = m.G1
	if ew == 2 {
		goto a8
	}
	aK = aa
a9:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	aM = bO
	aN = bP
bb:
	eE = m.G1
	bR = 0
	if base.B2i32(eE == bR)|base.B2i32(aK == bR) != 0 {
		goto bc
	}
	w = aM
bd:
	eH = m.G1
	if eH == 0 {
		goto be
	}
	aO = aJ
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aK == 1) != 0 {
		goto bg
	}
bh:
	eM = m.G1
	if eM == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eW = m.G1
	if eW == 1 {
		i = e
		j = Z
		k = v
		l = r
		n = q
		o = 4
		goto a
	}
	ac = bY
	goto ab
a6:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 20
	eq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	es = *(*int32)(unsafe.Add(a, uint32(E)+8))
	et = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aI = er
	ab = ev
	bO = es
	aJ = et
	bP = eu
	goto a7
k:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bX
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aN
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	bY = 0
	goto j
a8:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aK = eC
	goto a9
ba:
	bQ = m.G0
	aL = bQ - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ab
	aM = bQ
	aN = aL
	goto bb
bc:
	m.StepsLeft = b - 1
	eF = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bV = aM
		bW = aJ
		bX = 0
		goto k
	}
	w = eF
	goto bd
be:
	bS = w + 16
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if eI&32 != 0 {
		goto bj
	}
	bT = bS
bk:
	aO = bT
	goto bf
bj:
	eJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = eJ
	goto bk
bg:
	m.StepsLeft = b - 1
	Fn9301(m, w, aO, aI, ab)
	a = m.M
	b = m.StepsLeft
	bU = 1
	eL = m.G1
	if eL == bU {
		bV = w
		bW = aO
		bX = bU
		goto k
	}
	goto bh
bi:
	m.G0 = aN + 16
	bY = w
	goto j
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	ad = d + 40
	goto ad
ae:
	bZ = 0
	eZ = m.G1
	if eZ == 2 {
		goto bl
	}
	af = 3729
	aP = e
	aQ = ad
	b0 = bZ
bm:
	e8 = m.G1
	if e8 == 2 {
		goto bn
	}
	b1 = bZ
bo:
	ff = m.G1
	if ff == 0 {
		goto bp
	}
	aR = b0
bq:
	fh = m.G1
	b2 = 0
	if base.B2i32(fh == b2)|base.B2i32(b1 == b2) != 0 {
		goto br
	}
	b3 = af
bs:
	fk = m.G1
	if fk == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		i = e
		j = ac
		k = ad
		l = r
		n = q
		o = 5
		goto a
	}
	aT = b4
	goto af
bl:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = e4
	aP = e5
	aQ = e6
	b0 = e7
	goto bm
bu:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = aS
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aR
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	b4 = 0
	goto l
bn:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	b1 = fe
	goto bo
bp:
	m.StepsLeft = b - 1
	fg = Fn5197(m)
	a = m.M
	b = m.StepsLeft
	aR = fg
	goto bq
br:
	aS = 0
	m.StepsLeft = b - 1
	fi = Fn10144(m, af, aP, aS, aQ, aS, aR)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bu
	}
	b3 = fi
	goto bs
bt:
	b4 = b3
	goto l
ai:
	if aU == 0 {
		goto bv
	}
	switch h {
	case 0:
		x = 20116836
		goto d
	default:
	case 2:
		goto bw
	case 6:
		goto bx
	}
	if h&1 != 0 {
		goto by
	}
	b6 = 20118364
bz:
	x = b6
d:
	fx = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = x
	ah = fx
	goto aj
bv:
	x = h + 4
	goto d
bx:
	x = 20116832
	goto d
bw:
	x = 20116828
	goto d
by:
	b6 = 20116764
	goto bz
ak:
	ai = 0
	fz = m.G1
	if fz == 2 {
		goto bA
	}
	aW = ah
	b7 = ai
	b8 = ai
	b9 = ai
bB:
	fI = m.G1
	if fI == 2 {
		goto bC
	}
	aX = ai
bD:
	fP = m.G1
	if fP == 0 {
		goto bE
	}
	ak = aW
	al = b7
	aZ = b8
	am = b9
bF:
	fS = m.G1
	ca = 0
	if base.B2i32(fS == ca)|base.B2i32(aX == ca) != 0 {
		goto bG
	}
	an = ak
bH:
	fV = m.G1
	fW = m.G1
	if fW != 0 {
		goto bI
	}
	cb = base.B2i32(an == 2)
bJ:
	if cb != 0 {
		goto bK
	}
	cc = 1
bL:
	if cc != 0 {
		goto bM
	}
	cf = al
bN:
	f0 = m.G1
	if f0 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ga = m.G1
	if ga == 1 {
		i = h
		j = aV
		k = ah
		l = r
		n = q
		o = 6
		goto a
	}
	a0 = ci
	goto al
bA:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aj)))
	fF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aW = fE
	b7 = fG
	b8 = fH
	b9 = fF
	goto bB
n:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = ch
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = cg
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 16
	ci = 0
	goto m
bC:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aX = fO
	goto bD
bE:
	fQ = m.G0
	aY = fQ - 16
	m.G0 = aY
	m.StepsLeft = b - 1
	fR = Fn7517(m, aW)
	a = m.M
	b = m.StepsLeft
	ak = fR
	al = 2
	aZ = aY
	am = aY + 15
	goto bF
bG:
	m.StepsLeft = b - 1
	fT = Fn10497(m, ak, am, 4875)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cg = ak
		ch = 0
		goto n
	}
	an = fT
	goto bH
bI:
	cb = am
	goto bJ
bK:
	cc = fV
	goto bL
bM:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aX == 1) != 0 {
		goto bP
	}
	ce = al
bQ:
	cf = ce
	goto bN
bP:
	m.StepsLeft = b - 1
	fY = Fn9452(m, an)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fZ = m.G1
	if fZ == cd {
		cg = an
		ch = cd
		goto n
	}
	ce = fY
	goto bQ
bO:
	m.G0 = aZ + 16
	ci = cf
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	goto an
ao:
	ap = 0
	gd = m.G1
	if gd == 2 {
		goto bR
	}
	a1 = 16942187
	aq = d
	cj = ap
	a2 = ap
	ck = ap
bS:
	gn = m.G1
	if gn == 2 {
		goto bT
	}
	a3 = ap
bU:
	gv = m.G1
	if gv == 0 {
		goto bV
	}
	a5 = cj
	a6 = ck
bW:
	gw = m.G1
	cm = 0
	if base.B2i32(gw == cm)|base.B2i32(a3 == cm) != 0 {
		goto bX
	}
	y = a5
bY:
	gz = m.G1
	if gz == 0 {
		goto bZ
	}
	a7 = a2
b0:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(a3 == 1) != 0 {
		goto b1
	}
b2:
	gE = m.G1
	if gE == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gO = m.G1
	if gO == 1 {
		i = h
		j = a0
		k = ah
		l = r
		n = q
		o = 7
		goto a
	}
	cu = ct
	goto ap
bR:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 20
	gh = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(G)))
	gj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a1 = gi
	aq = gm
	cj = gj
	a2 = gk
	ck = gl
	goto bS
p:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = cs
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a6
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 20
	ct = 0
	goto o
bT:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	a3 = gu
	goto bU
bV:
	cl = m.G0
	a4 = cl - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aq
	a5 = cl
	a6 = a4
	goto bW
bX:
	m.StepsLeft = b - 1
	gx = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		cq = a5
		cr = a2
		cs = 0
		goto p
	}
	y = gx
	goto bY
bZ:
	cn = y + 16
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gA&32 != 0 {
		goto b4
	}
	co = cn
b5:
	a7 = co
	goto b0
b4:
	gB = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = gB
	goto b5
b1:
	m.StepsLeft = b - 1
	Fn9301(m, y, a7, a1, aq)
	a = m.M
	b = m.StepsLeft
	cp = 1
	gD = m.G1
	if gD == cp {
		cq = y
		cr = a7
		cs = cp
		goto p
	}
	goto b2
b3:
	m.G0 = a6 + 16
	ct = y
	goto o
aq:
	m.G0 = d + 48
	m.StepsLeft = b
	return cv
}
func Fn7993(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, am, o, an int32
	var p, bd, be, bf, bg, bh, bi, bj, e, bk, bl, ao, bm, O, f, bn int32
	var bo, P, Q, ap, aq, ar, bp, as, bq, br, u, bs, at, bt, au, bu int32
	var bv, bw, bx, by, bz, bA, E, bB, bC, bD, bE, bF, bG, bH, bI, av int32
	var aw, bJ, bK, ax, bL, bM, bN, bO, bP, bQ, ay, bR, bS, bT, bU, bV int32
	var az, bW, v, bX, bY, aA, bZ, R, b0, b1, b2, S, b3, aB, T, b4 int32
	var b5, aC, F, aD, aE, aF, b6, b7, aG, aH, b8, aI, b9, G, U, q int32
	var ca, V, cb, cc, cd, ce, cf, w, cg, ch, ci, cj, ck, W, X, H int32
	var aJ, aK, cl, cm, cn, co, cp, cq, cr, aL, cs, ct, Y, aM, cu, cv int32
	var cw, Z, aa, cx, aN, cy, cz, aO, cA, cB, cC, cD, cE, cF, cG, x int32
	var cH, cI, cJ, aP, cK, d, cL, aQ, cM, cN, y, cO, cP, cQ, I, cR int32
	var ab, ac, cS, cT, ad, cU, z, cV, cW, aR, J, K, cX, cY, cZ, c0 int32
	var aS, c1, n, aT, ae, af, c2, c3, L, c4, ag, c5, c6, c7, c8, c9 int32
	var A, da, db, dc, dd, de, ah, ai, N, aU, aV, df, dg, dh, di, dj int32
	var dk, dl, aW, dm, dn, aj, aX, do, dp, dq, ak, al, dr, aY, ds, dt int32
	var aZ, du, dv, dw, dx, dy, dz, dA, B, dB, dC, dD, a0, dE, g, dF int32
	var a1, dG, dH, r, dI, dJ, dK, a2, dL, dM, C, dN, h, i, j, k int32
	var l, dO, dP, dQ, dR, dS, dT, D, dU, dV, dW int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	c = l0
	am = s
	o = s
	an = s
	p = s
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	e = s
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	O = am
	f = an
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	u = O
o:
	bs = m.G1
	if u != 0 {
		goto p
	}
	at = 1
q:
	if at != 0 {
		goto r
	}
	R = u
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	S = R
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	G = S
	U = o
	q = p
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	d = G
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	I = U
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	ac = I
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	ad = ac
d:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	J = c
	K = ad
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
c:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	n = J
	aT = d
	ae = K
	af = q
L:
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	L = aT
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
	g = L
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	a2 = ae
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
T:
	C = g
b:
	dN = m.G1
	if dN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a8
	am = bc
	o = a9
	an = ba
	p = bb
	goto i
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = l
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	e = bj
	goto k
l:
	bl = m.G0
	ao = bl - 16
	m.G0 = ao
	bm = *(*int32)(unsafe.Add(a, _consts[49]))
	O = bm
	f = ao
	goto m
n:
	if O == 0 {
		goto V
	}
W:
	br = *(*int32)(unsafe.Add(a, _consts[77]))
	u = br
	goto o
V:
	bo = m.G0
	P = 16
	Q = bo - P
	m.G0 = Q
	m.StepsLeft = b - 1
	ap = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq+P)))
	as = *(*int32)(unsafe.Add(a, uint32(bp+32)))
	m.G0 = Q + P
	bq = base.B2i32(base.B2i32(as == ar) == 0)
	if base.B2i32(as == ar) == 0 {
		n = c
		aT = bq
		ae = o
		af = p
		goto L
	}
	goto W
p:
	at = bs
	goto q
r:
	bt = m.G1
	au = 0
	if base.B2i32(bt == au)|base.B2i32(e == au) != 0 {
		goto X
	}
	v = u
Y:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
aa:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 1) != 0 {
		goto ab
	}
ac:
	R = v
	goto s
X:
	bu = m.G1
	if bu == 2 {
		goto ad
	}
	E = 67
ae:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto af
	}
	av = 0
ag:
	if base.B2i32(bB == 0)|base.B2i32(av == 0) != 0 {
		goto ah
	}
	ax = E
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = m.G1
	if bW == 1 {
		h = c
		i = u
		j = o
		k = p
		l = 0
		goto a
	}
	v = az
	goto Y
ad:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	E = bA
	goto ae
ak:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aw
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ay
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = E
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ay
	az = 0
	goto e
af:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	av = bI
	goto ag
ah:
	aw = 0
	m.StepsLeft = b - 1
	bJ = Fn3907(m, aw, E)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ak
	}
	ax = bJ
	goto ai
aj:
	az = ax
	goto e
Z:
	*(*int32)(unsafe.Add(a, _consts[77])) = v
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3924(m, v, 66, 2)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bZ = m.G1
	if bZ == aA {
		h = c
		i = v
		j = o
		k = p
		l = aA
		goto a
	}
	goto ac
t:
	m.StepsLeft = b - 1
	b1 = Fn9874(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		h = c
		i = R
		j = o
		k = p
		l = 2
		goto a
	}
	S = b1
	goto u
v:
	aB = base.I32_rem_u_s(S, int32(67))
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if b4&32 != 0 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T+20)))
	aC = b5
am:
	F = *(*int32)(unsafe.Add(a, uint32(aB<<2+aC)))
	aD = 0
	aE = base.B2i32(F&-3 == aD)
	if aE == aD {
		goto an
	}
	aI = aE
ao:
	b9 = *(*int32)(unsafe.Add(a, _consts[70]))
	G = b9
	U = aI
	q = aB
	goto w
al:
	aC = T + 12
	goto am
an:
	aF = F + 20
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if b6&1 != 0 {
		goto ap
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b7
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	b8 = base.B2i32(aH == c)
	if aH == c {
		C = F
		goto b
	}
	aI = b8
	goto ao
ap:
	aG = aF
	goto aq
x:
	V = 0
	cb = m.G1
	if cb == 2 {
		goto ar
	}
	W = G
	X = 8
	H = 19466208
	aJ = V
	aK = V
as:
	cl = m.G1
	if cl == 2 {
		goto at
	}
	aL = V
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	Z = aJ
	aa = aK
aw:
	cx = m.G1
	aN = 0
	if base.B2i32(cx == aN)|base.B2i32(aL == aN) != 0 {
		goto ax
	}
	aO = H
ay:
	cA = m.G1
	if cA == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		h = c
		i = G
		j = U
		k = q
		l = 3
		goto a
	}
	d = aP
	goto y
ar:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+16))
	W = cg
	X = ch
	H = ci
	aJ = ck
	aK = cj
	goto as
aA:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	aP = 0
	goto f
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aL = cr
	goto au
av:
	ct = m.G0
	Y = ct - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	aM = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aM
	cu = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+328)))
	Z = cw
	aa = Y
	goto aw
ax:
	m.StepsLeft = b - 1
	cy = Fn5553(m, Z, W, X, H)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aA
	}
	aO = cy
	goto ay
az:
	m.G0 = aa + 16
	aP = aO
	goto f
z:
	aQ = d + 20
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cM&1 == 0 {
		goto aB
	}
	y = aQ
aC:
	cO = 2
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(y+4))) = c
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	cQ = cP | 512
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cQ)
	I = base.B2i32(c == 0)
	goto A
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	y = cN
	goto aC
B:
	if I != 0 {
		ad = I
		goto d
	}
	ab = c & 3
	if ab != 0 {
		ad = ab
		goto d
	}
	ac = ab
	goto C
D:
	m.StepsLeft = b - 1
	Fn5546(m, d, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		h = c
		i = d
		j = ac
		k = q
		l = 4
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if cV&32 != 0 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aR = cW
aE:
	*(*int32)(unsafe.Add(a, uint32(aR+q<<2))) = d
	J = z
	K = base.B2i32(d == 0)
	goto G
aD:
	aR = z + 12
	goto aE
H:
	if K != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5546(m, J, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = J
		i = d
		j = K
		k = q
		l = 5
		goto a
	}
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	aS = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aS
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	C = c1
	goto b
M:
	c3 = *(*int32)(unsafe.Add(a, _consts[70]))
	L = c3
	goto N
O:
	ag = 0
	c5 = m.G1
	if c5 == 2 {
		goto aF
	}
	ah = L
	ai = 8
	N = 19466208
	aU = ag
	aV = ag
aG:
	df = m.G1
	if df == 2 {
		goto aH
	}
	aW = ag
aI:
	dm = m.G1
	if dm == 0 {
		goto aJ
	}
	ak = aU
	al = aV
aK:
	dr = m.G1
	aY = 0
	if base.B2i32(dr == aY)|base.B2i32(aW == aY) != 0 {
		goto aL
	}
	aZ = N
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		h = n
		i = L
		j = ae
		k = af
		l = 6
		goto a
	}
	g = a0
	goto P
aF:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	db = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	de = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ah = da
	ai = db
	N = dc
	aU = de
	aV = dd
	goto aG
aO:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	a0 = 0
	goto g
aH:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aW = dl
	goto aI
aJ:
	dn = m.G0
	aj = dn - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	aX = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aX
	do = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+328)))
	ak = dq
	al = aj
	goto aK
aL:
	m.StepsLeft = b - 1
	ds = Fn5553(m, ak, ah, ai, N)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aO
	}
	aZ = ds
	goto aM
aN:
	m.G0 = al + 16
	a0 = aZ
	goto g
Q:
	a1 = g + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if dG&1 == 0 {
		goto aP
	}
	r = a1
aQ:
	dI = 2
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(r+4))) = n
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	dK = dJ | 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dK)
	if n == 0 {
		C = g
		goto b
	}
	if n&3 != 0 {
		C = g
		goto b
	}
	a2 = r
	goto R
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	r = dH
	goto aQ
S:
	m.StepsLeft = b - 1
	Fn5546(m, g, n)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		h = n
		i = g
		j = a2
		k = af
		l = 7
		goto a
	}
	goto T
U:
	m.G0 = f + 16
	m.StepsLeft = b
	return C
}
func Fn8042(m *base.Module, l0 int32, l1 int32) int32 {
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
	aG = base.B2i32(D == 19466336)
	if D == 19466336 {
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
	Fn5019(m, N, 19466336)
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
		E = 20116836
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
	aM = 20118364
aD:
	E = aM
	goto b
aB:
	E = 20116832
	goto b
aA:
	E = 20116828
	goto b
aC:
	aM = 20116764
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
	Q = 19466336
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
	aT = Fn11031(m)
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
	bZ = Fn5553(m, al, ai, aj, Q)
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
	Fn5546(m, c, H)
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
	Fn5546(m, c, I)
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
	Fn5546(m, c, J)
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
	Fn5546(m, c, q)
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
	Fn5546(m, c, v)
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
	cz = Fn8298(m, c)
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
	cD = Fn7989(m, 3772, c, K, U)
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
	Fn8255(m, aC)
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
	Fn5020(m, L, 16893268)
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
func Fn8254(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = 19467584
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
	aX = Fn11031(m)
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
	cF = Fn5553(m, ai, af, ag, U)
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
	Fn5546(m, d, K)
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
	c0 = Fn5715(m, 12)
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
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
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
	du = Fn9325(m, L, au, av)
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
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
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
	br = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[53])))
	bs = br
	bt = br << 2
	goto a0
aU:
	m.StepsLeft = b - 1
	ea = Fn5715(m, D)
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
	ed = Fn5715(m, 24)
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
	ew = Fn9325(m, j, i, e)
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
	Fn5740(m, eA, int32(int64(bE)+int64(int32(12)<<(uint(aK)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, j, 24)
	a = m.M
	b = m.StepsLeft
	bl = aI
	aD = j
	aE = aJ
	goto az
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(aK<<3)+uint32(_consts[53])))
	bE = eB << 2
	goto a6
aM:
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	if bH != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(g+84))) = j
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5740(m, eJ, int32(int64(bI)+int64(int32(12)<<(uint(aM)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, c, 24)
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
	eK = *(*int32)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[53])))
	bI = eK << 2
	goto bc
S:
	m.StepsLeft = b - 1
	eM = Fn7541(m, d)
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
	eQ = *(*int32)(unsafe.Add(a, _consts[78]))
	aQ = eQ
	goto s
t:
	m.StepsLeft = b - 1
	Fn4979(m, aQ, 16899151, 0)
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
func Fn8404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ca, cb, cc, cd, ce, g, cf, cg, ch, ci, cj, ck, cl, d, E int32
	var w, aQ, aR, aS, ad, cm, cn, co, cp, cq, cr, cs, h, ct, cu, ae int32
	var aT, cv, cw, af, aU, cx, ag, cy, Q, c, ah, F, cz, aV, R, G int32
	var H, cA, S, cB, aW, aX, cC, cD, cE, cF, cG, ai, cH, cI, cJ, T int32
	var aj, aY, cK, cL, cM, cN, cO, cP, cQ, aZ, cR, cS, a0, y, cT, a1 int32
	var a2, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, ak, c4, c5, c6, c7 int32
	var c8, a3, a4, al, c9, am, da, db, dc, dd, de, a5, df, dg, a6, a7 int32
	var dh, di, dj, dk, dl, dm, dn, an, do, dp, ao, U, i, dq, a8, dr int32
	var ds, ap, dt, aq, du, ar, dv, a9, dw, dx, ba, bb, dy, dz, dA, dB int32
	var dC, dD, bc, dE, dF, dG, bd, dH, dI, as, dJ, be, e, dK, at, bf int32
	var bg, bh, dL, bi, bj, au, f, l, dM, dN, dO, V, dP, dQ, bk, bl int32
	var av, dR, dS, dT, aw, dU, I, dV, bm, dW, ax, dX, dY, dZ, d0, d1 int32
	var bn, d2, d3, bo, bp, d4, d5, d6, d7, d8, d9, ea, ay, eb, ec, az int32
	var W, j, ed, bq, ee, ef, aA, eg, aB, eh, aC, ei, br, ej, ek, bs int32
	var bt, el, em, en, eo, ep, eq, bu, er, es, et, eu, ev, bv, aD, ew int32
	var ex, ey, aE, ez, X, eA, eB, eC, Y, eD, z, eE, bw, bx, by, bz int32
	var bA, eF, eG, aF, eH, eI, eJ, n, o, p, q, r, s, eK, eL, eM int32
	var eN, eO, eP, k, eQ, eR, eS int32
	var bB, eT, eU, A, B, eV, aG, Z, bC, J, bD, aH, bE, bF, bG, bH int64
	var aI, aa, bI, K, bJ, aJ, bK, bL, bM, bN, aK, bO, eW, bP, bQ, eX int64
	var bR, aL, L, ab, aM, eY, bS, eZ, bT, e0, bU, bV, bW, bX, bY, N int64
	var bZ, aN, aO, aP, O, t, C, e1, b0, e2, b1, e3, b2, b3, b4, b5 int64
	var b6, x, b7, P, ac, b8, b9, u, v int64
	D = 0
	bB = 0
	ca = m.G1
	if ca == 2 {
		goto m
	}
	d = l0
	E = l1
	w = l2
	aQ = D
	aR = D
	A = bB
	aS = D
	B = bB
	ad = D
n:
	cm = m.G1
	if cm == 2 {
		goto o
	}
	h = D
p:
	ct = m.G1
	if ct == 0 {
		goto q
	}
	Q = E
	c = aQ
	ah = aR
	F = aS
r:
	cz = m.G1
	if cz == 0 {
		goto s
	}
	R = Q
	G = ah
	H = ad
t:
	cA = m.G1
	if cA == 0 {
		goto u
	}
	S = R
v:
	cB = m.G1
	aW = 0
	if base.B2i32(cB == aW)|base.B2i32(h == aW) != 0 {
		goto w
	}
x:
	c8 = m.G1
	if c8 == 0 {
		goto y
	}
	al = S
	ab = A
	aM = B
z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	N = aM
B:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	as = al
	aO = ab
	aP = N
c:
	dJ = m.G1
	if dJ == 0 {
		goto D
	}
	be = as
E:
	e = be
	O = aO
	t = aP
d:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	au = w
	f = G
	l = H
G:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	V = au
I:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto J
	}
	bk = base.B2i32(V != 10)
K:
	if bk != 0 {
		goto L
	}
	bl = 1
M:
	if bl == 0 {
		z = V
		ac = O
		goto b
	}
	av = V
	C = O
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	aw = av
P:
	dU = m.G1
	if dU == 0 {
		goto Q
	}
	I = aw
R:
	dV = m.G1
	if I != 0 {
		goto S
	}
	bm = 1
T:
	if bm == 0 {
		X = I
		P = C
		goto e
	}
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	x = C
V:
	ev = m.G1
	if ev == 0 {
		goto W
	}
	aD = I
X:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
	aE = aD
Z:
	ez = m.G1
	if ez == 0 {
		z = aE
		ac = x
		goto b
	}
	X = aE
	P = x
e:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	Y = X
ab:
	eD = m.G1
	if base.B2i32(eD == 0)&base.B2i32(Y == 10) != 0 {
		av = Y
		C = P
		goto N
	}
	z = Y
	ac = P
b:
	eE = m.G1
	if eE == 0 {
		goto ac
	}
	bx = e
	by = z
	bz = f
	b8 = ac
	b9 = t
	bA = l
ad:
	eF = m.G1
	if eF == 0 {
		goto ae
	}
	aF = d
af:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	eJ = m.G1
	if eJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 44
	ce = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eT = *(*int64)(unsafe.Add(a, uint32(g)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eU = *(*int64)(unsafe.Add(a, uint32(g)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cf
	E = cl
	w = cg
	aQ = ch
	aR = ci
	A = eT
	aS = cj
	B = eU
	ad = ck
	goto n
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = s
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = r
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 44
	m.StepsLeft = b
	return 0
o:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	h = cs
	goto p
q:
	cu = m.G0
	ae = cu + -64
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = E
	aT = E + 20
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if cv&1 == 0 {
		goto aj
	}
	af = aT
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aU != 0 {
		goto al
	}
	ag = 0
am:
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	Q = base.B2i32(ag != cy)
	c = ae
	ah = ag
	F = af
	goto r
aj:
	cw = *(*int32)(unsafe.Add(a, uint32(aT)))
	af = cw
	goto ak
al:
	cx = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	ag = cx
	goto am
s:
	if Q != 0 {
		bx = Q
		by = w
		bz = ah
		b8 = A
		b9 = B
		bA = ad
		goto ad
	}
	aV = 0
	R = aV
	G = aV
	H = w - 1
	goto t
u:
	switch H {
	case 0:
		as = R
		aO = A
		aP = B
		goto c
	case 1:
		e = R
		O = A
		t = B
		goto d
	default:
	}
	S = c + 48
	goto v
w:
	aX = 0
	cC = m.G1
	if cC == 2 {
		goto an
	}
	T = S
	aj = w
	aY = aX
ao:
	cK = m.G1
	if cK == 2 {
		goto ap
	}
	aZ = aX
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
	y = aY
as:
	cT = m.G1
	a1 = 0
	if base.B2i32(cT == a1)|base.B2i32(aZ == a1) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
f:
	c7 = m.G1
	if c7 == 1 {
		n = d
		o = S
		p = w
		q = G
		u = A
		v = B
		r = H
		s = 0
		goto a
	}
	goto x
an:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	T = cH
	aj = cI
	aY = cJ
	goto ao
aw:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = T
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = y
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	goto f
ap:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aZ = cQ
	goto aq
ar:
	cS = m.G0
	a0 = cS - 16
	m.G0 = a0
	y = a0
	goto as
at:
	a2 = 1
	m.StepsLeft = b - 1
	Fn10273(m, y, aj, a2)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == a2 {
		goto aw
	}
	goto au
av:
	cW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eV = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(T))) = eV
	cX = base.I32_div_s(cW, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_s(cX)
	m.G0 = y + 16
	goto f
y:
	a3 = c + 16
	aG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	Z = 0
	bC = 1000000000
	J = 32
	bD = int64(uint64(aG) >> (uint(J) % 64))
	aH = 4294967295
	bE = aG & aH
	bF = bC * bE
	bG = int64(uint64(bF)>>(uint(J)%64)) + bC*bD
	bH = bE*Z + bG&aH
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = aG*Z + Z + Z*bD + int64(uint64(bG)>>(uint(J)%64)) + int64(uint64(bH)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(a3))) = bF&aH | bH<<(uint(J)%64)
	aI = *(*int64)(unsafe.Add(a, uint32(c)+56))
	aa = 0
	bI = 1000
	K = 32
	bJ = int64(uint64(aI) >> (uint(K) % 64))
	aJ = 4294967295
	bK = aI & aJ
	bL = bI * bK
	bM = int64(uint64(bL)>>(uint(K)%64)) + bI*bJ
	bN = bK*aa + bM&aJ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI*aa + aa + aa*bJ + int64(uint64(bM)>>(uint(K)%64)) + int64(uint64(bN)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bL&aJ | bN<<(uint(K)%64)
	aK = -1
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eW = *(*int64)(unsafe.Add(a, uint32(c)))
	bP = bO + eW
	if uint64(bP) < uint64(bO) {
		goto ax
	}
	bQ = bP
ay:
	eX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if eX != 0 {
		goto az
	}
	bR = bQ
aA:
	aL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aL != 0 {
		goto aB
	}
	L = bR
aC:
	a4 = base.B2i32(L == 0)
	if L == 0 {
		as = a4
		aO = L
		aP = aL
		goto c
	}
	al = a4
	ab = L
	aM = aL
	goto z
ax:
	bQ = aK
	goto ay
az:
	bR = aK
	goto aA
aB:
	L = aK
	goto aC
A:
	am = 0
	da = m.G1
	if da == 2 {
		goto aD
	}
	a6 = am
	a7 = am
aE:
	dh = m.G1
	if dh == 2 {
		goto aF
	}
	an = am
aG:
	do = m.G1
	if do == 0 {
		goto aH
	}
	U = a6
	i = a7
aI:
	dq = m.G1
	a8 = 0
	if base.B2i32(dq == a8)|base.B2i32(an == a8) != 0 {
		goto aJ
	}
	ap = U
aK:
	dt = m.G1
	if dt != 0 {
		goto aL
	}
	aq = base.B2i32(ap == 0)
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	ar = aq
aO:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(an == 1) != 0 {
		goto aP
	}
g:
	dx = m.G1
	if dx == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bd = 1
	dH = m.G1
	if dH == bd {
		n = d
		o = al
		p = w
		q = G
		u = ab
		v = aM
		r = H
		s = bd
		goto a
	}
	N = bY
	goto B
aD:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	dg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = dg
	a7 = df
	goto aE
i:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bb
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = i
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	bY = 0
	goto h
aF:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	an = dn
	goto aG
aH:
	dp = m.G0
	ao = dp - 32
	m.G0 = ao
	U = ao + 16
	i = ao
	goto aI
aJ:
	m.StepsLeft = b - 1
	dr = Fn12369(m, 20056512, U)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		ba = U
		bb = 0
		goto i
	}
	ap = dr
	goto aK
aL:
	aq = ap
	goto aM
aN:
	if aq != 0 {
		goto g
	}
	ar = i + 16
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10254(m, ar)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dw = m.G1
	if dw == a9 {
		ba = ar
		bb = a9
		goto i
	}
	goto g
aQ:
	eY = *(*int64)(unsafe.Add(a, uint32(i)+16))
	bS = 0
	m.StepsLeft = b - 1
	Fn12652(m, i, eY, bS, 1000000000, bS)
	a = m.M
	b = m.StepsLeft
	eZ = int64(*(*int32)(unsafe.Add(a, uint32(i)+24)))
	bT = *(*int64)(unsafe.Add(a, uint32(i)))
	e0 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + 32
	bU = eZ + bT
	bV = -1
	if uint64(bU) < uint64(bT) {
		goto aR
	}
	bW = bU
aS:
	if e0 != 0 {
		goto aT
	}
	bX = bW
aU:
	bY = bX
	goto h
aR:
	bW = bV
	goto aS
aT:
	bX = bV
	goto aU
C:
	bZ = ab + N
	if uint64(bZ) < uint64(N) {
		goto aV
	}
	aN = bZ
aW:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aN
	e = c + 32
	O = aN
	t = N
	goto d
aV:
	aN = -1
	goto aW
D:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	be = c + 32
	goto E
F:
	at = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bf = 0
	bg = base.B2i32(at == bf)
	if bg == bf {
		goto aX
	}
	bi = at
	bj = G
aY:
	au = bi
	f = bj
	l = bg
	goto G
aX:
	bh = at + 12
	dL = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = bh
	bj = dL
	goto aY
H:
	m.StepsLeft = b - 1
	dN = Fn8264(m, f, F)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		n = d
		o = e
		p = au
		q = f
		u = O
		v = t
		r = l
		s = 2
		goto a
	}
	V = dN
	goto I
J:
	bk = l
	goto K
L:
	bl = dP
	goto M
O:
	m.StepsLeft = b - 1
	dS = Fn8265(m, d, f, e)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		n = d
		o = e
		p = av
		q = f
		u = C
		v = t
		r = l
		s = 3
		goto a
	}
	aw = dS
	goto P
Q:
	if aw != 0 {
		I = base.B2i32(e == 0)
		goto R
	}
	z = 10
	ac = C
	goto b
S:
	bm = dV
	goto T
U:
	ax = 0
	dX = m.G1
	if dX == 2 {
		goto aZ
	}
	bo = ax
	bp = ax
a0:
	d4 = m.G1
	if d4 == 2 {
		goto a1
	}
	ay = ax
a2:
	eb = m.G1
	if eb == 0 {
		goto a3
	}
	W = bo
	j = bp
a4:
	ed = m.G1
	bq = 0
	if base.B2i32(ed == bq)|base.B2i32(ay == bq) != 0 {
		goto a5
	}
	aA = W
a6:
	eg = m.G1
	if eg != 0 {
		goto a7
	}
	aB = base.B2i32(aA == 0)
a8:
	eh = m.G1
	if eh == 0 {
		goto a9
	}
	aC = aB
ba:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ay == 1) != 0 {
		goto bb
	}
j:
	ek = m.G1
	if ek == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eu = m.G1
	if eu == 1 {
		n = d
		o = e
		p = I
		q = f
		u = C
		v = t
		r = l
		s = 4
		goto a
	}
	x = b6
	goto V
aZ:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = d3
	bp = d2
	goto a0
l:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bt
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = j
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	b6 = 0
	goto k
a1:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ay = ea
	goto a2
a3:
	ec = m.G0
	az = ec - 32
	m.G0 = az
	W = az + 16
	j = az
	goto a4
a5:
	m.StepsLeft = b - 1
	ee = Fn12369(m, 20056512, W)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bs = W
		bt = 0
		goto l
	}
	aA = ee
	goto a6
a7:
	aB = aA
	goto a8
a9:
	if aB != 0 {
		goto j
	}
	aC = j + 16
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn10254(m, aC)
	a = m.M
	b = m.StepsLeft
	br = 1
	ej = m.G1
	if ej == br {
		bs = aC
		bt = br
		goto l
	}
	goto j
bc:
	e1 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	b0 = 0
	m.StepsLeft = b - 1
	Fn12652(m, j, e1, b0, 1000000000, b0)
	a = m.M
	b = m.StepsLeft
	e2 = int64(*(*int32)(unsafe.Add(a, uint32(j)+24)))
	b1 = *(*int64)(unsafe.Add(a, uint32(j)))
	e3 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + 32
	b2 = e2 + b1
	b3 = -1
	if uint64(b2) < uint64(b1) {
		goto bd
	}
	b4 = b2
be:
	if e3 != 0 {
		goto bf
	}
	b5 = b4
bg:
	b6 = b5
	goto k
bd:
	b4 = b3
	goto be
bf:
	b5 = b3
	goto bg
W:
	b7 = *(*int64)(unsafe.Add(a, uint32(e)))
	bv = base.B2i32(uint64(x) < uint64(b7))
	if uint64(x) < uint64(b7) {
		X = bv
		P = x
		goto e
	}
	aD = bv
	goto X
Y:
	m.StepsLeft = b - 1
	ex = Fn8264(m, f, F)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		n = d
		o = e
		p = aD
		q = f
		u = x
		v = t
		r = l
		s = 5
		goto a
	}
	aE = ex
	goto Z
aa:
	m.StepsLeft = b - 1
	eB = Fn8264(m, f, F)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		n = d
		o = e
		p = X
		q = f
		u = P
		v = t
		r = l
		s = 6
		goto a
	}
	Y = eB
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 44
	m.G0 = c - -64
	if z == 10 {
		goto bh
	}
	bw = z
bi:
	m.StepsLeft = b
	return bw
bh:
	bw = 2
	goto bi
ae:
	eG = *(*int32)(unsafe.Add(a, _consts[79]))
	aF = eG
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4979(m, aF, 16787650, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		n = aF
		o = bx
		p = by
		q = bz
		u = b8
		v = b9
		r = bA
		s = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, e, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, C, u, k, D, E, c, al, am, an, ao, ap, aq, ba int32
	var bb, bc, bd, be, bf, bg, p, bh, bi, v, bj, F, T, ar, as, U int32
	var V, g, h, G, q, bk, W, H, bl, at, r, X, au, bm, l, bn int32
	var av, bo, bp, I, bq, br, aw, ax, J, ay, az, aA, bs, aB, i, Y int32
	var K, bt, L, n, bu, bv, aC, bw, Z, bx, by, aa, bz, N, aD, ab int32
	var ac, bA, bB, bC, aE, bD, aF, bE, aG, O, bF, P, bG, ad, bH, bI int32
	var bJ, bK, bL, s, bM, bN, bO, bP, bQ, bR, o, Q, ae, R, aH, aI int32
	var bS, bT, bU, bV, bW, bX, bY, aJ, bZ, b0, aK, S, d, b1, aL, aM int32
	var b2, aN, af, ag, ah, b3, aO, b4, b5, ai, b6, b7, b8, aj, b9, ca int32
	var cb, cc, cd, ce, cf, t, cg, ch, ci, aP, cj, aQ, ck, ak, cl, aR int32
	var cm, cn, co, cp, aS, w, cq, x, y, z, A, B, cr, cs, ct, cu int32
	var cv, cw, f, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH int64
	_ = cm
	j = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	C = l0
	u = l1
	k = l2
	D = l3
	E = l4
	c = l5
	al = j
	am = j
	an = j
	ao = j
	ap = j
	aq = j
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	p = j
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	U = al
	V = am
	g = an
	h = ao
	G = ap
	q = aq
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	W = U
	H = V
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	at = W
p:
	r = at
	X = H
	au = G
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = m.G1
	if bm != 0 {
		goto r
	}
	l = r + h
s:
	bn = m.G1
	av = 0
	if base.B2i32(bn == av)|base.B2i32(p == av) != 0 {
		goto t
	}
	I = X
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	az = r
	aA = I
w:
	bs = m.G1
	if bs != 0 {
		goto x
	}
	aB = q
y:
	i = aB
	Y = aA
	K = l
d:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	L = u
	n = Y
A:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
	Z = L
C:
	bx = m.G1
	if bx == 0 {
		goto D
	}
	aa = Z
E:
	bz = m.G1
	if bz|aa == 0 {
		goto F
	}
	ab = aa
	ac = K
G:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
	aE = ab
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	aG = aE
	O = ac
K:
	bF = m.G1
	if bF == 0 {
		goto L
	}
	P = aG
M:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(p == 3) != 0 {
		goto N
	}
	aQ = P
O:
	ck = m.G1
	if ck != 0 {
		goto P
	}
	ak = g + 7
Q:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(p == 4) != 0 {
		goto R
	}
c:
	co = m.G1
	if co == 0 {
		goto S
	}
	aS = n
T:
	w = aS
b:
	cq = m.G1
	if cq == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 48
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = aY
	u = a9
	k = aZ
	D = a0
	E = a1
	c = a2
	al = a3
	am = a4
	an = a5
	ao = a6
	ap = a7
	aq = a8
	goto h
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = B
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = q
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 48
	m.StepsLeft = b
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	p = bg
	goto j
k:
	bi = m.G0
	v = bi - 16
	m.G0 = v
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bj
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	T = v - (F+15)&-16
	m.G0 = T
	if F != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	ar = Fn8788(m, v+12, u, c)
	a = m.M
	b = m.StepsLeft
	as = -1
	U = ar
	V = as
	g = v
	h = T
	G = base.B2i32(ar == as)
	q = F
	goto l
V:
	base.MemoryFill(m, T, int32(0), F)
	goto W
m:
	if G != 0 {
		w = V
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(U)
	W = 1
	H = base.B2i32(q < 2)
	goto n
o:
	if H != 0 {
		i = W
		Y = H
		K = G
		goto d
	}
	at = 1
	goto p
r:
	l = au
	goto s
t:
	m.StepsLeft = b - 1
	bo = Fn4548(m, h, l, k)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = u
		y = r
		z = X
		A = l
		B = 0
		goto a
	}
	I = bo
	goto u
v:
	br = base.B2i32(-2 < I)
	if -2 < I {
		i = r
		Y = br
		K = l
		goto d
	}
	aw = -1
	m.StepsLeft = b - 1
	ax = Fn8788(m, g+12, u, c)
	a = m.M
	b = m.StepsLeft
	if ax == aw {
		w = aw
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ax)
	J = r + 1
	ay = base.B2i32(q != J)
	if q != J {
		r = J
		X = ay
		au = l
		goto q
	}
	az = J
	aA = ay
	goto w
x:
	aB = az
	goto y
z:
	L = i + h
	n = -1
	goto A
B:
	m.StepsLeft = b - 1
	bv = Fn4548(m, h, L, k)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bw = m.G1
	if bw == aC {
		x = L
		y = i
		z = n
		A = K
		B = aC
		goto a
	}
	Z = bv
	goto C
D:
	if Z != -1 {
		aa = base.B2i32(1 < uint32(i))
		goto E
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(by)
	cA = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(c))) = cC
	w = n
	goto b
F:
	N = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aD = base.B2i32(0 <= N)
	if 0 <= N {
		aG = aD
		O = N
		goto K
	}
	ab = aD
	ac = N
	goto G
H:
	m.StepsLeft = b - 1
	bB = Fn9457(m, D, h, i)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		x = ab
		y = i
		z = n
		A = ac
		B = 2
		goto a
	}
	aE = bB
	goto I
J:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if aF == 0 {
		goto X
	}
	if k == aF {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bE
	cD = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c))) = cH
	w = -1
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	P = g + 7
	goto M
N:
	ad = 0
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	o = P
	Q = 5
	ae = 16916718
	R = g
	aH = ad
	aI = ad
Z:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	aJ = ad
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	S = aH
	d = aI
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
	ag = Q
	ah = S
af:
	b3 = m.G1
	aO = 0
	if base.B2i32(b3 == aO)|base.B2i32(aJ == aO) != 0 {
		goto ag
	}
	ai = ah
ah:
	b6 = m.G1
	if b6 == 0 {
		goto ai
	}
aj:
	aj = ai
e:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		x = P
		y = i
		z = n
		A = O
		B = 3
		goto a
	}
	aQ = aP
	goto O
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	o = bM
	Q = bN
	ae = bO
	R = bP
	aH = bR
	aI = bQ
	goto Z
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ah
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aP = 0
	goto f
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aJ = bY
	goto ab
ac:
	b0 = m.G0
	aK = b0 - 32
	m.G0 = aK
	S = base.B2i32(o == 0)
	d = aK
	goto ad
ae:
	if S == 0 {
		goto am
	}
	aM = S
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	b2 = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4382
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN
	if o != 0 {
		goto ao
	}
	af = aN
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	ag = d + 4
	ah = aM
	goto af
am:
	aL = -1
	if Q <= 0 {
		aj = aL
		goto e
	}
	aM = aL
	goto an
ao:
	af = Q - 1
	goto ap
ag:
	m.StepsLeft = b - 1
	b4 = Fn9299(m, ag, ae, R)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto al
	}
	ai = b4
	goto ah
ai:
	if o == 0 {
		aj = ai
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(b8)
	goto aj
ak:
	m.G0 = d + 32
	aP = aj
	goto f
P:
	ak = aQ
	goto Q
R:
	aR = 4
	m.StepsLeft = b - 1
	cm = Fn9457(m, D, ak, aR)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		x = ak
		y = i
		z = n
		A = O
		B = aR
		goto a
	}
	goto c
S:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	aS = 0
	goto T
U:
	m.G0 = g + 16
	m.StepsLeft = b
	return w
}
func Fn8827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, H, I, J, K, f, g, t, aA, L, N, O, l, aB, u, aC int32
	var P, Q, R, S, T, d, U, h, v, aD, V, W, X, n, aE, Y int32
	var w, x, aF, Z, aa, ab, ac, o, aG, ad, j, y, aH, ae, k, z int32
	var aI, af, ag, ah, p, aJ, ai, A, B, aK, aj, ak, al, am, an, ao int32
	var q, aL, ap, C, D, aM, aq, ar, as, E, e, F, r, aN, at, au int32
	var av, s, aO, G, aP, aw, ax, ay, az, aQ, c int32
	i = base.I32_div_u_s(l1+l2-1, l1)
	if l4 != 0 {
		goto g
	}
	switch l1 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		f = 12
		goto b
	default:
	}
	f = 13
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if 536870910 < uint32(g) {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(g) < uint32(t) {
		goto k
	}
	L = 1
	if uint32(t) <= uint32(L) {
		goto l
	}
	N = t
m:
	O = N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = O << 1
	if uint32(l) <= uint32(g) {
		O = l
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	u = Fn12633(m, aB, l)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = l
	aC = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	P = u
	Q = aC
p:
	*(*uint8)(unsafe.Add(a, uint32(Q+P))) = uint8(f)
	R = l3 + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) <= uint32(g) {
		goto q
	}
	d = S
r:
	switch f - 7 {
	case 0, 4, 5:
		o = d
		goto c
	default:
		e = d
	case 6:
		goto s
	case 8:
		goto t
	}
d:
	if 536870911 < uint32(e) {
		goto u
	}
	if uint32(536870911-e) < uint32(l2) {
		c = -226
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	r = l2 + e
	if uint32(r) <= uint32(F) {
		goto v
	}
	at = 1
	if uint32(F) <= uint32(at) {
		goto w
	}
	au = F
x:
	av = au
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = av << 1
	if uint32(s) < uint32(r) {
		av = s
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	G = Fn12633(m, aO, s)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = s
	aP = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aw = G
	ax = aP
A:
	if l2 != 0 {
		goto B
	}
C:
	ay = 0
	az = l3 + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(r) <= uint32(aQ) {
		c = ay
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = r
	c = ay
a:
	m.StepsLeft = b
	return c
g:
	if i == 1 {
		goto D
	}
	H = 15
E:
	f = H
	goto b
D:
	H = 14
	goto E
i:
	if 3 <= uint32(i-1) {
		goto F
	}
	K = i + 7
G:
	f = K
	goto b
h:
	I = 1
	if 5 <= uint32(i-I) {
		goto H
	}
	J = i + I
I:
	f = J
	goto b
H:
	J = 7
	goto I
F:
	K = 11
	goto G
j:
	m.StepsLeft = b
	return -226
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = aA
	Q = g
	goto p
l:
	N = L
	goto m
o:
	m.StepsLeft = b
	return -5
q:
	T = g + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	d = T
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = E
	e = E
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(aq+ar))) = aG
	as = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if uint32(j) <= uint32(as) {
		e = as
		goto d
	}
	E = j
	goto e
J:
	am = 1
	if uint32(y) <= uint32(am) {
		goto K
	}
	an = y
L:
	ao = an
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = ao << 1
	if uint32(q) < uint32(j) {
		ao = q
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = 2147483647
	if uint32(ap) <= uint32(q) {
		goto N
	}
	C = q
O:
	m.StepsLeft = b - 1
	D = Fn12633(m, aL, C)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		c = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = C
	aM = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aq = aM
	ar = D
	goto f
t:
	ae = -5
	k = d + 4
	if k < 0 {
		c = ae
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(k) <= uint32(z) {
		goto P
	}
	af = 1
	if uint32(z) <= uint32(af) {
		goto Q
	}
	ag = z
R:
	ah = ag
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ah << 1
	if uint32(p) < uint32(k) {
		ah = p
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = 2147483647
	if uint32(ai) <= uint32(p) {
		goto T
	}
	A = p
U:
	m.StepsLeft = b - 1
	B = Fn12633(m, aJ, A)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = A
	aK = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aj = B
	ak = aK
V:
	*(*int32)(unsafe.Add(a, uint32(aj+ak))) = l2
	al = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if uint32(al) < uint32(k) {
		E = k
		goto e
	}
	e = al
	goto d
c:
	aG = base.I32_div_u_s(l2, l1)
	ad = -5
	j = o + 4
	if j < 0 {
		c = ad
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(y) < uint32(j) {
		goto J
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	aq = o
	ar = aH
	goto f
s:
	U = -5
	h = d + 4
	if h < 0 {
		c = U
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(h) <= uint32(v) {
		goto W
	}
	V = 1
	if uint32(v) <= uint32(V) {
		goto X
	}
	W = v
Y:
	X = W
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = X << 1
	if uint32(n) < uint32(h) {
		X = n
		goto Z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = 2147483647
	if uint32(Y) <= uint32(n) {
		goto aa
	}
	w = n
ab:
	m.StepsLeft = b - 1
	x = Fn12633(m, aE, w)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		c = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w
	aF = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Z = aF
	aa = x
ac:
	*(*int32)(unsafe.Add(a, uint32(Z+aa))) = l1
	ab = l3 + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(h) <= uint32(ac) {
		o = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = h
	o = h
	goto c
W:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = d
	aa = aD
	goto ac
X:
	W = V
	goto Y
aa:
	w = Y
	goto ab
P:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = aI
	ak = d
	goto V
Q:
	ag = af
	goto R
T:
	A = ai
	goto U
K:
	an = am
	goto L
N:
	C = ap
	goto O
u:
	m.StepsLeft = b
	return -226
v:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	aw = aN
	ax = e
	goto A
w:
	au = at
	goto x
z:
	m.StepsLeft = b
	return -5
B:
	base.MemoryCopy(m, aw+ax, l0, l2)
	goto C
}
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	at = 16857028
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
	aB = 16786012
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
	cD = Fn9018(m, ae, ad, z, ag)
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
func Fn9175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, a6, a7, d, c int32
	var av, o, p, aw, q, a8, a9, ba, bb, bc, bd, be, e, bf, bg, ax int32
	var bh, R, r, bi, ay, bj, bk, aa, bl, s, bm, bn, az, aA, ab, t int32
	var u, bo, B, aB, ac, ad, ae, bp, aC, bq, br, aD, aE, bs, C, bt int32
	var aF, S, bu, aG, aH, af, T, U, v, bv, V, ag, ah, bw, bx, by int32
	var aI, bz, ai, bA, aJ, bB, w, W, D, bC, bD, aK, aL, aj, E, F int32
	var bE, X, ak, al, bF, bG, bH, aM, bI, bJ, am, Y, an, bK, bL, bM int32
	var bN, aN, aO, aP, ao, aQ, bO, ap, aq, ar, as, at, bP, bQ, Z, bR int32
	var bS, bT, z, G, H, I, J, K, bU, bV, bW, L, A, N, O, P int32
	var Q, bX, bY, bZ, aR, au, aS, aT, aU, aV, b0, b1, b2, f, g, h int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, x, b9, ca, cb int32
	y = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	d = l0
	c = l1
	av = y
	o = y
	p = y
	aw = y
	q = y
e:
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	e = y
g:
	bf = m.G1
	if bf == 0 {
		goto h
	}
	R = av
	r = aw
i:
	bi = m.G1
	ay = 0
	if base.B2i32(bi == ay)|base.B2i32(e == ay) != 0 {
		goto j
	}
	aa = R
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	s = base.B2i32(aa == 0)
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ab = s
	t = o
	u = p
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	ad = ab
	ae = q
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	aD = ad
	aE = ae
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	af = aD
	T = t
	U = u
	v = aE
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ah = af
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	by = m.G1
	if by == 0 {
		goto B
	}
	aI = ah
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	w = aI
	W = T
	D = U
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	aj = c
	E = W
	F = D
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	al = aj
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	aM = al
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	Y = aM
	an = w
O:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bM = m.G1
	if bM == 0 {
		goto R
	}
	aN = E
S:
	aO = Y
	aP = an
	ao = aN
	aQ = F
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	ap = aO
	aq = aP
	ar = ao
	as = aQ
	at = v
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	Z = d
X:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	z = Z
	G = ap
	H = aq
	I = ar
	J = as
	K = at
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	L = z
	A = G
	N = H
	O = I
	P = J
	Q = K
c:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	aR = L
	au = A
	aS = N
	aT = O
	aU = P
	aV = Q
ah:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a1
	c = a7
	av = a2
	o = a4
	p = a3
	aw = a5
	q = a6
	goto e
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto g
h:
	bg = m.G0
	ax = bg - 16
	m.G0 = ax
	bh = *(*int32)(unsafe.Add(a, _consts[90]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn7537(m, c, R)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = d
		g = c
		h = R
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	aa = bj
	goto k
l:
	s = aa
	goto m
n:
	if s != 0 {
		ap = c
		aq = s
		ar = o
		as = p
		at = q
		goto V
	}
	if d == 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	if d&3 != 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&31 != 12 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aA = az & -2
	ab = aA
	t = aA
	u = az
	goto o
p:
	B = ab
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = base.B2i32(B == 19472892)
	if B == 19472892 {
		aD = B
		aE = aB
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if ac != 0 {
		B = ac
		goto al
	}
	ad = ac
	ae = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn5019(m, t, 19472892)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bq = m.G1
	if bq == aC {
		f = d
		g = c
		h = ad
		i = t
		j = u
		k = ae
		l = aC
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = d + 20
	if u&1 != 0 {
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bt
an:
	S = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if c == 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	if c&3 != 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	af = aH
	T = aG
	U = aH
	v = S
	goto w
am:
	aF = C
	goto an
x:
	V = af
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 19472892 {
		aI = V
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ag != 0 {
		V = ag
		goto ao
	}
	ah = ag
	goto y
z:
	m.StepsLeft = b - 1
	Fn5019(m, U, 19472892)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		f = d
		g = c
		h = ah
		i = T
		j = U
		k = v
		l = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ai = c + 20
	if T&1 != 0 {
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = bA
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	w = ai
	W = 0
	D = base.B2i32(uint32(bB) <= uint32(v))
	goto E
ap:
	aJ = ai
	goto aq
F:
	if D != 0 {
		aO = c
		aP = w
		ao = W
		aQ = D
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		aR = d
		au = c
		aS = w
		aT = W
		aU = D
		aV = v
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aj = aL
	E = aL
	F = aK
	goto G
H:
	X = aj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 19472892 {
		aM = X
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ak != 0 {
		X = ak
		goto ar
	}
	al = ak
	goto I
J:
	m.StepsLeft = b - 1
	Fn5019(m, E, 19472892)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = al
		h = w
		i = E
		j = F
		k = v
		l = 3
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
	am = w
at:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	Y = r + 8
	an = am
	goto O
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	am = bJ
	goto at
P:
	m.StepsLeft = b - 1
	Fn9128(m, d, 4336, Y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		f = d
		g = Y
		h = an
		i = E
		j = F
		k = v
		l = 4
		goto a
	}
	goto Q
R:
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = bN
	goto S
U:
	m.G0 = r + 16
	m.StepsLeft = b
	return ao
W:
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, Z, 16796549, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Z
		g = ap
		h = aq
		i = ar
		j = as
		k = at
		l = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5020(m, z, 16796565)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = z
		g = G
		h = H
		i = I
		j = J
		k = K
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5020(m, A, 16796565)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = L
		g = A
		h = N
		i = O
		j = P
		k = Q
		l = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn5020(m, au, 16796565)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = aR
		g = au
		h = aS
		i = aT
		j = aU
		k = aV
		l = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, a6, a7, d, c int32
	var av, o, p, aw, q, a8, a9, ba, bb, bc, bd, be, e, bf, bg, ax int32
	var bh, R, r, bi, ay, bj, bk, aa, bl, s, bm, bn, az, aA, ab, t int32
	var u, bo, B, aB, ac, ad, ae, bp, aC, bq, br, aD, aE, bs, C, bt int32
	var aF, S, bu, aG, aH, af, T, U, v, bv, V, ag, ah, bw, bx, by int32
	var aI, bz, ai, bA, aJ, bB, w, W, D, bC, bD, aK, aL, aj, E, F int32
	var bE, X, ak, al, bF, bG, bH, aM, bI, bJ, am, Y, an, bK, bL, bM int32
	var bN, aN, aO, aP, ao, aQ, bO, ap, aq, ar, as, at, bP, bQ, Z, bR int32
	var bS, bT, z, G, H, I, J, K, bU, bV, bW, L, A, N, O, P int32
	var Q, bX, bY, bZ, aR, au, aS, aT, aU, aV, b0, b1, b2, f, g, h int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, x, b9, ca, cb int32
	y = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	d = l0
	c = l1
	av = y
	o = y
	p = y
	aw = y
	q = y
e:
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	e = y
g:
	bf = m.G1
	if bf == 0 {
		goto h
	}
	R = av
	r = aw
i:
	bi = m.G1
	ay = 0
	if base.B2i32(bi == ay)|base.B2i32(e == ay) != 0 {
		goto j
	}
	aa = R
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	s = base.B2i32(aa == 0)
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ab = s
	t = o
	u = p
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	ad = ab
	ae = q
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	aD = ad
	aE = ae
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	af = aD
	T = t
	U = u
	v = aE
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ah = af
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	by = m.G1
	if by == 0 {
		goto B
	}
	aI = ah
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	w = aI
	W = T
	D = U
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	aj = c
	E = W
	F = D
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	al = aj
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	aM = al
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	Y = aM
	an = w
O:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bM = m.G1
	if bM == 0 {
		goto R
	}
	aN = E
S:
	aO = Y
	aP = an
	ao = aN
	aQ = F
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	ap = aO
	aq = aP
	ar = ao
	as = aQ
	at = v
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	Z = d
X:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	z = Z
	G = ap
	H = aq
	I = ar
	J = as
	K = at
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	L = z
	A = G
	N = H
	O = I
	P = J
	Q = K
c:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	aR = L
	au = A
	aS = N
	aT = O
	aU = P
	aV = Q
ah:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a1
	c = a7
	av = a2
	o = a4
	p = a3
	aw = a5
	q = a6
	goto e
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto g
h:
	bg = m.G0
	ax = bg - 16
	m.G0 = ax
	bh = *(*int32)(unsafe.Add(a, _consts[90]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn7537(m, c, R)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = d
		g = c
		h = R
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	aa = bj
	goto k
l:
	s = aa
	goto m
n:
	if s != 0 {
		ap = c
		aq = s
		ar = o
		as = p
		at = q
		goto V
	}
	if d == 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	if d&3 != 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&31 != 12 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aA = az & -2
	ab = aA
	t = aA
	u = az
	goto o
p:
	B = ab
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = base.B2i32(B == 19472892)
	if B == 19472892 {
		aD = B
		aE = aB
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if ac != 0 {
		B = ac
		goto al
	}
	ad = ac
	ae = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn5019(m, t, 19472892)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bq = m.G1
	if bq == aC {
		f = d
		g = c
		h = ad
		i = t
		j = u
		k = ae
		l = aC
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = d + 20
	if u&1 != 0 {
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bt
an:
	S = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if c == 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	if c&3 != 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	af = aH
	T = aG
	U = aH
	v = S
	goto w
am:
	aF = C
	goto an
x:
	V = af
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 19472892 {
		aI = V
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ag != 0 {
		V = ag
		goto ao
	}
	ah = ag
	goto y
z:
	m.StepsLeft = b - 1
	Fn5019(m, U, 19472892)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		f = d
		g = c
		h = ah
		i = T
		j = U
		k = v
		l = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ai = c + 20
	if T&1 != 0 {
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = bA
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	w = ai
	W = 0
	D = base.B2i32(uint32(bB) < uint32(v))
	goto E
ap:
	aJ = ai
	goto aq
F:
	if D != 0 {
		aO = c
		aP = w
		ao = W
		aQ = D
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		aR = d
		au = c
		aS = w
		aT = W
		aU = D
		aV = v
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aj = aL
	E = aL
	F = aK
	goto G
H:
	X = aj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 19472892 {
		aM = X
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ak != 0 {
		X = ak
		goto ar
	}
	al = ak
	goto I
J:
	m.StepsLeft = b - 1
	Fn5019(m, E, 19472892)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = al
		h = w
		i = E
		j = F
		k = v
		l = 3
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
	am = w
at:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	Y = r + 8
	an = am
	goto O
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	am = bJ
	goto at
P:
	m.StepsLeft = b - 1
	Fn9128(m, d, 4336, Y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		f = d
		g = Y
		h = an
		i = E
		j = F
		k = v
		l = 4
		goto a
	}
	goto Q
R:
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = bN
	goto S
U:
	m.G0 = r + 16
	m.StepsLeft = b
	return ao
W:
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, Z, 16796549, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Z
		g = ap
		h = aq
		i = ar
		j = as
		k = at
		l = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5020(m, z, 16796565)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = z
		g = G
		h = H
		i = I
		j = J
		k = K
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5020(m, A, 16796565)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = L
		g = A
		h = N
		i = O
		j = P
		k = Q
		l = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn5020(m, au, 16796565)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = aR
		g = au
		h = aS
		i = aT
		j = aU
		k = aV
		l = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	cv = Fn4504(m, h)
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
	cy = Fn4511(m, aA)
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
	cD = Fn5537(m, h)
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
	cR = *(*int32)(unsafe.Add(a, _consts[91]))
	ab = cR
	goto s
t:
	m.StepsLeft = b - 1
	cT = Fn7530(m, ab)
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
	cZ = Fn10418(m, ac, ad, A, B)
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
	c6 = Fn10397(m, i, af, x, ag, F, 0)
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
	Fn9453(m, g, n)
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
	dk = Fn9415(m, g, Q)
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
	Fn5740(m, dK, bo)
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
	Fn10396(m, aN)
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
	Fn5740(m, bx, dU-bx)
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
	Fn5740(m, bz, dX-bz)
	a = m.M
	b = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, uint32(f+48)))
	dZ = *(*int32)(unsafe.Add(a, uint32(f+56)))
	m.StepsLeft = b - 1
	Fn5740(m, dY, dZ*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, f, 108)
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
	Fn9453(m, g, at)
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
	ex = Fn4536(m, S, bE)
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
	eD = Fn4536(m, aQ, aR)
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
func Fn9489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cQ = *(*int32)(unsafe.Add(a, _consts[11]))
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
	dd = Fn10567(m, k)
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
	dh = Fn10612(m, aL, aH)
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
	dA = Fn4504(m, c)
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
	dD = *(*int32)(unsafe.Add(a, _consts[5]))
	if dD <= bx {
		aQ = 0
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bx<<4)+uint32(_consts[6])))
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
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	d7 = Fn5539(m, aj, ag, ah, bH, ai, aZ)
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
	Fn5540(m, o)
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
	ev = Fn4504(m, c)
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
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	if ey <= b4 {
		a1 = 0
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b4<<4)+uint32(_consts[6])))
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
	eF = Fn4504(m, c)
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
	eK = Fn4536(m, d, U)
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
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	fc = Fn5539(m, aB, ay, az, ce, aA, a7)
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
	Fn5540(m, p)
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
	Fn9486(m, G, W, X)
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
func Fn9545(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9418(m, d)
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
	cp = Fn4504(m, d)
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
	cs = Fn4511(m, ar)
	a = m.M
	b = m.StepsLeft
	aX = cs + 12
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = ct
	goto au
aw:
	m.StepsLeft = b - 1
	Fn9402(m, d, N, 0, at)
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
	cN = Fn4504(m, c)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if cQ <= ba {
		az = 0
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[6])))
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
	cW = Fn9431(m, X, Y, W)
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
	c6 = Fn9455(m, e, ac, ab, bl)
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
	dd = Fn9455(m, e, ae, ad, br)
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
	dl = Fn4504(m, k)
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
	do = Fn9543(m, e, ai, aj, aI, z)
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
func Fn9743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, c, O int32
	var t, C, D, aN, u, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, aj int32
	var n, bV, aO, ak, bW, bX, bY, bZ, b0, P, b1, b2, b3, b4, Q, al int32
	var am, an, b5, b6, b7, b8, b9, ca, cb, cc, aP, aQ, aR, cd, ce, aS int32
	var cf, cg, ch, ci, cj, ck, cl, R, cm, cn, co, aT, cp, ao, cq, E int32
	var cr, cs, z, ct, v, cu, cv, cw, cx, aU, cy, cz, ap, cA, aV, cB int32
	var aq, cC, cD, aW, A, cE, cF, aX, cG, cH, aY, aZ, ar, cI, cJ, as int32
	var d, cK, cL, cM, cN, cO, cP, a0, cQ, cR, S, at, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, a1, c0, c1, a2, c2, c3, c4, c5, c6, c7, c8, a3 int32
	var c9, da, db, a4, a5, dc, o, dd, w, au, a6, B, de, av, T, a7 int32
	var df, aw, dg, a8, a9, ba, dh, bb, r, p, x, U, F, di, bc, bd int32
	var be, ax, ay, dj, dk, dl, az, dm, q, bf, dn, bg, bh, aA, do, dp int32
	var dq, G, dr, ds, H, I, dt, du, dv, dw, dx, dy, dz, dA, bi, dB int32
	var dC, J, K, dD, dE, dF, dG, dH, dI, dJ, aB, dK, bj, dL, bk, bl int32
	var dM, dN, aC, dO, V, dP, dQ, aD, dR, dS, bm, dT, bn, dU, bo, bp int32
	var bq, dV, dW, dX, dY, dZ, d0, br, d1, d2, d3, aE, d4, bs, d5, bt int32
	var aF, aG, aH, aI, aJ, d6, d7, W, d8, d9, ea, aK, L, X, Y, Z int32
	var aa, eb, ec, ab, ed, ee, ef, aL, ac, ad, ae, af, ag, eg, eh, ah int32
	var ai, ei, ej, ek, bu, bv, bw, bx, by, bz, el, em, aM, en, eo, ep int32
	var f, g, h, i, j, k, l, eq, er, es, et, eu, ev, y, ew, ex int32
	var ey int32
	N = 0
	bA = m.G1
	if bA == 2 {
		goto m
	}
	c = l0
	O = l1
	t = l2
	C = l3
	D = N
	aN = N
	u = N
n:
	bM = m.G1
	if bM == 2 {
		goto o
	}
	e = N
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	n = aN
r:
	bV = m.G1
	aO = 0
	if base.B2i32(bV == aO)|base.B2i32(e == aO) != 0 {
		goto s
	}
	ao = O
t:
	cq = m.G1
	if cq != 0 {
		goto u
	}
	E = base.B2i32(ao < 0)
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	d = C
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	o = E
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	r = o
	p = t
	x = d
	U = D
	F = u
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	ay = U
D:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	az = x
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
H:
	q = az
	bf = ay
I:
	dn = m.G1
	if dn == 0 {
		goto J
	}
	aA = bf
K:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	G = aA
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	H = r
	I = F
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	bs = c
S:
	d5 = m.G1
	if d5 == 0 {
		goto T
	}
	bt = bs
	aF = H
	aG = p
	aH = q
	aI = G
	aJ = I
U:
	d6 = m.G1
	if d6 == 0 {
		goto V
	}
	W = bt
W:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
	aK = W
	L = aF
	X = aG
	Y = aH
	Z = aI
	aa = aJ
e:
	eb = m.G1
	if eb == 0 {
		goto aa
	}
	ab = aK
ab:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	ef = m.G1
	if ef == 0 {
		goto ae
	}
	aL = ab
	ac = L
	ad = X
	ae = Y
	af = Z
	ag = aa
f:
	eg = m.G1
	if eg == 0 {
		goto af
	}
	ah = aL
	ai = ac
ag:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	ek = m.G1
	if ek == 0 {
		goto aj
	}
	bu = ah
	bv = ai
	bw = ad
	bx = ae
	by = af
	bz = ag
ak:
	el = m.G1
	if el == 0 {
		goto al
	}
	aM = bu
am:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
ao:
	ep = m.G1
	if ep == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 28
	bE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bF
	O = bL
	t = bG
	C = bH
	D = bI
	aN = bJ
	u = bK
	goto n
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = l
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 28
	m.StepsLeft = b
	return
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto p
q:
	bU = m.G0
	aj = bU - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = C
	n = aj
	goto r
s:
	ak = 0
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	Q = O
	al = c
	am = ak
	an = ak
ar:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto as
	}
	aP = ak
at:
	if base.B2i32(b5 == 0)|base.B2i32(aP == 0) != 0 {
		goto au
	}
	aS = Q
av:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cp = m.G1
	if cp == 1 {
		f = c
		g = O
		h = t
		i = C
		j = D
		k = u
		l = 0
		goto a
	}
	ao = aT
	goto t
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = b1
	al = b2
	am = b3
	an = b4
	goto ar
ax:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aR
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = an
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aT = 0
	goto g
as:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aP = cc
	goto at
au:
	aQ = 1
	aR = 0
	m.StepsLeft = b - 1
	cd = Fn8680(m, Q, al, am, an, aQ, aR)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aQ {
		goto ax
	}
	aS = cd
	goto av
aw:
	aT = aS
	goto g
u:
	E = ao
	goto v
w:
	if E != 0 {
		bt = c
		aF = E
		aG = t
		aH = C
		aI = D
		aJ = u
		goto U
	}
	cs = m.G0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cs-16)+12)) = z
	ct = *(*int32)(unsafe.Add(a, uint32(z+8)))
	v = ct
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if cu != 0 {
		goto az
	}
aA:
	cw = *(*int32)(unsafe.Add(a, uint32(v+16)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx&2147418113 == 1717960705 {
		goto aB
	}
	aU = v + 28
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	cz = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if uint32(aU) < uint32(cy+cz<<2) {
		v = aU
		goto ay
	}
b:
	aY = z + 68
aC:
	aZ = 2
	ar = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ar == 0 {
		as = aZ
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cI&126976 != 8192 {
		as = aZ
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	as = cJ
h:
	d = as
	goto x
i:
	aY = A - 8
	goto aC
c:
	cE = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	if cE == A {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = 5
	if cF&aX != aX {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	if cH&1 == 0 {
		goto i
	}
	goto b
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if aW == 0 {
		goto b
	}
	A = aW
	goto c
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(v+16)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cA&2 != 0 {
		A = ap
		goto c
	}
	aV = ap
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aV-4)))
	aq = cB & -4
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cC&2 == 0 {
		aV = aq
		goto aE
	}
	A = aq
	goto c
az:
	cv = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cv != 0 {
		goto aD
	}
	goto aA
y:
	cL = m.G1
	if cL == 2 {
		goto aF
	}
	S = d
	at = t
aG:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aH
	}
	a1 = 0
aI:
	if base.B2i32(cS == 0)|base.B2i32(a1 == 0) != 0 {
		goto aJ
	}
	a2 = S
aK:
	c2 = m.G1
	if c2 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = 1
	dc = m.G1
	if dc == a5 {
		f = c
		g = E
		h = t
		i = d
		j = D
		k = u
		l = a5
		goto a
	}
	o = a4
	goto z
aF:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	cR = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	S = cQ
	at = cR
	goto aG
aM:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = at
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	a4 = 0
	goto j
aH:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1 = cZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	c0 = Fn8661(m, S, at)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aM
	}
	a2 = c0
	goto aK
aL:
	a4 = a2
	goto j
A:
	w = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if w <= o {
		aK = c
		L = o
		X = t
		Y = d
		Z = w
		aa = u
		goto e
	}
	au = o + w
	if au <= 0 {
		aK = c
		L = o
		X = au
		Y = d
		Z = w
		aa = u
		goto e
	}
	a6 = base.B2i32(o < 0)
	if o < 0 {
		goto aN
	}
	B = o
aO:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if de&32 == 0 {
		goto aP
	}
	df = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aw = *(*int32)(unsafe.Add(a, uint32(df+B<<2)))
	if aw == -1 {
		aL = c
		ac = B
		ad = aw
		ae = d
		af = w
		ag = a6
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d+48)))
	a8 = aw
	a9 = a6
	ba = dg
aQ:
	dh = *(*int32)(unsafe.Add(a, uint32(B<<2+ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+28))
	r = dh
	p = a8
	x = bb
	U = base.B2i32(bb == 0)
	F = a9
	goto B
aN:
	B = au
	goto aO
aP:
	av = d + 36
	T = *(*int32)(unsafe.Add(a, uint32(av+B<<2)))
	a7 = base.B2i32(T == -1)
	if T == -1 {
		aL = c
		ac = B
		ad = T
		ae = av
		af = w
		ag = a7
		goto f
	}
	a8 = T
	a9 = a7
	ba = w<<2 + av
	goto aQ
C:
	if U != 0 {
		ax = U
		goto k
	}
	bc = x & 3
	if bc != 0 {
		ax = bc
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = base.B2i32(bd&31 == 5)
	if bd&31 == 5 {
		q = x
		bf = be
		goto I
	}
	ax = be
k:
	ay = ax
	goto D
E:
	m.StepsLeft = b - 1
	dk = Fn7561(m, x, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		f = c
		g = r
		h = p
		i = x
		j = ay
		k = F
		l = 2
		goto a
	}
	az = dk
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = az
	goto H
J:
	bg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bh = base.B2i32(bg < r)
	if bg < r {
		bu = c
		bv = r
		bw = p
		bx = q
		by = bh
		bz = F
		goto ak
	}
	aA = bh
	goto K
L:
	m.StepsLeft = b - 1
	dp = Fn4539(m, c, q)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		f = c
		g = r
		h = p
		i = q
		j = aA
		k = F
		l = 3
		goto a
	}
	G = dp
	goto M
N:
	ds = *(*int32)(unsafe.Add(a, uint32(q+12)))
	H = r - p
	I = ds
	goto O
P:
	m.StepsLeft = b - 1
	Fn9570(m, c, p, H, q, 0, I)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = c
		g = H
		h = p
		i = q
		j = G
		k = I
		l = 4
		goto a
	}
	goto Q
R:
	dw = m.G1
	if dw == 2 {
		goto aR
	}
	J = c
	K = G
aS:
	dD = m.G1
	if dD == 2 {
		goto aT
	}
	aB = 0
aU:
	dK = m.G1
	if K != 0 {
		goto aV
	}
	bj = 1
aW:
	if bj != 0 {
		goto aX
	}
	V = J
aY:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
	aD = K
a0:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aB == 1) != 0 {
		goto a1
	}
	bn = V
a2:
	dU = m.G1
	if dU == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d4 = m.G1
	if d4 == 1 {
		f = c
		g = H
		h = p
		i = q
		j = G
		k = I
		l = 5
		goto a
	}
	bs = aE
	goto S
aR:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bi)))
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = dB
	K = dC
	goto aS
l:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bq
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	aE = 0
	goto d
aT:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aB = dJ
	goto aU
aV:
	bj = dK
	goto aW
aX:
	dL = m.G1
	bk = 0
	if base.B2i32(dL == bk)|base.B2i32(aB == bk) != 0 {
		goto a4
	}
	aC = J
a5:
	dO = m.G1
	if dO == 0 {
		goto a6
	}
	V = aC
	goto aY
a4:
	bl = 0
	m.StepsLeft = b - 1
	dM = Fn4536(m, J, bl)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bo = J
		bp = K
		bq = bl
		goto l
	}
	aC = dM
	goto a5
a6:
	aE = aC
	goto d
aZ:
	dQ = *(*int32)(unsafe.Add(a, uint32(K+68)))
	aD = dQ & 16777215
	goto a0
a1:
	m.StepsLeft = b - 1
	dS = Fn4536(m, V, aD)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dT = m.G1
	if dT == bm {
		bo = V
		bp = aD
		bq = bm
		goto l
	}
	bn = dS
	goto a2
a3:
	aE = bn
	goto d
T:
	m.G0 = n + 32
	m.StepsLeft = b
	return
V:
	d7 = *(*int32)(unsafe.Add(a, _consts[92]))
	W = d7
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, W, 16903506, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = W
		g = aF
		h = aG
		i = aH
		j = aI
		k = aJ
		l = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	ec = *(*int32)(unsafe.Add(a, _consts[92]))
	ab = ec
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4979(m, ab, 16832572, n)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		f = ab
		g = L
		h = X
		i = Y
		j = Z
		k = aa
		l = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
	eh = *(*int32)(unsafe.Add(a, _consts[92]))
	ah = eh
	ai = n + 16
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 16903544, ai)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = ah
		g = ai
		h = ad
		i = ae
		j = af
		k = ag
		l = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	em = *(*int32)(unsafe.Add(a, _consts[73]))
	aM = em
	goto am
an:
	m.StepsLeft = b - 1
	Fn4979(m, aM, 16902785, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = aM
		g = bv
		h = bw
		i = bx
		j = by
		k = bz
		l = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aZ, a0, a1, a2, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, d int32
	var e, f, c, ar, aa, as, B, bc, bd, be, bf, bg, bh, bi, g, bj int32
	var bk, at, bl, J, s, bm, au, K, L, bn, av, aw, N, ab, bo, ax int32
	var ac, bp, ay, bq, br, O, bs, az, aA, aB, bt, bu, ad, bv, bw, bx int32
	var aC, P, Q, R, by, bz, aD, bA, ae, bB, bC, aE, aF, S, af, t int32
	var bD, aG, u, T, bE, aH, C, bF, bG, bH, U, bI, v, bJ, bK, bL int32
	var D, bM, bN, aI, aJ, ag, E, bO, V, i, bP, bQ, bR, w, bS, x int32
	var bT, bU, bV, F, bW, aK, bX, aL, aM, ah, bY, ai, y, aN, aO, bZ int32
	var b0, aP, aQ, aR, z, G, H, I, b1, aS, aj, ak, W, al, b2, aT int32
	var X, am, an, ao, b3, b4, b5, Y, Z, b6, b7, b8, aU, aV, ap, aW int32
	var aX, aY, b9, ca, cb, aq, cc, cd, ce, j, k, l, n, o, p, q int32
	var cf, cg, ch, ci, cj, ck, r, cl, cm, cn int32
	A = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	d = l0
	e = l1
	f = l2
	c = l3
	ar = A
	aa = A
	as = A
	B = A
g:
	bc = m.G1
	if bc == 2 {
		goto h
	}
	g = A
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	J = ar
	s = as
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	K = J
	L = aa
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	N = K
	ab = L
o:
	bo = m.G1
	if N != 0 {
		goto p
	}
	ax = 1
q:
	ac = 0
	bp = m.G1
	if base.B2i32(bp == ac)|base.B2i32(g == ac) != 0 {
		goto r
	}
	ay = ac
s:
	if ay != 0 {
		goto t
	}
	O = ab
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	P = N
	Q = O
	R = B
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	ae = P
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	aF = Q
A:
	S = ae
	af = aF
	t = R
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	u = S
	T = af
D:
	bE = m.G1
	if bE == 0 {
		goto E
	}
	C = T
F:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	U = d
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	v = U
J:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	D = C
L:
	bM = m.G1
	if bM == 0 {
		goto M
	}
	aI = u
N:
	aJ = v
	ag = aI
	E = D
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto P
	}
	V = aJ
	i = ag
Q:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	w = E
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	x = V
U:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	F = w
W:
	bW = m.G1
	if F != 0 {
		goto X
	}
	aK = 1
Y:
	if aK == 0 {
		aJ = x
		ag = i
		E = F
		goto O
	}
	bX = m.G1
	if bX == 0 {
		z = x
		G = c
		H = i
		I = F
		goto b
	}
	aL = x
	aM = i
	ah = F
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	aP = aL
	aQ = c
	aR = aM
ab:
	z = aP
	G = aQ
	H = aR
	I = ah
b:
	b1 = m.G1
	if b1 != 0 {
		goto ac
	}
	aS = f - z
ad:
	aj = z
	ak = G
	W = aS
	al = I
c:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	aT = aj
	X = ak
	am = W
	an = al
	ao = t
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	Y = aT
	Z = e
ah:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	aU = Y
	aV = Z
	ap = X
	aW = am
	aX = an
	aY = ao
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	aq = aU
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = a4
	e = bb
	f = a5
	c = a6
	ar = a7
	aa = a8
	as = a9
	B = ba
	goto g
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 32
	m.StepsLeft = b
	return 0
h:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto i
j:
	bk = m.G0
	at = bk - 32
	m.G0 = at
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	J = bl & 1
	s = at
	goto k
l:
	if J != 0 {
		aT = d
		X = c
		am = J
		an = aa
		ao = B
		goto af
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	K = au & 3145728
	L = au
	goto m
n:
	if K != 0 {
		S = K
		af = L
		t = B
		goto B
	}
	av = 127
	aw = int32(uint32(L)>>22) & av
	N = base.B2i32(aw != av)
	ab = aw
	goto o
p:
	ax = bo
	goto q
r:
	ay = ax
	goto s
t:
	m.StepsLeft = b - 1
	bq = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		j = d
		k = e
		l = c
		n = N
		o = ab
		p = B
		q = 0
		goto a
	}
	O = bq
	goto u
v:
	az = d + 16
	aA = 0
	if O < aA {
		ad = aA
		goto d
	}
	aB = O & 16777215
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	if bt <= aB {
		ad = 0
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[6])))
	ad = bu
d:
	bv = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bw&32 != 0 {
		goto ar
	}
	aC = az
as:
	P = aC
	Q = ad
	R = bv
	goto w
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = bx
	goto as
x:
	m.StepsLeft = b - 1
	bz = Fn9431(m, P, R, Q)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bA = m.G1
	if bA == aD {
		j = d
		k = e
		l = c
		n = P
		o = Q
		p = R
		q = aD
		goto a
	}
	ae = bz
	goto y
z:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = bC&-3145729 | ae
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = aE
	goto A
C:
	if S == 3145728 {
		aU = d
		aV = e
		ap = c
		aW = S
		aX = af
		aY = t
		goto al
	}
	aG = 0
	u = aG
	T = base.B2i32(e == aG)
	goto D
E:
	if T != 0 {
		aj = d
		ak = c
		W = u
		al = T
		goto c
	}
	aH = base.B2i32(uint32(f) <= uint32(e))
	if uint32(f) <= uint32(e) {
		aj = d
		ak = c
		W = u
		al = aH
		goto c
	}
	C = aH
	goto F
G:
	m.StepsLeft = b - 1
	bG = Fn9502(m, d)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		j = d
		k = e
		l = c
		n = u
		o = C
		p = t
		q = 2
		goto a
	}
	U = bG
	goto H
I:
	if U != 0 {
		aL = U
		aM = u
		ah = C
		goto Z
	}
	v = f
	goto J
K:
	m.StepsLeft = b - 1
	bK = Fn8850(m, c, e, v, v)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = v
		k = e
		l = c
		n = u
		o = C
		p = t
		q = 3
		goto a
	}
	D = bK
	goto L
M:
	bN = base.B2i32(D == 0)
	if D == 0 {
		z = v
		G = c
		H = bN
		I = D
		goto b
	}
	aI = v
	goto N
P:
	V = ag
	i = E
	goto Q
R:
	m.StepsLeft = b - 1
	bQ = Fn4550(m, E, f, 0, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = V
		k = e
		l = c
		n = i
		o = E
		p = t
		q = 4
		goto a
	}
	w = bQ
	goto S
T:
	if uint32(w-9) < 5 {
		goto e
	}
	if w == 32 {
		goto e
	}
	if w != 0 {
		z = V
		G = c
		H = i
		I = w
		goto b
	}
e:
	x = i
	goto U
V:
	m.StepsLeft = b - 1
	bU = Fn8850(m, c, e, x, f)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = x
		k = e
		l = c
		n = i
		o = w
		p = t
		q = 5
		goto a
	}
	F = bU
	goto W
X:
	aK = bW
	goto Y
aa:
	ai = f
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = ai - 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aN != 0 {
		goto au
	}
av:
	b0 = base.B2i32(uint32(e) < uint32(y))
	if uint32(e) < uint32(y) {
		ai = y
		goto at
	}
	aP = e
	aQ = b0
	aR = y
	goto ab
au:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[93]))))
	bZ = base.B2i32(aO == 0)
	if aO == 0 {
		z = ai
		G = bZ
		H = y
		I = ah
		goto b
	}
	goto av
ac:
	aS = H
	goto ad
ae:
	m.G0 = s + 32
	m.StepsLeft = b
	return W
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[94]))
	Y = b5
	Z = s + 16
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4979(m, Y, 16816546, Z)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = Y
		k = Z
		l = X
		n = am
		o = an
		p = ao
		q = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ca = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	cb = *(*int32)(unsafe.Add(a, _consts[94]))
	aq = cb
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 16814031, s)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = aq
		k = aV
		l = ap
		n = aW
		o = aX
		p = aY
		q = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cM, cN, cO, cP, cQ, t, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, r, w, z, A, aM, B, C, D, E, F, G, c2, c3, c4 int32
	var c5, c6, c7, c8, d, c9, bI, da, db, c, dc, bJ, dd, de, df, dg int32
	var dh, bK, di, dj, q, ae, dk, dl, dm, dn, do, dp, dq, af, dr, bL int32
	var ds, bM, bN, dt, Q, bO, ag, bP, du, bQ, dv, dw, dx, bR, dy, dz int32
	var dA, dB, aN, dC, dD, dE, aO, aP, dF, dG, dH, dI, dJ, dK, bS, dL int32
	var dM, dN, bT, dO, dP, dQ, dR, dS, dT, dU, ah, dV, dW, dX, dY, ai int32
	var R, aQ, aR, dZ, d0, d1, d2, d3, d4, d5, aj, d6, bU, bV, d7, d8 int32
	var ak, d9, ea, bW, eb, aS, ec, bX, ed, aT, aU, aV, ee, ef, eg, eh int32
	var ei, ej, al, ek, el, em, en, eo, ep, eq, er, es, et, am, eu, ev int32
	var ew, ex, an, S, aW, aX, ey, ez, eA, eB, eC, eD, eE, ao, eF, bY int32
	var bZ, eG, eH, ap, eI, eJ, b0, eK, aY, eL, b1, eM, aZ, a0, a1, eN int32
	var eO, eP, eQ, eR, eS, aq, eT, eU, eV, eW, eX, b2, eY, eZ, e0, e1 int32
	var e2, ar, e3, e4, e5, e6, as, T, a2, a3, e7, e8, e9, fa, fb, fc int32
	var fd, at, fe, b3, b4, ff, fg, au, fh, fi, b5, fj, a4, fk, b6, fl int32
	var a5, a6, a7, fm, fn, fo, fp, fq, fr, av, fs, ft, fu, fv, fw, b7 int32
	var fx, fy, fz, fA, fB, aw, fC, fD, fE, fF, ax, U, a8, a9, fG, fH int32
	var fI, fJ, fK, fL, fM, ay, fN, b8, b9, fO, fP, az, fQ, fR, ca, fS int32
	var ba, fT, cb, fU, bb, bc, bd, fV, fW, fX, fY, fZ, f0, aA, f1, f2 int32
	var f3, f4, f5, cc, f6, f7, f8, f9, ga, aB, gb, gc, gd, ge, aC, V int32
	var be, bf, gf, gg, gh, gi, gj, gk, gl, aD, gm, cd, ce, gn, gp, aE int32
	var gq, gr, cf, gs, bg, gt, cg, gu, bh, bi, bj, gv, gw, gx, gy, gz int32
	var gA, aF, gB, gC, gD, gE, gF, ch, ci, cj, gG, bk, bl, ck, x, gH int32
	var cl, cm, cn, H, I, s, co, cp, y, bm, bn, gI, gJ, gK, cq, cr int32
	var gL, L, bo, gM, gN, gO, N, gP, aG, J, gQ, cs, gR, bp, gS, gT int32
	var gU, gV, gW, bq, gX, gY, gZ, W, ct, cu, g0, g1, g2, g3, g4, g5 int32
	var g6, cv, g7, cw, g8, aH, aI, g9, cx, br, ha, hb, O, hc, bs, cy int32
	var hd, cz, cA, he, hf, hg, hh, hi, hj, bt, hk, hl, hm, cB, hn, bu int32
	var ho, cC, K, hp, hq, hr, X, hs, cD, ht, hu, hv, hw, hx, Y, hy int32
	var hz, hA, hB, hC, bv, bw, bx, by, cE, hD, hE, hF, hG, hH, hI, hJ int32
	var cF, hK, hL, Z, bz, bA, hM, cG, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var aa, hV, hW, hX, hY, hZ, h0, h1, P, h2, h3, h4, cH, aJ, aK, h5 int32
	var h6, h7, aL, h8, cI, h9, ia, ib, ic, id, ab, ie, ig, ih, ii, ij int32
	var bB, bC, bD, bE, cJ, ik, il, im, in, io, ip, iq, cK, ir, is, ac int32
	var bF, bG, it, cL, iu, iv, iw, ix, iy, iz, iA, iB, ad, iC, iD, iE int32
	var iF, iG, bH, iH, iI, e, f, g, h, i, j, k, l, n, o, p int32
	var iJ, iK, iL, iM, iN, iO, u, iP, iQ, iR int32
	v = 0
	cM = m.G1
	if cM == 2 {
		goto s
	}
	r = l0
	w = l1
	z = v
	A = v
	aM = v
	B = v
	C = v
	D = v
	E = v
	F = v
	G = v
t:
	c2 = m.G1
	if c2 == 2 {
		goto u
	}
	d = v
v:
	c9 = m.G1
	bI = 0
	if base.B2i32(c9 == bI)|base.B2i32(d == bI) != 0 {
		goto w
	}
	c = aM
x:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
J:
	gF = m.G1
	if gF == 0 {
		goto K
	}
	bl = w
	ck = A
	x = D
L:
	gH = m.G1
	if gH == 0 {
		goto M
	}
	cm = bl
	cn = B
	H = E
	I = F
N:
	s = cm
	co = z
	cp = ck
	y = cn
	bm = C
	bn = G
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = m.G1
	if gI == 0 {
		goto P
	}
	L = co
	bo = cp
Q:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
	N = bm
S:
	gP = m.G1
	if gP == 0 {
		goto T
	}
	aG = bo
	J = bn
U:
	gQ = m.G1
	cs = 0
	if J&base.B2i32(gQ == cs) == cs {
		goto V
	}
	K = aG
W:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 9) != 0 {
		goto X
	}
	X = L
Y:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 10) != 0 {
		goto Z
	}
aa:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(d == 11) != 0 {
		goto ab
	}
	P = X
ac:
	h2 = m.G1
	if h2 == 0 {
		goto ad
	}
	aJ = P
	aK = N
ae:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(d == 12) != 0 {
		goto af
	}
	aL = aJ
ag:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 13) != 0 {
		goto ah
	}
ai:
	iG = m.G1
	if iG == 0 {
		goto aj
	}
i:
	iI = m.G1
	if iI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 44
	cQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = cR
	w = c1
	z = cS
	A = cT
	aM = cU
	B = cV
	C = cW
	D = cX
	E = cY
	F = cZ
	G = c0
	goto t
a:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = p
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = o
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 44
	m.StepsLeft = b
	return 0
u:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	d = c8
	goto v
w:
	m.StepsLeft = b - 1
	da = Fn9812(m, r, w)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		e = w
		f = z
		g = A
		h = aM
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 0
		goto a
	}
	c = da
	goto x
y:
	bJ = 0
	dd = m.G1
	if dd == 2 {
		goto al
	}
	q = r
	ae = 4569
am:
	dk = m.G1
	if dk == 2 {
		goto an
	}
	af = bJ
ao:
	dr = m.G1
	if dr != 0 {
		goto ap
	}
	bL = base.B2i32(q == 0)
aq:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
as:
	du = m.G1
	bQ = 0
	if base.B2i32(du == bQ)|base.B2i32(af == bQ) != 0 {
		goto at
	}
au:
	dw = m.G1
	if dw == 0 {
		goto j
	}
b:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(af == 1) != 0 {
		goto av
	}
aw:
	dz = m.G1
	if dz == 0 {
		goto ax
	}
ay:
	dA = m.G1
	if dA == 0 {
		goto az
	}
	aN = q
aA:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(af == 2) != 0 {
		goto aB
	}
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
j:
	bT = 1
	dO = m.G1
	if dO == bT {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = bT
		goto a
	}
	goto z
al:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bK)))
	dj = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	q = di
	ae = dj
	goto am
c:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aP
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ae
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	goto j
an:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	af = dq
	goto ao
ap:
	bL = bJ
	goto aq
ar:
	if bL != 0 {
		goto b
	}
	if q&3 != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if bM&31 != 2 {
		goto b
	}
	bN = 8194
	if bM&bN == bN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q+68))) = ae
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = dt
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = Q | 131072
	if Q != bO {
		goto aF
	}
aG:
	goto as
aF:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if Q == ag {
		goto aH
	}
	bP = ag
aI:
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if ag != Q {
		Q = ag
		goto aE
	}
	goto aG
aH:
	bP = bO
	goto aI
at:
	m.StepsLeft = b - 1
	Fn4303(m, q, 4952, ae)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aO = q
		aP = 0
		goto c
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn4982(m, q, 2)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dy = m.G1
	if dy == bR {
		aO = q
		aP = bR
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dB = *(*int32)(unsafe.Add(a, _consts[71]))
	aN = dB
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4979(m, aN, 16804043, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aO = aN
		aP = 2
		goto c
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dQ = m.G1
	if dQ == 2 {
		goto aJ
	}
	ai = r
	R = 16783823
	aQ = 3718
	aR = -1
aK:
	dZ = m.G1
	if dZ == 2 {
		goto aL
	}
	aj = 0
aM:
	d6 = m.G1
	bU = 0
	if base.B2i32(d6 == bU)|base.B2i32(aj == bU) != 0 {
		goto aN
	}
	ak = ai
aO:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aj == 1) != 0 {
		goto aP
	}
	aS = R
aQ:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aj == 2) != 0 {
		goto aR
	}
k:
	en = m.G1
	if en == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 2
		goto a
	}
	goto B
aJ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = dV
	R = dW
	aQ = dX
	aR = dY
	goto aK
d:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = aV
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aT
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aR
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	goto k
aL:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aj = d5
	goto aM
aN:
	bV = 0
	m.StepsLeft = b - 1
	d7 = Fn4345(m, ai, bV, 10)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aT = ai
		aU = R
		aV = bV
		goto d
	}
	ak = d7
	goto aO
aP:
	m.StepsLeft = b - 1
	ea = Fn9885(m, R)
	a = m.M
	b = m.StepsLeft
	bW = 1
	eb = m.G1
	if eb == bW {
		aT = ak
		aU = R
		aV = bW
		goto d
	}
	aS = ea
	goto aQ
aR:
	bX = 1
	m.StepsLeft = b - 1
	Fn10852(m, ak, aS, aQ, aR, bX)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == bX {
		aT = ak
		aU = aS
		aV = 2
		goto d
	}
	goto k
C:
	ep = m.G1
	if ep == 2 {
		goto aS
	}
	an = r
	S = 16914273
	aW = 3718
	aX = -1
aT:
	ey = m.G1
	if ey == 2 {
		goto aU
	}
	ao = 0
aV:
	eF = m.G1
	bY = 0
	if base.B2i32(eF == bY)|base.B2i32(ao == bY) != 0 {
		goto aW
	}
	ap = an
aX:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ao == 1) != 0 {
		goto aY
	}
	aY = S
aZ:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ao == 2) != 0 {
		goto a0
	}
l:
	eW = m.G1
	if eW == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 3
		goto a
	}
	goto D
aS:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(am)))
	ev = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = eu
	S = ev
	aW = ew
	aX = ex
	goto aT
e:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = a1
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aX
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	goto l
aU:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ao = eE
	goto aV
aW:
	bZ = 0
	m.StepsLeft = b - 1
	eG = Fn4345(m, an, bZ, 10)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aZ = an
		a0 = S
		a1 = bZ
		goto e
	}
	ap = eG
	goto aX
aY:
	m.StepsLeft = b - 1
	eJ = Fn9885(m, S)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eK = m.G1
	if eK == b0 {
		aZ = ap
		a0 = S
		a1 = b0
		goto e
	}
	aY = eJ
	goto aZ
a0:
	b1 = 1
	m.StepsLeft = b - 1
	Fn10852(m, ap, aY, aW, aX, b1)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == b1 {
		aZ = ap
		a0 = aY
		a1 = 2
		goto e
	}
	goto l
E:
	b2 = 0
	eY = m.G1
	if eY == 2 {
		goto a1
	}
	as = r
	T = 16805585
	a2 = 4570
	a3 = b2
a2:
	e7 = m.G1
	if e7 == 2 {
		goto a3
	}
	at = b2
a4:
	fe = m.G1
	b3 = 0
	if base.B2i32(fe == b3)|base.B2i32(at == b3) != 0 {
		goto a5
	}
	au = as
a6:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(at == 1) != 0 {
		goto a7
	}
	a4 = T
a8:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(at == 2) != 0 {
		goto a9
	}
m:
	fv = m.G1
	if fv == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 4
		goto a
	}
	goto F
a1:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 16
	e2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = e3
	T = e4
	a2 = e5
	a3 = e6
	goto a2
f:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = a7
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a5
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a3
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	goto m
a3:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	at = fd
	goto a4
a5:
	b4 = 0
	m.StepsLeft = b - 1
	ff = Fn4345(m, as, b4, 10)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		a5 = as
		a6 = T
		a7 = b4
		goto f
	}
	au = ff
	goto a6
a7:
	m.StepsLeft = b - 1
	fi = Fn9885(m, T)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fj = m.G1
	if fj == b5 {
		a5 = au
		a6 = T
		a7 = b5
		goto f
	}
	a4 = fi
	goto a8
a9:
	b6 = 1
	m.StepsLeft = b - 1
	Fn10852(m, au, a4, a2, a3, b6)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == b6 {
		a5 = au
		a6 = a4
		a7 = 2
		goto f
	}
	goto m
G:
	b7 = 0
	fx = m.G1
	if fx == 2 {
		goto ba
	}
	ax = r
	U = 16797562
	a8 = 4571
	a9 = b7
bb:
	fG = m.G1
	if fG == 2 {
		goto bc
	}
	ay = b7
bd:
	fN = m.G1
	b8 = 0
	if base.B2i32(fN == b8)|base.B2i32(ay == b8) != 0 {
		goto be
	}
	az = ax
bf:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(ay == 1) != 0 {
		goto bg
	}
	ba = U
bh:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(ay == 2) != 0 {
		goto bi
	}
n:
	f4 = m.G1
	if f4 == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 5
		goto a
	}
	goto H
ba:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 16
	fB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	fD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = fC
	U = fD
	a8 = fE
	a9 = fF
	goto bb
g:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = bd
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bb
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = a9
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 16
	goto n
bc:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	ay = fM
	goto bd
be:
	b9 = 0
	m.StepsLeft = b - 1
	fO = Fn4345(m, ax, b9, 10)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		bb = ax
		bc = U
		bd = b9
		goto g
	}
	az = fO
	goto bf
bg:
	m.StepsLeft = b - 1
	fR = Fn9885(m, U)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fS = m.G1
	if fS == ca {
		bb = az
		bc = U
		bd = ca
		goto g
	}
	ba = fR
	goto bh
bi:
	cb = 1
	m.StepsLeft = b - 1
	Fn10852(m, az, ba, a8, a9, cb)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cb {
		bb = az
		bc = ba
		bd = 2
		goto g
	}
	goto n
I:
	cc = 0
	f6 = m.G1
	if f6 == 2 {
		goto bj
	}
	aC = r
	V = 16939545
	be = 4572
	bf = cc
bk:
	gf = m.G1
	if gf == 2 {
		goto bl
	}
	aD = cc
bm:
	gm = m.G1
	cd = 0
	if base.B2i32(gm == cd)|base.B2i32(aD == cd) != 0 {
		goto bn
	}
	aE = aC
bo:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(aD == 1) != 0 {
		goto bp
	}
	bg = V
bq:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aD == 2) != 0 {
		goto br
	}
o:
	gE = m.G1
	if gE == 1 {
		e = w
		f = z
		g = A
		h = c
		i = B
		j = C
		k = D
		l = E
		n = F
		o = G
		p = 6
		goto a
	}
	goto J
bj:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aB)))
	gc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = gb
	V = gc
	be = gd
	bf = ge
	goto bk
h:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = bj
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bf
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 16
	goto o
bl:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	aD = gl
	goto bm
bn:
	ce = 0
	m.StepsLeft = b - 1
	gn = Fn4345(m, aC, ce, 10)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		bh = aC
		bi = V
		bj = ce
		goto h
	}
	aE = gn
	goto bo
bp:
	m.StepsLeft = b - 1
	gr = Fn9885(m, V)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gs = m.G1
	if gs == cf {
		bh = aE
		bi = V
		bj = cf
		goto h
	}
	bg = gr
	goto bq
br:
	cg = 1
	m.StepsLeft = b - 1
	Fn10852(m, aE, bg, be, bf, cg)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cg {
		bh = aE
		bi = bg
		bj = 2
		goto h
	}
	goto o
K:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = 0
	cj = base.B2i32(ch&8192 == ci)
	if cj == ci {
		goto bs
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bk = gG
bt:
	bl = base.B2i32(bk <= 0)
	ck = cj
	x = bk
	goto L
bs:
	bk = int32(uint32(ch)>>15) & 127
	goto bt
M:
	if bl != 0 {
		goto i
	}
	cl = 0
	cm = cl
	cn = cl
	H = c + 12
	I = c + 20
	goto N
P:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gJ&32 != 0 {
		goto bu
	}
	gK = *(*int32)(unsafe.Add(a, uint32(I)))
	cq = gK
bv:
	cr = cq + y
	gL = *(*int32)(unsafe.Add(a, uint32(cr)))
	L = gL
	bo = cr
	goto Q
bu:
	cq = H
	goto bv
R:
	m.StepsLeft = b - 1
	gN = Fn9874(m, L)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		e = s
		f = L
		g = bo
		h = c
		i = y
		j = bm
		k = x
		l = H
		n = I
		o = bn
		p = 7
		goto a
	}
	N = gN
	goto S
T:
	aG = s
	J = base.B2i32(0 <= s+1073741824)
	goto U
V:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 8) != 0 {
		goto bw
	}
	bu = aG
bx:
	ho = m.G1
	if ho != 0 {
		goto by
	}
	cC = bu >> 1
bz:
	K = cC
	goto W
bw:
	bp = 0
	gS = m.G1
	if gS == 2 {
		goto bA
	}
	W = s
	ct = bp
	cu = bp
bB:
	g0 = m.G1
	if g0 == 2 {
		goto bC
	}
	cv = bp
bD:
	g7 = m.G1
	if g7 == 0 {
		goto bE
	}
	aH = ct
	aI = cu
bF:
	g9 = m.G1
	cx = 0
	if base.B2i32(g9 == cx)|base.B2i32(cv == cx) != 0 {
		goto bG
	}
	O = aH
bH:
	hc = m.G1
	if hc == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hn = m.G1
	if hn == 1 {
		e = s
		f = L
		g = aG
		h = c
		i = y
		j = N
		k = x
		l = H
		n = I
		o = J
		p = 8
		goto a
	}
	bu = cB
	goto bx
bA:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 12
	gW = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bq)))
	gY = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	W = gX
	ct = gY
	cu = gZ
	goto bB
bJ:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = W
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aI
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	cB = 0
	goto p
bC:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	cv = g6
	goto bD
bE:
	cw = W >> 31
	g8 = *(*int32)(unsafe.Add(a, _consts[45]))
	aH = g8
	aI = cw ^ W - cw
	goto bF
bG:
	br = 1
	m.StepsLeft = b - 1
	ha = Fn4117(m, aH, br, br)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == br {
		goto bJ
	}
	O = ha
	goto bH
bI:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if bs&16384 != 0 {
		goto bK
	}
	hd = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = aI
	cz = bs
	cA = 1
bL:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = cA
	if W < 0 {
		goto bM
	}
bN:
	cB = O
	goto p
bK:
	cy = bs&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	cz = cy
	cA = aI
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(O))) = cz & -8193
	goto bN
by:
	cC = bu
	goto bz
X:
	m.StepsLeft = b - 1
	hq = Fn9874(m, L)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		e = s
		f = L
		g = K
		h = c
		i = y
		j = N
		k = x
		l = H
		n = I
		o = J
		p = 9
		goto a
	}
	X = hq
	goto Y
Z:
	cD = 0
	ht = m.G1
	if ht == 2 {
		goto bO
	}
	bv = r
	bw = X
	bx = 3
	by = 1
	cE = cD
bP:
	hD = m.G1
	if hD == 2 {
		goto bQ
	}
	cF = cD
bR:
	hK = m.G1
	if hK == 0 {
		goto bS
	}
	bz = bx
	bA = cE
bT:
	hM = m.G1
	cG = 0
	if base.B2i32(hM == cG)|base.B2i32(cF == cG) != 0 {
		goto bU
	}
bV:
	hO = m.G1
	if hO == 0 {
		goto bW
	}
q:
	hY = m.G1
	if hY == 1 {
		e = s
		f = X
		g = K
		h = c
		i = y
		j = N
		k = x
		l = H
		n = I
		o = J
		p = 10
		goto a
	}
	goto aa
bO:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 20
	hx = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(Y)))
	hz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bv = hy
	bw = hz
	bx = hA
	by = hB
	cE = hC
	goto bP
bX:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bA
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 20
	goto q
bQ:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	cF = hJ
	goto bR
bS:
	hL = m.G0
	Z = hL - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bx
	bz = Z + 8
	bA = Z
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn10853(m, bv, bw, 9, bz, by)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto bX
	}
	goto bV
bW:
	m.G0 = bA + 16
	goto q
ab:
	m.StepsLeft = b - 1
	h0 = Fn9870(m, N)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		e = s
		f = X
		g = K
		h = c
		i = y
		j = N
		k = x
		l = H
		n = I
		o = J
		p = 11
		goto a
	}
	P = h0
	goto ac
ad:
	h3 = base.B2i32(P&1 == 0)
	if P&1 == 0 {
		goto bY
	}
	cH = P<<8 | 14
bZ:
	aJ = cH
	aK = h3
	goto ae
bY:
	m.StepsLeft = b - 1
	h4 = Fn9892(m, P)
	a = m.M
	b = m.StepsLeft
	cH = h4
	goto bZ
af:
	m.StepsLeft = b - 1
	h6 = Fn9874(m, aJ)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		e = s
		f = aJ
		g = K
		h = c
		i = y
		j = aK
		k = x
		l = H
		n = I
		o = J
		p = 12
		goto a
	}
	aL = h6
	goto ag
ah:
	cI = 0
	h9 = m.G1
	if h9 == 2 {
		goto b0
	}
	bB = r
	bC = aL
	bD = 4
	bE = 1
	cJ = cI
b1:
	ik = m.G1
	if ik == 2 {
		goto b2
	}
	cK = cI
b3:
	ir = m.G1
	if ir == 0 {
		goto b4
	}
	bF = bD
	bG = cJ
b5:
	it = m.G1
	cL = 0
	if base.B2i32(it == cL)|base.B2i32(cK == cL) != 0 {
		goto b6
	}
b7:
	iv = m.G1
	if iv == 0 {
		goto b8
	}
r:
	iF = m.G1
	if iF == 1 {
		e = s
		f = aL
		g = K
		h = c
		i = y
		j = aK
		k = x
		l = H
		n = I
		o = J
		p = 13
		goto a
	}
	goto ai
b0:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(ab)))
	ig = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bB = ie
	bC = ig
	bD = ih
	bE = ii
	cJ = ij
	goto b1
b9:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bG
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 20
	goto r
b2:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	cK = iq
	goto b3
b4:
	is = m.G0
	ac = is - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bD
	bF = ac + 8
	bG = ac
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn10853(m, bB, bC, 9, bF, bE)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto b9
	}
	goto b7
b8:
	m.G0 = bG + 16
	goto r
aj:
	bH = s + 1
	iH = base.B2i32(x != bH)
	if x != bH {
		s = bH
		co = aL
		cp = iH
		y = y + 4
		bm = aK
		bn = J
		goto O
	}
	goto i
ak:
	m.StepsLeft = b
	return r
}
func Fn10354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b4, b5, b6, b7, b8, q, b9, ca, cb, cc, cd, ce, cf, cg, a0 int32
	var d, ag, a1, y, ah, f, g, ch, ci, cj, ck, cl, cm, cn, e, co int32
	var cp, a2, c, F, cq, aA, aB, G, ai, cr, a3, aC, cs, a4, ct, cu int32
	var H, cv, cw, cx, cy, cz, I, cA, cB, cC, cD, cE, r, J, K, a5 int32
	var a6, cF, cG, cH, cI, cJ, cK, cL, aj, cM, cN, a7, D, L, cO, cP int32
	var a8, a9, aD, N, O, cQ, ak, aE, aF, cR, ba, cS, cT, bb, cU, bc int32
	var cV, al, cW, P, Q, R, cX, bd, cY, cZ, be, bf, bg, c0, c1, c2 int32
	var aG, c3, c4, c5, aH, aI, aJ, aK, c6, c7, c8, c9, da, db, S, dc int32
	var dd, de, bh, bi, df, s, dg, bj, dh, bk, am, an, di, aL, dj, dk int32
	var dl, dm, dn, ao, do, dp, dq, dr, aM, T, bl, bm, ds, dt, du, dv int32
	var dw, dx, dy, bn, dz, dA, aN, dB, ap, aO, aq, dC, bo, dD, dE, aP int32
	var dF, bp, bq, dG, dH, dI, dJ, dK, dL, ar, dM, dN, dO, br, dP, as int32
	var dQ, dR, z, U, dS, dT, bs, dU, dV, dW, dX, dY, aQ, dZ, bt, d0 int32
	var d1, d2, d3, d4, d5, d6, bu, d7, bv, d8, at, d9, bw, bx, ea, eb int32
	var t, ec, by, bz, bA, ed, bB, ee, ef, eg, eh, ei, ej, ek, aR, el int32
	var em, en, aS, eo, aT, ep, bC, eq, V, W, A, er, es, et, au, av int32
	var aw, eu, ev, ew, bD, ax, ay, ex, bE, w, X, ey, ez, eA, eB, eC int32
	var bF, bG, eD, eE, eF, eG, Y, Z, aa, ab, ac, eH, eI, eJ, bH, bI int32
	var bJ, bK, bL, eK, eL, aU, eM, eN, eO, eP, eQ, eR, bM, eS, eT, az int32
	var aV, eU, eV, eW, eX, eY, eZ, e0, aW, e1, bN, e2, e3, aX, e4, bO int32
	var e5, e6, bP, bQ, e7, e8, e9, fa, fb, fc, bR, fd, fe, ff, fg, fh int32
	var h, i, j, k, l, n, o, fi, fj, fk, fl, fm, fn, u, fo, fp int32
	var fq int32
	var fr, v, bS, bT, bU, fs, bV, ad, ft, fu, B, bW, bX, x, bY, bZ int64
	var ae, b0, fv, fw, b1, aY, aZ, fx, b2, E, af, b3, p int64
	_ = eE
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	a0 = l0
	d = l1
	ag = l2
	a1 = C
	v = 0
	y = C
	ah = C
	f = C
	g = C
k:
	ch = m.G1
	if ch == 2 {
		goto l
	}
	e = C
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	c = a0
	F = a1
o:
	cq = m.G1
	if cq == 0 {
		goto p
	}
	G = F
	ai = ah
q:
	cr = m.G1
	if G != 0 {
		goto r
	}
	a3 = 1
s:
	aC = 0
	cs = m.G1
	if base.B2i32(cs == aC)|base.B2i32(e == aC) != 0 {
		goto t
	}
	a4 = aC
u:
	if a4 != 0 {
		goto v
	}
w:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	s = ai
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	am = G
	an = y
A:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	as = am
C:
	dQ = m.G1
	if dQ == 0 {
		goto D
	}
	z = as
	ad = v
	U = an
E:
	dS = m.G1
	if dS|U != 0 {
		goto F
	}
	bZ = 1
	bC = U
	ae = ad<<(uint(bZ)%64) | bZ
G:
	eq = m.G1
	if eq == 0 {
		goto H
	}
	V = bC
	W = f
	A = g
I:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	et = m.G1
	if et == 0 {
		goto L
	}
	au = z
	aZ = ae
	av = V
	aw = W
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	ew = m.G1
	if ew != 0 {
		goto P
	}
	fx = *(*int64)(unsafe.Add(a, uint32(c)+72))
	b2 = fx
Q:
	bD = au
	ax = av
	ay = aw
	E = b2
R:
	ex = m.G1
	if ex == 0 {
		goto S
	}
	w = bD
	X = s
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
V:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
b:
	eB = m.G1
	eC = m.G1
	if eC != 0 {
		goto X
	}
	bF = base.B2i32(ag == 2)
Y:
	if bF != 0 {
		goto Z
	}
	bG = 1
aa:
	if bG != 0 {
		goto ab
	}
ac:
	eG = m.G1
	if eG == 0 {
		goto ad
	}
	Y = w
	af = E
	Z = ax
	aa = X
	ab = ay
	ac = A
c:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
af:
	eJ = m.G1
	if eJ == 0 {
		goto ag
	}
	bH = Y
	b3 = af
	bI = Z
	bJ = aa
	bK = ab
	bL = ac
ah:
	eK = m.G1
	if eK == 0 {
		goto ai
	}
	aU = c
aj:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
al:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 40
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fr = *(*int64)(unsafe.Add(a, uint32(q)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = b9
	d = cg
	ag = ca
	a1 = cb
	v = fr
	y = cc
	ah = cd
	f = ce
	g = cf
	goto k
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = o
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = n
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 40
	m.StepsLeft = b
	return 0
l:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	e = cn
	goto m
n:
	cp = m.G0
	a2 = cp - 80
	m.G0 = a2
	c = a2
	F = base.B2i32(d == 0)
	goto o
p:
	if F != 0 {
		Y = F
		af = v
		Z = y
		aa = ah
		ab = f
		ac = g
		goto c
	}
	if d&3 != 0 {
		Y = F
		af = v
		Z = y
		aa = ah
		ab = f
		ac = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = aA & 2048
	if aB != 0 {
		Y = aA
		af = v
		Z = y
		aa = aB
		ab = f
		ac = g
		goto c
	}
	G = base.B2i32(aA&16415 != 16389)
	ai = aB
	goto q
r:
	a3 = cr
	goto s
t:
	a4 = a3
	goto u
v:
	m.StepsLeft = b - 1
	Fn9456(m, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = c
		i = G
		p = v
		j = y
		k = ai
		l = f
		n = g
		o = 0
		goto a
	}
	goto w
x:
	H = 0
	cv = m.G1
	if cv == 2 {
		goto an
	}
	r = d
	J = H
	K = H
	a5 = H
	a6 = H
ao:
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	aj = H
aq:
	cM = m.G1
	if cM == 0 {
		goto ar
	}
	D = a5
	L = a6
as:
	cO = m.G1
	if cO == 0 {
		goto at
	}
	aD = J
	N = K
	O = D
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
	aF = aD
aw:
	cR = m.G1
	ba = 0
	if base.B2i32(cR == ba)|base.B2i32(aj == ba) != 0 {
		goto ax
	}
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
	bb = aF
aA:
	cU = m.G1
	if cU == 0 {
		goto aB
	}
	P = bb
	Q = N
	R = O
d:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(aj == 1) != 0 {
		goto aC
	}
aD:
	cZ = m.G1
	if cZ == 0 {
		goto aE
	}
	be = P
	bf = Q
	bg = R
aF:
	c0 = m.G1
	if c0 == 0 {
		goto aG
	}
	aG = be
aH:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(aj == 2) != 0 {
		goto aI
	}
aJ:
	c5 = m.G1
	if c5 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	df = m.G1
	if df == bi {
		h = c
		i = G
		p = v
		j = y
		k = ai
		l = f
		n = g
		o = bi
		goto a
	}
	s = bh
	goto y
an:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+16))
	r = cA
	J = cB
	K = cE
	a5 = cC
	a6 = cD
	goto ao
e:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aK
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aI
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	bh = 0
	goto g
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aj = cL
	goto aq
ar:
	cN = m.G0
	a7 = cN - 16
	m.G0 = a7
	D = base.B2i32(r == 0)
	L = a7
	goto as
at:
	if D != 0 {
		P = J
		Q = K
		R = D
		goto d
	}
	if r&3 != 0 {
		P = J
		Q = K
		R = D
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if cP&31 != 12 {
		P = J
		Q = K
		R = D
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	a9 = a8 & -2
	aD = a9
	N = a8
	O = a9
	goto au
av:
	ak = aD
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 19477488 {
		bb = ak
		goto aA
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aE != 0 {
		ak = aE
		goto aL
	}
	aF = aE
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5019(m, O, 19477488)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aH = aF
		aI = N
		aJ = O
		aK = 0
		goto e
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bc = r + 20
	if N&1 == 0 {
		goto aM
	}
	al = bc
aN:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(al+28))))
	if cW&14336 != 6144 {
		be = al
		bf = N
		bg = O
		goto aF
	}
	m.G0 = L + 16
	bh = al
	goto g
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(bc)))
	al = cV
	goto aN
aC:
	m.StepsLeft = b - 1
	Fn5020(m, r, 16878308)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cY = m.G1
	if cY == bd {
		aH = P
		aI = Q
		aJ = R
		aK = bd
		goto e
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	c1 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	c2 = Fn7518(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	aG = c1
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4979(m, aG, 16997290, L)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aH = aG
		aI = bf
		aJ = bg
		aK = 2
		goto e
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bj = s + 28
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	bk = dh & 34815
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(bk)
	am = c + 48
	an = bk
	goto A
B:
	aL = 0
	dj = m.G1
	if dj == 2 {
		goto aO
	}
	aM = 20056516
	T = am
	bl = aL
	bm = aL
aP:
	ds = m.G1
	if ds == 2 {
		goto aQ
	}
	bn = aL
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	ap = aM
	aO = bl
	aq = bm
aT:
	dC = m.G1
	bo = 0
	if base.B2i32(dC == bo)|base.B2i32(bn == bo) != 0 {
		goto aU
	}
	aP = ap
aV:
	dF = m.G1
	if dF == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		h = c
		i = am
		p = v
		j = an
		k = s
		l = f
		n = g
		o = 2
		goto a
	}
	as = br
	goto C
aO:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aM = do
	T = dp
	bl = dr
	bm = dq
	goto aP
aX:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aO
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	br = 0
	goto h
aQ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bn = dy
	goto aR
aS:
	dA = m.G0
	aN = dA - 16
	m.G0 = aN
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	ap = dB
	aO = aN + 8
	aq = aN
	goto aT
aU:
	m.StepsLeft = b - 1
	dD = Fn12389(m, ap, 1, aO)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aX
	}
	aP = dD
	goto aV
aW:
	if aP != 0 {
		goto aY
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bp
	bS = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	bT = 1000000000
	bU = base.I64_div_u_s(bS, bT)
	*(*int64)(unsafe.Add(a, uint32(T))) = bU
	fs = bS - bU*bT
	*(*uint32)(unsafe.Add(a, uint32(T)+8)) = uint32(fs)
	bq = bp
aZ:
	m.G0 = aq + 16
	br = bq
	goto h
aY:
	*(*int32)(unsafe.Add(a, _consts[20])) = aP
	bq = -1
	goto aZ
D:
	if as == -1 {
		bH = as
		b3 = v
		bI = an
		bJ = s
		bK = f
		bL = g
		goto ah
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = dR
	ad = bV
	U = base.B2i32(bV - -4611686018427387904 < 0)
	goto E
F:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 3) != 0 {
		goto a0
	}
	aT = U
a1:
	ep = m.G1
	if ep != 0 {
		goto a2
	}
	bY = base.I64_extend_i32_u(aT)
a3:
	bC = aT
	ae = bY
	goto G
a0:
	bs = 0
	dU = m.G1
	if dU == 2 {
		goto a4
	}
	B = ad
	bt = bs
	bW = 0
a5:
	d0 = m.G1
	if d0 == 2 {
		goto a6
	}
	bu = bs
a7:
	d7 = m.G1
	if d7 == 0 {
		goto a8
	}
	at = bt
	x = bW
a9:
	d9 = m.G1
	bw = 0
	if base.B2i32(d9 == bw)|base.B2i32(bu == bw) != 0 {
		goto ba
	}
	t = at
bb:
	ec = m.G1
	if ec == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eo = m.G1
	if eo == 1 {
		h = c
		i = z
		p = ad
		j = U
		k = s
		l = f
		n = g
		o = 3
		goto a
	}
	aT = aS
	goto a1
a4:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aQ)))
	fu = *(*int64)(unsafe.Add(a, uint32(aQ)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	B = ft
	bt = dZ
	bW = fu
	goto a5
bd:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = B
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = x
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	aS = 0
	goto f
a6:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bu = d6
	goto a7
a8:
	if !(uint64(B+1073741824) <= 2147483647) {
		bX = B >> 63
		d8 = *(*int32)(unsafe.Add(a, _consts[45]))
		at = d8
		x = bX ^ B - bX
		goto a9
	}
	bv = 1
	aS = base.I32_wrap_i64(B)<<(uint(bv)%32) | bv
	goto f
ba:
	bx = 1
	m.StepsLeft = b - 1
	ea = Fn4117(m, at, 2, bx)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bx {
		goto bd
	}
	t = ea
	goto bb
bc:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if by&16384 != 0 {
		goto be
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int64)(unsafe.Add(a, uint32(ed))) = x
	if 4294967296 <= uint64(x) {
		goto bf
	}
	bB = base.B2i32(base.I32_wrap_i64(x) != 0)
bg:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bB
bh:
	if B < 0 {
		goto bi
	}
bj:
	aS = t
	goto f
be:
	*(*int64)(unsafe.Add(a, uint32(t+12))) = x
	if base.I32_wrap_i64(x) != 0 {
		goto bk
	}
	bz = 0
bl:
	if 4294967296 <= uint64(x) {
		goto bm
	}
	bA = bz
bn:
	*(*int32)(unsafe.Add(a, uint32(t))) = by&-16744449 | bA
	goto bh
bk:
	bz = 32768
	goto bl
bm:
	bA = 65536
	goto bn
bf:
	bB = 2
	goto bg
bi:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ee & -8193
	goto bj
a2:
	bY = ad
	goto a3
H:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
	b0 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b0
	V = c + 40
	W = c + 32
	A = c + 24
	goto I
J:
	m.StepsLeft = b - 1
	Fn10256(m, V, W, A)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		h = c
		i = z
		p = ae
		j = V
		k = s
		l = W
		n = A
		o = 4
		goto a
	}
	goto K
L:
	if z != 0 {
		fw = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fw
		b1 = 1
		aY = base.I64_extend_i32_s(z)<<(uint(b1)%64) | b1
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = aY
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
		au = c + 72
		aZ = aY
		av = c + 16
		aw = c + 8
		goto M
	}
	fv = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bD = z
	ax = V
	ay = W
	E = fv
	goto R
N:
	m.StepsLeft = b - 1
	Fn10257(m, au, av, aw)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		h = c
		i = au
		p = aZ
		j = av
		k = s
		l = aw
		n = A
		o = 5
		goto a
	}
	goto O
P:
	b2 = aZ
	goto Q
S:
	*(*int64)(unsafe.Add(a, uint32(s))) = E
	bE = base.I32_wrap_i64(E)
	w = bE
	X = bE & 1
	goto T
U:
	if X != 0 {
		goto b
	}
	if w == 0 {
		goto b
	}
	if w&2 != 0 {
		goto b
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5546(m, d, w)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = c
		i = w
		p = E
		j = ax
		k = X
		l = ay
		n = A
		o = 6
		goto a
	}
	goto b
X:
	bF = w
	goto Y
Z:
	bG = eB
	goto aa
ab:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 7) != 0 {
		goto bo
	}
bp:
	goto ac
bo:
	m.StepsLeft = b - 1
	eE = Fn10341(m, d, ag)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = c
		i = w
		p = E
		j = ax
		k = X
		l = ay
		n = A
		o = 7
		goto a
	}
	goto bp
ad:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
ae:
	m.StepsLeft = b - 1
	Fn5120(m, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		h = c
		i = Y
		p = af
		j = Z
		k = aa
		l = ab
		n = ac
		o = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eL = *(*int32)(unsafe.Add(a, _consts[20]))
	aU = eL
	goto aj
ak:
	eN = m.G1
	if eN == 2 {
		goto bq
	}
	az = aU
	aV = 16878060
br:
	eU = m.G1
	if eU == 2 {
		goto bs
	}
	aW = 0
bt:
	e1 = m.G1
	bN = 0
	if base.B2i32(e1 == bN)|base.B2i32(aW == bN) != 0 {
		goto bu
	}
	aX = az
bv:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aW == 1) != 0 {
		goto bw
	}
bx:
	e6 = m.G1
	if e6 == 0 {
		goto by
	}
bz:
	fg = m.G1
	if fg == 1 {
		h = aU
		i = bH
		p = b3
		j = bI
		k = bJ
		l = bK
		n = bL
		o = 9
		goto a
	}
	goto al
bq:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bM)))
	eT = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	az = eS
	aV = eT
	goto br
i:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bQ
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aV
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	goto bz
bs:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aW = e0
	goto bt
bu:
	m.StepsLeft = b - 1
	e2 = Fn5105(m, az, aV)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bP = az
		bQ = 0
		goto i
	}
	aX = e2
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5150(m, aX)
	a = m.M
	b = m.StepsLeft
	bO = 1
	e5 = m.G1
	if e5 == bO {
		bP = aX
		bQ = bO
		goto i
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cI = *(*int32)(unsafe.Add(a, _consts[95]))
	Y = cI
	Z = a3
	goto au
av:
	if Y == 0 {
		goto aB
	}
	cK = *(*int32)(unsafe.Add(a, _consts[96]))
	if cK == 0 {
		aE = Y
		goto l
	}
	m.StepsLeft = b - 1
	a4 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a4
	aa = a4
	goto aw
aB:
	aE = 20100960
	goto l
ax:
	m.StepsLeft = b - 1
	cM = Fn11085(m, aa)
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
	c6 = Fn9322(m, A, ac, B)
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
	bj = *(*int32)(unsafe.Add(a, _consts[49]))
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
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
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
	E = *(*int32)(unsafe.Add(a, _consts[98]))
	ak = E + D&524287*20
	bn = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bn == 0 {
		goto s
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if uint32(ds) < 10 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, _consts[99]))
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
	dh = *(*int32)(unsafe.Add(a, _consts[49]))
	if dh != 0 {
		l = k
		goto b
	}
	di = m.G0
	aK = 16
	aL = di - aK
	m.G0 = aL
	m.StepsLeft = b - 1
	bh = Fn11031(m)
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
	bk = Fn11031(m)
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
	dB = Fn10567(m, d)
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
	d1 = Fn10567(m, e)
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
	d5 = Fn9322(m, at, ap, au)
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
	ec = Fn9244(m, bT, ap, I+11)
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
	eq = Fn10580(m, L, o, 10)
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
func Fn10783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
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
	bB = Fn10741(m, h, u, T, aB)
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
	bF = Fn7993(m, v)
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
	bY = Fn9968(m, ad, 0)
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
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	ao = aV
	goto W
X:
	aX = 1
	m.StepsLeft = e - 1
	Fn10730(m, ao, aX)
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
func Fn10790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cE, cF, cG, cH, cI, e, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, f, d, c, Y, Z, bv, aa, bw, bx, aI, ab, cU, cV, cW int32
	var cX, cY, cZ, c0, h, c1, by, bz, ac, F, ad, ae, c2, bA, c3, af int32
	var bB, bC, bD, bE, i, bF, j, bG, bH, k, q, c4, c5, bI, c6, bJ int32
	var c7, l, P, c8, c9, ag, da, bK, db, dc, ah, dd, bL, bM, bN, de int32
	var ai, df, aj, dg, dh, di, dj, dk, r, dl, dm, dn, do, dp, dq, dr int32
	var ds, G, n, Q, ak, al, aJ, bO, aK, dt, du, dv, dw, dx, dy, dz int32
	var am, dA, bP, R, dB, an, dC, bQ, bR, bS, dD, dE, S, dF, dG, bT int32
	var bU, dH, dI, bV, dJ, aL, dK, aM, dL, bW, dM, dN, bX, dO, aN, aO int32
	var aP, dP, dQ, dR, dS, dT, dU, s, dV, dW, dX, aQ, bY, dY, bZ, T int32
	var b0, dZ, ao, b1, aR, aS, aT, aU, d0, H, I, J, K, L, N, d1 int32
	var d2, d3, ap, d4, d5, d6, aq, d7, b2, b3, b4, d8, ar, d9, as, ea int32
	var eb, ec, ed, ee, t, ef, eg, eh, ei, ej, ek, el, em, O, o, U int32
	var at, au, aV, b5, aW, en, eo, ep, eq, er, es, et, av, eu, b6, V int32
	var ev, aw, ew, b7, b8, b9, ex, ey, W, ez, eA, ca, cb, eB, eC, cc int32
	var eD, aX, eE, aY, eF, cd, eG, eH, ce, eI, aZ, a0, a1, eJ, eK, eL int32
	var eM, eN, eO, u, eP, eQ, eR, a2, eS, cf, cg, a3, eT, ch, ax, ay int32
	var X, az, aA, aB, aC, aD, eU, a4, a5, a6, a7, a8, a9, ba, bb, eV int32
	var eW, aE, eX, eY, eZ, bc, bd, be, bf, bg, bh, bi, bj, bk, e0, ci int32
	var e1, e2, e3, e4, e5, cj, e6, e7, bl, aF, e8, e9, fa, fb, fc, fd int32
	var fe, ck, ff, fg, cl, fh, cm, fi, fj, fk, fl, fm, fn, fo, fp, cn int32
	var fq, fr, fs, ft, fu, co, bm, bn, bo, bp, bq, br, bs, bt, fv, fw int32
	var aG, fx, fy, fz, cp, cq, cr, cs, ct, cu, cv, cw, cx, fA, cy, fB int32
	var fC, fD, fE, fF, cz, fG, fH, bu, aH, fI, fJ, fK, fL, fM, fN, fO int32
	var cA, fP, fQ, cB, fR, cC, fS, fT, fU, fV, fW, fX, fY, fZ, cD, f0 int32
	var f1, f2, f3, f4, v, w, x, y, z, A, B, C, D, E, f5, f6 int32
	var f7, f8, f9, ga, g, gb, gc, gd int32
	p = 0
	cE = m.G1
	if cE == 2 {
		goto k
	}
	f = l0
	d = l1
	c = l2
	Y = l3
	Z = p
	bv = p
	aa = p
	bw = p
	bx = p
	aI = p
	ab = p
l:
	cU = m.G1
	if cU == 2 {
		goto m
	}
	h = p
n:
	c1 = m.G1
	if c1 == 0 {
		goto o
	}
	ac = Y
	F = bv
	ad = bw
	ae = bx
p:
	c2 = m.G1
	if c2 == 0 {
		goto q
	}
	bD = ac
	bE = aa
	i = ad
	bF = aI
	j = ab
r:
	bG = bD
	bH = Z
	k = bE
	q = bF
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	l = bG
	P = bH
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	ag = P
w:
	da = m.G1
	bK = 0
	if base.B2i32(da == bK)|base.B2i32(h == bK) != 0 {
		goto x
	}
	ah = ag
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	bM = ah
A:
	bN = bM
B:
	de = m.G1
	if de != 0 {
		goto C
	}
	ai = F + 8
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	bZ = l
F:
	T = bZ
	b0 = ai
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	aS = b0
	aT = k
	aU = q
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	H = T
	I = aS
	J = aT
	K = i
	L = aU
	N = j
K:
	d1 = m.G1
	if d1 == 0 {
		goto L
	}
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	ap = d
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	aq = ap
Q:
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	b3 = aq
S:
	b4 = b3
T:
	d8 = m.G1
	if d8 != 0 {
		goto U
	}
	ar = F + 12
V:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	cf = c
X:
	cg = ar
	a3 = cf
Y:
	eT = m.G1
	if eT != 0 {
		goto Z
	}
	ch = a3
aa:
	ax = cg
	ay = a3
	X = ch
	az = I
	aA = J
	aB = K
	aC = L
	aD = N
d:
	eU = m.G1
	if eU == 0 {
		goto ab
	}
	a4 = ax
	a5 = ay
	a6 = X
	a7 = az
	a8 = aA
	a9 = aB
	ba = aC
	bb = aD
ac:
	eV = m.G1
	if eV == 0 {
		goto ad
	}
	aE = f
ae:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
ag:
	eZ = m.G1
	if eZ == 0 {
		goto ah
	}
	bc = aE
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
ai:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	fu = m.G1
	if fu == 0 {
		goto al
	}
	co = bc
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
am:
	fv = m.G1
	if fv == 0 {
		goto an
	}
	aG = co
ao:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 6) != 0 {
		goto ap
	}
aq:
	fz = m.G1
	if fz == 0 {
		goto ar
	}
	cp = aG
	cq = bm
	cr = bn
	cs = bo
	ct = bp
	cu = bq
	cv = br
	cw = bs
	cx = bt
as:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 7) != 0 {
		goto at
	}
au:
	f4 = m.G1
	if f4 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 44
	cI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = cJ
	d = cT
	c = cK
	Y = cL
	Z = cM
	bv = cN
	aa = cP
	bw = cO
	bx = cQ
	aI = cR
	ab = cS
	goto l
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = E
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = D
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 44
	m.StepsLeft = b
	return 0
m:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	h = c0
	goto n
o:
	by = m.G0
	bz = by - 16
	m.G0 = bz
	ac = base.B2i32(Y&4 == 0)
	F = bz
	ad = by
	ae = Y & 3
	goto p
q:
	if ac != 0 {
		H = ac
		I = Z
		J = aa
		K = ad
		L = aI
		N = ab
		goto K
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA&8192 != 0 {
		goto aw
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = c3
ax:
	bB = 0
	bC = base.B2i32(bB < af)
	if bC == bB {
		goto ay
	}
	bD = bC
	bE = 0
	i = c + 12
	bF = af
	j = c + 20
	goto r
aw:
	af = int32(uint32(bA)>>15) & 127
	goto ax
ay:
	ax = d
	ay = c
	X = 0
	az = Z
	aA = aa
	aB = ad
	aC = af
	aD = ab
	goto d
t:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bI = c5 & 32
	if bI != 0 {
		goto az
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = c6
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(bJ+k)))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d
	l = c7
	P = bI
	goto u
az:
	bJ = i
	goto aA
v:
	switch ae - 1 {
	case 0:
		T = l
		b0 = P
		goto G
	case 1:
		bN = P
		goto B
	case 2:
	default:
		bc = f
		bd = d
		be = c
		bf = l
		bg = P
		bh = k
		bi = i
		bj = q
		bk = j
		goto ai
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[100]))
	ag = c9
	goto w
x:
	m.StepsLeft = b - 1
	db = Fn7537(m, l, ag)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		v = f
		w = d
		x = c
		y = l
		z = ag
		A = k
		B = i
		C = q
		D = j
		E = 0
		goto a
	}
	ah = db
	goto y
z:
	bL = base.B2i32(ah == 0)
	if ah == 0 {
		a4 = d
		a5 = c
		a6 = l
		a7 = bL
		a8 = k
		a9 = i
		ba = q
		bb = j
		goto ac
	}
	bM = bL
	goto A
C:
	ai = bN
	goto D
E:
	aj = 0
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	G = f
	n = l
	Q = 141
	ak = 1
	al = ai
	aJ = aj
	bO = aj
	aK = aj
aC:
	dt = m.G1
	if dt == 2 {
		goto aD
	}
	am = aj
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	an = bO
aG:
	dC = m.G1
	bQ = 0
	if base.B2i32(dC == bQ)|base.B2i32(am == bQ) != 0 {
		goto aH
	}
	S = an
aI:
	dF = m.G1
	dG = m.G1
	if dG != 0 {
		goto aJ
	}
	bT = base.B2i32(S == 0)
aK:
	if bT != 0 {
		goto aL
	}
	bU = 1
aM:
	if bU != 0 {
		goto aN
	}
	aM = G
aO:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(am == 2) != 0 {
		goto aP
	}
	bX = aM
aQ:
	dO = m.G1
	if dO == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = 1
	dY = m.G1
	if dY == bY {
		v = f
		w = d
		x = c
		y = l
		z = ai
		A = k
		B = i
		C = q
		D = j
		E = bY
		goto a
	}
	bZ = aQ
	goto F
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 32
	dk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	dm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	do = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = dl
	n = ds
	Q = dm
	ak = dn
	al = do
	aJ = dp
	bO = dq
	aK = dr
	goto aC
f:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aP
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aK
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 32
	aQ = 0
	goto e
aD:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	am = dz
	goto aE
aF:
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	R = n + 4
b:
	dB = *(*int32)(unsafe.Add(a, uint32(R)))
	an = dB
	goto aG
i:
	switch n {
	case 0:
		R = 20116836
		goto b
	default:
	case 2:
		goto aS
	case 6:
		goto aT
	}
	if n&1 != 0 {
		goto aU
	}
	bP = 20118364
aV:
	R = bP
	goto b
aT:
	R = 20116832
	goto b
aS:
	R = 20116828
	goto b
aU:
	bP = 20116764
	goto aV
aH:
	bR = 0
	bS = 1
	m.StepsLeft = b - 1
	dD = Fn10786(m, an, Q, bR, bS)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bS {
		aN = G
		aO = an
		aP = bR
		goto f
	}
	S = dD
	goto aI
aJ:
	bT = aK
	goto aK
aL:
	bU = dF
	goto aM
aN:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(am == 1) != 0 {
		goto aW
	}
	aL = G
aX:
	dK = m.G1
	if dK == 0 {
		goto aY
	}
	aM = aL
	goto aO
aW:
	m.StepsLeft = b - 1
	dI = Fn10796(m, G, n, Q, ak, al, S, aJ)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dJ = m.G1
	if dJ == bV {
		aN = G
		aO = S
		aP = bV
		goto f
	}
	aL = dI
	goto aX
aY:
	aQ = aL
	goto e
aP:
	bW = 1
	m.StepsLeft = b - 1
	dM = Fn10805(m, n, Q, ak, al, bW)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bW {
		aN = aM
		aO = S
		aP = 2
		goto f
	}
	bX = dM
	goto aQ
aR:
	aQ = bX
	goto e
H:
	ao = T & -3
	if ao != 0 {
		ax = d
		ay = c
		X = T
		az = ao
		aA = k
		aB = i
		aC = q
		aD = j
		goto d
	}
	b1 = k + 4
	aR = q - 1
	if aR != 0 {
		bG = T
		bH = ao
		k = b1
		q = aR
		goto s
	}
	aS = ao
	aT = b1
	aU = aR
	goto I
J:
	ax = d
	ay = c
	X = 0
	az = aS
	aA = aT
	aB = i
	aC = aU
	aD = j
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = d
	goto M
N:
	switch ae - 1 {
	case 0:
		cg = d
		a3 = c
		goto Y
	case 1:
		b4 = d
		goto T
	case 2:
	default:
		cp = f
		cq = d
		cr = c
		cs = H
		ct = I
		cu = J
		cv = K
		cw = L
		cx = N
		goto as
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[100]))
	ap = d3
	goto O
P:
	m.StepsLeft = b - 1
	d5 = Fn7537(m, c, ap)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		v = f
		w = ap
		x = c
		y = H
		z = I
		A = J
		B = K
		C = L
		D = N
		E = 2
		goto a
	}
	aq = d5
	goto Q
R:
	b2 = base.B2i32(aq == 0)
	if aq == 0 {
		co = f
		bm = b2
		bn = c
		bo = H
		bp = I
		bq = J
		br = K
		bs = L
		bt = N
		goto am
	}
	b3 = b2
	goto S
U:
	ar = b4
	goto V
W:
	as = 0
	ea = m.G1
	if ea == 2 {
		goto aZ
	}
	O = f
	o = c
	U = 141
	at = 1
	au = ar
	aV = as
	b5 = as
	aW = as
a0:
	en = m.G1
	if en == 2 {
		goto a1
	}
	av = as
a2:
	eu = m.G1
	if eu == 0 {
		goto a3
	}
	aw = b5
a4:
	ew = m.G1
	b7 = 0
	if base.B2i32(ew == b7)|base.B2i32(av == b7) != 0 {
		goto a5
	}
	W = aw
a6:
	ez = m.G1
	eA = m.G1
	if eA != 0 {
		goto a7
	}
	ca = base.B2i32(W == 0)
a8:
	if ca != 0 {
		goto a9
	}
	cb = 1
ba:
	if cb != 0 {
		goto bb
	}
	aY = O
bc:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(av == 2) != 0 {
		goto bd
	}
	ce = aY
be:
	eI = m.G1
	if eI == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eS = m.G1
	if eS == 1 {
		v = f
		w = ar
		x = c
		y = H
		z = I
		A = J
		B = K
		C = L
		D = N
		E = 3
		goto a
	}
	cf = a2
	goto X
aZ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 32
	ee = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	eg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+24))
	el = *(*int32)(unsafe.Add(a, uint32(t)+28))
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = ef
	o = em
	U = eg
	at = eh
	au = ei
	aV = ej
	b5 = ek
	aW = el
	goto a0
h:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = a1
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aW
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 32
	a2 = 0
	goto g
a1:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	av = et
	goto a2
a3:
	if o == 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	V = o + 4
c:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	aw = ev
	goto a4
j:
	switch o {
	case 0:
		V = 20116836
		goto c
	default:
	case 2:
		goto bg
	case 6:
		goto bh
	}
	if o&1 != 0 {
		goto bi
	}
	b6 = 20118364
bj:
	V = b6
	goto c
bh:
	V = 20116832
	goto c
bg:
	V = 20116828
	goto c
bi:
	b6 = 20116764
	goto bj
a5:
	b8 = 0
	b9 = 1
	m.StepsLeft = b - 1
	ex = Fn10786(m, aw, U, b8, b9)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == b9 {
		aZ = O
		a0 = aw
		a1 = b8
		goto h
	}
	W = ex
	goto a6
a7:
	ca = aW
	goto a8
a9:
	cb = ez
	goto ba
bb:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(av == 1) != 0 {
		goto bk
	}
	aX = O
bl:
	eE = m.G1
	if eE == 0 {
		goto bm
	}
	aY = aX
	goto bc
bk:
	m.StepsLeft = b - 1
	eC = Fn10796(m, O, o, U, at, au, W, aV)
	a = m.M
	b = m.StepsLeft
	cc = 1
	eD = m.G1
	if eD == cc {
		aZ = O
		a0 = W
		a1 = cc
		goto h
	}
	aX = eC
	goto bl
bm:
	a2 = aX
	goto g
bd:
	cd = 1
	m.StepsLeft = b - 1
	eG = Fn10805(m, o, U, at, au, cd)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == cd {
		aZ = aY
		a0 = W
		a1 = 2
		goto h
	}
	ce = eG
	goto be
bf:
	a2 = ce
	goto g
Z:
	ch = H
	goto aa
ab:
	m.G0 = F + 16
	m.StepsLeft = b
	return X
ad:
	eW = *(*int32)(unsafe.Add(a, _consts[71]))
	aE = eW
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4979(m, aE, 16872620, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		v = aE
		w = a4
		x = a5
		y = a6
		z = a7
		A = a8
		B = a9
		C = ba
		D = bb
		E = 4
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ci = 0
	e1 = m.G1
	if e1 == 2 {
		goto bn
	}
	bl = 16883549
	aF = ci
bo:
	e8 = m.G1
	if e8 == 2 {
		goto bp
	}
	ck = ci
bq:
	ff = m.G1
	if ff == 0 {
		goto br
	}
bs:
	fh = m.G1
	cm = 0
	if base.B2i32(fh == cm)|base.B2i32(ck == cm) != 0 {
		goto bt
	}
bu:
	fj = m.G1
	if fj == 0 {
		goto bv
	}
bw:
	ft = m.G1
	if ft == 1 {
		v = bc
		w = bd
		x = be
		y = bf
		z = bg
		A = bh
		B = bi
		C = bj
		D = bk
		E = 5
		goto a
	}
	goto ak
bn:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 8
	e5 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	bl = e6
	aF = e7
	goto bo
bx:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = bl
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aF
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	goto bw
bp:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ck = fe
	goto bq
br:
	fg = m.G0
	cl = fg - 16
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = aF
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5007(m, bl, aF)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bx
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	fw = *(*int32)(unsafe.Add(a, _consts[71]))
	aG = fw
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, aG, 16872620, 0)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		v = aG
		w = bm
		x = bn
		y = bo
		z = bp
		A = bq
		B = br
		C = bs
		D = bt
		E = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cy = 0
	fB = m.G1
	if fB == 2 {
		goto by
	}
	bu = 16883549
	aH = cy
bz:
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	cA = cy
bB:
	fP = m.G1
	if fP == 0 {
		goto bC
	}
bD:
	fR = m.G1
	cC = 0
	if base.B2i32(fR == cC)|base.B2i32(cA == cC) != 0 {
		goto bE
	}
bF:
	fT = m.G1
	if fT == 0 {
		goto bG
	}
bH:
	f3 = m.G1
	if f3 == 1 {
		v = cp
		w = cq
		x = cr
		y = cs
		z = ct
		A = cu
		B = cv
		C = cw
		D = cx
		E = 7
		goto a
	}
	goto au
by:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(cz)))
	fH = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	bu = fG
	aH = fH
	goto bz
bI:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bu
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = aH
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	goto bH
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cA = fO
	goto bB
bC:
	fQ = m.G0
	cB = fQ - 16
	m.G0 = cB
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = aH
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5007(m, bu, aH)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bI
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11010(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cG, cH, cI, cJ, cK, i, cL, cM, cN, cO, cP, cQ, cR, cS, bj int32
	var bk, bl, aM, bm, W, aN, bn, cT, cU, cV, cW, cX, cY, cZ, o, c0 int32
	var c1, aO, A, X, c2, c3, bo, c4, c5, bp, B, j, bq, br, c6, c7 int32
	var C, bs, bt, bu, bv, Y, Z, aa, ab, ac, aP, ad, ae, af, D, E int32
	var c8, bw, aQ, c9, da, db, dc, dd, bx, de, df, by, aR, dg, dh, di int32
	var dj, dk, dl, dm, aS, dn, do, ag, dp, bz, dq, dr, e, ds, dt, aT int32
	var du, dv, bA, dw, dx, dy, bB, bC, bD, dz, dA, dB, dC, dD, dE, bE int32
	var dF, dG, dH, bF, dI, f, dJ, bG, ah, dK, bH, bI, bJ, bK, ai, g int32
	var aj, dL, bL, bM, ak, al, F, dM, aU, bN, dN, bO, bP, bQ, bR, G int32
	var aV, am, bS, dO, dP, bT, c, an, dQ, dR, dS, dT, dU, bU, ao, aW int32
	var dV, dW, bV, dX, bW, ap, aq, dY, bX, bY, ar, dZ, aX, bZ, b0, b1 int32
	var b2, b3, b4, aY, aZ, as, k, d0, at, au, d1, b5, d2, H, d3, b6 int32
	var a0, a1, a2, d4, b7, b8, b9, p, d5, d6, ca, I, cb, a3, d7, a4 int32
	var d8, d9, ea, av, q, aw, eb, J, ec, ed, ee, ef, eg, r, eh, ei int32
	var ej, ek, el, em, ax, a5, cc, cd, ce, cf, en, eo, ep, eq, er, es int32
	var et, cg, eu, ch, ci, ev, cj, ck, cl, a6, cm, ay, a7, cn, a8, ew int32
	var ex, co, n, a9, ey, ez, eA, eB, eC, cp, ba, bb, eD, cq, cr, eE int32
	var eF, eG, bc, cs, ct, eH, eI, eJ, eK, eL, eM, eN, eO, s, eP, eQ int32
	var eR, az, eS, cu, eT, bd, eU, aA, cv, eV, be, cw, cx, t, u, v int32
	var w, x, y, eW, eX, eY, bf, eZ, bg, e0, e1, e2, e3, e4, bh, e5 int32
	var e6, e7, d, cy, K, e8, e9, fa, fb, fc, fd, fe, L, ff, N, fg int32
	var aB, aC, aD, fh, cz, fi, cA, fj, fk, fl, cB, z, fm, fn, aE, cC int32
	var fo, cD, fp, fq, fr, cE, fs, aF, aG, ft, cF, fu, fv, fw, aH, aI int32
	var fx, fy, fz, aJ, aK, aL, fA, fB, fC, fD, fE, fF, bi, fG, fH, fI int32
	var fJ, fK, O, P, Q, R, S, T, U, V, fL, fM, fN, fO, fP, fQ int32
	var l, fR, fS, fT int32
	_, _ = dv, eE
	h = 0
	cG = m.G1
	if cG == 2 {
		goto m
	}
	bj = l0
	bk = h
	bl = h
	aM = h
	bm = h
	W = h
	aN = h
	bn = h
n:
	cT = m.G1
	if cT == 2 {
		goto o
	}
	o = h
p:
	c0 = m.G1
	if c0 == 0 {
		goto q
	}
	aP = bj
	ad = bk
	ae = bl
	af = aM
	D = bm
	E = bn
r:
	c8 = m.G1
	bw = 0
	if base.B2i32(c8 == bw)|base.B2i32(o == bw) != 0 {
		goto s
	}
	f = aN
t:
	dJ = m.G1
	if dJ == 0 {
		goto u
	}
	ah = aP
v:
	dK = m.G1
	if ah != 0 {
		goto w
	}
	bH = 1
x:
	if bH == 0 {
		t = ah
		u = ad
		v = ae
		w = af
		x = D
		y = W
		goto b
	}
	bI = ah
	bJ = ad
	bK = ae
	ai = af
	g = D
	aj = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto z
	}
	ak = bI
	al = bJ
	F = bK
A:
	dM = m.G1
	if dM == 0 {
		goto B
	}
	bP = ak
	bQ = al
	bR = ai
C:
	G = bP
	aV = bQ
	am = bR
	bS = aj
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto E
	}
	c = aV
	an = bS
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	ao = c
	aW = an
H:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	bW = ao
J:
	ap = bW
	aq = aW
g:
	dY = m.G1
	if dY == 0 {
		goto K
	}
	b1 = G
	b2 = ap
	b3 = am
	b4 = aq
L:
	aY = b1
	aZ = b2
	as = b3
	k = b4
j:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	b7 = aY
	b8 = aZ
	b9 = F
	p = as
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
	ca = b7
P:
	I = ca
	cb = b8
	a3 = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	av = I
	q = cb
	aw = a3
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(o == 2) != 0 {
		goto T
	}
	cu = av
U:
	eT = m.G1
	if eT == 0 {
		goto V
	}
	cw = cu
	cx = aw
W:
	t = cw
	u = q
	v = cx
	w = p
	x = g
	y = k
b:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	bf = t
Y:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
aa:
	fK = m.G1
	if fK == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = cL
	bk = cS
	bl = cM
	aM = cN
	bm = cO
	W = cP
	aN = cR
	bn = cQ
	goto n
a:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = V
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = U
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 32
	m.StepsLeft = b
	return 0
o:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	o = cZ
	goto p
q:
	c1 = m.G0
	aO = c1 - 16
	m.G0 = aO
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = A
	X = *(*int32)(unsafe.Add(a, uint32(A+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(X+44)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	bo = c3 & 128
	if bo == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bp = c5 << 2
	B = c4 + bp
	j = X + 72
	bq = bp
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 0
	c6 = base.B2i32(uint32(B) <= uint32(j-16))
	if uint32(B) <= uint32(j-16) {
		Y = j
		Z = bq
		aa = c6
		ab = B
		ac = br
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(c7)))
	bs = 0
	bt = base.B2i32(C&128 == bs)
	if bt == bs {
		goto ae
	}
	Y = j
	Z = C
	aa = bt
	ab = B
	ac = j - 16
h:
	aP = Y
	ad = Z
	ae = aa
	af = ab
	D = ac
	E = aO
	goto r
ac:
	Y = X
	Z = A
	aa = bo
	ab = aM
	ac = X + 28
	goto h
ae:
	bu = j + 28
	bv = C & 2048
	if bv != 0 {
		j = bu
		bq = C
		goto ad
	}
	Y = bu
	Z = C
	aa = bv
	ab = B
	ac = br
	goto h
s:
	aQ = 0
	c9 = m.G1
	if c9 == 2 {
		goto af
	}
	by = aQ
	aR = aQ
ag:
	dg = m.G1
	if dg == 2 {
		goto ah
	}
	aS = aQ
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	ag = by
ak:
	dp = m.G1
	bz = 0
	if base.B2i32(dp == bz)|base.B2i32(aS == bz) != 0 {
		goto al
	}
	e = ag
am:
	ds = m.G1
	if ds == 0 {
		goto an
	}
	aT = aR
ao:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aS == 1) != 0 {
		goto ap
	}
aq:
	dx = m.G1
	if dx == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G1
	if dI == 1 {
		O = aP
		P = ad
		Q = ae
		R = af
		S = D
		T = W
		U = aN
		V = 0
		goto a
	}
	f = bF
	goto t
af:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bx)))
	df = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = de
	aR = df
	goto ag
l:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bD
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bF = 0
	goto k
ah:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aS = dm
	goto ai
aj:
	do = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = do
	goto ak
al:
	m.StepsLeft = b - 1
	dq = Fn5542(m, ag, 8, 40)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bB = ag
		bC = aR
		bD = 0
		goto l
	}
	e = dq
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dt | 16777216
	aT = e + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	dv = Fn9306(m, aT, 19360304, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dw = m.G1
	if dw == bA {
		bB = e
		bC = aT
		bD = bA
		goto l
	}
	goto aq
ar:
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dy | 32768
	m.StepsLeft = b - 1
	Fn5548(m, e)
	a = m.M
	b = m.StepsLeft
	bF = e
	goto k
u:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = bG
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	ah = base.B2i32(D == bG)
	goto v
w:
	bH = dK
	goto x
z:
	bL = g + 8
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ak = bM
	al = base.B2i32(bM == 0)
	F = bL
	goto A
B:
	if al != 0 {
		aY = ak
		aZ = al
		as = ai
		k = aj
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	dN = base.B2i32(bN == 0)
	if bN == 0 {
		aY = dN
		aZ = aU
		as = ai
		k = aj
		goto j
	}
	bO = 0
	bP = bO
	bQ = aU
	bR = bO
	goto C
E:
	dP = *(*int32)(unsafe.Add(a, uint32(aV+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(dP+G)))
	c = bT
	an = base.B2i32(bT == 0)
	goto F
G:
	if an != 0 {
		ap = c
		aq = an
		goto g
	}
	dR = base.B2i32(base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) == 0)
	if base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) == 0 {
		ap = c
		aq = dR
		goto g
	}
	dS = base.B2i32(uint32(c-3904) < 144)
	if uint32(c-3904) < 144 {
		ap = c
		aq = dS
		goto g
	}
	dT = base.B2i32(c&1 == 0)
	if c&1 == 0 {
		goto as
	}
	bU = c<<8 | 14
at:
	ao = bU
	aW = dT
	goto H
as:
	m.StepsLeft = b - 1
	dU = Fn9892(m, c)
	a = m.M
	b = m.StepsLeft
	bU = dU
	goto at
I:
	m.StepsLeft = b - 1
	dW = Fn5901(m, f, ao, 4992, 0)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dX = m.G1
	if dX == bV {
		O = G
		P = ao
		Q = F
		R = am
		S = g
		T = aW
		U = f
		V = bV
		goto a
	}
	bW = dW
	goto J
K:
	bX = 4
	bY = G + bX
	ar = am + 1
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	aX = *(*int32)(unsafe.Add(a, uint32(dZ+bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	b0 = base.B2i32(uint32(ar) < uint32(bZ))
	if uint32(ar) < uint32(bZ) {
		G = bY
		aV = aX
		am = ar
		bS = b0
		goto D
	}
	b1 = bY
	b2 = aX
	b3 = ar
	b4 = b0
	goto L
M:
	at = g + 16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if d1&2 != 0 {
		t = at
		u = au
		v = F
		w = as
		x = g
		y = k
		goto b
	}
	b5 = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(au-b5)))
	H = d2 & -4
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	b6 = d3 & b5
	if b6 != 0 {
		b7 = at
		b8 = au
		b9 = b6
		p = H
		goto N
	}
	a0 = at
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = a0 + 28
	d4 = base.B2i32(a1 != H)
	if a1 != H {
		a0 = a2
		goto au
	}
	bI = a2
	bJ = a1
	bK = d4
	ai = H
	g = a2 - 44
	aj = k
	goto y
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = d6
	goto P
R:
	a4 = I + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if d9&16 != 0 {
		t = I
		u = a4
		v = a3
		w = p
		x = g
		y = k
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(I+4)))
	av = ea
	q = a4
	aw = E + 8
	goto S
T:
	J = 0
	ec = m.G1
	if ec == 2 {
		goto av
	}
	ax = av
	a5 = aw
	cc = J
	cd = J
	ce = J
	cf = J
aw:
	en = m.G1
	if en == 2 {
		goto ax
	}
	cg = J
ay:
	eu = m.G1
	if eu == 0 {
		goto az
	}
	ck = ax
	cl = cc
	a6 = cd
	cm = cf
aA:
	ay = ck
	a7 = cl
	cn = ce
	a8 = cm
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = m.G1
	if ew == 0 {
		goto aC
	}
	n = a7
	a9 = cn
aD:
	ey = m.G1
	if ey == 0 {
		goto aE
	}
	ba = n
	bb = a9
aF:
	eD = m.G1
	cq = 0
	if base.B2i32(eD == cq)|base.B2i32(cg == cq) != 0 {
		goto aG
	}
c:
	eG = m.G1
	if eG == 0 {
		goto aH
	}
aI:
	eI = m.G1
	if eI == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eS = m.G1
	if eS == 1 {
		O = av
		P = q
		Q = aw
		R = p
		S = g
		T = k
		U = f
		V = 2
		goto a
	}
	cu = az
	goto U
av:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	ei = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(r)+12))
	el = *(*int32)(unsafe.Add(a, uint32(r)+16))
	em = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ax = eh
	a5 = ei
	cc = ej
	cd = em
	ce = ek
	cf = el
	goto aw
aK:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cr
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a6
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	az = 0
	goto d
ax:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cg = et
	goto ay
az:
	if ax == 0 {
		goto aL
	}
	ch = ax + 4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ev = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	if ev == 0 {
		goto aM
	}
	cj = 0
	ck = cj
	cl = ci
	a6 = ch
	cm = cj
	goto aA
aL:
	az = 0
	goto d
aM:
	az = 1
	goto d
aC:
	ex = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	co = *(*int32)(unsafe.Add(a, uint32(ex+ay)))
	n = co
	a9 = base.B2i32(co == 0)
	goto aD
aE:
	if a9 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ez = Fn9904(m, n)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	eA = Fn7987(m, n)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if n&1 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	eC = Fn9892(m, n)
	a = m.M
	b = m.StepsLeft
	cp = eC
aO:
	ba = cp
	bb = eB
	goto aF
aN:
	cp = n<<8 | 14
	goto aO
aG:
	cr = 0
	m.StepsLeft = b - 1
	eE = Fn5901(m, bb, ba, 4992, cr)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aK
	}
	goto c
aH:
	bc = a8 + 1
	cs = *(*int32)(unsafe.Add(a, uint32(a6)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	eH = base.B2i32(uint32(bc) < uint32(ct))
	if uint32(bc) < uint32(ct) {
		ay = ay + 4
		a7 = cs
		cn = eH
		a8 = bc
		goto aB
	}
	goto aI
aJ:
	az = 1
	goto d
V:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	aA = eU & 2
	if aA != 0 {
		t = bd
		u = q
		v = aA
		w = p
		x = g
		y = k
		goto b
	}
	cv = 4
	eV = *(*int32)(unsafe.Add(a, uint32(bd-cv)))
	be = *(*int32)(unsafe.Add(a, uint32(eV&-4+cv)))
	if be != 0 {
		I = be
		cb = q
		a3 = aA
		goto Q
	}
	cw = be
	cx = aA
	goto W
X:
	m.StepsLeft = b - 1
	eX = Fn5941(m, f)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = f
		V = 3
		goto a
	}
	bf = eX
	goto Y
Z:
	bg = 0
	e0 = m.G1
	if e0 == 2 {
		goto aP
	}
	d = f
	cy = bg
	K = bg
aQ:
	e8 = m.G1
	if e8 == 2 {
		goto aR
	}
	L = bg
aS:
	ff = m.G1
	if ff != 0 {
		goto aT
	}
	N = base.B2i32(d == 0)
aU:
	fg = m.G1
	if fg == 0 {
		goto aV
	}
	aC = N
	aD = K
aW:
	fh = m.G1
	if aD != 0 {
		goto aX
	}
	cz = 1
aY:
	if cz != 0 {
		goto aZ
	}
	z = aC
a0:
	fm = m.G1
	fn = m.G1
	if fn != 0 {
		goto a1
	}
	aE = base.B2i32(uint32(z) < 33554432)
a2:
	if aE != 0 {
		goto a3
	}
	cC = 1
a4:
	if cC != 0 {
		goto a5
	}
a6:
	fr = m.G1
	if fr == 0 {
		goto a7
	}
	aF = z
	aG = aE
a8:
	ft = m.G1
	if aG != 0 {
		goto a9
	}
	cF = 1
ba:
	if cF != 0 {
		goto bb
	}
bc:
	fw = m.G1
	if fw == 0 {
		goto e
	}
	aH = aF
	aI = aG
i:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(L == 3) != 0 {
		goto bd
	}
be:
	fz = m.G1
	if fz == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fJ = m.G1
	if fJ == 1 {
		O = bf
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = f
		V = 4
		goto a
	}
	goto aa
aP:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 12
	e4 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	d = e5
	cy = e6
	K = e7
	goto aQ
f:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = aL
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aK
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	goto e
aR:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	L = fe
	goto aS
aT:
	N = cy
	goto aU
aV:
	if N != 0 {
		aH = N
		aI = K
		goto i
	}
	if d&3 != 0 {
		aH = N
		aI = K
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB&2048 != 0 {
		aH = aB
		aI = K
		goto i
	}
	aC = aB
	aD = base.B2i32(aB&16415 != 16389)
	goto aW
aX:
	cz = fh
	goto aY
aZ:
	fi = m.G1
	cA = 0
	if base.B2i32(fi == cA)|base.B2i32(L == cA) != 0 {
		goto bg
	}
bh:
	fk = m.G1
	if fk != 0 {
		goto bi
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = fl
bj:
	z = cB
	goto a0
bg:
	m.StepsLeft = b - 1
	Fn9456(m, d)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		aJ = aC
		aK = aD
		aL = 0
		goto f
	}
	goto bh
bi:
	cB = aC
	goto bj
a1:
	aE = aD
	goto a2
a3:
	cC = fm
	goto a4
a5:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(L == 1) != 0 {
		goto bk
	}
bl:
	fq = m.G1
	if fq == 0 {
		goto e
	}
	goto a6
bk:
	m.StepsLeft = b - 1
	Fn5884(m, d, 2850, 0)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fp = m.G1
	if fp == cD {
		aJ = z
		aK = aE
		aL = cD
		goto f
	}
	goto bl
a7:
	if z&32768 != 0 {
		cE = d + 16
		m.StepsLeft = b - 1
		Fn9317(m, cE)
		a = m.M
		b = m.StepsLeft
		fs = *(*int32)(unsafe.Add(a, uint32(d)))
		aF = cE
		aG = base.B2i32(fs&-33521664 != 32768)
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z & 16809983
	goto e
a9:
	cF = ft
	goto ba
bb:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(L == 2) != 0 {
		goto bm
	}
bn:
	goto bc
bm:
	m.StepsLeft = b - 1
	Fn9360(m, aF)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		aJ = aF
		aK = aG
		aL = 2
		goto f
	}
	goto bn
bd:
	m.StepsLeft = b - 1
	Fn5120(m, d)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		aJ = aH
		aK = aI
		aL = 3
		goto f
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = E + 16
	m.StepsLeft = b
	return bf
}
func Fn11083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bc, bd, be, bf, bg, c, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, h, T, U, V, y, W, av, G, aw, ax, ay int32
	var z, A, X, bv, bw, bx, by, bz, bA, bB, j, bC, bD, Y, Z, az int32
	var bE, aa, o, k, ab, bF, aA, ac, ad, bG, bH, bI, bJ, bK, B, bL int32
	var bM, bN, bO, bP, bQ, H, ae, af, ag, ah, ai, bR, bS, bT, bU, bV int32
	var bW, bX, bY, aB, aj, bZ, b0, aC, b1, b2, b3, b4, b5, b6, b7, C int32
	var b8, b9, ca, aD, cb, l, cc, cd, f, ce, aE, cf, cg, ch, ci, cj int32
	var ak, ck, cl, cm, al, am, an, cn, co, cp, cq, cr, cs, ct, aF, cu int32
	var I, cv, aG, cw, cx, aH, cy, cz, cA, cB, cC, cD, cE, ao, cF, cG int32
	var cH, aI, aJ, cI, e, cJ, J, cK, ap, K, cL, cM, cN, aK, cO, aL int32
	var aM, aq, ar, cP, cQ, aN, cR, aO, L, N, cS, aP, cT, as, cU, cV int32
	var aQ, O, cW, aR, aS, aT, aU, aV, i, D, n, E, F, cX, aW, aX int32
	var aY, aZ, at, cY, cZ, c0, P, c1, c2, c3, c4, Q, R, c5, c6, S int32
	var c7, c8, c9, a0, da, a1, a2, a3, db, a4, dc, dd, de, df, dg, dh int32
	var di, a5, dj, dk, dl, dm, dn, do, dp, a6, dq, dr, a7, a8, au, ds int32
	var a9, ba, dt, du, dv, dw, dx, dy, dz, bb, dA, dB, dC, dD, dE, dF int32
	var dG, p, q, r, s, t, u, v, w, x, dH, dI, dJ, dK, dL, dM int32
	var d, dN, dO, dP int32
	_ = c8
	g = 0
	bc = m.G1
	if bc == 2 {
		goto e
	}
	h = l0
	T = l1
	U = l2
	V = l3
	y = l4
	W = l5
	av = g
	G = g
	aw = g
	ax = g
	ay = g
	z = g
	A = g
	X = g
f:
	bv = m.G1
	if bv == 2 {
		goto g
	}
	j = g
h:
	bC = m.G1
	if bC == 0 {
		goto i
	}
	aa = av
	o = aw
	k = ax
	ab = ay
j:
	bF = m.G1
	aA = 0
	if base.B2i32(bF == aA)|base.B2i32(j == aA) != 0 {
		goto k
	}
	l = X
l:
	cc = m.G1
	if cc == 0 {
		goto m
	}
	f = aa
n:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	e = y
p:
	cJ = m.G1
	if cJ != 0 {
		goto q
	}
	J = base.B2i32(f == 0)
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	K = J
t:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	cN = m.G1
	if cN == 0 {
		aq = f
		ar = K
		goto b
	}
	aK = K
w:
	cO = m.G1
	if cO == 0 {
		goto x
	}
	aM = f
y:
	aq = aM
	ar = aK
b:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	L = aq
	N = ar
A:
	cS = m.G1
	if N != 0 {
		goto B
	}
	aP = 1
C:
	if aP != 0 {
		goto D
	}
	O = e
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	i = L
	D = N
	n = o
	E = z
	F = A
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	at = O
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	P = at
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	Q = h
	R = D
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	S = Q
O:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	a0 = S
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	a1 = a0
	a2 = P
	a3 = R
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	dG = m.G1
	if dG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 56
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bh
	T = bu
	U = bi
	V = bj
	y = bk
	W = bl
	av = bm
	G = bn
	aw = bo
	ax = bp
	ay = bq
	z = br
	A = bs
	X = bt
	goto f
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = x
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 56
	m.StepsLeft = b
	return 0
g:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	j = bB
	goto h
i:
	bD = m.G0
	Y = bD - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	az = Z + 8
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aa = az
	o = bE
	k = Z
	ab = Y
	goto j
k:
	ac = 2
	ad = 0
	bG = m.G1
	if bG == ac {
		goto X
	}
	H = ac
	ae = y
	af = y
	ag = ac
	ah = ad
	ai = ad
Y:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	aB = ad
aa:
	if base.B2i32(bR == 0)|base.B2i32(aB == 0) != 0 {
		goto ab
	}
	aC = H
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		p = h
		q = y
		r = aa
		s = G
		t = o
		u = z
		v = A
		w = X
		x = 0
		goto a
	}
	l = aD
	goto l
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	H = bL
	ae = bM
	af = bN
	ag = bO
	ah = bP
	ai = bQ
	goto Y
ae:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aj
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ai
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	aD = 0
	goto c
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aB = bY
	goto aa
ab:
	aj = 0
	m.StepsLeft = b - 1
	bZ = Fn7028(m, H, ae, af, ag, aj, ah, aj, ai, 20083024, 2)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ae
	}
	aC = bZ
	goto ac
ad:
	aD = aC
	goto c
m:
	cd = *(*int32)(unsafe.Add(a, _consts[101]))
	f = cd
	goto n
o:
	aE = 2
	cf = m.G1
	if cf == aE {
		goto af
	}
	al = 1
	am = aE
	an = 20
ag:
	cn = m.G1
	if cn == 2 {
		goto ah
	}
	aF = 0
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
	I = al
ak:
	cv = m.G1
	aG = 0
	if base.B2i32(cv == aG)|base.B2i32(aF == aG) != 0 {
		goto al
	}
	aH = I
am:
	cy = m.G1
	if cy == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = 1
	cI = m.G1
	if cI == aJ {
		p = h
		q = y
		r = f
		s = G
		t = o
		u = z
		v = A
		w = l
		x = aJ
		goto a
	}
	e = aI
	goto p
af:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = ck
	am = cl
	an = cm
	goto ag
ao:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = I
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	aI = 0
	goto d
ah:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aF = ct
	goto ai
aj:
	I = al<<12 | 0 | 26
	goto ak
al:
	m.StepsLeft = b - 1
	cw = Fn5542(m, am, I, an)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ao
	}
	aH = cw
	goto am
an:
	aI = aH
	goto d
q:
	J = G
	goto r
s:
	if J != 0 {
		aK = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	ap = f & 3
	if ap != 0 {
		aq = f
		ar = ap
		goto b
	}
	K = ap
	goto t
u:
	m.StepsLeft = b - 1
	Fn5546(m, e, f)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = h
		q = e
		r = f
		s = K
		t = o
		u = z
		v = A
		w = l
		x = 2
		goto a
	}
	goto v
x:
	aL = e + 8
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto y
z:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(e+16))) = uint8(cQ)
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aN
	cR = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(cR+156)))
	L = aO
	N = base.B2i32(aO == aN)
	goto A
B:
	aP = cS
	goto C
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 3) != 0 {
		goto ap
	}
	aQ = e
aq:
	O = aQ
	goto E
ap:
	as = 0
	m.StepsLeft = b - 1
	cU = Fn10721(m, L, 2, as, e, as, as)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = h
		q = e
		r = L
		s = N
		t = o
		u = z
		v = A
		w = l
		x = 3
		goto a
	}
	aQ = cU
	goto aq
F:
	aR = k + 8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = 28
	aU = aS - aT
	aV = *(*int32)(unsafe.Add(a, uint32(o+4)))
	i = aS
	D = aR
	n = aV
	E = aU
	F = base.B2i32(uint32(aU) <= uint32(aV+aT))
	goto G
H:
	if F != 0 {
		a1 = h
		a2 = O
		a3 = D
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	aW = 8
	aX = n + aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1145307171
	*(*int32)(unsafe.Add(a, uint32(n+4))) = W | 1
	*(*int64)(unsafe.Add(a, uint32(i-aW))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	aY = 12
	*(*int32)(unsafe.Add(a, uint32(i-aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(i-20))) = l
	*(*int32)(unsafe.Add(a, uint32(i-24))) = n + aY
	aZ = i - 16
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	at = aZ
	goto I
J:
	m.StepsLeft = b - 1
	cZ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, U, V)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = h
		q = at
		r = i
		s = D
		t = n
		u = E
		v = F
		w = l
		x = 4
		goto a
	}
	P = cZ
	goto K
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	c3 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	Q = base.B2i32(c3&(c4^-1) == 0)
	R = c2
	goto M
N:
	if Q != 0 {
		a0 = Q
		goto R
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	S = c6
	goto O
P:
	m.StepsLeft = b - 1
	c8 = Fn9968(m, S, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = S
		q = P
		r = i
		s = R
		t = n
		u = E
		v = F
		w = l
		x = 5
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = R + 28
	m.G0 = ab + 16
	m.StepsLeft = b
	return P
U:
	a4 = 0
	dc = m.G1
	if dc == 2 {
		goto ar
	}
	a5 = a4
as:
	dj = m.G1
	if dj == 2 {
		goto at
	}
	a6 = a4
au:
	dq = m.G1
	if dq == 0 {
		goto av
	}
	au = a5
aw:
	ds = m.G1
	a9 = 0
	if base.B2i32(ds == a9)|base.B2i32(a6 == a9) != 0 {
		goto ax
	}
ay:
	du = m.G1
	if du == 0 {
		goto az
	}
aA:
	dF = m.G1
	if dF == 1 {
		p = a1
		q = a2
		r = i
		s = a3
		t = n
		u = E
		v = F
		w = l
		x = 6
		goto a
	}
	goto V
ar:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a5 = di
	goto as
aB:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bb
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = au
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bb
	goto aA
at:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a6 = dp
	goto au
av:
	dr = m.G0
	a7 = dr - 16
	m.G0 = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a8
	au = a8
	goto aw
ax:
	ba = 1
	m.StepsLeft = b - 1
	Fn10730(m, au, ba)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == ba {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, k int32
	var g, c, Q, w, R, S, T, aR, aS, aT, aU, aV, aW, aX, r, aY int32
	var aZ, x, a0, U, a1, V, W, X, a2, Y, a3, a4, a5, n, h, o int32
	var e, a6, Z, a7, a8, p, a9, ba, s, bb, aa, y, ab, bc, t, bd int32
	var u, ac, ad, be, ae, z, A, af, ag, B, C, i, ah, D, q, bf int32
	var bg, bh, bi, E, ai, aj, l, ak, al, F, am, G, an, H, ao, I int32
	var ap, aq, bj, ar, bk, bl, as, at, au, bm, av, bn, bo, bp, bq, br int32
	var bs, bt, aw, bu, bv, bw, bx, by, bz, bA, ax, bB, bC, ay, az, J int32
	var bD, aA, aB, bE, bF, bG, bH, bI, bJ, bK, aC, bL, bM, bN, bO, bP int32
	var bQ, bR, K, L, N, O, P, bS, bT, bU, bV, bW, bX, f, bY, bZ int32
	var b0 int32
	var aD, v int64
	j = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	k = l0
	g = l1
	c = l2
	Q = j
	w = j
	R = j
	S = j
	T = j
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	r = j
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	n = Q
	h = R
	o = S
	e = T
h:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(r == Z) != 0 {
		goto i
	}
	p = w
j:
	a9 = m.G1
	if a9 != 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	if s&1 != 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aa = bb
m:
	y = s
	ab = aa & 128
n:
	bc = m.G1
	if ab|bc == 0 {
		goto o
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	as = g
	at = y
	au = o
s:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 2) != 0 {
		goto t
	}
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = aJ
	g = aK
	c = aL
	Q = aM
	w = aQ
	R = aN
	S = aO
	T = aP
	goto d
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 32
	m.StepsLeft = b
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	r = aX
	goto f
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	x = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+x)))
	U = *(*int32)(unsafe.Add(a, uint32(a0+x)))
	a1 = *(*int32)(unsafe.Add(a, uint32(U+x)))
	V = 16
	W = *(*int32)(unsafe.Add(a, uint32(U+V)))
	aD = *(*int64)(unsafe.Add(a, uint32(W+V)))
	X = base.I32_wrap_i64(aD)
	if X&1 == 0 {
		goto w
	}
	Y = base.I32_wrap_i64(int64(uint64(aD)>>40)) & 255
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	n = a1
	h = a5
	o = a3 - a4<<2
	e = Y
	goto h
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a2
	goto x
i:
	m.StepsLeft = b - 1
	a7 = Fn11162(m, k, c, n, o, e, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		K = g
		L = n
		N = w
		O = o
		P = 0
		goto a
	}
	p = a7
	goto j
k:
	y = n
	ab = n
	goto n
l:
	aa = int32(uint32(s) >> 4)
	goto m
o:
	t = 4
	bd = *(*int32)(unsafe.Add(a, uint32(c+t)))
	u = 8
	ac = *(*int32)(unsafe.Add(a, uint32(bd+u)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+u)))
	be = *(*int32)(unsafe.Add(a, uint32(ad+u)))
	ae = 16
	z = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	A = g + t
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	B = 2
	C = af - ag<<(uint(B)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = C - t
	i = *(*int32)(unsafe.Add(a, uint32(k+u)))
	ah = 28
	D = i - ah
	q = C + h<<(uint(B)%32)
	bf = *(*int32)(unsafe.Add(a, uint32(z+t)))
	if uint32(D) <= uint32(q+bf<<(uint(B)%32)+ah) {
		as = A
		at = z
		au = i
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	E = h - e
	if E <= 0 {
		goto b
	}
	ai = E & 7
	if uint32(e-h) <= 4294967288 {
		goto y
	}
	am = 0
z:
	G = 2
	an = ai
	H = af + (am<<(uint(G)%32) + e<<(uint(G)%32) - ag<<(uint(G)%32))
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	ao = an - 1
	if ao != 0 {
		an = ao
		H = H + 4
		goto A
	}
b:
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	I = 8
	ap = q + I
	*(*int32)(unsafe.Add(a, uint32(ap))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bh
	*(*int64)(unsafe.Add(a, uint32(i-I))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bg + p<<2
	aq = 12
	*(*int32)(unsafe.Add(a, uint32(i-aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(i-20))) = be
	*(*int32)(unsafe.Add(a, uint32(i-24))) = q + aq
	*(*int32)(unsafe.Add(a, uint32(i-16))) = bi
	*(*int32)(unsafe.Add(a, uint32(k+I))) = D
	m.StepsLeft = b
	return 10
y:
	aj = 0
	l = C + e<<2
	ak = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = v
	*(*int64)(unsafe.Add(a, uint32(l+24))) = v
	*(*int64)(unsafe.Add(a, uint32(l+16))) = v
	al = 8
	*(*int64)(unsafe.Add(a, uint32(l+al))) = v
	F = ak - al
	if F != aj-E&2147483640 {
		l = l + 32
		ak = F
		goto B
	}
	if ai == 0 {
		goto b
	}
	am = 0 - F
	goto z
p:
	m.StepsLeft = b - 1
	Fn11163(m, k, g, c, p, e, h)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bk = m.G1
	if bk == ar {
		K = g
		L = y
		N = p
		O = o
		P = ar
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return 10
t:
	av = 0
	bn = m.G1
	if bn == 2 {
		goto C
	}
	aw = av
D:
	bu = m.G1
	if bu == 2 {
		goto E
	}
	ax = av
F:
	bB = m.G1
	if bB == 0 {
		goto G
	}
	J = aw
H:
	bD = m.G1
	aA = 0
	if base.B2i32(bD == aA)|base.B2i32(ax == aA) != 0 {
		goto I
	}
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 1 {
		K = as
		L = at
		N = p
		O = au
		P = 2
		goto a
	}
	goto u
C:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aw = bt
	goto D
M:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + aC
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + aC
	goto L
E:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ax = bA
	goto F
G:
	bC = m.G0
	ay = bC - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	J = az
	goto H
I:
	aB = 1
	m.StepsLeft = b - 1
	Fn10730(m, J, aB)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aB {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cb, cc, cd, ce, cf, f, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, u, k, i, v, aR, ae, af, aS, ag, aT, cq, cr, cs, ct, cu int32
	var cv, cw, A, cx, cy, ah, K, B, q, cz, aU, cA, cB, aV, ai, aW int32
	var r, C, l, c, g, cC, aX, cD, L, n, w, cE, aY, cF, cG, cH int32
	var cI, cJ, cK, cL, N, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, a0, cU int32
	var cV, a1, cW, cX, cY, cZ, c0, c1, a2, c2, c3, c4, c5, c6, a3, c7 int32
	var j, c8, O, c9, aj, da, db, dc, dd, de, D, df, dg, dh, di, dj int32
	var d, ak, E, a4, a5, dk, dl, dm, dn, do, dp, dq, al, dr, a6, a7 int32
	var a8, ds, a9, am, P, dt, ba, du, dv, an, dw, bb, dx, dy, bc, bd int32
	var be, bf, dz, dA, dB, dC, dD, dE, F, dF, dG, dH, ao, bg, dI, ap int32
	var dJ, aq, dK, dL, dM, dN, dO, G, dP, dQ, dR, dS, dT, e, ar, H int32
	var bh, bi, dU, dV, dW, dX, dY, dZ, d0, as, d1, bj, bk, bl, d2, bm int32
	var at, Q, d3, bn, d4, d5, au, d6, bo, d7, d8, bp, bq, br, bs, d9 int32
	var ea, eb, ec, ed, ee, I, ef, eg, eh, av, ei, aw, ej, ek, bt, ax int32
	var s, J, t, x, el, ay, az, bu, aA, bv, aB, o, R, y, bw, bx int32
	var S, by, z, T, em, aC, en, bz, eo, bA, ep, aD, aE, bB, bC, bD int32
	var bE, aF, aG, bF, eq, bG, bH, bI, bJ, aH, bK, bL, bM, bN, bO, aI int32
	var bP, bQ, bR, bS, bT, bU, aJ, aK, aL, aM, aN, aO, aP, U, er, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, es, b3, et, eu, ev, ew, ex, ey, ez int32
	var b4, eA, eB, eC, eD, eE, eF, eG, b5, eH, eI, b6, b7, aQ, eJ, b8 int32
	var b9, eK, eL, eM, eN, eO, eP, eQ, ca, eR, eS, eT, eU, eV, eW, eX int32
	var V, W, X, Y, Z, aa, ab, ac, ad, eY, eZ, e0, e1, e2, e3, h int32
	var e4, e5, e6 int32
	p = 0
	cb = m.G1
	if cb == 2 {
		goto i
	}
	u = l0
	k = l1
	i = l2
	v = l3
	aR = p
	ae = p
	af = p
	aS = p
	ag = p
	aT = p
j:
	cq = m.G1
	if cq == 2 {
		goto k
	}
	A = p
l:
	cx = m.G1
	if cx == 0 {
		goto m
	}
	K = aR
	B = aS
	q = aT
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	r = i
	C = K
	l = ae
	c = af
	g = ag
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	L = u
	n = v
	w = C
r:
	cE = m.G1
	aY = 0
	if base.B2i32(cE == aY)|base.B2i32(A == aY) != 0 {
		goto s
	}
	j = r
t:
	c8 = m.G1
	if c8 != 0 {
		goto u
	}
	O = w - c<<2
v:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(A == 1) != 0 {
		goto w
	}
	ap = O
x:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(A == 2) != 0 {
		goto y
	}
	aw = ap
z:
	ej = m.G1
	if ej == 0 {
		goto A
	}
	s = aw
	J = j
	t = n
	x = w
d:
	el = m.G1
	if el == 0 {
		goto B
	}
	bP = J
	bQ = t
	bR = x
	bS = l
	bT = c
	bU = q
C:
	aJ = s
	aK = bP
	aL = bQ
	aM = bR
	aN = bS
	aO = bT
	aP = g
	U = bU
e:
	er = m.G1
	if er == 0 {
		goto D
	}
	bV = aJ
	bW = aK
	bX = aL
	bY = aM
	bZ = aN
	b0 = aO
	b1 = aP
	b2 = U
E:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(A == 3) != 0 {
		goto F
	}
G:
	eX = m.G1
	if eX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	co = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = cg
	k = cp
	i = ch
	v = ci
	aR = cj
	ae = ck
	af = cl
	aS = cm
	ag = cn
	aT = co
	goto j
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ad
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 40
	m.StepsLeft = b
	return 0
k:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	A = cw
	goto l
m:
	cy = m.G0
	ah = cy - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = i
	K = base.B2i32(i == 2)
	B = ah
	q = 0
	goto n
o:
	if K != 0 {
		aJ = u
		aK = i
		aL = v
		aM = K
		aN = ae
		aO = af
		aP = ag
		U = q
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU&8192 != 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cB = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aV = cA
	ai = cB
J:
	aW = *(*int32)(unsafe.Add(a, uint32(k+16)))
	r = ai + aW
	C = base.B2i32(-2 < v)
	l = ai
	c = aW
	g = aV
	goto p
I:
	aV = i + 12
	ai = int32(uint32(aU)>>15) & 127
	goto J
q:
	if C != 0 {
		s = u
		J = r
		t = v
		x = C
		goto d
	}
	if r < 129 {
		s = u
		J = r
		t = v
		x = C
		goto d
	}
	aX = u + 4
	cD = *(*int32)(unsafe.Add(a, uint32(aX)))
	L = r + 1
	n = aX
	w = cD
	goto r
s:
	cF = m.G1
	if cF == 2 {
		goto K
	}
	N = L
L:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto M
	}
	aZ = 0
N:
	if base.B2i32(cM == 0)|base.B2i32(aZ == 0) != 0 {
		goto O
	}
	a1 = N
P:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c7 = m.G1
	if c7 == 1 {
		V = L
		W = r
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = 0
		goto a
	}
	j = a3
	goto t
K:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	N = cL
	goto L
R:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + a2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = N
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + a2
	a3 = 0
	goto f
M:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aZ = cT
	goto N
O:
	a0 = 0
	m.StepsLeft = b - 1
	cU = Fn3907(m, a0, N)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto R
	}
	a1 = cU
	goto P
Q:
	a3 = a1
	goto f
u:
	O = L
	goto v
w:
	aj = 0
	da = m.G1
	if da == 2 {
		goto S
	}
	d = j
	ak = O
	E = c
	a4 = aj
	a5 = aj
T:
	dk = m.G1
	if dk == 2 {
		goto U
	}
	al = aj
V:
	dr = m.G1
	if dr == 0 {
		goto W
	}
	am = a4
	P = a5
X:
	dt = m.G1
	ba = 0
	if base.B2i32(dt == ba)|base.B2i32(al == ba) != 0 {
		goto Y
	}
	an = am
Z:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(al == 1) != 0 {
		goto aa
	}
ab:
	dy = m.G1
	if dy == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = 1
	dI = m.G1
	if dI == bg {
		V = O
		W = j
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = bg
		goto a
	}
	ap = ao
	goto x
S:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 20
	de = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	dg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	di = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = df
	ak = dg
	E = dh
	a4 = dj
	a5 = di
	goto T
g:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bf
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = be
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	ao = 0
	goto b
U:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	al = dq
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = 0
	a8 = base.B2i32(a6&8192 == a7)
	if a8 == a7 {
		goto ad
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a9 = ds
ae:
	am = a8
	P = a9
	goto X
ad:
	a9 = int32(uint32(a6)>>15) & 127
	goto ae
Y:
	m.StepsLeft = b - 1
	du = Fn3928(m, d, E)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		be = am
		bf = 0
		goto g
	}
	an = du
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3911(m, d, P, E, ak, an)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dx = m.G1
	if dx == bb {
		be = an
		bf = bb
		goto g
	}
	goto ab
ac:
	bc = E + P
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = bc
		ao = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd&-4161537 | bc<<15
	ao = d
	goto b
y:
	aq = 0
	dK = m.G1
	if dK == 2 {
		goto af
	}
	e = j
	ar = g
	H = l
	bh = aq
	bi = aq
ag:
	dU = m.G1
	if dU == 2 {
		goto ah
	}
	as = aq
ai:
	d1 = m.G1
	if d1 == 0 {
		goto aj
	}
	at = bh
	Q = bi
ak:
	d3 = m.G1
	bn = 0
	if base.B2i32(d3 == bn)|base.B2i32(as == bn) != 0 {
		goto al
	}
	au = at
am:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(as == 1) != 0 {
		goto an
	}
ao:
	d8 = m.G1
	if d8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ei = m.G1
	if ei == 1 {
		V = ap
		W = j
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = 2
		goto a
	}
	aw = av
	goto z
af:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = dP
	ar = dQ
	H = dR
	bh = dT
	bi = dS
	goto ag
h:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bs
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = br
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	av = 0
	goto c
ah:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	as = d0
	goto ai
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = 0
	bl = base.B2i32(bj&8192 == bk)
	if bl == bk {
		goto aq
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bm = d2
ar:
	at = bl
	Q = bm
	goto ak
aq:
	bm = int32(uint32(bj)>>15) & 127
	goto ar
al:
	m.StepsLeft = b - 1
	d4 = Fn3928(m, e, H)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		br = at
		bs = 0
		goto h
	}
	au = d4
	goto am
an:
	m.StepsLeft = b - 1
	Fn3911(m, e, Q, H, ar, au)
	a = m.M
	b = m.StepsLeft
	bo = 1
	d7 = m.G1
	if d7 == bo {
		br = au
		bs = bo
		goto h
	}
	goto ao
ap:
	bp = H + Q
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = bp
		av = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq&-4161537 | bp<<15
	av = e
	goto c
A:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = 1
	ax = ek + (bt-c)<<2
	*(*int32)(unsafe.Add(a, uint32(ax-4))) = j
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(k+24))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	aJ = aw
	aK = j
	aL = n
	aM = ax
	aN = l
	aO = c
	aP = g
	U = q
	goto e
B:
	ay = base.B2i32(t < J) & base.B2i32(0 <= t)
	if ay != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 0
	aB = t
	o = l
	R = c
at:
	y = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(s) <= uint32(y+o<<2+28) {
		bV = s
		bW = y
		bX = aB
		bY = x
		bZ = o
		b0 = R
		b1 = g
		b2 = ay
		goto E
	}
	if o <= 0 {
		goto au
	}
	bw = o & 3
	bx = 0
	if 4 <= uint32(o) {
		goto av
	}
	bC = y
	bD = bx
	bE = x
aw:
	aF = bC
	aG = g + bD<<2
	bF = bw
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = eq
	bG = 4
	bH = aG + bG
	bI = aF + bG
	bJ = bF - 1
	if bJ != 0 {
		aF = bI
		aG = bH
		bF = bJ
		goto ax
	}
	aH = bI
	bK = bH
	bL = bE
ay:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = aH
	bM = aH
	bN = bK
	bO = bL
	aI = o
az:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = aI + R
	bP = bM
	bQ = bN
	bR = bO
	bS = aI
	bT = R
	bU = ay
	goto C
as:
	az = t - c + 1
	bu = 0
	if bu < az {
		goto aA
	}
	aA = bu
aB:
	bv = J - aA
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bv
	aB = az
	o = aA
	R = bv
	goto at
aA:
	aA = az
	goto aB
au:
	bM = y
	bN = aB
	bO = x
	aI = 0
	goto az
av:
	S = 0
	by = bx
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y + S
	T = S + g
	em = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(z))) = em
	aC = 4
	en = *(*int32)(unsafe.Add(a, uint32(T+aC)))
	*(*int32)(unsafe.Add(a, uint32(z+aC))) = en
	bz = 8
	eo = *(*int32)(unsafe.Add(a, uint32(T+bz)))
	*(*int32)(unsafe.Add(a, uint32(z+bz))) = eo
	bA = 12
	ep = *(*int32)(unsafe.Add(a, uint32(T+bA)))
	*(*int32)(unsafe.Add(a, uint32(z+bA))) = ep
	aD = S + 16
	aE = by + aC
	if o&2147483644 != aE {
		S = aD
		by = aE
		goto aC
	}
	bB = y + aD
	if bw == 0 {
		aH = bB
		bK = aD
		bL = z
		goto ay
	}
	bC = bB
	bD = aE
	bE = z
	goto aw
D:
	m.G0 = B + 16
	m.StepsLeft = b
	return U
F:
	b3 = 0
	et = m.G1
	if et == 2 {
		goto aD
	}
	b4 = b3
aE:
	eA = m.G1
	if eA == 2 {
		goto aF
	}
	b5 = b3
aG:
	eH = m.G1
	if eH == 0 {
		goto aH
	}
	aQ = b4
aI:
	eJ = m.G1
	b8 = 0
	if base.B2i32(eJ == b8)|base.B2i32(b5 == b8) != 0 {
		goto aJ
	}
aK:
	eL = m.G1
	if eL == 0 {
		goto aL
	}
aM:
	eW = m.G1
	if eW == 1 {
		V = bV
		W = bW
		X = bX
		Y = bY
		Z = bZ
		aa = b0
		ab = b1
		ac = b2
		ad = 3
		goto a
	}
	goto G
aD:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b4 = ez
	goto aE
aN:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + ca
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aQ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + ca
	goto aM
aF:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	b5 = eG
	goto aG
aH:
	eI = m.G0
	b6 = eI - 16
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b7
	aQ = b7
	goto aI
aJ:
	b9 = 1
	m.StepsLeft = b - 1
	Fn10730(m, aQ, b9)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == b9 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var e, i, d, av, aw, T, U, V, W, ba, bb, bc, bd, be, bf, bg int32
	var v, bh, bi, ax, bj, b, w, bk, ay, bl, az, bm, aA, bn, bo, x int32
	var r, s, k, l, bp, aB, X, bq, br, bs, bt, bu, n, bv, bw, bx int32
	var by, bz, bA, bB, y, Y, Z, aa, z, A, aC, bC, bD, bE, bF, bG int32
	var bH, bI, aD, bJ, aE, o, aF, bK, bL, ab, aG, aH, B, bM, aI, bN int32
	var bO, aJ, f, bP, bQ, bR, bS, bT, bU, bV, bW, p, bX, bY, bZ, aK int32
	var b0, q, b1, ac, b2, b3, b4, b5, C, D, E, F, G, b6, aL, b7 int32
	var b8, ad, ae, af, ag, ah, ai, aj, ak, b9, aM, ca, cb, cc, cd, ce int32
	var cf, cg, aN, ch, ci, cj, ck, cl, cm, cn, aO, co, cp, t, al, cq int32
	var aP, cr, cs, ct, cu, cv, cw, cx, cy, aQ, cz, cA, cB, cC, cD, cE int32
	var cF, am, an, ao, ap, aq, ar, as, at, cG, aR, cH, cI, cJ, cK, cL int32
	var cM, cN, aS, cO, cP, cQ, cR, cS, cT, cU, aT, cV, cW, u, au, cX int32
	var aU, cY, cZ, c0, c1, c2, c3, c4, c5, aV, c6, c7, c8, c9, da, db int32
	var dc, H, I, J, K, L, N, O, P, Q, dd, de, df, dg, dh, di int32
	var h, dj, dk, dl int32
	var R, S, dm, dn, do, dp, dq, dr int64
	_, _ = cr, cY
	j = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	e = l0
	i = l1
	d = l2
	av = j
	aw = j
	T = j
	U = j
	V = j
	W = j
f:
	ba = m.G1
	if ba == 2 {
		goto g
	}
	v = j
h:
	bh = m.G1
	if bh == 0 {
		goto i
	}
	b = av
	w = aw
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	x = w
	r = T
	s = U
	k = V
	l = W
l:
	bp = m.G1
	aB = 0
	if base.B2i32(bp == aB)|base.B2i32(v == aB) != 0 {
		goto m
	}
	q = x
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	C = e
	D = i
	E = d
	F = r
	G = s
p:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	ad = C
	ae = D
	af = E
	ag = q
	ah = F
	ai = G
	aj = k
	ak = l
t:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 2) != 0 {
		goto u
	}
v:
	cF = m.G1
	if cF == 0 {
		goto w
	}
	am = ad
	an = ae
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(v == 3) != 0 {
		goto x
	}
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = a1
	i = a9
	d = a2
	av = a3
	aw = a4
	T = a5
	U = a6
	V = a7
	W = a8
	goto f
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = Q
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = P
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 36
	m.StepsLeft = c
	return 0
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	v = bg
	goto h
i:
	bi = m.G0
	ax = bi - 80
	m.G0 = ax
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	b = ax
	w = base.B2i32(bj != 74)
	goto j
k:
	if w != 0 {
		ad = e
		ae = i
		af = d
		ag = w
		ah = T
		ai = U
		aj = V
		ak = W
		goto t
	}
	ay = e + 28
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bl + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	bm = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm - aA
	bn = *(*int32)(unsafe.Add(a, uint32(e+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA - bn
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	dm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	x = az
	r = bo
	s = i | 2
	k = b + 32
	l = b + 16
	goto l
m:
	X = 0
	bq = m.G1
	if bq == 2 {
		goto A
	}
	y = r
	Y = x
	Z = s
	aa = k
	z = l
	A = b
	aC = X
B:
	bC = m.G1
	if bC == 2 {
		goto C
	}
	aD = X
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	o = aC
	aF = X
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
H:
	bM = m.G1
	aI = 0
	if base.B2i32(bM == aI)|base.B2i32(aD == aI) != 0 {
		goto I
	}
	aJ = o
J:
	f = aJ
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b0 = m.G1
	if b0 == 1 {
		H = e
		I = i
		J = d
		K = x
		L = r
		N = s
		O = k
		P = l
		Q = 0
		goto a
	}
	q = aK
	goto n
A:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = bv
	Y = bB
	Z = bw
	aa = bx
	z = by
	A = bz
	aC = bA
	goto B
M:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = o
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 28
	aK = 0
	goto c
C:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aD = bI
	goto D
E:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	o = aE
	aF = base.B2i32(aE == 0)
	goto F
G:
	if aF != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aG = bL - ab
	aH = o + ab
	B = (-12 - aH) & 3
	if uint32(aG) < uint32(B) {
		goto d
	}
	if !(uint32(aG-B) < 48) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = B + ab + 48
		f = B + (aH + 12)
		goto K
	}
d:
	goto H
I:
	m.StepsLeft = c - 1
	bN = Fn11503(m, y, 48, 4)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto M
	}
	aJ = bN
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Z)
	bQ = 124
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bQ)
	dn = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dr
	aK = f
	goto c
o:
	if base.I32_popcnt(i) != 1 {
		am = e
		an = i
		ao = d
		ap = q
		aq = r
		ar = s
		as = k
		at = l
		goto b
	}
	ac = base.I32_ctz(i) - 2
	if 4 <= uint32(ac) {
		am = e
		an = ac
		ao = d
		ap = q
		aq = r
		ar = s
		as = k
		at = l
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[102])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	C = b5
	D = b2
	E = b4 - 1
	F = q + 16
	G = b3
	goto p
q:
	m.StepsLeft = c - 1
	Fn11843(m, C, F, D, G, E)
	a = m.M
	c = m.StepsLeft
	aL = 1
	b7 = m.G1
	if b7 == aL {
		H = C
		I = D
		J = E
		K = q
		L = F
		N = G
		O = k
		P = l
		Q = aL
		goto a
	}
	goto r
s:
	m.G0 = b + 80
	m.StepsLeft = c
	return q
u:
	aM = 0
	ca = m.G1
	if ca == 2 {
		goto N
	}
	aN = aM
O:
	ch = m.G1
	if ch == 2 {
		goto P
	}
	aO = aM
Q:
	co = m.G1
	if co == 0 {
		goto R
	}
	al = aN
S:
	cq = m.G1
	aP = 0
	if base.B2i32(cq == aP)|base.B2i32(aO == aP) != 0 {
		goto T
	}
U:
	ct = m.G1
	if ct == 0 {
		goto V
	}
W:
	cE = m.G1
	if cE == 1 {
		H = ad
		I = ae
		J = af
		K = ag
		L = ah
		N = ai
		O = aj
		P = ak
		Q = 2
		goto a
	}
	goto v
N:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aN = cg
	goto O
X:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aQ
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = al
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aQ
	goto W
P:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aO = cn
	goto Q
R:
	cp = m.G0
	t = cp - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 4829
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16870244
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(t))) = 16927844
	al = t
	goto S
T:
	m.StepsLeft = c - 1
	cr = Fn12569(m, 20085776, 17012994, al)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aR = 0
	cH = m.G1
	if cH == 2 {
		goto Y
	}
	aS = aR
Z:
	cO = m.G1
	if cO == 2 {
		goto aa
	}
	aT = aR
ab:
	cV = m.G1
	if cV == 0 {
		goto ac
	}
	au = aS
ad:
	cX = m.G1
	aU = 0
	if base.B2i32(cX == aU)|base.B2i32(aT == aU) != 0 {
		goto ae
	}
af:
	c0 = m.G1
	if c0 == 0 {
		goto ag
	}
ah:
	db = m.G1
	if db == 1 {
		H = am
		I = an
		J = ao
		K = ap
		L = aq
		N = ar
		O = as
		P = at
		Q = 3
		goto a
	}
	goto y
Y:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aS = cN
	goto Z
ai:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aV
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = au
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aV
	goto ah
aa:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aT = cU
	goto ab
ac:
	cW = m.G0
	u = cW - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 4846
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16870244
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(u))) = 16984142
	au = u
	goto ad
ae:
	m.StepsLeft = c - 1
	cY = Fn12569(m, 20085776, 17012994, au)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[103]))
	if ac == c {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[104]))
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
	W = *(*int32)(unsafe.Add(a, _consts[105]))
	X = int32(1) << (uint(j) % 32)
	if W&X == 0 {
		goto l
	}
	if j != 31 {
		goto m
	}
	Y = 0
n:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	ad = 20325556
	ae = *(*int32)(unsafe.Add(a, _consts[107]))
	C = ae + p
	*(*int32)(unsafe.Add(a, _consts[107])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C | 1
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	ag = 20325552
	ah = *(*int32)(unsafe.Add(a, _consts[108]))
	q = ah + p
	*(*int32)(unsafe.Add(a, _consts[108])) = q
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
	ak = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[106])))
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
	ai = 20325544
	aj = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = aj & base.I32_rotl(int32(-2), int32(uint32(k)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[106]))) = d
	if d != 0 {
		goto y
	}
	al = 20325548
	am = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = am & base.I32_rotl(int32(-2), L)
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
	R = w + 20325584
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	T = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	if S&T == 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	x = ap
C:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[109])) = int32(int64(T) | int64(S))
	x = R
	goto C
j:
	U = base.I32_clz(int32(uint32(e) >> 8))
	V = 1
	j = int32(uint32(e)>>(uint(38-U)%32))&V | U<<(uint(V)%32) ^ 62
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106]))) = b
	*(*int32)(unsafe.Add(a, _consts[105])) = int32(int64(X) | int64(W))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y + 20325848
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
