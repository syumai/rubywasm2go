package p137

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p127"
	"math"
	"unsafe"
)

func Fn116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, r, aa, ab, ac, ad, c, i, j, I, ae int32
	var af, ag, ah, ai, aj, ak, k, al, e, am, an, J, K, f, C, g int32
	var ao, s, D, E, ap, L, aq, ar, F, as, N, at, d, au, t, av int32
	var aw, ax, u, G, ay, O, az, aA, h, l, n, o, aB, aC, aD, P int32
	var Q, H, R, aE, aF, v, aG, aH, aI, p, S, aJ, aK, aL, T, U int32
	var aM, w, x, y, z, A, aN, aO, aP, aQ, aR, aS, B, aT, aU, aV int32
	q = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	i = q
	j = q
	I = q
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	k = q
f:
	al = m.G1
	if al != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	f = i
	C = j
	g = e
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	E = C
l:
	ap = m.G1
	L = 0
	if base.B2i32(ap == L)|base.B2i32(k == L) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	F = E
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	u = c
	G = F
r:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	h = u
	l = f
	n = G
	o = g
b:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	P = h
	Q = l
	H = n
	R = o
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	v = P
A:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	p = v
	S = H
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = aa
	i = ad
	j = ab
	I = ac
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = x
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = ak
	goto f
g:
	e = I
	goto h
i:
	if e != 0 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	if c&3 != 0 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = J & -2
	f = J
	C = K
	g = K
	goto j
k:
	s = C
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 25589552 {
		F = s
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if D != 0 {
		s = D
		goto G
	}
	E = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, g, 25589552)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		w = c
		x = f
		y = E
		z = g
		A = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	if f&1 == 0 {
		goto H
	}
	d = N
I:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+381)))
	if au == 1 {
		P = d
		Q = f
		H = F
		R = g
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 328
	t = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if t != 0 {
		goto J
	}
K:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	u = ax
	G = t
	goto r
H:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	d = at
	goto I
J:
	av = *(*int32)(unsafe.Add(a, uint32(d)+356))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t<<4-12)))
	if aw == 0 {
		p = d
		S = t
		goto E
	}
	goto K
s:
	m.StepsLeft = b - 1
	Fn5099(m, u, 25257530, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		w = u
		x = f
		y = G
		z = g
		A = O
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25217607)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		w = h
		x = l
		y = n
		z = o
		A = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aF
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, v, 25168946, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		w = v
		x = Q
		y = H
		z = R
		A = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+340))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+336))
	T = 1
	U = aL - T
	aM = *(*int32)(unsafe.Add(a, uint32(aK+U<<2)))
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = S - T
	*(*int32)(unsafe.Add(a, uint32(p)+336)) = U
	m.StepsLeft = b
	return aM
}
func Fn126(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aE, aF, aG, aH, aI, B, aJ, aK, aL, C, o, N, aM, aN, aO int32
	var aP, aQ, aR, aS, d, aT, aU, p, q, c, aV, O, D, aW, aX, aY int32
	var aZ, a0, P, a1, a2, r, Q, a3, a4, a5, a6, a7, a8, a9, R, ba int32
	var S, e, T, bb, bc, bd, U, be, bf, E, bg, V, bh, bi, bj, bk int32
	var bl, bm, bn, W, bo, bp, bq, X, br, Y, bs, bt, Z, bu, aa, ab int32
	var s, t, ac, ad, bv, bw, ae, bx, af, j, by, bz, F, bA, bB, bC int32
	var k, l, bD, ag, bE, ah, bF, bG, bH, bI, bJ, ai, bK, bL, n, aj int32
	var bM, bN, bO, bP, bQ, bR, bS, ak, bT, bU, G, bV, al, bW, bX, am int32
	var bY, bZ, b0, b1, b2, b3, b4, an, b5, b6, b7, ao, b8, u, b9, ca int32
	var v, cb, cc, cd, H, ce, ap, w, cf, cg, ch, x, ci, aq, cj, ck int32
	var I, cl, y, cm, J, cn, co, cp, cq, cr, ar, cs, ct, z, as, cu int32
	var cv, cw, cx, cy, cz, cA, at, cB, au, f, av, cC, cD, cE, aw, cF int32
	var cG, K, cH, ax, cI, cJ, cK, cL, cM, cN, cO, ay, cP, cQ, cR, az int32
	var cS, aA, aB, cT, cU, aC, aD, cV, g, h, i, cW, cX, cY, cZ, c0 int32
	var c1, L, c2, c3, c4 int32
	A = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	C = l0
	o = A
	N = A
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	d = A
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	q = C
	c = N
l:
	aV = m.G1
	O = 0
	if base.B2i32(aV == O)|base.B2i32(d == O) != 0 {
		goto m
	}
	Y = q
n:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 127
	ab = int32(uint32(bu)>>22) & aa
	s = ab
	t = Z
	ac = base.B2i32(ab != aa)
p:
	if ac != 0 {
		goto q
	}
	ad = 1
r:
	if ad != 0 {
		goto s
	}
	j = s
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	F = t
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	k = j
	l = F
x:
	bD = m.G1
	if k != 0 {
		goto y
	}
	ag = 1
z:
	if ag != 0 {
		goto A
	}
	ap = k
	w = l
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	x = ap
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
	I = x
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	y = I
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
	aA = y
J:
	aB = aA
K:
	cT = m.G1
	if cT == 0 {
		goto L
	}
	aC = aB
M:
	aD = aC
N:
	cV = m.G1
	if cV == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = aJ
	o = aK
	N = aL
	goto h
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = i
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	m.StepsLeft = b
	return 0
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d = aS
	goto j
k:
	aU = m.G0
	p = aU - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	q = p + 12
	c = p
	goto l
m:
	D = 0
	aW = m.G1
	if aW == 2 {
		goto P
	}
	r = q
	Q = D
Q:
	a3 = m.G1
	if a3 == 2 {
		goto R
	}
	R = D
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
	e = Q
	T = D
U:
	bb = m.G1
	if bb == 0 {
		goto V
	}
W:
	bd = m.G1
	U = 0
	if base.B2i32(bd == U)|base.B2i32(R == U) != 0 {
		goto X
	}
	E = e
Y:
	bg = m.G1
	if bg == 0 {
		goto Z
	}
aa:
	V = E
ab:
	bh = m.G1
	if bh == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = m.G1
	if br == 1 {
		g = q
		h = o
		i = 0
		goto a
	}
	Y = X
	goto n
P:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = a1
	Q = a2
	goto Q
ad:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = e
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	X = 0
	goto b
R:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	R = a9
	goto S
T:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	e = S
	T = base.B2i32(S == 0)
	goto U
V:
	if T != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc&31 == 5 {
		V = e
		goto ab
	}
c:
	goto W
X:
	m.StepsLeft = b - 1
	be = Fn7699(m, e, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto ad
	}
	E = be
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	goto aa
ac:
	X = V
	goto b
o:
	s = Y
	t = o
	ac = o
	goto p
q:
	ad = bs
	goto r
s:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 1) != 0 {
		goto ae
	}
	af = s
af:
	j = af
	goto t
ae:
	m.StepsLeft = b - 1
	bw = Fn4623(m, t)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bx = m.G1
	if bx == ae {
		g = s
		h = t
		i = ae
		goto a
	}
	af = bw
	goto af
u:
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	F = base.B2i32(bz == j)
	goto v
w:
	if F != 0 {
		aB = j
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.B2i32(bC != j)
	l = bB
	goto x
y:
	ag = bD
	goto z
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ag
	}
	u = k
ah:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
	v = l
aj:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
	H = u
al:
	ce = m.G1
	if ce == 0 {
		aD = H
		goto N
	}
	ap = H
	w = v
	goto B
ag:
	ah = 0
	bF = m.G1
	if bF == 2 {
		goto am
	}
	n = l
	aj = ah
an:
	bM = m.G1
	if bM == 2 {
		goto ao
	}
	ak = ah
ap:
	bT = m.G1
	if bT == 0 {
		goto aq
	}
	G = aj
ar:
	bV = m.G1
	al = 0
	if base.B2i32(bV == al)|base.B2i32(ak == al) != 0 {
		goto as
	}
	am = n
at:
	bY = m.G1
	if bY == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		g = k
		h = l
		i = 2
		goto a
	}
	u = ao
	goto ah
am:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ai)))
	bL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	n = bK
	aj = bL
	goto an
av:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = n
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = G
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ao = 0
	goto d
ao:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ak = bS
	goto ap
aq:
	m.StepsLeft = b - 1
	bU = Fn7656(m, n)
	a = m.M
	b = m.StepsLeft
	G = bU
	goto ar
as:
	m.StepsLeft = b - 1
	bW = Fn9591(m, G, n)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto av
	}
	am = bW
	goto at
au:
	ao = am
	goto d
ai:
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	v = ca
	goto aj
ak:
	m.StepsLeft = b - 1
	cc = Fn4656(m, u, v)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		g = u
		h = v
		i = 3
		goto a
	}
	H = cc
	goto al
C:
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	x = ch
	goto D
E:
	aq = 1
	m.StepsLeft = b - 1
	cj = Fn10915(m, w, x, aq, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aq {
		g = x
		h = w
		i = 4
		goto a
	}
	I = cj
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	y = c + 12
	goto H
I:
	J = 0
	cn = m.G1
	if cn == 2 {
		goto aw
	}
	z = y
	as = J
ax:
	cu = m.G1
	if cu == 2 {
		goto ay
	}
	at = J
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
	f = as
	av = J
aB:
	cC = m.G1
	if cC == 0 {
		goto aC
	}
aD:
	cE = m.G1
	aw = 0
	if base.B2i32(cE == aw)|base.B2i32(at == aw) != 0 {
		goto aE
	}
	K = f
aF:
	cH = m.G1
	if cH == 0 {
		goto aG
	}
aH:
	ax = K
aI:
	cI = m.G1
	if cI == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		g = y
		h = w
		i = 5
		goto a
	}
	aA = az
	goto J
aw:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ar)))
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	z = cs
	as = ct
	goto ax
aK:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	az = 0
	goto e
ay:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	at = cA
	goto az
aA:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	f = au
	av = base.B2i32(au == 0)
	goto aB
aC:
	if av != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD&31 == 5 {
		ax = f
		goto aI
	}
f:
	goto aD
aE:
	m.StepsLeft = b - 1
	cF = Fn7699(m, f, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aK
	}
	K = cF
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	goto aH
aJ:
	az = ax
	goto e
L:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = cU
	goto M
O:
	m.G0 = c + 16
	m.StepsLeft = b
	return aD
}
func Fn136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a9, ba, bb, bc, bd, w, be, bf, bg, bh, bi, o, i, j, at int32
	var au, bj, bk, bl, bm, bn, bo, bp, c, bq, br, av, aw, ax, k, d int32
	var bs, bt, ay, bu, bv, E, bw, az, bx, aA, by, F, bz, bA, bB, bC int32
	var bD, bE, bF, bG, ad, bH, bI, bJ, bK, bL, bM, bN, bO, aB, bP, bQ int32
	var bR, bS, bT, bU, bV, aC, bW, bX, bY, bZ, b0, b1, b2, G, b3, b4 int32
	var b5, l, b6, H, I, b7, J, b8, b9, ca, cb, cc, p, cd, ce, cf int32
	var cg, ch, ci, n, ae, af, aD, aE, aF, cj, ck, cl, cm, cn, co, cp int32
	var aG, cq, ag, aH, ah, cr, K, aI, cs, ct, L, ai, x, cu, aJ, cv int32
	var cw, aK, cx, aL, aM, aN, aO, aj, cy, aP, aQ, cz, cA, cB, cC, cD int32
	var cE, q, cF, cG, cH, cI, cJ, aR, aS, r, s, cK, aT, cL, cM, cN int32
	var cO, cP, N, cQ, cR, cS, cT, ak, al, O, aU, cU, cV, cW, cX, cY int32
	var cZ, c0, aV, c1, c2, am, an, c3, aW, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, P, dd, de, df, dg, dh, di, dj, Q, dk, dl, dm, dn, do int32
	var dp, dq, dr, ao, ds, dt, du, dv, dw, dx, dy, dz, aX, dA, dB, dC int32
	var dD, dE, dF, dG, aY, dH, dI, dJ, dK, dL, dM, dN, aZ, a0, R, dO int32
	var S, dP, dQ, dR, dS, dT, T, dU, dV, dW, dX, t, U, a1, a2, dY int32
	var dZ, d0, d1, d2, d3, d4, u, d5, d6, ap, aq, a3, V, v, d7, a4 int32
	var W, d8, y, d9, a5, a6, ea, eb, X, ec, ed, a7, ee, ef, Y, Z int32
	var eg, eh, ei, ej, ar, ek, el, aa, ab, em, a8, en, eo, as, ep, eq int32
	var er, z, A, B, es, et, eu, ev, ew, ex, ac, ey, ez, eA, eB, eC int32
	var e, f, g, h, eD, eE, eF, eG, eH, eI, C, eJ, eK, eL int32
	_ = c4
	D = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	o = l0
	i = l1
	j = l2
	at = D
	au = D
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	c = D
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	ax = D
	k = at
	d = au
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
l:
	bt = m.G1
	ay = 0
	if base.B2i32(bt == ay)|base.B2i32(c == ay) != 0 {
		goto m
	}
	E = o
n:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(c == 1) != 0 {
		goto o
	}
	F = E
p:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(c == 2) != 0 {
		goto q
	}
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	G = F
t:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(c == 3) != 0 {
		goto u
	}
	l = G
v:
	b6 = m.G1
	if b6 == 0 {
		goto w
	}
	H = j
	I = k
x:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(c == 4) != 0 {
		goto y
	}
z:
	cJ = m.G1
	if cJ == 0 {
		goto A
	}
	r = H
	s = I
B:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 5) != 0 {
		goto C
	}
D:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(c == 6) != 0 {
		goto E
	}
	Q = l
F:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(c == 7) != 0 {
		goto G
	}
H:
	dN = m.G1
	if dN == 0 {
		goto I
	}
	aZ = Q
	a0 = r
	R = s
J:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(c == 8) != 0 {
		goto K
	}
L:
	eC = m.G1
	if eC == 0 {
		goto M
	}
	m.StepsLeft = b
	return
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+16))
	o = be
	i = bf
	j = bg
	at = bi
	au = bh
	goto f
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = h
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	m.StepsLeft = b
	return
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	c = bp
	goto h
i:
	br = m.G0
	av = br - 16
	m.G0 = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+292))
	ax = base.B2i32(aw == 0)
	k = aw
	d = av
	goto j
k:
	if ax != 0 {
		G = o
		goto t
	}
	if j != 0 {
		aZ = o
		a0 = j
		R = k
		goto J
	}
	goto l
m:
	m.StepsLeft = b - 1
	bu = Fn149(m, o, i)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		e = o
		f = j
		g = k
		h = 0
		goto a
	}
	E = bu
	goto n
o:
	az = 0
	m.StepsLeft = b - 1
	bx = Fn150(m, i, E, az, az)
	a = m.M
	b = m.StepsLeft
	aA = 1
	by = m.G1
	if by == aA {
		e = E
		f = j
		g = k
		h = aA
		goto a
	}
	F = bx
	goto p
q:
	bA = m.G1
	if bA == 2 {
		goto N
	}
	ad = F
O:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto P
	}
	aB = 0
Q:
	if base.B2i32(bH == 0)|base.B2i32(aB == 0) != 0 {
		goto R
	}
S:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
U:
	b1 = m.G1
	if b1 == 1 {
		e = F
		f = j
		g = k
		h = 2
		goto a
	}
	goto r
N:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ad = bG
	goto O
V:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aC
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ad
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aC
	goto U
P:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aB = bO
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5297(m, ad, 6, 10)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	b4 = Fn149(m, G, i)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		e = G
		f = j
		g = k
		h = 3
		goto a
	}
	l = b4
	goto v
w:
	H = d + 12
	I = d + 8
	goto x
y:
	J = 0
	b8 = m.G1
	if b8 == 2 {
		goto W
	}
	n = i
	ae = H
	af = I
	aD = J
	aE = J
	aF = J
X:
	cj = m.G1
	if cj == 2 {
		goto Y
	}
	aG = J
Z:
	cq = m.G1
	if cq == 0 {
		goto aa
	}
	L = aD
	ai = aE
	x = aF
ab:
	cu = m.G1
	aJ = 0
	if base.B2i32(cu == aJ)|base.B2i32(aG == aJ) != 0 {
		goto ac
	}
	aK = L
ad:
	cx = m.G1
	if cx == 0 {
		goto ae
	}
c:
	cI = m.G1
	if cI == 1 {
		e = l
		f = H
		g = I
		h = 4
		goto a
	}
	goto z
W:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+20))
	n = cd
	ae = ce
	af = cf
	aD = ci
	aE = cg
	aF = ch
	goto X
af:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = L
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	goto c
Y:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aG = cp
	goto Z
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(ag) < uint32(aH) {
		goto ag
	}
	ah = aH
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	K = ah
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cr) < uint32(K) {
		goto aj
	}
ak:
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	L = ah
	ai = ct
	x = K
	goto ab
ag:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	ah = ag
	goto ah
aj:
	aI = K - 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cs != 10 {
		K = aI
		goto ai
	}
	goto ak
ac:
	m.StepsLeft = b - 1
	cv = Fn9641(m, x, L, ai)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto af
	}
	aK = cv
	goto ad
ae:
	aL = 1
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aM) < uint32(x) {
		goto al
	}
	aQ = aL
am:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
	goto c
al:
	aN = aL
	aO = x
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = aO - 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	aP = aN + base.B2i32(cy == 10)
	if uint32(aM) < uint32(aj) {
		aN = aP
		aO = aj
		goto an
	}
	aQ = aP
	goto am
A:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	r = aR
	s = aS
	goto B
C:
	aT = 0
	cL = m.G1
	if cL == 2 {
		goto ao
	}
	ak = l
	al = 25284875
	O = d
	aU = aT
ap:
	cU = m.G1
	if cU == 2 {
		goto aq
	}
	aV = aT
ar:
	c1 = m.G1
	if c1 == 0 {
		goto as
	}
	an = aU
at:
	c3 = m.G1
	aW = 0
	if base.B2i32(c3 == aW)|base.B2i32(aV == aW) != 0 {
		goto au
	}
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dg = m.G1
	if dg == 1 {
		e = l
		f = r
		g = s
		h = 5
		goto a
	}
	goto D
ao:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	cR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ak = cQ
	al = cR
	O = cS
	aU = cT
	goto ap
ax:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ak
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = an
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	goto d
aq:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aV = c0
	goto ar
as:
	c2 = m.G0
	am = c2 - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = O
	an = am
	goto at
au:
	m.StepsLeft = b - 1
	c4 = Fn9438(m, ak, al, O)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ax
	}
	goto av
aw:
	m.G0 = an + 16
	goto d
E:
	m.StepsLeft = b - 1
	di = Fn150(m, i, l, r, s)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		e = l
		f = r
		g = s
		h = 6
		goto a
	}
	Q = di
	goto F
G:
	dl = m.G1
	if dl == 2 {
		goto ay
	}
	ao = Q
az:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aA
	}
	aX = 0
aB:
	if base.B2i32(ds == 0)|base.B2i32(aX == 0) != 0 {
		goto aC
	}
aD:
	dB = m.G1
	if dB == 0 {
		goto aE
	}
aF:
	dM = m.G1
	if dM == 1 {
		e = Q
		f = r
		g = s
		h = 7
		goto a
	}
	goto H
ay:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ao = dr
	goto az
aG:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + aY
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = ao
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + aY
	goto aF
aA:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aX = dz
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5297(m, ao, 6, 10)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	S = 0
	dP = m.G1
	if dP == 2 {
		goto aH
	}
	t = R
	U = R
	a1 = S
	a2 = S
aI:
	dY = m.G1
	if dY == 2 {
		goto aJ
	}
	u = S
aK:
	d5 = m.G1
	if d5 == 0 {
		goto aL
	}
	a3 = S
	V = a1
	v = a2
aM:
	d7 = m.G1
	if d7 == 0 {
		goto aN
	}
	y = U
aO:
	d9 = m.G1
	a5 = 0
	if base.B2i32(d9 == a5)|base.B2i32(u == a5) != 0 {
		goto aP
	}
	X = t
aQ:
	ec = m.G1
	if ec == 0 {
		goto aR
	}
aS:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(u == 1) != 0 {
		goto aT
	}
aU:
	ef = m.G1
	if ef == 0 {
		goto aV
	}
	Y = X
	Z = y
aW:
	eg = m.G1
	if eg == 0 {
		goto aX
	}
aY:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(u == 2) != 0 {
		goto aZ
	}
	ar = Y
a0:
	ek = m.G1
	if ek == 0 {
		goto a1
	}
	aa = ar
	ab = Z
a2:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(u == 3) != 0 {
		goto a3
	}
	as = aa
a4:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(u == 4) != 0 {
		goto a5
	}
a6:
	er = m.G1
	if er == 0 {
		goto a7
	}
a8:
	eB = m.G1
	if eB == 1 {
		e = aZ
		f = a0
		g = R
		h = 8
		goto a
	}
	goto L
aH:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	dV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = dU
	U = dV
	a1 = dX
	a2 = dW
	goto aI
b:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = B
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = V
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	goto a8
aJ:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	u = d4
	goto aK
aL:
	d6 = m.G0
	ap = d6 - 16
	m.G0 = ap
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aq
	a3 = aq
	V = aq
	v = ap
	goto aM
aN:
	a4 = a3
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	if W == 0 {
		Y = t
		Z = U
		goto aW
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d8 != t {
		a4 = W
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = U
	y = V + 76
	goto aO
aP:
	a6 = 0
	m.StepsLeft = b - 1
	ea = Fn11144(m, t, a6, 7)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		z = t
		A = y
		B = a6
		goto b
	}
	X = ea
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn10874(m, V, 7)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	ee = m.G1
	if ee == a7 {
		z = X
		A = y
		B = a7
		goto b
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y
	goto aY
aZ:
	m.StepsLeft = b - 1
	ei = Fn11134(m, 25224552)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		z = Y
		A = Z
		B = 2
		goto b
	}
	ar = ei
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ar
	el = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = v + 4
	ab = el
	goto a2
a3:
	a8 = 3
	m.StepsLeft = b - 1
	en = Fn7690(m, a8, aa, ab)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		z = aa
		A = ab
		B = a8
		goto b
	}
	as = en
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5273(m, as)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		z = as
		A = ab
		B = 4
		goto b
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cv, cw, cx, cy, cz, R, cA, cB, cC, cD, c, al, aU, am, cE int32
	var cF, cG, cH, cI, cJ, cK, an, cL, S, cM, cN, T, aV, U, cO, V int32
	var cP, W, cQ, aW, X, cR, ao, u, aX, aY, aZ, a0, ap, a1, a2, a3 int32
	var aq, a4, a5, cS, G, ar, as, d, a6, e, cT, a7, cU, at, a8, a9 int32
	var n, ba, o, H, bb, bc, bd, be, bf, bg, bh, bi, bj, cV, bk, bl int32
	var v, w, f, au, cW, av, Y, I, x, aw, cX, Z, cY, aa, cZ, bm int32
	var ab, c0, ax, y, bn, bo, bp, bq, ay, br, bs, bt, az, bu, bv, c1 int32
	var J, aA, aB, g, bw, h, c2, bx, c3, aC, by, bz, p, bA, q, K int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, c4, bK, bL, z, A, i, aD int32
	var c5, aE, ac, ad, c6, ae, c7, af, c8, bM, ag, c9, aF, B, bN, bO int32
	var bP, bQ, aG, bR, bS, bT, aH, bU, bV, da, L, bW, t, aI, j, bX int32
	var k, db, bY, dc, aJ, bZ, b0, r, b1, s, N, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, dd, cb, cc, C, D, l, ah, de, aK, cd, ce, O int32
	var df, dg, cf, cg, dh, di, dj, dk, dl, dm, dn, ch, do, dp, dq, dr int32
	var ds, dt, du, ci, dv, dw, E, aL, dx, cj, dy, dz, dA, dB, dC, dD int32
	var dE, dF, ck, dG, dH, dI, dJ, dK, dL, dM, aM, dN, cl, dO, dP, dQ int32
	var dR, dS, dT, dU, cm, dV, dW, dX, dY, dZ, d0, d1, cn, d2, d3, F int32
	var aN, d4, co, d5, d6, d7, d8, d9, ea, eb, ec, cp, ed, ee, ef, eg int32
	var eh, cq, ei, ej, aO, aP, aQ, aR, ek, cr, ai, aS, aj, el, cs, P int32
	var em, ct, cu, en, eo, ep, eq, er, es, ak, et, eu, ev int32
	var aT int64
	_, _, _, _, _, _, _, _ = cT, cU, c2, c3, db, dc, dy, d5
	Q = 0
	cv = m.G1
	if cv == 2 {
		goto B
	}
	c = l1
	al = Q
	aU = Q
	am = Q
C:
	cE = m.G1
	if cE == 2 {
		goto D
	}
	an = Q
E:
	cL = m.G1
	if cL != 0 {
		goto F
	}
	S = base.B2i32(l0 == 0)
G:
	cM = m.G1
	if S|cM == 0 {
		goto H
	}
	dg = m.G1
	cf = 0
	if base.B2i32(dg == cf)|base.B2i32(an == cf) != 0 {
		goto I
	}
J:
	dM = m.G1
	if dM == 0 {
		goto K
	}
	aM = S
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(an == 1) != 0 {
		goto M
	}
N:
	ej = m.G1
	if ej == 0 {
		goto O
	}
	aO = c
	aP = al
	aQ = aM
	aR = am
q:
	ek = m.G1
	if ek != 0 {
		goto P
	}
	cr = aQ
Q:
	ai = cr
	aS = aP
	aj = aR
r:
	el = m.G1
	if el == 0 {
		goto R
	}
	P = aS
g:
	em = m.G1
	if em == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c = cA
	al = cD
	aU = cB
	am = cC
	goto C
s:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = cu
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = c
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	m.StepsLeft = b
	return 0
D:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	an = cK
	goto E
F:
	S = aU
	goto G
H:
	cN = base.B2i32(l3 == 0)
	if l3 == 0 {
		aM = cN
		goto L
	}
	T = 0
	aV = base.B2i32(c == T)
	if aV == T {
		goto T
	}
	I = aV
	x = T
U:
	if l2 != 0 {
		goto V
	}
	ad = T
W:
	if l4 < 0 {
		goto X
	}
	t = l4
Y:
	if t != 0 {
		goto Z
	}
aa:
	l = 1
a:
	ah = l
t:
	de = base.B2i32(ah == 0)
	if ah == 0 {
		aO = de
		aP = I
		aQ = ad
		aR = x
		goto q
	}
	aK = 1
	cd = t + aK
	if uint32(aK) < uint32(cd) {
		goto ab
	}
	ce = aK
ac:
	m.StepsLeft = b - 1
	O = Fn12768(m, ce)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		aO = O
		aP = I
		aQ = ad
		aR = x
		goto q
	}
	if t != 0 {
		goto ad
	}
ae:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(O+t))) = uint8(df)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	P = 1
	goto g
T:
	U = 0
	if c&3 == U {
		u = c
		goto h
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cO == 0 {
		goto af
	}
	V = c + 1
	if V&3 == 0 {
		u = V
		goto h
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cP == 0 {
		G = V
		goto i
	}
	W = c + 2
	if W&3 == 0 {
		u = W
		goto h
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cQ == 0 {
		G = W
		goto i
	}
	aW = 3
	X = c + aW
	if X&aW == 0 {
		u = X
		goto h
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cR == 0 {
		G = X
		goto i
	}
	ao = c + 4
	if ao&3 != 0 {
		G = ao
		goto i
	}
	u = ao
h:
	aX = u - 5
	aY = u - 4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 4
	a0 = aX + aZ
	ap = aY + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a2 = -2139062144
	if (16843008-a1|a1)&a2 == a2 {
		aX = a0
		aY = ap
		goto ag
	}
	a3 = a0
	aq = ap
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 1
	a5 = a3 + a4
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cS != 0 {
		a3 = a5
		aq = aq + a4
		goto ah
	}
	G = a5
i:
	ar = G - c
ai:
	if ar != 0 {
		goto aj
	}
ak:
	f = 1
b:
	au = f
u:
	if au == 0 {
		P = U
		goto g
	}
	m.StepsLeft = b - 1
	cW = Fn12754(m, c)
	a = m.M
	b = m.StepsLeft
	av = cW + 1
	m.StepsLeft = b - 1
	Y = Fn12767(m, av)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto v
	}
	if av == 0 {
		goto v
	}
	base.MemoryCopy(m, Y, c, av)
v:
	if Y == 0 {
		P = U
		goto g
	}
	I = U
	x = Y
	goto U
af:
	ar = 0
	goto ai
aj:
	as = c + ar
	d = c
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if a6 < 0 {
		goto am
	}
	bb = d + 1
	if uint32(bb) <= uint32(as) {
		w = bb
		goto d
	}
	au = 0
	goto u
d:
	if uint32(w) < uint32(as) {
		d = w
		goto al
	}
	goto ak
an:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc&192 != 128 {
		f = o
		goto b
	}
	bd = ba << 6
	if n == 2 {
		v = bd
		goto n
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if be&192 != 128 {
		f = o
		goto b
	}
	bf = (bc&63 | bd) << 6
	if n == 3 {
		v = bf
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bg&192 != 128 {
		f = o
		goto b
	}
	bh = (be&63 | bf) << 6
	if n == 4 {
		v = bh
		goto n
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bi&192 != 128 {
		f = o
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bj&192 != 128 {
		f = o
		goto b
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	if -65 < cV {
		f = o
		goto b
	}
	bk = 63
	bl = 6
	v = (bj&bk | (bi<<(uint(bl)%32)&4032 | (bg&bk|bh)<<12)) << (uint(bl) % 32)
n:
	if n != 2 {
		goto w
	}
	if uint32(v) <= 127 {
		goto w
	}
	w = H
	goto d
am:
	e = a6 & 255
	if e&224 != 192 {
		goto ao
	}
	n = 2
	ba = e & 31
ap:
	o = 0
	H = d + n
	if uint32(as) < uint32(H) {
		f = o
		goto b
	}
	if 2 <= uint32(n) {
		goto an
	}
	w = H
	goto d
ao:
	cT = base.B2i32(e&248 == 240)
	if e&248 == 240 {
		goto aq
	}
	a7 = 0
ar:
	cU = base.B2i32(e&240 == 224)
	if e&240 == 224 {
		goto as
	}
	at = a7
at:
	if e&240 == 224 {
		goto au
	}
	if e&248 == 240 {
		goto av
	}
	a8 = 0
aw:
	a9 = a8
ax:
	if at != 0 {
		n = at
		ba = a9
		goto ap
	}
	au = 0
	goto u
aq:
	a7 = 4
	goto ar
as:
	at = 3
	goto at
au:
	a9 = e & 15
	goto ax
av:
	a8 = e & 7
	goto aw
w:
	if n != 3 {
		goto ay
	}
	if !(uint32(v) <= 2047) {
		w = H
		goto d
	}
ay:
	if n != 4 {
		f = o
		goto b
	}
	if uint32(v) < 65536 {
		f = o
		goto b
	}
	w = H
	goto d
V:
	aw = 0
	if l2&3 == aw {
		y = l2
		goto j
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cX == 0 {
		goto az
	}
	Z = l2 + 1
	if Z&3 == 0 {
		y = Z
		goto j
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cY == 0 {
		J = Z
		goto k
	}
	aa = l2 + 2
	if aa&3 == 0 {
		y = aa
		goto j
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cZ == 0 {
		J = aa
		goto k
	}
	bm = 3
	ab = l2 + bm
	if ab&bm == 0 {
		y = ab
		goto j
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c0 == 0 {
		J = ab
		goto k
	}
	ax = l2 + 4
	if ax&3 != 0 {
		J = ax
		goto k
	}
	y = ax
j:
	bn = y - 5
	bo = y - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 4
	bq = bn + bp
	ay = bo + bp
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	bs = -2139062144
	if (16843008-br|br)&bs == bs {
		bn = bq
		bo = ay
		goto aA
	}
	bt = bq
	az = ay
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	bv = bt + bu
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if c1 != 0 {
		bt = bv
		az = az + bu
		goto aB
	}
	J = bv
k:
	aA = J - l2
aC:
	if aA != 0 {
		goto aD
	}
aE:
	i = 1
c:
	aD = i
x:
	if aD == 0 {
		ai = aw
		aS = I
		aj = x
		goto r
	}
	m.StepsLeft = b - 1
	c5 = Fn12754(m, l2)
	a = m.M
	b = m.StepsLeft
	aE = c5 + 1
	m.StepsLeft = b - 1
	ac = Fn12767(m, aE)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto y
	}
	if aE == 0 {
		goto y
	}
	base.MemoryCopy(m, ac, l2, aE)
y:
	if ac == 0 {
		ai = aw
		aS = I
		aj = x
		goto r
	}
	ad = ac
	goto W
az:
	aA = 0
	goto aC
aD:
	aB = l2 + aA
	g = l2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if bw < 0 {
		goto aG
	}
	bB = g + 1
	if uint32(bB) <= uint32(aB) {
		A = bB
		goto e
	}
	aD = 0
	goto x
e:
	if uint32(A) < uint32(aB) {
		g = A
		goto aF
	}
	goto aE
aH:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bC&192 != 128 {
		i = q
		goto c
	}
	bD = bA << 6
	if p == 2 {
		z = bD
		goto o
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bE&192 != 128 {
		i = q
		goto c
	}
	bF = (bC&63 | bD) << 6
	if p == 3 {
		z = bF
		goto o
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bG&192 != 128 {
		i = q
		goto c
	}
	bH = (bE&63 | bF) << 6
	if p == 4 {
		z = bH
		goto o
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bI&192 != 128 {
		i = q
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if bJ&192 != 128 {
		i = q
		goto c
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	if -65 < c4 {
		i = q
		goto c
	}
	bK = 63
	bL = 6
	z = (bJ&bK | (bI<<(uint(bL)%32)&4032 | (bG&bK|bH)<<12)) << (uint(bL) % 32)
o:
	if p != 2 {
		goto z
	}
	if uint32(z) <= 127 {
		goto z
	}
	A = K
	goto e
aG:
	h = bw & 255
	if h&224 != 192 {
		goto aI
	}
	p = 2
	bA = h & 31
aJ:
	q = 0
	K = g + p
	if uint32(aB) < uint32(K) {
		i = q
		goto c
	}
	if 2 <= uint32(p) {
		goto aH
	}
	A = K
	goto e
aI:
	c2 = base.B2i32(h&248 == 240)
	if h&248 == 240 {
		goto aK
	}
	bx = 0
aL:
	c3 = base.B2i32(h&240 == 224)
	if h&240 == 224 {
		goto aM
	}
	aC = bx
aN:
	if h&240 == 224 {
		goto aO
	}
	if h&248 == 240 {
		goto aP
	}
	by = 0
aQ:
	bz = by
aR:
	if aC != 0 {
		p = aC
		bA = bz
		goto aJ
	}
	aD = 0
	goto x
aK:
	bx = 4
	goto aL
aM:
	aC = 3
	goto aN
aO:
	bz = h & 15
	goto aR
aP:
	by = h & 7
	goto aQ
z:
	if p != 3 {
		goto aS
	}
	if !(uint32(z) <= 2047) {
		A = K
		goto e
	}
aS:
	if p != 4 {
		i = q
		goto c
	}
	if uint32(z) < 65536 {
		i = q
		goto c
	}
	A = K
	goto e
X:
	if l3&3 == 0 {
		B = l3
		goto l
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if c6 == 0 {
		goto aT
	}
	ae = l3 + 1
	if ae&3 == 0 {
		B = ae
		goto l
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c7 == 0 {
		L = ae
		goto m
	}
	af = l3 + 2
	if af&3 == 0 {
		B = af
		goto l
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if c8 == 0 {
		L = af
		goto m
	}
	bM = 3
	ag = l3 + bM
	if ag&bM == 0 {
		B = ag
		goto l
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c9 == 0 {
		L = ag
		goto m
	}
	aF = l3 + 4
	if aF&3 != 0 {
		L = aF
		goto m
	}
	B = aF
l:
	bN = B - 5
	bO = B - 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 4
	bQ = bN + bP
	aG = bO + bP
	bR = *(*int32)(unsafe.Add(a, uint32(aG)))
	bS = -2139062144
	if (16843008-bR|bR)&bS == bS {
		bN = bQ
		bO = aG
		goto aU
	}
	bT = bQ
	aH = aG
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 1
	bV = bT + bU
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if da != 0 {
		bT = bV
		aH = aH + bU
		goto aV
	}
	L = bV
m:
	bW = L - l3
aW:
	t = bW
	goto Y
aT:
	bW = 0
	goto aW
Z:
	aI = l3 + t
	j = l3
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if bX < 0 {
		goto aY
	}
	b2 = j + 1
	if uint32(b2) <= uint32(aI) {
		D = b2
		goto f
	}
	ah = 0
	goto t
f:
	if uint32(D) < uint32(aI) {
		j = D
		goto aX
	}
	goto aa
aZ:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b3&192 != 128 {
		l = s
		goto a
	}
	b4 = b1 << 6
	if r == 2 {
		C = b4
		goto p
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if b5&192 != 128 {
		l = s
		goto a
	}
	b6 = (b3&63 | b4) << 6
	if r == 3 {
		C = b6
		goto p
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if b7&192 != 128 {
		l = s
		goto a
	}
	b8 = (b5&63 | b6) << 6
	if r == 4 {
		C = b8
		goto p
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b9&192 != 128 {
		l = s
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if ca&192 != 128 {
		l = s
		goto a
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	if -65 < dd {
		l = s
		goto a
	}
	cb = 63
	cc = 6
	C = (ca&cb | (b9<<(uint(cc)%32)&4032 | (b7&cb|b8)<<12)) << (uint(cc) % 32)
p:
	if r != 2 {
		goto A
	}
	if uint32(C) <= 127 {
		goto A
	}
	D = N
	goto f
aY:
	k = bX & 255
	if k&224 != 192 {
		goto a0
	}
	r = 2
	b1 = k & 31
a1:
	s = 0
	N = j + r
	if uint32(aI) < uint32(N) {
		l = s
		goto a
	}
	if 2 <= uint32(r) {
		goto aZ
	}
	D = N
	goto f
a0:
	db = base.B2i32(k&248 == 240)
	if k&248 == 240 {
		goto a2
	}
	bY = 0
a3:
	dc = base.B2i32(k&240 == 224)
	if k&240 == 224 {
		goto a4
	}
	aJ = bY
a5:
	if k&240 == 224 {
		goto a6
	}
	if k&248 == 240 {
		goto a7
	}
	bZ = 0
a8:
	b0 = bZ
a9:
	if aJ != 0 {
		r = aJ
		b1 = b0
		goto a1
	}
	ah = 0
	goto t
a2:
	bY = 4
	goto a3
a4:
	aJ = 3
	goto a5
a6:
	b0 = k & 15
	goto a9
a7:
	bZ = k & 7
	goto a8
A:
	if r != 3 {
		goto ba
	}
	if !(uint32(C) <= 2047) {
		D = N
		goto f
	}
ba:
	if r != 4 {
		l = s
		goto a
	}
	if uint32(C) < 65536 {
		l = s
		goto a
	}
	D = N
	goto f
ab:
	ce = cd
	goto ac
ad:
	base.MemoryCopy(m, O, l3, t)
	goto ae
I:
	cg = 0
	dh = m.G1
	if dh == 2 {
		goto bb
	}
	ch = cg
bc:
	do = m.G1
	if do == 2 {
		goto bd
	}
	ci = cg
be:
	dv = m.G1
	if dv == 0 {
		goto bf
	}
	aL = ch
bg:
	dx = m.G1
	cj = 0
	if base.B2i32(dx == cj)|base.B2i32(ci == cj) != 0 {
		goto bh
	}
bi:
	dA = m.G1
	if dA == 0 {
		goto bj
	}
bk:
	dL = m.G1
	if dL == 1 {
		ct = S
		cu = 0
		goto s
	}
	goto J
bb:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	ch = dn
	goto bc
bl:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + ck
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + ck
	goto bk
bd:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ci = du
	goto be
bf:
	dw = m.G0
	E = dw - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 832
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 25255314
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(E))) = 25178690
	aL = E
	goto bg
bh:
	m.StepsLeft = b - 1
	dy = Fn12706(m, 28487072, 25402882, aL)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto bl
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cl = 0
	dO = m.G1
	if dO == 2 {
		goto bm
	}
	cm = cl
bn:
	dV = m.G1
	if dV == 2 {
		goto bo
	}
	cn = cl
bp:
	d2 = m.G1
	if d2 == 0 {
		goto bq
	}
	aN = cm
br:
	d4 = m.G1
	co = 0
	if base.B2i32(d4 == co)|base.B2i32(cn == co) != 0 {
		goto bs
	}
bt:
	d7 = m.G1
	if d7 == 0 {
		goto bu
	}
bv:
	cq = 1
	ei = m.G1
	if ei == cq {
		ct = aM
		cu = cq
		goto s
	}
	goto N
bm:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	cm = dU
	goto bn
bw:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	cp = 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + cp
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aN
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + cp
	goto bv
bo:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	cn = d1
	goto bp
bq:
	d3 = m.G0
	F = d3 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 833
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 25255314
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(F))) = 25258075
	aN = F
	goto br
bs:
	m.StepsLeft = b - 1
	d5 = Fn12706(m, 28487072, 25402882, aN)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bw
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn12559(m)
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
	cr = aO
	goto Q
R:
	if aj != 0 {
		goto bx
	}
by:
	cs = 0
	if ai == cs {
		P = cs
		goto g
	}
	m.StepsLeft = b - 1
	Fn12771(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
bx:
	m.StepsLeft = b - 1
	Fn12771(m, aj)
	a = m.M
	b = m.StepsLeft
	goto by
S:
	m.StepsLeft = b
	return P
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aR, aS, aT, aU, aV, c, aW, aX, aY, aZ, a0, a1, a2, a3, ad int32
	var v, i, w, j, ae, k, l, a4, a5, a6, a7, a8, a9, ba, L, bb int32
	var af, x, d, bc, ag, y, bd, N, n, ah, ai, aj, ak, al, z, f int32
	var g, o, be, bf, bg, am, bh, bi, A, B, bj, an, ao, O, bk, bl int32
	var bm, bn, bo, p, bp, bq, br, bs, bt, P, C, Q, ap, aq, bu, bv int32
	var bw, bx, by, bz, bA, ar, bB, bC, R, S, D, bD, as, bE, bF, at int32
	var bG, bH, au, bI, bJ, bK, bL, bM, bN, q, bO, bP, bQ, av, bR, E int32
	var bS, aw, T, U, bT, ax, bU, F, G, H, r, s, I, bV, bW, V int32
	var bX, ay, W, bY, bZ, b0, b1, b2, t, b3, b4, b5, b6, b7, X, J int32
	var Y, az, aA, b8, b9, ca, cb, cc, cd, ce, aB, cf, cg, Z, aa, K int32
	var ch, aC, ci, cj, aD, ck, cl, aE, cm, cn, co, cp, cq, cr, u, cs int32
	var ct, cu, aF, aG, cv, ab, cw, aH, aI, ac, cx, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, cy, cz, cA, cB, cC, cD, e, cE, cF, cG int32
	h = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	ad = l0
	v = l1
	i = l2
	w = l3
	j = h
	ae = h
	k = h
	l = h
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	L = h
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	x = ad
	d = ae
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	n = x
	ah = w
	ai = j
	aj = k
	ak = l
m:
	al = i
	z = ah
	f = ai
	g = aj
	o = ak
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	if be == 0 {
		goto o
	}
	A = al
	B = z
p:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(L == an) != 0 {
		goto q
	}
	E = B
r:
	bS = m.G1
	if bS == 0 {
		goto s
	}
	F = n
	G = A
	H = E
	r = f
	s = g
	I = o
a:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	V = F
u:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(L == 1) != 0 {
		goto v
	}
	ab = r
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	aI = s
y:
	ac = aI
b:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = aW
	v = a3
	i = aX
	w = aY
	j = aZ
	ae = a0
	k = a1
	l = a2
	goto g
c:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aQ
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aP
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 32
	m.StepsLeft = b
	return 0
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	L = ba
	goto i
j:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	x = base.B2i32(af == 0)
	d = af
	goto k
l:
	if x != 0 {
		F = x
		G = i
		H = w
		r = j
		s = k
		I = l
		goto a
	}
	ag = d & 3
	if ag != 0 {
		F = ag
		G = i
		H = w
		r = j
		s = k
		I = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = base.B2i32(y&31 != 7)
	if y&31 != 7 {
		F = bd
		G = i
		H = y
		r = j
		s = k
		I = l
		goto a
	}
	N = 0
	n = d + 12
	ah = y
	ai = N
	aj = N
	ak = N
	goto m
o:
	if z&8192 == 0 {
		goto A
	}
	if uint32(int32(uint32(z)>>15)&127) <= uint32(f) {
		ac = g
		goto b
	}
	am = n
B:
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	bi = *(*int32)(unsafe.Add(a, uint32(am+o)))
	A = bi
	B = bh
	goto p
A:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if bf <= f {
		ac = g
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = bg
	goto B
q:
	ao = 2
	O = 0
	bk = m.G1
	if bk == ao {
		goto C
	}
	P = B
	C = A
	Q = ao
	ap = O
	aq = O
D:
	bu = m.G1
	if bu == 2 {
		goto E
	}
	ar = O
F:
	bB = m.G1
	if bB == 0 {
		goto G
	}
	S = ap
	D = aq
H:
	bD = m.G1
	as = 0
	if base.B2i32(bD == as)|base.B2i32(ar == as) != 0 {
		goto I
	}
	at = C
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		aK = n
		aL = A
		aM = B
		aN = f
		aO = g
		aP = o
		aQ = 0
		goto c
	}
	E = av
	goto r
C:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	P = bp
	C = bq
	Q = br
	ap = bt
	aq = bs
	goto D
L:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = S
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	av = 0
	goto d
E:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ar = bA
	goto F
G:
	bC = m.G0
	R = bC - 16
	m.G0 = R
	S = R + 12
	D = R
	goto H
I:
	m.StepsLeft = b - 1
	bE = Fn6050(m, P, C, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto L
	}
	at = bE
	goto J
K:
	bH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.G0 = D + 16
	if at != 0 {
		goto M
	}
	au = Q
N:
	av = au
	goto d
M:
	au = bH
	goto N
s:
	aw = 1
	T = g + (0-E&aw)&(E>>(uint(aw)%32))
	U = 1073741823
	bT = base.B2i32(T < U)
	if T < U {
		goto O
	}
	ax = U
P:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	al = bT
	z = bU
	f = f + 1
	g = ax
	o = o + 4
	goto n
O:
	ax = T
	goto P
t:
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	V = bW
	goto u
v:
	ay = 2
	W = 0
	bY = m.G1
	if bY == ay {
		goto Q
	}
	X = V
	J = d
	Y = ay
	az = W
	aA = W
R:
	b8 = m.G1
	if b8 == 2 {
		goto S
	}
	aB = W
T:
	cf = m.G1
	if cf == 0 {
		goto U
	}
	aa = az
	K = aA
V:
	ch = m.G1
	aC = 0
	if base.B2i32(ch == aC)|base.B2i32(aB == aC) != 0 {
		goto W
	}
	aD = J
X:
	ck = m.G1
	if ck == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = 1
	cv = m.G1
	if cv == aG {
		aK = V
		aL = G
		aM = H
		aN = r
		aO = s
		aP = I
		aQ = aG
		goto c
	}
	ab = aF
	goto w
Q:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	X = b3
	J = b4
	Y = b5
	az = b7
	aA = b6
	goto R
Z:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aa
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aF = 0
	goto e
S:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aB = ce
	goto T
U:
	cg = m.G0
	Z = cg - 16
	m.G0 = Z
	aa = Z + 12
	K = Z
	goto V
W:
	m.StepsLeft = b - 1
	ci = Fn6050(m, X, J, aa)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto Z
	}
	aD = ci
	goto X
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.G0 = K + 16
	if aD != 0 {
		goto aa
	}
	aE = Y
ab:
	aF = aE
	goto e
aa:
	aE = cl
	goto ab
x:
	aH = 1
	aI = (0 - ab&aH) & (ab >> (uint(aH) % 32))
	goto y
z:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac<<(uint(aJ)%32) | aJ
	m.StepsLeft = b
	return 0
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aV, aW, aX, aY, aZ, t, a0, a1, a2, a3, a4, f, d, al, O int32
	var P, a5, a6, a7, a8, a9, ba, bb, g, bc, D, bd, am, be, bf, an int32
	var Q, ao, bg, bh, u, E, v, bi, bj, ap, R, bk, bl, bm, bn, bo int32
	var aq, bp, bq, h, ar, br, bs, bt, bu, bv, bw, bx, S, by, as, F int32
	var at, bz, G, bA, au, bB, bC, T, bD, w, av, bE, bF, U, bG, bH int32
	var aw, bI, ax, bJ, ay, az, aA, bK, bL, bM, bN, bO, bP, aB, bQ, bR int32
	var bS, V, bT, H, bU, aC, c, e, bV, bW, W, X, aD, bX, x, Y int32
	var i, bY, bZ, aE, b0, j, b1, aF, b2, b3, b4, b5, b6, aG, b7, b8 int32
	var I, aH, b9, Z, ca, cb, cc, cd, ce, cf, cg, ch, aI, ci, cj, aa int32
	var ck, aJ, cl, cm, ab, cn, co, cp, cq, cr, cs, aK, ct, cu, cv, aL int32
	var cw, k, cx, cy, cz, cA, J, cB, cC, cD, l, y, z, A, B, cE int32
	var aM, cF, cG, cH, cI, cJ, ac, cK, cL, cM, K, ad, ae, cN, cO, cP int32
	var cQ, cR, cS, cT, af, cU, aN, cV, cW, ag, cX, aO, cY, cZ, aP, aQ int32
	var c0, c1, c2, c3, c4, c5, ah, c6, c7, c8, c9, da, ai, aR, aj, aS int32
	var ak, aT, db, L, dc, dd, de, aU, df, n, o, p, q, r, s, dg int32
	var dh, di, dj, dk, dl, C, dm, dn, do int32
	N = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	f = l0
	d = l1
	al = l2
	O = N
	P = N
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	g = N
l:
	bc = m.G1
	if bc != 0 {
		goto m
	}
	D = base.B2i32(f <= 0)
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	u = D
	E = O
	v = P
p:
	bi = m.G1
	if bi|E == 0 {
		goto q
	}
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(g == ap) != 0 {
		goto r
	}
	H = E
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	c = f
	e = H
d:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	x = d
	Y = u
	i = v
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	j = Y
x:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	k = x
z:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	J = c
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
	l = J
	y = k
	z = j
	A = e
	B = i
b:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	da = m.G1
	if da == 0 {
		goto H
	}
	ai = l
	aR = y
	aj = z
	aS = A
	ak = B
I:
	if uint32(ai) < 2 {
		goto J
	}
	aT = ak
K:
	db = m.G1
	if db != 0 {
		goto L
	}
	L = aT
M:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	aU = L
O:
	df = m.G1
	if df == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = a0
	d = a4
	al = a1
	O = a2
	P = a3
	goto j
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = s
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	m.StepsLeft = b
	return 0
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	g = bb
	goto l
m:
	D = al
	goto n
o:
	if D != 0 {
		l = f
		y = d
		z = D
		A = O
		B = P
		goto b
	}
	am = 2
	be = *(*int32)(unsafe.Add(a, uint32(f<<(uint(am)%32)+d-4)))
	bf = m.G0
	an = 16
	Q = bf - an
	m.G0 = Q
	m.StepsLeft = b - 1
	ao = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ao
	bg = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bh = Fn10861(m, bg)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + an
	u = be
	E = bh
	v = am
	goto p
q:
	c = f
	e = 2
	goto d
r:
	R = 0
	bk = m.G1
	if bk == 2 {
		goto Q
	}
	h = u
	ar = R
R:
	br = m.G1
	if br == 2 {
		goto S
	}
	S = R
T:
	by = m.G1
	if by == 0 {
		goto U
	}
	F = ar
	at = R
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	G = F
X:
	bA = m.G1
	au = 0
	if base.B2i32(bA == au)|base.B2i32(S == au) != 0 {
		goto Y
	}
	T = h
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	w = T
	av = G
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	U = av
ad:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(S == 1) != 0 {
		goto ae
	}
	ax = w
af:
	bJ = m.G1
	if bJ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		n = f
		o = d
		p = u
		q = E
		r = v
		s = 0
		goto a
	}
	H = V
	goto s
Q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	h = bp
	ar = bq
	goto R
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aA
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	V = 0
	goto c
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto T
U:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	F = as
	at = as & 32768
	goto V
W:
	if at != 0 {
		w = h
		av = F
		goto ab
	}
	G = int32(uint32(F)>>16) & 15
	goto X
Y:
	m.StepsLeft = b - 1
	bB = Fn6033(m, h, G)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ay = h
		az = G
		aA = 0
		goto e
	}
	T = bB
	goto Z
aa:
	V = T
	goto c
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(w+28)))
	U = bF
	goto ad
ae:
	m.StepsLeft = b - 1
	bH = Fn6033(m, w, U)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bI = m.G1
	if bI == aw {
		ay = w
		az = U
		aA = aw
		goto e
	}
	ax = bH
	goto af
ag:
	V = ax
	goto c
t:
	aC = f - 1
	if aC != 0 {
		c = aC
		e = H
		goto d
	}
	l = 0
	y = d
	z = u
	A = H
	B = v
	goto b
u:
	if 2 <= uint32(c) {
		goto ah
	}
	W = v
	X = 1
ai:
	aD = base.B2i32(X != c)
	if X != c {
		l = c
		y = d
		z = aD
		A = e
		B = W
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	x = bX
	Y = aD
	i = W
	goto v
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = bW
	X = 2
	goto ai
w:
	m.StepsLeft = b - 1
	bZ = Fn509(m, x, e)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b0 = m.G1
	if b0 == aE {
		n = c
		o = x
		p = Y
		q = e
		r = i
		s = aE
		goto a
	}
	j = bZ
	goto x
y:
	aF = 0
	b2 = m.G1
	if b2 == 2 {
		goto aj
	}
	I = j
	aH = aF
ak:
	b9 = m.G1
	if b9 != 0 {
		goto al
	}
	Z = 0
am:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto an
	}
	aI = aF
ao:
	if base.B2i32(ca == 0)|base.B2i32(aI == 0) != 0 {
		goto ap
	}
	aa = I
aq:
	ck = m.G1
	if ck == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		n = c
		o = x
		p = j
		q = e
		r = i
		s = 2
		goto a
	}
	k = aL
	goto z
as:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = I
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = Z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aL = 0
	goto f
aj:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	I = b7
	aH = b8
	goto ak
al:
	Z = aH
	goto am
an:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aI = ch
	goto ao
ap:
	m.StepsLeft = b - 1
	ci = Fn4623(m, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto as
	}
	aa = ci
	goto aq
ar:
	if aa < 0 {
		ab = Z
		goto g
	}
	aJ = aa & 16777215
	cl = *(*int32)(unsafe.Add(a, _consts[9]))
	if cl <= aJ {
		ab = 0
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[10])))
	ab = cm
g:
	aL = ab
	goto f
A:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cy == 1 {
		goto at
	}
au:
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	J = cA
	goto B
at:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	if cz&1 == 0 {
		ai = c
		aR = k
		aj = j
		aS = e
		ak = i
		goto I
	}
	goto au
C:
	m.StepsLeft = b - 1
	Fn5099(m, J, 25252416, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = J
		o = k
		p = j
		q = e
		r = i
		s = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aM = 2
	cF = m.G1
	if cF == aM {
		goto av
	}
	K = l
	ad = 1
	ae = aM
aw:
	cN = m.G1
	if cN == 2 {
		goto ax
	}
	af = 0
ay:
	cU = m.G1
	aN = 0
	if base.B2i32(cU == aN)|base.B2i32(af == aN) != 0 {
		goto az
	}
	ag = K
aA:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(af == 1) != 0 {
		goto aB
	}
aC:
	cZ = m.G1
	if cZ == 0 {
		goto aD
	}
aE:
	c9 = m.G1
	if c9 == 1 {
		n = l
		o = y
		p = z
		q = A
		r = B
		s = 4
		goto a
	}
	goto G
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	K = cK
	ad = cL
	ae = cM
	goto aw
h:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aQ
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	goto aE
ax:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	af = cT
	goto ay
az:
	m.StepsLeft = b - 1
	cV = Fn10881(m, K, ad, ae)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aP = K
		aQ = 0
		goto h
	}
	ag = cV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5273(m, ag)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cY = m.G1
	if cY == aO {
		aP = ag
		aQ = aO
		goto h
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aT = 6
	goto K
L:
	L = ai
	goto M
N:
	m.StepsLeft = b - 1
	dd = Fn575(m, aj, L)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		n = L
		o = aR
		p = aj
		q = aS
		r = ak
		s = 5
		goto a
	}
	aU = dd
	goto O
P:
	m.StepsLeft = b
	return aU
}
func Fn412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aa, ab, ac, ad, ae, i, af, ag, ah, ai, aj, c, K, L, o int32
	var p, ak, al, am, an, ao, ap, aq, j, ar, as, N, k, g, at, au int32
	var O, P, D, f, h, av, y, E, F, aw, Q, ax, ay, R, az, S int32
	var T, aA, U, d, G, aB, aC, V, aD, q, aE, aF, aG, W, X, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, r, z, A, B, aO, aP, aQ, s, t int32
	var u, v, w, aR, aS, aT, aU, aV, aW, l, aX, aY, aZ int32
	var a0, e, a1, H, I, a2, Z, J, C, x float64
	n = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	K = n
	L = n
	e = float64(0)
	o = n
	p = n
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	j = n
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	k = K
	g = L
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	D = k
	f = o
	h = p
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	F = D
l:
	aw = m.G1
	Q = 0
	if base.B2i32(aw == Q)|base.B2i32(j == Q) != 0 {
		goto m
	}
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	R = F
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	d = c
	G = R
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = G
t:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto u
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	W = aG & 128
v:
	if W != 0 {
		goto w
	}
	X = 1
x:
	if X != 0 {
		goto y
	}
	I = e
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	Z = I
B:
	J = Z
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	r = d
	z = q
	C = J
	A = f
	B = h
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 4) != 0 {
		goto E
	}
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a0 = *(*float64)(unsafe.Add(a, uint32(i)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = af
	K = aj
	L = ag
	e = a0
	o = ah
	p = ai
	goto d
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = w
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 28
	m.StepsLeft = b
	return 0
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = aq
	goto f
g:
	as = m.G0
	N = as - 16
	m.G0 = N
	k = base.B2i32(c == 0)
	g = N
	goto h
i:
	if k != 0 {
		r = c
		z = k
		C = e
		A = o
		B = p
		goto b
	}
	if c&3 != 0 {
		r = c
		z = k
		C = e
		A = o
		B = p
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		r = c
		z = k
		C = e
		A = o
		B = p
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = O & -2
	D = P
	f = P
	h = O
	goto j
k:
	y = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 25603556 {
		R = y
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if E != 0 {
		y = E
		goto H
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, f, 25603556)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = c
		t = F
		x = e
		u = f
		v = h
		w = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = c + 20
	T = h & 1
	if T != 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	U = aA
J:
	d = U
	G = T
	goto r
I:
	U = S
	goto J
s:
	m.StepsLeft = b - 1
	aC = Fn513(m, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aD = m.G1
	if aD == V {
		s = d
		t = G
		x = e
		u = f
		v = h
		w = V
		goto a
	}
	q = aC
	goto t
u:
	W = f
	goto v
w:
	X = aE
	goto x
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	H = e
L:
	aJ = m.G1
	if aJ == 0 {
		J = H
		goto C
	}
	I = H
	goto z
K:
	m.StepsLeft = b - 1
	a1 = Fn517(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = d
		t = q
		x = e
		u = f
		v = h
		w = 2
		goto a
	}
	H = a1
	goto L
A:
	m.StepsLeft = b - 1
	a2 = Fn520(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		s = d
		t = q
		x = I
		u = f
		v = h
		w = 3
		goto a
	}
	Z = a2
	goto B
D:
	m.StepsLeft = b - 1
	Fn521(m, q, J, g+12, g+8, g+4)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 16
	Y = 1
	m.StepsLeft = b
	return aN<<(uint(Y)%32) | Y
E:
	m.StepsLeft = b - 1
	Fn5140(m, r, 25261850)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = r
		t = z
		x = C
		u = A
		v = B
		w = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Z, aa, ab, ac, ad, n, ae, af, ag, ah, e, i, x, H, ai int32
	var aj, ak, al, am, an, ao, d, ap, aq, I, J, j, ar, as, K, o int32
	var at, L, N, au, av, c, aw, ax, p, ay, az, O, aA, q, aB, aC int32
	var aD, k, aE, P, aF, Q, aG, aH, y, aI, r, aJ, R, aK, aL, s int32
	var aM, aN, aO, z, aP, l, t, aQ, S, aR, aS, aT, aU, aV, A, aW int32
	var aX, aY, u, B, C, aZ, a0, a1, a2, a3, a4, a5, D, a6, T, a7 int32
	var a8, E, a9, U, ba, bb, V, W, bc, bd, be, bf, bg, bh, F, bi int32
	var bj, bk, bl, bm, X, Y, bn, bo, G, bp, bq, br, f, g, h, bs int32
	var bt, bu, bv, bw, bx, v, by, bz, bA int32
	w = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	e = l0
	i = l1
	x = l2
	H = w
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	d = w
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	J = w
	j = H
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	o = e
k:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(d == L) != 0 {
		goto l
	}
	c = i
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	p = o
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	q = p
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	k = q
s:
	aE = m.G1
	if k != 0 {
		goto t
	}
	P = 1
u:
	if P != 0 {
		goto v
	}
	r = k
w:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	s = r
y:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 4) != 0 {
		goto z
	}
	z = s
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	l = z
	t = c
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	X = l
	Y = t
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	G = X
H:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = ae
	i = af
	x = ag
	H = ah
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = h
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	d = ao
	goto g
h:
	aq = m.G0
	I = aq - 16
	m.G0 = I
	J = base.B2i32(e < 0)
	j = I
	goto i
j:
	if J != 0 {
		l = e
		t = i
		goto b
	}
	if e != 0 {
		goto L
	}
	K = 3
M:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	o = K
	goto k
L:
	if e != 1 {
		l = e
		t = i
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	K = as
	goto M
l:
	N = 1
	m.StepsLeft = b - 1
	au = Fn10915(m, o, 42, N, j)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == N {
		f = o
		g = i
		h = 0
		goto a
	}
	c = au
	goto m
n:
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	p = ax
	goto o
p:
	m.StepsLeft = b - 1
	az = Fn7675(m, c, p)
	a = m.M
	b = m.StepsLeft
	O = 1
	aA = m.G1
	if aA == O {
		f = p
		g = c
		h = O
		goto a
	}
	q = az
	goto q
r:
	aC = base.B2i32(q == 0)
	if q == 0 {
		X = aC
		Y = c
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, _consts[13]))
	k = aD
	goto s
t:
	P = aE
	goto u
v:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	y = k
O:
	aI = m.G1
	if aI == 0 {
		goto P
	}
Q:
	r = y
	goto w
N:
	Q = 2
	m.StepsLeft = b - 1
	aG = Fn10027(m, 25328976, Q)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		f = k
		g = c
		h = Q
		goto a
	}
	y = aG
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[13])) = y
	goto Q
x:
	R = 0
	m.StepsLeft = b - 1
	aK = Fn10915(m, c, r, R, R)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		f = r
		g = c
		h = 3
		goto a
	}
	s = aK
	goto y
z:
	m.StepsLeft = b - 1
	aN = Fn437(m, x, s)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		f = s
		g = c
		h = 4
		goto a
	}
	z = aN
	goto A
B:
	m.G0 = j + 16
	m.StepsLeft = b
	return z
C:
	S = 0
	aR = m.G1
	if aR == 2 {
		goto R
	}
	u = l
	B = S
	C = 1
S:
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	D = S
U:
	a6 = m.G1
	T = 0
	if base.B2i32(a6 == T)|base.B2i32(D == T) != 0 {
		goto V
	}
	E = u
W:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(D == 1) != 0 {
		goto X
	}
Y:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
aa:
	bl = m.G1
	if bl == 1 {
		f = l
		g = t
		h = 5
		goto a
	}
	goto D
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	u = aW
	B = aX
	C = aY
	goto S
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = W
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	goto aa
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	D = a5
	goto U
V:
	m.StepsLeft = b - 1
	a7 = Fn10881(m, u, B, C)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		V = u
		W = 0
		goto c
	}
	E = a7
	goto W
X:
	m.StepsLeft = b - 1
	Fn5273(m, E)
	a = m.M
	b = m.StepsLeft
	U = 1
	ba = m.G1
	if ba == U {
		V = E
		W = U
		goto c
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bo = *(*int32)(unsafe.Add(a, _consts[11]))
	G = bo
	goto H
I:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25298835, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		f = G
		g = Y
		h = 6
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn513(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, as, at, au, av, aw, f, ax, ay, az, aA, aB, b, A, B, C int32
	var r, aC, aD, aE, aF, aG, aH, aI, s, aJ, aK, D, E, n, o, g int32
	var aL, aM, aN, F, h, k, c, aO, G, aP, aQ, H, I, aR, d, J int32
	var aS, K, L, N, O, aT, aU, t, u, aV, P, Q, R, S, aW, aX int32
	var v, T, U, V, W, X, Y, aY, w, Z, aa, aZ, ab, a0, a1, ac int32
	var a2, a3, x, ad, ae, l, af, ag, y, ah, ai, a4, aj, ak, al, z int32
	var a5, am, an, ao, ap, a6, a7, a8, a9, ba, bb, i, bc, bd, be int32
	var bf, p, bg, q, aq, ar float64
	j = 0
	as = m.G1
	if as == 2 {
		goto c
	}
	b = l0
	A = j
	B = j
	C = j
	r = j
	p = float64(0)
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	s = j
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	n = A
	o = B
	g = C
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	h = n
	k = o
	c = r
j:
	aO = m.G1
	G = 0
	if base.B2i32(aO == G)|base.B2i32(s == G) != 0 {
		goto k
	}
	q = p
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	w = h
	Z = k
	aa = c
	aq = q
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	al = w
r:
	z = al
a:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*float64)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ax
	A = aB
	B = ay
	C = az
	r = aA
	p = bf
	goto d
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ap
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*float64)(unsafe.Add(a, uint32(i)+20)) = ar
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 28
	m.StepsLeft = e
	return 0
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = aI
	goto f
g:
	aK = m.G0
	D = aK - 16
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	n = E
	o = E & 128
	g = D
	goto h
i:
	if o != 0 {
		w = n
		Z = o
		aa = r
		aq = p
		goto n
	}
	if n&1 == 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
		F = *(*int32)(unsafe.Add(a, uint32(b)+20))
		h = int32(uint32(F)>>17) & 31
		k = aN
		c = int32(uint32(F)>>22) & 15
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = aM
	goto a
k:
	m.StepsLeft = e - 1
	bg = Fn517(m, b)
	a = m.M
	e = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		am = h
		an = k
		ao = c
		ar = p
		ap = 0
		goto b
	}
	q = bg
	goto l
m:
	H = g + 12
	I = g + 8
	aR = base.B2i32(c < 3)
	d = k - aR
	if base.F64_eq(q, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto t
	}
	if c < 3 {
		goto u
	}
	u = c
v:
	aV = base.I32_div_s(u*979-2919, int32(32))
	P = d * 1461
	Q = 2
	if d < 0 {
		goto w
	}
	R = int32(uint32(P) >> (uint(Q) % 32))
x:
	if d < 0 {
		goto y
	}
	aX = base.I32_div_u_s(d, int32(100))
	v = aX
z:
	T = h + aV + R - v + v>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(T), q) != 0 {
		goto A
	}
	W = T
	X = 1
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = X
	*(*int32)(unsafe.Add(a, uint32(H))) = W
C:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY | 1
	z = Y
	goto a
t:
	if c < 3 {
		goto D
	}
	J = c
E:
	aS = base.I32_div_s(J*979-2919, int32(32))
	K = d * 1461
	L = 2
	if d < 0 {
		goto F
	}
	N = int32(uint32(K) >> (uint(L) % 32))
G:
	if d < 0 {
		goto H
	}
	aU = base.I32_div_u_s(d, int32(100))
	t = aU
I:
	*(*int32)(unsafe.Add(a, uint32(H))) = h + aS + N - t + t>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto C
D:
	J = c + 12
	goto E
F:
	N = K >> (uint(L) % 32)
	goto G
H:
	O = -1
	aT = base.I32_div_u_s(d^O, int32(100))
	t = aT ^ O
	goto I
u:
	u = c + 12
	goto v
w:
	R = P >> (uint(Q) % 32)
	goto x
y:
	S = -1
	aW = base.I32_div_u_s(d^S, int32(100))
	v = aW ^ S
	goto z
A:
	U = 0
	if c < 3 {
		goto J
	}
	V = U
K:
	W = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(k+V+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(u+1), float64(30.6001)))), base.F64_convert_i32_s(h)), float64(-1524)))
	X = U
	goto B
J:
	V = -1
	goto K
o:
	m.StepsLeft = e - 1
	Fn523(m, b)
	a = m.M
	e = m.StepsLeft
	ab = 1
	a0 = m.G1
	if a0 == ab {
		am = w
		an = Z
		ao = aa
		ar = aq
		ap = ab
		goto b
	}
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac&2 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac | 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = 63
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = x&ad - ae + int32(uint32(x)>>12)&31*3600 + int32(uint32(x)>>6)&ad*60
	af = 86400
	if 86399 < uint32(l) {
		goto M
	}
	ag = l
N:
	if l < 0 {
		goto O
	}
	y = ag
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ah = y
	ai = ae
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = ah + ai
	if aj < 0 {
		goto R
	}
	ak = base.B2i32(86399 < uint32(aj))
S:
	al = a4 + ak
	goto r
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = a3
	ai = a2
	goto Q
M:
	ag = l - af
	goto N
O:
	y = l + af
	goto P
R:
	ak = -1
	goto S
s:
	m.G0 = g + 16
	m.StepsLeft = e
	return z
}
func Fn530(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, am, an, ao, ap, aq, f, ar, as, at, au, av, aw, I, c, V int32
	var W, l, n, ax, ay, az, aA, aB, aC, aD, o, aE, aF, p, g, d int32
	var aG, aH, X, Y, J, h, i, aI, s, K, L, aJ, Z, aK, aL, aa int32
	var aM, ab, aN, ac, t, u, aO, aP, ad, aQ, v, aR, aS, e, aT, N int32
	var aU, aV, aW, aX, aY, w, aZ, a0, a1, a2, x, O, ae, af, a3, a4 int32
	var a5, a6, a7, a8, a9, ag, ba, bb, bc, P, Q, bd, ah, be, bf, ai int32
	var bg, bh, bi, bj, bk, bl, bm, y, bn, bo, bp, aj, bq, R, br, bs int32
	var S, bt, ak, T, U, al, bu, q, bv, bw, z, bx, r, A, B, C int32
	var by, bz, bA, D, E, F, G, H, bB, bC, bD, bE, bF, bG, j, bH int32
	var bI, bJ int32
	k = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	I = l0
	c = l1
	V = k
	W = k
	l = k
	n = k
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	o = k
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	g = V
	d = W
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	J = g
	h = l
	i = n
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	L = J
o:
	aJ = m.G1
	Z = 0
	if base.B2i32(aJ == Z)|base.B2i32(o == Z) != 0 {
		goto p
	}
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	aa = L
s:
	aM = m.G1
	if aM == 0 {
		goto t
	}
	t = c
	u = aa
u:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	v = u
w:
	aR = m.G1
	if aR == 0 {
		goto x
	}
	e = t
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	R = v
A:
	br = m.G1
	if br == 0 {
		goto B
	}
	r = e
	A = R
	B = h
	C = i
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 3) != 0 {
		goto C
	}
D:
	bA = m.G1
	if bA == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = ar
	c = aw
	V = at
	W = as
	l = au
	n = av
	goto g
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = H
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = G
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	m.StepsLeft = b
	return 0
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	o = aD
	goto i
j:
	aF = m.G0
	p = aF - 128
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 16
	g = base.B2i32(c == 0)
	d = p
	goto k
l:
	if g != 0 {
		r = c
		A = g
		B = l
		C = n
		goto c
	}
	if c&3 != 0 {
		r = c
		A = g
		B = l
		C = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		r = c
		A = g
		B = l
		C = n
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = X & -2
	J = Y
	h = X
	i = Y
	goto m
n:
	s = J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 25603556 {
		aa = s
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if K != 0 {
		s = K
		goto F
	}
	L = K
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, i, 25603556)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		D = c
		E = L
		F = h
		G = i
		H = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ab = c + 20
	if h&1 == 0 {
		goto G
	}
	ac = ab
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25603848
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	t = d + 12
	u = d + 4
	goto u
G:
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aN
	goto H
v:
	m.StepsLeft = b - 1
	aP = Fn562(m, t, I, u)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aQ = m.G1
	if aQ == ad {
		D = t
		E = u
		F = h
		G = i
		H = ad
		goto a
	}
	v = aP
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 124
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aS
	goto y
z:
	N = 0
	aU = m.G1
	if aU == 2 {
		goto I
	}
	x = e
	O = v
	ae = N
	af = N
J:
	a3 = m.G1
	if a3 == 2 {
		goto K
	}
	ag = N
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	P = ae
	Q = af
N:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(ag == ah) != 0 {
		goto O
	}
	ai = x
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = m.G1
	if bq == 1 {
		D = e
		E = v
		F = h
		G = i
		H = 2
		goto a
	}
	R = aj
	goto A
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aZ
	O = a0
	ae = a2
	af = a1
	goto J
R:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	aj = 0
	goto e
K:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ag = a9
	goto L
M:
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	bc = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	P = bb
	Q = bc
	goto N
O:
	m.StepsLeft = b - 1
	be = Fn9554(m, P, x, O, Q)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto R
	}
	ai = be
	goto P
Q:
	aj = ai
	goto e
B:
	if d+16 != e {
		goto S
	}
T:
	m.G0 = d + 128
	m.StepsLeft = b
	return R
S:
	bs = m.G0
	S = bs - 16
	m.G0 = S
	if e == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	if bt != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = S + 16
	goto T
U:
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	if ak == 0 {
		goto V
	}
	q = ak
W:
	if q == 0 {
		z = q
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
	if bv != 0 {
		z = q
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn5763(m, bw, e)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	bx = Fn5645(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, bx, e)
	a = m.M
	b = m.StepsLeft
	goto d
V:
	m.StepsLeft = b - 1
	T = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	U = 0
	if T == U {
		z = U
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if al == 0 {
		z = U
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(al+12)))
	q = bu
	goto W
C:
	m.StepsLeft = b - 1
	Fn5140(m, r, 25261850)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		D = r
		E = A
		F = B
		G = C
		H = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, cr, cs, ct, cu, cv, V, cw, cx, cy, cz, u, W, aU, X, cA int32
	var cB, cC, cD, cE, cF, cG, e, cH, bq, aV, cI, cJ, cK, cL, cM, Y int32
	var cN, cO, cP, cQ, f, c, br, bs, cR, cS, cT, cU, cV, cW, cX, aW int32
	var cY, bt, v, o, cZ, c0, aX, aY, w, c1, bu, bv, aZ, bw, c2, a0 int32
	var c3, a1, a2, c4, c5, Z, aa, a3, ab, c6, bx, c7, c8, by, x, y int32
	var p, z, c9, bz, bA, bB, bC, da, db, a4, dc, bD, dd, de, bE, bF int32
	var bG, bH, bI, df, dg, dh, di, dj, dk, ac, dl, dm, dn, bJ, do, h int32
	var dp, bK, a5, dq, dr, ds, dt, du, ad, dv, dw, dx, dy, g, d, bL int32
	var bM, dz, dA, dB, dC, dD, dE, dF, a6, dG, bN, A, q, dH, dI, a7 int32
	var a8, B, dJ, bO, bP, a9, bQ, dK, ba, dL, bb, bc, dM, dN, ae, af int32
	var bd, ag, dO, bR, dP, dQ, bS, C, D, r, E, dR, bT, bU, bV, bW int32
	var dS, dT, be, dU, bX, dV, dW, bY, bZ, b0, b1, b2, dX, dY, dZ, d0 int32
	var d1, d2, ah, d3, d4, d5, b3, b4, d6, i, d7, ai, d8, d9, L, ea int32
	var b5, eb, ec, ed, bf, ee, bg, ef, eg, N, eh, O, ei, ej, ek, el int32
	var em, F, en, eo, ep, eq, er, es, bh, G, aj, b6, ak, al, et, eu int32
	var ev, ew, ex, ey, ez, P, eA, eB, am, an, s, eC, b7, eD, eE, b8 int32
	var eF, eG, ao, eH, b9, eI, eJ, bi, ca, eK, eL, cb, cc, eM, ap, aq int32
	var ar, eN, eO, eP, Q, eQ, bj, eR, eS, as, eT, eU, eV, at, eW, cd int32
	var au, av, aw, ax, ay, eX, eY, eZ, e0, e1, e2, H, e3, e4, e5, ce int32
	var e6, az, e7, e8, e9, cf, cg, aA, fa, fb, R, fc, ch, fd, fe, ff int32
	var bk, fg, bl, fh, fi, aB, fj, S, fk, fl, fm, fn, fo, I, fp, fq int32
	var fr, fs, ft, fu, bm, J, aC, ci, aD, aE, fv, fw, fx, fy, fz, fA int32
	var fB, T, fC, fD, aF, aG, t, fE, cj, fF, fG, ck, fH, fI, aH, fJ int32
	var cl, fK, fL, bn, cm, fM, fN, cn, co, fO, aI, aJ, aK, fP, fQ, fR int32
	var U, fS, bo, fT, fU, aL, fV, fW, fX, aM, fY, cp, aN, aO, aP, aQ int32
	var aR, fZ, f0, f1, f2, f3, f4, K, f5, f6, f7, cq, f8, bp, f9, ga int32
	var gb, gc, j, k, l, n, gd, ge, gf, gg, gh, gi, aS, gj, gk, gl int32
	_ = ga
	aT = 0
	cr = m.G1
	if cr == 2 {
		goto n
	}
	u = l0
	W = l1
	aU = aT
	X = aT
o:
	cA = m.G1
	if cA == 2 {
		goto p
	}
	e = aT
q:
	cH = m.G1
	bq = 0
	if base.B2i32(cH == bq)|base.B2i32(e == bq) != 0 {
		goto r
	}
	h = aU
s:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	i = X
u:
	d7 = m.G1
	if d7 != 0 {
		goto v
	}
	ai = base.B2i32(h == 2)
w:
	d8 = m.G1
	if d8 == 0 {
		goto x
	}
	L = ai
y:
	ea = m.G1
	if L != 0 {
		goto z
	}
	b5 = 1
A:
	if b5 != 0 {
		goto B
	}
	bg = L
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	N = bg
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	az = h
G:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	cf = N
I:
	cg = cf
	aA = az
J:
	fa = m.G1
	if fa == 0 {
		goto K
	}
	R = cg
L:
	fc = m.G1
	if R != 0 {
		goto M
	}
	ch = 1
N:
	if ch != 0 {
		goto O
	}
	bl = R
P:
	fh = m.G1
	if fh == 0 {
		goto Q
	}
	aB = bl
R:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	bp = aA
T:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
V:
	gc = m.G1
	if gc == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	cx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(V)+4))
	u = cw
	W = cz
	aU = cx
	X = cy
	goto o
a:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = n
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = l
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 16
	m.StepsLeft = b
	return 0
p:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	e = cG
	goto q
r:
	aV = 0
	cI = m.G1
	if cI == 2 {
		goto X
	}
	f = 1
	c = u
	br = aV
	bs = aV
Y:
	cR = m.G1
	if cR == 2 {
		goto Z
	}
	aW = aV
aa:
	cY = m.G1
	if cY == 0 {
		goto ab
	}
	v = br
	o = bs
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	Z = f
	aa = c
	a3 = v
	ab = o
ae:
	c6 = m.G1
	bx = 0
	if base.B2i32(c6 == bx)|base.B2i32(aW == bx) != 0 {
		goto af
	}
	by = a3
ag:
	x = Z
	y = aa
	p = by
	z = ab
b:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	bz = x
	bA = y
	bB = p
	bC = z
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
	a4 = bz
ak:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aW == 1) != 0 {
		goto al
	}
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	do = m.G1
	if do == 1 {
		j = u
		k = aU
		l = X
		n = 0
		goto a
	}
	h = bJ
	goto s
X:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f = cN
	c = cQ
	br = cO
	bs = cP
	goto Y
g:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bI
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bE
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bH
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bJ = 0
	goto f
Z:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aW = cX
	goto aa
ab:
	bt = 2
	v = bt
	o = base.B2i32(c == bt)
	goto ac
ad:
	if o != 0 {
		x = f
		y = c
		p = v
		z = o
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if c0 == 0 {
		bz = f
		bA = c
		bB = v
		bC = o
		goto ai
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aX <= f {
		x = f
		y = c
		p = v
		z = o
		goto b
	}
	if f < 0 {
		goto ao
	}
	w = f
ap:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c1&32 == 0 {
		goto aq
	}
	bw = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c2+w<<(uint(bw)%32))))
	if a0 == -1 {
		x = w
		y = c
		p = bw
		z = a0
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	a1 = a0
	a2 = c3
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a2+w<<2)))
	Z = c5 - a1
	aa = c4
	a3 = a2
	ab = a1
	goto ae
ao:
	aY = f + aX
	if aY <= 0 {
		x = aY
		y = c
		p = v
		z = o
		goto b
	}
	w = aY
	goto ap
aq:
	bu = 2
	bv = c + 36
	aZ = *(*int32)(unsafe.Add(a, uint32(bv+w<<(uint(bu)%32))))
	if aZ == -1 {
		x = w
		y = c
		p = bu
		z = aZ
		goto b
	}
	a1 = aZ
	a2 = bv + aX<<2
	goto ar
af:
	m.StepsLeft = b - 1
	c7 = Fn9671(m, aa, ab, Z)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bE = Z
		bF = aa
		bG = a3
		bH = ab
		bI = 0
		goto g
	}
	by = c7
	goto ag
ah:
	bJ = p
	goto f
aj:
	db = *(*int32)(unsafe.Add(a, _consts[11]))
	a4 = db
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5099(m, a4, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dd = m.G1
	if dd == bD {
		bE = a4
		bF = bA
		bG = bB
		bH = bC
		bI = bD
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bK = 2
	a5 = 0
	dq = m.G1
	if dq == bK {
		goto as
	}
	g = bK
	d = u
	bL = a5
	bM = a5
at:
	dz = m.G1
	if dz == 2 {
		goto au
	}
	a6 = a5
av:
	dG = m.G1
	if dG == 0 {
		goto aw
	}
	A = bL
	q = bM
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	ae = g
	af = d
	bd = A
	ag = q
az:
	dO = m.G1
	bR = 0
	if base.B2i32(dO == bR)|base.B2i32(a6 == bR) != 0 {
		goto aA
	}
	bS = bd
aB:
	C = ae
	D = af
	r = bS
	E = ag
c:
	dR = m.G1
	if dR == 0 {
		goto aC
	}
	bT = C
	bU = D
	bV = r
	bW = E
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	be = bT
aF:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(a6 == 1) != 0 {
		goto aG
	}
aH:
	dW = m.G1
	if dW == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b4 = 1
	d6 = m.G1
	if d6 == b4 {
		j = u
		k = h
		l = X
		n = b4
		goto a
	}
	i = b3
	goto u
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ad)))
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = dv
	d = dy
	bL = dw
	bM = dx
	goto at
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = b2
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b1
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	b3 = 0
	goto h
au:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a6 = dF
	goto av
aw:
	bN = 2
	A = bN
	q = base.B2i32(d == bN)
	goto ax
ay:
	if q != 0 {
		C = g
		D = d
		r = A
		E = q
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dI == 0 {
		bT = g
		bU = d
		bV = A
		bW = q
		goto aD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a7 <= g {
		C = g
		D = d
		r = A
		E = q
		goto c
	}
	if g < 0 {
		goto aJ
	}
	B = g
aK:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dJ&32 == 0 {
		goto aL
	}
	bQ = 2
	dK = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ba = *(*int32)(unsafe.Add(a, uint32(dK+B<<(uint(bQ)%32))))
	if ba == -1 {
		C = B
		D = d
		r = bQ
		E = ba
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bb = ba
	bc = dL
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dN = *(*int32)(unsafe.Add(a, uint32(bc+B<<2)))
	ae = dN - bb
	af = dM
	bd = bc
	ag = bb
	goto az
aJ:
	a8 = g + a7
	if a8 <= 0 {
		C = a8
		D = d
		r = A
		E = q
		goto c
	}
	B = a8
	goto aK
aL:
	bO = 2
	bP = d + 36
	a9 = *(*int32)(unsafe.Add(a, uint32(bP+B<<(uint(bO)%32))))
	if a9 == -1 {
		C = B
		D = d
		r = bO
		E = a9
		goto c
	}
	bb = a9
	bc = bP + a7<<2
	goto aM
aA:
	m.StepsLeft = b - 1
	dP = Fn9671(m, af, ag, ae)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bY = ae
		bZ = af
		b0 = bd
		b1 = ag
		b2 = 0
		goto i
	}
	bS = dP
	goto aB
aC:
	b3 = r
	goto h
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[11]))
	be = dT
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5099(m, be, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dV = m.G1
	if dV == bX {
		bY = be
		bZ = bU
		b0 = bV
		b1 = bW
		b2 = bX
		goto i
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ai = u
	goto w
x:
	if ai != 0 {
		cg = ai
		aA = h
		goto J
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[18]))
	L = d9
	goto y
z:
	b5 = ea
	goto A
B:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 2) != 0 {
		goto aN
	}
	bf = L
aO:
	ee = m.G1
	if ee == 0 {
		goto aP
	}
aQ:
	bg = bf
	goto C
aN:
	m.StepsLeft = b - 1
	ec = Fn10027(m, 25228254, 3)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = L
		k = h
		l = i
		n = 2
		goto a
	}
	bf = ec
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[18])) = bf
	goto aQ
D:
	m.StepsLeft = b - 1
	eg = Fn10035(m, bg)
	a = m.M
	b = m.StepsLeft
	N = eg
	goto E
F:
	O = 0
	ei = m.G1
	if ei == 2 {
		goto aR
	}
	bh = h
	G = 10
	aj = O
	b6 = O
	ak = O
	al = O
aS:
	et = m.G1
	if et == 2 {
		goto aT
	}
	P = O
aU:
	eA = m.G1
	if eA == 0 {
		goto aV
	}
	an = bh
	s = b6
aW:
	eC = m.G1
	b7 = 0
	if base.B2i32(eC == b7)|base.B2i32(P == b7) != 0 {
		goto aX
	}
	b8 = an
aY:
	eF = m.G1
	if eF == 0 {
		goto aZ
	}
	ao = b8
a0:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(P == 1) != 0 {
		goto a1
	}
a2:
	eJ = m.G1
	if eJ == 0 {
		goto a3
	}
	ap = ao
	aq = ak
	ar = al
a4:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(P == 2) != 0 {
		goto a5
	}
	Q = ap
a6:
	eQ = m.G1
	if eQ != 0 {
		goto a7
	}
	bj = base.B2i32(aj == 0)
a8:
	eR = m.G1
	if eR == 0 {
		goto a9
	}
	as = Q
ba:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(P == 3) != 0 {
		goto bb
	}
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	at = as
j:
	eW = m.G1
	if eW == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e6 = m.G1
	if e6 == 1 {
		j = N
		k = h
		l = i
		n = 3
		goto a
	}
	az = ce
	goto G
aR:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(F)))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	er = *(*int32)(unsafe.Add(a, uint32(F)+20))
	es = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bh = en
	G = es
	aj = eo
	b6 = ep
	ak = eq
	al = er
	goto aS
d:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ay
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ax
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 24
	ce = 0
	goto k
aT:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	P = ez
	goto aU
aV:
	eB = m.G0
	am = eB - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bh
	an = am + 12
	s = am
	goto aW
aX:
	m.StepsLeft = b - 1
	eD = Fn9649(m, an)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		au = an
		av = G
		aw = ak
		ax = al
		ay = 0
		goto d
	}
	b8 = eD
	goto aY
aZ:
	eG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ao = eG
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn9654(m, ao)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eI = m.G1
	if eI == b9 {
		au = ao
		av = G
		aw = ak
		ax = al
		ay = b9
		goto d
	}
	goto a2
a3:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = bi + 16
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if eK&32 != 0 {
		goto bf
	}
	cb = ca
bg:
	if aj != 0 {
		goto bh
	}
	cc = s + 8
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	ap = eM
	aq = cb
	ar = cc
	goto a4
bf:
	eL = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = eL
	goto bg
bh:
	cc = 0
	goto bi
a5:
	m.StepsLeft = b - 1
	eO = Fn4270(m, aq, ap, ar, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		au = ap
		av = G
		aw = aq
		ax = ar
		ay = 2
		goto d
	}
	Q = eO
	goto a6
a7:
	bj = G
	goto a8
a9:
	if bj != 0 {
		at = Q
		goto j
	}
	if Q != 2 {
		at = Q
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	as = eS
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4277(m, as)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		au = as
		av = bj
		aw = aq
		ax = ar
		ay = 3
		goto d
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.G0 = s + 16
	if at == 2 {
		goto bj
	}
	cd = at
bk:
	ce = cd
	goto k
bj:
	cd = 1
	goto bk
H:
	m.StepsLeft = b - 1
	e8 = Fn6067(m, W, N, az)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		j = N
		k = az
		l = i
		n = 4
		goto a
	}
	cf = e8
	goto I
K:
	fb = *(*int32)(unsafe.Add(a, _consts[19]))
	R = fb
	goto L
M:
	ch = fc
	goto N
O:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 5) != 0 {
		goto bl
	}
	bk = R
bm:
	fg = m.G1
	if fg == 0 {
		goto bn
	}
bo:
	bl = bk
	goto P
bl:
	m.StepsLeft = b - 1
	fe = Fn10027(m, 25170281, 4)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		j = R
		k = aA
		l = i
		n = 5
		goto a
	}
	bk = fe
	goto bm
bn:
	*(*int32)(unsafe.Add(a, _consts[19])) = bk
	goto bo
Q:
	m.StepsLeft = b - 1
	fi = Fn10035(m, bl)
	a = m.M
	b = m.StepsLeft
	aB = fi
	goto R
S:
	S = 0
	fk = m.G1
	if fk == 2 {
		goto bp
	}
	bm = i
	J = 10
	aC = S
	ci = S
	aD = S
	aE = S
bq:
	fv = m.G1
	if fv == 2 {
		goto br
	}
	T = S
bs:
	fC = m.G1
	if fC == 0 {
		goto bt
	}
	aG = bm
	t = ci
bu:
	fE = m.G1
	cj = 0
	if base.B2i32(fE == cj)|base.B2i32(T == cj) != 0 {
		goto bv
	}
	ck = aG
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	aH = ck
by:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(T == 1) != 0 {
		goto bz
	}
bA:
	fL = m.G1
	if fL == 0 {
		goto bB
	}
	aI = aH
	aJ = aD
	aK = aE
bC:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(T == 2) != 0 {
		goto bD
	}
	U = aI
bE:
	fS = m.G1
	if fS != 0 {
		goto bF
	}
	bo = base.B2i32(aC == 0)
bG:
	fT = m.G1
	if fT == 0 {
		goto bH
	}
	aL = U
bI:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(T == 3) != 0 {
		goto bJ
	}
bK:
	fX = m.G1
	if fX == 0 {
		goto bL
	}
	aM = aL
l:
	fY = m.G1
	if fY == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f8 = m.G1
	if f8 == 1 {
		j = aB
		k = aA
		l = i
		n = 6
		goto a
	}
	bp = cq
	goto T
bp:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 24
	fo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	fq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bm = fp
	J = fu
	aC = fq
	ci = fr
	aD = fs
	aE = ft
	goto bq
e:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = aR
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aQ
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 24
	cq = 0
	goto m
br:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	T = fB
	goto bs
bt:
	fD = m.G0
	aF = fD - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bm
	aG = aF + 12
	t = aF
	goto bu
bv:
	m.StepsLeft = b - 1
	fF = Fn9649(m, aG)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		aN = aG
		aO = J
		aP = aD
		aQ = aE
		aR = 0
		goto e
	}
	ck = fF
	goto bw
bx:
	fI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aH = fI
	goto by
bz:
	m.StepsLeft = b - 1
	Fn9654(m, aH)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fK = m.G1
	if fK == cl {
		aN = aH
		aO = J
		aP = aD
		aQ = aE
		aR = cl
		goto e
	}
	goto bA
bB:
	bn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cm = bn + 16
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if fM&32 != 0 {
		goto bN
	}
	cn = cm
bO:
	if aC != 0 {
		goto bP
	}
	co = t + 8
bQ:
	fO = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	aI = fO
	aJ = cn
	aK = co
	goto bC
bN:
	fN = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fN
	goto bO
bP:
	co = 0
	goto bQ
bD:
	m.StepsLeft = b - 1
	fQ = Fn4270(m, aJ, aI, aK, 0, J, 7)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		aN = aI
		aO = J
		aP = aJ
		aQ = aK
		aR = 2
		goto e
	}
	U = fQ
	goto bE
bF:
	bo = J
	goto bG
bH:
	if bo != 0 {
		aM = U
		goto l
	}
	if U != 2 {
		aM = U
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = fU
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4277(m, aL)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aN = aL
		aO = bo
		aP = aJ
		aQ = aK
		aR = 3
		goto e
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.G0 = t + 16
	if aM == 2 {
		goto bR
	}
	cp = aM
bS:
	cq = cp
	goto m
bR:
	cp = 1
	goto bS
U:
	m.StepsLeft = b - 1
	ga = Fn6067(m, W, aB, bp)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = aB
		k = bp
		l = i
		n = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b
	return 1
}
func Fn590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, cp, cq, cr, cs, ct, W, cu, cv, cw, cx, t, X, Y, aS, cy int32
	var cz, cA, cB, cC, cD, cE, e, cF, bp, aT, cG, cH, cI, cJ, cK, Z int32
	var cL, cM, cN, cO, f, c, bq, br, cP, cQ, cR, cS, cT, cU, cV, aU int32
	var cW, bs, u, n, cX, cY, aV, aW, v, cZ, bt, bu, aX, bv, c0, aY int32
	var c1, aZ, a0, c2, c3, aa, ab, a1, ac, c4, bw, c5, c6, bx, w, x int32
	var o, y, c7, by, bz, bA, bB, c8, c9, a2, da, bC, db, dc, bD, bE int32
	var bF, bG, bH, dd, de, df, dg, dh, di, ad, dj, dk, dl, bI, dm, z int32
	var dn, bJ, a3, do, dp, dq, dr, ds, ae, dt, du, dv, dw, g, d, bK int32
	var bL, dx, dy, dz, dA, dB, dC, dD, a4, dE, bM, A, p, dF, dG, a5 int32
	var a6, B, dH, bN, bO, a7, bP, dI, a8, dJ, a9, ba, dK, dL, af, ag int32
	var bb, ah, dM, bQ, dN, dO, bR, C, D, q, E, dP, bS, bT, bU, bV int32
	var dQ, dR, bc, dS, bW, dT, dU, bX, bY, bZ, b0, b1, dV, dW, dX, dY int32
	var dZ, d0, ai, d1, d2, d3, b2, b3, d4, h, d5, d6, N, d7, b4, d8 int32
	var d9, ea, bd, eb, be, ec, ed, O, ee, P, ef, eg, eh, ei, ej, F int32
	var ek, el, em, en, eo, ep, bf, G, aj, b5, ak, al, eq, er, es, et int32
	var eu, ev, ew, Q, ex, ey, am, an, r, ez, b6, eA, eB, b7, eC, eD int32
	var ao, eE, b8, eF, eG, bg, b9, eH, eI, ca, cb, eJ, ap, aq, ar, eK int32
	var eL, eM, R, eN, bh, eO, eP, as, eQ, eR, eS, at, eT, cc, au, av int32
	var aw, ax, ay, eU, eV, eW, eX, eY, eZ, H, e0, e1, e2, cd, e3, I int32
	var e4, e5, e6, ce, e7, bi, e8, e9, S, fa, cf, fb, fc, fd, bj, fe int32
	var bk, ff, fg, az, fh, T, fi, fj, fk, fl, fm, J, fn, fo, fp, fq int32
	var fr, fs, bl, K, aA, cg, aB, aC, ft, fu, fv, fw, fx, fy, fz, U int32
	var fA, fB, aD, aE, s, fC, ch, fD, fE, ci, fF, fG, aF, fH, cj, fI int32
	var fJ, bm, ck, fK, fL, cl, cm, fM, aG, aH, aI, fN, fO, fP, V, fQ int32
	var bn, fR, fS, aJ, fT, fU, fV, aK, fW, cn, aL, aM, aN, aO, aP, fX int32
	var fY, fZ, f0, f1, f2, L, f3, f4, f5, co, f6, bo, f7, f8, f9, ga int32
	var i, j, k, l, gb, gc, gd, ge, gf, gg, aQ, gh, gi, gj int32
	_ = f8
	aR = 0
	cp = m.G1
	if cp == 2 {
		goto o
	}
	t = l0
	X = l1
	Y = aR
	aS = aR
p:
	cy = m.G1
	if cy == 2 {
		goto q
	}
	e = aR
r:
	cF = m.G1
	bp = 0
	if base.B2i32(cF == bp)|base.B2i32(e == bp) != 0 {
		goto s
	}
	z = aS
t:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	h = t
v:
	d5 = m.G1
	if d5 == 0 {
		goto w
	}
	N = Y
x:
	d7 = m.G1
	if N != 0 {
		goto y
	}
	b4 = 1
z:
	if b4 != 0 {
		goto A
	}
	be = N
B:
	ec = m.G1
	if ec == 0 {
		goto C
	}
	O = be
D:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	I = z
F:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	ce = O
H:
	e7 = m.G1
	if e7 != 0 {
		goto I
	}
	bi = base.B2i32(h == 2)
J:
	e8 = m.G1
	if e8 == 0 {
		goto K
	}
	S = bi
L:
	fa = m.G1
	if S != 0 {
		goto M
	}
	cf = 1
N:
	if cf != 0 {
		goto O
	}
	bk = S
P:
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	az = bk
R:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	bo = h
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
f:
	ga = m.G1
	if ga == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	cv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = cu
	X = cx
	Y = cv
	aS = cw
	goto p
a:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = l
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = k
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 16
	m.StepsLeft = b
	return 0
q:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	e = cE
	goto r
s:
	aT = 0
	cG = m.G1
	if cG == 2 {
		goto W
	}
	f = 1
	c = t
	bq = aT
	br = aT
X:
	cP = m.G1
	if cP == 2 {
		goto Y
	}
	aU = aT
Z:
	cW = m.G1
	if cW == 0 {
		goto aa
	}
	u = bq
	n = br
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	aa = f
	ab = c
	a1 = u
	ac = n
ad:
	c4 = m.G1
	bw = 0
	if base.B2i32(c4 == bw)|base.B2i32(aU == bw) != 0 {
		goto ae
	}
	bx = a1
af:
	w = aa
	x = ab
	o = bx
	y = ac
b:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
	by = w
	bz = x
	bA = o
	bB = y
ah:
	c8 = m.G1
	if c8 == 0 {
		goto ai
	}
	a2 = by
aj:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aU == 1) != 0 {
		goto ak
	}
al:
	dc = m.G1
	if dc == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		i = t
		j = Y
		k = aS
		l = 0
		goto a
	}
	z = bI
	goto t
W:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = cL
	c = cO
	bq = cM
	br = cN
	goto X
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bH
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bD
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bI = 0
	goto g
Y:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aU = cV
	goto Z
aa:
	bs = 2
	u = bs
	n = base.B2i32(c == bs)
	goto ab
ac:
	if n != 0 {
		w = f
		x = c
		o = u
		y = n
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cY == 0 {
		by = f
		bz = c
		bA = u
		bB = n
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aV <= f {
		w = f
		x = c
		o = u
		y = n
		goto b
	}
	if f < 0 {
		goto an
	}
	v = f
ao:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cZ&32 == 0 {
		goto ap
	}
	bv = 2
	c0 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(c0+v<<(uint(bv)%32))))
	if aY == -1 {
		w = v
		x = c
		o = bv
		y = aY
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aZ = aY
	a0 = c1
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a0+v<<2)))
	aa = c3 - aZ
	ab = c2
	a1 = a0
	ac = aZ
	goto ad
an:
	aW = f + aV
	if aW <= 0 {
		w = aW
		x = c
		o = u
		y = n
		goto b
	}
	v = aW
	goto ao
ap:
	bt = 2
	bu = c + 36
	aX = *(*int32)(unsafe.Add(a, uint32(bu+v<<(uint(bt)%32))))
	if aX == -1 {
		w = v
		x = c
		o = bt
		y = aX
		goto b
	}
	aZ = aX
	a0 = bu + aV<<2
	goto aq
ae:
	m.StepsLeft = b - 1
	c5 = Fn9671(m, ab, ac, aa)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		bD = aa
		bE = ab
		bF = a1
		bG = ac
		bH = 0
		goto h
	}
	bx = c5
	goto af
ag:
	bI = o
	goto g
ai:
	c9 = *(*int32)(unsafe.Add(a, _consts[11]))
	a2 = c9
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5099(m, a2, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	bC = 1
	db = m.G1
	if db == bC {
		bD = a2
		bE = bz
		bF = bA
		bG = bB
		bH = bC
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bJ = 2
	a3 = 0
	do = m.G1
	if do == bJ {
		goto ar
	}
	g = bJ
	d = t
	bK = a3
	bL = a3
as:
	dx = m.G1
	if dx == 2 {
		goto at
	}
	a4 = a3
au:
	dE = m.G1
	if dE == 0 {
		goto av
	}
	A = bK
	p = bL
aw:
	dF = m.G1
	if dF == 0 {
		goto ax
	}
	af = g
	ag = d
	bb = A
	ah = p
ay:
	dM = m.G1
	bQ = 0
	if base.B2i32(dM == bQ)|base.B2i32(a4 == bQ) != 0 {
		goto az
	}
	bR = bb
aA:
	C = af
	D = ag
	q = bR
	E = ah
c:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bS = C
	bT = D
	bU = q
	bV = E
aC:
	dQ = m.G1
	if dQ == 0 {
		goto aD
	}
	bc = bS
aE:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(a4 == 1) != 0 {
		goto aF
	}
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b3 = 1
	d4 = m.G1
	if d4 == b3 {
		i = t
		j = Y
		k = z
		l = b3
		goto a
	}
	h = b2
	goto v
ar:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	g = dt
	d = dw
	bK = du
	bL = dv
	goto as
j:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = b1
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bX
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	b2 = 0
	goto i
at:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a4 = dD
	goto au
av:
	bM = 2
	A = bM
	p = base.B2i32(d == bM)
	goto aw
ax:
	if p != 0 {
		C = g
		D = d
		q = A
		E = p
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dG == 0 {
		bS = g
		bT = d
		bU = A
		bV = p
		goto aC
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a5 <= g {
		C = g
		D = d
		q = A
		E = p
		goto c
	}
	if g < 0 {
		goto aI
	}
	B = g
aJ:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dH&32 == 0 {
		goto aK
	}
	bP = 2
	dI = *(*int32)(unsafe.Add(a, uint32(d+44)))
	a8 = *(*int32)(unsafe.Add(a, uint32(dI+B<<(uint(bP)%32))))
	if a8 == -1 {
		C = B
		D = d
		q = bP
		E = a8
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d+48)))
	a9 = a8
	ba = dJ
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(ba+B<<2)))
	af = dL - a9
	ag = dK
	bb = ba
	ah = a9
	goto ay
aI:
	a6 = g + a5
	if a6 <= 0 {
		C = a6
		D = d
		q = A
		E = p
		goto c
	}
	B = a6
	goto aJ
aK:
	bN = 2
	bO = d + 36
	a7 = *(*int32)(unsafe.Add(a, uint32(bO+B<<(uint(bN)%32))))
	if a7 == -1 {
		C = B
		D = d
		q = bN
		E = a7
		goto c
	}
	a9 = a7
	ba = bO + a5<<2
	goto aL
az:
	m.StepsLeft = b - 1
	dN = Fn9671(m, ag, ah, af)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bX = af
		bY = ag
		bZ = bb
		b0 = ah
		b1 = 0
		goto j
	}
	bR = dN
	goto aA
aB:
	b2 = q
	goto i
aD:
	dR = *(*int32)(unsafe.Add(a, _consts[11]))
	bc = dR
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5099(m, bc, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dT = m.G1
	if dT == bW {
		bX = bc
		bY = bT
		bZ = bU
		b0 = bV
		b1 = bW
		goto j
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d6 = *(*int32)(unsafe.Add(a, _consts[20]))
	N = d6
	goto x
y:
	b4 = d7
	goto z
A:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 2) != 0 {
		goto aM
	}
	bd = N
aN:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
aP:
	be = bd
	goto B
aM:
	m.StepsLeft = b - 1
	d9 = Fn10027(m, 25228254, 3)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		i = h
		j = N
		k = z
		l = 2
		goto a
	}
	bd = d9
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[20])) = bd
	goto aP
C:
	m.StepsLeft = b - 1
	ed = Fn10035(m, be)
	a = m.M
	b = m.StepsLeft
	O = ed
	goto D
E:
	P = 0
	ef = m.G1
	if ef == 2 {
		goto aQ
	}
	bf = z
	G = 10
	aj = P
	b5 = P
	ak = P
	al = P
aR:
	eq = m.G1
	if eq == 2 {
		goto aS
	}
	Q = P
aT:
	ex = m.G1
	if ex == 0 {
		goto aU
	}
	an = bf
	r = b5
aV:
	ez = m.G1
	b6 = 0
	if base.B2i32(ez == b6)|base.B2i32(Q == b6) != 0 {
		goto aW
	}
	b7 = an
aX:
	eC = m.G1
	if eC == 0 {
		goto aY
	}
	ao = b7
aZ:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(Q == 1) != 0 {
		goto a0
	}
a1:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	ap = ao
	aq = ak
	ar = al
a3:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(Q == 2) != 0 {
		goto a4
	}
	R = ap
a5:
	eN = m.G1
	if eN != 0 {
		goto a6
	}
	bh = base.B2i32(aj == 0)
a7:
	eO = m.G1
	if eO == 0 {
		goto a8
	}
	as = R
a9:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(Q == 3) != 0 {
		goto ba
	}
bb:
	eS = m.G1
	if eS == 0 {
		goto bc
	}
	at = as
k:
	eT = m.G1
	if eT == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e3 = m.G1
	if e3 == 1 {
		i = h
		j = O
		k = z
		l = 3
		goto a
	}
	I = cd
	goto F
aQ:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 24
	ej = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	el = *(*int32)(unsafe.Add(a, uint32(F)+8))
	em = *(*int32)(unsafe.Add(a, uint32(F)+12))
	en = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bf = ek
	G = ep
	aj = el
	b5 = em
	ak = en
	al = eo
	goto aR
d:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ay
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ax
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 24
	cd = 0
	goto l
aS:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	Q = ew
	goto aT
aU:
	ey = m.G0
	am = ey - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bf
	an = am + 12
	r = am
	goto aV
aW:
	m.StepsLeft = b - 1
	eA = Fn9649(m, an)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		au = an
		av = G
		aw = ak
		ax = al
		ay = 0
		goto d
	}
	b7 = eA
	goto aX
aY:
	eD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = eD
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn9654(m, ao)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eF = m.G1
	if eF == b8 {
		au = ao
		av = G
		aw = ak
		ax = al
		ay = b8
		goto d
	}
	goto a1
a2:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b9 = bg + 16
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	if eH&32 != 0 {
		goto be
	}
	ca = b9
bf:
	if aj != 0 {
		goto bg
	}
	cb = r + 8
bh:
	eJ = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	ap = eJ
	aq = ca
	ar = cb
	goto a3
be:
	eI = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = eI
	goto bf
bg:
	cb = 0
	goto bh
a4:
	m.StepsLeft = b - 1
	eL = Fn4270(m, aq, ap, ar, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		au = ap
		av = G
		aw = aq
		ax = ar
		ay = 2
		goto d
	}
	R = eL
	goto a5
a6:
	bh = G
	goto a7
a8:
	if bh != 0 {
		at = R
		goto k
	}
	if R != 2 {
		at = R
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	as = eP
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4277(m, as)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		au = as
		av = bh
		aw = aq
		ax = ar
		ay = 3
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.G0 = r + 16
	if at == 2 {
		goto bi
	}
	cc = at
bj:
	cd = cc
	goto l
bi:
	cc = 1
	goto bj
G:
	m.StepsLeft = b - 1
	e5 = Fn6067(m, X, O, I)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		i = h
		j = O
		k = I
		l = 4
		goto a
	}
	ce = e5
	goto H
I:
	bi = ce
	goto J
K:
	if bi != 0 {
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[21]))
	S = e9
	goto L
M:
	cf = fa
	goto N
O:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 5) != 0 {
		goto bk
	}
	bj = S
bl:
	fe = m.G1
	if fe == 0 {
		goto bm
	}
bn:
	bk = bj
	goto P
bk:
	m.StepsLeft = b - 1
	fc = Fn10027(m, 25170281, 4)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = h
		j = S
		k = I
		l = 5
		goto a
	}
	bj = fc
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[21])) = bj
	goto bn
Q:
	m.StepsLeft = b - 1
	fg = Fn10035(m, bk)
	a = m.M
	b = m.StepsLeft
	az = fg
	goto R
S:
	T = 0
	fi = m.G1
	if fi == 2 {
		goto bo
	}
	bl = h
	K = 10
	aA = T
	cg = T
	aB = T
	aC = T
bp:
	ft = m.G1
	if ft == 2 {
		goto bq
	}
	U = T
br:
	fA = m.G1
	if fA == 0 {
		goto bs
	}
	aE = bl
	s = cg
bt:
	fC = m.G1
	ch = 0
	if base.B2i32(fC == ch)|base.B2i32(U == ch) != 0 {
		goto bu
	}
	ci = aE
bv:
	fF = m.G1
	if fF == 0 {
		goto bw
	}
	aF = ci
bx:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(U == 1) != 0 {
		goto by
	}
bz:
	fJ = m.G1
	if fJ == 0 {
		goto bA
	}
	aG = aF
	aH = aB
	aI = aC
bB:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(U == 2) != 0 {
		goto bC
	}
	V = aG
bD:
	fQ = m.G1
	if fQ != 0 {
		goto bE
	}
	bn = base.B2i32(aA == 0)
bF:
	fR = m.G1
	if fR == 0 {
		goto bG
	}
	aJ = V
bH:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(U == 3) != 0 {
		goto bI
	}
bJ:
	fV = m.G1
	if fV == 0 {
		goto bK
	}
	aK = aJ
m:
	fW = m.G1
	if fW == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f6 = m.G1
	if f6 == 1 {
		i = h
		j = az
		k = I
		l = 6
		goto a
	}
	bo = co
	goto T
bo:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 24
	fm = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bl = fn
	K = fs
	aA = fo
	cg = fp
	aB = fq
	aC = fr
	goto bp
e:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = aP
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aO
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 24
	co = 0
	goto n
bq:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	U = fz
	goto br
bs:
	fB = m.G0
	aD = fB - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bl
	aE = aD + 12
	s = aD
	goto bt
bu:
	m.StepsLeft = b - 1
	fD = Fn9649(m, aE)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		aL = aE
		aM = K
		aN = aB
		aO = aC
		aP = 0
		goto e
	}
	ci = fD
	goto bv
bw:
	fG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aF = fG
	goto bx
by:
	m.StepsLeft = b - 1
	Fn9654(m, aF)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fI = m.G1
	if fI == cj {
		aL = aF
		aM = K
		aN = aB
		aO = aC
		aP = cj
		goto e
	}
	goto bz
bA:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ck = bm + 16
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if fK&32 != 0 {
		goto bM
	}
	cl = ck
bN:
	if aA != 0 {
		goto bO
	}
	cm = s + 8
bP:
	fM = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	aG = fM
	aH = cl
	aI = cm
	goto bB
bM:
	fL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fL
	goto bN
bO:
	cm = 0
	goto bP
bC:
	m.StepsLeft = b - 1
	fO = Fn4270(m, aH, aG, aI, 0, K, 7)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aL = aG
		aM = K
		aN = aH
		aO = aI
		aP = 2
		goto e
	}
	V = fO
	goto bD
bE:
	bn = K
	goto bF
bG:
	if bn != 0 {
		aK = V
		goto m
	}
	if V != 2 {
		aK = V
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aJ = fS
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4277(m, aJ)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		aL = aJ
		aM = bn
		aN = aH
		aO = aI
		aP = 3
		goto e
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.G0 = s + 16
	if aK == 2 {
		goto bQ
	}
	cn = aK
bR:
	co = cn
	goto n
bQ:
	cn = 1
	goto bR
U:
	m.StepsLeft = b - 1
	f8 = Fn6067(m, X, az, bo)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		i = bo
		j = az
		k = I
		l = 7
		goto a
	}
	goto f
V:
	m.StepsLeft = b
	return 1
}
func Fn733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ak, al, am, an, ao, h, ap, aq, ar, as, at, au, c, d, L int32
	var o, N, p, av, aw, ax, ay, az, aA, aB, i, aC, aD, O, j, e int32
	var aE, aF, P, Q, R, x, f, aG, y, S, T, I, aH, U, aI, aJ int32
	var V, aK, W, aL, X, aM, Y, Z, aa, k, l, aN, J, aO, aP, z int32
	var aQ, aR, aS, A, aT, ab, aU, aV, aW, aX, aY, ac, aZ, a0, B, ad int32
	var a1, a2, a3, a4, a5, a6, a7, ae, a8, a9, C, D, ba, af, bb, bc int32
	var ag, bd, be, bf, bg, bh, bi, bj, ah, bk, bl, bm, ai, bn, K, bo int32
	var q, E, F, G, H, bp, bq, br, r, s, t, u, v, w, bs, bt int32
	var bu, bv, bw, bx, n, by, bz, bA int32
	var aj int64
	g = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	c = l0
	d = l1
	L = g
	o = g
	N = g
	p = g
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	i = g
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	j = L
	e = N
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	R = g
	x = j
	f = o
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	I = p
m:
	aH = m.G1
	U = 0
	if base.B2i32(aH == U)|base.B2i32(i == U) != 0 {
		goto n
	}
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	V = I
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	k = x
	l = V
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aP = m.G1
	if aP == 0 {
		goto v
	}
	z = d
w:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	A = z
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	K = c
A:
	bo = m.G1
	if bo == 0 {
		goto B
	}
	q = K
	E = A
	F = k
	G = f
	H = l
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	br = m.G1
	if br == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	au = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = ap
	d = aq
	L = ar
	o = au
	N = as
	p = at
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = w
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	m.StepsLeft = b
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	i = aB
	goto g
h:
	aD = m.G0
	O = aD - 32
	m.G0 = O
	j = base.B2i32(c == 0)
	e = O
	goto i
j:
	if j != 0 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	if c&3 != 0 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 12 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = P & -2
	R = Q
	x = Q
	f = P
	goto k
l:
	y = R
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = base.B2i32(y == 25615328)
	if y == 25615328 {
		V = S
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if T != 0 {
		y = T
		goto F
	}
	I = S
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, x, 25615328)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		r = c
		s = d
		t = x
		u = f
		v = I
		w = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if f&1 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aL
H:
	aM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = aM * 9
	Z = 32
	if uint32(Z) < uint32(Y) {
		goto I
	}
	aa = Z
J:
	k = aa
	l = e + 24
	goto s
G:
	X = W
	goto H
I:
	aa = Y
	goto J
t:
	J = 1
	m.StepsLeft = b - 1
	Fn660(m, l, d, k, J)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == J {
		r = c
		s = d
		t = k
		u = f
		v = l
		w = J
		goto a
	}
	goto u
v:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	z = e + 8
	goto w
x:
	m.StepsLeft = b - 1
	aR = Fn751(m, z)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		r = c
		s = z
		t = k
		u = f
		v = l
		w = 2
		goto a
	}
	A = aR
	goto y
z:
	ab = 0
	aU = m.G1
	if aU == 2 {
		goto K
	}
	B = c
	ad = ab
L:
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	ae = ab
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
	D = ad
P:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(ae == af) != 0 {
		goto Q
	}
	ag = B
R:
	bd = m.G1
	if bd == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		r = c
		s = A
		t = k
		u = f
		v = l
		w = 3
		goto a
	}
	K = ai
	goto A
K:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	B = aZ
	ad = a0
	goto L
T:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = D
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	ai = 0
	goto c
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ae = a7
	goto N
O:
	a9 = m.G0
	C = a9 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	D = C
	goto P
Q:
	m.StepsLeft = b - 1
	bb = Fn4028(m, 2, D)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto T
	}
	ag = bb
	goto R
S:
	m.G0 = D + 16
	ai = ag
	goto c
B:
	m.G0 = e + 32
	m.StepsLeft = b
	return K
C:
	m.StepsLeft = b - 1
	Fn5140(m, q, 25242396)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		r = q
		s = E
		t = F
		u = G
		v = H
		w = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1083(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, d, i, ag int32
	var ah, O, ai, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, aj, ak, j int32
	var w, t, aY, al, u, x, aZ, e, a0, am, an, a1, a2, k, a3, P int32
	var f, ao, a4, y, Q, R, a5, ap, a6, a7, l, v, aq, S, a8, T int32
	var z, A, a9, ba, bb, ar, B, U, V, W, bc, as, at, n, C, X int32
	var Y, bd, D, be, Z, bf, bg, bh, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, g, E, aa, F, au, av, bq, br, bs, bt, bu, bv, bw, aw, bx int32
	var by, ax, G, b, bz, ay, az, bA, aA, ab, ac, ad, bB, aB, bC, bD int32
	var ae, bE, bF, bG, af, bH, bI, bJ, bK, bL, bM, bN, p, bO, bP, bQ int32
	var aC, bR, aD, bS, bT, H, I, J, K, L, N, bU, bV, bW, bX, bY int32
	var bZ, q, b0, b1, b2 int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	i = l1
	ag = r
	ah = r
	O = r
	ai = r
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	s = r
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	j = ag
	w = ah
	t = ai
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	u = w
	x = O
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	e = x
o:
	a0 = m.G1
	am = 0
	if base.B2i32(a0 == am)|base.B2i32(s == am) != 0 {
		goto p
	}
	k = u
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	y = d
	Q = j
	R = k
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	l = y
	v = Q
	aq = R
	S = e
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	z = aq
	A = S
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	ar = v
A:
	B = l
	U = ar
	V = z
	W = A
b:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	at = U
C:
	n = B
	C = at
	X = V
	Y = W
c:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	D = i
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aD = D
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aJ
	i = aO
	ag = aK
	ah = aL
	O = aM
	ai = aN
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = t
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	m.StepsLeft = c
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	s = aV
	goto i
j:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = ak
	w = base.B2i32(4294963199 < uint32(ak-4085))
	t = aj
	goto k
l:
	if w != 0 {
		n = d
		C = j
		X = w
		Y = O
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = al
	x = base.B2i32(al == 0)
	goto m
n:
	if x != 0 {
		l = d
		v = j
		aq = u
		S = x
		goto w
	}
	e = d + 56
	goto o
p:
	an = 1
	m.StepsLeft = c - 1
	a1 = Fn12712(m, e, an, j, u)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == an {
		H = d
		I = i
		J = j
		K = u
		L = e
		N = 0
		goto a
	}
	k = a1
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(P) <= uint32(k) {
		B = d
		U = P
		V = k
		W = e
		goto b
	}
	f = P - k
	if f != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	ao = base.B2i32(4294963199 < uint32(f-4085))
	if 4294963199 < uint32(f-4085) {
		n = d
		C = f
		X = ao
		Y = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn5099(m, y, 25219207, 0)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a6 = m.G1
	if a6 == ap {
		H = y
		I = i
		J = Q
		K = R
		L = e
		N = ap
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if T == 0 {
		B = l
		U = v
		V = T
		W = S
		goto b
	}
	z = T
	A = l + 56
	goto y
z:
	m.StepsLeft = c - 1
	ba = Fn9599(m, z, A, v)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		H = l
		I = i
		J = v
		K = z
		L = A
		N = 2
		goto a
	}
	ar = ba
	goto A
B:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = as
	at = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	D = n + C + 56
	goto E
F:
	Z = 0
	bf = m.G1
	if bf == 2 {
		goto L
	}
	g = D
	E = 11
	aa = 25173094
	F = t
	au = Z
	av = Z
M:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aw = Z
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	G = au
	b = av
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	ac = E
	ad = G
S:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(aw == aB) != 0 {
		goto T
	}
	ae = ad
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
W:
	af = ae
d:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		H = n
		I = D
		J = C
		K = X
		L = Y
		N = 3
		goto a
	}
	aD = aC
	goto G
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	g = bk
	E = bl
	aa = bm
	F = bn
	au = bp
	av = bo
	goto M
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	aC = 0
	goto e
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aw = bw
	goto O
P:
	by = m.G0
	ax = by - 32
	m.G0 = ax
	G = base.B2i32(g == 0)
	b = ax
	goto Q
R:
	if G == 0 {
		goto Z
	}
	az = G
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	bA = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4479
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if g != 0 {
		goto ab
	}
	ab = aA
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = b + 4
	ad = az
	goto S
Z:
	ay = -1
	if E <= 0 {
		af = ay
		goto d
	}
	az = ay
	goto aa
ab:
	ab = E - 1
	goto ac
T:
	m.StepsLeft = c - 1
	bC = Fn9441(m, ac, aa, F)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto Y
	}
	ae = bC
	goto U
V:
	if g == 0 {
		af = ae
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(bG)
	goto W
X:
	m.G0 = b + 32
	aC = af
	goto e
H:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = bT + aD
	m.G0 = t + 16
	goto I
}
func Fn1087(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, d, i, ag int32
	var ah, O, ai, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, aj, ak, j int32
	var w, t, aY, al, u, x, aZ, e, a0, am, an, a1, a2, k, a3, P int32
	var f, ao, a4, y, Q, R, a5, ap, a6, a7, l, v, aq, S, a8, T int32
	var z, A, a9, ba, bb, ar, B, U, V, W, bc, as, at, n, C, X int32
	var Y, bd, D, be, Z, bf, bg, bh, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, g, E, aa, F, au, av, bq, br, bs, bt, bu, bv, bw, aw, bx int32
	var by, ax, G, b, bz, ay, az, bA, aA, ab, ac, ad, bB, aB, bC, bD int32
	var ae, bE, bF, bG, af, bH, bI, bJ, bK, bL, bM, bN, p, bO, bP, bQ int32
	var aC, bR, aD, bS, bT, H, I, J, K, L, N, bU, bV, bW, bX, bY int32
	var bZ, q, b0, b1, b2 int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	i = l1
	ag = r
	ah = r
	O = r
	ai = r
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	s = r
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	j = ag
	w = ah
	t = ai
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	u = w
	x = O
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	e = x
o:
	a0 = m.G1
	am = 0
	if base.B2i32(a0 == am)|base.B2i32(s == am) != 0 {
		goto p
	}
	k = u
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	y = d
	Q = j
	R = k
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	l = y
	v = Q
	aq = R
	S = e
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	z = aq
	A = S
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	ar = v
A:
	B = l
	U = ar
	V = z
	W = A
b:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	at = U
C:
	n = B
	C = at
	X = V
	Y = W
c:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	D = i
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aD = D
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aJ
	i = aO
	ag = aK
	ah = aL
	O = aM
	ai = aN
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = t
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	m.StepsLeft = c
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	s = aV
	goto i
j:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = ak
	w = base.B2i32(4294963199 < uint32(ak-4084))
	t = aj
	goto k
l:
	if w != 0 {
		n = d
		C = j
		X = w
		Y = O
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = al
	x = base.B2i32(al == 0)
	goto m
n:
	if x != 0 {
		l = d
		v = j
		aq = u
		S = x
		goto w
	}
	e = d + 56
	goto o
p:
	an = 1
	m.StepsLeft = c - 1
	a1 = Fn12712(m, e, an, j, u)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == an {
		H = d
		I = i
		J = j
		K = u
		L = e
		N = 0
		goto a
	}
	k = a1
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(P) <= uint32(k) {
		B = d
		U = P
		V = k
		W = e
		goto b
	}
	f = P - k
	if f != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	ao = base.B2i32(4294963199 < uint32(f-4084))
	if 4294963199 < uint32(f-4084) {
		n = d
		C = f
		X = ao
		Y = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn5099(m, y, 25219207, 0)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a6 = m.G1
	if a6 == ap {
		H = y
		I = i
		J = Q
		K = R
		L = e
		N = ap
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if T == 0 {
		B = l
		U = v
		V = T
		W = S
		goto b
	}
	z = T
	A = l + 56
	goto y
z:
	m.StepsLeft = c - 1
	ba = Fn9599(m, z, A, v)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		H = l
		I = i
		J = v
		K = z
		L = A
		N = 2
		goto a
	}
	ar = ba
	goto A
B:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = as
	at = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	D = n + C + 56
	goto E
F:
	Z = 0
	bf = m.G1
	if bf == 2 {
		goto L
	}
	g = D
	E = 12
	aa = 25297804
	F = t
	au = Z
	av = Z
M:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aw = Z
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	G = au
	b = av
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	ac = E
	ad = G
S:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(aw == aB) != 0 {
		goto T
	}
	ae = ad
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
W:
	af = ae
d:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		H = n
		I = D
		J = C
		K = X
		L = Y
		N = 3
		goto a
	}
	aD = aC
	goto G
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	g = bk
	E = bl
	aa = bm
	F = bn
	au = bp
	av = bo
	goto M
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	aC = 0
	goto e
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aw = bw
	goto O
P:
	by = m.G0
	ax = by - 32
	m.G0 = ax
	G = base.B2i32(g == 0)
	b = ax
	goto Q
R:
	if G == 0 {
		goto Z
	}
	az = G
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	bA = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4479
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if g != 0 {
		goto ab
	}
	ab = aA
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = b + 4
	ad = az
	goto S
Z:
	ay = -1
	if E <= 0 {
		af = ay
		goto d
	}
	az = ay
	goto aa
ab:
	ab = E - 1
	goto ac
T:
	m.StepsLeft = c - 1
	bC = Fn9441(m, ac, aa, F)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto Y
	}
	ae = bC
	goto U
V:
	if g == 0 {
		af = ae
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(bG)
	goto W
X:
	m.G0 = b + 32
	aC = af
	goto e
H:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = bT + aD
	m.G0 = t + 16
	goto I
}
func Fn1092(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, d, i, ag int32
	var ah, O, ai, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, aj, ak, j int32
	var w, t, aY, al, u, x, aZ, e, a0, am, an, a1, a2, k, a3, P int32
	var f, ao, a4, y, Q, R, a5, ap, a6, a7, l, v, aq, S, a8, T int32
	var z, A, a9, ba, bb, ar, B, U, V, W, bc, as, at, n, C, X int32
	var Y, bd, D, be, Z, bf, bg, bh, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, g, E, aa, F, au, av, bq, br, bs, bt, bu, bv, bw, aw, bx int32
	var by, ax, G, b, bz, ay, az, bA, aA, ab, ac, ad, bB, aB, bC, bD int32
	var ae, bE, bF, bG, af, bH, bI, bJ, bK, bL, bM, bN, p, bO, bP, bQ int32
	var aC, bR, aD, bS, bT, H, I, J, K, L, N, bU, bV, bW, bX, bY int32
	var bZ, q, b0, b1, b2 int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	i = l1
	ag = r
	ah = r
	O = r
	ai = r
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	s = r
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	j = ag
	w = ah
	t = ai
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	u = w
	x = O
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	e = x
o:
	a0 = m.G1
	am = 0
	if base.B2i32(a0 == am)|base.B2i32(s == am) != 0 {
		goto p
	}
	k = u
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	y = d
	Q = j
	R = k
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	l = y
	v = Q
	aq = R
	S = e
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	z = aq
	A = S
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	ar = v
A:
	B = l
	U = ar
	V = z
	W = A
b:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	at = U
C:
	n = B
	C = at
	X = V
	Y = W
c:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	D = i
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aD = D
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aJ
	i = aO
	ag = aK
	ah = aL
	O = aM
	ai = aN
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = t
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	m.StepsLeft = c
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	s = aV
	goto i
j:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = ak
	w = base.B2i32(4294963199 < uint32(ak-4085))
	t = aj
	goto k
l:
	if w != 0 {
		n = d
		C = j
		X = w
		Y = O
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = al
	x = base.B2i32(al == 0)
	goto m
n:
	if x != 0 {
		l = d
		v = j
		aq = u
		S = x
		goto w
	}
	e = d + 56
	goto o
p:
	an = 1
	m.StepsLeft = c - 1
	a1 = Fn12712(m, e, an, j, u)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == an {
		H = d
		I = i
		J = j
		K = u
		L = e
		N = 0
		goto a
	}
	k = a1
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(P) <= uint32(k) {
		B = d
		U = P
		V = k
		W = e
		goto b
	}
	f = P - k
	if f != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	ao = base.B2i32(4294963199 < uint32(f-4085))
	if 4294963199 < uint32(f-4085) {
		n = d
		C = f
		X = ao
		Y = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn5099(m, y, 25219207, 0)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a6 = m.G1
	if a6 == ap {
		H = y
		I = i
		J = Q
		K = R
		L = e
		N = ap
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if T == 0 {
		B = l
		U = v
		V = T
		W = S
		goto b
	}
	z = T
	A = l + 56
	goto y
z:
	m.StepsLeft = c - 1
	ba = Fn9599(m, z, A, v)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		H = l
		I = i
		J = v
		K = z
		L = A
		N = 2
		goto a
	}
	ar = ba
	goto A
B:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = as
	at = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	D = n + C + 56
	goto E
F:
	Z = 0
	bf = m.G1
	if bf == 2 {
		goto L
	}
	g = D
	E = 11
	aa = 25173214
	F = t
	au = Z
	av = Z
M:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aw = Z
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	G = au
	b = av
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	ac = E
	ad = G
S:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(aw == aB) != 0 {
		goto T
	}
	ae = ad
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
W:
	af = ae
d:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		H = n
		I = D
		J = C
		K = X
		L = Y
		N = 3
		goto a
	}
	aD = aC
	goto G
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	g = bk
	E = bl
	aa = bm
	F = bn
	au = bp
	av = bo
	goto M
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	aC = 0
	goto e
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aw = bw
	goto O
P:
	by = m.G0
	ax = by - 32
	m.G0 = ax
	G = base.B2i32(g == 0)
	b = ax
	goto Q
R:
	if G == 0 {
		goto Z
	}
	az = G
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	bA = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4479
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if g != 0 {
		goto ab
	}
	ab = aA
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = b + 4
	ad = az
	goto S
Z:
	ay = -1
	if E <= 0 {
		af = ay
		goto d
	}
	az = ay
	goto aa
ab:
	ab = E - 1
	goto ac
T:
	m.StepsLeft = c - 1
	bC = Fn9441(m, ac, aa, F)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto Y
	}
	ae = bC
	goto U
V:
	if g == 0 {
		af = ae
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(bG)
	goto W
X:
	m.G0 = b + 32
	aC = af
	goto e
H:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = bT + aD
	m.G0 = t + 16
	goto I
}
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aw, ax, ay, az, aA, y, aB, aC, aD, e, U, V, aE, aF, aG int32
	var aH, aI, aJ, aK, W, aL, aM, X, Y, aN, Z, z, A, aa, g, aO int32
	var ab, f, p, q, r, B, ac, C, ad, aP, ae, af, D, aQ, ag, h int32
	var ah, ai, aj, aR, aS, aT, aU, i, E, s, F, ak, G, al, aV, am int32
	var H, aW, an, ao, ap, d, I, aX, aq, J, aY, aZ, a0, a1, a2, j int32
	var a3, a4, a5, a6, a7, t, u, k, ar, K, a8, a9, ba, bb, bc, bd int32
	var be, v, bf, bg, L, l, bh, as, bi, bj, w, bk, bl, bm, n, x int32
	var bn, at, bo, bp, au, bq, N, br, O, bs, bt, av, bu, bv, bw, P int32
	var Q, R, S, bx, by, bz, bA, bB, bC, o, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, T, bO, bP, bQ int32
	_ = bu
	c = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	e = l0
	U = c
	V = c
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	W = c
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	z = U
	A = c
	aa = c
	g = V
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	I = z
o:
	aX = m.G1
	aq = 0
	if base.B2i32(aX == aq)|base.B2i32(W == aq) != 0 {
		goto p
	}
d:
	bH = m.G1
	if bH == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = aB
	U = aD
	V = aC
	goto i
s:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = g
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	m.StepsLeft = b
	return
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	W = aK
	goto k
l:
	aM = m.G0
	X = aM - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+128))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	z = Z
	A = aN
	aa = base.B2i32(Z == 0)
	g = X
	goto m
n:
	if aa != 0 {
		i = A
		E = c
		goto e
	}
	ab = z
	f = A
	p = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if uint32(q) < 2 {
		goto u
	}
	r = 0
	if uint32(f) < 2 {
		h = r
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B <= 0 {
		h = r
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ac
	ad = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == l1 {
		goto w
	}
	ae = ad - 1
	if ae != 0 {
		C = C + 4
		ad = ae
		goto v
	}
	h = r
b:
	ah = h | p&1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		ab = q
		f = ai
		p = ah
		goto t
	}
	i = ai
	E = ah
e:
	s = 25216410
	if uint32(i) < 2 {
		d = s
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if F <= 0 {
		d = s
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	G = ak
	al = F
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if l1 == aV {
		goto y
	}
	ao = al - 1
	if ao != 0 {
		G = G + 4
		al = ao
		goto x
	}
	d = s
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	I = d
	goto o
f:
	if ap&1 == 0 {
		goto d
	}
	d = 25244123
	goto a
u:
	if q != 1 {
		i = f
		E = p
		goto e
	}
	aj = 25216410
	aR = *(*int32)(unsafe.Add(a, uint32(e)+236))
	m.StepsLeft = b - 1
	aS = Fn6834(m, l1, aR)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		d = aj
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+236))
	m.StepsLeft = b - 1
	aU = Fn6834(m, 129, aT)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		d = aj
		goto a
	}
	ap = p
	goto f
w:
	af = B
	D = ac
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 129 {
		h = r
		goto b
	}
	ag = af - 1
	if ag != 0 {
		af = ag
		D = D + 4
		goto z
	}
	h = 1
	goto b
y:
	am = F
	H = ak
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 129 {
		d = s
		goto a
	}
	an = am - 1
	if an != 0 {
		am = an
		H = H + 4
		goto A
	}
	ap = E
	goto f
p:
	J = 0
	aY = m.G1
	if aY == 2 {
		goto B
	}
	t = e
	u = I
	k = g
	ar = J
	K = J
C:
	a8 = m.G1
	if a8 == 2 {
		goto D
	}
	v = J
E:
	bf = m.G1
	if bf == 0 {
		goto F
	}
	l = ar
G:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(v == as) != 0 {
		goto H
	}
	w = u
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	n = k
	x = K
K:
	bn = m.G1
	if n != 0 {
		goto L
	}
	at = 1
M:
	if at != 0 {
		goto N
	}
	O = n
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
Q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(v == 2) != 0 {
		goto R
	}
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
g:
	bG = m.G1
	if bG == 1 {
		goto s
	}
	goto d
B:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = a3
	u = a7
	k = a4
	ar = a5
	K = a6
	goto C
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = S
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	goto g
D:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	v = be
	goto E
F:
	bg = m.G0
	L = bg - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = k
	l = L
	goto G
H:
	m.StepsLeft = b - 1
	bi = Fn9446(m, u, k)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		P = u
		Q = k
		R = K
		S = 0
		goto c
	}
	w = bi
	goto I
J:
	m.StepsLeft = b - 1
	bl = Fn1378(m, t)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, _consts[23]))
	n = bm
	x = bl
	goto K
L:
	at = bn
	goto M
N:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(v == 1) != 0 {
		goto U
	}
	N = n
V:
	br = m.G1
	if br == 0 {
		goto W
	}
X:
	O = N
	goto O
U:
	m.StepsLeft = b - 1
	bp = Fn10027(m, 25213448, 13)
	a = m.M
	b = m.StepsLeft
	au = 1
	bq = m.G1
	if bq == au {
		P = w
		Q = n
		R = x
		S = au
		goto c
	}
	N = bp
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[23])) = N
	goto X
P:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	goto Q
R:
	av = 1
	m.StepsLeft = b - 1
	bu = Fn10915(m, x, O, av, l)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == av {
		P = w
		Q = O
		R = x
		S = 2
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn1329(m, t)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + 16
	goto g
q:
	m.G0 = g + 16
	goto r
}
func Fn1622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aW, aX, aY, aZ, a0, u, a1, a2, a3, a4, v, e, ak, R, a5 int32
	var f, a6, a7, a8, a9, ba, bb, bc, g, bd, al, w, be, bf, bg, bh int32
	var bi, x, bj, bk, bl, bm, d, h, j, am, bn, bo, bp, bq, br, bs int32
	var bt, S, bu, i, bv, bw, an, ao, ap, y, z, bx, T, aq, by, ar int32
	var bz, bA, bB, as, bC, at, A, B, bD, bE, U, bF, au, bG, bH, av int32
	var aw, ax, ay, bI, bJ, bK, bL, bM, bN, C, bO, bP, bQ, az, bR, c int32
	var bS, bT, k, bU, aA, bV, bW, aB, bX, l, bY, D, bZ, V, b0, aC int32
	var b1, b2, b3, aD, b4, b5, n, E, W, X, Y, aE, b6, b7, aF, o int32
	var F, G, b8, Z, b9, ca, cb, cc, cd, H, ce, cf, cg, ch, I, aa int32
	var aG, aH, ci, cj, ck, cl, cm, cn, co, aI, cp, cq, cr, ab, ac, cs int32
	var aJ, ct, cu, aK, cv, cw, cx, cy, cz, cA, cB, J, cC, cD, cE, aL int32
	var cF, K, cG, cH, L, cI, cJ, cK, cL, cM, cN, aM, cO, cP, ad, N int32
	var cQ, cR, cS, cT, cU, cV, cW, ae, cX, aN, cY, cZ, af, c0, c1, aO int32
	var c2, aP, aQ, c3, c4, c5, c6, c7, c8, aR, c9, da, db, dc, ag, ah int32
	var O, ai, dd, aS, aT, aU, aV, de, df, aj, dg, dh, di, p, q, r int32
	var s, t, dj, dk, dl, dm, dn, do, P, dp, dq, dr int32
	_ = c1
	Q = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	v = l0
	e = l1
	ak = Q
	R = Q
j:
	a5 = m.G1
	if a5 != 0 {
		goto k
	}
	f = 2
l:
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	g = Q
n:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(g == al) != 0 {
		goto o
	}
	c = v
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	k = R
r:
	bU = m.G1
	if k != 0 {
		goto s
	}
	aA = 1
t:
	if aA != 0 {
		goto u
	}
	aS = c
	aT = e
	aU = f
	aV = k
v:
	de = m.G1
	if de == 0 {
		goto w
	}
	aj = aS
x:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 4) != 0 {
		goto y
	}
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = a1
	e = a4
	ak = a2
	R = a3
	goto j
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = t
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = s
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	m.StepsLeft = b
	return 0
k:
	f = ak
	goto l
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	g = bc
	goto n
o:
	w = 0
	be = m.G1
	if be == 2 {
		goto B
	}
	d = v
	h = 25746524
	j = w
	am = w
C:
	bn = m.G1
	if bn == 2 {
		goto D
	}
	S = w
E:
	bu = m.G1
	if bu != 0 {
		goto F
	}
	i = base.B2i32(d == 0)
G:
	bv = m.G1
	if bv == 0 {
		goto H
	}
	ap = w
	y = j
	z = i
I:
	bx = m.G1
	if bx == 0 {
		goto J
	}
K:
	by = m.G1
	ar = 0
	if base.B2i32(by == ar)|base.B2i32(S == ar) != 0 {
		goto L
	}
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	A = y
	B = z
b:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	U = h
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = m.G1
	if bR == 1 {
		p = v
		q = e
		r = f
		s = R
		t = 0
		goto a
	}
	c = az
	goto p
B:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d = bj
	h = bk
	j = bm
	am = bl
	goto C
d:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ay
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aw
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	az = 0
	goto c
D:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	S = bt
	goto E
F:
	i = am
	goto G
H:
	if i != 0 {
		A = j
		B = i
		goto b
	}
	if d&3 != 0 {
		A = j
		B = i
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&31 != 12 {
		A = j
		B = i
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ao = an & -2
	ap = ao
	y = an
	z = ao
	goto I
J:
	T = ap
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == T {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if aq != 0 {
		T = aq
		goto V
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5139(m, z, h)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		av = h
		aw = y
		ax = z
		ay = 0
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	as = d + 20
	if y&1 != 0 {
		goto W
	}
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bC
X:
	az = at
	goto c
W:
	at = as
	goto X
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	U = bE
	goto R
S:
	m.StepsLeft = b - 1
	Fn5140(m, d, U)
	a = m.M
	b = m.StepsLeft
	au = 1
	bG = m.G1
	if bG == au {
		av = U
		aw = A
		ax = B
		ay = au
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = base.B2i32(bT == 2)
	goto r
s:
	aA = bU
	goto t
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 1) != 0 {
		goto Y
	}
	l = e
Z:
	bY = m.G1
	if bY != 0 {
		goto aa
	}
	D = base.B2i32(l < 0)
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	o = l
	F = f
	G = D
ad:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 2) != 0 {
		goto ae
	}
	K = F
af:
	cG = m.G1
	if cG == 0 {
		goto ag
	}
	L = c
ah:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto ai
	}
aj:
	ag = L
	ah = o
	O = K
	ai = G
e:
	dd = m.G1
	if dd == 0 {
		goto ak
	}
	aS = ag
	aT = ah
	aU = O
	aV = ai
	goto v
Y:
	m.StepsLeft = b - 1
	bW = Fn1636(m, c, e)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bX = m.G1
	if bX == aB {
		p = c
		q = e
		r = f
		s = k
		t = aB
		goto a
	}
	l = bW
	goto Z
aa:
	D = k
	goto ab
ac:
	if D != 0 {
		ag = c
		ah = l
		O = f
		ai = D
		goto e
	}
	V = l << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(V+b0)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if b1 == 1 {
		goto al
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+V)))
	n = aD + aC
	E = aD + b5
am:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X < n {
		ag = c
		ah = n
		O = 2
		ai = E
		goto e
	}
	if E < X {
		goto an
	}
	Y = X
ao:
	aE = W + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if b6&32 != 0 {
		goto ap
	}
	aF = aE
aq:
	o = Y - n
	F = aF + n
	G = Y
	goto ad
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+V)))
	n = aC
	E = b3
	goto am
an:
	Y = E
	goto ao
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = b7
	goto aq
ae:
	Z = 0
	b9 = m.G1
	if b9 == 2 {
		goto ar
	}
	I = F
	aa = o
	aG = Z
	aH = Z
as:
	ci = m.G1
	if ci == 2 {
		goto at
	}
	aI = Z
au:
	cp = m.G1
	if cp == 0 {
		goto av
	}
	ab = aG
	ac = aH
aw:
	cs = m.G1
	aJ = 0
	if base.B2i32(cs == aJ)|base.B2i32(aI == aJ) != 0 {
		goto ax
	}
	aK = I
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cF = m.G1
	if cF == 1 {
		p = c
		q = o
		r = F
		s = G
		t = 2
		goto a
	}
	K = aL
	goto af
ar:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	cf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = ce
	aa = cf
	aG = ch
	aH = cg
	goto as
aA:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aL = 0
	goto f
at:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aI = co
	goto au
av:
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	cr = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	ab = cq
	ac = cr
	goto aw
ax:
	m.StepsLeft = b - 1
	ct = Fn9554(m, ab, I, aa, ac)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aA
	}
	aK = ct
	goto ay
az:
	aL = aK
	goto f
ag:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = cH
	goto ah
ai:
	cJ = m.G1
	if cJ == 2 {
		goto aB
	}
	ad = K
	N = L
aC:
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	ae = 0
aE:
	cX = m.G1
	aN = 0
	if base.B2i32(cX == aN)|base.B2i32(ae == aN) != 0 {
		goto aF
	}
	af = N
aG:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ae == 1) != 0 {
		goto aH
	}
g:
	dc = m.G1
	if dc == 1 {
		p = L
		q = o
		r = K
		s = G
		t = 3
		goto a
	}
	goto aj
aB:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aM)))
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ad = cO
	N = cP
	goto aC
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aQ
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ad
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	goto g
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ae = cW
	goto aE
aF:
	m.StepsLeft = b - 1
	cY = Fn4623(m, N)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aP = N
		aQ = 0
		goto h
	}
	af = cY
	goto aG
aH:
	m.StepsLeft = b - 1
	c1 = Fn4656(m, ad, af)
	a = m.M
	b = m.StepsLeft
	aO = 1
	c2 = m.G1
	if c2 == aO {
		aP = af
		aQ = aO
		goto h
	}
	goto g
ak:
	m.StepsLeft = b
	return O
w:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = df
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25186807, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		p = aj
		q = aT
		r = aU
		s = aV
		t = 4
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1984(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a2, a3, a4, a5, a6, H, a7, a8, a9, c, aj, ak, ba, bb, bc int32
	var bd, be, bf, bg, f, bh, bi, bj, al, am, d, s, an, ao, bk, ap int32
	var bl, bm, bn, aq, t, bo, ar, bp, as, I, at, bq, br, bs, au, av int32
	var n, bt, aw, bu, J, bv, bw, bx, by, bz, g, bA, bB, bC, bD, bE int32
	var bF, K, L, N, u, ax, ay, bG, bH, bI, bJ, bK, bL, bM, az, bN int32
	var bO, O, aA, P, Q, bP, aB, bQ, bR, aC, bS, bT, bU, bV, bW, bX int32
	var bY, h, bZ, b0, b1, aD, aE, b2, aF, b3, aG, b4, aH, R, b5, b6 int32
	var b7, b8, aI, S, b9, v, ca, cb, cc, cd, ce, w, cf, cg, ch, ci int32
	var e, aJ, aK, aL, cj, ck, cl, cm, cn, co, cp, o, cq, cr, aM, aN int32
	var T, U, p, cs, V, aO, ct, W, X, cu, aP, cv, cw, Y, cx, cy int32
	var cz, x, y, cA, Z, cB, cC, aQ, cD, cE, cF, cG, z, A, cH, cI int32
	var cJ, aa, cK, cL, cM, ab, ac, cN, aR, cO, cP, cQ, B, C, D, E int32
	var cR, cS, cT, cU, cV, cW, F, cX, cY, cZ, c0, c1, ad, c2, c3, G int32
	var c4, c5, c6, aS, ae, c7, af, c8, c9, da, db, dc, aT, dd, de, q int32
	var aU, df, dg, dh, di, dj, dk, dl, ag, dm, dn, aV, r, aW, do, dp int32
	var aX, dq, dr, ds, dt, ah, du, aY, dv, dw, aZ, a0, dx, dy, dz, dA int32
	var dB, dC, a1, dD, dE, dF, dG, dH, i, j, k, dI, dJ, dK, dL, dM int32
	var dN, ai, dO, dP, dQ int32
	_ = cO
	l = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	c = l0
	aj = l
	ak = l
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	f = l
j:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto k
	}
	bj = m.G0
	al = bj - 32
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	d = al
	s = am
	an = am & 256
l:
	if an != 0 {
		goto m
	}
	ao = 1
n:
	if ao != 0 {
		goto o
	}
	t = s
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	n = t
r:
	bt = m.G1
	if n != 0 {
		goto s
	}
	aw = 1
t:
	if aw != 0 {
		goto u
	}
	ad = n
v:
	c2 = m.G1
	if c2 == 0 {
		goto w
	}
	G = c
x:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto y
	}
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	aS = G
	ae = ad
B:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 5) != 0 {
		goto C
	}
D:
	dH = m.G1
	if dH == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c = a7
	aj = a9
	ak = a8
	goto h
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = k
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = d
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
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
	f = bg
	goto j
k:
	d = aj
	s = ak
	an = l
	goto l
m:
	ao = bh
	goto n
o:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(f == ap) != 0 {
		goto F
	}
G:
	bm = m.G1
	if bm != 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bn
I:
	t = aq
	goto p
F:
	m.StepsLeft = b - 1
	Fn1985(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = c
		j = s
		k = 0
		goto a
	}
	goto G
H:
	aq = s
	goto I
q:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25404859
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if t&16 == ar {
		goto J
	}
	au = t
	av = l
K:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av
	n = au & 64
	goto r
J:
	bp = m.G0
	as = 16
	I = bp - as
	m.G0 = I
	m.StepsLeft = b - 1
	at = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = at
	bq = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	br = Fn10862(m, bq)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + as
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bs
	av = base.B2i32(base.B2i32(br != 0) != 0)
	goto K
s:
	aw = bt
	goto t
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	aF = n
M:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
	R = aF
O:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	b7 = m.G1
	if b7 == 0 {
		goto R
	}
	S = R
S:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
U:
	c1 = m.G1
	if c1 == 0 {
		goto V
	}
	ad = S
	goto v
L:
	J = 0
	bv = m.G1
	if bv == 2 {
		goto W
	}
	K = 1218
	L = d
	N = 1219
	u = d
	ax = J
	ay = J
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	az = J
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	P = ax
	Q = ay
ab:
	bP = m.G1
	aB = 0
	if base.B2i32(bP == aB)|base.B2i32(az == aB) != 0 {
		goto ac
	}
	aC = u
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	b2 = m.G1
	if b2 == aE {
		i = c
		j = n
		k = aE
		goto a
	}
	aF = aD
	goto M
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = bA
	L = bB
	N = bC
	u = bD
	ax = bF
	ay = bE
	goto X
af:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	aD = 0
	goto d
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	az = bM
	goto Z
aa:
	bO = m.G0
	O = bO - 16
	m.G0 = O
	m.StepsLeft = b - 1
	aA = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aA
	P = aA
	Q = O
	goto ab
ac:
	m.StepsLeft = b - 1
	bQ = Fn5316(m, P, K, L, N, u)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto af
	}
	aC = bQ
	goto ad
ae:
	m.G0 = Q + 16
	aD = aC
	goto d
N:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aG != 0 {
		aS = c
		ae = aG
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	R = aH
	goto O
P:
	m.StepsLeft = b - 1
	Fn1943(m, c, d, 8)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = c
		j = R
		k = 2
		goto a
	}
	goto Q
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = b8 | 512
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	S = aI
	goto S
T:
	v = 0
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	e = c
	aJ = v
	aK = v
	aL = v
ah:
	cj = m.G1
	if cj == 2 {
		goto ai
	}
	o = v
aj:
	cq = m.G1
	if cq == 0 {
		goto ak
	}
	T = aJ
	U = aK
	p = aL
al:
	cs = m.G1
	if cs == 0 {
		goto am
	}
	W = T
	X = U
an:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(o == aP) != 0 {
		goto ao
	}
	Y = W
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
	x = Y
	y = X
ar:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 1) != 0 {
		goto as
	}
	aQ = x
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	z = aQ
	A = y
av:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 2) != 0 {
		goto aw
	}
	aa = z
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	ab = e
	ac = aa
az:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 3) != 0 {
		goto aA
	}
b:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
e:
	c0 = m.G1
	if c0 == 1 {
		i = c
		j = S
		k = 3
		goto a
	}
	goto U
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = cf
	aJ = ci
	aK = cg
	aL = ch
	goto ah
c:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = E
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	goto e
ai:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	o = cp
	goto aj
ak:
	cr = m.G0
	aM = cr - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = aN
	U = base.B2i32(aN == 2)
	p = aM
	goto al
am:
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ct = base.B2i32(aO <= V)
	if aO <= V {
		goto b
	}
	W = ct
	X = V
	goto an
ao:
	m.StepsLeft = b - 1
	cv = Fn1933(m, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		B = e
		C = W
		D = X
		E = 0
		goto c
	}
	Y = cv
	goto ap
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	cz = *(*int32)(unsafe.Add(a, _consts[24]))
	x = cz
	y = cy
	goto ar
as:
	Z = 1
	m.StepsLeft = b - 1
	cB = Fn10915(m, y, x, Z, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == Z {
		B = e
		C = x
		D = y
		E = Z
		goto c
	}
	aQ = cB
	goto at
au:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cE&128 == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, _consts[25]))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+80))
	z = cG
	A = cF
	goto av
aw:
	m.StepsLeft = b - 1
	cI = Fn11063(m, z, A)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		B = e
		C = z
		D = A
		E = 2
		goto c
	}
	aa = cI
	goto ax
ay:
	if aa == 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ab = cM
	ac = cL
	goto az
aA:
	aR = 0
	m.StepsLeft = b - 1
	cO = Fn10915(m, ab, ac, aR, aR)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		B = ab
		C = ac
		D = A
		E = 3
		goto c
	}
	goto b
aB:
	m.G0 = p + 16
	goto e
V:
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
w:
	c3 = *(*int32)(unsafe.Add(a, _consts[26]))
	G = c3
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = G
		j = ad
		k = 4
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	af = 0
	c8 = m.G1
	if c8 == 2 {
		goto aC
	}
	q = ae
	aU = af
aD:
	df = m.G1
	if df == 2 {
		goto aE
	}
	ag = af
aF:
	dm = m.G1
	if dm == 0 {
		goto aG
	}
	r = aU
	aW = af
aH:
	do = m.G1
	if do == 0 {
		goto aI
	}
aJ:
	dp = m.G1
	aX = 0
	if base.B2i32(dp == aX)|base.B2i32(ag == aX) != 0 {
		goto aK
	}
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
aN:
	ds = m.G1
	if ds == 0 {
		goto aO
	}
	ah = r
aP:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ag == 1) != 0 {
		goto aQ
	}
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
aT:
	dG = m.G1
	if dG == 1 {
		i = aS
		j = ae
		k = 5
		goto a
	}
	goto D
aC:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aT)))
	de = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	q = dd
	aU = de
	goto aD
f:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = q
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	goto aT
aE:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ag = dl
	goto aF
aG:
	dn = m.G0
	aV = dn - 16
	m.G0 = aV
	r = aV
	aW = base.B2i32(4294967287 < uint32(q-9))
	goto aH
aI:
	if aW != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, r)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aZ = r
		a0 = 0
		goto f
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	dt = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	ah = dt
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5308(m, ah, q)
	a = m.M
	b = m.StepsLeft
	aY = 1
	dv = m.G1
	if dv == aY {
		aZ = ah
		a0 = aY
		goto f
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN, aO, c, X, e, K int32
	var f, aP, aQ, aR, aS, aT, aU, aV, g, aW, aX, x, aY, Y, aZ, a0 int32
	var a1, a2, a3, Z, a4, a5, y, L, a6, a7, a8, a9, ba, bb, bc, bd int32
	var aa, be, bf, ab, bg, bh, bi, bj, bk, bl, bm, ac, bn, bo, bp, ad int32
	var bq, N, br, ae, z, d, bs, af, ag, bt, ah, ai, n, O, h, bu int32
	var A, P, Q, bv, aj, bw, bx, B, by, ak, R, C, S, bz, bA, al int32
	var am, an, ao, D, bB, bC, ap, E, aq, ar, F, T, bD, as, bE, bF int32
	var bG, bH, bI, at, bJ, bK, G, au, bL, bM, bN, bO, bP, bQ, bR, av int32
	var bS, bT, H, bU, aw, U, bV, bW, i, bX, ax, bY, ay, bZ, b0, b1 int32
	var b2, b3, b4, az, b5, b6, b7, aA, b8, V, b9, j, I, o, p, ca int32
	var cb, J, cc, cd, ce, aB, aC, aD, aE, cf, cg, W, ch, ci, cj, q int32
	var r, s, t, u, v, ck, cl, cm, cn, co, cp, w, cq, cr, cs int32
	k = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	c = l0
	X = k
	e = k
	K = k
	f = k
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	g = k
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	x = X
j:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	N = x
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	z = N
	d = K
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	n = z
	O = e
	h = f
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	Q = O
r:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	B = Q
v:
	by = m.G1
	if by == 0 {
		goto w
	}
	F = c
	T = n
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	V = F
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	j = V
	I = T
	o = B
	p = h
b:
	ca = m.G1
	if ca == 0 {
		goto B
	}
	J = I
C:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	aB = j
	aC = J
	aD = o
	aE = p
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	W = aB
I:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aK
	X = aO
	e = aL
	K = aM
	f = aN
	goto f
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = v
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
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
	g = aV
	goto h
i:
	aX = *(*int32)(unsafe.Add(a, _consts[27]))
	x = aX
	goto j
k:
	aZ = m.G1
	if aZ == 2 {
		goto M
	}
	y = c
	L = x
N:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto O
	}
	aa = 0
P:
	if base.B2i32(a6 == 0)|base.B2i32(aa == 0) != 0 {
		goto Q
	}
	ab = y
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		q = c
		r = x
		s = e
		t = K
		u = f
		v = 0
		goto a
	}
	N = ad
	goto l
M:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	y = a4
	L = a5
	goto N
T:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = L
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ad = 0
	goto c
O:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aa = bd
	goto P
Q:
	m.StepsLeft = b - 1
	be = Fn10723(m, y, L, 2)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto T
	}
	ab = be
	goto R
S:
	ad = ab
	goto c
m:
	if N&-3 != 0 {
		goto U
	}
	ae = 27717796
V:
	z = base.B2i32(c == 0)
	d = ae
	goto n
U:
	ae = 27717732
	goto V
o:
	if z != 0 {
		j = c
		I = z
		o = e
		p = f
		goto b
	}
	af = c & 3
	if af != 0 {
		j = c
		I = af
		o = e
		p = f
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = base.B2i32(ag&31 != 12)
	if ag&31 != 12 {
		j = c
		I = bt
		o = e
		p = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = ah & -2
	n = ai
	O = ai
	h = ah
	goto p
q:
	A = O
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == d {
		B = A
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if P != 0 {
		A = P
		goto W
	}
	Q = P
	goto r
s:
	m.StepsLeft = b - 1
	Fn5139(m, n, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bw = m.G1
	if bw == aj {
		q = c
		r = n
		s = Q
		t = d
		u = h
		v = aj
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ak = c + 20
	if h&1 == 0 {
		goto X
	}
	C = ak
Y:
	S = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	al = bz - bA
	am = C + 8
	if am != S {
		goto Z
	}
	E = al
aa:
	aq = base.B2i32(1073741823 < uint32(E))
	if aq == 0 {
		goto ab
	}
	F = E
	T = aq
	goto x
X:
	R = *(*int32)(unsafe.Add(a, uint32(ak)))
	if R == 0 {
		aB = R
		aC = n
		aD = B
		aE = h
		goto G
	}
	C = R
	goto Y
Z:
	an = S
	ao = al
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = bB - bC + ao
	if am != D {
		an = D
		ao = ap
		goto ac
	}
	E = ap
	goto aa
ab:
	ar = 1
	m.StepsLeft = b
	return E<<(uint(ar)%32) | ar
y:
	as = 0
	bE = m.G1
	if bE == 2 {
		goto ad
	}
	G = F
	au = as
ae:
	bL = m.G1
	if bL == 2 {
		goto af
	}
	av = as
ag:
	bS = m.G1
	if bS == 0 {
		goto ah
	}
	H = au
ai:
	bU = m.G1
	aw = 0
	if base.B2i32(bU == aw)|base.B2i32(av == aw) != 0 {
		goto aj
	}
	i = H
ak:
	bX = m.G1
	if bX == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		q = F
		r = T
		s = B
		t = d
		u = h
		v = 2
		goto a
	}
	V = aA
	goto z
ad:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(at)))
	bK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	G = bJ
	au = bK
	goto ae
am:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(az))) = G
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = H
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	aA = 0
	goto d
af:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	av = bR
	goto ag
ah:
	bT = *(*int32)(unsafe.Add(a, _consts[28]))
	H = bT
	goto ai
aj:
	U = 1
	m.StepsLeft = b - 1
	bV = Fn4236(m, H, U, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == U {
		goto am
	}
	i = bV
	goto ak
al:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax&16384 != 0 {
		goto an
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = G
	ay = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ay
	aA = i
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(i))) = ax&-16744449 | 32768
	ay = G
	goto ao
A:
	m.StepsLeft = b
	return V
B:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	J = cb
	goto C
D:
	m.StepsLeft = b - 1
	Fn5140(m, j, J)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = j
		r = J
		s = o
		t = d
		u = p
		v = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	W = cg
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, W, 25186900, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = W
		r = aC
		s = aD
		t = d
		u = aE
		v = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, g, h, d, W int32
	var X, aO, aP, aQ, aR, aS, aT, aU, e, aV, Y, c, H, aW, Z, aX int32
	var aa, x, aY, s, aZ, ab, I, a0, ac, a1, a2, y, ad, J, z, a3 int32
	var ae, a4, a5, i, A, K, a6, L, a7, a8, a9, ba, bb, af, bc, bd int32
	var j, ag, be, bf, bg, bh, bi, bj, bk, N, bl, ah, B, ai, bm, C int32
	var bn, aj, bo, bp, O, bq, t, ak, br, bs, P, bt, bu, al, bv, am int32
	var bw, an, ao, ap, bx, by, bz, bA, bB, bC, aq, bD, bE, bF, Q, bG int32
	var f, bH, u, bI, bJ, bK, bL, ar, D, bM, R, bN, bO, bP, bQ, bR int32
	var as, bS, bT, k, at, bU, bV, bW, bX, bY, bZ, b0, S, b1, au, E int32
	var av, b2, F, b3, aw, b4, b5, T, b6, v, ax, b7, b8, U, b9, ca int32
	var ay, cb, az, cc, aA, aB, aC, cd, ce, cf, cg, ch, ci, aD, cj, ck int32
	var cl, V, cm, l, cn, co, cp, cq, cr, n, o, p, q, cs, ct, cu int32
	var cv, cw, cx, w, cy, cz, cA int32
	G = 0
	aE = m.G1
	if aE == 2 {
		goto i
	}
	g = l0
	h = l1
	d = l2
	W = G
	X = G
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	e = G
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	c = W
	H = X
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	x = H
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	s = x
r:
	aZ = m.G1
	if s != 0 {
		goto s
	}
	ab = 1
t:
	I = 0
	a0 = m.G1
	if base.B2i32(a0 == I)|base.B2i32(e == I) != 0 {
		goto u
	}
	ac = I
v:
	if ac != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	J = h
	z = c
z:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	i = J
	A = z
	K = s
D:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	f = A
F:
	bH = m.G1
	if bH == 0 {
		goto G
	}
	u = K
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
J:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
c:
	bL = m.G1
	if bL == 0 {
		goto L
	}
	D = f
M:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	l = D
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
Q:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
U:
	cr = m.G1
	if cr == 0 {
		goto V
	}
b:
	m.StepsLeft = b
	return
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aJ
	h = aN
	d = aK
	W = aL
	X = aM
	goto j
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	c = Y
	H = base.B2i32(Y&-3 == 0)
	goto n
o:
	if H != 0 {
		goto U
	}
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	Z = 0
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&2048 == Z {
		aa = Z
		goto W
	}
f:
	aa = 6
W:
	x = base.B2i32(aa == 0)
	goto p
q:
	if x != 0 {
		i = h
		A = c
		K = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	s = c & 3
	goto r
s:
	ab = aZ
	goto t
u:
	ac = ab
	goto v
w:
	m.StepsLeft = b - 1
	Fn5669(m, g, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		n = h
		o = c
		p = s
		q = 0
		goto a
	}
	goto x
y:
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	if y == 0 {
		goto b
	}
	ad = y & 3
	if ad != 0 {
		goto b
	}
	J = ad
	z = y
	goto z
A:
	m.StepsLeft = b - 1
	Fn5669(m, g, z)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a4 = m.G1
	if a4 == ae {
		n = J
		o = z
		p = s
		q = ae
		goto a
	}
	goto B
C:
	m.StepsLeft = b
	return
E:
	L = 0
	a7 = m.G1
	if a7 == 2 {
		goto X
	}
	j = A
	ag = L
Y:
	be = m.G1
	if be == 2 {
		goto Z
	}
	N = L
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	B = ag
	ai = L
ac:
	bm = m.G1
	if bm == 0 {
		goto ad
	}
	C = B
ae:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(N == aj) != 0 {
		goto af
	}
	O = j
ag:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
	t = O
	ak = C
ai:
	br = m.G1
	if br == 0 {
		goto aj
	}
	P = ak
ak:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
	am = t
am:
	bw = m.G1
	if bw == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		n = i
		o = A
		p = K
		q = 2
		goto a
	}
	f = Q
	goto F
X:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j = bc
	ag = bd
	goto Y
g:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	Q = 0
	goto d
Z:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	N = bk
	goto aa
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	B = ah
	ai = ah & 32768
	goto ac
ad:
	if ai != 0 {
		t = j
		ak = B
		goto ai
	}
	C = int32(uint32(B)>>16) & 15
	goto ae
af:
	m.StepsLeft = b - 1
	bo = Fn6033(m, j, C)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = j
		ao = C
		ap = 0
		goto g
	}
	O = bo
	goto ag
ah:
	Q = O
	goto d
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(t+28)))
	P = bs
	goto ak
al:
	m.StepsLeft = b - 1
	bu = Fn6033(m, t, P)
	a = m.M
	b = m.StepsLeft
	al = 1
	bv = m.G1
	if bv == al {
		an = t
		ao = P
		ap = al
		goto g
	}
	am = bu
	goto am
an:
	Q = am
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	u = base.B2i32(f == 0)
	goto H
I:
	if u != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5669(m, g, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		n = i
		o = f
		p = u
		q = 3
		goto a
	}
	goto c
L:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ar != 2 {
		D = ar
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	m.StepsLeft = b
	return
N:
	R = 0
	bN = m.G1
	if bN == 2 {
		goto ao
	}
	k = D
	at = R
ap:
	bU = m.G1
	if bU == 2 {
		goto aq
	}
	S = R
ar:
	b1 = m.G1
	if b1 == 0 {
		goto as
	}
	E = at
	av = R
at:
	b2 = m.G1
	if b2 == 0 {
		goto au
	}
	F = E
av:
	b3 = m.G1
	aw = 0
	if base.B2i32(b3 == aw)|base.B2i32(S == aw) != 0 {
		goto aw
	}
	T = k
ax:
	b6 = m.G1
	if b6 == 0 {
		goto ay
	}
	v = T
	ax = F
az:
	b7 = m.G1
	if b7 == 0 {
		goto aA
	}
	U = ax
aB:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(S == 1) != 0 {
		goto aC
	}
	az = v
aD:
	cc = m.G1
	if cc == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		n = i
		o = D
		p = u
		q = 4
		goto a
	}
	l = V
	goto O
ao:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	bT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = bS
	at = bT
	goto ap
h:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aC
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	V = 0
	goto e
aq:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	S = b0
	goto ar
as:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	E = au
	av = au & 32768
	goto at
au:
	if av != 0 {
		v = k
		ax = E
		goto az
	}
	F = int32(uint32(E)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	b4 = Fn6033(m, k, F)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aA = k
		aB = F
		aC = 0
		goto h
	}
	T = b4
	goto ax
ay:
	V = T
	goto e
aA:
	b8 = *(*int32)(unsafe.Add(a, uint32(v+28)))
	U = b8
	goto aB
aC:
	m.StepsLeft = b - 1
	ca = Fn6033(m, v, U)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cb = m.G1
	if cb == ay {
		aA = v
		aB = U
		aC = ay
		goto h
	}
	az = ca
	goto aD
aE:
	V = az
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	if l == 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5669(m, g, l)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		n = i
		o = l
		p = u
		q = 5
		goto a
	}
	goto S
T:
	m.StepsLeft = b
	return
V:
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934594
	goto b
}
func Fn2260(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aJ, aK, aL, aM, aN, w, aO, aP, aQ, aR, c, o, ah, p, aS int32
	var aT, aU, aV, aW, aX, aY, e, aZ, l, a0, a1, ai, aj, R, f, q int32
	var a2, x, S, T, a3, ak, a4, a5, al, a6, am, a7, n, a8, a9, U int32
	var y, z, ba, A, bb, bc, bd, be, bf, B, bg, bh, bi, bj, d, an int32
	var ao, C, bk, bl, bm, bn, bo, bp, bq, D, br, bs, E, r, bt, ap int32
	var V, bu, aq, bv, bw, W, bx, by, ar, bz, F, bA, as, bB, bC, bD int32
	var bE, bF, bG, bH, bI, X, Y, Z, bJ, bK, bL, bM, bN, bO, G, bP int32
	var bQ, bR, at, bS, bT, s, t, u, bU, bV, bW, H, I, J, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, K, b5, b6, b7, b8, b9, ca, cb, aa, cc int32
	var au, cd, ce, L, cf, cg, av, ch, aw, ci, ax, ay, cj, ck, cl, cm int32
	var cn, az, co, cp, cq, cr, cs, aA, ct, N, cu, cv, cw, ab, ac, ad int32
	var ae, cx, cy, cz, cA, cB, cC, cD, cE, O, cF, cG, cH, cI, cJ, cK int32
	var cL, af, cM, aB, cN, cO, P, cP, cQ, aC, cR, aD, cS, aE, aF, cT int32
	var cU, cV, cW, cX, aG, cY, cZ, c0, c1, c2, aH, c3, ag, c4, c5, c6 int32
	var g, h, i, j, k, c7, c8, c9, da, db, dc, Q, dd, de, df int32
	var dg, aI int64
	_ = bG
	v = 0
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	c = l0
	o = v
	ah = v
	p = v
k:
	aS = m.G1
	if aS == 2 {
		goto l
	}
	e = v
m:
	aZ = m.G1
	if aZ != 0 {
		goto n
	}
	l = base.B2i32(c == 0)
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	R = o
	f = l
	q = p
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	T = R
s:
	a3 = m.G1
	ak = 0
	if base.B2i32(a3 == ak)|base.B2i32(e == ak) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	al = T
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	y = al
	z = q
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	s = y
	t = f
	u = z
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	H = s
	I = t
	J = u
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	N = c
H:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	ab = N
	ac = H
	ad = I
	ae = J
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	ag = ab
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	c6 = m.G1
	if c6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aO
	o = aR
	ah = aP
	p = aQ
	goto k
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = k
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	m.StepsLeft = b
	return 0
l:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e = aY
	goto m
n:
	l = ah
	goto o
p:
	if l != 0 {
		s = o
		t = l
		u = p
		goto b
	}
	if c&3 != 0 {
		s = o
		t = l
		u = p
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 12 {
		s = o
		t = l
		u = p
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = ai & -2
	R = aj
	f = aj
	q = ai
	goto q
r:
	x = R
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27718248 {
		al = x
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if S != 0 {
		x = S
		goto R
	}
	T = S
	goto s
t:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27718248)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		g = c
		h = T
		i = f
		j = q
		k = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	am = c + 20
	if q&1 == 0 {
		goto S
	}
	n = am
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+52)))
	if a9&2 != 0 {
		H = n
		I = f
		J = q
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if U == 0 {
		ab = c
		ac = n
		ad = f
		ae = U
		goto L
	}
	y = n
	z = U
	goto y
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	n = a7
	goto T
z:
	A = 0
	bb = m.G1
	if bb == 2 {
		goto U
	}
	d = z
	an = A
	ao = A
	C = A
V:
	bk = m.G1
	if bk == 2 {
		goto W
	}
	D = A
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	E = an
	r = ao
Z:
	bt = m.G1
	if E != 0 {
		goto aa
	}
	ap = 1
ab:
	V = 0
	bu = m.G1
	if base.B2i32(bu == V)|base.B2i32(D == V) != 0 {
		goto ac
	}
	aq = V
ad:
	if aq != 0 {
		goto ae
	}
af:
	bw = m.G1
	if bw != 0 {
		goto ag
	}
	W = 0
ah:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(D == 1) != 0 {
		goto ai
	}
	F = C
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
al:
	bD = m.G1
	if bD|F == 0 {
		goto am
	}
an:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(D == 2) != 0 {
		goto ao
	}
e:
	bI = m.G1
	if bI == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	bS = m.G1
	if bS == at {
		g = c
		h = y
		i = f
		j = z
		k = at
		goto a
	}
	goto A
U:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = bg
	an = bj
	ao = bh
	C = bi
	goto V
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = Z
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Y
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	goto c
W:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	D = bq
	goto X
Y:
	if d == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int64)(unsafe.Add(a, uint32(d)+136))
	E = base.B2i32(dg <= 0)
	r = bs
	goto Z
aa:
	ap = bt
	goto ab
ac:
	aq = ap
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2359(m, r, d)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		X = E
		Y = C
		Z = 0
		goto d
	}
	goto af
ag:
	W = E
	goto ah
ai:
	m.StepsLeft = b - 1
	by = Fn2360(m, d)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bz = m.G1
	if bz == ar {
		X = W
		Y = C
		Z = ar
		goto d
	}
	F = by
	goto aj
ak:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = as
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(bB)
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aI
	bC = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = as
	goto al
am:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if bE == 0 {
		goto e
	}
	goto an
ao:
	m.StepsLeft = b - 1
	bG = Fn2361(m, r, F)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		X = W
		Y = F
		Z = 2
		goto d
	}
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	m.StepsLeft = b
	return c
C:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25181882)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = c
		h = s
		i = t
		j = u
		k = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bY = m.G1
	if bY == 2 {
		goto ap
	}
	K = 25229473
aq:
	b5 = m.G1
	if b5 == 2 {
		goto ar
	}
	aa = 0
as:
	cc = m.G1
	au = 0
	if base.B2i32(cc == au)|base.B2i32(aa == au) != 0 {
		goto at
	}
	L = K
au:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
	aw = L
aw:
	ci = m.G1
	if ci == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G1
	if ct == 1 {
		g = c
		h = H
		i = I
		j = J
		k = 3
		goto a
	}
	N = aA
	goto H
ap:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	K = b4
	goto aq
g:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ay
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + az
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ax
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + az
	aA = 0
	goto f
ar:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aa = cb
	goto as
at:
	m.StepsLeft = b - 1
	cd = Fn9580(m, K)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ax = K
		ay = 0
		goto g
	}
	L = cd
	goto au
av:
	m.StepsLeft = b - 1
	cg = Fn10647(m, L)
	a = m.M
	b = m.StepsLeft
	av = 1
	ch = m.G1
	if ch == av {
		ax = L
		ay = av
		goto g
	}
	aw = cg
	goto aw
ax:
	aA = aw
	goto f
I:
	m.StepsLeft = b - 1
	Fn5099(m, N, 25264084, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		g = N
		h = H
		i = I
		j = J
		k = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cy = m.G1
	if cy == 2 {
		goto ay
	}
	O = 25229473
az:
	cF = m.G1
	if cF == 2 {
		goto aA
	}
	af = 0
aB:
	cM = m.G1
	aB = 0
	if base.B2i32(cM == aB)|base.B2i32(af == aB) != 0 {
		goto aC
	}
	P = O
aD:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(af == 1) != 0 {
		goto aE
	}
	aD = P
aF:
	cS = m.G1
	if cS == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		g = ab
		h = ac
		i = ad
		j = ae
		k = 5
		goto a
	}
	ag = aH
	goto N
ay:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	O = cE
	goto az
i:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aF
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aG
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aE
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + aG
	aH = 0
	goto h
aA:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	af = cL
	goto aB
aC:
	m.StepsLeft = b - 1
	cN = Fn9580(m, O)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		aE = O
		aF = 0
		goto i
	}
	P = cN
	goto aD
aE:
	m.StepsLeft = b - 1
	cQ = Fn10647(m, P)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cR = m.G1
	if cR == aC {
		aE = P
		aF = aC
		goto i
	}
	aD = cQ
	goto aF
aG:
	aH = aD
	goto h
O:
	m.StepsLeft = b - 1
	Fn5099(m, ag, 25180936, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = ag
		h = ac
		i = ad
		j = ae
		k = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a8, a9, ba, bb, bc, A, bd, be, bf, bg, c, r, am, s, bh int32
	var bi, bj, bk, bl, bm, bn, d, bo, p, bp, bq, an, ao, U, i, t int32
	var br, B, V, W, bs, ap, bt, bu, aq, bv, ar, bw, q, bx, by, X int32
	var C, D, bz, e, bA, bB, bC, bD, bE, f, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, g, as, at, au, av, aw, ax, ay, bN, bO, bP, bQ, bR, bS int32
	var bT, az, bU, aA, Y, aB, bV, Z, aC, aD, aE, aF, E, u, v, aG int32
	var aH, F, bW, bX, aa, aI, aJ, aK, ab, G, H, I, ac, bY, aL, aM int32
	var ad, bZ, aN, b0, b1, b2, aO, aP, J, b3, aQ, ae, b4, aR, b5, aS int32
	var b6, b7, b8, b9, ca, cb, cc, cd, h, ce, cf, cg, aT, ch, ci, w int32
	var x, y, cj, ck, cl, K, L, N, cm, cn, co, cp, cq, cr, cs, ct int32
	var O, cu, cv, cw, cx, cy, cz, cA, af, cB, aU, cC, cD, P, cE, cF int32
	var aV, cG, aW, cH, aX, aY, cI, cJ, cK, cL, cM, aZ, cN, cO, cP, cQ int32
	var cR, a0, cS, Q, cT, cU, cV, ag, ah, ai, aj, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, R, c4, c5, c6, c7, c8, c9, da, ak, db, a1, dc, dd int32
	var S, de, df, a2, dg, a3, dh, a4, a5, di, dj, dk, dl, dm, a6, dn int32
	var do, dp, dq, dr, a7, ds, al, dt, du, dv, j, k, l, n, o, dw int32
	var dx, dy, dz, dA, dB, T, dC, dD, dE int32
	var dF int64
	z = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	c = l0
	r = z
	am = z
	s = z
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	d = z
l:
	bo = m.G1
	if bo != 0 {
		goto m
	}
	p = base.B2i32(c == 0)
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	U = r
	i = p
	t = s
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	W = U
r:
	bs = m.G1
	ap = 0
	if base.B2i32(bs == ap)|base.B2i32(d == ap) != 0 {
		goto s
	}
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	aq = W
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	C = aq
	D = t
x:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	w = C
	x = i
	y = D
b:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
C:
	cl = m.G1
	if cl == 0 {
		goto D
	}
	K = w
	L = x
	N = y
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	Q = c
G:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	ag = Q
	ah = K
	ai = L
	aj = N
K:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	al = ag
M:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
O:
	dv = m.G1
	if dv == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	be = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = bd
	r = bg
	am = be
	s = bf
	goto j
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = o
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = n
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	m.StepsLeft = b
	return 0
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	d = bn
	goto l
m:
	p = am
	goto n
o:
	if p != 0 {
		w = r
		x = p
		y = s
		goto b
	}
	if c&3 != 0 {
		w = r
		x = p
		y = s
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		w = r
		x = p
		y = s
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = an & -2
	U = ao
	i = ao
	t = an
	goto p
q:
	B = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27718248 {
		aq = B
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if V != 0 {
		B = V
		goto Q
	}
	W = V
	goto r
s:
	m.StepsLeft = b - 1
	Fn5139(m, i, 27718248)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = c
		k = W
		l = i
		n = t
		o = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ar = c + 20
	if t&1 == 0 {
		goto R
	}
	q = ar
S:
	bx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+52)))
	if by&2 != 0 {
		K = q
		L = i
		N = t
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X == 0 {
		ag = c
		ah = q
		ai = i
		aj = X
		goto K
	}
	C = q
	D = X
	goto x
R:
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	q = bw
	goto S
y:
	e = 0
	bA = m.G1
	if bA == 2 {
		goto T
	}
	g = D
	as = e
	at = e
	au = e
	av = e
	aw = e
	ax = e
	ay = e
U:
	bN = m.G1
	if bN == 2 {
		goto V
	}
	az = e
W:
	bU = m.G1
	if bU == 0 {
		goto X
	}
	Y = at
	aB = ay
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	aC = Y
	aD = au
	aE = av
aa:
	aF = as
	E = aC
	u = aD
	v = aE
	aG = aw
	aH = ax
	F = aB
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	G = aF
	H = v
	I = aG
	ac = aH
ad:
	bY = m.G1
	if bY|ac == 0 {
		goto ae
	}
	ad = ac
af:
	bZ = m.G1
	aN = 0
	if base.B2i32(bZ == aN)|base.B2i32(az == aN) != 0 {
		goto ag
	}
ah:
	b1 = m.G1
	if b1 == 0 {
		goto ai
	}
	aO = F
aj:
	aP = ad
	J = aO
ak:
	b3 = m.G1
	if b3 == 0 {
		goto al
	}
am:
	aR = H
an:
	b5 = m.G1
	if b5 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = 1
	ch = m.G1
	if ch == aT {
		j = c
		k = C
		l = i
		n = D
		o = aT
		goto a
	}
	goto z
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 32
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = bF
	as = bM
	at = bG
	au = bH
	av = bI
	aw = bJ
	ax = bK
	ay = bL
	goto U
ap:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = G
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 32
	goto c
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	az = bT
	goto W
X:
	aA = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	Y = base.B2i32(0 < aA)
	aB = aA
	goto Y
Z:
	if Y != 0 {
		Z = 0
		aC = Z
		aD = Z
		aE = Z
		goto aa
	}
	aR = 0
	goto an
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+100))
	aa = bX + E
	aI = aa + 16
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if aJ&4 == 0 {
		ab = v
		goto d
	}
	dF = *(*int64)(unsafe.Add(a, uint32(aa)))
	if 1 < uint64(dF) {
		ab = v
		goto d
	}
	if 30 < uint32(u) {
		goto aq
	}
	aK = int32(1) << (uint(u) % 32)
ar:
	ab = v | aK
d:
	G = aI
	H = ab
	I = aa
	ac = aJ & 36864
	goto ad
aq:
	aK = -2147483648
	goto ar
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(I+24)))
	aM = base.B2i32(aL == 0)
	if aL == 0 {
		aP = aM
		J = F
		goto ak
	}
	ad = aM
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2435(m, I)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ap
	}
	goto ah
ai:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	aO = b2
	goto aj
al:
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aQ)
	ae = u + aQ
	b4 = base.B2i32(ae < base.I32_extend16_s(J))
	if ae < base.I32_extend16_s(J) {
		aF = G
		E = E + 40
		u = ae
		v = H
		aG = b4
		aH = aP
		F = J
		goto ab
	}
	goto am
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+220))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if b6&(aR^aS)^aS != 0 {
		goto as
	}
at:
	goto c
as:
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+152)) = uint8(b7)
	goto at
A:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25181882)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = c
		k = w
		l = x
		n = y
		o = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cn = m.G1
	if cn == 2 {
		goto au
	}
	O = 25229473
av:
	cu = m.G1
	if cu == 2 {
		goto aw
	}
	af = 0
ax:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(af == aU) != 0 {
		goto ay
	}
	P = O
az:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(af == 1) != 0 {
		goto aA
	}
	aW = P
aB:
	cH = m.G1
	if cH == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		j = c
		k = K
		l = L
		n = N
		o = 3
		goto a
	}
	Q = a0
	goto G
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	O = ct
	goto av
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aY
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aZ
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aX
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aZ
	a0 = 0
	goto e
aw:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	af = cA
	goto ax
ay:
	m.StepsLeft = b - 1
	cC = Fn9580(m, O)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aX = O
		aY = 0
		goto f
	}
	P = cC
	goto az
aA:
	m.StepsLeft = b - 1
	cF = Fn10647(m, P)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cG = m.G1
	if cG == aV {
		aX = P
		aY = aV
		goto f
	}
	aW = cF
	goto aB
aC:
	a0 = aW
	goto e
H:
	m.StepsLeft = b - 1
	Fn5099(m, Q, 25264084, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = Q
		k = K
		l = L
		n = N
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cX = m.G1
	if cX == 2 {
		goto aD
	}
	R = 25229473
aE:
	c4 = m.G1
	if c4 == 2 {
		goto aF
	}
	ak = 0
aG:
	db = m.G1
	a1 = 0
	if base.B2i32(db == a1)|base.B2i32(ak == a1) != 0 {
		goto aH
	}
	S = R
aI:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ak == 1) != 0 {
		goto aJ
	}
	a3 = S
aK:
	dh = m.G1
	if dh == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		j = ag
		k = ah
		l = ai
		n = aj
		o = 5
		goto a
	}
	al = a7
	goto M
aD:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	R = c3
	goto aE
h:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a5
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + a6
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a4
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + a6
	a7 = 0
	goto g
aF:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ak = da
	goto aG
aH:
	m.StepsLeft = b - 1
	dc = Fn9580(m, R)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		a4 = R
		a5 = 0
		goto h
	}
	S = dc
	goto aI
aJ:
	m.StepsLeft = b - 1
	df = Fn10647(m, S)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dg = m.G1
	if dg == a2 {
		a4 = S
		a5 = a2
		goto h
	}
	a3 = df
	goto aK
aL:
	a7 = a3
	goto g
N:
	m.StepsLeft = b - 1
	Fn5099(m, al, 25180936, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		j = al
		k = ah
		l = ai
		n = aj
		o = 6
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2358(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, S, T, U, V, W, l, X, Y, Z, aa, d, z, A, B, ab int32
	var ac, ad, ae, af, ag, ah, e, ai, aj, ak, al, n, c, o, am, an int32
	var ao, ap, C, p, D, E, w, aq, F, ar, as, at, g, au, G, av int32
	var aw, H, ax, h, ay, q, az, aA, r, aB, I, aC, aD, J, K, L int32
	var aE, N, s, t, aF, O, aG, aH, aI, aJ, aK, P, x, aL, aM, y int32
	var aN, u, Q, R, aO, aP, aQ, aR, aS, aT, i, j, k, aU, aV, aW int32
	var aX, aY, aZ, v, a0, a1, a2 int32
	f = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	d = l0
	z = f
	A = f
	B = f
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	e = f
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	n = z
	c = A
	o = B
h:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto i
	}
	if n != 0 {
		P = d
		x = n
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	ap = ao + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(ap)
	C = *(*int32)(unsafe.Add(a, _consts[29]))
	p = C
	D = base.B2i32(C == 0)
k:
	if D != 0 {
		goto l
	}
	E = 1
m:
	w = 0
	aq = m.G1
	if base.B2i32(aq == w)|base.B2i32(e == w) != 0 {
		goto n
	}
	F = w
o:
	if F != 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	g = p
s:
	au = m.G1
	if g != 0 {
		goto t
	}
	G = 1
u:
	if G != 0 {
		goto v
	}
	q = g
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	r = d
y:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	J = r
A:
	K = J
	L = q
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	s = K
	t = L
D:
	aF = m.G1
	if t != 0 {
		goto E
	}
	O = 1
F:
	if O != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
	P = s
	x = t
j:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if y == 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	u = y
	Q = base.B2i32(aN&144 == 0)
K:
	if Q != 0 {
		goto L
	}
	R = 1
M:
	if R != 0 {
		goto N
	}
O:
	aR = m.G1
	if aR == 0 {
		goto P
	}
b:
	aT = m.G1
	if aT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = X
	z = Y
	A = Z
	B = aa
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = k
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = b
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	e = ah
	goto f
g:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+124))
	n = base.B2i32(al == 0)
	c = ak
	o = aj
	goto h
i:
	p = n
	D = f
	goto k
l:
	E = am
	goto m
n:
	F = E
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		i = d
		j = p
		k = 0
		goto a
	}
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)+312))
	g = at
	goto s
t:
	G = au
	goto u
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
	h = g
S:
	ay = m.G1
	if ay == 0 {
		goto T
	}
U:
	q = h
	goto w
R:
	m.StepsLeft = b - 1
	aw = Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	ax = m.G1
	if ax == H {
		i = d
		j = g
		k = H
		goto a
	}
	h = aw
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = h
	if h == 0 {
		K = d
		L = h
		goto B
	}
	goto U
x:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+124))
	r = aA
	goto y
z:
	I = 1
	m.StepsLeft = b - 1
	aC = Fn2366(m, q, r, -1, I, -1)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == I {
		i = r
		j = q
		k = 2
		goto a
	}
	J = aC
	goto A
C:
	N = *(*int32)(unsafe.Add(a, _consts[30]))
	s = N
	t = base.B2i32(N == 0)
	goto D
E:
	O = aF
	goto F
G:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	goto H
V:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		i = s
		j = t
		k = 3
		goto a
	}
	goto W
I:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	aK = aJ - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(aK)
	goto b
J:
	u = P
	Q = x
	goto K
L:
	R = aL
	goto M
N:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	aQ = m.G1
	if aQ == 0 {
		goto b
	}
	goto O
X:
	m.StepsLeft = b - 1
	Fn2367(m, u)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = u
		j = x
		k = 4
		goto a
	}
	goto Y
P:
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(aS)
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	m.StepsLeft = b
	return o
}
func Fn2381(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, e, A, B, C int32
	var D, ai, aj, ak, al, am, an, ao, j, ap, E, u, F, aq, G, H int32
	var I, J, k, ar, as, K, b, d, l, n, at, au, av, L, aw, N int32
	var O, P, o, ax, Q, ay, az, h, aA, aB, p, aC, aD, q, aE, aF int32
	var R, aG, v, aH, aI, S, aJ, aK, T, U, V, W, w, aL, aM, r int32
	var aN, aO, s, t, aP, X, aQ, x, y, z, aR, aS, aT, aU, aV, aW int32
	var i, aX, aY, aZ int32
	_, _ = aI, aJ
	f = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	e = l0
	A = f
	B = f
	C = f
	D = f
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	j = f
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	u = B
	F = D
i:
	aq = m.G1
	if u != 0 {
		goto j
	}
	G = 1
k:
	if G != 0 {
		goto l
	}
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
o:
	m.StepsLeft = c
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = ad
	A = ah
	B = ae
	C = af
	D = ag
	goto e
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = z
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 20
	m.StepsLeft = c
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	j = ao
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	u = base.B2i32(E == 0)
	F = E
	goto i
j:
	G = aq
	goto k
l:
	H = A
	I = u
	J = C
	k = F
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = m.G1
	if ar == 0 {
		goto q
	}
	b = H
	d = I
	l = J
	n = k
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	o = l
t:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(j == Q) != 0 {
		goto u
	}
v:
	az = m.G1
	if az == 0 {
		s = b
		t = o
		goto b
	}
	h = o
c:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	p = b
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	q = p
z:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	v = q
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	U = v
	V = h
D:
	W = U
	w = V
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	r = W
G:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	s = r
	t = w
b:
	aP = m.G1
	if n != 0 {
		goto J
	}
	X = 1
K:
	if X == 0 {
		H = s
		I = d
		J = t
		k = n
		goto p
	}
	goto m
q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = K
	d = k
	l = base.B2i32(K == 0)
	n = as
	goto r
s:
	if l != 0 {
		h = l
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(au) <= uint32(d) {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(av) <= uint32(d) {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(aw)) {
		N = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		s = b
		t = N
		goto b
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+552))
	P = base.B2i32(O == 0)
	if O == 0 {
		h = P
		goto c
	}
	o = P
	goto t
M:
	L = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	s = b
	t = L
	goto b
u:
	m.StepsLeft = c - 1
	Fn2290(m, b, d)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		x = b
		y = o
		z = 0
		goto a
	}
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	p = base.B2i32(aB == 0)
	goto x
y:
	if p != 0 {
		W = p
		w = h
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	q = aD
	goto z
A:
	m.StepsLeft = c - 1
	aF = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	R = 1
	aG = m.G1
	if aG == R {
		x = q
		y = h
		z = R
		goto a
	}
	v = aF
	goto B
C:
	aI = 28492568
	S = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = S - v
	aJ = 28492604
	aK = *(*int32)(unsafe.Add(a, _consts[34]))
	T = aK - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = T
	U = T
	V = S
	goto D
F:
	aM = *(*int32)(unsafe.Add(a, _consts[35]))
	r = aM
	goto G
H:
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		x = r
		y = w
		z = 2
		goto a
	}
	goto I
J:
	X = aP
	goto K
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	goto o
}
func Fn2640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, aF, g, K int32
	var L, N, O, P, Q, aG, aH, aI, aJ, aK, aL, aM, z, l, f, R int32
	var S, T, U, aN, aO, n, o, A, p, aP, V, q, aQ, aR, aS, aT int32
	var aU, i, aV, aW, aX, aY, B, C, W, X, aZ, a0, a1, a2, a3, a4 int32
	var a5, Y, a6, a7, D, r, E, s, a8, Z, a9, ba, t, bb, aa, bc int32
	var bd, be, bf, bg, bh, j, bi, bj, bk, bl, bm, bn, bo, u, bp, bq int32
	var ab, br, c, bs, F, G, bt, bu, bv, ac, ad, ae, bw, bx, af, ag int32
	var v, w, by, x, H, bz, ah, ai, bA, aj, ak, bB, bC, al, am, bD int32
	var bE, bF, bG, bH, bI, e, bJ, bK, bL int32
	var bM, bN, an, ao, y, ap, I, bO, J, bP, aq, ar, k, as, at int64
	h = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	g = l0
	K = l1
	L = l2
	an = l3
	N = h
	O = h
	P = h
	ao = 0
	Q = h
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	z = h
g:
	l = K
	f = L
	y = an
	R = N
	S = O
	T = P
	ap = ao
	U = Q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto i
	}
	n = T
	o = U
j:
	A = R
	p = S
	I = ap
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	V = 0
	if base.B2i32(aP == V)|base.B2i32(z == V) != 0 {
		goto l
	}
	k = I
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	u = A
o:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(z == 1) != 0 {
		goto p
	}
	c = u
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	G = p
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	ad = c
	ae = G
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	af = ad
	ag = ae
w:
	v = af
	w = ag
x:
	by = m.G1
	if by == 0 {
		goto y
	}
	x = v
	H = w
a:
	bz = m.G1
	if bz == 0 {
		goto z
	}
	ah = x
	ai = H
A:
	bA = m.G1
	if bA != 0 {
		goto B
	}
	if ai != 51 {
		goto C
	}
	aj = g + 20
D:
	ak = aj
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
C:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 44
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = az
	K = aF
	L = aA
	an = bM
	N = aB
	O = aC
	P = aD
	ao = bN
	Q = aE
	goto e
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = am
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 44
	m.StepsLeft = b
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	z = aM
	goto g
i:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = aO
	o = f & 131071
	goto j
l:
	q = 0
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	B = n
	J = y
	C = q
	W = q
	X = q
I:
	aZ = m.G1
	if aZ == 2 {
		goto J
	}
	Y = q
K:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	r = C
	E = W
	s = X
M:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(Y == Z) != 0 {
		goto N
	}
	t = r
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		al = A
		at = I
		am = 0
		goto b
	}
	k = ar
	goto m
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = *(*int64)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	B = aV
	J = bO
	C = aW
	W = aY
	X = aX
	goto I
Q:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	ar = 0
	goto c
J:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	Y = a5
	goto K
L:
	a7 = m.G0
	D = a7 - 16
	m.G0 = D
	r = C & 255
	E = D + 8
	s = D
	goto M
N:
	m.StepsLeft = b - 1
	a9 = Fn12541(m, B, J, r, E)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto Q
	}
	t = a9
	goto O
P:
	if t != 0 {
		goto R
	}
	bP = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aq = bP
S:
	m.G0 = s + 16
	ar = aq
	goto c
R:
	if t == 76 {
		goto T
	}
	aa = t
U:
	*(*int32)(unsafe.Add(a, _consts[36])) = aa
	aq = -1
	goto S
T:
	aa = 70
	goto U
n:
	bn = base.B2i32(k < 0)
	if k < 0 {
		ad = bn
		ae = p
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, _consts[37]))
	u = bo
	goto o
p:
	m.StepsLeft = b - 1
	bq = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, n, l, o)
	a = m.M
	b = m.StepsLeft
	ab = 1
	br = m.G1
	if br == ab {
		al = u
		at = k
		am = ab
		goto b
	}
	c = bq
	goto q
r:
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	if base.B2i32(F == 27)&base.B2i32(c < 0) != 0 {
		A = c
		p = F
		I = k
		goto k
	}
	G = F
	goto s
t:
	bu = base.B2i32(c < 0)
	if c < 0 {
		v = c
		w = G
		goto x
	}
	bv = base.B2i32(f <= c)
	if f <= c {
		x = c
		H = bv
		goto a
	}
	ac = base.B2i32(c == 0)
	if c == 0 {
		x = c
		H = ac
		goto a
	}
	as = base.I64_extend_i32_u(c)
	l = l + c
	f = f - c
	y = as + y
	R = c
	S = ac
	T = bu
	ap = as
	U = o
	goto h
v:
	bx = *(*int32)(unsafe.Add(a, _consts[36]))
	af = -1
	ag = bx
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	if v < f {
		ah = v
		ai = w
		goto A
	}
	m.StepsLeft = b
	return 0
z:
	if x < f {
		ak = g + 20
		goto E
	}
	m.StepsLeft = b
	return 0
B:
	aj = ah
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	m.StepsLeft = b
	return 13
G:
	m.StepsLeft = b
	return 778
}
func Fn2886(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, R, S, T, U, h, V, W, X, Y, d, c, A, v, Z int32
	var aa, ab, ac, ad, ae, af, e, ag, ah, i, ai, B, C, f, j, aj int32
	var D, ak, al, E, w, am, F, G, H, k, an, l, ao, ap, aq, ar int32
	var as, at, I, J, x, au, K, av, aw, g, ax, ay, n, az, aA, o int32
	var aB, aC, aD, y, aE, aF, aG, aH, aI, L, N, O, P, aJ, aK, z int32
	var aL, aM, p, q, r, s, aN, aO, aP, aQ, aR, aS, t, aT, aU, aV int32
	_, _ = aF, aH
	u = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	d = l0
	c = l1
	A = u
	v = u
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	e = u
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	i = A
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	B = i
	C = v
k:
	f = B
	j = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(e == D) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	F = f
	G = j
p:
	H = F
	k = G
q:
	an = m.G1
	if an != 0 {
		goto r
	}
	l = base.B2i32(d == 0)
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	x = l
u:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	g = x
c:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	n = d
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	o = n
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	y = g
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
	N = o
F:
	O = N
	P = y
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	z = O
I:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
b:
	m.StepsLeft = b
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = V
	c = Y
	A = W
	v = X
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = s
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
	goto g
h:
	if c == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	i = base.B2i32(ah <= 0)
	goto i
j:
	if i != 0 {
		H = i
		k = v
		goto q
	}
	B = c + 12
	C = 0
	goto k
m:
	m.StepsLeft = b - 1
	Fn2885(m, d, f)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		p = d
		q = f
		r = j
		s = 0
		goto a
	}
	goto n
o:
	E = f + 24
	w = j + 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if w < am {
		f = E
		j = w
		goto l
	}
	F = E
	G = w
	goto p
r:
	l = H
	goto s
t:
	if l != 0 {
		g = l
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ap) <= uint32(c) {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aq) <= uint32(c) {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(as)) {
		at = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = at
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
K:
	I = *(*int32)(unsafe.Add(a, uint32(d)+552))
	J = base.B2i32(I == 0)
	if I == 0 {
		g = J
		goto c
	}
	x = J
	goto u
L:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn2290(m, d, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	av = m.G1
	if av == K {
		p = d
		q = x
		r = k
		s = K
		goto a
	}
	goto w
x:
	m.StepsLeft = b
	return
y:
	ay = *(*int32)(unsafe.Add(a, _consts[31]))
	n = base.B2i32(ay == 0)
	goto z
A:
	if n != 0 {
		O = n
		P = g
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, _consts[32]))
	o = aA
	goto B
C:
	m.StepsLeft = b - 1
	aC = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		p = o
		q = g
		r = k
		s = 2
		goto a
	}
	y = aC
	goto D
E:
	aF = 28492568
	aG = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aG - y
	aH = 28492604
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	L = aI - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = L
	N = L
	goto F
H:
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
	z = aK
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		p = z
		q = P
		r = k
		s = 3
		goto a
	}
	goto b
	goto b
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aH, aI, aJ, aK, aL, e, aM, aN, aO, aP, aQ, aR, aS, aT, o int32
	var i, t, j, u, O, P, Q, aU, aV, aW, aX, aY, aZ, a0, v, a1 int32
	var a2, k, a3, a4, R, c, w, S, a5, x, a6, T, U, V, W, X int32
	var Y, Z, y, aa, d, z, ab, a7, A, a8, ac, ad, ae, af, ag, ah int32
	var ai, B, a9, p, ba, bb, C, aj, ak, D, E, al, bc, bd, am, F int32
	var an, G, ao, q, H, r, be, bf, bg, bh, bi, l, ap, aq, bj, ar int32
	var bk, bl, bm, I, bn, bo, J, bp, s, bq, br, bs, as, at, K, bt int32
	var au, bu, bv, bw, bx, by, bz, f, bA, bB, bC int32
	var av, L, aw, ax, ay, az, aA, bD, g, aB, N, aC, aD, aE, aF, aG int64
	var bE, h int64
	n = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	o = l1
	i = l2
	t = l3
	j = l4
	u = l5
	O = n
	P = n
	Q = n
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	v = n
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	q = O
	H = P
	r = Q
l:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto m
	}
	if q != 0 {
		s = q
		goto n
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if uint32(bg) < 2 {
		K = 0
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	l = bh
	ap = bi
o:
	if ap != 0 {
		goto p
	}
	aq = 1
q:
	if aq != 0 {
		goto r
	}
s:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	J = l
u:
	bp = m.G1
	if bp == 0 {
		K = J
		goto c
	}
	s = J
n:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	at = s
w:
	K = at
c:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 32
	aL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = aM
	i = aT
	t = aN
	j = aO
	u = aP
	O = aQ
	P = aR
	Q = aS
	goto h
d:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = au
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 32
	m.StepsLeft = b
	return 0
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	v = a0
	goto j
k:
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R & 255
	if R < 0 {
		goto y
	}
z:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 0 <= aa {
		goto A
	}
	d = j + 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ab = z & 255
	if 0 <= z {
		goto B
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= A {
		goto C
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aB = base.I64_extend_i32_u(ac) & 255
	if 0 <= ac {
		h = aB
		goto a
	}
	N = 255
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aC = base.I64_extend_i32_u(z)&N<<14 ^ base.I64_extend_i32_u(A)&N<<7 ^ aB<<21 ^ base.I64_extend_i32_u(ad)&N ^ 270548992
	if 0 <= ad {
		h = aC
		goto a
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	aD = base.I64_extend_i32_u(ae)&255 ^ aC<<7 ^ 16384
	if 0 <= ae {
		h = aD
		goto a
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	aE = base.I64_extend_i32_u(af)&255 ^ aD<<7 ^ 16384
	if 0 <= af {
		h = aE
		goto a
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aF = base.I64_extend_i32_u(ag)&255 ^ aE<<7 ^ 16384
	if 0 <= ag {
		h = aF
		goto a
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aG = base.I64_extend_i32_u(ah)&255 ^ aF<<7 ^ 16384
	if 0 <= ah {
		h = aG
		goto a
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	h = bE | aG<<8 ^ 32768
a:
	if 4294967296 <= uint64(h) {
		goto D
	}
	ai = base.I32_wrap_i64(h)
E:
	B = ai
e:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = B
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	p = a9
F:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if C < p {
		goto G
	}
	aj = p
H:
	ak = base.I32_div_s(aj-13, int32(2))
	if ak != 0 {
		goto I
	}
J:
	G = 0
K:
	if G != 0 {
		goto L
	}
	ao = C - p
M:
	q = ao
	H = k
	r = bb
	goto l
y:
	c = i + 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	S = w & 255
	if 0 <= w {
		goto N
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= x {
		goto O
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	av = base.I64_extend_i32_u(T) & 255
	if 0 <= T {
		g = av
		goto b
	}
	L = 255
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	aw = base.I64_extend_i32_u(w)&L<<14 ^ base.I64_extend_i32_u(x)&L<<7 ^ av<<21 ^ base.I64_extend_i32_u(U)&L ^ 270548992
	if 0 <= U {
		g = aw
		goto b
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	ax = base.I64_extend_i32_u(V)&255 ^ aw<<7 ^ 16384
	if 0 <= V {
		g = ax
		goto b
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	ay = base.I64_extend_i32_u(W)&255 ^ ax<<7 ^ 16384
	if 0 <= W {
		g = ay
		goto b
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	az = base.I64_extend_i32_u(X)&255 ^ ay<<7 ^ 16384
	if 0 <= X {
		g = az
		goto b
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aA = base.I64_extend_i32_u(Y)&255 ^ az<<7 ^ 16384
	if 0 <= Y {
		g = aA
		goto b
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	g = bD | aA<<8 ^ 32768
b:
	if 4294967296 <= uint64(g) {
		goto P
	}
	Z = base.I32_wrap_i64(g)
Q:
	y = Z
f:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = y
	goto z
N:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = a5&127<<7 | S
	goto f
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = x&255 | (S<<7&16256 | a6&127<<14)
	goto f
P:
	Z = -1
	goto Q
A:
	p = aa & 255
	goto F
B:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = a7&127<<7 | ab
	goto e
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = A&255 | (ab<<7&16256 | a8&127<<14)
	goto e
D:
	ai = -1
	goto E
G:
	aj = C
	goto H
I:
	D = i + a3
	E = j + a4
	al = ak
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	am = bc - bd
	if am != 0 {
		G = am
		goto K
	}
	F = 1
	an = al - F
	if an != 0 {
		D = D + F
		E = E + F
		al = an
		goto R
	}
	goto J
L:
	ao = G
	goto M
m:
	l = q
	ap = l0
	goto o
p:
	aq = be
	goto q
r:
	bj = m.G1
	ar = 0
	if base.B2i32(bj == ar)|base.B2i32(v == ar) != 0 {
		goto S
	}
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
V:
	goto s
S:
	m.StepsLeft = b - 1
	Fn2828(m, u, j, l)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		au = 0
		goto d
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto V
t:
	I = 1
	m.StepsLeft = b - 1
	bn = Fn2812(m, t, i, l, I)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == I {
		au = I
		goto d
	}
	J = bn
	goto u
v:
	br = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs != 0 {
		goto W
	}
	as = s
X:
	at = as
	goto w
W:
	as = 0 - s
	goto X
x:
	m.G0 = H + 16
	m.StepsLeft = b
	return K
}
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, J, K, L, N, g, O, P, Q, R, b, j, k, l, S, T int32
	var U, V, W, X, Y, Z, t, n, aa, ab, ac, u, ad, o, d, ae int32
	var af, ag, ah, v, p, w, x, h, e, y, z, ai, aj, ak, A, al int32
	var am, an, q, B, C, D, r, E, F, ao, ap, aq, f, G, H, s int32
	var ar, as, at, au, av, aw, ax, ay, i, az, aA, aB int32
	_ = aa
	I = m.G1
	if I == 2 {
		goto b
	}
	b = l0
	j = l1
	k = l2
	l = l3
c:
	S = m.G1
	T = m.G1
	if T == 2 {
		goto d
	}
	t = 0
e:
	if base.B2i32(S == 0)|base.B2i32(t == 0) != 0 {
		goto f
	}
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
i:
	m.StepsLeft = c
	return
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = O
	j = P
	k = Q
	l = R
	goto c
j:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = n
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = c
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	t = Z
	goto e
f:
	n = 0
	m.StepsLeft = c - 1
	aa = Fn3096(m, b, 153, j, n, n, k, -7)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto j
	}
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < u {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if 0 < d {
		goto m
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+112))
	if H != 0 {
		goto o
	}
	s = G
p:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(s)+27)))
	as = ar | 2
	*(*uint16)(unsafe.Add(a, uint32(s)+27)) = uint16(as)
	goto i
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(ad+u*20-18))) = uint16(l)
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+9)))
	if ag != 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d == 1 {
		goto s
	}
	p = v | 3
	w = 2
	if d == w {
		f = p
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if d != 3 {
		goto t
	}
	D = p
	r = w
u:
	E = int32(1) << (uint(r) % 32)
	F = int32(int64(D) | int64(E))
	ao = *(*int32)(unsafe.Add(a, uint32(x+r<<4)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if ap == 0 {
		f = F
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(int64(E) | int64(aq))
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	goto n
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ah | 1
	goto r
s:
	f = v | 1
	goto a
t:
	h = x + 52
	e = 2
	y = p
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(1) << (uint(e) % 32)
	ai = *(*int32)(unsafe.Add(a, uint32(h-16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	if aj != 0 {
		goto w
	}
x:
	A = int32(2) << (uint(e) % 32)
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+9)))
	if am != 0 {
		goto y
	}
z:
	q = int32(int64(A) | int64(int32(int64(z)|int64(y))))
	B = 2
	C = e + B
	if e-B != d&2147483646-4 {
		h = h + 32
		e = C
		y = q
		goto v
	}
	if d&1 == 0 {
		f = q
		goto a
	}
	D = q
	r = C
	goto u
w:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(int64(ak) | int64(z))
	goto x
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(int64(an) | int64(A))
	goto z
o:
	s = H
	goto p
}
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, i, Y, Z, aa, ab, ac, d, e, z, A int32
	var B, ad, ae, af, ag, ah, ai, aj, n, ak, al, C, j, D, am, E int32
	var F, an, G, ao, ap, H, aq, c, o, k, I, ar, as, at, au, av int32
	var J, K, aw, p, q, ax, L, ay, az, t, f, aA, aB, r, aC, aD int32
	var aE, aF, N, O, u, s, aG, P, aH, aI, Q, v, aJ, aK, R, aL int32
	var S, g, aM, w, x, y, aN, aO, aP, aQ, aR, aS, l, aT, aU, aV int32
	h = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	d = l0
	e = l1
	z = h
	A = h
	B = h
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	n = h
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	c = z
	o = A
	k = B
	I = h
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	p = e
	q = o
k:
	ax = m.G1
	L = 0
	if base.B2i32(ax == L)|base.B2i32(n == L) != 0 {
		goto l
	}
m:
	az = m.G1
	if az == 0 {
		g = q
		goto a
	}
	t = p
	f = q
c:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	r = t
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	u = r
	s = f
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	aI = m.G1
	if aI == 0 {
		g = s
		goto a
	}
	Q = u
	v = s
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	R = v
w:
	aL = m.G1
	if aL != 0 {
		goto x
	}
	S = 1
y:
	g = S
a:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = Y
	e = Z
	z = ac
	A = aa
	B = ab
	goto e
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	m.StepsLeft = b
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = aj
	goto g
h:
	al = m.G0
	C = al - 32
	m.G0 = C
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D == 176 {
		goto A
	}
	E = D
B:
	F = E & 255
	if F != 177 {
		goto C
	}
	G = j
D:
	ao = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	H = ap
E:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	c = C
	o = j
	k = H
	I = base.B2i32(aq&16 == 0)
	goto i
A:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	E = am
	goto B
C:
	if F != 139 {
		H = 1
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+20))
	G = an
	goto D
j:
	if I != 0 {
		t = e
		f = o
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+83)))
	if at != 0 {
		t = e
		f = o
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+20))
	J = *(*int32)(unsafe.Add(a, uint32(av)))
	if J == k {
		goto F
	}
	K = 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aw != 0 {
		g = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	p = c + 16
	q = K
	goto k
F:
	g = 0
	goto a
l:
	m.StepsLeft = b - 1
	Fn2362(m, d, 25296606, p)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		w = p
		x = q
		y = 0
		goto b
	}
	goto m
n:
	if k != 1 {
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		r = base.B2i32(aB&16 == 0)
		goto o
	}
	g = 0
	goto a
p:
	if r != 0 {
		Q = r
		v = f
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aD != 0 {
		R = f
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	u = N
	s = O
	goto q
r:
	m.StepsLeft = b - 1
	Fn2362(m, d, 25296606, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aH = m.G1
	if aH == P {
		w = u
		x = s
		y = P
		goto b
	}
	goto s
u:
	m.StepsLeft = b - 1
	Fn2362(m, d, 25289125, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		w = Q
		x = v
		y = 2
		goto b
	}
	goto v
x:
	S = R
	goto y
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
}
func Fn3346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, aC, j, k int32
	var C, P, n, Q, o, aD, aE, aF, aG, aH, aI, aJ, D, aK, aL, u int32
	var E, aM, F, p, aN, R, v, w, x, aO, S, T, d, c, U, V int32
	var aP, W, q, e, aQ, X, aR, Y, aS, aT, y, aU, Z, aa, aV, ab int32
	var ac, G, aW, l, r, s, t, aX, ad, aY, ae, H, I, J, z, K int32
	var aZ, a0, af, a1, a2, A, L, N, a3, a4, ag, a5, f, a6, a7, a8 int32
	var O, a9, B, ba, ah, ai, bb, aj, ak, bc, al, am, an, ao, ap, aq int32
	var bd, be, bf, bg, bh, bi, h, bj, bk, bl int32
	i = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	j = l0
	k = l1
	C = i
	P = i
	n = i
	Q = i
	o = i
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	D = i
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	u = P
	E = Q
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	v = C
	w = u
	x = E
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	S = v
	T = w
n:
	d = S
	c = T
	U = n
	V = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP == 0 {
		goto p
	}
	q = U
	e = V
q:
	aQ = m.G1
	X = 0
	if e&base.B2i32(aQ == X) == X {
		goto r
	}
	aa = q
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	ac = aa
u:
	G = ac
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	l = d
	r = c
	s = G
	t = e
a:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	ae = r
y:
	H = l
	I = ae
	J = s
	z = x
	K = t
c:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	A = H
	L = I
	N = J
A:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(D == 1) != 0 {
		goto B
	}
	f = A
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	ah = f
E:
	ai = ah
F:
	bb = m.G1
	if bb != 0 {
		goto G
	}
	aj = 2
H:
	ak = aj
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = aw
	k = aC
	C = ay
	P = ax
	n = az
	Q = aA
	o = aB
	goto f
d:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aq
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ap
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = aJ
	goto h
i:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	u = aL & 1
	E = 0
	goto j
k:
	if u != 0 {
		H = C
		I = u
		J = n
		z = E
		K = o
		goto c
	}
	F = 0
	p = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aN = base.B2i32(p == F)
	if p == F {
		H = p
		I = aN
		J = n
		z = F
		K = o
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	v = p
	w = base.B2i32(R <= 0)
	x = R
	goto l
m:
	if w != 0 {
		l = v
		r = w
		s = n
		t = o
		goto a
	}
	S = v + 8
	T = x
	goto n
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	q = W
	e = base.B2i32(W == 0)
	goto q
r:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)|base.B2i32(D == Y) != 0 {
		goto K
	}
	y = q
L:
	aU = m.G1
	if aU == 0 {
		goto M
	}
	aa = y
	goto s
K:
	m.StepsLeft = b - 1
	aS = Fn2517(m, j, q)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		al = d
		am = c
		an = q
		ao = x
		ap = e
		aq = 0
		goto d
	}
	y = aS
	goto L
M:
	if y != 0 {
		l = d
		r = c
		s = y
		t = e
		goto a
	}
	Z = base.B2i32(1 < c)
	if 1 < c {
		G = Z
		goto v
	}
	l = d
	r = c
	s = Z
	t = e
	goto a
t:
	ab = base.B2i32(c < 2)
	if c < 2 {
		l = d
		r = c
		s = ab
		t = e
		goto a
	}
	ac = ab
	goto u
w:
	d = d + 16
	c = c - 1
	U = G
	V = e
	goto o
x:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(j)+20)))
	aY = base.B2i32(ad == 0)
	if ad == 0 {
		ai = l
		goto F
	}
	ae = aY
	goto y
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+80)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = af
	L = a2
	N = a1
	goto A
B:
	m.StepsLeft = b - 1
	a4 = Fn2593(m, A, L, z, N, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a5 = m.G1
	if a5 == ag {
		al = A
		am = L
		an = N
		ao = z
		ap = K
		aq = ag
		goto d
	}
	f = a4
	goto C
D:
	if f == 0 {
		B = f
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a7 != 0 {
		B = f
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if a8&40 == 0 {
		B = f
		goto b
	}
	O = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	if a9&O == 0 {
		ak = O
		goto I
	}
	B = O
b:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(ba)
	ah = B
	goto E
G:
	aj = ai
	goto H
J:
	m.StepsLeft = b
	return ak
}
func Fn3377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, U, V, W, X, Y, i, Z, aa, ab, ac, ad, c, d, v, w int32
	var x, ae, af, ag, ah, ai, aj, ak, q, al, am, y, z, an, A, e int32
	var j, o, ao, ap, aq, ar, as, at, B, au, av, C, aw, k, ax, l int32
	var ay, az, f, D, E, p, r, aA, F, G, H, s, I, J, aB, aC int32
	var aD, K, t, L, u, aE, N, aF, aG, O, g, aH, P, Q, R, S int32
	var T, aI, aJ, aK, aL, aM, aN, n, aO, aP, aQ int32
	h = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	c = l0
	d = l1
	v = h
	w = h
	x = h
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	q = h
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	A = h
	e = v
	j = w
	o = x
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
k:
	at = m.G1
	B = 0
	if base.B2i32(at == B)|base.B2i32(q == B) != 0 {
		goto l
	}
	C = c
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	k = C
b:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	t = d
	L = e
	u = o
p:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	aG = m.G1
	if aG != 0 {
		goto s
	}
	O = 2
t:
	g = O
a:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = Z
	d = aa
	v = ab
	w = ad
	x = ac
	goto e
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = T
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	m.StepsLeft = b
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = ak
	goto g
h:
	am = m.G0
	y = am - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = z
	e = an
	j = y
	o = z & 1
	goto i
j:
	if o == 0 {
		goto v
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 <= ar {
		k = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	goto k
v:
	if A&2 == 0 {
		k = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+20)))
	if aq&64 == 0 {
		k = c
		goto b
	}
	goto w
l:
	m.StepsLeft = b - 1
	au = Fn2517(m, c, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		P = c
		Q = d
		R = e
		S = o
		T = 0
		goto c
	}
	C = au
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1
	g = 1
	goto a
o:
	l = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay != 168 {
		g = l
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = e
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < E {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != 0 {
		f = G
		goto x
	}
	g = l
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H < 0 {
		g = l
		goto a
	}
	s = p - 48
	I = r + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I - 1
	if J <= 0 {
		g = l
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if H != aB {
		s = s - 48
		I = J
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aD != 0 {
		goto C
	}
	K = 25262392
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	t = aC
	L = f
	u = l
	goto p
y:
	p = D + 24
	r = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if az == aA {
		goto A
	}
	F = r + 1
	if E != F {
		p = p + 48
		r = F
		goto E
	}
	goto z
C:
	K = 25179342
	goto D
q:
	m.StepsLeft = b - 1
	Fn2362(m, t, 25183913, j)
	a = m.M
	b = m.StepsLeft
	N = 1
	aF = m.G1
	if aF == N {
		P = k
		Q = t
		R = L
		S = u
		T = N
		goto c
	}
	goto r
s:
	O = u
	goto t
u:
	m.G0 = j + 16
	m.StepsLeft = b
	return g
}
func Fn3468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, i, Y, Z, aa, ab, ac, f, c, C, D int32
	var j, ad, ae, af, ag, ah, ai, aj, k, ak, E, al, z, d, am, F int32
	var an, ao, g, G, ap, aq, ar, H, as, at, o, au, I, l, p, av int32
	var aw, J, ax, K, L, q, ay, N, az, A, e, aA, r, aB, B, aC int32
	var aD, aE, s, aF, O, t, u, aG, aH, aI, P, Q, aJ, aK, aL, aM int32
	var R, S, aN, v, w, x, y, aO, aP, aQ, aR, aS, aT, n, aU, aV int32
	var aW int32
	var aX int64
	h = 0
	T = m.G1
	if T == 2 {
		goto f
	}
	f = l0
	c = l1
	C = h
	D = h
	j = h
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	k = h
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	z = C
	d = D
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	g = z
	G = h
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
o:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(k == H) != 0 {
		goto p
	}
	o = j
q:
	au = m.G1
	if o != 0 {
		goto r
	}
	I = 1
s:
	if I == 0 {
		L = g
		q = o
		goto t
	}
	l = g
	p = o
b:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	K = p
v:
	L = l
	q = K
t:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	A = L
	e = d
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	B = A
z:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	s = e
B:
	aF = m.G1
	if s != 0 {
		goto C
	}
	O = 1
D:
	if O == 0 {
		Q = s
		goto E
	}
	t = B
	u = s
c:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	P = u
G:
	Q = P
E:
	aJ = m.G1
	if base.B2i32(aJ == 0)&base.B2i32(Q == q) != 0 {
		goto d
	}
e:
	aK = m.G1
	if aK == 0 {
		goto H
	}
d:
	aM = m.G1
	if aM == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = Y
	c = ac
	C = Z
	D = aa
	j = ab
	goto g
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = y
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = b
	return
h:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	z = base.B2i32(al == 177)
	d = E
	goto k
l:
	if z != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if an == 177 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	g = F
	G = base.B2i32(ao&2 == 0)
	goto m
n:
	if G == 0 {
		goto K
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if aq&2 != 0 {
		l = g
		p = j
		goto b
	}
	goto o
K:
	l = d
	p = j
	goto b
p:
	m.StepsLeft = b - 1
	as = Fn2565(m, f, d)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		v = g
		w = d
		x = j
		y = 0
		goto a
	}
	o = as
	goto q
r:
	I = au
	goto s
u:
	m.StepsLeft = b - 1
	aw = Fn2565(m, f, l)
	a = m.M
	b = m.StepsLeft
	J = 1
	ax = m.G1
	if ax == J {
		v = l
		w = d
		x = p
		y = J
		goto a
	}
	K = aw
	goto v
w:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	A = base.B2i32(az&2 == 0)
	e = N
	goto x
y:
	if A == 0 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto M
	}
N:
	B = r
	goto z
L:
	t = e
	u = e
	goto c
M:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if aB&2 != 0 {
		t = r
		u = e
		goto c
	}
	goto N
A:
	m.StepsLeft = b - 1
	aD = Fn2565(m, f, e)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		v = B
		w = e
		x = q
		y = 2
		goto a
	}
	s = aD
	goto B
C:
	O = aF
	goto D
F:
	m.StepsLeft = b - 1
	aH = Fn2565(m, f, t)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		v = t
		w = u
		x = q
		y = 3
		goto a
	}
	P = aH
	goto G
H:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL ^ 1024
	goto d
I:
	aX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = base.I64_rotl(aX, int64(32))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 55 <= uint32(R) {
		goto O
	}
P:
	goto J
O:
	S = 55
	aN = R - S ^ 2 + S
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aN)
	goto P
}
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, R, S, T, U, V, n, W, X, Y, d, A, o, Z, aa, ab int32
	var ac, ad, ae, af, k, ag, f, p, B, C, D, g, ah, ai, E, i int32
	var aj, ak, al, am, h, F, an, l, c, G, ao, ap, j, H, aq, ar int32
	var as, I, at, au, av, aw, J, K, ax, q, ay, az, r, aA, aB, s int32
	var aC, aD, aE, aF, L, N, aG, O, aH, t, u, aI, aJ, aK, aL, aM int32
	var aN, v, aO, aP, aQ int32
	var w, aR, aS, e, P, x, aT, Q int64
	var y float64
	_ = am
	z = 0
	w = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	d = l0
	A = l1
	o = l2
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	k = z
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	l = A
	c = o
	G = z
	Q = w
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	j = l
	H = G
l:
	aq = m.G1
	if aq|H == 0 {
		goto m
	}
n:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(k == I) != 0 {
		goto o
	}
c:
	au = m.G1
	if au == 0 {
		goto p
	}
	q = j
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
s:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	s = q
u:
	aC = m.G1
	aD = m.G1
	if aD != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 18
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	L = base.B2i32(aF&1 == 0)
w:
	if L != 0 {
		goto x
	}
	N = 1
y:
	if N != 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = W
	A = X
	o = Y
	goto f
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = u
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	m.StepsLeft = b
	return
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	k = af
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	B = 0
	C = base.B2i32(p&36 == B)
	if C == B {
		goto B
	}
	D = 0
	g = base.B2i32(p&8 == D)
	if g == D {
		goto C
	}
	if p&18 == 0 {
		h = g
		e = w
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah == 0 {
		h = g
		e = w
		goto a
	}
	ai = m.G0
	E = 16
	i = ai - E
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = b - 1
	am = Fn2511(m, aj, i+8, ak, al)
	a = m.M
	b = m.StepsLeft
	aS = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + E
	h = g
	e = aS
a:
	P = 0
	if P < e {
		goto D
	}
	x = P
E:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aT = int64(*(*int32)(unsafe.Add(a, uint32(an)+128)))
	l = base.B2i32(uint64(aT) < uint64(x))
	c = F
	G = h
	Q = x
	goto j
B:
	aR = *(*int64)(unsafe.Add(a, uint32(f)))
	h = C
	e = aR
	goto a
C:
	y = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(y, float64(-9.223372036854775e+18)) != 0 {
		goto F
	}
	if base.F64_gt(y, float64(9.223372036854775e+18)) != 0 {
		goto G
	}
	h = g
	e = base.I64_trunc_sat_f64_s(y)
	goto a
F:
	h = g
	e = int64(-9223372036854775807 - 1)
	goto a
G:
	h = g
	e = 9223372036854775807
	goto a
D:
	x = e
	goto E
k:
	if l != 0 {
		q = l
		goto q
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	j = base.I32_wrap_i64(Q)
	H = ap & 144
	goto l
m:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ar == 0 {
		goto c
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2435(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		t = j
		u = 0
		goto b
	}
	goto c
p:
	av = 1040
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(av)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	J = 0
	if J < j {
		goto H
	}
	K = J
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ax)
	m.StepsLeft = b
	return
H:
	K = j
	goto I
r:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 18
	goto s
t:
	r = 1
	m.StepsLeft = b - 1
	aA = Fn2366(m, c, 25253090, -1, r, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == r {
		t = q
		u = r
		goto b
	}
	s = aA
	goto u
v:
	L = s
	goto w
x:
	N = aC
	goto y
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
d:
	goto A
J:
	O = 1
	m.StepsLeft = b - 1
	Fn2451(m, d, 25253090, -1, O, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == O {
		t = s
		u = 2
		goto b
	}
	goto d
	goto d
}
func Fn3677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, k, l int32
	var h, r, B, C, s, ac, ad, ae, af, ag, ah, ai, n, aj, ak, D int32
	var j, o, al, E, am, an, b, ao, p, ap, aq, e, ar, as, F, G int32
	var f, q, at, H, au, av, I, t, aw, J, K, ax, L, ay, az, aA int32
	var N, O, aB, u, v, w, x, y, z, aC, aD, aE, aF, aG, aH, g int32
	var aI, aJ, aK int32
	var aL, P, A int64
	i = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	k = l0
	l = l1
	h = l2
	r = i
	B = i
	C = i
	s = i
	P = 0
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	n = i
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	j = B
	o = C
	A = P
g:
	al = m.G1
	E = 0
	if base.B2i32(al == E)|base.B2i32(n == E) != 0 {
		goto h
	}
	b = r
i:
	ao = m.G1
	if ao != 0 {
		goto j
	}
	p = base.B2i32(b == 0)
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	f = j
	q = o
m:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	L = h
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(n == 2) != 0 {
		goto r
	}
s:
	aA = m.G1
	if aA != 0 {
		goto t
	}
	N = 0
u:
	O = N
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 36
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int64)(unsafe.Add(a, uint32(d)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = V
	l = ab
	h = W
	r = X
	B = Y
	C = Z
	s = aa
	P = aL
	goto c
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = z
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = A
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 36
	m.StepsLeft = c
	return 0
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	n = ai
	goto e
f:
	ak = *(*int32)(unsafe.Add(a, _consts[38]))
	D = ak*52 + 68
	j = D
	o = 0
	A = base.I64_extend_i32_u(D)
	goto g
h:
	m.StepsLeft = c - 1
	am = Fn2302(m, A)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		u = h
		v = r
		w = j
		x = o
		y = s
		z = 0
		goto a
	}
	b = am
	goto i
j:
	p = s
	goto k
l:
	if p != 0 {
		O = o
		goto v
	}
	if j != 0 {
		goto x
	}
y:
	aq = *(*int32)(unsafe.Add(a, _consts[38]))
	if aq != 0 {
		goto z
	}
	e = 28492848
A:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if ar == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	G = base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + l + 32
	f = e
	q = G
	goto m
x:
	base.MemoryFill(m, b, int32(0), j)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 10
	e = b + 68
	goto A
B:
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(as)
	F = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	goto C
n:
	m.StepsLeft = c - 1
	Fn3678(m, b)
	a = m.M
	c = m.StepsLeft
	H = 1
	au = m.G1
	if au == H {
		u = h
		v = b
		w = f
		x = q
		y = p
		z = H
		goto a
	}
	goto o
p:
	if h != 0 {
		goto D
	}
	J = h
	K = b + 40
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	ax = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax != 0 {
		goto F
	}
	L = J
	goto q
D:
	I = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t + I
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw - t
	J = t
	K = f + 16
	goto E
F:
	m.StepsLeft = c
	return b
r:
	m.StepsLeft = c - 1
	Fn3679(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		u = L
		v = b
		w = f
		x = q
		y = p
		z = 2
		goto a
	}
	goto s
t:
	N = q
	goto u
w:
	m.StepsLeft = c
	return O
}
func Fn3686(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, H, I, l, J, K, L, c, u, v, N, O, P int32
	var Q, R, S, T, g, U, V, W, n, e, X, Y, d, Z, aa, ab int32
	var ac, ad, ae, w, af, ag, x, ah, ai, f, h, aj, y, ak, al, o int32
	var am, an, ao, ap, i, aq, ar, j, as, at, z, au, p, av, aw, ax int32
	var ay, az, A, B, C, aA, aB, q, aC, aD, aE, D, aF, r, s, aG int32
	var aH, aI, aJ, aK, aL, t, aM, aN, aO int32
	_, _, _, _, _, _ = ab, ad, af, an, aw, ay
	k = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	c = l0
	u = k
	v = k
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	g = k
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	n = u
	e = v
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	f = c
	h = n
k:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(g == y) != 0 {
		goto l
	}
	o = h
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	i = o
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	j = i
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	p = j
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	B = p
u:
	C = B
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	q = C
x:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
a:
	aE = m.G1
	if aE == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = J
	u = L
	v = K
	goto e
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = s
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	m.StepsLeft = b
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	g = T
	goto g
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	n = base.B2i32(W == 0)
	e = V
	goto i
j:
	if n == 0 {
		goto B
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(d) < uint32(Z) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(aa) <= uint32(d) {
		goto c
	}
	ab = 28492936
	ac = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	ad = 28492572
	ae = *(*int32)(unsafe.Add(a, _consts[42]))
	w = 1
	*(*int32)(unsafe.Add(a, _consts[42])) = ae - w
	af = 28492940
	ag = *(*int32)(unsafe.Add(a, _consts[43]))
	x = ag + w
	*(*int32)(unsafe.Add(a, _consts[43])) = x
	ah = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[45])) = base.B2i32(x < ah)
	goto a
B:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = c
	goto a
c:
	ai = *(*int32)(unsafe.Add(a, _consts[32]))
	f = d
	h = ai
	goto k
l:
	m.StepsLeft = b - 1
	ak = m.T0[h].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		r = h
		s = 0
		goto b
	}
	o = ak
	goto m
n:
	an = 28492576
	ao = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = ao - o
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	i = base.B2i32(ap == 0)
	goto o
p:
	if i != 0 {
		C = i
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	j = ar
	goto q
r:
	m.StepsLeft = b - 1
	at = m.T0[j].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	au = m.G1
	if au == z {
		r = j
		s = z
		goto b
	}
	p = at
	goto s
t:
	aw = 28492568
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = ax - p
	ay = 28492604
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	A = az - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = A
	B = A
	goto u
w:
	aB = *(*int32)(unsafe.Add(a, _consts[35]))
	q = aB
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = q
		s = 2
		goto b
	}
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aF - 1
	goto A
}
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, P, Q, R, S, e, T, U, V, W, X, v, f, w, D int32
	var x, Y, Z, aa, ab, ac, ad, ae, n, af, o, E, ag, y, c, d int32
	var ah, F, ai, aj, p, ak, al, i, q, am, an, ao, r, ap, z, aq int32
	var ar, G, g, as, at, H, au, av, s, aw, ax, ay, j, az, aA, k int32
	var aB, aC, aD, aE, aF, A, B, C, aG, aH, aI, aJ, aK, aL, h, aM int32
	var aN, aO int32
	var I, aP, aQ, J, K, aR, aS, l, t, L, N int64
	u = 0
	I = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	v = l0
	f = l1
	w = l2
	D = u
	J = I
	K = I
	x = u
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	n = u
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	y = v
	c = w
	d = D
	l = J
	t = K
j:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(n == F) != 0 {
		goto k
	}
	p = y
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	i = p
	q = x
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	r = i
p:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	G = r
r:
	g = G
b:
	as = m.G1
	if as == 0 {
		goto s
	}
t:
	H = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = m.G1
	if au == 0 {
		goto v
	}
	s = H
w:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	j = s
y:
	az = m.G1
	if az == 0 {
		goto z
	}
A:
	k = j
a:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 36
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	W = *(*int32)(unsafe.Add(a, uint32(e)+32))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = T
	f = X
	w = U
	D = V
	J = aP
	K = aQ
	x = W
	goto f
c:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = B
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 36
	m.StepsLeft = b
	return 0
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	E = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	aR = *(*int64)(unsafe.Add(a, uint32(f)+40))
	aS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	y = E
	c = ag
	d = o
	l = aS
	t = aR
	goto j
k:
	m.StepsLeft = b - 1
	ai = Fn3733(m, d, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		A = y
		B = x
		C = 0
		goto c
	}
	p = ai
	goto l
m:
	if p != 0 {
		k = p
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = 0
	q = al
	goto n
o:
	if q != 0 {
		g = i
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an == 0 {
		goto C
	}
	if L <= l {
		g = i
		goto b
	}
D:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = ao
	goto p
C:
	if L < l {
		goto D
	}
	g = i
	goto b
q:
	z = 1
	m.StepsLeft = b - 1
	aq = m.T0[r].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, c, z, l)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == z {
		A = r
		B = q
		C = z
		goto c
	}
	G = aq
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 0 {
		k = g
		goto a
	}
	if g != 0 {
		k = g
		goto a
	}
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = av
	goto w
x:
	m.StepsLeft = b - 1
	ax = m.T0[s].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, c, 0, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		A = s
		B = q
		C = 2
		goto c
	}
	j = ax
	goto y
z:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA == 0 {
		k = j
		goto a
	}
	if j == 0 {
		H = j
		goto u
	}
	goto A
B:
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC == 0 {
		goto E
	}
	if t <= N {
		goto d
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
d:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aD | base.B2i32(aF != 0) | 78
	m.StepsLeft = b
	return k
E:
	if t < N {
		goto F
	}
	goto d
	goto d
}
func Fn3841(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Q, R, S, T, U, f, V, W, X, Y, d, t, A, B, Z int32
	var aa, ab, ac, ad, ae, af, g, ag, C, D, u, e, ah, E, ai, aj int32
	var c, ak, F, al, G, am, an, H, v, I, J, j, w, ao, K, ap int32
	var aq, ar, L, k, l, as, at, n, au, av, aw, x, ax, ay, az, aA int32
	var aB, N, O, P, aC, aD, y, aE, aF, z, aG, o, p, q, r, aH int32
	var aI, aJ, aK, aL, aM, h, aN, aO, aP int32
	var aQ, s int64
	_, _ = ay, aA
	i = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	d = l0
	s = l1
	t = i
	A = i
	B = i
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	g = i
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	u = A
	e = B
i:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(g == E) != 0 {
		goto j
	}
	c = u
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	j = d
	w = t
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	k = j
	l = w
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	n = l
s:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	x = n
u:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	O = x
w:
	P = O
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	y = P
z:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	z = k
b:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 24
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+4))
	d = V
	s = aQ
	t = W
	A = X
	B = Y
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = r
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 24
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = af
	goto g
h:
	C = m.G0
	D = C - 16
	m.G0 = D
	u = C
	e = D
	goto i
j:
	m.StepsLeft = b - 1
	ai = Fn3837(m, d, s)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		o = d
		p = t
		q = u
		r = 0
		goto a
	}
	c = ai
	goto k
l:
	if c == 0 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F <= 3 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	H = am<<8 | an
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	v = H
F:
	if v < 4 {
		goto c
	}
	if F < v {
		goto c
	}
	z = c
	goto b
D:
	z = 0
	goto b
E:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = al
	goto F
c:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 267
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = I
	w = J
	goto m
n:
	m.StepsLeft = b - 1
	Fn3765(m, j, 25373002, e)
	a = m.M
	b = m.StepsLeft
	K = 1
	ap = m.G1
	if ap == K {
		o = j
		p = w
		q = c
		r = K
		goto a
	}
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, _consts[31]))
	L = 0
	k = L
	l = base.B2i32(ar == L)
	goto q
r:
	if l != 0 {
		P = l
		goto x
	}
	at = *(*int32)(unsafe.Add(a, _consts[32]))
	n = at
	goto s
t:
	m.StepsLeft = b - 1
	av = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		o = k
		p = n
		q = c
		r = 2
		goto a
	}
	x = av
	goto u
v:
	ay = 28492568
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = az - x
	aA = 28492604
	aB = *(*int32)(unsafe.Add(a, _consts[34]))
	N = aB - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = N
	O = N
	goto w
y:
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	y = aD
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		o = k
		p = y
		q = c
		r = 3
		goto a
	}
	goto B
C:
	m.G0 = e + 16
	m.StepsLeft = b
	return z
}
func Fn3977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, aZ, a0, D, c int32
	var e, E, r, Z, aa, a1, a2, a3, a4, a5, a6, a7, F, a8, ab, a9 int32
	var ac, d, G, H, h, ba, s, bb, ad, bc, I, ae, bd, be, bf, t int32
	var i, bg, af, J, bh, bi, bj, bk, bl, u, bm, bn, bo, K, ag, ah int32
	var bp, bq, br, bs, bt, bu, bv, L, bw, bx, k, v, by, ai, bz, aj int32
	var bA, bB, N, bC, ak, al, bD, bE, am, bF, an, ao, bG, ap, aq, bH int32
	var bI, bJ, bK, bL, bM, w, bN, bO, bP, ar, bQ, l, bR, as, bS, at int32
	var O, bT, x, bU, bV, bW, bX, bY, n, bZ, b0, b1, b2, y, au, av int32
	var aw, b3, b4, b5, b6, b7, b8, b9, P, ca, ax, cb, z, A, o, cc int32
	var ay, cd, az, ce, cf, Q, cg, aA, R, ch, S, ci, cj, ck, aB, cl int32
	var aC, T, cm, aD, aE, aF, cn, co, cp, cq, cr, cs, p, ct, cu, cv int32
	var aG, aH, cw, B, cx, C, cy, U, cz, cA, cB, aI, cC, aJ, j, cD int32
	var aK, aL, aM, cE, cF, cG, cH, cI, cJ, g, cK, cL, cM int32
	var cN, aN, V, cO, W, cP, X, Y, aO int64
	q = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	D = l0
	c = l1
	e = l2
	E = l3
	r = l4
	Z = q
	aa = q
	aN = 0
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	F = q
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	d = D
	G = Z
	H = q
	h = aa
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	I = G
	ae = H
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	t = E
	i = h
	V = aN
r:
	bg = m.G1
	af = 0
	if base.B2i32(bg == af)|base.B2i32(F == af) != 0 {
		goto s
	}
	l = I
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	at = t
v:
	O = at
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(F == 1) != 0 {
		goto x
	}
	B = O
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
A:
	U = i
b:
	cz = m.G1
	if cz == 0 {
		goto B
	}
C:
	aI = U
D:
	cC = m.G1
	if cC != 0 {
		goto E
	}
	aJ = 0
F:
	j = aJ
a:
	cD = m.G1
	if cD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cN = *(*int64)(unsafe.Add(a, uint32(f)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = aU
	c = a0
	e = aV
	E = aW
	r = aX
	Z = aY
	aa = aZ
	aN = cN
	goto j
c:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aM
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = V
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 36
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	F = a7
	goto l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	d = a9
	G = base.B2i32(c < ac)
	H = ab
	h = 5386
	goto n
o:
	if G != 0 {
		j = h
		goto a
	}
	if e <= 0 {
		j = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s != 0 {
		goto H
	}
	ad = s
I:
	*(*int32)(unsafe.Add(a, uint32(H)+92)) = 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = ad
	ae = base.B2i32(c < bc)
	goto p
H:
	bb = base.B2i32(e != s)
	if e != s {
		j = h
		goto a
	}
	ad = bb
	goto I
q:
	if ae != 0 {
		U = h
		goto b
	}
	if E == 0 {
		aI = h
		goto D
	}
	be = base.I32_div_u_s(int32(33554432), e)
	if !(uint32(be) <= uint32(c)) {
		bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
		t = bf
		i = 7
		V = base.I64_extend_i32_u(c<<2 + 4)
		goto r
	}
	m.StepsLeft = b
	return 4874
s:
	J = 0
	bh = m.G1
	if bh == 2 {
		goto J
	}
	K = t
	W = V
	ag = J
	ah = J
K:
	bp = m.G1
	if bp == 2 {
		goto L
	}
	L = J
M:
	bw = m.G1
	if bw == 0 {
		goto N
	}
	k = ag
	v = ah
O:
	by = m.G1
	if k != 0 {
		goto P
	}
	ai = 1
Q:
	if ai != 0 {
		goto R
	}
	al = k
S:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(L == 1) != 0 {
		goto T
	}
	an = v
U:
	ao = an
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		aK = t
		aL = I
		aM = 0
		goto c
	}
	l = ar
	goto t
J:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cO = *(*int64)(unsafe.Add(a, uint32(u)+4))
	K = bm
	W = cO
	ag = bn
	ah = bo
	goto K
e:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aq
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	ar = 0
	goto d
L:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	L = bv
	goto M
N:
	bx = *(*int32)(unsafe.Add(a, _consts[47]))
	k = bx
	v = 0
	goto O
P:
	ai = by
	goto Q
R:
	bz = m.G1
	aj = 0
	if base.B2i32(bz == aj)|base.B2i32(L == aj) != 0 {
		goto X
	}
	N = k
Y:
	bC = m.G1
	if N != 0 {
		goto Z
	}
	ak = 1
aa:
	if ak == 0 {
		ao = v
		goto V
	}
	al = N
	goto S
X:
	m.StepsLeft = b - 1
	bA = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ap = k
		aq = 0
		goto e
	}
	N = bA
	goto Y
Z:
	ak = bC
	goto aa
T:
	m.StepsLeft = b - 1
	bE = Fn2305(m, K, W)
	a = m.M
	b = m.StepsLeft
	am = 1
	bF = m.G1
	if bF == am {
		ap = al
		aq = am
		goto e
	}
	an = bE
	goto U
W:
	ar = ao
	goto d
u:
	if l == 0 {
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bS = base.B2i32(c < as)
	if c < as {
		U = i
		goto b
	}
	at = bS
	goto v
x:
	x = 0
	bU = m.G1
	if bU == 2 {
		goto ab
	}
	y = e
	au = x
	av = x
	aw = x
	X = 0
ac:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	P = x
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	z = au
	A = av
	o = aw
ag:
	cc = m.G1
	if A != 0 {
		goto ah
	}
	ay = 1
ai:
	if ay != 0 {
		goto aj
	}
	R = z
ak:
	ch = m.G1
	if ch != 0 {
		goto al
	}
	S = base.B2i32(y <= 0)
am:
	ci = m.G1
	if ci == 0 {
		goto an
	}
	Y = X
ao:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto ap
	}
	aC = o
aq:
	T = aC
f:
	cm = m.G1
	if cm == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = 1
	cw = m.G1
	if cw == aH {
		aK = O
		aL = l
		aM = aH
		goto c
	}
	B = aG
	goto y
ab:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cP = *(*int64)(unsafe.Add(a, uint32(n)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = bZ
	au = b2
	av = b0
	aw = b1
	X = cP
	goto ac
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aF
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aO
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	aG = 0
	goto g
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	P = b9
	goto ae
af:
	ax = 0
	cb = *(*int32)(unsafe.Add(a, _consts[47]))
	z = ax
	A = cb
	o = ax
	goto ag
ah:
	ay = cc
	goto ai
aj:
	cd = m.G1
	az = 0
	if base.B2i32(cd == az)|base.B2i32(P == az) != 0 {
		goto as
	}
	Q = z
at:
	cg = m.G1
	if cg != 0 {
		goto au
	}
	aA = base.B2i32(Q != 0)
av:
	R = aA
	goto ak
as:
	m.StepsLeft = b - 1
	ce = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aD = z
		aE = A
		aO = X
		aF = 0
		goto h
	}
	Q = ce
	goto at
au:
	aA = Q
	goto av
al:
	S = A
	goto am
an:
	if S != 0 {
		T = o
		goto f
	}
	if R != 0 {
		T = o
		goto f
	}
	Y = base.I64_extend_i32_u(y)
	goto ao
ap:
	m.StepsLeft = b - 1
	ck = Fn2302(m, Y)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cl = m.G1
	if cl == aB {
		aD = R
		aE = S
		aO = Y
		aF = aB
		goto h
	}
	aC = ck
	goto aq
ar:
	aG = T
	goto g
z:
	if B == 0 {
		j = i
		goto a
	}
	if e != 0 {
		goto aw
	}
ax:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + 1
	*(*int32)(unsafe.Add(a, uint32(C<<2+l))) = B
	cy = base.B2i32(C < c)
	if C < c {
		O = cy
		goto w
	}
	goto A
aw:
	base.MemoryFill(m, B, int32(0), e)
	goto ax
B:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	goto C
E:
	aJ = aI
	goto F
G:
	m.StepsLeft = b
	return j
}
func Fn4028(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, am int32
	var h, i, o, C, D, p, E, q, r, an, ao, ap, aq, ar, as, at int32
	var s, au, av, F, aw, e, j, t, ax, G, ay, az, c, aA, u, aB int32
	var H, v, w, I, x, J, k, aC, K, y, aD, aE, L, l, n, aF int32
	var z, A, aG, N, aH, B, aI, O, aJ, P, aK, Q, R, S, T, U int32
	var V, W, X, Y, aL, aM, aN, aO, aP, aQ, f, aR, aS, aT int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	h = l0
	i = l1
	o = g
	C = g
	D = g
	p = g
	E = g
	q = g
	r = g
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	s = g
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	e = C
	j = D
	t = E
i:
	ax = m.G1
	G = 0
	if base.B2i32(ax == G)|base.B2i32(s == G) != 0 {
		goto j
	}
	c = o
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	u = i
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	H = j
	v = q
	w = r
o:
	I = u
	x = H
	J = p
	k = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = m.G1
	if aC == 0 {
		goto q
	}
	l = I
	n = J
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	A = n
t:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	B = A
a:
	aI = m.G1
	if aI == 0 {
		goto w
	}
b:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = *(*int32)(unsafe.Add(a, uint32(d)+32))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = ae
	i = am
	o = af
	C = ag
	D = ah
	p = ai
	E = aj
	q = ak
	r = al
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Y
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 36
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	s = at
	goto g
h:
	av = m.G0
	F = av - 16
	m.G0 = F
	aw = *(*int32)(unsafe.Add(a, _consts[48]))
	e = F
	j = aw
	t = 0
	goto i
j:
	m.StepsLeft = b - 1
	ay = Fn4026(m, j, h)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		R = i
		S = o
		T = j
		U = p
		V = t
		W = q
		X = r
		Y = 0
		goto c
	}
	c = ay
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	u = base.B2i32(h <= 0)
	goto m
n:
	if u != 0 {
		goto b
	}
	H = h
	v = c + 12
	w = c + 20
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K + 4
	y = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aD&32 != 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	L = aE
z:
	*(*int32)(unsafe.Add(a, uint32(L+k))) = y
	l = y
	n = base.B2i32(y == 0)
	goto r
y:
	L = v
	goto z
s:
	if n != 0 {
		B = n
		goto a
	}
	z = l & 3
	if z != 0 {
		B = z
		goto a
	}
	A = z
	goto t
u:
	m.StepsLeft = b - 1
	Fn5669(m, c, l)
	a = m.M
	b = m.StepsLeft
	N = 1
	aH = m.G1
	if aH == N {
		R = l
		S = c
		T = x
		U = A
		V = k
		W = v
		X = w
		Y = N
		goto c
	}
	goto v
w:
	O = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = x - 1
	if P != 0 {
		I = aJ
		x = P
		J = B
		k = k + 4
		goto p
	}
	goto b
x:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&8192 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
B:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q&-4161537 | h<<15
	goto B
}
func Fn4096(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, H, I, J, K, L, t, N, O, b, u, P, Q, R, S, T int32
	var U, V, g, W, e, X, Y, h, i, v, w, Z, x, aa, ab, ac int32
	var y, d, ad, j, ae, z, af, ag, k, A, f, B, ah, p, C, ai int32
	var aj, D, ak, al, q, l, am, E, an, F, ao, ap, n, aq, ar, as int32
	var r, s, at, au, av, aw, ax, ay, G, az, aA, aB int32
	o = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	b = l0
	u = o
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	g = o
h:
	W = m.G1
	if W != 0 {
		goto i
	}
	e = base.B2i32(b == 0)
j:
	X = m.G1
	Y = m.G1
	if Y != 0 {
		goto k
	}
	if e != 0 {
		n = e
		goto a
	}
	if b&3 != 0 {
		n = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&2048 != 0 {
		n = h
		goto a
	}
	i = h
	v = base.B2i32(h&16415 != 16389)
l:
	if v != 0 {
		goto m
	}
	w = 1
n:
	if w != 0 {
		goto o
	}
	d = i
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	l = d
r:
	am = m.G1
	if l != 0 {
		goto s
	}
	E = 1
t:
	if E != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	n = l
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	as = m.G1
	if as == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = N
	u = O
	goto f
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	m.StepsLeft = c
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto h
i:
	e = u
	goto j
k:
	i = e
	v = o
	goto l
m:
	w = X
	goto n
o:
	Z = m.G1
	x = 0
	if base.B2i32(Z == x)|base.B2i32(g == x) != 0 {
		goto A
	}
B:
	ab = m.G1
	if ab != 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ac
D:
	d = y
	goto p
A:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		r = i
		s = 0
		goto b
	}
	goto B
C:
	y = i
	goto D
q:
	if d&4096 != 0 {
		goto E
	}
	if d&8192 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	f = d
G:
	if f&8192 != 0 {
		goto H
	}
	if f&16777216 != 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = al
d:
	l = base.B2i32(q < 33)
	goto r
E:
	j = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if j == 0 {
		k = d
		goto c
	}
	if j&3 != 0 {
		k = d
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ae&8 != 0 {
		k = d
		goto c
	}
	z = j + 16
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ag
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = k&-4173825 | 8192
	m.StepsLeft = c
	return b
F:
	A = d & -4165633
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	f = A
	goto G
H:
	if f&31 == 26 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = ah
K:
	C = 66584576
	if p&C != C {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+16))))
	D = aj - 12
M:
	q = int32(uint32(D) >> 2)
	goto d
J:
	if f&131072 != 0 {
		goto N
	}
	B = 1610612736
O:
	p = B
	goto K
N:
	B = 1879048193
	goto O
L:
	D = int32(uint32(p)>>17) & 508
	goto M
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = ak
	goto d
s:
	E = am
	goto t
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(g == 1) != 0 {
		goto P
	}
Q:
	goto v
P:
	m.StepsLeft = c - 1
	Fn4044(m, b, 32)
	a = m.M
	c = m.StepsLeft
	F = 1
	ao = m.G1
	if ao == F {
		r = l
		s = F
		goto b
	}
	goto Q
w:
	m.StepsLeft = c
	return b
x:
	m.StepsLeft = c - 1
	Fn5243(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		r = n
		s = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aB, aC, aD, aE, aF, B, aG, aH, aI, aJ, j, d, c, R, aK int32
	var aL, aM, aN, aO, aP, aQ, i, aR, ac, aS, ad, aT, aU, S, aV, f int32
	var aW, k, aX, T, g, aY, ae, aZ, af, a0, a1, ag, a2, a3, a4, a5 int32
	var a6, l, a7, a8, a9, ba, bb, C, D, n, U, ah, bc, bd, be, bf int32
	var bg, bh, bi, o, bj, p, bk, ai, q, E, bl, bm, aj, bn, bo, ak int32
	var h, bp, al, bq, r, V, br, am, F, G, H, bs, bt, an, bu, W int32
	var bv, I, X, Y, bw, ao, bx, by, ap, aq, ar, bz, bA, Z, bB, bC int32
	var bD, J, K, L, N, bE, bF, bG, bH, bI, bJ, s, bK, bL, bM, as int32
	var bN, e, bO, bP, O, P, at, au, bQ, bR, bS, bT, av, t, bU, aa int32
	var aw, ax, bV, ay, az, bW, bX, aA, u, v, w, bY, bZ, b0, x, y int32
	var z, A, b1, b2, b3, b4, b5, b6, Q, b7, b8, b9 int32
	ab = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	j = l0
	d = l1
	c = l2
	R = ab
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	i = ab
h:
	aR = m.G1
	if j != 0 {
		goto i
	}
	ac = 1
j:
	if ac != 0 {
		goto k
	}
	f = j
l:
	aW = m.G1
	if aW != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	g = k
p:
	aY = m.G1
	if g != 0 {
		goto q
	}
	ae = 1
r:
	if ae != 0 {
		goto s
	}
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	e = d
v:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		u = O
		v = e
		w = g
		goto b
	}
	P = O
	at = base.B2i32(O&16415 != 16389)
x:
	if at != 0 {
		goto y
	}
	au = 1
z:
	if au != 0 {
		goto A
	}
	t = P
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	u = t
	v = e
	w = g
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	aH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = aG
	d = aJ
	c = aH
	R = aI
	goto f
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = A
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	m.StepsLeft = b
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto h
i:
	ac = aR
	goto j
k:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(i == ad) != 0 {
		goto G
	}
	S = j
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	f = S
	goto l
G:
	m.StepsLeft = b - 1
	aT = Fn4049(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		x = j
		y = d
		z = R
		A = 0
		goto a
	}
	S = aT
	goto H
I:
	m.StepsLeft = b
	return S
m:
	k = R
	goto n
o:
	if k != 0 {
		u = f
		v = d
		w = k
		goto b
	}
	if c&3 != 0 {
		u = f
		v = d
		w = k
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		u = f
		v = d
		w = T
		goto b
	}
	g = base.B2i32(T&16415 != 16389)
	goto p
q:
	ae = aY
	goto r
s:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	goto t
J:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	a0 = m.G1
	if a0 == af {
		x = f
		y = d
		z = g
		A = af
		goto a
	}
	goto K
u:
	ag = 0
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	C = f
	D = d
	n = c
	U = 1
	ah = ag
M:
	bc = m.G1
	if bc == 2 {
		goto N
	}
	o = ag
O:
	bj = m.G1
	if bj != 0 {
		goto P
	}
	p = base.B2i32(2 <= uint32(C))
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
	q = C
	E = D
S:
	bl = m.G1
	if bl|E == 0 {
		h = q >> 1
		goto T
	}
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(o == aj) != 0 {
		goto U
	}
	ak = p
V:
	h = ak
T:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	F = q
	G = E
	H = h
X:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 1) != 0 {
		goto Y
	}
	W = F
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
	I = W
	X = G
	Y = H
ab:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 2) != 0 {
		goto ac
	}
ad:
	by = m.G1
	if by == 0 {
		goto ae
	}
	ap = I
	aq = X
	ar = Y
af:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	Z = ap
ah:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 3) != 0 {
		goto ai
	}
aj:
	bD = m.G1
	if bD == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		x = f
		y = d
		z = g
		A = 2
		goto a
	}
	e = as
	goto v
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = a7
	D = bb
	n = a8
	U = a9
	ah = ba
	goto M
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = N
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	as = 0
	goto d
N:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	o = bi
	goto O
P:
	p = ah
	goto Q
R:
	if p != 0 {
		I = C
		X = D
		Y = p
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	q = ai
	E = base.B2i32(ai&1 == 0)
	goto S
U:
	m.StepsLeft = b - 1
	bn = Fn7484(m, q)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		J = q
		K = E
		L = p
		N = 0
		goto c
	}
	ak = bn
	goto V
W:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if al&8192 != 0 {
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	r = bq
am:
	if h <= r {
		goto an
	}
	V = r
ao:
	br = *(*int32)(unsafe.Add(a, _consts[48]))
	if U != 0 {
		goto ap
	}
	am = 0
aq:
	F = am
	G = V
	H = br
	goto X
al:
	r = int32(uint32(al)>>15) & 127
	goto am
an:
	if h < 0 {
		ap = r
		aq = h
		ar = h
		goto af
	}
	V = h
	goto ao
ap:
	am = r - V
	goto aq
Y:
	m.StepsLeft = b - 1
	bt = Fn4058(m, n, H, F, G)
	a = m.M
	b = m.StepsLeft
	an = 1
	bu = m.G1
	if bu == an {
		J = F
		K = G
		L = H
		N = an
		goto c
	}
	W = bt
	goto Z
aa:
	as = W
	goto d
ac:
	ao = 1
	m.StepsLeft = b - 1
	Fn10880(m, I, 0, ao)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == ao {
		J = I
		K = X
		L = Y
		N = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bA
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25254783, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		J = Z
		K = aq
		L = ar
		N = 3
		goto c
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	P = f
	at = g
	goto x
y:
	au = bO
	goto z
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 3) != 0 {
		goto ar
	}
as:
	bS = m.G1
	if bS != 0 {
		goto at
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bT
au:
	t = av
	goto B
ar:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		x = P
		y = e
		z = g
		A = 3
		goto a
	}
	goto as
at:
	av = P
	goto au
C:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = 8192
	ax = aa & aw
	if t&aw != 0 {
		goto av
	}
	az = c + 12
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	if ax != 0 {
		goto aw
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aA = bX
ax:
	*(*int32)(unsafe.Add(a, uint32(az))) = bW - aA
	m.StepsLeft = b
	return e
av:
	if ax != 0 {
		goto ay
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ay = bV
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = t&4161536 - ay<<15 | t&-4161537
	m.StepsLeft = b
	return e
ay:
	ay = int32(uint32(aa)>>15) & 127
	goto az
aw:
	aA = int32(uint32(aa)>>15) & 127
	goto ax
D:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		x = u
		y = v
		z = w
		A = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, r, U, V, W, d, c, l, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, x, af, y, s, ag, z, A, ah, B, ai, aj int32
	var g, ak, al, n, am, an, t, ao, ap, aq, ar, as, C, at, au, D int32
	var E, av, aw, ax, ay, az, aA, aB, F, aC, aD, G, aE, o, p, aF int32
	var aG, H, q, aH, I, aI, aJ, J, u, aK, aL, aM, aN, aO, aP, aQ int32
	var K, aR, aS, aT, L, N, aU, e, aV, aW, aX, aY, aZ, a0, O, h int32
	var a1, v, a2, a3, i, a4, a5, a6, j, k, a7, a8, a9, ba, bb, bc int32
	var w, bd, be, bf int32
	P = m.G1
	if P == 2 {
		goto h
	}
	d = l0
	c = l1
	l = l2
i:
	X = m.G1
	if X == 2 {
		goto j
	}
	f = 0
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
m:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(f == B) != 0 {
		goto n
	}
a:
	aj = m.G1
	if aj != 0 {
		goto o
	}
	g = base.B2i32(l == 0)
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	n = g
r:
	am = m.G1
	if am|n == 0 {
		h = d + 16
		goto d
	}
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	e = n
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
v:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	O = e
x:
	h = O
d:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
z:
	v = h
A:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	i = v
c:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	W = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = U
	c = V
	l = W
	goto i
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = k
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = b
	return 0
j:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = ad
	goto k
l:
	switch c {
	case 0, 10:
		goto a
	default:
	}
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&31 != 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 2 {
		goto a
	}
	y = 8194
	if x&y != y {
		goto m
	}
	s = c + 56
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if z != 0 {
		goto G
	}
	A = 6
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	goto a
G:
	A = z
	goto H
n:
	m.StepsLeft = b - 1
	Fn4421(m, c, d)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		j = l
		k = 0
		goto b
	}
	goto a
o:
	g = l
	goto p
q:
	if g != 0 {
		al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		n = base.B2i32(al&64 == 0)
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	if c == 0 {
		i = g
		goto c
	}
	if c&3 == 0 {
		v = g
		goto A
	}
	i = g
	goto c
s:
	t = 0
	ao = m.G1
	if ao == 2 {
		goto I
	}
	D = t
	E = t
J:
	av = m.G1
	if av == 2 {
		goto K
	}
	F = t
L:
	aC = m.G1
	if aC == 0 {
		goto M
	}
	o = D
	p = E
N:
	aF = m.G1
	if aF == 0 {
		goto O
	}
	q = o
P:
	aH = m.G1
	I = 0
	if base.B2i32(aH == I)|base.B2i32(F == I) != 0 {
		goto Q
	}
	J = q
R:
	u = J
e:
	aK = m.G1
	if aK == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 1
	aU = m.G1
	if aU == N {
		j = n
		k = N
		goto b
	}
	e = L
	goto t
I:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	au = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = at
	E = au
	goto J
T:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = p
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	L = 0
	goto f
K:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	F = aB
	goto L
M:
	aD = m.G0
	G = aD - 16
	m.G0 = G
	aE = *(*int32)(unsafe.Add(a, _consts[49]))
	o = aE
	p = G
	goto N
O:
	if o == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, _consts[50]))
	if aG == 0 {
		u = o
		goto e
	}
	m.StepsLeft = b - 1
	H = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	q = H
	goto P
U:
	u = 28502544
	goto e
Q:
	m.StepsLeft = b - 1
	aI = Fn11228(m, q)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto T
	}
	J = aI
	goto R
S:
	m.G0 = p + 16
	L = u
	goto f
u:
	if e == 0 {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if aW != 0 {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if aX == 0 {
		h = d + 16
		goto d
	}
g:
	goto v
w:
	m.StepsLeft = b - 1
	aZ = Fn4413(m, d, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = e
		k = 2
		goto b
	}
	O = aZ
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = c
	if c == 0 {
		i = h
		goto c
	}
	if c&3 != 0 {
		i = h
		goto c
	}
	goto z
B:
	m.StepsLeft = b - 1
	Fn5669(m, d, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = v
		k = 3
		goto b
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn4429(m, d)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		j = i
		k = 4
		goto b
	}
	goto E
F:
	m.StepsLeft = b
	return c
}
func Fn4476(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, au, av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, c, d int32
	var N, l, A, B, C, aG, aH, aI, aJ, aK, aL, aM, D, aN, aO, aP int32
	var n, aQ, aR, o, aS, i, O, aT, j, aU, E, P, F, Q, aV, p int32
	var aW, G, aX, aY, q, r, aZ, a0, a1, a2, a3, s, a4, a5, R, a6 int32
	var f, a7, t, H, a8, S, a9, ba, T, u, v, bb, U, bc, V, W int32
	var X, Y, Z, aa, bd, k, ab, be, bf, ac, ad, ae, af, I, ag, w int32
	var J, x, ah, ai, bg, aj, K, y, bh, ak, bi, al, bj, bk, bl, am int32
	var z, bm, L, bn, an, ao, ap, aq, ar, as, at, bo, bp, bq, br, bs int32
	var bt, g, bu, bv, bw int32
	var bx int64
	h = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	c = l0
	d = l1
	N = h
	l = h
	A = h
	B = h
	C = h
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	D = h
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	n = N
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	o = n
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	t = o
	H = l
q:
	a8 = m.G1
	S = 0
	if base.B2i32(a8 == S)|base.B2i32(D == S) != 0 {
		goto r
	}
	T = t
s:
	u = T
	v = H
c:
	bb = m.G1
	if bb == 0 {
		goto t
	}
	X = u
	Y = v
u:
	Z = X
	aa = Y
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	ae = c
	af = Z
	I = aa
	ag = A
x:
	w = ae
	J = af
	x = ag
	ah = B
	ai = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto z
	}
	K = ah
	y = ai
A:
	bh = m.G1
	ak = 0
	if y&base.B2i32(bh == ak) == ak {
		goto B
	}
	z = x
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = az
	d = aF
	N = aA
	l = aB
	A = aC
	B = aD
	C = aE
	goto i
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = at
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = as
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 28
	m.StepsLeft = b
	return
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	D = aM
	goto k
l:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO&31 == 28 {
		goto a
	}
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.B2i32(aP&8223 == 8194)
	goto m
n:
	if n != 0 {
		Z = n
		aa = l
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.B2i32(aR == 0)
	goto o
p:
	if o != 0 {
		u = o
		v = l
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aT = base.B2i32(i <= O)
	if i <= O {
		u = aT
		v = i
		goto c
	}
	j = 0
	aU = m.G0
	E = aU - 16
	m.G0 = E
	if c == j {
		f = j
		goto b
	}
	if c&3 != 0 {
		f = j
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	if P == 0 {
		goto E
	}
	p = P
F:
	if p != 0 {
		goto G
	}
H:
	G = p
f:
	m.StepsLeft = b - 1
	aX = Fn5645(m, G)
	a = m.M
	b = m.StepsLeft
	q = aX
I:
	r = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aZ == r {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+36)))
	if a1 == q {
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if a2&128 == 0 {
		f = r
		goto b
	}
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q+1340)))
	if a3 == 0 {
		f = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+28))))
	if a4&1 == 0 {
		f = r
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(s+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	R = base.I32_wrap_i64(int64(uint64(bx*base.I64_extend_i32_u(c-a5)) >> 48))
	a6 = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(R)>>3)&8188+316)))
	f = int32(uint32(a6^-1)>>(uint(R)%32)) & 1
b:
	m.G0 = E + 16
	if f != 0 {
		u = f
		v = i
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = a7
	H = i
	goto q
J:
	aY = *(*int32)(unsafe.Add(a, uint32(p+328)))
	q = aY
	goto I
E:
	m.StepsLeft = b - 1
	F = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	if F == 0 {
		G = j
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if Q == 0 {
		G = j
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	p = aV
	goto F
G:
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	if aW == 0 {
		goto J
	}
	goto H
r:
	m.StepsLeft = b - 1
	a9 = Fn4046(m, t, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		an = c
		ao = t
		ap = H
		aq = A
		ar = B
		as = C
		at = 0
		goto d
	}
	T = a9
	goto s
t:
	U = d + 4
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bc + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if W != 0 {
		goto a
	}
	X = W
	Y = V
	goto u
w:
	k = *(*int32)(unsafe.Add(a, uint32(c+56)))
	switch k {
	case 0, 6:
		goto a
	default:
	}
	ab = k + 12
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if be&4 != 0 {
		goto K
	}
	ac = ab
L:
	ad = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ad == 0 {
		goto a
	}
	ae = ac
	af = 0
	I = k
	ag = ad
	goto x
K:
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bf
	goto L
z:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	K = aj
	y = base.B2i32(aj == 0)
	goto A
B:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(D == 1) != 0 {
		goto M
	}
N:
	bk = m.G1
	if bk != 0 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I+4)))
	am = bl
P:
	z = am
	goto C
M:
	m.StepsLeft = b - 1
	Fn4476(m, K, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	bj = m.G1
	if bj == al {
		an = w
		ao = J
		ap = I
		aq = x
		ar = K
		as = y
		at = al
		goto d
	}
	goto N
O:
	am = x
	goto P
D:
	L = J + 1
	bn = base.B2i32(uint32(L) < uint32(z))
	if uint32(L) < uint32(z) {
		w = w + 4
		J = L
		x = z
		ah = bn
		ai = y
		goto y
	}
	goto a
	goto a
}
func Fn4628(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, al, am, an, ao, q, ap, aq, ar, as, z, P, Q, A, at int32
	var au, av, aw, ax, ay, az, d, aA, aB, r, l, n, o, aC, R, B int32
	var aD, aE, aF, aG, aH, S, aI, aJ, s, T, aK, aL, aM, aN, aO, aP int32
	var aQ, U, aR, V, e, W, aS, aT, aU, X, aV, aW, C, aX, Y, aY int32
	var aZ, a0, a1, a2, a3, a4, Z, a5, a6, a7, aa, a8, c, a9, ba, ab int32
	var bb, t, bc, ac, bd, be, u, bf, v, f, bg, bh, D, E, bi, F int32
	var bj, bk, bl, bm, bn, G, bo, bp, bq, w, ad, ae, br, bs, bt, bu int32
	var bv, bw, bx, af, by, bz, H, I, J, bA, ag, bB, bC, ah, bD, bE int32
	var bF, bG, bH, bI, bJ, K, bK, bL, bM, ai, bN, g, bO, bP, bQ, bR int32
	var L, bS, N, bT, bU, x, bV, bW, bX, aj, bY, bZ, O, b0, b1, b2 int32
	var h, i, j, k, b3, b4, b5, b6, b7, b8, y, b9, ca, cb int32
	p = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	z = l0
	P = p
	Q = p
	A = p
h:
	at = m.G1
	if at == 2 {
		goto i
	}
	d = p
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	l = z
	n = P
	o = Q
l:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(d == R) != 0 {
		goto m
	}
	c = A
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	t = n
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	v = l
	f = t
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	E = v
t:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
	g = E
v:
	bO = m.G1
	if bO|g == 0 {
		aj = g
		goto w
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	L = g
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	N = L
b:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	x = N
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	aj = x
w:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	O = aj
G:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = ap
	P = as
	Q = aq
	A = ar
	goto h
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = k
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	m.StepsLeft = b
	return 0
i:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	d = az
	goto j
k:
	aB = m.G0
	r = aB - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	l = 0
	n = r + 12
	o = r
	goto l
m:
	B = 0
	aD = m.G1
	if aD == 2 {
		goto K
	}
	s = n
	T = B
L:
	aK = m.G1
	if aK == 2 {
		goto M
	}
	U = B
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
	e = T
	W = B
P:
	aS = m.G1
	if aS == 0 {
		goto Q
	}
R:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(U == X) != 0 {
		goto S
	}
	C = e
T:
	aX = m.G1
	if aX == 0 {
		goto U
	}
V:
	Y = C
W:
	aY = m.G1
	if aY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		h = l
		i = n
		j = A
		k = 0
		goto a
	}
	c = aa
	goto n
K:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s = aI
	T = aJ
	goto L
Y:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = s
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = e
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	aa = 0
	goto c
M:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aQ
	goto N
O:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	e = V
	W = base.B2i32(V == 0)
	goto P
Q:
	if W != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&31 == 5 {
		Y = e
		goto W
	}
d:
	goto R
S:
	m.StepsLeft = b - 1
	aV = Fn7699(m, e, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto Y
	}
	C = aV
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	goto V
X:
	aa = Y
	goto c
o:
	m.StepsLeft = b - 1
	ba = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bb = m.G1
	if bb == ab {
		h = l
		i = n
		j = c
		k = ab
		goto a
	}
	t = ba
	goto p
q:
	if t < 0 {
		u = l
		goto e
	}
	ac = t & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	if bd <= ac {
		u = 0
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[10])))
	u = be
e:
	bf = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = u
	f = base.B2i32(bf != 1)
	goto r
s:
	if f != 0 {
		N = v
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v+71))))
	D = bh & 1
	if D != 0 {
		N = D
		goto b
	}
	E = D
	goto t
u:
	F = 0
	bj = m.G1
	if bj == 2 {
		goto Z
	}
	w = c
	ad = F
	ae = F
aa:
	br = m.G1
	if br == 2 {
		goto ab
	}
	af = F
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	I = ad
	J = ae
ae:
	bA = m.G1
	ag = 0
	if base.B2i32(bA == ag)|base.B2i32(af == ag) != 0 {
		goto af
	}
	ah = w
ag:
	bD = m.G1
	if bD == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G1
	if bN == 1 {
		h = E
		i = f
		j = c
		k = 2
		goto a
	}
	g = ai
	goto v
Z:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	w = bo
	ad = bq
	ae = bp
	goto aa
ai:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	ai = 0
	goto f
ab:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	af = bx
	goto ac
ad:
	bz = m.G0
	H = bz - 16
	m.G0 = H
	I = H + 12
	J = H
	goto ae
af:
	m.StepsLeft = b - 1
	bB = Fn9659(m, w, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ai
	}
	ah = bB
	goto ag
ah:
	m.G0 = J + 16
	ai = ah
	goto f
x:
	m.StepsLeft = b - 1
	bQ = Fn4624(m, g)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		h = g
		i = f
		j = c
		k = 3
		goto a
	}
	L = bQ
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	m.G0 = o + 16
	m.StepsLeft = b
	return L
A:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	x = bU
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, x, 25362233, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = x
		i = f
		j = c
		k = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	O = bZ
	goto G
H:
	m.StepsLeft = b - 1
	Fn5099(m, O, 25357668, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = O
		i = f
		j = c
		k = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bq, br, bs, bt, bu, t, bv, bw, bx, by, bz, c, e, z, aF int32
	var aG, bA, bB, bC, bD, bE, bF, bG, f, bH, aH, A, B, bI, bJ, aI int32
	var bK, aJ, V, aK, bL, bM, C, W, bN, bO, X, aL, bP, aM, bQ, bR int32
	var D, aN, aO, bS, aP, Y, E, bT, aQ, Z, bU, bV, bW, bX, bY, k int32
	var bZ, b0, b1, b2, b3, b4, F, aa, ab, ac, ad, aR, b5, b6, b7, b8 int32
	var b9, ca, cb, aS, cc, cd, ae, ce, aT, cf, cg, aU, ch, ci, cj, ck int32
	var cl, cm, cn, l, co, cp, cq, aV, cr, af, cs, ag, G, d, ct, H int32
	var cu, cv, cw, cx, cy, I, cz, cA, cB, cC, ah, ai, aj, ak, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, aW, aX, cL, cM, u, cN, cO, cP, cQ, cR int32
	var cS, cT, J, cU, cV, cW, aY, aZ, cX, g, cY, n, cZ, c0, c1, al int32
	var a0, c2, v, c3, K, a1, c4, c5, c6, c7, c8, h, c9, da, db, dc int32
	var dd, de, df, am, L, N, an, ao, O, a2, dg, dh, di, dj, dk, dl int32
	var dm, ap, dn, do, i, a3, aq, w, dp, a4, a5, dq, dr, x, ds, dt int32
	var a6, ar, as, du, dv, a7, dw, dx, a8, a9, ba, bb, dy, dz, dA, dB int32
	var dC, dD, j, dE, dF, dG, dH, dI, dJ, dK, P, dL, bc, dM, at, dN int32
	var dO, dP, dQ, dR, Q, dS, dT, dU, dV, R, au, av, aw, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, bd, be, d4, d5, bf, d6, d7, d8, d9, ea, eb int32
	var ec, S, ed, ee, ef, bg, eg, bh, ax, eh, ay, bi, bj, bk, ei, bl int32
	var ej, ek, el, em, en, az, eo, ep, eq, T, aA, aB, er, es, et, eu int32
	var ev, ew, ex, aC, ey, bm, ez, eA, aD, eB, bn, eC, eD, bo, bp, eE int32
	var eF, eG, eH, eI, eJ, aE, eK, eL, eM, eN, eO, o, p, q, r, s int32
	var eP, eQ, eR, eS, eT, eU, y, eV, eW, eX int32
	_ = dv
	U = 0
	bq = m.G1
	if bq == 2 {
		goto h
	}
	c = l0
	e = l1
	z = l2
	aF = U
	aG = U
i:
	bA = m.G1
	if bA == 2 {
		goto j
	}
	f = U
k:
	bH = m.G1
	if bH == 0 {
		goto l
	}
	A = aF
	B = aG
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	C = A
	W = B
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	Y = C
	E = W
q:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(f == aQ) != 0 {
		goto r
	}
	af = c
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	ag = af
	G = Y
	d = E
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	g = ag
w:
	cY = m.G1
	if cY != 0 {
		goto x
	}
	n = 2
y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	al = G
A:
	if al != 0 {
		goto B
	}
	a0 = 2294
C:
	c2 = m.G1
	if c2 != 0 {
		goto D
	}
	v = a0
E:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	dI = m.G1
	if dI == 0 {
		goto H
	}
	P = g
I:
	dL = m.G1
	if P != 0 {
		goto J
	}
	bc = 1
K:
	if bc != 0 {
		goto L
	}
	ax = n
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	ay = P
	bi = ax
	bj = v
	bk = d
O:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	eO = m.G1
	if eO == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	by = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bv
	e = bz
	z = bw
	aF = by
	aG = bx
	goto i
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = s
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	m.StepsLeft = b
	return 0
j:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	f = bG
	goto k
l:
	aH = 2
	A = base.B2i32(uint32(aH) <= uint32(c))
	B = aH
	goto m
n:
	if A != 0 {
		ay = c
		bi = e
		bj = A
		bk = B
		goto O
	}
	if c != 0 {
		goto S
	}
	aI = B
T:
	bK = m.G0
	aJ = 16
	V = bK - aJ
	m.G0 = V
	m.StepsLeft = b - 1
	aK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aK
	bL = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	bM = Fn10862(m, bL)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + aJ
	C = base.B2i32(bM != 0)
	W = aI
	goto o
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = bJ
	goto T
p:
	if C != 0 {
		ag = c
		G = C
		d = W
		goto u
	}
	bO = m.G0
	X = bO - 16
	m.G0 = X
	m.StepsLeft = b - 1
	aL = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aL
	bP = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	aM = Fn10886(m, bP)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto U
	}
	D = 0
V:
	m.G0 = X + 16
	aN = 0
	aO = base.B2i32(D&1 == aN)
	if aO == aN {
		goto W
	}
	m.StepsLeft = b - 1
	bS = Fn10035(m, D)
	a = m.M
	b = m.StepsLeft
	aP = bS
X:
	Y = aO
	E = aP
	goto q
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+32)))
	D = bR
	goto V
W:
	aP = D<<8 | 14
	goto X
r:
	Z = 0
	bU = m.G1
	if bU == 2 {
		goto Y
	}
	F = z
	aa = E
	ab = c
	ac = e
	ad = Z
	aR = Z
Z:
	b5 = m.G1
	if b5 == 2 {
		goto aa
	}
	aS = Z
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	ae = aR
ad:
	ce = m.G1
	aT = 0
	if base.B2i32(ce == aT)|base.B2i32(aS == aT) != 0 {
		goto ae
	}
	aU = F
af:
	ch = m.G1
	if ch == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cr = m.G1
	if cr == 1 {
		o = c
		p = e
		q = Y
		r = E
		s = 0
		goto a
	}
	af = aV
	goto s
Y:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	F = bZ
	aa = b0
	ab = b1
	ac = b2
	ad = b3
	aR = b4
	goto Z
ah:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ae
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	aV = 0
	goto b
aa:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aS = cb
	goto ab
ac:
	m.StepsLeft = b - 1
	cd = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	ae = cd
	goto ad
ae:
	m.StepsLeft = b - 1
	cf = Fn4933(m, F, aa, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ah
	}
	aU = cf
	goto af
ag:
	aV = aU
	goto b
t:
	m.StepsLeft = b
	return af
v:
	H = 0
	cu = m.G1
	if cu == 2 {
		goto ai
	}
	ah = 10
	ai = H
	aj = H
	ak = H
aj:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto ak
	}
	aW = H
al:
	if base.B2i32(cD == 0)|base.B2i32(aW == 0) != 0 {
		goto am
	}
	u = ak
an:
	cN = m.G1
	if cN == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = 1
	cX = m.G1
	if cX == aZ {
		o = ag
		p = e
		q = G
		r = d
		s = aZ
		goto a
	}
	g = aY
	goto w
ai:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = cz
	ai = cA
	aj = cB
	ak = cC
	goto aj
ap:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aX
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ak
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	aY = 0
	goto c
ak:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aW = cK
	goto al
am:
	aX = 0
	m.StepsLeft = b - 1
	cL = Fn5665(m, aX, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ap
	}
	u = cL
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(u+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(u+4))) = ah
	aY = u
	goto c
x:
	n = e
	goto y
z:
	m.StepsLeft = b - 1
	c0 = Fn8141(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		o = g
		p = n
		q = G
		r = d
		s = 2
		goto a
	}
	al = c0
	goto A
B:
	a0 = 2293
	goto C
D:
	v = al
	goto E
F:
	K = 0
	a1 = 2
	c4 = m.G1
	if c4 == a1 {
		goto aq
	}
	am = z
	L = 3169
	N = K
	an = v
	ao = g
	O = a1
	a2 = K
ar:
	dg = m.G1
	if dg == 2 {
		goto as
	}
	ap = K
at:
	dn = m.G1
	if dn == 0 {
		goto au
	}
	aq = am
	w = a2
av:
	dp = m.G1
	a4 = 0
	if base.B2i32(dp == a4)|base.B2i32(ap == a4) != 0 {
		goto aw
	}
	x = N
ax:
	ds = m.G1
	if ds == 0 {
		goto ay
	}
	ar = aq
	as = L
az:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ap == 1) != 0 {
		goto aA
	}
aB:
	dx = m.G1
	if dx == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dH = m.G1
	if dH == 1 {
		o = g
		p = n
		q = v
		r = d
		s = 3
		goto a
	}
	goto G
aq:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 28
	c8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	da = *(*int32)(unsafe.Add(a, uint32(h)+4))
	db = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	de = *(*int32)(unsafe.Add(a, uint32(h)+20))
	df = *(*int32)(unsafe.Add(a, uint32(h)+24))
	am = c9
	L = da
	N = db
	an = dc
	ao = dd
	O = de
	a2 = df
	goto ar
e:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bb
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 28
	goto d
as:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ap = dm
	goto at
au:
	do = m.G0
	i = do - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = am
	a3 = O & 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a3
	aq = a3
	w = i
	goto av
aw:
	a5 = 0
	m.StepsLeft = b - 1
	dq = Fn8127(m, an, ao, a5, -1)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		a8 = aq
		a9 = L
		ba = N
		bb = a5
		goto e
	}
	x = dq
	goto ax
ay:
	if O&2 != 0 {
		goto aD
	}
aE:
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = a6
	ar = w + 8
	as = a6
	goto az
aD:
	dt = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = dt | 262144
	goto aE
aA:
	m.StepsLeft = b - 1
	dv = Fn11122(m, 5071, ar, x, as)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dw = m.G1
	if dw == a7 {
		a8 = ar
		a9 = as
		ba = x
		bb = a7
		goto e
	}
	goto aB
aC:
	m.G0 = w + 32
	goto d
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if dJ == 0 {
		P = base.B2i32(d == 2)
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b
	return dK
J:
	bc = dL
	goto K
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 4) != 0 {
		goto aF
	}
	bh = n
aG:
	ax = bh
	goto M
aF:
	at = 0
	dN = m.G1
	if dN == 2 {
		goto aH
	}
	R = d
	au = 3569
	av = at
	aw = at
aI:
	dW = m.G1
	dX = m.G1
	if dX == 2 {
		goto aJ
	}
	bd = at
aK:
	if base.B2i32(dW == 0)|base.B2i32(bd == 0) != 0 {
		goto aL
	}
	bf = R
aM:
	d6 = m.G1
	if d6 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eg = m.G1
	if eg == 1 {
		o = P
		p = n
		q = v
		r = d
		s = 4
		goto a
	}
	bh = bg
	goto aG
aH:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 16
	dR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = dS
	au = dT
	av = dU
	aw = dV
	goto aI
aO:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aw
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bg = 0
	goto f
aJ:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bd = d3
	goto aK
aL:
	be = 1
	m.StepsLeft = b - 1
	d4 = Fn10948(m, R, au, av, aw, be)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == be {
		goto aO
	}
	bf = d4
	goto aM
aN:
	bg = bf
	goto f
N:
	m.StepsLeft = b
	return ax
P:
	bl = 0
	ej = m.G1
	if ej == 2 {
		goto aP
	}
	T = ay
	aA = bl
	aB = 1
aQ:
	er = m.G1
	if er == 2 {
		goto aR
	}
	aC = bl
aS:
	ey = m.G1
	bm = 0
	if base.B2i32(ey == bm)|base.B2i32(aC == bm) != 0 {
		goto aT
	}
	aD = T
aU:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aC == 1) != 0 {
		goto aV
	}
aW:
	eD = m.G1
	if eD == 0 {
		goto aX
	}
aY:
	eN = m.G1
	if eN == 1 {
		o = ay
		p = bi
		q = bj
		r = bk
		s = 5
		goto a
	}
	goto Q
aP:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(az)))
	ep = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(az)+8))
	T = eo
	aA = ep
	aB = eq
	goto aQ
g:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bp
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bo
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	goto aY
aR:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aC = ex
	goto aS
aT:
	m.StepsLeft = b - 1
	ez = Fn10881(m, T, aA, aB)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		bo = T
		bp = 0
		goto g
	}
	aD = ez
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5273(m, aD)
	a = m.M
	b = m.StepsLeft
	bn = 1
	eC = m.G1
	if eC == bn {
		bo = aD
		bp = bn
		goto g
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, bP, bQ, bR, bS, w, bT, bU, bV, bW, bX, aO, f, c, x, aP int32
	var bY, bZ, b0, b1, b2, b3, b4, g, b5, b6, aQ, H, j, b7, b8, b9 int32
	var aR, ae, ca, cb, cc, cd, ce, I, cf, cg, ch, ci, h, J, aS, af int32
	var cj, ck, cl, cm, cn, co, cp, ag, cq, cr, K, cs, aT, ct, cu, d int32
	var cv, ah, cw, cx, aU, cy, cz, aV, cA, aW, aX, aY, cB, cC, cD, cE int32
	var cF, cG, L, cH, cI, cJ, ai, cK, aZ, N, cL, cM, O, P, cN, cO int32
	var cP, cQ, cR, cS, Q, cT, cU, cV, cW, R, aj, ak, al, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, a0, a1, c5, c6, a2, c7, c8, c9, da, db, dc int32
	var dd, S, de, df, dg, a3, a4, dh, am, di, dj, a5, a6, a7, an, a8 int32
	var dk, dl, dm, i, k, l, dn, a9, do, n, dp, dq, dr, ds, dt, T int32
	var du, dv, dw, dx, ao, ba, bb, bc, dy, dz, dA, dB, dC, dD, dE, ap int32
	var dF, dG, bd, U, aq, dH, be, bf, bg, o, p, bh, ar, V, bi, dI int32
	var bj, dJ, as, bk, W, y, at, au, z, A, av, aw, dK, bl, bm, dL int32
	var dM, X, bn, dN, ax, dO, Y, Z, dP, dQ, bo, dR, bp, bq, br, dS int32
	var dT, dU, dV, dW, dX, aa, dY, dZ, d0, bs, d1, ay, d2, az, d3, bt int32
	var d4, B, bu, d5, d6, d7, aA, d8, aB, d9, e, ea, eb, ec, ed, ee int32
	var C, ef, eg, eh, ei, ej, aC, aD, bv, bw, bx, ek, el, em, en, eo int32
	var ep, eq, aE, er, es, by, aF, aG, et, bz, bA, bB, bC, q, aH, aI int32
	var aJ, bD, eu, bE, ev, aK, bF, ab, aL, aM, D, aN, ew, bG, bH, ex int32
	var ey, ac, ez, E, eA, bI, eB, bJ, eC, bK, bL, eD, eE, eF, eG, eH int32
	var eI, F, eJ, eK, eL, bM, eM, bN, ad, eN, eO, eP, eQ, r, s, t int32
	var u, v, eR, eS, eT, eU, eV, eW, G, eX, eY, eZ int32
	_ = eO
	bO = m.G1
	if bO == 2 {
		goto o
	}
	aO = l0
	f = l1
	c = l2
	x = l3
	aP = l4
p:
	bY = m.G1
	if bY == 2 {
		goto q
	}
	g = 0
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	H = aO
	j = aP
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
v:
	b9 = m.G1
	aR = 0
	if base.B2i32(b9 == aR)|base.B2i32(g == aR) != 0 {
		goto w
	}
	aZ = H
x:
	N = aZ
f:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	O = N
	P = x
z:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	am = O
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	an = am
	a8 = P
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	i = an
	k = f
	l = a8
F:
	dn = m.G1
	if l != 0 {
		goto G
	}
	a9 = 1
H:
	if a9 != 0 {
		goto I
	}
	az = c
J:
	d3 = m.G1
	bt = 1
	d4 = m.G1
	if d4 != 0 {
		goto K
	}
	B = base.B2i32(az != bt)
L:
	if B != 0 {
		goto M
	}
	bu = bt
N:
	if bu != 0 {
		goto O
	}
	aB = B
P:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	bN = aB
R:
	ad = bN
g:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
h:
	eQ = m.G1
	if eQ == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aO = bT
	f = bU
	c = bV
	x = bW
	aP = bX
	goto p
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = v
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = j
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	m.StepsLeft = b
	return 0
q:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	g = b4
	goto r
s:
	b6 = m.G0
	aQ = b6 - 16
	m.G0 = aQ
	H = 2
	j = aQ
	goto t
u:
	switch c {
	case 0:
		N = H
		goto f
	case 1:
		goto U
	default:
	}
	goto v
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	N = b8
	goto f
w:
	ae = 0
	ca = m.G1
	if ca == 2 {
		goto V
	}
	h = c
	J = x
	aS = ae
	af = ae
W:
	cj = m.G1
	if cj == 2 {
		goto X
	}
	ag = ae
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	K = aS
aa:
	cs = m.G1
	aT = 0
	if base.B2i32(cs == aT)|base.B2i32(ag == aT) != 0 {
		goto ab
	}
	d = K
ac:
	cv = m.G1
	if cv != 0 {
		goto ad
	}
	ah = base.B2i32(h <= 0)
ae:
	cw = m.G1
	if cw == 0 {
		goto af
	}
ag:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(ag == 1) != 0 {
		goto ah
	}
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
d:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		r = H
		s = f
		t = c
		u = x
		v = 0
		goto a
	}
	aZ = ai
	goto x
V:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	cg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = cf
	J = ci
	aS = cg
	af = ch
	goto W
i:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aY
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	ai = 0
	goto e
X:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ag = cp
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, _consts[48]))
	K = cr
	goto aa
ab:
	m.StepsLeft = b - 1
	ct = Fn4026(m, K, h)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aW = K
		aX = af
		aY = 0
		goto i
	}
	d = ct
	goto ac
ad:
	ah = af
	goto ae
af:
	if ah != 0 {
		goto d
	}
	if J == 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4030(m, d, 0, h, J, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cy = m.G1
	if cy == aU {
		aW = d
		aX = ah
		aY = aU
		goto i
	}
	goto ai
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV&-4161537 | h<<15
	ai = d
	goto e
ak:
	ai = d
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	cM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	O = cM
	P = j + 12
	goto z
A:
	cO = m.G1
	if cO == 2 {
		goto al
	}
	R = O
	aj = 141
	ak = 1
	al = P
am:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto an
	}
	a0 = 0
ao:
	if base.B2i32(cX == 0)|base.B2i32(a0 == 0) != 0 {
		goto ap
	}
	a2 = R
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = 1
	dh = m.G1
	if dh == a4 {
		r = O
		s = f
		t = c
		u = P
		v = a4
		goto a
	}
	am = a3
	goto B
al:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cT
	aj = cU
	ak = cV
	al = cW
	goto am
as:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	a3 = 0
	goto j
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a0 = c4
	goto ao
ap:
	a1 = 1
	m.StepsLeft = b - 1
	c5 = Fn10948(m, R, aj, ak, al, a1)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == a1 {
		goto as
	}
	a2 = c5
	goto aq
ar:
	a3 = a2
	goto j
C:
	dj = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a5 = -3
	a6 = 0
	a7 = base.B2i32(dj&a5 != a6)
	an = a7 ^ base.B2i32(am&a5 != a6)
	a8 = a7
	goto D
E:
	if an != 0 {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i = dm
	k = dl
	l = base.B2i32(c < 2)
	goto F
G:
	a9 = dn
	goto H
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 2) != 0 {
		goto at
	}
	ay = c
au:
	d2 = m.G1
	if d2 == 0 {
		ad = ay
		goto g
	}
	az = ay
	goto J
at:
	n = 0
	dp = m.G1
	if dp == 2 {
		goto av
	}
	ao = i
	ba = n
	bb = n
	bc = n
aw:
	dy = m.G1
	if dy == 2 {
		goto ax
	}
	ap = n
ay:
	dF = m.G1
	if dF == 0 {
		goto az
	}
	o = ao
	p = ba
	bh = n
	ar = bb
	V = bc
	bi = n
aA:
	dI = m.G1
	if dI == 0 {
		goto aB
	}
	av = o
	aw = p
aC:
	dK = m.G1
	bl = 0
	if base.B2i32(dK == bl)|base.B2i32(ap == bl) != 0 {
		goto aD
	}
aE:
	dM = m.G1
	if dM == 0 {
		goto aF
	}
	X = av
	bn = aw
aG:
	dN = m.G1
	if dN != 0 {
		goto aH
	}
	ax = V + 12
aI:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ap == 1) != 0 {
		goto aJ
	}
	bo = X
aK:
	dR = m.G1
	if dR == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		r = i
		s = k
		t = c
		u = l
		v = 2
		goto a
	}
	ay = bs
	goto au
av:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	dv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ao = du
	ba = dv
	bb = dx
	bc = dw
	goto aw
l:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = br
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ar
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bs = 0
	goto k
ax:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ap = dE
	goto ay
az:
	dG = m.G0
	bd = 16
	U = dG - bd
	m.G0 = U
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ao
	dH = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	be = *(*int32)(unsafe.Add(a, uint32(dH+bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf & 2147418113
	o = be
	p = bg
	bh = base.B2i32(bg == 858980353)
	ar = aq
	V = U
	bi = bf
	goto aA
aB:
	if bh != 0 {
		z = o
		A = p
		goto b
	}
	if p == 1145307137 {
		z = o
		A = p
		goto b
	}
	if bi&2 == 0 {
		goto aM
	}
	W = o
	y = p
aN:
	if y == 858980353 {
		z = W
		A = y
		goto b
	}
	at = base.B2i32(y == 1145307137)
	if y == 1145307137 {
		z = W
		A = at
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(W-4)))
	if au != 0 {
		X = au
		bn = at
		goto aG
	}
	z = au
	A = at
b:
	av = z
	aw = A
	goto aC
aM:
	bj = o
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	as = dJ & -4
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if bk&2 == 0 {
		bj = as
		goto aO
	}
	W = as
	y = bk & 2147418113
	goto aN
aD:
	bm = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, bm)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bp = av
		bq = aw
		br = bm
		goto l
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ax = bn
	goto aI
aJ:
	Y = 1
	Z = 0
	m.StepsLeft = b - 1
	dP = Fn11113(m, ar, X, Y, ax, Z, Z, Z, Z, Y)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == Y {
		bp = X
		bq = ax
		br = Y
		goto l
	}
	bo = dP
	goto aK
aL:
	m.G0 = V + 16
	bs = bo
	goto k
K:
	B = az
	goto L
M:
	bu = d3
	goto N
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 3) != 0 {
		goto aP
	}
	aA = B
aQ:
	d8 = m.G1
	if d8 == 0 {
		ad = aA
		goto g
	}
	aB = aA
	goto P
aP:
	m.StepsLeft = b - 1
	d6 = Fn11114(m, i)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		r = i
		s = k
		t = B
		u = l
		v = 3
		goto a
	}
	aA = d6
	goto aQ
Q:
	e = 0
	ea = m.G1
	if ea == 2 {
		goto aR
	}
	aC = e
	aD = e
	bv = e
	bw = e
	bx = e
aS:
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	aE = e
aU:
	er = m.G1
	if er == 0 {
		goto aV
	}
	bC = e
	q = bv
	aH = bw
	aI = e
	aJ = bx
	bD = e
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	aN = q
aY:
	ew = m.G1
	bG = 0
	if base.B2i32(ew == bG)|base.B2i32(aE == bG) != 0 {
		goto aZ
	}
a0:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	ac = aN
a2:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(aE == 1) != 0 {
		goto a3
	}
	bJ = ac
a4:
	eC = m.G1
	if eC == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eM = m.G1
	if eM == 1 {
		r = i
		s = k
		t = aB
		u = l
		v = 4
		goto a
	}
	bN = bM
	goto R
aR:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aC = ef
	aD = eg
	bv = eh
	bw = ej
	bx = ei
	goto aS
n:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bL
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aH
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	bM = 0
	goto m
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aE = eq
	goto aU
aV:
	es = m.G0
	by = 16
	aF = es - by
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	et = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(et+by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = bA & 2147418113
	bC = base.B2i32(bB == 858980353)
	q = bz
	aH = aG
	aI = bB
	aJ = aF
	bD = bA
	goto aW
aX:
	if bC != 0 {
		D = q
		goto c
	}
	if aI == 1145307137 {
		D = q
		goto c
	}
	if bD&2 == 0 {
		goto a6
	}
	ab = q
	aL = aI
a7:
	if aL == 858980353 {
		D = ab
		goto c
	}
	if aL == 1145307137 {
		D = ab
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	if aM != 0 {
		ac = aM
		goto a2
	}
	D = aM
c:
	aN = D
	goto aY
a6:
	bE = q
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bE-4)))
	aK = ev & -4
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bF&2 == 0 {
		bE = aK
		goto a8
	}
	ab = aK
	aL = bF & 2147418113
	goto a7
aZ:
	bH = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, bH)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bK = aN
		bL = bH
		goto n
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	E = 0
	m.StepsLeft = b - 1
	eA = Fn11113(m, aH, ac, aC, aD, E, E, E, E, E)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eB = m.G1
	if eB == bI {
		bK = ac
		bL = bI
		goto n
	}
	bJ = eA
	goto a4
a5:
	m.G0 = aJ + 16
	bM = bJ
	goto m
S:
	m.StepsLeft = b - 1
	eO = Fn4046(m, k, ad)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		r = i
		s = k
		t = ad
		u = l
		v = 5
		goto a
	}
	goto h
T:
	m.G0 = j + 16
	m.StepsLeft = b
	return 2
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aa, ab, ac, ad, ae, q, af, ag, ah, ai, d, O, j, k, aj int32
	var ak, al, am, an, ao, ap, l, aq, f, ar, as, P, Q, A, g, e int32
	var at, r, B, C, au, R, av, aw, s, ax, S, ay, h, az, T, U int32
	var c, D, t, aA, aB, V, aC, W, aD, E, F, aE, X, aF, Y, aG int32
	var Z, G, aH, i, n, o, p, aI, aJ, aK, H, I, J, K, aL, aM int32
	var L, aN, aO, aP, u, v, w, x, y, aQ, aR, aS, aT, aU, aV, z int32
	var aW, aX, aY int32
	N = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	d = l0
	O = l1
	j = l2
	k = N
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	l = N
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	f = base.B2i32(d == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	A = f
	g = j
	e = k
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	C = A
n:
	au = m.G1
	R = 0
	if base.B2i32(au == R)|base.B2i32(l == R) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	s = C
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	c = d
	D = s
	t = g
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	F = D
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	Z = F
x:
	G = Z
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	i = c
	n = G
	o = t
	p = e
b:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	H = i
	I = n
	J = o
	K = p
d:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	L = H
E:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = af
	O = ai
	j = ag
	k = ah
	goto f
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = b
	return 0
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	l = ap
	goto h
i:
	f = O
	goto j
k:
	if f != 0 {
		i = d
		n = f
		o = j
		p = k
		goto b
	}
	if d&3 != 0 {
		i = d
		n = f
		o = j
		p = k
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&31 != 12 {
		i = d
		n = f
		o = j
		p = k
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = P & -2
	A = Q
	g = Q
	e = P
	goto l
m:
	r = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 27759716 {
		s = r
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if B != 0 {
		r = B
		goto I
	}
	C = B
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, g, 27759716)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		u = d
		v = C
		w = g
		x = e
		y = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	S = d + 20
	if e&1 == 0 {
		goto J
	}
	h = S
K:
	if h == 0 {
		H = h
		I = s
		J = g
		K = e
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if az == 10 {
		H = h
		I = s
		J = g
		K = e
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+8)))
	U = 2
	c = T
	D = U
	t = base.B2i32(T == U)
	goto t
J:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	h = ay
	goto K
u:
	if t != 0 {
		G = D
		goto y
	}
	if c&1 != 0 {
		goto L
	}
	aB = base.B2i32(c == 0)
	if c == 0 {
		E = aB
		goto c
	}
	V = c & 2
	if V != 0 {
		E = V
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 == 10 {
		goto M
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = base.B2i32(W&31 != 4)
	if W&31 != 4 {
		E = aD
		goto c
	}
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b
	return c
c:
	F = E
	goto v
M:
	m.StepsLeft = b
	return c
w:
	X = 0
	m.StepsLeft = b - 1
	aF = Fn10915(m, c, 3569, X, X)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aG = m.G1
	if aG == Y {
		u = c
		v = F
		w = t
		x = e
		y = Y
		goto a
	}
	Z = aF
	goto x
z:
	m.StepsLeft = b
	return G
A:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25219640)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		u = i
		v = n
		w = o
		x = p
		y = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aM
	goto E
F:
	m.StepsLeft = b - 1
	Fn5099(m, L, 25219605, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		u = L
		v = I
		w = J
		x = K
		y = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, c, d, Y, Z, aV int32
	var aW, aX, aY, aZ, a0, a1, e, a2, a3, g, q, a4, aa, a5, a6, r int32
	var a7, a8, s, a9, J, ba, bb, bc, bd, be, t, bf, bg, bh, bi, K int32
	var u, ab, ac, bj, bk, bl, bm, bn, bo, bp, ad, bq, br, L, ae, N int32
	var O, bs, af, ag, bt, bu, ah, bv, bw, bx, by, bz, bA, bB, v, bC int32
	var bD, bE, ai, aj, bF, w, bG, ak, bH, al, am, bI, an, ao, ap, P int32
	var bJ, bK, x, bL, bM, bN, bO, bP, bQ, aq, bR, bS, y, Q, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, ar, b1, b2, as, b3, b4, b5, b6, b7, b8 int32
	var b9, at, ca, cb, cc, au, cd, z, ce, n, cf, cg, A, ch, R, ci int32
	var cj, ck, cl, cm, B, cn, co, cp, cq, C, S, T, U, cr, cs, ct int32
	var cu, cv, cw, cx, cy, av, aw, cz, cA, ax, cB, cC, cD, cE, cF, cG int32
	var cH, D, cI, cJ, cK, ay, cL, az, f, cM, cN, E, cO, cP, cQ, cR int32
	var cS, cT, aA, cU, cV, F, V, cW, cX, cY, cZ, c0, c1, c2, c3, aB int32
	var W, aC, c4, c5, aD, c6, c7, c8, c9, da, db, dc, aE, dd, de, df int32
	var aF, dg, o, aG, dh, G, di, dj, dk, dl, aH, dm, aI, aJ, aK, dn int32
	var aL, X, do, h, i, j, k, l, dp, dq, dr, ds, dt, du, H, dv int32
	var dw, dx int32
	I = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	c = l0
	d = l1
	Y = I
	Z = I
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	e = I
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	g = Y
	q = Z
l:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(e == aa) != 0 {
		goto m
	}
	r = q
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	s = r
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	w = s
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	ak = w
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	an = g
	ao = ak
v:
	ap = an
	P = ao
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	x = ap
y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	z = x
A:
	ce = m.G1
	if ce != 0 {
		goto B
	}
	n = base.B2i32(z != 2)
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	A = z
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	az = A
G:
	f = az
H:
	cM = m.G1
	if cM == 0 {
		goto I
	}
	E = d
J:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	o = E
L:
	aG = 0
	dh = m.G1
	if dh != 0 {
		goto M
	}
	G = base.B2i32(f&1 == aG)
N:
	di = m.G1
	if G|di != 0 {
		goto O
	}
	aJ = base.B2i32(o != f)
P:
	if aJ != 0 {
		goto Q
	}
	aK = 6
R:
	dn = m.G1
	if dn != 0 {
		goto S
	}
	aL = aK
T:
	X = aL
b:
	do = m.G1
	if do == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aR
	d = aU
	Y = aS
	Z = aT
	goto h
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = l
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	m.StepsLeft = b
	return 0
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto j
k:
	a3 = *(*int32)(unsafe.Add(a, _consts[52]))
	g = 0
	q = a3
	goto l
m:
	m.StepsLeft = b - 1
	a5 = Fn7675(m, d, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		h = c
		i = d
		j = g
		k = q
		l = 0
		goto a
	}
	r = a5
	goto n
o:
	if r != 0 {
		ak = r
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[53]))
	s = a8
	goto p
q:
	J = 0
	ba = m.G1
	if ba == 2 {
		goto V
	}
	K = d
	u = s
	ab = J
	ac = J
W:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	ad = J
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	N = ab
	O = ac
aa:
	bs = m.G1
	af = 0
	if base.B2i32(bs == af)|base.B2i32(ad == af) != 0 {
		goto ab
	}
	ah = u
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bF = m.G1
	if bF == aj {
		h = c
		i = d
		j = g
		k = s
		l = aj
		goto a
	}
	w = ai
	goto r
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = bf
	u = bg
	ab = bi
	ac = bh
	goto W
ae:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ag
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = N
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	ai = 0
	goto c
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ad = bp
	goto Y
Z:
	br = m.G0
	L = br - 16
	m.G0 = L
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	N = ae
	O = L
	goto aa
ab:
	ag = 0
	m.StepsLeft = b - 1
	bt = Fn10928(m, N, K, u, ag)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto ae
	}
	ah = bt
	goto ac
ad:
	m.G0 = O + 16
	ai = ah
	goto c
s:
	if w != 0 {
		ap = g
		P = w
		goto w
	}
	X = g
	goto b
u:
	al = 6
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	bI = base.B2i32(am == c)
	if am == c {
		X = al
		goto b
	}
	an = al
	ao = bI
	goto v
x:
	bK = *(*int32)(unsafe.Add(a, _consts[53]))
	x = bK
	goto y
z:
	bM = m.G1
	if bM == 2 {
		goto af
	}
	y = d
	Q = x
ag:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ah
	}
	ar = 0
ai:
	if base.B2i32(bT == 0)|base.B2i32(ar == 0) != 0 {
		goto aj
	}
	as = y
ak:
	b3 = m.G1
	if b3 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		h = c
		i = d
		j = x
		k = P
		l = 2
		goto a
	}
	z = au
	goto A
af:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	bS = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	y = bR
	Q = bS
	goto ag
am:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(at))) = y
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Q
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	au = 0
	goto d
ah:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ar = b0
	goto ai
aj:
	m.StepsLeft = b - 1
	b1 = Fn10723(m, y, Q, 2)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto am
	}
	as = b1
	goto ak
al:
	au = as
	goto d
B:
	n = P
	goto C
D:
	if n != 0 {
		f = z
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, _consts[53]))
	A = cg
	goto E
F:
	R = 0
	ci = m.G1
	if ci == 2 {
		goto an
	}
	C = d
	S = A
	T = R
	U = R
ao:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto ap
	}
	av = R
aq:
	if base.B2i32(cr == 0)|base.B2i32(av == 0) != 0 {
		goto ar
	}
	ax = C
as:
	cB = m.G1
	if cB == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		h = c
		i = d
		j = A
		k = n
		l = 3
		goto a
	}
	az = ay
	goto G
an:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	co = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = cn
	S = co
	T = cp
	U = cq
	goto ao
au:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = U
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	ay = 0
	goto e
ap:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	av = cy
	goto aq
ar:
	aw = 1
	m.StepsLeft = b - 1
	cz = Fn10948(m, C, S, T, U, aw)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aw {
		goto au
	}
	ax = cz
	goto as
at:
	ay = ax
	goto e
I:
	cN = *(*int32)(unsafe.Add(a, _consts[54]))
	E = cN
	goto J
K:
	cP = m.G1
	if cP == 2 {
		goto av
	}
	F = c
	V = E
aw:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto ax
	}
	aB = 0
ay:
	if base.B2i32(cW == 0)|base.B2i32(aB == 0) != 0 {
		goto az
	}
	aD = F
aA:
	c6 = m.G1
	if c6 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dg = m.G1
	if dg == 1 {
		h = c
		i = E
		j = f
		k = n
		l = 4
		goto a
	}
	o = aF
	goto L
av:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aA)))
	cV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	F = cU
	V = cV
	goto aw
aC:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = W
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = V
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	aF = 0
	goto f
ax:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aB = c3
	goto ay
az:
	W = 0
	aC = 1
	m.StepsLeft = b - 1
	c4 = Fn10792(m, F, V, W, aC, W)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == aC {
		goto aC
	}
	aD = c4
	goto aA
aB:
	aF = aD
	goto f
M:
	G = c
	goto N
O:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 5) != 0 {
		goto aD
	}
	aH = G
aE:
	dm = m.G1
	if dm != 0 {
		goto aF
	}
	aI = base.B2i32(aH == 0)
aG:
	aJ = aI
	goto P
aD:
	m.StepsLeft = b - 1
	dk = Fn5218(m, f, o)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		h = G
		i = o
		j = f
		k = n
		l = 5
		goto a
	}
	aH = dk
	goto aE
aF:
	aI = o
	goto aG
Q:
	aK = aG
	goto R
S:
	aL = f
	goto T
U:
	m.StepsLeft = b
	return X
}
func Fn5233(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bh, bi, bj, bk, bl, D, bm, bn, bo, bp, E, ay, az, aA, bq int32
	var br, bs, bt, bu, bv, bw, j, bx, by, aB, bz, bA, aC, h, F, c int32
	var X, bB, bC, aD, aE, aF, bD, Y, G, Z, aa, ab, bE, aG, bF, bG int32
	var bH, bI, bJ, aH, bK, bL, ac, H, bM, bN, bO, bP, bQ, bR, bS, aI int32
	var bT, bU, aJ, bV, aK, bW, bX, bY, bZ, b0, b1, b2, b3, aL, b4, b5 int32
	var b6, b7, b8, ad, e, aM, b9, ca, I, q, cb, cc, aN, cd, J, ce int32
	var K, k, cf, ae, cg, ch, ci, cj, ck, l, cl, cm, cn, co, cp, cq int32
	var i, L, af, N, aO, aP, cr, cs, ct, cu, cv, cw, cx, aQ, cy, cz int32
	var aR, O, d, cA, aS, aT, cB, aU, ag, ah, ai, cC, aV, cD, cE, aj int32
	var cF, cG, cH, ak, cI, cJ, cK, cL, cM, cN, cO, n, cP, cQ, cR, aW int32
	var cS, aX, cT, r, cU, al, cV, cW, cX, cY, cZ, P, c0, c1, c2, c3 int32
	var f, s, aY, aZ, c4, c5, c6, c7, c8, c9, da, o, db, dc, dd, t int32
	var Q, de, a0, df, dg, R, dh, di, p, dj, dk, a1, dl, g, dm, am int32
	var dn, an, a2, ao, do, dp, dq, ap, dr, aq, a3, ds, a4, S, dt, du int32
	var dv, dw, ar, dx, dy, dz, u, v, w, x, dA, dB, dC, dD, dE, dF int32
	var T, dG, dH, dI, a5, dJ, as, dK, a6, a7, a8, dL, dM, a9, ba, U int32
	var bb, dN, at, dO, dP, dQ, dR, dS, dT, au, dU, dV, dW, V, av, aw int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, bc, bd, d5, d6, be, d7, d8, d9 int32
	var ea, eb, ec, ed, ax, ee, ef, eg, bf, eh, bg, ei, y, z, A, B int32
	var ej, ek, el, em, en, eo, W, ep, eq, er int32
	C = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	E = l0
	ay = C
	az = C
	aA = C
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	j = C
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	h = E
	F = ay
	c = az
	X = aA
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	Z = h
	aa = F
	ab = X
p:
	bE = m.G1
	aG = 0
	if base.B2i32(bE == aG)|base.B2i32(j == aG) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	ad = Z
	e = aa
	aM = ab
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	I = ad
	q = aM
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	J = I
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	K = J
	k = q
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	aX = K
B:
	cT = m.G1
	if cT != 0 {
		goto C
	}
	r = c + 31
D:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	as = e
F:
	dK = m.G1
	if dK == 0 {
		ba = r
		U = as
		bb = k
		goto G
	}
	a6 = r
	a7 = as
	a8 = k
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	a9 = a7
J:
	ba = a6
	U = a9
	bb = a8
G:
	dN = m.G1
	if dN != 0 {
		goto K
	}
	at = c + 24
L:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	bg = U
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = bm
	ay = bp
	az = bn
	aA = bo
	goto j
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = B
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = A
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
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
	j = bw
	goto l
m:
	by = m.G0
	aB = by - 48
	m.G0 = aB
	bz = *(*int32)(unsafe.Add(a, _consts[36]))
	bA = 28757620
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
	if E != 0 {
		goto P
	}
	aC = 2
Q:
	h = aC
	F = bz
	c = aB
	X = bA
	goto n
P:
	aC = E
	goto Q
o:
	if F != 0 {
		ad = h
		e = F
		aM = X
		goto t
	}
	bC = base.B2i32(h == 2)
	if h == 2 {
		Y = h
		G = 25404859
		goto c
	}
	aD = h + 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aF = base.B2i32(aE&32 == 0)
	if aE&32 == 0 {
		Y = aF
		G = aD
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	Y = aF
	G = bD
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	Z = Y
	aa = G
	ab = bC
	goto p
q:
	bF = m.G1
	if bF == 2 {
		goto R
	}
	ac = 25342939
	H = c
S:
	bM = m.G1
	if bM == 2 {
		goto T
	}
	aI = 0
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
W:
	bV = m.G1
	aK = 0
	if base.B2i32(bV == aK)|base.B2i32(aI == aK) != 0 {
		goto X
	}
Y:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
aa:
	b7 = m.G1
	if b7 == 1 {
		y = Z
		z = aa
		A = ab
		B = 0
		goto a
	}
	goto r
R:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ac = bK
	H = bL
	goto S
ab:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ac
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = H
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto aa
T:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aI = bS
	goto U
V:
	bU = m.G0
	aJ = bU - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = H
	goto W
X:
	m.StepsLeft = b - 1
	Fn5127(m, ac, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	ca = *(*int32)(unsafe.Add(a, _consts[55]))
	I = ca
	q = c + 44
	goto v
w:
	m.StepsLeft = b - 1
	cc = Fn9464(m, I, e, q)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cd = m.G1
	if cd == aN {
		y = I
		z = e
		A = q
		B = aN
		goto a
	}
	J = cc
	goto x
y:
	if J != 0 {
		a6 = J
		a7 = e
		a8 = q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	K = c + 31
	k = c + 16
	goto z
A:
	ae = 0
	cg = m.G1
	if cg == 2 {
		goto ac
	}
	i = K
	L = 13
	af = 25294767
	N = k
	aO = ae
	aP = ae
ad:
	cr = m.G1
	if cr == 2 {
		goto ae
	}
	aQ = ae
af:
	cy = m.G1
	if cy == 0 {
		goto ag
	}
	O = aO
	d = aP
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
	ah = L
	ai = O
aj:
	cC = m.G1
	aV = 0
	if base.B2i32(cC == aV)|base.B2i32(aQ == aV) != 0 {
		goto ak
	}
	aj = ai
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
an:
	ak = aj
d:
	cI = m.G1
	if cI == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		y = K
		z = e
		A = k
		B = 2
		goto a
	}
	aX = aW
	goto B
ac:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	i = cl
	L = cm
	af = cn
	N = co
	aO = cq
	aP = cp
	goto ad
ap:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ai
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	aW = 0
	goto e
ae:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aQ = cx
	goto af
ag:
	cz = m.G0
	aR = cz - 32
	m.G0 = aR
	O = base.B2i32(i == 0)
	d = aR
	goto ah
ai:
	if O == 0 {
		goto aq
	}
	aT = O
ar:
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	cB = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4479
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aU
	if i != 0 {
		goto as
	}
	ag = aU
at:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	ah = d + 4
	ai = aT
	goto aj
aq:
	aS = -1
	if L <= 0 {
		ak = aS
		goto d
	}
	aT = aS
	goto ar
as:
	ag = L - 1
	goto at
ak:
	m.StepsLeft = b - 1
	cD = Fn9441(m, ah, af, N)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ap
	}
	aj = cD
	goto al
am:
	if i == 0 {
		ak = aj
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(cH)
	goto an
ao:
	m.G0 = d + 32
	aW = ak
	goto e
C:
	r = aX
	goto D
E:
	al = 0
	cV = m.G1
	if cV == 2 {
		goto au
	}
	f = e
	s = r
	aY = al
	aZ = al
av:
	c4 = m.G1
	if c4 == 2 {
		goto aw
	}
	o = al
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	t = aY
	Q = aZ
az:
	de = m.G1
	a0 = 0
	if base.B2i32(de == a0)|base.B2i32(o == a0) != 0 {
		goto aA
	}
	R = s
aB:
	dh = m.G1
	if dh == 0 {
		goto aC
	}
	p = Q
aD:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(o == 1) != 0 {
		goto aE
	}
	g = R
aF:
	dm = m.G1
	if dm != 0 {
		goto aG
	}
	am = base.B2i32(f != 26)
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	ao = am
aJ:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(o == 2) != 0 {
		goto aK
	}
	ap = ao
aL:
	dr = m.G1
	if dr == 0 {
		S = ap
		goto aM
	}
	aq = ap
f:
	a3 = 1
	ds = m.G1
	if ds != 0 {
		goto aN
	}
	a4 = f<<(uint(a3)%32) | a3
aO:
	S = a4
aM:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(o == 3) != 0 {
		goto aP
	}
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
	ar = S
aS:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(o == 4) != 0 {
		goto aT
	}
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dJ = m.G1
	if dJ == 1 {
		y = r
		z = e
		A = k
		B = 3
		goto a
	}
	as = a5
	goto F
au:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f = c0
	s = c3
	aY = c1
	aZ = c2
	goto av
b:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = x
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = w
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	a5 = 0
	goto g
aw:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	o = da
	goto ax
ay:
	dc = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	dd = Fn12754(m, s)
	a = m.M
	b = m.StepsLeft
	t = dc
	Q = dd
	goto az
aA:
	m.StepsLeft = b - 1
	df = Fn10027(m, s, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		u = s
		v = t
		w = Q
		x = 0
		goto b
	}
	R = df
	goto aB
aC:
	di = *(*int32)(unsafe.Add(a, _consts[52]))
	p = di
	goto aD
aE:
	m.StepsLeft = b - 1
	dk = Fn4454(m, t, R, p)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dl = m.G1
	if dl == a1 {
		u = R
		v = t
		w = p
		x = a1
		goto b
	}
	g = dk
	goto aF
aG:
	am = t
	goto aH
aI:
	if am != 0 {
		goto aW
	}
	an = 28513544
aX:
	*(*int32)(unsafe.Add(a, uint32(an))) = g
	aq = an
	goto f
aY:
	a2 = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		aq = a2
		goto f
	}
	ao = a2
	goto aJ
aW:
	if f != 6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = g
	an = 28513540
	goto aX
aK:
	m.StepsLeft = b - 1
	dp = Fn4257(m, f)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		u = g
		v = ao
		w = p
		x = 2
		goto b
	}
	ap = dp
	goto aL
aN:
	a4 = aq
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10817(m, g, 25226780, S)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		u = g
		v = S
		w = p
		x = 3
		goto b
	}
	goto aQ
aR:
	dw = *(*int32)(unsafe.Add(a, _consts[55]))
	ar = dw
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn9473(m, ar, f, g)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		u = g
		v = ar
		w = p
		x = 4
		goto b
	}
	goto aU
aV:
	a5 = g
	goto g
I:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a9 = dM
	goto J
K:
	at = ba
	goto L
M:
	dP = m.G1
	if dP == 2 {
		goto aZ
	}
	V = 1
	av = at
	aw = U
a0:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto a1
	}
	bc = 0
a2:
	if base.B2i32(dX == 0)|base.B2i32(bc == 0) != 0 {
		goto a3
	}
	be = V
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		y = at
		z = U
		A = bb
		B = 4
		goto a
	}
	bg = bf
	goto N
aZ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	dV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(au)+8))
	V = dU
	av = dV
	aw = dW
	goto a0
a6:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bd
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = V
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bf = 0
	goto h
a1:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bc = d4
	goto a2
a3:
	bd = 0
	m.StepsLeft = b - 1
	d5 = Fn7689(m, V, av, aw, bd)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a6
	}
	be = d5
	goto a4
a5:
	bf = be
	goto h
O:
	m.G0 = c + 48
	m.StepsLeft = b
	return bg
}
func Fn5306(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, G, H, ak, al, am, an, ao, ap, I, aq, ar, a4, a5, a6 int32
	var a7, a8, a9, ba, q, bb, bc, J, K, as, at, L, bd, N, O, be int32
	var bf, P, bg, au, r, s, bh, Q, bi, av, j, t, aw, bj, bk, ax int32
	var bl, c, R, k, g, S, T, U, V, bm, ay, u, bn, bo, bp, bq int32
	var br, W, bs, bt, bu, h, az, aA, bv, bw, bx, by, bz, bA, bB, aB int32
	var bC, bD, bE, aC, bF, X, Y, aD, bG, bH, Z, bI, aE, aF, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, aa, bS, bT, bU, bV, bW, bX, aG, bY int32
	var v, w, bZ, b0, b1, b2, x, y, b3, aH, b4, aI, aJ, b5, aK, b6 int32
	var b7, b8, b9, ca, l, cb, cc, cd, ce, cf, i, z, n, ab, aL, cg int32
	var ch, ci, cj, ck, cl, cm, A, cn, co, o, B, C, cp, aM, cq, cr int32
	var D, cs, ct, E, F, cu, aN, cv, cw, cx, cy, cz, cA, ac, ad, ae int32
	var cB, cC, cD, cE, cF, cG, p, cH, cI, cJ, cK, cL, af, ag, ah, ai int32
	var aj, cM, cN, cO, cP, cQ, cR, e, cS, cT, cU int32
	_ = bJ
	f = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	G = l0
	H = l1
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
	I = f
	aq = f
	ar = f
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	q = f
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	c = ak
	R = al
	k = am
	g = an
	S = ao
	T = ap
	U = aq
	V = ar
k:
	bm = m.G1
	ay = 0
	if base.B2i32(bm == ay)|base.B2i32(q == ay) != 0 {
		goto l
	}
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	v = T
	w = I
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	x = c
	y = k
q:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	aI = x
	aJ = y
t:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(q == 2) != 0 {
		goto u
	}
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 44
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	G = aT
	H = aU
	ak = aV
	al = a3
	am = aW
	an = aX
	ao = aY
	ap = aZ
	I = a0
	aq = a1
	ar = a2
	goto g
b:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aj
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = R
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 44
	m.StepsLeft = b
	return
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	q = ba
	goto i
j:
	bc = m.G0
	J = bc - 48
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = K
	as = K + 8
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	L = *(*int32)(unsafe.Add(a, uint32(at+16)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bd&2 == 0 {
		goto x
	}
	au = L
y:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(au-8)))
	if s == r {
		j = r
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	switch int32(uint32(bh)>>12)&31 - 2 {
	case 0:
		goto z
	default:
		j = r
	case 4:
		goto A
	}
a:
	t = j
B:
	aw = 12
	bj = *(*int32)(unsafe.Add(a, uint32(t+aw)))
	bk = *(*int32)(unsafe.Add(a, uint32(at+aw)))
	ax = t + 16
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	c = J
	R = bl
	k = t
	g = K
	S = bk
	T = ax
	U = as
	V = bj
	goto k
x:
	N = L
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N-8)))
	if O != 0 {
		goto D
	}
E:
	bf = *(*int32)(unsafe.Add(a, uint32(N-4)))
	P = bf & -4
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bg&2 == 0 {
		N = P
		goto C
	}
	au = P
	goto y
D:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if be&126976 == 24576 {
		j = O
		goto a
	}
	goto E
z:
	Q = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if Q == 0 {
		j = r
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bi&126976 == 24576 {
		goto F
	}
	av = 0
G:
	j = av
	goto a
A:
	t = s
	goto B
F:
	av = Q
	goto G
l:
	u = 0
	bn = m.G1
	if bn == 2 {
		goto H
	}
	h = g
	az = u
	aA = u
I:
	bv = m.G1
	if bv == 2 {
		goto J
	}
	aB = u
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	X = az
	Y = aA
	aD = u
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	Z = h
O:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(aB == aE) != 0 {
		goto P
	}
d:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
e:
	bV = m.G1
	if bV == 1 {
		af = c
		ag = k
		ah = T
		ai = I
		aj = 0
		goto b
	}
	goto m
H:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	bt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	h = bs
	az = bu
	aA = bt
	goto I
R:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	goto e
J:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aB = bB
	goto K
L:
	bD = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aC = h + 8
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = bF
	Y = aC
	aD = base.B2i32(bD&(bE^-1) == 0)
	goto M
N:
	if aD != 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h+28)))
	Z = bH
	goto O
P:
	aF = 0
	m.StepsLeft = b - 1
	bJ = Fn10111(m, Z, aF)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto R
	}
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 28
	goto e
n:
	bX = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aG+20))))
	v = aG
	w = base.B2i32(bY&64 == 0)
	goto o
p:
	if w != 0 {
		aI = c
		aJ = k
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2
	x = c + 4
	y = v + 16
	goto q
r:
	m.StepsLeft = b - 1
	Fn11539(m, x, y, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b4 = m.G1
	if b4 == aH {
		af = x
		ag = y
		ah = v
		ai = w
		aj = aH
		goto b
	}
	goto s
u:
	aK = 0
	b6 = m.G1
	if b6 == 2 {
		goto S
	}
	i = g
	z = 6
	n = G
	ab = H
	aL = aK
T:
	cg = m.G1
	if cg == 2 {
		goto U
	}
	A = aK
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	B = ab
	C = aL
X:
	cp = m.G1
	aM = 0
	if base.B2i32(cp == aM)|base.B2i32(A == aM) != 0 {
		goto Y
	}
	D = n
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	E = D
	F = B
ab:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(A == 1) != 0 {
		goto ac
	}
ad:
	cw = m.G1
	if cw == 0 {
		goto ae
	}
af:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(A == 2) != 0 {
		goto ag
	}
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
aj:
	cK = m.G1
	if cK == 1 {
		af = aI
		ag = aJ
		ah = v
		ai = w
		aj = 2
		goto b
	}
	goto v
S:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = cb
	z = cf
	n = cc
	ab = cd
	aL = ce
	goto T
c:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ae
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = C
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	goto aj
U:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	A = cm
	goto V
W:
	co = m.G0
	o = co - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	B = o + 8
	C = o
	goto X
Y:
	m.StepsLeft = b - 1
	cq = Fn5367(m, i, n, B)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ac = n
		ad = B
		ae = 0
		goto c
	}
	D = cq
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	ct = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = ct
	F = D
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5368(m, i, z, F, E)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cv = m.G1
	if cv == aN {
		ac = E
		ad = F
		ae = aN
		goto c
	}
	goto ad
ae:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(i+84))) = uint8(cx)
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5308(m, i, z)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ac = E
		ad = F
		ae = 2
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5324(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, au, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, b, X, Y int32
	var Z, k, e, aF, aG, aH, aI, aJ, aK, aL, p, aM, aN, aa, E, l int32
	var aO, F, aP, q, r, aQ, G, ab, H, aR, ac, I, aS, aT, aU, aV int32
	var aW, ad, aX, aY, ae, af, aZ, a0, a1, a2, a3, a4, a5, ag, a6, a7 int32
	var ah, a8, s, t, a9, ba, ai, u, bb, aj, bc, bd, ak, J, be, bf int32
	var bg, bh, bi, bj, bk, al, bl, bm, bn, am, bo, d, bp, bq, an, br int32
	var ao, h, v, bs, K, bt, w, n, o, bu, bv, ap, bw, x, bx, by int32
	var aq, i, y, z, A, ar, bz, as, L, N, O, P, B, bA, bB, bC int32
	var C, Q, bD, bE, bF, at, D, bG, R, S, T, U, V, W, bH, bI int32
	var bJ, bK, bL, bM, j, bN, bO, bP int32
	f = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	b = l0
	X = f
	Y = f
	Z = f
	k = f
	e = f
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	p = f
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	E = X
	l = Z
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	q = E
	r = Y
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	H = q
q:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(p == ac) != 0 {
		goto r
	}
	d = r
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	h = H
	v = k
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	w = d
	n = v
	o = e
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	x = w
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	aq = h
A:
	i = aq
	y = x
	z = n
	A = o
a:
	if i != 0 {
		goto B
	}
	ar = b + 16
C:
	bz = m.G1
	if bz != 0 {
		goto D
	}
	as = ar
E:
	L = i
	N = y
	O = z
	P = A
	B = as
d:
	bA = m.G1
	if bA == 0 {
		goto F
	}
	C = B
	Q = L
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
	at = C
I:
	D = at
b:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = az
	X = aE
	Y = aD
	Z = aA
	k = aB
	e = aC
	goto i
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = W
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	m.StepsLeft = c
	return 0
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	p = aL
	goto k
l:
	aN = m.G0
	aa = aN - 16
	m.G0 = aa
	E = base.B2i32(b == 0)
	l = aa
	goto m
n:
	if E != 0 {
		D = b
		goto b
	}
	if b&3 != 0 {
		D = b
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = base.B2i32(F&31 != 3)
	if F&31 != 3 {
		D = b
		goto b
	}
	q = base.B2i32(F&65536 == 0)
	r = aP
	goto o
p:
	if q == 0 {
		goto K
	}
	ab = q
L:
	L = ab
	N = r
	O = k
	P = e
	B = b + 16
	goto d
M:
	H = G
	goto q
K:
	G = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if G != 0 {
		goto M
	}
	ab = G
	goto L
r:
	I = 0
	aS = m.G1
	if aS == 2 {
		goto N
	}
	ae = I
	af = I
O:
	aZ = m.G1
	if aZ == 2 {
		goto P
	}
	ag = I
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	s = ae
	t = af
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
	u = s
U:
	bb = m.G1
	aj = 0
	if base.B2i32(bb == aj)|base.B2i32(ag == aj) != 0 {
		goto V
	}
	ak = u
W:
	J = ak
e:
	be = m.G1
	if be == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G1
	if bo == 1 {
		R = b
		S = H
		T = r
		U = k
		V = e
		W = 0
		goto c
	}
	d = am
	goto s
N:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = aX
	af = aY
	goto O
Y:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	am = 0
	goto f
P:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ag = a5
	goto Q
R:
	a7 = m.G0
	ah = a7 - 16
	m.G0 = ah
	a8 = *(*int32)(unsafe.Add(a, _consts[49]))
	s = a8
	t = ah
	goto S
T:
	if s == 0 {
		goto Z
	}
	ba = *(*int32)(unsafe.Add(a, _consts[50]))
	if ba == 0 {
		J = s
		goto e
	}
	m.StepsLeft = c - 1
	ai = Fn11174(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ai
	u = ai
	goto U
Z:
	J = 28502544
	goto e
V:
	m.StepsLeft = c - 1
	bc = Fn11228(m, u)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Y
	}
	ak = bc
	goto W
X:
	m.G0 = t + 16
	am = J
	goto f
t:
	if d == 0 {
		goto g
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bq != 0 {
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if an == 0 {
		L = an
		N = d
		O = k
		P = e
		B = b + 16
		goto d
	}
g:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ao = 0
	h = ao
	v = base.B2i32(br&1 == ao)
	goto u
v:
	if v != 0 {
		i = h
		y = d
		z = v
		A = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if K == 0 {
		i = h
		y = d
		z = K
		A = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bt
	n = K
	o = l + 12
	goto w
x:
	m.StepsLeft = c - 1
	bv = Fn9464(m, n, w, o)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bw = m.G1
	if bw == ap {
		R = b
		S = h
		T = w
		U = n
		V = o
		W = ap
		goto c
	}
	x = bv
	goto y
z:
	if x == 0 {
		i = h
		y = x
		z = n
		A = o
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = by
	goto A
B:
	ar = i
	goto C
D:
	as = b
	goto E
F:
	bB = *(*int32)(unsafe.Add(a, _consts[58]))
	bC = *(*int32)(unsafe.Add(a, uint32(B+44)))
	C = bC
	Q = bB
	goto G
H:
	m.StepsLeft = c - 1
	bE = Fn4459(m, C, Q)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		R = C
		S = Q
		T = N
		U = O
		V = P
		W = 2
		goto c
	}
	at = bE
	goto I
J:
	m.G0 = l + 16
	m.StepsLeft = c
	return D
}
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ba, bb, bc, bd, be, G, bf, bg, bh, bi, as, d, at, h, bj int32
	var bk, bl, bm, bn, bo, bp, f, bq, br, ae, g, af, bs, au, bt, bu int32
	var u, bv, av, bw, aw, bx, by, ag, bz, v, bA, ah, bB, bC, bD, bE int32
	var bF, w, bG, bH, bI, bJ, bK, H, ai, aj, ak, al, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, ax, ay, bT, bU, az, bV, bW, bX, bY, bZ, b0, b1 int32
	var x, b2, b3, b4, aA, aB, b5, am, b6, I, b7, an, b8, b9, ca, cb int32
	var cc, aC, cd, ce, J, aD, cf, cg, ch, ci, cj, ck, cl, aE, cm, aF int32
	var i, aG, cn, co, cp, aH, cq, cr, ao, cs, aI, ct, cu, cv, cw, cx int32
	var cy, cz, aJ, cA, cB, cC, aK, cD, aL, cE, cF, aM, K, L, cG, N int32
	var cH, cI, cJ, cK, cL, O, cM, cN, cO, cP, c, aN, aO, y, cQ, cR int32
	var cS, cT, cU, cV, cW, q, cX, cY, aP, aQ, P, ap, cZ, aR, aq, c0 int32
	var aS, c1, c2, e, c3, Q, c4, R, aT, aU, z, ar, c5, c6, aV, c7 int32
	var A, c8, c9, da, S, T, db, dc, dd, aW, j, r, s, t, de, df int32
	var dg, U, dh, di, dj, aX, dk, B, C, D, E, F, dl, dm, dn, do int32
	var dp, dq, V, dr, ds, dt, aY, du, k, dv, dw, aZ, dx, dy, W, dz int32
	var X, dA, a0, dB, dC, Y, dD, a1, dE, dF, dG, dH, dI, a2, dJ, dK int32
	var Z, a3, dL, dM, dN, dO, dP, dQ, dR, a4, dS, dT, aa, ab, dU, a5 int32
	var dV, dW, a6, dX, dY, dZ, d0, d1, d2, d3, a7, d4, d5, d6, a8, d7 int32
	var a9, d8, l, n, o, p, d9, ea, eb, ec, ed, ee, ac, ef, eg, eh int32
	ad = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	as = l0
	d = l1
	at = ad
	h = ad
k:
	bj = m.G1
	if bj == 2 {
		goto l
	}
	f = ad
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	g = as
	af = at
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	u = af
q:
	bv = m.G1
	if u != 0 {
		goto r
	}
	av = 1
s:
	if av != 0 {
		goto t
	}
	v = u
u:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	am = d
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	I = am
y:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	aL = I
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	aM = aL
C:
	K = aM
	L = v
D:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	k = K
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
H:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	W = L
J:
	dz = m.G1
	if dz != 0 {
		goto K
	}
	X = g + 8
L:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	Y = k
N:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	a9 = Y
P:
	d8 = m.G1
	if d8 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	as = bf
	d = bi
	at = bg
	h = bh
	goto k
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = p
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	m.StepsLeft = b
	return 0
l:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto m
n:
	br = m.G0
	ae = br - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d
	g = ae
	af = base.B2i32(d == 0)
	goto o
p:
	if af != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = base.B2i32(au&31 == 5)
	if au&31 == 5 {
		K = d
		L = bt
		goto D
	}
d:
	bu = *(*int32)(unsafe.Add(a, _consts[59]))
	u = bu
	goto q
r:
	av = bv
	goto s
t:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(f == aw) != 0 {
		goto R
	}
	ag = u
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
U:
	v = ag
	goto u
R:
	m.StepsLeft = b - 1
	bx = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		l = d
		n = u
		o = h
		p = 0
		goto a
	}
	ag = bx
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[59])) = ag
	goto U
v:
	ah = 0
	bB = m.G1
	if bB == 2 {
		goto V
	}
	H = d
	ai = v
	aj = ah
	ak = ah
	al = d
W:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto X
	}
	ax = ah
Y:
	if base.B2i32(bL == 0)|base.B2i32(ax == 0) != 0 {
		goto Z
	}
	az = H
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	b5 = m.G1
	if b5 == aB {
		l = d
		n = v
		o = h
		p = aB
		goto a
	}
	am = aA
	goto w
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	H = bG
	ai = bH
	aj = bI
	ak = bJ
	al = bK
	goto W
ac:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ay
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = al
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	aA = 0
	goto e
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ax = bS
	goto Y
Z:
	ay = 0
	m.StepsLeft = b - 1
	bT = Fn10930(m, H, ai, aj, ak, al, ay)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto ac
	}
	az = bT
	goto aa
ab:
	aA = az
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	I = g + 12
	goto y
z:
	an = 0
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	J = I
	aD = an
ae:
	cf = m.G1
	if cf == 2 {
		goto af
	}
	aE = an
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	i = aD
	aG = an
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
ak:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(aE == aH) != 0 {
		goto al
	}
	ao = i
am:
	cs = m.G1
	if cs == 0 {
		goto an
	}
ao:
	aI = ao
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cD = m.G1
	if cD == 1 {
		l = I
		n = v
		o = h
		p = 2
		goto a
	}
	aL = aK
	goto A
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aC)))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	J = cd
	aD = ce
	goto ae
ar:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = i
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aK = 0
	goto f
af:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aE = cl
	goto ag
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	i = aF
	aG = base.B2i32(aF == 0)
	goto ai
aj:
	if aG != 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if co&31 == 5 {
		aI = i
		goto ap
	}
g:
	goto ak
al:
	m.StepsLeft = b - 1
	cq = Fn7699(m, i, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ar
	}
	ao = cq
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	goto ao
aq:
	aK = aI
	goto f
B:
	cF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = cF
	goto C
E:
	N = 0
	cH = m.G1
	if cH == 2 {
		goto as
	}
	c = K
	aN = N
	aO = N
	y = N
at:
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	q = N
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	P = aN
	ap = aO
ax:
	cZ = m.G1
	if P != 0 {
		goto ay
	}
	aR = 1
az:
	aq = 0
	c0 = m.G1
	if base.B2i32(c0 == aq)|base.B2i32(q == aq) != 0 {
		goto aA
	}
	aS = aq
aB:
	if aS != 0 {
		goto aC
	}
	e = ap
aD:
	c3 = m.G1
	if c3 != 0 {
		goto aE
	}
	Q = base.B2i32(e&-3 == 0)
aF:
	c4 = m.G1
	if c4 == 0 {
		goto aG
	}
	z = Q
	ar = y
aH:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(q == 1) != 0 {
		goto aI
	}
	A = ar
aJ:
	c8 = m.G1
	if c8 == 0 {
		goto aK
	}
	S = z
	T = e
aL:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 2) != 0 {
		goto aM
	}
	aW = c
aN:
	j = aW
	r = S
	s = T
	t = A
c:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(q == 3) != 0 {
		goto aO
	}
	U = j
aP:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 4) != 0 {
		goto aQ
	}
	aX = U
aR:
	dk = m.G1
	if dk == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	du = m.G1
	if du == 1 {
		l = K
		n = L
		o = h
		p = 3
		goto a
	}
	k = aY
	goto F
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	cN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = cM
	aN = cP
	aO = cO
	y = cN
	goto at
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = F
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(V))) = B
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	aY = 0
	goto h
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	q = cW
	goto av
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 127
	aQ = int32(uint32(cY)>>22) & aP
	P = base.B2i32(aQ != aP)
	ap = aQ
	goto ax
ay:
	aR = cZ
	goto az
aA:
	aS = aR
	goto aB
aC:
	m.StepsLeft = b - 1
	c1 = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		B = c
		C = P
		D = ap
		E = y
		F = 0
		goto b
	}
	e = c1
	goto aD
aE:
	Q = P
	goto aF
aG:
	if Q != 0 {
		j = c
		r = Q
		s = e
		t = y
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if R == e {
		j = c
		r = R
		s = e
		t = y
		goto c
	}
	m.StepsLeft = b - 1
	aT = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	aU = base.B2i32(aT == 0)
	if aT == 0 {
		j = c
		r = R
		s = e
		t = aU
		goto c
	}
	z = R
	ar = aU
	goto aH
aI:
	m.StepsLeft = b - 1
	c6 = Fn9575(m, c)
	a = m.M
	b = m.StepsLeft
	aV = 1
	c7 = m.G1
	if c7 == aV {
		B = c
		C = z
		D = e
		E = ar
		F = aV
		goto b
	}
	A = c6
	goto aJ
aK:
	if A != 0 {
		j = c
		r = z
		s = e
		t = A
		goto c
	}
	m.StepsLeft = b - 1
	c9 = Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	da = Fn4630(m, z)
	a = m.M
	b = m.StepsLeft
	S = da
	T = c9
	goto aL
aM:
	m.StepsLeft = b - 1
	dc = Fn9600(m, c, T, S)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		B = c
		C = S
		D = T
		E = A
		F = 2
		goto b
	}
	aW = dc
	goto aN
aO:
	m.StepsLeft = b - 1
	df = Fn5461(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		B = j
		C = r
		D = s
		E = t
		F = 3
		goto b
	}
	U = df
	goto aP
aQ:
	m.StepsLeft = b - 1
	di = Fn9608(m, U)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		B = U
		C = r
		D = s
		E = t
		F = 4
		goto b
	}
	aX = di
	goto aR
aS:
	aY = aX
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	goto H
I:
	aZ = 1
	m.StepsLeft = b - 1
	dx = Fn5495(m, k, aZ)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aZ {
		l = k
		n = L
		o = h
		p = 4
		goto a
	}
	W = dx
	goto J
K:
	X = h
	goto L
M:
	a0 = 1
	m.StepsLeft = b - 1
	dB = Fn5553(m, a0, X, k)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == a0 {
		l = k
		n = W
		o = X
		p = 5
		goto a
	}
	Y = dB
	goto N
O:
	a1 = 0
	dE = m.G1
	if dE == 2 {
		goto aT
	}
	Z = Y
	a3 = a1
aU:
	dL = m.G1
	if dL == 2 {
		goto aV
	}
	a4 = a1
aW:
	dS = m.G1
	if dS == 0 {
		goto aX
	}
	ab = a3
aY:
	dU = m.G1
	a5 = 0
	if base.B2i32(dU == a5)|base.B2i32(a4 == a5) != 0 {
		goto aZ
	}
	a6 = Z
a0:
	dX = m.G1
	if dX == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		l = Y
		n = W
		o = X
		p = 6
		goto a
	}
	a9 = a8
	goto P
aT:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 8
	dI = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	dK = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Z = dJ
	a3 = dK
	goto aU
a2:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ab
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	a8 = 0
	goto i
aV:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	a4 = dR
	goto aW
aX:
	dT = m.G0
	aa = dT - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	ab = aa
	goto aY
aZ:
	m.StepsLeft = b - 1
	dV = Fn4028(m, 2, ab)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a2
	}
	a6 = dV
	goto a0
a1:
	m.G0 = ab + 16
	a8 = a6
	goto i
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return a9
}
func Fn5615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bm, bn, bo, bp, bq, I, br, bs, bt, bu, d, ak, aG, aH, bv int32
	var bw, bx, by, bz, bA, bB, g, bC, bD, al, e, J, bE, bF, bG, s int32
	var bH, aI, bI, aJ, bJ, bK, am, bL, t, bM, an, bN, bO, bP, bQ, bR int32
	var u, bS, bT, bU, bV, bW, K, ao, ap, aq, ar, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, aK, aL, b5, b6, aM, b7, b8, b9, ca, cb, cc, cd, v int32
	var ce, cf, cg, aN, aO, ch, as, ci, L, cj, at, ck, cl, cm, cn, co int32
	var aP, cp, cq, N, aQ, cr, cs, ct, cu, cv, cw, cx, aR, cy, aS, h int32
	var aT, cz, cA, cB, aU, cC, cD, au, cE, aV, cF, cG, cH, cI, cJ, cK int32
	var cL, aW, cM, cN, cO, aX, cP, aY, cQ, cR, aZ, O, P, cS, Q, cT int32
	var cU, cV, cW, cX, R, cY, cZ, c0, c1, c, a0, a1, w, c2, c3, c4 int32
	var c5, c6, c7, c8, k, c9, da, a2, a3, S, av, db, a4, aw, dc, a5 int32
	var dd, de, f, df, T, dg, U, a6, a7, x, ax, dh, di, a8, dj, y int32
	var dk, dl, dm, V, W, dn, do, dp, a9, i, l, n, o, dq, dr, ds int32
	var X, dt, du, dv, ba, dw, z, A, B, C, D, dx, dy, dz, dA, dB int32
	var dC, Y, dD, dE, dF, bb, dG, ay, dH, az, Z, dI, aa, dJ, dK, dL int32
	var dM, dN, aA, dO, dP, dQ, E, bc, bd, dR, dS, dT, dU, dV, dW, dX int32
	var F, dY, dZ, be, bf, j, bg, G, d0, d1, d2, bh, d3, d4, aB, d5 int32
	var ab, d6, H, d7, d8, bi, d9, ac, ea, bj, eb, ad, ec, ed, ee, aC int32
	var ef, aD, eg, eh, ei, ae, af, ag, ej, ek, el, em, en, eo, aE, ep int32
	var eq, er, bk, es, aF, et, ah, eu, ev, ew, bl, ex, p, q, r, ey int32
	var ez, eA, eB, eC, eD, ai, eE, eF, eG int32
	aj = 0
	bm = m.G1
	if bm == 2 {
		goto l
	}
	d = l0
	ak = l1
	aG = aj
	aH = aj
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aj
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	e = aG
	J = aH
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = J
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	as = d
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	L = as
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aY = L
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aZ = aY
E:
	O = aZ
	P = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ay = O
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Z = ay
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aF = Z
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ah = aF
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bl = ah
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = br
	ak = bu
	aG = bs
	aH = bt
	goto m
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = r
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = q
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	m.StepsLeft = b
	return 0
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	g = bB
	goto o
p:
	bD = m.G0
	al = bD - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d
	e = al
	J = base.B2i32(d == 0)
	goto q
r:
	if J != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 == 5 {
		O = d
		P = J
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[59]))
	s = bG
	goto s
t:
	aI = bH
	goto u
v:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(g == aJ) != 0 {
		goto R
	}
	am = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = am
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = d
		q = s
		r = 0
		goto a
	}
	am = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[59])) = am
	goto U
x:
	an = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	K = d
	ao = t
	ap = an
	aq = an
	ar = d
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aK = an
Y:
	if base.B2i32(bX == 0)|base.B2i32(aK == 0) != 0 {
		goto Z
	}
	aM = K
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = 1
	ch = m.G1
	if ch == aO {
		p = d
		q = t
		r = aO
		goto a
	}
	as = aN
	goto y
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	K = bS
	ao = bT
	ap = bU
	aq = bV
	ar = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aL
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ar
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aN = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aK = b4
	goto Y
Z:
	aL = 0
	m.StepsLeft = b - 1
	b5 = Fn10930(m, K, ao, ap, aq, ar, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aM = b5
	goto aa
ab:
	aN = aM
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	L = e + 4
	goto A
B:
	at = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	N = L
	aQ = at
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aR = at
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aQ
	aT = at
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(aR == aU) != 0 {
		goto al
	}
	au = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aV = au
ap:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = m.G1
	if cP == 1 {
		p = L
		q = t
		r = 2
		goto a
	}
	aY = aX
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	N = cp
	aQ = cq
	goto ae
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aX = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aR = cx
	goto ag
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	h = aS
	aT = base.B2i32(aS == 0)
	goto ai
aj:
	if aT != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aV = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn7699(m, h, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	au = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	goto ao
aq:
	aX = aV
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = cR
	goto E
G:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	c = O
	a0 = Q
	a1 = Q
	w = Q
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = Q
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	S = a0
	av = a1
ax:
	db = m.G1
	if S != 0 {
		goto ay
	}
	a4 = 1
az:
	aw = 0
	dc = m.G1
	if base.B2i32(dc == aw)|base.B2i32(k == aw) != 0 {
		goto aA
	}
	a5 = aw
aB:
	if a5 != 0 {
		goto aC
	}
	f = av
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	T = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = T
	ax = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = ax
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	V = x
	W = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a9 = c
aN:
	i = a9
	l = V
	n = W
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	X = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	ba = X
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		p = O
		q = P
		r = 3
		goto a
	}
	ay = bb
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = cY
	a0 = c1
	a1 = c0
	w = cZ
	goto at
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	bb = 0
	goto i
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	k = c8
	goto av
aw:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 127
	a3 = int32(uint32(da)>>22) & a2
	S = base.B2i32(a3 != a2)
	av = a3
	goto ax
ay:
	a4 = db
	goto az
aA:
	a5 = a4
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = c
		A = S
		B = av
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	T = S
	goto aF
aG:
	if T != 0 {
		i = c
		l = T
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if U == f {
		i = c
		l = U
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	a7 = base.B2i32(a6 == 0)
	if a6 == 0 {
		i = c
		l = U
		n = f
		o = a7
		goto c
	}
	x = U
	ax = a7
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn9575(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dj = m.G1
	if dj == a8 {
		z = c
		A = x
		B = f
		C = ax
		D = a8
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = c
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn4630(m, x)
	a = m.M
	b = m.StepsLeft
	V = dm
	W = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn9600(m, c, W, V)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = c
		A = V
		B = W
		C = y
		D = 2
		goto b
	}
	a9 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn5461(m, i)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = i
		A = l
		B = n
		C = o
		D = 3
		goto b
	}
	X = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn9608(m, X)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = X
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	ba = du
	goto aR
aS:
	bb = ba
	goto i
I:
	az = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	Z = az
	goto J
K:
	aa = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Z
	bc = aa
	bd = aa
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = aa
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = bc
	bg = aa
	G = bd
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bh = 0
	if base.B2i32(d2 == bh)|base.B2i32(F == bh) != 0 {
		goto a1
	}
	aB = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	ab = aB
a5:
	d6 = m.G1
	if d6 != 0 {
		goto a6
	}
	H = G + 12
a7:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(F == 1) != 0 {
		goto a8
	}
	ac = ab
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ad = ac
bb:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(F == 2) != 0 {
		goto bc
	}
bd:
	ee = m.G1
	if ee == 0 {
		goto be
	}
	aC = ad
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	aD = aC
bh:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(F == 3) != 0 {
		goto bi
	}
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	es = m.G1
	if es == 1 {
		p = Z
		q = P
		r = 4
		goto a
	}
	aF = bk
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	E = dO
	bc = dP
	bd = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ag
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ae
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bk = 0
	goto j
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	F = dX
	goto aW
aX:
	dZ = m.G0
	be = dZ - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bf
	bg = base.B2i32(bf == 0)
	G = be
	goto aY
aZ:
	if bg != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		ab = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn7699(m, j, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ae = E
		af = j
		ag = 0
		goto d
	}
	aB = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn9659(m, ab, H)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d9 = m.G1
	if d9 == bi {
		ae = H
		af = ab
		ag = bi
		goto d
	}
	ac = d8
	goto a9
ba:
	if ac != 0 {
		aC = ac
		goto bf
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		aD = bj
		goto bh
	}
	ad = bj
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5099(m, ad, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ae = H
		af = ad
		ag = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bk = aC
	goto j
bi:
	m.StepsLeft = b - 1
	Fn5099(m, aD, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ae = H
		af = aD
		ag = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	ah = e + 4
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn10232(m, 2827, ah, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ah
		q = P
		r = 5
		goto a
	}
	bl = ev
	goto P
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return bl
}
func Fn5616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bm, bn, bo, bp, bq, I, br, bs, bt, bu, d, ak, aG, aH, bv int32
	var bw, bx, by, bz, bA, bB, g, bC, bD, al, e, J, bE, bF, bG, s int32
	var bH, aI, bI, aJ, bJ, bK, am, bL, t, bM, an, bN, bO, bP, bQ, bR int32
	var u, bS, bT, bU, bV, bW, K, ao, ap, aq, ar, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, aK, aL, b5, b6, aM, b7, b8, b9, ca, cb, cc, cd, v int32
	var ce, cf, cg, aN, aO, ch, as, ci, L, cj, at, ck, cl, cm, cn, co int32
	var aP, cp, cq, N, aQ, cr, cs, ct, cu, cv, cw, cx, aR, cy, aS, h int32
	var aT, cz, cA, cB, aU, cC, cD, au, cE, aV, cF, cG, cH, cI, cJ, cK int32
	var cL, aW, cM, cN, cO, aX, cP, aY, cQ, cR, aZ, O, P, cS, Q, cT int32
	var cU, cV, cW, cX, R, cY, cZ, c0, c1, c, a0, a1, w, c2, c3, c4 int32
	var c5, c6, c7, c8, k, c9, da, a2, a3, S, av, db, a4, aw, dc, a5 int32
	var dd, de, f, df, T, dg, U, a6, a7, x, ax, dh, di, a8, dj, y int32
	var dk, dl, dm, V, W, dn, do, dp, a9, i, l, n, o, dq, dr, ds int32
	var X, dt, du, dv, ba, dw, z, A, B, C, D, dx, dy, dz, dA, dB int32
	var dC, Y, dD, dE, dF, bb, dG, ay, dH, az, Z, dI, aa, dJ, dK, dL int32
	var dM, dN, aA, dO, dP, dQ, E, bc, bd, dR, dS, dT, dU, dV, dW, dX int32
	var F, dY, dZ, be, bf, j, bg, G, d0, d1, d2, bh, d3, d4, aB, d5 int32
	var ab, d6, H, d7, d8, bi, d9, ac, ea, bj, eb, ad, ec, ed, ee, aC int32
	var ef, aD, eg, eh, ei, ae, af, ag, ej, ek, el, em, en, eo, aE, ep int32
	var eq, er, bk, es, aF, et, ah, eu, ev, ew, bl, ex, p, q, r, ey int32
	var ez, eA, eB, eC, eD, ai, eE, eF, eG int32
	aj = 0
	bm = m.G1
	if bm == 2 {
		goto l
	}
	d = l0
	ak = l1
	aG = aj
	aH = aj
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aj
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	e = aG
	J = aH
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = J
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	as = d
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	L = as
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aY = L
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aZ = aY
E:
	O = aZ
	P = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ay = O
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Z = ay
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aF = Z
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ah = aF
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bl = ah
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = br
	ak = bu
	aG = bs
	aH = bt
	goto m
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = r
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = q
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	m.StepsLeft = b
	return 0
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	g = bB
	goto o
p:
	bD = m.G0
	al = bD - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d
	e = al
	J = base.B2i32(d == 0)
	goto q
r:
	if J != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 == 5 {
		O = d
		P = J
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[59]))
	s = bG
	goto s
t:
	aI = bH
	goto u
v:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(g == aJ) != 0 {
		goto R
	}
	am = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = am
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = d
		q = s
		r = 0
		goto a
	}
	am = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[59])) = am
	goto U
x:
	an = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	K = d
	ao = t
	ap = an
	aq = an
	ar = d
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aK = an
Y:
	if base.B2i32(bX == 0)|base.B2i32(aK == 0) != 0 {
		goto Z
	}
	aM = K
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = 1
	ch = m.G1
	if ch == aO {
		p = d
		q = t
		r = aO
		goto a
	}
	as = aN
	goto y
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	K = bS
	ao = bT
	ap = bU
	aq = bV
	ar = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aL
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ar
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aN = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aK = b4
	goto Y
Z:
	aL = 0
	m.StepsLeft = b - 1
	b5 = Fn10930(m, K, ao, ap, aq, ar, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aM = b5
	goto aa
ab:
	aN = aM
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	L = e + 4
	goto A
B:
	at = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	N = L
	aQ = at
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aR = at
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aQ
	aT = at
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(aR == aU) != 0 {
		goto al
	}
	au = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aV = au
ap:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = m.G1
	if cP == 1 {
		p = L
		q = t
		r = 2
		goto a
	}
	aY = aX
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	N = cp
	aQ = cq
	goto ae
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aX = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aR = cx
	goto ag
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	h = aS
	aT = base.B2i32(aS == 0)
	goto ai
aj:
	if aT != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aV = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn7699(m, h, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	au = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	goto ao
aq:
	aX = aV
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = cR
	goto E
G:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	c = O
	a0 = Q
	a1 = Q
	w = Q
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = Q
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	S = a0
	av = a1
ax:
	db = m.G1
	if S != 0 {
		goto ay
	}
	a4 = 1
az:
	aw = 0
	dc = m.G1
	if base.B2i32(dc == aw)|base.B2i32(k == aw) != 0 {
		goto aA
	}
	a5 = aw
aB:
	if a5 != 0 {
		goto aC
	}
	f = av
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	T = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = T
	ax = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = ax
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	V = x
	W = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a9 = c
aN:
	i = a9
	l = V
	n = W
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	X = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	ba = X
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		p = O
		q = P
		r = 3
		goto a
	}
	ay = bb
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = cY
	a0 = c1
	a1 = c0
	w = cZ
	goto at
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	bb = 0
	goto i
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	k = c8
	goto av
aw:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 127
	a3 = int32(uint32(da)>>22) & a2
	S = base.B2i32(a3 != a2)
	av = a3
	goto ax
ay:
	a4 = db
	goto az
aA:
	a5 = a4
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = c
		A = S
		B = av
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	T = S
	goto aF
aG:
	if T != 0 {
		i = c
		l = T
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if U == f {
		i = c
		l = U
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	a7 = base.B2i32(a6 == 0)
	if a6 == 0 {
		i = c
		l = U
		n = f
		o = a7
		goto c
	}
	x = U
	ax = a7
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn9575(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dj = m.G1
	if dj == a8 {
		z = c
		A = x
		B = f
		C = ax
		D = a8
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = c
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn4630(m, x)
	a = m.M
	b = m.StepsLeft
	V = dm
	W = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn9600(m, c, W, V)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = c
		A = V
		B = W
		C = y
		D = 2
		goto b
	}
	a9 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn5461(m, i)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = i
		A = l
		B = n
		C = o
		D = 3
		goto b
	}
	X = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn9608(m, X)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = X
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	ba = du
	goto aR
aS:
	bb = ba
	goto i
I:
	az = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	Z = az
	goto J
K:
	aa = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Z
	bc = aa
	bd = aa
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = aa
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = bc
	bg = aa
	G = bd
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bh = 0
	if base.B2i32(d2 == bh)|base.B2i32(F == bh) != 0 {
		goto a1
	}
	aB = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	ab = aB
a5:
	d6 = m.G1
	if d6 != 0 {
		goto a6
	}
	H = G + 12
a7:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(F == 1) != 0 {
		goto a8
	}
	ac = ab
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ad = ac
bb:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(F == 2) != 0 {
		goto bc
	}
bd:
	ee = m.G1
	if ee == 0 {
		goto be
	}
	aC = ad
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	aD = aC
bh:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(F == 3) != 0 {
		goto bi
	}
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	es = m.G1
	if es == 1 {
		p = Z
		q = P
		r = 4
		goto a
	}
	aF = bk
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	E = dO
	bc = dP
	bd = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ag
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ae
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bk = 0
	goto j
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	F = dX
	goto aW
aX:
	dZ = m.G0
	be = dZ - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bf
	bg = base.B2i32(bf == 0)
	G = be
	goto aY
aZ:
	if bg != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		ab = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn7699(m, j, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ae = E
		af = j
		ag = 0
		goto d
	}
	aB = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn9659(m, ab, H)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d9 = m.G1
	if d9 == bi {
		ae = H
		af = ab
		ag = bi
		goto d
	}
	ac = d8
	goto a9
ba:
	if ac != 0 {
		aC = ac
		goto bf
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		aD = bj
		goto bh
	}
	ad = bj
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5099(m, ad, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ae = H
		af = ad
		ag = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bk = aC
	goto j
bi:
	m.StepsLeft = b - 1
	Fn5099(m, aD, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ae = H
		af = aD
		ag = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	ah = e + 4
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn10232(m, 2828, ah, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ah
		q = P
		r = 5
		goto a
	}
	bl = ev
	goto P
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return bl
}
func Fn5787(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Y, Z, aa, ab, ac, ad, ae, k, af, ag, l, x, y, n, z int32
	var A, ah, f, B, ai, c, g, C, d, o, aj, ak, D, al, p, q int32
	var am, r, E, an, h, ao, ap, F, aq, s, t, ar, u, G, H, as int32
	var I, J, at, au, av, aw, ax, K, ay, az, v, i, aA, aB, aC, aD int32
	var aE, aF, aG, L, aH, aI, N, aJ, O, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, P, aS, aT, aU, aV, aW, aX, Q, aY, aZ, a0, a1, a2, R, a3 int32
	var a4, w, j, a5, a6, a7, a8, a9, ba, bb, S, bc, bd, T, be, U int32
	var bf, bg, bh, bi, bj, bk, bl, bm, V, bn, bo, bp, W, bq, br, X int32
	var bs, bt, bu, bv, bw int32
	e = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	k = e
e:
	af = m.G1
	if af == 0 {
		goto f
	}
	c = e
	g = e
	C = e
	d = e
	o = e
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
i:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(k == I) != 0 {
		goto j
	}
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
m:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	m.StepsLeft = b
	return
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = X
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = ae
	goto e
f:
	ag = m.G0
	l = ag - 16
	m.G0 = l
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	if y != 0 {
		f = y
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	if n == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if A != 0 {
		f = A
		goto b
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(x+32)))
	f = ah
b:
	B = *(*int32)(unsafe.Add(a, uint32(f+144)))
	ai = *(*int32)(unsafe.Add(a, uint32(f+148)))
	c = f
	g = B
	C = base.B2i32(B == ai)
	d = x
	o = l
	goto g
h:
	if C == 0 {
		goto q
	}
	D = c + 140
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if g != 0 {
		goto r
	}
	p = 64
s:
	m.StepsLeft = b - 1
	q = Fn12773(m, al, p<<2)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+148))) = p
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	am = *(*int32)(unsafe.Add(a, uint32(c+144)))
	r = am
	E = q
t:
	*(*int32)(unsafe.Add(a, uint32(c+144))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(E+r<<2))) = l0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if an == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l0
	m.G0 = o + 16
	m.StepsLeft = b
	return
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c+140)))
	r = g
	E = ak
	goto t
r:
	p = g << 1
	goto s
u:
	h = *(*int32)(unsafe.Add(a, uint32(d+600)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+604)))
	if h != ao {
		goto w
	}
	F = d + 596
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if h != 0 {
		goto x
	}
	s = 16
y:
	m.StepsLeft = b - 1
	t = Fn12773(m, aq, s<<2)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d+604))) = s
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	ar = *(*int32)(unsafe.Add(a, uint32(d+600)))
	u = ar
	G = t
z:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d+600))) = u + H
	*(*uint8)(unsafe.Add(a, uint32(c+152))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(G+u<<2))) = c
	goto v
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+596)))
	u = h
	G = ap
	goto z
x:
	s = h << 1
	goto y
j:
	J = 0
	at = m.G1
	if at == 2 {
		goto A
	}
	v = 25167544
	i = J
B:
	aA = m.G1
	if aA == 2 {
		goto C
	}
	L = J
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
F:
	aJ = m.G1
	O = 0
	if base.B2i32(aJ == O)|base.B2i32(L == O) != 0 {
		goto G
	}
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
J:
	aV = m.G1
	if aV == 1 {
		X = 0
		goto a
	}
	goto k
A:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	az = *(*int32)(unsafe.Add(a, uint32(K)+4))
	v = ay
	i = az
	goto B
K:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	goto J
C:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	L = aG
	goto D
E:
	aI = m.G0
	N = aI - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = i
	goto F
G:
	m.StepsLeft = b - 1
	Fn5127(m, v, i)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto K
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Q = 0
	aY = m.G1
	if aY == 2 {
		goto L
	}
	w = 25167776
	j = Q
M:
	a5 = m.G1
	if a5 == 2 {
		goto N
	}
	S = Q
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
Q:
	be = m.G1
	U = 0
	if base.B2i32(be == U)|base.B2i32(S == U) != 0 {
		goto R
	}
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
U:
	W = 1
	bq = m.G1
	if bq == W {
		X = W
		goto a
	}
	goto o
L:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	w = a3
	j = a4
	goto M
V:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	goto U
N:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = bb
	goto O
P:
	bd = m.G0
	T = bd - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = j
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5127(m, w, j)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto V
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5934(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a1, a2, a3, a4, a5, f, a6, a7, a8, c, V, W, a9, ba, bb int32
	var bc, bd, be, bf, z, bg, bh, X, bi, o, g, bj, A, bk, Y, Z int32
	var B, bl, aa, bm, bn, bo, bp, bq, ab, br, d, bs, bt, bu, bv, bw int32
	var bx, by, ac, bz, ad, bA, bB, ae, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, af, bN, bO, bP, p, bQ, q, bR, bS, bT, ag, ah, r int32
	var bU, C, ai, aj, bV, bW, D, bX, E, ak, F, al, bY, G, bZ, b0 int32
	var b1, b2, b3, am, b4, b5, an, ao, b6, b7, b8, b9, ca, cb, cc, H int32
	var cd, ce, I, s, e, cf, ap, cg, ch, J, ci, K, cj, L, ck, aq int32
	var cl, cm, ar, as, cn, co, cp, cq, cr, cs, at, ct, cu, cv, au, cw int32
	var cx, cy, av, aw, ax, cz, cA, cB, cC, cD, cE, h, cF, cG, cH int32
	var N, cI, cJ, cK, O, P, i, ay, az, j, k, cL, Q, cM, R, aA int64
	var aB, aC, t, u, l, cN, aD, aE, aF, aG, n, v, w, aH, aI, aJ int64
	var aK, aL, aM, S, cO, cP, T, x, cQ, aN, cR, aO, cS, aP, aQ, aR int64
	var aS, aT, U, aU, aV, aW, aX, aY, aZ, a0 int64
	y = 0
	N = 0
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	c = l0
	V = y
	O = N
	P = N
	i = N
	W = y
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	z = y
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	o = V
	g = W
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	A = o
	j = O
	k = P
o:
	bk = m.G1
	if bk|A == 0 {
		goto p
	}
	B = A
q:
	bl = m.G1
	aa = 0
	if base.B2i32(bl == aa)|base.B2i32(z == aa) != 0 {
		goto r
	}
	q = B
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	ah = q
	aE = j
	aF = k
	aG = i
u:
	r = ah
	n = aE
	v = aF
	w = aG
b:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	ai = r
	aJ = n
	aK = v
w:
	aj = ai
	aL = aJ
	aM = aK
	S = w
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	D = aj
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	F = c
	al = D
	T = aL
	x = aM
B:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(z == 1) != 0 {
		goto C
	}
	U = S
D:
	cx = m.G1
	if cx == 0 {
		goto E
	}
c:
	cy = m.G1
	if cy == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 36
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cK = *(*int64)(unsafe.Add(a, uint32(f)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = a6
	V = a8
	O = cI
	P = cJ
	i = cK
	W = a7
	goto i
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ax
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aw
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = a0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 36
	m.StepsLeft = b
	return
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	z = bf
	goto k
l:
	bh = m.G0
	X = bh - 32
	m.G0 = X
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	o = base.B2i32(bi&64 == 0)
	g = X
	goto m
n:
	if o != 0 {
		aj = o
		aL = O
		aM = P
		S = i
		goto x
	}
	ay = 0
	az = *(*int64)(unsafe.Add(a, uint32(c+728)))
	A = base.B2i32(ay < az)
	j = ay
	k = az
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c+736)))
	Z = base.B2i32(Y <= 0)
	if Y <= 0 {
		r = Z
		n = j
		v = k
		w = i
		goto b
	}
	B = Z
	goto q
r:
	bm = m.G1
	if bm == 2 {
		goto H
	}
	d = g
	Q = 0
I:
	bs = m.G1
	if bs == 2 {
		goto J
	}
	ac = 0
K:
	bz = m.G1
	if bz != 0 {
		goto L
	}
	ad = 0
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
O:
	bB = m.G1
	ae = 0
	if base.B2i32(bB == ae)|base.B2i32(ac == ae) != 0 {
		goto P
	}
	R = Q
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
S:
	bF = m.G1
	if bF == 0 {
		goto T
	}
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bQ = m.G1
	if bQ == 1 {
		av = c
		aw = B
		aY = j
		aZ = k
		a0 = i
		ax = 0
		goto d
	}
	q = p
	goto s
H:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	cL = *(*int64)(unsafe.Add(a, uint32(ab)+4))
	d = br
	Q = cL
	goto I
W:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = Q
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	p = 0
	goto a
J:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ac = by
	goto K
L:
	ad = 1
	goto M
N:
	switch ad {
	case 0:
	case 1:
		goto S
	default:
		goto U
	}
	goto O
P:
	m.StepsLeft = b - 1
	cM = Fn12469(m)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto W
	}
	R = cM
	goto Q
R:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA
	aB = 1000000000
	aC = base.I64_div_u_s(R, aB)
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	bE = base.I32_div_u_s(base.I32_wrap_i64(R-aC*aB), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(bE)
	p = 0
	goto a
T:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	p = 0
	goto a
V:
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	p = -1
	goto a
t:
	if q != 0 {
		r = q
		n = j
		v = k
		w = i
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(g)))
	l = *(*int64)(unsafe.Add(a, uint32(c+728)))
	bS = base.B2i32(u < l)
	if u < l {
		r = bS
		n = j
		v = u
		w = l
		goto b
	}
	cN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(c+736)))
	ag = base.I32_wrap_i64(cN)*1000 - bT
	aD = base.I64_extend_i32_s(ag)
	ah = ag
	aE = (u-l)*1000000000 + aD
	aF = aD
	aG = l
	goto u
v:
	C = c + 720
	aH = *(*int64)(unsafe.Add(a, uint32(C)))
	aI = aH + n
	*(*int64)(unsafe.Add(a, uint32(C))) = aI
	ai = C
	aJ = aI
	aK = aH
	goto w
y:
	bW = *(*int32)(unsafe.Add(a, uint32(c+560)))
	D = base.B2i32(bW == 0)
	goto z
A:
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+572)))
	if E == 0 {
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(c+696)))
	ak = E - -64
	cP = *(*int64)(unsafe.Add(a, uint32(ak)))
	F = ak
	al = E
	T = cO
	x = cP
	goto B
C:
	G = 0
	bZ = m.G1
	if bZ == 2 {
		goto X
	}
	an = G
	ao = G
Y:
	b6 = m.G1
	if b6 == 2 {
		goto Z
	}
	H = G
aa:
	cd = m.G1
	if cd == 0 {
		goto ab
	}
	s = an
	e = ao
ac:
	cf = m.G1
	ap = 0
	if base.B2i32(cf == ap)|base.B2i32(H == ap) != 0 {
		goto ad
	}
	J = s
ae:
	ci = m.G1
	if ci != 0 {
		goto af
	}
	K = base.B2i32(J == 0)
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
	L = K
ai:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(H == 1) != 0 {
		goto aj
	}
e:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = 1
	cw = m.G1
	if cw == au {
		av = F
		aw = al
		aY = T
		aZ = x
		a0 = S
		ax = au
		goto d
	}
	U = aT
	goto D
X:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(am)))
	b5 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = b5
	ao = b4
	goto Y
g:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = as
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(at))) = e
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aT = 0
	goto f
Z:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	H = cc
	goto aa
ab:
	ce = m.G0
	I = ce - 32
	m.G0 = I
	s = I + 16
	e = I
	goto ac
ad:
	m.StepsLeft = b - 1
	cg = Fn12506(m, 28457808, s)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		ar = s
		as = 0
		goto g
	}
	J = cg
	goto ae
af:
	K = J
	goto ag
ah:
	if K != 0 {
		goto e
	}
	L = e + 16
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10397(m, L)
	a = m.M
	b = m.StepsLeft
	aq = 1
	cl = m.G1
	if cl == aq {
		ar = L
		as = aq
		goto g
	}
	goto e
ak:
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aN = 0
	m.StepsLeft = b - 1
	Fn12792(m, e, cQ, aN, 1000000000, aN)
	a = m.M
	b = m.StepsLeft
	cR = int64(*(*int32)(unsafe.Add(a, uint32(e)+24)))
	aO = *(*int64)(unsafe.Add(a, uint32(e)))
	cS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + 32
	aP = cR + aO
	aQ = -1
	if uint64(aP) < uint64(aO) {
		goto al
	}
	aR = aP
am:
	if cS != 0 {
		goto an
	}
	aS = aR
ao:
	aT = aS
	goto f
al:
	aR = aQ
	goto am
an:
	aS = aQ
	goto ao
E:
	aU = U - T
	if uint64(U) < uint64(aU) {
		goto ap
	}
	aV = aU
aq:
	aW = x + aV
	if uint64(aW) < uint64(x) {
		goto ar
	}
	aX = aW
as:
	*(*int64)(unsafe.Add(a, uint32(F))) = aX
	goto c
ap:
	aV = 0
	goto aq
ar:
	aX = -1
	goto as
F:
	m.G0 = g + 32
	goto G
}
func Fn5944(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aV, aW, aX, aY, aZ, e, a0, a1, a2, a3, a4, a5, a6, a7, c int32
	var aq, R, ar, p, q, r, s, a8, a9, ba, bb, bc, bd, be, t, bf int32
	var bg, as, S, at, bh, i, j, bi, T, bj, au, av, aw, ax, ay, k int32
	var u, l, v, az, aA, bk, bl, aB, w, g, bm, aC, bn, aD, aE, bo int32
	var bp, bq, br, bs, x, bt, bu, bv, bw, U, V, y, aF, bx, by, bz int32
	var bA, bB, bC, bD, aG, bE, bF, n, W, X, bG, aH, Y, bH, bI, aI int32
	var bJ, bK, bL, bM, bN, bO, bP, z, bQ, bR, bS, aJ, bT, aK, bU, bV int32
	var bW, aL, aM, h, A, bX, aN, B, aO, Z, aa, ab, bY, aP, C, D int32
	var E, F, G, bZ, ac, H, b0, aQ, b1, b2, b3, b4, b5, I, b6, b7 int32
	var b8, b9, ad, ae, af, aR, ca, cb, cc, cd, ce, cf, cg, aS, ch, ci int32
	var o, ag, ah, cj, aT, ai, ck, cl, cm, cn, co, cp, cq, cr, cs, J int32
	var ct, cu, cv, aU, cw, K, L, N, O, P, Q, cx, cy, cz, aj, ak int32
	var al, am, an, ao, ap, cA, cB, cC, cD, cE, cF, f, cG, cH, cI int32
	_ = ck
	d = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	c = l0
	aq = d
	R = d
	ar = d
	p = d
	q = d
	r = d
	s = d
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	t = d
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	i = aq
	j = ar
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	av = i
	aw = R
	ax = p
	ay = q
l:
	k = av
	u = aw
	l = ax
	v = ay
	az = r
	aA = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = m.G1
	if bk == 0 {
		goto n
	}
	w = az
	g = aA
o:
	bm = m.G1
	aC = 0
	if g&base.B2i32(bm == aC) == aC {
		goto p
	}
	h = u
	A = l
q:
	bX = m.G1
	if bX == 0 {
		goto r
	}
	Z = k
	aa = v
	ab = w
s:
	bY = m.G1
	if bY == 0 {
		K = Z
		L = h
		N = A
		O = aa
		P = ab
		Q = g
		goto a
	}
	aP = Z
	C = h
	D = A
	E = aa
	F = ab
	G = g
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	H = aP
v:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
x:
	K = H
	L = C
	N = D
	O = E
	P = F
	Q = G
a:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
z:
	cz = m.G1
	if cz == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a0
	aq = a7
	R = a6
	ar = a1
	p = a2
	q = a3
	r = a4
	s = a5
	goto f
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ap
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ao
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 32
	m.StepsLeft = b
	return
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	t = be
	goto h
i:
	bg = m.G0
	as = 16
	S = bg - as
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(c+780))) = 10
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(c+776))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	i = base.B2i32(bh&128 == at)
	j = S
	goto j
k:
	if i != 0 {
		aP = i
		C = R
		D = p
		E = q
		F = r
		G = s
		goto t
	}
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	if T == 0 {
		K = i
		L = T
		N = p
		O = q
		P = r
		Q = s
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[61]))
	au = 0
	av = au
	aw = T
	ax = bj
	ay = au
	goto l
n:
	bl = *(*int32)(unsafe.Add(a, uint32(k+l)))
	aB = *(*int32)(unsafe.Add(a, uint32(bl+556)))
	w = aB
	g = base.B2i32(aB == 0)
	goto o
p:
	bn = m.G1
	aD = 0
	if base.B2i32(bn == aD)|base.B2i32(t == aD) != 0 {
		goto C
	}
	aK = u
D:
	bU = m.G1
	if bU != 0 {
		goto E
	}
	bV = *(*int32)(unsafe.Add(a, _consts[61]))
	bW = *(*int32)(unsafe.Add(a, _consts[60]))
	aL = bV
	aM = bW
F:
	h = aM
	A = aL
	goto q
C:
	aE = 0
	bo = m.G1
	if bo == 2 {
		goto G
	}
	U = w
	V = 2905
	y = c
	aF = aE
H:
	bx = m.G1
	if bx == 2 {
		goto I
	}
	aG = aE
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	W = V
	X = aF
L:
	bG = m.G1
	aH = 0
	if base.B2i32(bG == aH)|base.B2i32(aG == aH) != 0 {
		goto M
	}
	aI = y
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		aj = k
		ak = u
		al = l
		am = v
		an = w
		ao = g
		ap = 0
		goto b
	}
	aK = aJ
	goto D
G:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	U = bt
	V = bu
	y = bv
	aF = bw
	goto H
P:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Y
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	aJ = 0
	goto c
I:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aG = bD
	goto J
K:
	bF = m.G0
	n = bF - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = V
	W = n + 8
	X = n
	goto L
M:
	Y = 0
	m.StepsLeft = b - 1
	bH = Fn9484(m, U, 4482, Y, W, Y)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto P
	}
	aI = bH
	goto N
O:
	m.G0 = X + 16
	aJ = aI
	goto c
E:
	aL = l
	aM = aK
	goto F
r:
	aN = k + 4
	B = v + 1
	aO = base.B2i32(uint32(B) < uint32(h))
	if uint32(B) < uint32(h) {
		k = aN
		u = h
		l = A
		v = B
		az = aO
		aA = g
		goto m
	}
	Z = aN
	aa = B
	ab = aO
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(c+556)))
	if ac == 0 {
		K = ac
		L = C
		N = D
		O = E
		P = F
		Q = G
		goto a
	}
	H = ac
	goto v
w:
	aQ = 0
	b1 = m.G1
	if b1 == 2 {
		goto Q
	}
	ad = H
	ae = 2905
	af = c
	aR = aQ
R:
	ca = m.G1
	if ca == 2 {
		goto S
	}
	aS = aQ
T:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	ag = ae
	ah = aR
V:
	cj = m.G1
	aT = 0
	if base.B2i32(cj == aT)|base.B2i32(aS == aT) != 0 {
		goto W
	}
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cw = m.G1
	if cw == aU {
		aj = H
		ak = C
		al = D
		am = E
		an = F
		ao = G
		ap = aU
		goto b
	}
	goto x
Q:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ad = b6
	ae = b7
	af = b8
	aR = b9
	goto R
Z:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ai
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ah
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	goto d
S:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aS = cg
	goto T
U:
	ci = m.G0
	o = ci - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae
	ag = o + 8
	ah = o
	goto V
W:
	ai = 0
	m.StepsLeft = b - 1
	ck = Fn9484(m, ad, 4482, ai, ag, ai)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto Z
	}
	goto X
Y:
	m.G0 = ah + 16
	goto d
y:
	m.StepsLeft = b - 1
	Fn5848(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aj = K
		ak = L
		al = N
		am = O
		an = P
		ao = Q
		ap = 2
		goto b
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	goto B
}
func Fn5988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, j, c int32
	var O, P, k, v, l, ak, al, am, an, ao, ap, aq, p, ar, Q, w int32
	var e, as, R, S, at, x, f, au, av, q, aw, T, ax, ay, n, az int32
	var aA, aB, y, z, aC, U, aD, aE, A, r, s, t, aF, V, o, K int32
	var aG, W, aH, u, g, aI, aJ, B, aK, aL, aM, X, aN, aO, aP, L int32
	var N, aQ, aR, aS, aT, C, D, E, F, G, H, I, J, aU, aV, aW int32
	var aX, aY, aZ, h, a0, a1, a2 int32
	i = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	j = l0
	c = l1
	O = i
	P = i
	k = i
	v = i
	l = i
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	p = i
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	w = O
	e = P
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	x = w
	f = v
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	q = x
m:
	aw = m.G1
	T = 0
	if base.B2i32(aw == T)|base.B2i32(p == T) != 0 {
		goto n
	}
o:
	ay = m.G1
	if ay == 0 {
		A = q
		r = k
		s = f
		t = l
		goto b
	}
	n = q
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	y = k
	z = l
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
v:
	A = n
	r = y
	s = f
	t = z
b:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	o = j
	K = e
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
	u = A
	g = K
z:
	aI = m.G1
	if aI == 0 {
		goto A
	}
	B = c
B:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	X = B
F:
	aN = m.G1
	if aN == 0 {
		goto G
	}
	L = X
	N = s
H:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
c:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 28
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = ad
	c = ae
	O = af
	P = ag
	k = aj
	v = ah
	l = ai
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = J
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 28
	m.StepsLeft = b
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = aq
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(j+8)))
	w = base.B2i32(Q == 0)
	e = Q
	goto i
j:
	if w != 0 {
		A = w
		r = k
		s = v
		t = l
		goto b
	}
	R = e & 3
	if R != 0 {
		A = R
		r = k
		s = v
		t = l
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	x = at
	f = S
	goto k
l:
	if x != 0 {
		n = x
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	q = av
	goto m
n:
	m.StepsLeft = b - 1
	Fn5729(m, q, e)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		C = j
		D = c
		E = q
		F = e
		G = k
		H = f
		I = l
		J = 0
		goto a
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	y = aB
	z = aA
	goto r
s:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, e, y)
	a = m.M
	b = m.StepsLeft
	U = 1
	aD = m.G1
	if aD == U {
		C = j
		D = c
		E = n
		F = e
		G = y
		H = f
		I = z
		J = U
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	goto v
w:
	V = *(*int32)(unsafe.Add(a, uint32(j+12)))
	o = V
	K = base.B2i32(V == 0)
	goto x
y:
	if K != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	u = W
	g = aH
	goto z
A:
	if g != 0 {
		X = c
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aJ
	goto B
C:
	m.StepsLeft = b - 1
	Fn5729(m, B, o)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		C = o
		D = B
		E = u
		F = g
		G = r
		H = s
		I = t
		J = 2
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	L = aP
	N = aO
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, o, L)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		C = o
		D = L
		E = u
		F = g
		G = r
		H = N
		I = t
		J = 3
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	goto c
L:
	m.StepsLeft = b
	return 0
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, S, T, U, V, W, k, X, Y, Z, aa, ab, c, d, e, A int32
	var B, ac, ad, ae, af, ag, ah, ai, f, aj, ak, C, D, r, E, g int32
	var al, s, am, an, l, ao, F, ap, aq, v, ar, as, G, at, n, au int32
	var av, aw, H, ax, t, ay, az, aA, I, w, aB, u, aC, aD, aE, aF int32
	var x, aG, aH, aI, aJ, h, i, j, aK, aL, aM, aN, aO, aP, o, aQ int32
	var aR, aS int32
	var y, J, p, K, L, z, N, O, P, Q, R, aT, aU int64
	q = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	c = l0
	d = l1
	e = l2
	A = q
	B = q
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	f = q
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	r = A
	E = q
	g = B
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	s = r
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	l = s
n:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(f == F) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		w = l
		goto d
	}
	v = l
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	n = v
s:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	aw = m.G1
	if aw == 0 {
		w = n
		goto d
	}
	H = n
v:
	ax = m.G1
	if ax != 0 {
		goto w
	}
	t = e + 16
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	I = t
z:
	w = I
d:
	aB = m.G1
	if aB != 0 {
		goto A
	}
	u = base.B2i32(c == 0)
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
D:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
b:
	aF = m.G1
	if aF != 0 {
		goto F
	}
	x = base.B2i32(d == 0)
G:
	aG = m.G1
	if aG == 0 {
		goto H
	}
I:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
c:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = X
	d = Y
	e = Z
	A = aa
	B = ab
	goto f
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = j
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	m.StepsLeft = b
	return 0
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	f = ai
	goto h
i:
	ak = m.G0
	C = ak - 16
	m.G0 = C
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	r = D
	E = D & 32768
	g = C
	goto j
k:
	if E != 0 {
		H = r
		goto v
	}
	s = base.B2i32(r&16777216 == 0)
	goto l
m:
	if s != 0 {
		v = s
		goto q
	}
	an = *(*int32)(unsafe.Add(a, _consts[62]))
	y = base.I64_extend_i32_u(an+c) + 2198850233
	J = 0
	p = 32
	K = 772520036
	L = int64(uint64(y) >> (uint(p) % 64))
	z = 4294967295
	N = 3924458997
	O = y & z
	P = N * O
	Q = int64(uint64(P)>>(uint(p)%64)) + N*L
	R = O*K + Q&z
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y*J + J + K*L + int64(uint64(Q)>>(uint(p)%64)) + int64(uint64(R)>>(uint(p)%64))
	*(*int64)(unsafe.Add(a, uint32(g))) = P&z | R<<(uint(p)%64)
	aT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(g)))
	l = base.I32_wrap_i64(aT ^ aU)
	goto n
o:
	m.StepsLeft = b - 1
	Fn6045(m, e, c, d, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		h = c
		i = l
		j = 0
		goto a
	}
	goto p
r:
	m.StepsLeft = b - 1
	as = Fn6011(m, c, 2934)
	a = m.M
	b = m.StepsLeft
	G = 1
	at = m.G1
	if at == G {
		h = c
		i = v
		j = G
		goto a
	}
	n = as
	goto s
t:
	m.StepsLeft = b - 1
	Fn6045(m, e, c, d, n)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		h = c
		i = n
		j = 2
		goto a
	}
	goto u
w:
	t = H
	goto x
y:
	m.StepsLeft = b - 1
	az = Fn9467(m, t, c, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		h = c
		i = t
		j = 3
		goto a
	}
	I = az
	goto z
A:
	u = w
	goto B
C:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn5669(m, e, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = c
		i = u
		j = 4
		goto a
	}
	goto b
F:
	x = c
	goto G
H:
	if x != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5669(m, e, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		h = x
		i = u
		j = 5
		goto a
	}
	goto c
K:
	m.G0 = g + 16
	m.StepsLeft = b
	return 0
}
func Fn6070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, K, L, N, O, P, g, Q, R, S, T, U, V, W, X, l int32
	var n, b, e, D, E, F, G, Y, Z, aa, ab, ac, ad, ae, p, af int32
	var ag, ah, ai, aj, d, t, z, A, ak, H, al, am, i, an, ao, ap int32
	var B, u, aq, I, ar, J, as, at, au, av, f, aw, q, C, ax, ay int32
	var r, s, az, j, k, aA, aB, aC, v, w, x, y, aD, aE, aF, aG int32
	var aH, aI, h, aJ, aK, aL int32
	o = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	l = l0
	n = l1
	b = l2
	e = l3
	D = o
	E = o
	F = o
	G = o
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	p = o
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	d = D
	t = E
	z = F
	A = G
j:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(p == H) != 0 {
		goto k
	}
	i = t
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	u = e
n:
	aq = m.G1
	if u != 0 {
		goto o
	}
	I = 1
p:
	if I != 0 {
		goto q
	}
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	f = u
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	C = b
v:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	r = C
	s = f
b:
	az = m.G1
	if az == 0 {
		goto y
	}
	j = r
	k = s
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 3) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 32
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+20))
	V = *(*int32)(unsafe.Add(a, uint32(g)+24))
	W = *(*int32)(unsafe.Add(a, uint32(g)+28))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = Q
	n = X
	b = R
	e = S
	D = T
	E = U
	F = V
	G = W
	goto f
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = y
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 32
	m.StepsLeft = c
	return 0
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	p = ae
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = aj
	t = ai
	z = ag
	A = ah
	goto j
k:
	m.StepsLeft = c - 1
	al = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, n, b, e)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		v = b
		w = e
		x = t
		y = 0
		goto c
	}
	i = al
	goto l
m:
	switch i {
	case 0:
	default:
		r = b
		s = e
		goto b
	case 2:
		f = e
		goto t
	}
	if e == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != ao {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if z == ap {
		r = b
		s = e
		goto b
	}
d:
	if d == 0 {
		j = b
		k = e
		goto a
	}
	if d&3 != 0 {
		j = b
		k = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&2048 != 0 {
		j = b
		k = B
		goto a
	}
	u = base.B2i32(B&16415 != 16389)
	goto n
o:
	I = aq
	goto p
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
D:
	goto r
C:
	m.StepsLeft = c - 1
	Fn9598(m, d)
	a = m.M
	c = m.StepsLeft
	J = 1
	as = m.G1
	if as == J {
		v = b
		w = u
		x = i
		y = J
		goto c
	}
	goto D
s:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = av
	m.StepsLeft = c
	return i
u:
	if f == 0 {
		r = b
		s = f
		goto b
	}
	if d == 0 {
		j = b
		k = f
		goto a
	}
	if d&3 != 0 {
		j = b
		k = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q&2048 != 0 {
		j = q
		k = f
		goto a
	}
	if q&16415 != 16389 {
		r = q
		s = f
		goto b
	}
	C = q
	goto v
w:
	m.StepsLeft = c - 1
	Fn9598(m, d)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		v = C
		w = f
		x = i
		y = 2
		goto c
	}
	goto x
y:
	m.StepsLeft = c
	return i
z:
	m.StepsLeft = c - 1
	Fn5243(m, d)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = j
		w = k
		x = i
		y = 3
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6078(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ap, aq, ar, as, at, i, au, av, aw, ax, ay, c, N, O, A int32
	var P, az, aA, aB, aC, aD, aE, aF, o, aG, aH, Q, R, S, T, aI int32
	var U, V, B, f, g, aJ, W, X, aK, aL, aM, aN, aO, Y, aP, aQ int32
	var p, Z, aR, aS, aT, aU, aV, aW, aX, aa, aY, aZ, C, a0, ab, a1 int32
	var a2, ac, a3, a4, a5, a6, a7, a8, a9, ad, ba, bb, bc, ae, bd, e int32
	var be, q, bf, bg, bh, d, af, r, ag, s, t, u, bi, bj, j, ah int32
	var k, v, ai, D, aj, bk, w, E, x, bl, ak, bm, l, y, al, am int32
	var an, z, F, G, bn, ao, bo, bp, bq, br, H, I, J, K, L, bs int32
	var bt, bu, bv, bw, bx, n, by, bz, bA int32
	h = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	N = h
	O = h
	A = h
	P = h
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	o = h
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	B = N
	f = O
	g = P
k:
	aJ = m.G1
	W = 0
	if base.B2i32(aJ == W)|base.B2i32(o == W) != 0 {
		goto l
	}
	e = A
m:
	be = m.G1
	if be != 0 {
		goto n
	}
	q = base.B2i32(f == 0)
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	z = c
	F = q
	G = f
q:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
d:
	br = m.G1
	if br == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = au
	N = ay
	O = av
	A = aw
	P = ax
	goto g
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = L
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	o = aF
	goto i
j:
	aH = m.G0
	Q = aH - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&32768 == 0 {
		goto v
	}
	T = c + 28
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = aI
w:
	B = U
	f = V
	g = Q
	goto k
v:
	S = int32(uint32(R) >> 16)
	U = S
	V = S & 15
	goto w
l:
	X = 0
	aK = m.G1
	if aK == 2 {
		goto x
	}
	p = f
	Z = X
y:
	aR = m.G1
	if aR == 2 {
		goto z
	}
	aa = X
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	C = Z
C:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(aa == ab) != 0 {
		goto D
	}
	ac = p
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G1
	if bd == 1 {
		H = c
		I = B
		J = f
		K = A
		L = 0
		goto a
	}
	e = ae
	goto m
x:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = aP
	Z = aQ
	goto y
G:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = C
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	ae = 0
	goto e
z:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = aX
	goto A
B:
	aZ = *(*int32)(unsafe.Add(a, _consts[48]))
	C = aZ
	goto C
D:
	m.StepsLeft = b - 1
	a1 = Fn4026(m, C, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto G
	}
	ac = a1
	goto E
F:
	ae = ac
	goto e
n:
	q = B
	goto o
p:
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bg&32 != 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = bh
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&32768 == 0 {
		goto J
	}
	ai = f << 2
	if ai == 0 {
		y = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if uint32(aj) <= uint32(D) {
		y = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+36)))
	w = bk + D*12
	E = D + 1
	x = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if bl != -1 {
		goto L
	}
	l = x
M:
	if uint32(aj) <= uint32(E) {
		y = l
		goto b
	}
	if l != ai+d {
		w = w + 12
		E = E + 1
		x = l
		goto K
	}
	y = l
b:
	al = q
	am = f
	an = (y - d) >> 2
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	z = an
	F = al
	G = am
	goto q
H:
	d = e + 12
	goto I
J:
	r = f << 2
	if r == 0 {
		k = d
		v = r
		goto c
	}
	ag = int32(uint32(af)>>20) & 15
	if ag == 0 {
		k = d
		v = r
		goto c
	}
	s = 1
	t = d
	u = c + 20
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s+(c+16)-1))))
	if bi != 0 {
		goto P
	}
	j = t
Q:
	if uint32(ag) <= uint32(s) {
		k = j
		v = u
		goto c
	}
	ah = u + 8
	if j != d+r {
		s = s + 1
		t = j
		u = ah
		goto O
	}
	k = j
	v = ah
c:
	al = k
	am = v
	an = (k - d) >> 2
	goto N
P:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	j = t + 4
	goto Q
L:
	ak = 4
	bm = *(*int32)(unsafe.Add(a, uint32(w+ak)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	l = x + ak
	goto M
r:
	m.StepsLeft = b - 1
	Fn5771(m, e)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bo = m.G1
	if bo == ao {
		H = z
		I = F
		J = G
		K = e
		L = ao
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4064(m, e, z)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		H = z
		I = F
		J = G
		K = e
		L = 2
		goto a
	}
	goto d
u:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
}
func Fn6178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, V, W, X, Y, d, Z, aa, ab, ac, ad, ae, af, ag, p int32
	var g, i, B, E, F, j, k, ah, ai, aj, ak, al, am, an, l, ao int32
	var G, H, C, h, ap, I, J, aq, ar, c, as, n, at, K, au, av int32
	var L, aw, q, ax, ay, az, N, O, r, P, D, o, Q, s, aA, R int32
	var aB, aC, S, aD, t, aE, aF, aG, T, aH, aI, u, v, w, x, y int32
	var z, A, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR int32
	f = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	p = l0
	g = l1
	i = f
	B = f
	E = f
	F = f
	j = f
	k = f
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	l = f
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	C = E
	h = F
i:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(l == I) != 0 {
		goto j
	}
	c = B
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	n = C
m:
	at = m.G1
	if n != 0 {
		goto n
	}
	K = 1
o:
	if K == 0 {
		goto b
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	q = g
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(l == 2) != 0 {
		goto r
	}
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	O = q
	r = n
	P = j
	D = k
u:
	o = O
	Q = i
	s = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto w
	}
	t = Q
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
	T = t
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
b:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 32
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = Z
	g = ag
	i = aa
	B = ad
	E = ab
	F = ac
	j = ae
	k = af
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = A
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 32
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	l = an
	goto g
h:
	G = m.G0
	H = G - 16
	m.G0 = H
	C = G
	h = H
	goto i
j:
	J = 1
	m.StepsLeft = b - 1
	aq = Fn6101(m, J)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == J {
		u = g
		v = i
		w = B
		x = C
		y = j
		z = k
		A = 0
		goto a
	}
	c = aq
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	n = base.B2i32(p == g)
	goto m
n:
	K = at
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn7699(m, g, 8, 25247948, 3409)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		u = g
		v = i
		w = c
		x = n
		y = j
		z = k
		A = L
		goto a
	}
	q = av
	goto q
r:
	m.StepsLeft = b - 1
	Fn6021(m, q, 3093, c)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		u = q
		v = i
		w = c
		x = n
		y = j
		z = k
		A = 2
		goto a
	}
	goto s
t:
	N = 0
	O = N
	r = c + 12
	P = N
	D = c + 20
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&8192 == 0 {
		goto C
	}
	if uint32(o) < uint32(int32(uint32(R)>>15)&127) {
		S = r
		goto c
	}
D:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	goto b
c:
	aD = *(*int32)(unsafe.Add(a, uint32(S+s)))
	t = aD
	goto x
C:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if aB <= o {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	S = aC
	goto c
y:
	m.StepsLeft = b - 1
	aF = Fn6232(m, t)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = o
		v = t
		w = c
		x = r
		y = s
		z = D
		A = 3
		goto a
	}
	T = aF
	goto z
A:
	o = o + 1
	Q = T
	s = s + 4
	goto v
B:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn6301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a7, a8, a9, ba, bb, r, bc, bd, be, bf, bg, ap, c, aq, s int32
	var t, bh, bi, bj, bk, bl, bm, bn, g, bo, bp, ar, i, j, bq, br int32
	var as, at, S, u, e, bs, A, T, U, bt, au, bu, bv, av, bw, aw int32
	var bx, ax, ay, v, B, by, az, V, bz, aA, aB, f, w, bA, C, bB int32
	var bC, bD, bE, bF, D, bG, bH, bI, bJ, E, aC, aD, aE, bK, bL, bM int32
	var bN, bO, bP, bQ, W, bR, bS, X, F, G, Y, bT, aF, bU, bV, H int32
	var bW, bX, aG, aH, bY, bZ, aI, b0, aJ, aK, b1, aL, aM, b2, b3, b4 int32
	var b5, b6, b7, I, b8, b9, ca, aN, aO, cb, k, cc, aP, aQ, cd, ce int32
	var cf, cg, ch, Z, ci, cj, ck, J, aa, aR, cl, cm, cn, co, cp, cq int32
	var cr, aS, cs, ct, ab, cu, aT, aU, cv, cw, aV, cx, cy, cz, cA, cB int32
	var cC, cD, ac, cE, cF, cG, aW, cH, h, cI, ad, cJ, cK, cL, cM, cN int32
	var ae, cO, cP, cQ, af, d, aX, cR, cS, cT, cU, cV, cW, cX, ag, cY int32
	var cZ, ah, aY, K, c0, c1, c2, aZ, c3, c4, ai, c5, aj, c6, c7, a0 int32
	var c8, c9, a1, a2, da, db, dc, dd, de, df, ak, dg, dh, di, dj, dk int32
	var dl, a3, dm, dn, do, dp, dq, L, dr, ds, dt, du, al, am, N, a4 int32
	var dv, dw, dx, dy, dz, dA, dB, a5, dC, dD, an, ao, dE, a6, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, O, dO, dP, dQ, dR, dS, P, x, Q int32
	var R, dT, dU, dV, l, n, o, p, q, dW, dX, dY, dZ, d0, d1, y int32
	var d2, d3, d4 int32
	var d5, d6 int64
	_, _ = c7, dF
	z = 0
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	ap = l0
	c = l1
	aq = z
	s = z
	t = z
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	g = z
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	i = ap
	j = aq
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	S = i
	u = s
	e = t
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	U = S
u:
	bt = m.G1
	au = 0
	if base.B2i32(bt == au)|base.B2i32(g == au) != 0 {
		goto v
	}
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	av = U
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	f = av
	w = c
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	k = u
C:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	h = w
E:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	dk = m.G1
	if dk == 0 {
		goto H
	}
I:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	P = f
	x = h
	Q = k
	R = e
c:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	dV = m.G1
	if dV == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ap = bc
	c = bg
	aq = bd
	s = be
	t = bf
	goto m
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = q
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	m.StepsLeft = b
	return 0
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	g = bn
	goto o
p:
	bp = m.G0
	ar = bp - 16
	m.G0 = ar
	i = base.B2i32(c == 0)
	j = ar
	goto q
r:
	if i != 0 {
		P = i
		x = c
		Q = s
		R = t
		goto c
	}
	if c&3 != 0 {
		P = i
		x = c
		Q = s
		R = t
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		P = i
		x = c
		Q = s
		R = t
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	S = at
	u = as
	e = at
	goto s
t:
	A = S
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27762256 {
		av = A
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if T != 0 {
		A = T
		goto P
	}
	U = T
	goto u
v:
	m.StepsLeft = b - 1
	Fn5139(m, e, 27762256)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		l = U
		n = c
		o = u
		p = e
		q = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aw = c + 20
	if u&1 == 0 {
		goto Q
	}
	ax = aw
R:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	v = c + 4
b:
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if B == 0 {
		goto S
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if by&8220 != 0 {
		goto T
	}
	aA = B
U:
	aB = aA
V:
	f = ax
	w = aB
	goto A
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bx
	goto R
d:
	switch c {
	case 0:
		v = 28518452
		goto b
	default:
	case 2:
		goto W
	case 6:
		goto X
	}
	if c&1 != 0 {
		goto Y
	}
	ay = 28520028
Z:
	v = ay
	goto b
X:
	v = 28518448
	goto b
W:
	v = 28518444
	goto b
Y:
	ay = 28518380
	goto Z
S:
	aB = 0
	goto V
T:
	az = B
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(az+20)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if bz&8220 != 0 {
		az = V
		goto aa
	}
	aA = V
	goto U
B:
	C = 0
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	E = w
	aC = C
	aD = C
	aE = C
ac:
	bK = m.G1
	if bK == 2 {
		goto ad
	}
	W = C
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	F = aC
	G = aD
	Y = aE
ag:
	bT = m.G1
	aF = 0
	if base.B2i32(bT == aF)|base.B2i32(W == aF) != 0 {
		goto ah
	}
	H = E
ai:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto aj
	}
	aG = base.B2i32(H == 2)
ak:
	if aG != 0 {
		goto al
	}
	aH = 1
am:
	if aH != 0 {
		goto an
	}
	aK = F
ao:
	b1 = m.G1
	if b1 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = 1
	cb = m.G1
	if cb == aO {
		l = f
		n = w
		o = u
		p = e
		q = aO
		goto a
	}
	k = aN
	goto C
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = bG
	aC = bI
	aD = bJ
	aE = bH
	goto ac
f:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aM
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aL
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	aN = 0
	goto e
ad:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	W = bQ
	goto ae
af:
	bS = m.G0
	X = bS - 16
	m.G0 = X
	F = 2
	G = X + 15
	Y = X
	goto ag
ah:
	m.StepsLeft = b - 1
	bU = Fn10640(m, E, G, 4972)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aL = E
		aM = 0
		goto f
	}
	H = bU
	goto ai
aj:
	aG = G
	goto ak
al:
	aH = bW
	goto am
an:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	aJ = F
ar:
	aK = aJ
	goto ao
aq:
	m.StepsLeft = b - 1
	bZ = Fn9594(m, H)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b0 = m.G1
	if b0 == aI {
		aL = H
		aM = aI
		goto f
	}
	aJ = bZ
	goto ar
ap:
	m.G0 = Y + 16
	aN = aK
	goto e
D:
	aP = 2
	aQ = 0
	cd = m.G1
	if cd == aP {
		goto as
	}
	J = 25333756
	aa = aP
	aR = aQ
at:
	cl = m.G1
	if cl == 2 {
		goto au
	}
	aS = aQ
av:
	cs = m.G1
	if cs == 0 {
		goto aw
	}
	ab = aR
ax:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(aS == aT) != 0 {
		goto ay
	}
	aV = J
az:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		l = f
		n = w
		o = k
		p = e
		q = 2
		goto a
	}
	h = aW
	goto E
as:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	J = ci
	aa = cj
	aR = ck
	goto at
aB:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aU
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = J
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aW = 0
	goto g
au:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aS = cr
	goto av
aw:
	ct = *(*int32)(unsafe.Add(a, _consts[14]))
	ab = ct
	goto ax
ay:
	aU = 0
	m.StepsLeft = b - 1
	cv = Fn9585(m, ab, J, aa, aU)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aB
	}
	aV = cv
	goto az
aA:
	aW = aV
	goto g
F:
	ad = 0
	cJ = m.G1
	if cJ == 2 {
		goto aC
	}
	af = h
	d = k
	aX = ad
aD:
	cR = m.G1
	if cR == 2 {
		goto aE
	}
	ag = ad
aF:
	cY = m.G1
	if cY == 0 {
		goto aG
	}
	aY = ad
	K = aX
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
aJ:
	c2 = m.G1
	aZ = 0
	if base.B2i32(c2 == aZ)|base.B2i32(ag == aZ) != 0 {
		goto aK
	}
	ai = d
aL:
	c5 = m.G1
	if c5 == 0 {
		goto aM
	}
aN:
	aj = ai
aO:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(ag == 1) != 0 {
		goto aP
	}
aQ:
	c9 = m.G1
	if c9 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		l = f
		n = h
		o = k
		p = e
		q = 3
		goto a
	}
	goto G
aC:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = cO
	d = cP
	aX = cQ
	goto aD
i:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = a2
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = af
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = K
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	goto h
aE:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ag = cX
	goto aF
aG:
	cZ = m.G0
	ah = cZ - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = d
	aY = base.B2i32(d == 0)
	K = ah
	goto aH
aI:
	if aY != 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1&31 == 5 {
		aj = d
		goto aO
	}
j:
	goto aJ
aK:
	m.StepsLeft = b - 1
	c3 = Fn7699(m, d, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		a1 = d
		a2 = 0
		goto i
	}
	ai = c3
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ai
	goto aN
aP:
	m.StepsLeft = b - 1
	c7 = Fn9688(m, af, aj)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c8 = m.G1
	if c8 == a0 {
		a1 = aj
		a2 = a0
		goto i
	}
	goto aQ
aR:
	m.G0 = K + 16
	goto h
H:
	d5 = *(*int64)(unsafe.Add(a, uint32(f)))
	d6 = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(j))) = d5
	goto I
J:
	a3 = 0
	dm = m.G1
	if dm == 2 {
		goto aS
	}
	al = h
	am = 25332259
	N = j
	a4 = a3
aT:
	dv = m.G1
	if dv == 2 {
		goto aU
	}
	a5 = a3
aV:
	dC = m.G1
	if dC == 0 {
		goto aW
	}
	ao = a4
aX:
	dE = m.G1
	a6 = 0
	if base.B2i32(dE == a6)|base.B2i32(a5 == a6) != 0 {
		goto aY
	}
aZ:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dR = m.G1
	if dR == 1 {
		l = f
		n = h
		o = k
		p = e
		q = 4
		goto a
	}
	goto K
aS:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(L)))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+8))
	du = *(*int32)(unsafe.Add(a, uint32(L)+12))
	al = dr
	am = ds
	N = dt
	a4 = du
	goto aT
a1:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ao
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	goto k
aU:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	a5 = dB
	goto aV
aW:
	dD = m.G0
	an = dD - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = N
	ao = an
	goto aX
aY:
	m.StepsLeft = b - 1
	dF = Fn9438(m, al, am, N)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto a1
	}
	goto aZ
a0:
	m.G0 = ao + 16
	goto k
L:
	m.G0 = j + 16
	m.StepsLeft = b
	return h
M:
	m.StepsLeft = b - 1
	Fn5140(m, x, 25232619)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		l = P
		n = x
		o = Q
		p = R
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6381(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aW, aX, aY, aZ, a0, s, a1, a2, a3, a4, c, f, U, V, a5 int32
	var a6, a7, a8, a9, ba, bb, n, bc, W, o, p, bd, X, be, Y, bf int32
	var bg, bh, Z, bi, bj, aa, ab, bk, ac, ad, bl, ae, af, ag, t, u int32
	var v, bm, ah, bn, g, bo, bp, bq, br, bs, h, bt, bu, bv, bw, bx int32
	var by, d, ai, E, aj, ak, al, bz, bA, bB, bC, bD, bE, bF, am, bG int32
	var bH, bI, an, ao, ap, bJ, F, aq, G, bK, ar, as, w, q, H, at int32
	var bL, bM, bN, I, bO, au, bP, bQ, bR, av, aw, bS, J, ax, bT, bU int32
	var bV, ay, bW, bX, bY, bZ, b0, b1, b2, b3, i, b4, b5, b6, b7, b8 int32
	var b9, az, aA, ca, aB, aC, aD, K, L, N, cb, aE, cc, j, cd, ce int32
	var cf, cg, ch, k, ci, cj, ck, cl, cm, cn, e, aF, O, aG, aH, aI int32
	var co, cp, cq, cr, cs, ct, cu, aJ, cv, cw, cx, aK, aL, aM, cy, P int32
	var aN, Q, cz, aO, aP, x, r, R, aQ, cA, cB, cC, S, cD, aR, cE int32
	var cF, cG, aS, aT, cH, T, aU, cI, cJ, cK, aV, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, l, cT, cU, cV, cW, cX, cY, y, z, A, B, cZ, c0 int32
	var c1, c2, c3, c4, C, c5, c6, c7 int32
	D = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	c = l0
	f = l1
	U = D
	V = D
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	n = D
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	o = U
	p = V
k:
	bd = m.G1
	X = 0
	if o&base.B2i32(bd == X) == X {
		goto l
	}
m:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	t = f
	u = o
	v = p
q:
	bm = m.G1
	ah = 0
	if u&base.B2i32(bm == ah) == ah {
		goto r
	}
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	K = t
	L = u
	N = v
u:
	cb = m.G1
	aE = 0
	if L&base.B2i32(cb == aE) == aE {
		goto v
	}
w:
	cY = m.G1
	if cY == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = a1
	f = a2
	U = a4
	V = a3
	goto g
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = B
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	m.StepsLeft = b
	return
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	n = bb
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(c+28)))
	o = base.B2i32(W == 0)
	p = W
	goto k
l:
	be = m.G1
	Y = 0
	if base.B2i32(be == Y)|base.B2i32(n == Y) != 0 {
		goto z
	}
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	goto m
z:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		y = f
		z = o
		A = p
		B = 0
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn6386(m, c, f)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bi = m.G1
	if bi == Z {
		y = f
		z = o
		A = p
		B = Z
		goto a
	}
	goto o
p:
	aa = c + 48
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	ac = c + 32
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		goto E
	}
F:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 0
	af = c + 84
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = af
	u = base.B2i32(ag == ae)
	v = ag
	goto q
C:
	bk = *(*int32)(unsafe.Add(a, uint32(c+60)))
	m.StepsLeft = b - 1
	Fn5863(m, ab, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto D
E:
	bl = *(*int32)(unsafe.Add(a, uint32(c+44)))
	m.StepsLeft = b - 1
	Fn5863(m, ad, bl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	goto F
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
J:
	goto s
G:
	g = 0
	bo = m.G1
	if bo == 2 {
		goto K
	}
	d = v
	ai = g
	E = g
	aj = g
	ak = g
	al = g
L:
	bz = m.G1
	if bz == 2 {
		goto M
	}
	am = g
N:
	bG = m.G1
	if bG == 0 {
		goto O
	}
	F = ai
	aq = E
	G = al
P:
	bK = m.G1
	if bK == 0 {
		goto Q
	}
	ar = F
	as = aq
	w = ak
R:
	q = ar
	H = as
	at = aj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto T
	}
	I = at
U:
	bO = m.G1
	au = 0
	if base.B2i32(bO == au)|base.B2i32(am == au) != 0 {
		goto V
	}
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
b:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
c:
	b7 = m.G1
	if b7 == 1 {
		y = t
		z = u
		A = v
		B = 2
		goto a
	}
	goto H
K:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bt
	ai = by
	E = bu
	aj = bv
	ak = bw
	al = bx
	goto L
Z:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	goto c
M:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	am = bF
	goto N
O:
	bH = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if bH != 0 {
		goto aa
	}
	ao = E
ab:
	ap = d + 60
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	F = base.B2i32(bJ <= 0)
	aq = ao
	G = ap
	goto P
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5863(m, bI, an)
	a = m.M
	b = m.StepsLeft
	ao = an
	goto ab
Q:
	if F != 0 {
		goto b
	}
	ar = 16
	as = 0
	w = d + 48
	goto R
T:
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+q-16)))
	I = bN
	goto U
V:
	m.StepsLeft = b - 1
	Fn10539(m, I)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto Z
	}
	goto W
X:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	av = bR + q
	aw = *(*int32)(unsafe.Add(a, uint32(av-12)))
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	Fn5863(m, aw, bS-aw)
	a = m.M
	b = m.StepsLeft
	J = H + 1
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	bT = base.B2i32(J < ax)
	if J < ax {
		q = q + 24
		H = J
		at = bT
		goto S
	}
	goto b
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn5863(m, ay, bV-ay)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bX = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5863(m, bW, bX*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, d, 108)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto J
t:
	az = c + 88
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		goto ac
	}
ad:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = aB
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	aC = c + 104
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	K = aC
	L = base.B2i32(aD == aB)
	N = aD
	goto u
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn5863(m, aA, ca)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	goto ad
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(n == 3) != 0 {
		goto ae
	}
af:
	cX = m.G1
	if cX == 0 {
		goto ag
	}
ah:
	goto w
ae:
	j = 0
	cd = m.G1
	if cd == 2 {
		goto ai
	}
	e = N
	aF = j
	O = j
	aG = j
	aH = j
	aI = j
aj:
	co = m.G1
	if co == 2 {
		goto ak
	}
	aJ = j
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
	P = aF
	aN = O
	Q = aI
an:
	cz = m.G1
	if cz == 0 {
		goto ao
	}
	aO = P
	aP = aN
	x = aH
ap:
	r = aO
	R = aP
	aQ = aG
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	S = aQ
as:
	cD = m.G1
	aR = 0
	if base.B2i32(cD == aR)|base.B2i32(aJ == aR) != 0 {
		goto at
	}
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
d:
	cJ = m.G1
	if cJ == 0 {
		goto aw
	}
e:
	cW = m.G1
	if cW == 1 {
		y = K
		z = L
		A = N
		B = 3
		goto a
	}
	goto af
ai:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = ci
	aF = cn
	O = cj
	aG = ck
	aH = cl
	aI = cm
	goto aj
ax:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	goto e
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aJ = cu
	goto al
am:
	cw = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if cw != 0 {
		goto ay
	}
	aL = O
az:
	aM = e + 60
	cy = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = base.B2i32(cy <= 0)
	aN = aL
	Q = aM
	goto an
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn5863(m, cx, aK)
	a = m.M
	b = m.StepsLeft
	aL = aK
	goto az
ao:
	if P != 0 {
		goto d
	}
	aO = 16
	aP = 0
	x = e + 48
	goto ap
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+r-16)))
	S = cC
	goto as
at:
	m.StepsLeft = b - 1
	Fn10539(m, S)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ax
	}
	goto au
av:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = cG + r
	aT = *(*int32)(unsafe.Add(a, uint32(aS-12)))
	cH = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b - 1
	Fn5863(m, aT, cH-aT)
	a = m.M
	b = m.StepsLeft
	T = R + 1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	cI = base.B2i32(T < aU)
	if T < aU {
		r = r + 24
		R = T
		aQ = cI
		goto aq
	}
	goto d
aw:
	cK = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aV = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn5863(m, aV, cK-aV)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(e+48)))
	cM = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn5863(m, cL, cM*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, e, 108)
	a = m.M
	b = m.StepsLeft
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto ah
x:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto y
}
func Fn6390(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bW, bX, bY, bZ, b0, A, b1, b2, b3, b4, c, av, aw, ax, b5 int32
	var b6, b7, b8, b9, ca, cb, u, cc, ay, az, B, C, D, cd, aA, ce int32
	var aB, h, cf, cg, ch, ci, cj, i, ck, cl, cm, cn, co, cp, d, aC int32
	var U, aD, aE, aF, cq, cr, cs, ct, cu, cv, cw, aG, cx, cy, cz, aH int32
	var aI, aJ, cA, V, aK, W, cB, aL, aM, E, v, X, aN, cC, cD, cE int32
	var Y, cF, aO, cG, cH, cI, aP, aQ, cJ, Z, aR, cK, cL, cM, aS, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, j, cV, cW, cX, cY, cZ, c0, aT, aU int32
	var F, G, H, c1, aV, c2, k, c3, c4, c5, c6, c7, l, c8, c9, da int32
	var db, dc, dd, e, aW, aa, aX, aY, aZ, de, df, dg, dh, di, dj, dk int32
	var a0, dl, dm, dn, a1, a2, a3, do, ab, a4, ac, dp, a5, a6, I, w int32
	var ad, a7, dq, dr, ds, ae, dt, a8, du, dv, dw, a9, ba, dx, af, bb int32
	var dy, dz, dA, bc, dB, dC, dD, dE, dF, dG, dH, dI, n, dJ, dK, dL int32
	var bd, dM, dN, dO, be, dP, dQ, bf, bg, J, K, L, dR, bh, dS, o int32
	var dT, dU, dV, dW, dX, p, dY, dZ, d0, d1, d2, d3, f, bi, ag, bj int32
	var bk, bl, d4, d5, d6, d7, d8, d9, ea, bm, eb, ec, ed, bn, bo, bp int32
	var ee, ah, bq, ai, ef, br, bs, N, x, aj, bt, eg, eh, ei, ak, ej int32
	var bu, ek, el, em, bv, bw, en, al, bx, eo, ep, eq, by, er, es, et int32
	var eu, ev, ew, ex, ey, q, ez, eA, eB, eC, eD, eE, bz, bA, eF, bB int32
	var bC, bD, am, an, ao, eG, bE, eH, r, eI, eJ, eK, eL, eM, s, eN int32
	var eO, eP, eQ, eR, eS, g, bF, ap, bG, bH, bI, eT, eU, eV, eW, eX int32
	var eY, eZ, bJ, e0, e1, e2, bK, bL, bM, e3, aq, bN, ar, e4, bO, bP int32
	var O, y, as, bQ, e5, e6, e7, at, e8, bR, e9, fa, fb, bS, bT, fc int32
	var au, bU, fd, fe, ff, bV, fg, fh, fi, fj, fk, fl, fm, fn, t, fo int32
	var fp, fq, fr, fs, ft, P, Q, R, S, fu, fv, fw, fx, fy, fz, T int32
	var fA, fB, fC int32
	z = 0
	bW = m.G1
	if bW == 2 {
		goto j
	}
	c = l0
	av = z
	aw = z
	ax = z
k:
	b5 = m.G1
	if b5 == 2 {
		goto l
	}
	u = z
m:
	cc = m.G1
	if cc == 0 {
		goto n
	}
	B = av
	C = aw
	D = ax
o:
	cd = m.G1
	aA = 0
	if B&base.B2i32(cd == aA) == aA {
		goto p
	}
q:
	c0 = m.G1
	if c0 == 0 {
		goto r
	}
	F = B
	G = C
	H = D
s:
	c1 = m.G1
	aV = 0
	if F&base.B2i32(c1 == aV) == aV {
		goto t
	}
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	J = F
	K = G
	L = H
w:
	dR = m.G1
	bh = 0
	if J&base.B2i32(dR == bh) == bh {
		goto x
	}
y:
	eE = m.G1
	if eE == 0 {
		goto z
	}
	am = J
	an = K
	ao = L
A:
	eG = m.G1
	bE = 0
	if am&base.B2i32(eG == bE) == bE {
		goto B
	}
C:
	ft = m.G1
	if ft == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = b1
	av = b4
	aw = b2
	ax = b3
	goto k
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = S
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = P
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	m.StepsLeft = b
	return
l:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	u = cb
	goto m
n:
	ay = c + 84
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = base.B2i32(az == 0)
	C = ay
	D = az
	goto o
p:
	ce = m.G1
	aB = 0
	if base.B2i32(ce == aB)|base.B2i32(u == aB) != 0 {
		goto F
	}
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
I:
	goto q
F:
	h = 0
	cf = m.G1
	if cf == 2 {
		goto J
	}
	d = D
	aC = h
	U = h
	aD = h
	aE = h
	aF = h
K:
	cq = m.G1
	if cq == 2 {
		goto L
	}
	aG = h
M:
	cx = m.G1
	if cx == 0 {
		goto N
	}
	V = aC
	aK = U
	W = aF
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	aL = V
	aM = aK
	E = aE
Q:
	v = aL
	X = aM
	aN = aD
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto S
	}
	Y = aN
T:
	cF = m.G1
	aO = 0
	if base.B2i32(cF == aO)|base.B2i32(aG == aO) != 0 {
		goto U
	}
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
b:
	cL = m.G1
	if cL == 0 {
		goto X
	}
c:
	cY = m.G1
	if cY == 1 {
		P = B
		Q = C
		R = D
		S = 0
		goto a
	}
	goto G
J:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	co = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ck
	aC = cp
	U = cl
	aD = cm
	aE = cn
	aF = co
	goto K
Y:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	goto c
L:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = cw
	goto M
N:
	cy = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if cy != 0 {
		goto Z
	}
	aI = U
aa:
	aJ = d + 60
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	V = base.B2i32(cA <= 0)
	aK = aI
	W = aJ
	goto O
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5863(m, cz, aH)
	a = m.M
	b = m.StepsLeft
	aI = aH
	goto aa
P:
	if V != 0 {
		goto b
	}
	aL = 16
	aM = 0
	E = d + 48
	goto Q
S:
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+v-16)))
	Y = cE
	goto T
U:
	m.StepsLeft = b - 1
	Fn10539(m, Y)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto Y
	}
	goto V
W:
	cI = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = cI + v
	aQ = *(*int32)(unsafe.Add(a, uint32(aP-12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn5863(m, aQ, cJ-aQ)
	a = m.M
	b = m.StepsLeft
	Z = X + 1
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	cK = base.B2i32(Z < aR)
	if Z < aR {
		v = v + 24
		X = Z
		aN = cK
		goto R
	}
	goto b
X:
	cM = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn5863(m, aS, cM-aS)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(d+48)))
	cO = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5863(m, cN, cO*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, d, 108)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto I
r:
	aT = c + 104
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	F = base.B2i32(aU == 0)
	G = aT
	H = aU
	goto s
t:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 1) != 0 {
		goto ab
	}
ac:
	dN = m.G1
	if dN == 0 {
		goto ad
	}
ae:
	goto u
ab:
	k = 0
	c3 = m.G1
	if c3 == 2 {
		goto af
	}
	e = H
	aW = k
	aa = k
	aX = k
	aY = k
	aZ = k
ag:
	de = m.G1
	if de == 2 {
		goto ah
	}
	a0 = k
ai:
	dl = m.G1
	if dl == 0 {
		goto aj
	}
	ab = aW
	a4 = aa
	ac = aZ
ak:
	dp = m.G1
	if dp == 0 {
		goto al
	}
	a5 = ab
	a6 = a4
	I = aY
am:
	w = a5
	ad = a6
	a7 = aX
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = m.G1
	if dq == 0 {
		goto ao
	}
	ae = a7
ap:
	dt = m.G1
	a8 = 0
	if base.B2i32(dt == a8)|base.B2i32(a0 == a8) != 0 {
		goto aq
	}
ar:
	dv = m.G1
	if dv == 0 {
		goto as
	}
d:
	dz = m.G1
	if dz == 0 {
		goto at
	}
e:
	bd = 1
	dM = m.G1
	if dM == bd {
		P = F
		Q = G
		R = H
		S = bd
		goto a
	}
	goto ac
af:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	da = *(*int32)(unsafe.Add(a, uint32(l)+12))
	db = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = c8
	aW = dd
	aa = c9
	aX = da
	aY = db
	aZ = dc
	goto ag
au:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ac
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
	goto e
ah:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a0 = dk
	goto ai
aj:
	dm = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if dm != 0 {
		goto av
	}
	a2 = aa
aw:
	a3 = e + 60
	do = *(*int32)(unsafe.Add(a, uint32(a3)))
	ab = base.B2i32(do <= 0)
	a4 = a2
	ac = a3
	goto ak
av:
	dn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn5863(m, dn, a1)
	a = m.M
	b = m.StepsLeft
	a2 = a1
	goto aw
al:
	if ab != 0 {
		goto d
	}
	a5 = 16
	a6 = 0
	I = e + 48
	goto am
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+w-16)))
	ae = ds
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10539(m, ae)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto au
	}
	goto ar
as:
	dw = *(*int32)(unsafe.Add(a, uint32(I)))
	a9 = dw + w
	ba = *(*int32)(unsafe.Add(a, uint32(a9-12)))
	dx = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	Fn5863(m, ba, dx-ba)
	a = m.M
	b = m.StepsLeft
	af = ad + 1
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	dy = base.B2i32(af < bb)
	if af < bb {
		w = w + 24
		ad = af
		a7 = dy
		goto an
	}
	goto d
at:
	dA = *(*int32)(unsafe.Add(a, uint32(e+44)))
	bc = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn5863(m, bc, dA-bc)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint32(e+48)))
	dC = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn5863(m, dB, dC*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, e, 108)
	a = m.M
	b = m.StepsLeft
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto ae
v:
	be = c + 12
	dP = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dP&-4101 | 4
	dQ = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(c+72))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+68))) = dQ
	bf = c + 84
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	J = base.B2i32(bg == 0)
	K = bf
	L = bg
	goto w
x:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(u == 2) != 0 {
		goto ax
	}
ay:
	eD = m.G1
	if eD == 0 {
		goto az
	}
aA:
	goto y
ax:
	o = 0
	dT = m.G1
	if dT == 2 {
		goto aB
	}
	f = L
	bi = o
	ag = o
	bj = o
	bk = o
	bl = o
aC:
	d4 = m.G1
	if d4 == 2 {
		goto aD
	}
	bm = o
aE:
	eb = m.G1
	if eb == 0 {
		goto aF
	}
	ah = bi
	bq = ag
	ai = bl
aG:
	ef = m.G1
	if ef == 0 {
		goto aH
	}
	br = ah
	bs = bq
	N = bk
aI:
	x = br
	aj = bs
	bt = bj
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = m.G1
	if eg == 0 {
		goto aK
	}
	ak = bt
aL:
	ej = m.G1
	bu = 0
	if base.B2i32(ej == bu)|base.B2i32(bm == bu) != 0 {
		goto aM
	}
aN:
	el = m.G1
	if el == 0 {
		goto aO
	}
f:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
g:
	eC = m.G1
	if eC == 1 {
		P = J
		Q = K
		R = L
		S = 2
		goto a
	}
	goto ay
aB:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = dY
	bi = d3
	ag = dZ
	bj = d0
	bk = d1
	bl = d2
	goto aC
aQ:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ai
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 24
	goto g
aD:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bm = ea
	goto aE
aF:
	ec = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if ec != 0 {
		goto aR
	}
	bo = ag
aS:
	bp = f + 60
	ee = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = base.B2i32(ee <= 0)
	bq = bo
	ai = bp
	goto aG
aR:
	ed = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bn = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn5863(m, ed, bn)
	a = m.M
	b = m.StepsLeft
	bo = bn
	goto aS
aH:
	if ah != 0 {
		goto f
	}
	br = 16
	bs = 0
	N = f + 48
	goto aI
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(N)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+x-16)))
	ak = ei
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10539(m, ak)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aQ
	}
	goto aN
aO:
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	bv = em + x
	bw = *(*int32)(unsafe.Add(a, uint32(bv-12)))
	en = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.StepsLeft = b - 1
	Fn5863(m, bw, en-bw)
	a = m.M
	b = m.StepsLeft
	al = aj + 1
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	eo = base.B2i32(al < bx)
	if al < bx {
		x = x + 24
		aj = al
		bt = eo
		goto aJ
	}
	goto f
aP:
	eq = *(*int32)(unsafe.Add(a, uint32(f+44)))
	by = *(*int32)(unsafe.Add(a, uint32(f+32)))
	m.StepsLeft = b - 1
	Fn5863(m, by, eq-by)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(f+48)))
	es = *(*int32)(unsafe.Add(a, uint32(f+56)))
	m.StepsLeft = b - 1
	Fn5863(m, er, es*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, f, 108)
	a = m.M
	b = m.StepsLeft
	goto g
az:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto aA
z:
	bz = c + 88
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA != 0 {
		goto aT
	}
aU:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = bB
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	bC = c + 104
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	am = base.B2i32(bD == bB)
	an = bC
	ao = bD
	goto A
aT:
	eF = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn5863(m, bA, eF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	goto aU
B:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(u == 3) != 0 {
		goto aV
	}
aW:
	fs = m.G1
	if fs == 0 {
		goto aX
	}
aY:
	goto C
aV:
	r = 0
	eI = m.G1
	if eI == 2 {
		goto aZ
	}
	g = ao
	bF = r
	ap = r
	bG = r
	bH = r
	bI = r
a0:
	eT = m.G1
	if eT == 2 {
		goto a1
	}
	bJ = r
a2:
	e0 = m.G1
	if e0 == 0 {
		goto a3
	}
	aq = bF
	bN = ap
	ar = bI
a4:
	e4 = m.G1
	if e4 == 0 {
		goto a5
	}
	bO = aq
	bP = bN
	O = bH
a6:
	y = bO
	as = bP
	bQ = bG
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = m.G1
	if e5 == 0 {
		goto a8
	}
	at = bQ
a9:
	e8 = m.G1
	bR = 0
	if base.B2i32(e8 == bR)|base.B2i32(bJ == bR) != 0 {
		goto ba
	}
bb:
	fa = m.G1
	if fa == 0 {
		goto bc
	}
h:
	fe = m.G1
	if fe == 0 {
		goto bd
	}
i:
	fr = m.G1
	if fr == 1 {
		P = am
		Q = an
		R = ao
		S = 3
		goto a
	}
	goto aW
aZ:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 24
	eM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(s)))
	eO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = eN
	bF = eS
	ap = eO
	bG = eP
	bH = eQ
	bI = eR
	goto a0
be:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ar
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	goto i
a1:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bJ = eZ
	goto a2
a3:
	e1 = *(*int32)(unsafe.Add(a, uint32(g+52)))
	if e1 != 0 {
		goto bf
	}
	bL = ap
bg:
	bM = g + 60
	e3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	aq = base.B2i32(e3 <= 0)
	bN = bL
	ar = bM
	goto a4
bf:
	e2 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bK = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn5863(m, e2, bK)
	a = m.M
	b = m.StepsLeft
	bL = bK
	goto bg
a5:
	if aq != 0 {
		goto h
	}
	bO = 16
	bP = 0
	O = g + 48
	goto a6
a8:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+y-16)))
	at = e7
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn10539(m, at)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto be
	}
	goto bb
bc:
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	bS = fb + y
	bT = *(*int32)(unsafe.Add(a, uint32(bS-12)))
	fc = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.StepsLeft = b - 1
	Fn5863(m, bT, fc-bT)
	a = m.M
	b = m.StepsLeft
	au = as + 1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	fd = base.B2i32(au < bU)
	if au < bU {
		y = y + 24
		as = au
		bQ = fd
		goto a7
	}
	goto h
bd:
	ff = *(*int32)(unsafe.Add(a, uint32(g+44)))
	bV = *(*int32)(unsafe.Add(a, uint32(g+32)))
	m.StepsLeft = b - 1
	Fn5863(m, bV, ff-bV)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(g+48)))
	fh = *(*int32)(unsafe.Add(a, uint32(g+56)))
	m.StepsLeft = b - 1
	Fn5863(m, fg, fh*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, g, 108)
	a = m.M
	b = m.StepsLeft
	goto i
aX:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	goto aY
D:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto E
}
func Fn6475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, h, d, v int32
	var ac, ad, I, aJ, aK, aL, aM, aN, aO, aP, i, aQ, aR, J, ae, aS int32
	var K, af, aT, aU, y, j, aV, aW, L, ag, aX, ah, aY, aZ, z, ai int32
	var aj, a0, ak, w, A, a1, al, N, a2, a3, a4, a5, a6, l, a7, a8 int32
	var a9, ba, bb, bc, B, O, P, Q, R, am, bd, be, bf, bg, bh, bi int32
	var bj, an, bk, bl, S, bm, ao, bn, bo, ap, bp, bq, br, bs, bt, bu int32
	var bv, n, bw, bx, by, aq, bz, T, bA, c, C, D, bB, ar, bC, bD int32
	var U, as, bE, e, V, f, g, bF, bG, bH, E, bI, F, bJ, bK, bL int32
	var W, bM, bN, bO, G, bP, X, Y, H, Z, aa, bQ, at, au, av, aw int32
	var ax, bR, bS, ab, bT, bU, bV, o, p, q, r, s, t, bW, bX, bY int32
	var bZ, b0, b1, u, b2, b3, b4 int32
	x = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	h = l0
	d = l1
	v = l2
	ac = x
	ad = x
	I = x
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	i = x
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	y = ac
	j = ad
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	w = y
	A = I
k:
	a1 = m.G1
	al = 0
	if base.B2i32(a1 == al)|base.B2i32(i == al) != 0 {
		goto l
	}
	T = v
m:
	bA = m.G1
	if bA == 0 {
		X = h
		Y = d
		H = T
		Z = w
		aa = A
		goto b
	}
	c = T
	C = w
	D = A
n:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	e = h
	V = d
	f = C
	g = D
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	E = V
t:
	bI = m.G1
	if base.B2i32(bI == 0)&base.B2i32(E == 2) != 0 {
		X = e
		Y = E
		H = c
		Z = f
		aa = g
		goto b
	}
	F = E
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 3) != 0 {
		goto v
	}
	W = F
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 4) != 0 {
		goto x
	}
	G = W
y:
	bP = m.G1
	if base.B2i32(bP == 0)&base.B2i32(G != 2) != 0 {
		F = G
		goto u
	}
	X = e
	Y = G
	H = c
	Z = f
	aa = g
b:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	at = X
	au = Y
	av = H
	aw = Z
	ax = aa
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	ab = at
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 5) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = aD
	d = aI
	v = aE
	ac = aF
	ad = aG
	I = aH
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 24
	m.StepsLeft = b
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	i = aP
	goto g
h:
	aR = m.G0
	J = 16
	ae = aR - J
	m.G0 = ae
	aS = m.G0
	K = aS - J
	m.G0 = K
	m.StepsLeft = b - 1
	af = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	aT = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	aU = Fn10862(m, aT)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + J
	y = base.B2i32(aU != 0)
	j = ae
	goto i
j:
	if y != 0 {
		c = v
		C = y
		D = I
		goto n
	}
	aW = m.G0
	L = aW - 16
	m.G0 = L
	m.StepsLeft = b - 1
	ag = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ag
	aX = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn10886(m, aX)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto G
	}
	z = 0
H:
	m.G0 = L + 16
	ai = 0
	aj = base.B2i32(z&1 == ai)
	if aj == ai {
		goto I
	}
	m.StepsLeft = b - 1
	a0 = Fn10035(m, z)
	a = m.M
	b = m.StepsLeft
	ak = a0
J:
	w = ak
	A = aj
	goto k
G:
	aY = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	z = aZ
	goto H
I:
	ak = z<<8 | 14
	goto J
l:
	N = 0
	a2 = m.G1
	if a2 == 2 {
		goto K
	}
	B = v
	O = w
	P = h
	Q = d
	R = N
	am = N
L:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	an = N
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	S = am
P:
	bm = m.G1
	ao = 0
	if base.B2i32(bm == ao)|base.B2i32(an == ao) != 0 {
		goto Q
	}
	ap = B
R:
	bp = m.G1
	if bp == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		o = h
		p = d
		q = v
		r = w
		s = A
		t = 0
		goto a
	}
	T = aq
	goto m
K:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	B = a7
	O = a8
	P = a9
	Q = ba
	R = bb
	am = bc
	goto L
T:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	aq = 0
	goto c
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	an = bj
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	S = bl
	goto P
Q:
	m.StepsLeft = b - 1
	bn = Fn4933(m, B, O, P, Q, R, S)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto T
	}
	ap = bn
	goto R
S:
	aq = ap
	goto c
o:
	m.StepsLeft = b - 1
	Fn6599(m, h, d, j, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bC = m.G1
	if bC == ar {
		o = h
		p = d
		q = c
		r = C
		s = D
		t = ar
		goto a
	}
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if U == 0 {
		at = U
		au = d
		av = c
		aw = C
		ax = D
		goto A
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = U
	V = as
	f = bE
	g = as & 1
	goto r
s:
	m.StepsLeft = b - 1
	bG = Fn6365(m, f, e, g, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = e
		p = V
		q = c
		r = f
		s = g
		t = 2
		goto a
	}
	E = bG
	goto t
v:
	m.StepsLeft = b - 1
	bK = Fn11114(m, F)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = e
		p = F
		q = c
		r = f
		s = g
		t = 3
		goto a
	}
	W = bK
	goto w
x:
	m.StepsLeft = b - 1
	bN = Fn6365(m, f, e, g, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = e
		p = W
		q = c
		r = f
		s = g
		t = 4
		goto a
	}
	G = bN
	goto y
z:
	m.G0 = j + 16
	m.StepsLeft = b
	return H
B:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bS
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, ab, 25266829, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = ab
		p = au
		q = av
		r = aw
		s = ax
		t = 5
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aX, aY, aZ, a0, a1, k, a2, a3, a4, a5, a6, l, n, N, am int32
	var r, a7, a8, a9, ba, bb, bc, bd, o, be, bf, O, E, bg, an, bh int32
	var bi, P, bj, F, bk, bl, ao, g, G, bm, bn, bo, Q, ap, bp, aq int32
	var bq, br, ar, bs, as, R, at, bt, bu, s, t, u, bv, H, bw, bx int32
	var by, bz, bA, d, bB, bC, bD, bE, bF, bG, bH, bI, S, T, U, V int32
	var W, au, av, aw, bJ, bK, bL, bM, bN, bO, bP, ax, bQ, bR, X, Y int32
	var bS, bT, ay, I, Z, aa, ab, bU, az, bV, bW, aA, bX, bY, bZ, b0 int32
	var b1, b2, b3, e, b4, b5, b6, aB, aC, b7, ac, b8, J, p, v, w int32
	var b9, ca, cb, aD, aE, ad, cc, aF, cd, ce, cf, cg, ch, ae, ci, aG int32
	var cj, ck, cl, cm, cn, co, cp, aH, cq, aI, cr, K, cs, aJ, aK, ct int32
	var cu, c, cv, aL, aM, aN, cw, aO, cx, cy, cz, cA, cB, cC, cD, af int32
	var cE, cF, cG, ag, cH, aP, L, ah, ai, aj, cI, aQ, aR, aS, aT, cJ int32
	var cK, ak, cL, cM, cN, x, y, z, A, B, cO, cP, cQ, cR, cS, cT int32
	var q, cU, cV, cW int32
	var cX, h, cY, i, cZ, c0, j, aU, aV, f, al, aW, C int64
	D = 0
	aX = m.G1
	if aX == 2 {
		goto f
	}
	l = l0
	n = l1
	N = D
	h = 0
	am = D
	r = D
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	o = D
i:
	be = m.G1
	if be == 0 {
		goto j
	}
	E = am
k:
	bg = m.G1
	an = 0
	if base.B2i32(bg == an)|base.B2i32(o == an) != 0 {
		goto l
	}
	P = N
m:
	bj = m.G1
	if bj != 0 {
		goto n
	}
	F = base.B2i32(P == 0)
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	g = l
	G = F
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	s = n
	t = G
	u = r
s:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	ac = g
u:
	b8 = m.G1
	if b8 == 0 {
		L = ac
		ah = s
		ai = t
		al = h
		aj = u
		goto c
	}
	J = ac
	p = s
	v = t
	w = u
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	i = h
x:
	cb = m.G1
	if cb == 0 {
		goto y
	}
	ad = J
z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
	aP = ad
B:
	L = aP
	ah = p
	ai = v
	al = i
	aj = w
c:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aQ = L
	aR = ah
	aS = ai
	aW = al
	aT = aj
D:
	cJ = m.G1
	if cJ == 0 {
		goto E
	}
	ak = aQ
F:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 4) != 0 {
		goto G
	}
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 28
	a1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cX = *(*int64)(unsafe.Add(a, uint32(k)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = a2
	n = a6
	N = a3
	h = cX
	am = a4
	r = a5
	goto g
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = B
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = A
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 28
	m.StepsLeft = b
	return 0
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	o = bd
	goto i
j:
	bf = m.G0
	O = bf - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = n
	E = O
	goto k
l:
	m.StepsLeft = b - 1
	bh = Fn6431(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		x = l
		y = n
		z = N
		C = h
		A = r
		B = 0
		goto a
	}
	P = bh
	goto m
n:
	F = P
	goto o
p:
	if F != 0 {
		aQ = l
		aR = n
		aS = F
		aW = h
		aT = r
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	g = ao
	G = base.B2i32(ao == 0)
	goto q
r:
	if G != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn&31 == 11 {
		J = g
		p = n
		v = G
		w = r
		goto v
	}
d:
	bo = m.G0
	Q = bo - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	ap = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	bp = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	aq = Fn10886(m, bp)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto J
	}
	ar = 0
K:
	m.G0 = Q + 16
	bs = m.G0
	as = 16
	R = bs - as
	m.G0 = R
	m.StepsLeft = b - 1
	at = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	bt = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	bu = Fn10861(m, bt)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + as
	s = ar
	t = E + 12
	u = base.B2i32(bu != 0)
	goto s
J:
	bq = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+32)))
	ar = br
	goto K
t:
	H = 0
	bw = m.G1
	if bw == 2 {
		goto L
	}
	S = g
	T = s
	U = 1
	V = t
	W = u
	au = H
	av = H
	aw = H
M:
	bJ = m.G1
	if bJ == 2 {
		goto N
	}
	ax = H
O:
	bQ = m.G1
	if bQ == 0 {
		goto P
	}
	I = W
	Z = au
	aa = av
	ab = aw
Q:
	bU = m.G1
	az = 0
	if base.B2i32(bU == az)|base.B2i32(ax == az) != 0 {
		goto R
	}
	aA = I
S:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	b7 = m.G1
	if b7 == aC {
		x = g
		y = s
		z = t
		C = h
		A = u
		B = aC
		goto a
	}
	ac = aB
	goto u
L:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 32
	bA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	S = bB
	T = bC
	U = bD
	V = bE
	W = bF
	au = bI
	av = bG
	aw = bH
	goto M
U:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 32
	aB = 0
	goto e
N:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ax = bP
	goto O
P:
	bR = m.G0
	X = bR - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	bS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	if W != 0 {
		goto V
	}
	ay = 0
W:
	I = ay
	Z = bT
	aa = X
	ab = Y
	goto Q
V:
	ay = 3
	goto W
R:
	m.StepsLeft = b - 1
	bV = Fn11102(m, ab, S, T, U, V, I, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto U
	}
	aA = bV
	goto S
T:
	m.G0 = aa + 16
	aB = aA
	goto e
w:
	m.StepsLeft = b - 1
	cY = Fn6611(m, J, p, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		x = J
		y = p
		z = v
		C = h
		A = w
		B = 2
		goto a
	}
	i = cY
	goto x
y:
	aD = base.B2i32(2147483647 < uint64(i+1073741824))
	if aD != 0 {
		ad = aD
		goto z
	}
	aE = 1
	L = base.I32_wrap_i64(i)<<(uint(aE)%32) | aE
	ah = p
	ai = v
	al = i
	aj = w
	goto c
A:
	aF = 0
	cd = m.G1
	if cd == 2 {
		goto X
	}
	j = i
	aG = aF
	aU = 0
Y:
	cj = m.G1
	if cj == 2 {
		goto Z
	}
	aH = aF
aa:
	cq = m.G1
	if cq == 0 {
		goto ab
	}
	K = aG
	f = aU
ac:
	cs = m.G1
	aJ = 0
	if base.B2i32(cs == aJ)|base.B2i32(aH == aJ) != 0 {
		goto ad
	}
	c = K
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cH = m.G1
	if cH == 1 {
		x = ad
		y = p
		z = v
		C = i
		A = w
		B = 3
		goto a
	}
	aP = ag
	goto B
X:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ch)))
	cZ = *(*int64)(unsafe.Add(a, uint32(ae)))
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	j = cZ
	aG = ci
	aU = c0
	goto Y
ag:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(af))) = j
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	ag = 0
	goto b
Z:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aH = cp
	goto aa
ab:
	if !(uint64(j+1073741824) <= 2147483647) {
		aV = j >> 63
		cr = *(*int32)(unsafe.Add(a, _consts[28]))
		K = cr
		f = aV ^ j - aV
		goto ac
	}
	aI = 1
	ag = base.I32_wrap_i64(j)<<(uint(aI)%32) | aI
	goto b
ad:
	aK = 1
	m.StepsLeft = b - 1
	ct = Fn4236(m, K, 2, aK)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aK {
		goto ag
	}
	c = ct
	goto ae
af:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&16384 != 0 {
		goto ah
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = f
	if 4294967296 <= uint64(f) {
		goto ai
	}
	aO = base.B2i32(base.I32_wrap_i64(f) != 0)
aj:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aO
ak:
	if j < 0 {
		goto al
	}
am:
	ag = c
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto an
	}
	aM = 0
ao:
	if 4294967296 <= uint64(f) {
		goto ap
	}
	aN = aM
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL&-16744449 | aN
	goto ak
an:
	aM = 32768
	goto ao
ap:
	aN = 65536
	goto aq
ai:
	aO = 2
	goto aj
al:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cx & -8193
	goto am
C:
	m.G0 = E + 16
	m.StepsLeft = b
	return L
E:
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = cK
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, ak, 25229720, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		x = ak
		y = aR
		z = aS
		C = aW
		A = aT
		B = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aR, aS, aT, aU, aV, d, aW, aX, aY, aZ, a0, a1, a2, a3, c int32
	var E, ai, F, aj, G, H, I, a4, a5, a6, a7, a8, a9, ba, h, bb int32
	var ak, bc, l, n, bd, al, be, am, i, bf, bg, bh, bi, bj, o, bk int32
	var bl, bm, bn, bo, an, ao, ap, X, J, bp, bq, br, bs, bt, bu, bv int32
	var K, bw, bx, aq, by, bz, p, L, N, bA, ar, bB, as, bC, bD, Y int32
	var bE, O, bF, at, P, bG, bH, au, bI, q, bJ, av, aw, Z, aa, bK int32
	var bL, bM, ax, bN, ay, bO, ab, ac, ad, ae, bP, bQ, bR, bS, bT, bU int32
	var r, bV, bW, bX, az, bY, g, bZ, aA, b0, aB, b1, b2, Q, R, s int32
	var j, k, b3, b4, aC, b5, S, b6, T, b7, t, U, af, ag, b8, b9 int32
	var ca, aD, cb, cc, cd, ce, V, W, u, cf, cg, ch, v, ci, aE, aF int32
	var aG, aH, aI, aJ, cj, aK, aL, aM, aN, aO, aP, aQ, ck, cl, ah, cm int32
	var cn, co, w, x, y, z, A, B, C, D, cp, cq, cr, cs, ct, cu int32
	var e, cv, cw, cx int32
	f = 0
	aR = m.G1
	if aR == 2 {
		goto d
	}
	c = l0
	E = l1
	ai = f
	F = f
	aj = f
	G = f
	H = f
	I = f
e:
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	h = f
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	l = ai
	n = aj
i:
	bd = m.G1
	if n != 0 {
		goto j
	}
	al = 1
k:
	if al != 0 {
		goto l
	}
	aK = c
	aL = l
	aM = F
	aN = n
	aO = G
	aP = H
	aQ = I
m:
	ck = m.G1
	if ck == 0 {
		goto n
	}
	ah = aK
o:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 4) != 0 {
		goto p
	}
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aW
	E = a3
	ai = aX
	F = aY
	aj = aZ
	G = a0
	H = a1
	I = a2
	goto e
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = D
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 32
	m.StepsLeft = b
	return 0
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ba
	goto g
h:
	ak = c + 8
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	l = ak
	n = base.B2i32(bc == 0)
	goto i
j:
	al = bd
	goto k
l:
	be = m.G1
	am = 0
	if base.B2i32(be == am)|base.B2i32(h == am) != 0 {
		goto s
	}
	g = n
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	Q = l
	R = F
	s = G
	j = H
	k = I
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	S = Q
x:
	b6 = m.G1
	if b6 != 0 {
		goto y
	}
	T = base.B2i32(S == 2)
z:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	t = c
B:
	U = S
	af = T
	ag = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	aD = U
E:
	cb = m.G1
	if cb == 0 {
		goto F
	}
	V = aD
	W = af
	u = ag
G:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	v = V
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aF = W
K:
	aG = t
	aH = v
	aI = aF
	aJ = u
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	aK = aG
	aL = aH
	aM = aI
	aN = g
	aO = aJ
	aP = j
	aQ = k
	goto m
s:
	i = 0
	bf = m.G1
	if bf == 2 {
		goto N
	}
	an = i
	ao = i
	ap = i
	X = i
	J = i
O:
	bp = m.G1
	if bp == 2 {
		goto P
	}
	K = i
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	p = an
	L = ao
	N = ap
S:
	bA = m.G1
	if L != 0 {
		goto T
	}
	ar = 1
U:
	if ar != 0 {
		goto V
	}
	O = p
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	P = L
Y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(K == 1) != 0 {
		goto Z
	}
	q = O
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	Z = P
	aa = J
ac:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(K == 2) != 0 {
		goto ad
	}
	ax = X
ae:
	bN = m.G1
	if bN == 0 {
		goto af
	}
ag:
	ay = q
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bY = m.G1
	if bY == 1 {
		w = c
		x = l
		y = F
		z = n
		A = G
		B = H
		C = I
		D = 0
		goto a
	}
	g = az
	goto t
N:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = bk
	ao = bo
	ap = bl
	X = bn
	J = bm
	goto O
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ae
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = X
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	az = 0
	goto c
P:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	K = bv
	goto Q
R:
	bx = m.G0
	aq = bx - 16
	m.G0 = aq
	by = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	bz = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	p = by
	L = base.B2i32(bz == 0)
	N = aq
	goto S
T:
	ar = bA
	goto U
V:
	bB = m.G1
	as = 0
	if base.B2i32(bB == as)|base.B2i32(K == as) != 0 {
		goto aj
	}
	Y = p
ak:
	bE = m.G1
	if bE == 0 {
		ay = Y
		goto ah
	}
	O = Y
	goto W
aj:
	m.StepsLeft = b - 1
	bC = Fn5665(m, p, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ab = p
		ac = L
		ad = J
		ae = 0
		goto b
	}
	Y = bC
	goto ak
X:
	m.StepsLeft = b - 1
	at = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = at
	P = at
	goto Y
Z:
	m.StepsLeft = b - 1
	bH = Fn5664(m, P, O, 7, 24)
	a = m.M
	b = m.StepsLeft
	au = 1
	bI = m.G1
	if bI == au {
		ab = O
		ac = P
		ad = J
		ae = au
		goto b
	}
	q = bH
	goto aa
ab:
	av = q + 20
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = q + 12
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	Z = av
	aa = aw
	goto ac
ad:
	m.StepsLeft = b - 1
	bL = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ab = q
		ac = Z
		ad = aa
		ae = 2
		goto b
	}
	ax = bL
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	goto ag
ai:
	m.G0 = N + 16
	az = ay
	goto c
u:
	aA = c + 4
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = c + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = b2
	R = b0
	s = b1 & 1
	j = aA
	k = aB
	goto v
w:
	m.StepsLeft = b - 1
	b4 = Fn6365(m, R, Q, s, E)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b5 = m.G1
	if b5 == aC {
		w = c
		x = Q
		y = R
		z = g
		A = s
		B = j
		C = k
		D = aC
		goto a
	}
	S = b4
	goto x
y:
	T = R
	goto z
A:
	if T != 0 {
		aG = c
		aH = S
		aI = T
		aJ = s
		goto L
	}
	t = c + 8
	goto B
D:
	m.StepsLeft = b - 1
	b9 = Fn4046(m, g, U)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		w = t
		x = U
		y = af
		z = g
		A = ag
		B = j
		C = k
		D = 2
		goto a
	}
	aD = b9
	goto E
F:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	V = ce
	W = cc
	u = cd & 1
	goto G
H:
	m.StepsLeft = b - 1
	cg = Fn6365(m, V, W, u, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		w = t
		x = V
		y = W
		z = g
		A = u
		B = j
		C = k
		D = 3
		goto a
	}
	v = cg
	goto I
J:
	aE = base.B2i32(v != 2)
	if v != 2 {
		U = v
		af = aE
		ag = u
		goto C
	}
	aF = aE
	goto K
M:
	m.StepsLeft = b
	return g
n:
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = cl
	goto o
p:
	m.StepsLeft = b - 1
	Fn5099(m, ah, 25198228, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		w = ah
		x = aL
		y = aM
		z = aN
		A = aO
		B = aP
		C = aQ
		D = 4
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, ag, ah, v, e int32
	var g, K, L, w, x, ai, aj, ak, al, am, an, ao, i, ap, aq, y int32
	var z, d, ar, N, as, at, c, au, av, A, aw, ax, O, ay, E, F int32
	var az, P, aA, k, aB, B, C, l, aC, aD, aE, n, aF, aG, D, aH int32
	var aI, aJ, G, aK, aL, Q, H, R, S, aM, aN, aO, aP, aQ, aR, T int32
	var aS, aT, I, J, aU, aV, aW, aX, aY, aZ, a0, a1, U, a2, a3, a4 int32
	var a5, a6, a7, a8, V, a9, ba, bb, bc, bd, o, p, q, r, s, t int32
	var u, be, bf, bg, bh, bi, bj, h, bk, bl, bm int32
	j = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	v = l0
	e = l1
	g = l2
	K = j
	L = j
	w = j
	x = j
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	i = j
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	z = K
	d = L
i:
	ar = m.G1
	N = 0
	if base.B2i32(ar == N)|base.B2i32(i == N) != 0 {
		goto j
	}
	c = v
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	A = z
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	F = A
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	k = F
b:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	B = k
	C = w
	l = x
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	n = B
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	D = C
w:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
	G = e
y:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+276))
	H = Q
	R = base.B2i32(Q == 0)
A:
	if R != 0 {
		goto B
	}
	S = 1
C:
	if S != 0 {
		goto D
	}
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 28
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = ab
	e = ah
	g = ac
	K = ad
	L = ae
	w = af
	x = ag
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = u
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 28
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	i = ao
	goto g
h:
	aq = m.G0
	y = aq - 288
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+280)) = 0
	z = y + 280
	d = y
	goto i
j:
	m.StepsLeft = b - 1
	as = Fn6638(m, v, e, z)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		o = v
		p = e
		q = g
		r = z
		s = w
		t = x
		u = 0
		goto a
	}
	c = as
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = c
	av = *(*int32)(unsafe.Add(a, uint32(d)+280))
	A = base.B2i32(av == 0)
	goto m
n:
	if A != 0 {
		k = A
		goto b
	}
	ax = base.B2i32(c == 0)
	if c == 0 {
		k = ax
		goto b
	}
	O = c & 3
	if O != 0 {
		k = O
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = ay & 8
	if E != 0 {
		k = E
		goto b
	}
	F = E
	goto o
p:
	m.StepsLeft = b - 1
	Fn10641(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aA = m.G1
	if aA == P {
		o = c
		p = e
		q = g
		r = F
		s = w
		t = x
		u = P
		goto a
	}
	goto q
r:
	B = d + 16
	C = d + 272
	l = d + 276
	goto s
t:
	m.StepsLeft = b - 1
	aD = Fn9615(m, c, B, 256, C, l)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = c
		p = e
		q = g
		r = B
		s = C
		t = l
		u = 2
		goto a
	}
	n = aD
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+272))
	D = aG
	goto w
x:
	m.StepsLeft = b - 1
	aI = Fn6349(m, n, D, e, g)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = e
		q = g
		r = n
		s = D
		t = l
		u = 3
		goto a
	}
	G = aI
	goto y
z:
	H = g
	R = n
	goto A
B:
	S = aK
	goto C
D:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	goto E
G:
	aN = m.G1
	if aN == 2 {
		goto I
	}
	I = c
	J = H
J:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto K
	}
	U = 0
L:
	if base.B2i32(aU == 0)|base.B2i32(U == 0) != 0 {
		goto M
	}
c:
	bc = m.G1
	if bc == 1 {
		o = c
		p = G
		q = H
		r = n
		s = D
		t = l
		u = 4
		goto a
	}
	goto H
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	I = aS
	J = aT
	goto J
N:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = I
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = J
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	goto c
K:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	U = a1
	goto L
M:
	m.StepsLeft = b - 1
	Fn9614(m, I, J)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 284
	m.G0 = d + 288
	m.StepsLeft = b
	return G
}
func Fn6687(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, P, Q, R, S, t, T, U, V, c, g, z, W, X, Y int32
	var Z, aa, ab, ac, h, ad, e, ae, af, A, B, C, n, f, ag, u int32
	var D, ah, E, ai, aj, ak, F, al, d, i, am, G, an, H, I, ao int32
	var ap, j, k, aq, J, ar, as, v, w, at, au, o, av, aw, ax, K int32
	var L, N, ay, az, x, aA, aB, aC, p, q, r, s, aD, aE, aF, aG int32
	var aH, aI, y, aJ, aK, aL int32
	l = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	c = l0
	g = l
	z = l
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	h = l
g:
	ad = m.G1
	if ad != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	C = l
	n = g
	f = e
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
m:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(h == E) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	j = n
	k = f
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	v = j
	w = k
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	o = c
x:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	K = o
	L = v
	N = w
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	x = K
D:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	aC = m.G1
	if aC == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+4))
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = T
	g = V
	z = U
	goto e
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = s
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	m.StepsLeft = b
	return 0
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	h = ac
	goto g
h:
	e = z
	goto i
j:
	if e != 0 {
		j = g
		k = e
		goto b
	}
	if c&3 != 0 {
		j = g
		k = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		j = g
		k = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = A & -2
	C = B
	n = A
	f = B
	goto k
l:
	u = C
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27762560 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if D != 0 {
		u = D
		goto H
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27762560)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = c
		q = n
		r = f
		s = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	F = c + 20
	if n&1 == 0 {
		goto I
	}
	d = F
J:
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if i&512 != 0 {
		v = i
		w = f
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if am != 0 {
		K = c
		L = i
		N = f
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == 0 {
		goto c
	}
	if i&2 != 0 {
		goto K
	}
	H = i
L:
	if H&4 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if ao != ap {
		goto M
	}
	m.StepsLeft = b - 1
	Fn12770(m, I-24)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 8589934592
	m.StepsLeft = b
	return c
I:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	d = al
	goto J
K:
	m.StepsLeft = b - 1
	Fn12771(m, G)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = an
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	goto c
s:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25219230)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		p = c
		q = j
		r = k
		s = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = *(*int32)(unsafe.Add(a, _consts[64]))
	o = au
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, o, 25376305, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		p = o
		q = v
		r = w
		s = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	az = *(*int32)(unsafe.Add(a, _consts[65]))
	x = az
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, x, 25377605, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = x
		q = L
		r = N
		s = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ai, aj, ak, al, am, g, an, ao, ap, aq, ar, v, j, L, N int32
	var O, as, at, au, av, aw, ax, ay, w, az, aA, P, x, Q, b, k int32
	var h, R, aB, aC, l, aD, S, aE, aF, y, aG, z, A, B, aH, aI int32
	var aJ, aK, aL, aM, C, aN, n, aO, aP, aQ, aR, aS, aT, aU, T, aV int32
	var D, U, E, aW, V, aX, aY, W, aZ, a0, a1, a2, a3, a4, a5, F int32
	var a6, a7, a8, G, X, a9, Y, ba, Z, aa, ab, bb, bc, bd, be, bf int32
	var bg, i, bh, bi, bj int32
	var d, e, o, p, q, r, s, t, u, ac, ad, ae, bk, bl, af, ag int64
	var H, I, ah, J, K int64
	f = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	v = l0
	j = l2
	L = f
	N = f
	O = f
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	w = f
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	b = L
	k = N
	h = O
	R = f
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	l = v
j:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(w == S) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	y = l
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	A = y
	B = h
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(w == 1) != 0 {
		goto q
	}
	Y = B
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = an
	j = ao
	L = ap
	N = ar
	O = aq
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	m.StepsLeft = c
	return 0
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = ay
	goto f
g:
	aA = m.G0
	P = aA - 48
	m.G0 = P
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = x + 16
	b = P
	k = Q
	h = x
	R = base.B2i32(uint32(Q) < uint32(x))
	goto h
i:
	if base.B2i32(R == 0)&base.B2i32(uint32(k) <= uint32(l1)) != 0 {
		y = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aC
	goto j
k:
	m.StepsLeft = c - 1
	Fn5099(m, l, 25359034, b)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		Z = l
		aa = h
		ab = 0
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = y + h
	d = *(*int64)(unsafe.Add(a, uint32(z)+8))
	e = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	o = 8
	p = 4278190080
	q = 24
	r = 16711680
	s = 40
	t = 65280
	u = 56
	ac = int64(uint64(e)>>(uint(o)%64))&p | int64(uint64(e)>>(uint(q)%64))&r | (int64(uint64(e)>>(uint(s)%64))&t | int64(uint64(e)>>(uint(u)%64))) | (e&r<<(uint(q)%64) | e&p<<(uint(o)%64) | (e&t<<(uint(s)%64) | e<<(uint(u)%64)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = d<<(uint(u)%64) | d&t<<(uint(s)%64) | (d&p<<(uint(o)%64) | d&r<<(uint(q)%64)) | (int64(uint64(d)>>(uint(q)%64))&r | int64(uint64(d)>>(uint(o)%64))&p | (int64(uint64(d)>>(uint(s)%64))&t | int64(uint64(d)>>(uint(u)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	A = b + 16
	B = z
	goto p
q:
	ae = 0
	aI = m.G1
	if aI == 2 {
		goto t
	}
	n = A
	af = ae
	ag = ae
u:
	aO = m.G1
	if aO == 2 {
		goto v
	}
	T = 0
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	E = n
	J = af
	K = ag
y:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(T == V) != 0 {
		goto z
	}
	W = E
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = 1
	a9 = m.G1
	if a9 == X {
		Z = A
		aa = B
		ab = X
		goto b
	}
	Y = G
	goto r
t:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	bk = *(*int64)(unsafe.Add(a, uint32(C)+4))
	bl = *(*int64)(unsafe.Add(a, uint32(C)+12))
	n = aN
	af = bl
	ag = bk
	goto u
C:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = K
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = J
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	G = 0
	goto a
v:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	T = aU
	goto w
x:
	H = *(*int64)(unsafe.Add(a, uint32(n)))
	I = *(*int64)(unsafe.Add(a, uint32(n)+8))
	ah = 0
	if I == ah {
		goto D
	}
	D = base.B2i32(I != ah)
E:
	if D == 0 {
		goto F
	}
	E = D
	J = I
	K = H
	goto y
D:
	D = base.B2i32(1073741823 < uint64(H))
	goto E
F:
	U = 1
	G = base.I32_wrap_i64(H)<<(uint(U)%32) | U
	goto a
z:
	m.StepsLeft = c - 1
	aX = Fn4281(m, K, J)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto C
	}
	W = aX
	goto A
B:
	G = W
	goto a
s:
	m.G0 = b + 48
	m.StepsLeft = c
	return Y
}
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ak, al, am, an, ao, g, ap, aq, ar, as, at, w, j, K, L int32
	var N, au, av, aw, ax, ay, az, aA, x, aB, aC, O, y, P, b, k int32
	var h, Q, aD, aE, l, aF, R, aG, aH, z, aI, A, B, C, aJ, aK int32
	var aL, aM, aN, aO, D, aP, n, aQ, aR, aS, aT, aU, aV, aW, S, aX int32
	var E, T, F, aY, U, aZ, a0, V, a1, a2, a3, a4, a5, a6, a7, G int32
	var a8, a9, ba, H, W, bb, X, bc, Y, Z, aa, bd, be, bf, bg, bh int32
	var bi, i, bj, bk, bl int32
	var d, e, o, p, q, r, s, t, u, ab, ac, ad, bm, bn, ae, af int64
	var v, ag, ah, ai, aj, I, J int64
	f = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	w = l0
	j = l2
	K = f
	L = f
	N = f
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	x = f
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	b = K
	k = L
	h = N
	Q = f
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	l = w
j:
	aF = m.G1
	R = 0
	if base.B2i32(aF == R)|base.B2i32(x == R) != 0 {
		goto k
	}
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	z = l
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	B = z
	C = h
p:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(x == 1) != 0 {
		goto q
	}
	X = C
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = ap
	j = aq
	K = ar
	L = at
	N = as
	goto d
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aa
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	m.StepsLeft = c
	return 0
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	x = aA
	goto f
g:
	aC = m.G0
	O = aC - 48
	m.G0 = O
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	P = y + 16
	b = O
	k = P
	h = y
	Q = base.B2i32(uint32(P) < uint32(y))
	goto h
i:
	if base.B2i32(Q == 0)&base.B2i32(uint32(k) <= uint32(l1)) != 0 {
		z = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aE
	goto j
k:
	m.StepsLeft = c - 1
	Fn5099(m, l, 25359034, b)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		Y = l
		Z = h
		aa = 0
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	A = z + h
	d = *(*int64)(unsafe.Add(a, uint32(A)+8))
	e = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	o = 8
	p = 4278190080
	q = 24
	r = 16711680
	s = 40
	t = 65280
	u = 56
	ab = int64(uint64(e)>>(uint(o)%64))&p | int64(uint64(e)>>(uint(q)%64))&r | (int64(uint64(e)>>(uint(s)%64))&t | int64(uint64(e)>>(uint(u)%64))) | (e&r<<(uint(q)%64) | e&p<<(uint(o)%64) | (e&t<<(uint(s)%64) | e<<(uint(u)%64)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = d<<(uint(u)%64) | d&t<<(uint(s)%64) | (d&p<<(uint(o)%64) | d&r<<(uint(q)%64)) | (int64(uint64(d)>>(uint(q)%64))&r | int64(uint64(d)>>(uint(o)%64))&p | (int64(uint64(d)>>(uint(s)%64))&t | int64(uint64(d)>>(uint(u)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	B = b + 16
	C = A
	goto p
q:
	ad = 0
	aK = m.G1
	if aK == 2 {
		goto t
	}
	n = B
	ae = ad
	af = ad
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	S = 0
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	F = n
	I = ae
	J = af
y:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(S == U) != 0 {
		goto z
	}
	V = F
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	W = 1
	bb = m.G1
	if bb == W {
		Y = B
		Z = C
		aa = W
		goto b
	}
	X = H
	goto r
t:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	bm = *(*int64)(unsafe.Add(a, uint32(D)+12))
	bn = *(*int64)(unsafe.Add(a, uint32(D)+4))
	n = aP
	ae = bn
	af = bm
	goto u
C:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = I
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = J
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	H = 0
	goto a
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = aW
	goto w
x:
	v = *(*int64)(unsafe.Add(a, uint32(n)))
	ag = v + 1073741824
	ah = *(*int64)(unsafe.Add(a, uint32(n)+8))
	ai = ah + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(v)))
	aj = 0
	if ai == aj {
		goto D
	}
	E = base.B2i32(ai != aj)
E:
	if E == 0 {
		goto F
	}
	F = E
	I = v
	J = ah
	goto y
D:
	E = base.B2i32(2147483647 < uint64(ag))
	goto E
F:
	T = 1
	H = base.I32_wrap_i64(v)<<(uint(T)%32) | T
	goto a
z:
	m.StepsLeft = c - 1
	aZ = Fn4282(m, I, J)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto C
	}
	V = aZ
	goto A
B:
	H = V
	goto a
s:
	m.G0 = b + 48
	m.StepsLeft = c
	return X
}
func Fn6845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, as, at, au, av, aw, f, ax, ay, az, aA, aB, aC, aD, t, B int32
	var C, R, D, E, F, aE, aF, aG, aH, aI, aJ, aK, i, aL, aM, S int32
	var c, aN, T, u, aO, aP, aQ, aR, aS, k, aT, aU, aV, aW, aX, G int32
	var H, v, U, V, aY, aZ, a0, a1, a2, a3, a4, W, a5, a6, I, X int32
	var a7, a8, a9, J, K, ba, Y, bb, bc, Z, bd, be, bf, bg, bh, bi int32
	var bj, l, bk, bl, bm, aa, bn, d, bo, ab, bp, ac, bq, ad, w, e int32
	var L, br, N, bs, bt, bu, bv, bw, ae, bx, by, x, af, bz, bA, bB int32
	var bC, bD, bE, bF, ag, bG, ah, g, ai, bH, bI, bJ, aj, bK, bL, O int32
	var bM, ak, bN, bO, bP, bQ, bR, bS, bT, al, bU, bV, bW, am, an, bX int32
	var ao, bY, P, ap, bZ, b0, aq, b1, y, z, b2, b3, b4, Q, n, A int32
	var b5, b6, b7, b8, b9, ca, ar, cb, o, p, q, r, s, cc, cd, ce int32
	var cf, cg, ch, h, ci, cj, ck int32
	j = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	t = l0
	B = l1
	C = l2
	R = j
	D = j
	E = j
	F = j
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	i = j
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	c = R
k:
	aN = m.G1
	T = 0
	if base.B2i32(aN == T)|base.B2i32(i == T) != 0 {
		goto l
	}
	d = F
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	w = t
	e = D
	L = E
o:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	ao = w
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	y = ao
	z = L
s:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	n = y
	A = z
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
b:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 4) != 0 {
		goto A
	}
	ar = e
B:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = ax
	B = aD
	C = ay
	R = az
	D = aA
	E = aB
	F = aC
	goto g
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = s
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = b
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = aK
	goto i
j:
	aM = m.G0
	S = aM - 16
	m.G0 = S
	c = S
	goto k
l:
	u = 0
	aO = m.G1
	if aO == 2 {
		goto D
	}
	G = u
	H = 72
	v = 27762704
	U = u
	V = u
E:
	aY = m.G1
	if aY == 2 {
		goto F
	}
	W = u
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	J = U
	K = V
I:
	ba = m.G1
	Y = 0
	if base.B2i32(ba == Y)|base.B2i32(W == Y) != 0 {
		goto J
	}
	Z = v
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		o = t
		p = D
		q = E
		r = F
		s = 0
		goto a
	}
	d = aa
	goto m
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	G = aT
	H = aU
	v = aV
	U = aX
	V = aW
	goto E
M:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	aa = 0
	goto c
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = a4
	goto G
H:
	a6 = m.G0
	I = a6 - 16
	m.G0 = I
	m.StepsLeft = b - 1
	X = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = X
	a7 = *(*int32)(unsafe.Add(a, uint32(X+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	J = a9
	K = I
	goto I
J:
	m.StepsLeft = b - 1
	bb = Fn5676(m, J, G, H, v)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto M
	}
	Z = bb
	goto K
L:
	m.G0 = K + 16
	aa = Z
	goto c
n:
	ab = d + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	ac = bp & 1
	if ac == 0 {
		goto N
	}
	ad = ab
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	w = c + 12
	e = ad
	L = ac
	goto o
N:
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = bq
	goto O
p:
	N = 0
	bs = m.G1
	if bs == 2 {
		goto P
	}
	x = w
	af = N
Q:
	bz = m.G1
	if bz == 2 {
		goto R
	}
	ag = N
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	g = af
	ai = N
U:
	bH = m.G1
	if bH == 0 {
		goto V
	}
W:
	bJ = m.G1
	aj = 0
	if base.B2i32(bJ == aj)|base.B2i32(ag == aj) != 0 {
		goto X
	}
	O = g
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
aa:
	ak = O
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bX = m.G1
	if bX == an {
		o = w
		p = e
		q = L
		r = d
		s = an
		goto a
	}
	ao = am
	goto q
P:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	by = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	x = bx
	af = by
	goto Q
ad:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = g
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	am = 0
	goto d
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ag = bF
	goto S
T:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	g = ah
	ai = base.B2i32(ah == 0)
	goto U
V:
	if ai != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if bI&31 == 5 {
		ak = g
		goto ab
	}
e:
	goto W
X:
	m.StepsLeft = b - 1
	bK = Fn7699(m, g, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ad
	}
	O = bK
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	goto aa
ac:
	am = ak
	goto d
r:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = P + 16
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if bZ&32 != 0 {
		goto ae
	}
	aq = ap
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	y = b1
	z = aq
	goto s
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = b0
	goto af
t:
	m.StepsLeft = b - 1
	Fn6846(m, e, d, z, y)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		o = y
		p = e
		q = z
		r = d
		s = 2
		goto a
	}
	goto u
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = Q
	n = Q
	A = base.B2i32(Q == 0)
	goto w
x:
	if A != 0 {
		goto b
	}
	if n&3 != 0 {
		goto b
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn5669(m, d, n)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		o = n
		p = e
		q = A
		r = d
		s = 3
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	b9 = Fn6847(m, e, B, C)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		o = n
		p = e
		q = A
		r = d
		s = 4
		goto a
	}
	ar = b9
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.G0 = c + 16
	m.StepsLeft = b
	return ar
}
func Fn7265(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, f, Z, aa, ab, aL int32
	var aM, aN, aO, aP, aQ, aR, n, aS, aT, A, ac, ad, o, g, ae, af int32
	var p, ag, aU, B, C, ah, ai, q, D, aj, E, r, c, aV, aW, aX int32
	var h, F, d, aY, aZ, ak, G, a0, al, am, a1, a2, a3, a4, a5, H int32
	var a6, a7, a8, i, s, an, a9, ba, bb, bc, bd, be, bf, t, bg, bh int32
	var I, u, bi, ao, bj, bk, v, bl, bm, w, bn, bo, ap, bp, J, bq int32
	var aq, br, bs, K, L, N, O, bt, bu, bv, bw, bx, by, P, bz, bA int32
	var bB, bC, bD, j, bE, Q, bF, bG, bH, bI, bJ, ar, bK, bL, R, as int32
	var bM, bN, bO, bP, bQ, bR, bS, at, bT, bU, S, bV, x, e, au, bW int32
	var av, aw, T, y, U, bX, ax, bY, bZ, ay, b0, b1, b2, b3, b4, b5 int32
	var b6, az, b7, b8, b9, aA, aB, ca, V, cb, cc, cd, W, X, Y, ce int32
	var cf, cg, ch, ci, cj, z, ck, cl, cm int32
	_, _ = aU, aZ
	k = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	f = l0
	Z = k
	aa = k
	ab = k
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	n = k
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	h = Z
	F = aa
	d = ab
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	G = F
m:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(n == al) != 0 {
		goto n
	}
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	j = G
q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	V = f
s:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
u:
	cd = m.G1
	if cd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aH
	Z = aK
	aa = aI
	ab = aJ
	goto g
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = Y
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	m.StepsLeft = b
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	n = aR
	goto i
j:
	aT = m.G0
	A = aT - 16
	m.G0 = A
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac == 0 {
		goto w
	}
	ad = l1
	o = 0
	g = l1 + 1
	ae = ac
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto y
	}
	af = g - 1
z:
	p = ae & 255
	if p != 46 {
		goto A
	}
	ag = af
B:
	aU = base.B2i32(p == 47)
	if p == 47 {
		goto C
	}
	B = ag
D:
	if p == 47 {
		goto E
	}
	C = ad
F:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ai = g + 1
	if ah != 0 {
		ad = C
		o = B
		g = ai
		ae = ah
		goto x
	}
	q = C
	D = B
	aj = ai - 1
G:
	if D != 0 {
		goto H
	}
	E = aj
I:
	r = E - q
	c = A - (r+21)&-16
	m.G0 = c
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if q == E {
		goto c
	}
	if r == 0 {
		goto c
	}
	base.MemoryCopy(m, c+5, q, r)
c:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(r+c+5))) = uint8(aX)
	*(*int32)(unsafe.Add(a, _consts[68])) = 25287846
	h = 0
	F = c
	d = A
	goto k
w:
	q = l1
	D = 0
	aj = l1
	goto G
y:
	af = o
	goto z
A:
	ag = o
	goto B
C:
	B = 0
	goto D
E:
	C = g
	goto F
H:
	E = D
	goto I
l:
	if h == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 25287869
	j = F
	goto q
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	G = ak
	goto m
J:
	aZ = 28757328
	ak = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	goto K
n:
	am = 0
	a1 = m.G1
	if a1 == 2 {
		goto L
	}
	i = 25208722
	s = d
	an = am
M:
	a9 = m.G1
	if a9 == 2 {
		goto N
	}
	t = am
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	u = an
Q:
	bi = m.G1
	ao = 0
	if base.B2i32(bi == ao)|base.B2i32(t == ao) != 0 {
		goto R
	}
	v = s
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	w = u
U:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(t == 1) != 0 {
		goto V
	}
	J = i
W:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 2) != 0 {
		goto X
	}
Y:
	bs = m.G1
	if bs == 0 {
		goto Z
	}
aa:
	bC = m.G1
	if bC == 1 {
		W = f
		X = G
		Y = 0
		goto a
	}
	goto o
L:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = a6
	s = a8
	an = a7
	goto M
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = O
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	goto aa
N:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	t = bf
	goto O
P:
	bh = m.G0
	I = bh - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = s
	u = I
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn4679(m)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		K = i
		L = s
		N = u
		O = 0
		goto b
	}
	v = bj
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = bm
	goto U
V:
	m.StepsLeft = b - 1
	bo = Fn9437(m, v, i, w)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bp = m.G1
	if bp == ap {
		K = i
		L = v
		N = w
		O = ap
		goto b
	}
	J = bo
	goto W
X:
	aq = 2
	m.StepsLeft = b - 1
	Fn5222(m, aq, J)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		K = J
		L = v
		N = w
		O = aq
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Q = 0
	bF = m.G1
	if bF == 2 {
		goto ab
	}
	R = h
	as = Q
ac:
	bM = m.G1
	if bM == 2 {
		goto ad
	}
	at = Q
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	x = R
	e = as
	au = Q
ag:
	bW = m.G1
	if bW == 0 {
		goto ah
	}
	U = x
ai:
	bX = m.G1
	ax = 0
	if base.B2i32(bX == ax)|base.B2i32(at == ax) != 0 {
		goto aj
	}
ak:
	bZ = m.G1
	if bZ == 0 {
		goto al
	}
	ay = U
am:
	b0 = m.G1
	if b0 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	ca = m.G1
	if ca == aB {
		W = f
		X = j
		Y = aB
		goto a
	}
	V = aA
	goto s
ab:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	R = bK
	as = bL
	goto ac
ao:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(az))) = U
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = e
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	aA = 0
	goto d
ad:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	at = bS
	goto ae
af:
	bU = m.G0
	S = bU - 16
	m.G0 = S
	m.StepsLeft = b - 1
	bV = Fn12455(m, R, j)
	a = m.M
	b = m.StepsLeft
	x = bV
	e = S
	au = S
	goto ag
ah:
	if x != 0 {
		ay = x
		goto am
	}
	m.StepsLeft = b - 1
	av = Fn7267(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aw = Fn12754(m, av)
	a = m.M
	b = m.StepsLeft
	T = au - (aw+16)&-16
	m.G0 = T
	y = aw + 1
	if y == 0 {
		goto e
	}
	if y == 0 {
		goto e
	}
	base.MemoryCopy(m, T, av, y)
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = y
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5221(m, 25208722, e)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ao
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = e + 16
	aA = ay
	goto d
t:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		W = V
		X = j
		Y = 2
		goto a
	}
	goto u
v:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn7301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aO, aP, aQ, aR, aS, i, aT, aU, aV, aW, aX, d, e, V, E int32
	var F, aY, aZ, a0, a1, a2, a3, a4, g, a5, a6, u, c, a7, W, G int32
	var a8, a9, ba, bb, bc, X, bd, be, Y, Z, bf, bg, bh, bi, bj, bk int32
	var bl, aa, bm, bn, ab, bo, v, w, bp, bq, ac, x, br, ad, bs, bt int32
	var ae, H, bu, bv, bw, bx, by, bz, bA, af, bB, bC, bD, ag, bE, f int32
	var bF, ah, j, bG, bH, bI, y, z, bJ, bK, ai, bL, I, bM, h, A int32
	var k, bN, J, bO, bP, bQ, bR, bS, K, bT, bU, bV, L, aj, ak, bW int32
	var bX, bY, bZ, b0, b1, b2, al, b3, b4, am, N, an, ao, ap, b5, O int32
	var aq, b6, ar, b7, B, P, b8, as, b9, at, au, ca, cb, cc, av, aw int32
	var cd, ce, cf, cg, ch, ci, cj, ck, Q, cl, cm, cn, co, cp, ax, cq int32
	var cr, ay, az, aA, cs, ct, aB, C, R, l, cu, cv, cw, S, cx, cy int32
	var aC, T, aD, aE, cz, aF, cA, cB, cC, cD, cE, cF, cG, U, cH, cI int32
	var cJ, cK, cL, cM, cN, aG, cO, cP, aH, aI, aJ, D, aK, aL, cQ, aM int32
	var cR, cS, cT, cU, cV, cW, cX, cY, aN, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, n, o, p, q, r, c7, c8, c9, da, db, dc, s, dd, de, df int32
	_ = cR
	t = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	d = l0
	e = l1
	V = t
	E = t
	F = t
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	g = t
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	c = V
l:
	a7 = m.G1
	W = 0
	if base.B2i32(a7 == W)|base.B2i32(g == W) != 0 {
		goto m
	}
	f = E
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	j = F
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	y = f
	z = j
r:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	I = d
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
v:
	h = I
	A = y
	k = z
b:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	C = h
	R = e
	l = A
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	S = C
B:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = aC
	aD = base.B2i32(aC == 0)
D:
	if aD != 0 {
		goto E
	}
	aE = 1
F:
	if aE != 0 {
		goto G
	}
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aT
	e = aX
	V = aU
	E = aV
	F = aW
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = r
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto j
k:
	a6 = m.G0
	u = a6 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	c = u
	goto l
m:
	G = 0
	a8 = m.G1
	if a8 == 2 {
		goto J
	}
	Y = G
	Z = G
K:
	bf = m.G1
	if bf == 2 {
		goto L
	}
	aa = G
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	v = Y
	w = Z
O:
	bp = m.G1
	if bp == 0 {
		goto P
	}
	x = v
Q:
	br = m.G1
	ad = 0
	if base.B2i32(br == ad)|base.B2i32(aa == ad) != 0 {
		goto R
	}
	ae = x
S:
	H = ae
c:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		n = d
		o = e
		p = E
		q = F
		r = 0
		goto a
	}
	f = ag
	goto n
J:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 8
	bc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	be = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bd
	Z = be
	goto K
U:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = w
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	ag = 0
	goto d
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	aa = bl
	goto M
N:
	bn = m.G0
	ab = bn - 16
	m.G0 = ab
	bo = *(*int32)(unsafe.Add(a, _consts[49]))
	v = bo
	w = ab
	goto O
P:
	if v == 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, _consts[50]))
	if bq == 0 {
		H = v
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ac
	x = ac
	goto Q
V:
	H = 28502544
	goto c
R:
	m.StepsLeft = b - 1
	bs = Fn11230(m, x)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto U
	}
	ae = bs
	goto S
T:
	m.G0 = w + 16
	ag = H
	goto d
o:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	j = base.B2i32(f == ah)
	goto p
q:
	if j != 0 {
		h = d
		A = f
		k = j
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if bH != 1 {
		h = d
		A = f
		k = j
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	y = bI
	z = c + 4
	goto r
s:
	m.StepsLeft = b - 1
	bK = Fn4375(m, y, d, z)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bL = m.G1
	if bL == ai {
		n = d
		o = e
		p = y
		q = z
		r = ai
		goto a
	}
	I = bK
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	goto v
w:
	J = 0
	bO = m.G1
	if bO == 2 {
		goto W
	}
	L = 1
	aj = J
	ak = J
X:
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	al = J
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	B = aj
	P = ak
ab:
	b8 = m.G1
	if B != 0 {
		goto ac
	}
	as = 1
ad:
	if as != 0 {
		goto ae
	}
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
e:
	co = m.G1
	if co == 1 {
		n = h
		o = e
		p = A
		q = k
		r = 2
		goto a
	}
	goto x
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = bT
	aj = bU
	ak = bV
	goto X
ah:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = au
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	goto e
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	al = b2
	goto Z
aa:
	b4 = m.G0
	am = 16
	N = b4 - am
	m.G0 = N
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+am)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if b5&128 != 0 {
		goto ai
	}
	ar = ap
aj:
	m.StepsLeft = b - 1
	b7 = Fn10889(m, ar)
	a = m.M
	b = m.StepsLeft
	B = b7
	P = N
	goto ab
ai:
	O = ao + 44
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if b6&128 != 0 {
		O = O + 28
		goto ak
	}
	ar = aq
	goto aj
ac:
	as = b8
	goto ad
ae:
	b9 = m.G1
	at = 0
	if base.B2i32(b9 == at)|base.B2i32(al == at) != 0 {
		goto al
	}
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	goto af
al:
	au = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25272984, au)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ah
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	av = 16
	aw = B + av
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ce = L&7 | cd&240
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ce)
	m.G0 = P + av
	goto e
y:
	ax = h + 16
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cq&32 != 0 {
		goto ao
	}
	ay = ax
ap:
	az = e + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cs = base.B2i32(aA&32 == 0)
	if aA&32 == 0 {
		goto aq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = ct
ar:
	C = aB
	R = cs
	l = ay
	goto z
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cr
	goto ap
aq:
	aB = az
	goto ar
A:
	m.StepsLeft = b - 1
	cv = Fn7265(m, l, C)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		n = C
		o = R
		p = l
		q = k
		r = 3
		goto a
	}
	S = cv
	goto B
C:
	T = R
	aD = l
	goto D
E:
	aE = cx
	goto F
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 4) != 0 {
		goto as
	}
at:
	c5 = m.G1
	if c5 != 0 {
	}
	goto H
as:
	aF = 0
	cA = m.G1
	if cA == 2 {
		goto au
	}
	U = T
av:
	cH = m.G1
	if cH == 2 {
		goto aw
	}
	aG = aF
ax:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto ay
	}
	aH = U + 20
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ
	D = aI
	aK = base.B2i32(aI == aJ)
az:
	if aK != 0 {
		goto aA
	}
	aL = 1
aB:
	if aL != 0 {
		goto aC
	}
f:
	c4 = m.G1
	if c4 == 1 {
		n = S
		o = T
		p = l
		q = k
		r = 4
		goto a
	}
	goto at
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	U = cG
	goto av
aD:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aN
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = D
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + aN
	goto f
aw:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aG = cN
	goto ax
ay:
	D = U
	aK = aF
	goto az
aA:
	aL = cO
	goto aB
aC:
	cQ = m.G1
	aM = 0
	if base.B2i32(cQ == aM)|base.B2i32(aG == aM) != 0 {
		goto aE
	}
aF:
	cT = m.G1
	if cT == 0 {
		goto aG
	}
aH:
	goto f
aE:
	m.StepsLeft = b - 1
	cR = Fn12593(m, D)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aD
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5766(m, D)
	a = m.M
	b = m.StepsLeft
	goto aH
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return S
}
func Fn7704(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, c, ak, al, p int32
	var u, aW, aX, aY, aZ, a0, a1, a2, q, a3, a4, am, K, l, a5, a6 int32
	var an, a7, ao, L, f, a8, ap, N, a9, ba, bb, bc, bd, v, be, bf int32
	var bg, bh, w, O, P, Q, bi, bj, bk, bl, bm, bn, bo, bp, aq, ar int32
	var bq, br, as, bs, bt, bu, bv, bw, bx, by, x, bz, bA, bB, at, bC int32
	var y, bD, i, bE, R, bF, S, bG, T, au, bH, bI, U, bJ, bK, av int32
	var V, aw, bL, bM, ax, z, W, X, ay, bN, bO, j, k, az, aA, bP int32
	var Y, d, A, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, g int32
	var e, aB, Z, b2, b3, b4, b5, b6, b7, aC, b8, b9, aa, ab, ca, cb int32
	var cc, cd, ce, cf, cg, ch, aD, ci, cj, ck, cl, cm, cn, co, cp, aE int32
	var cq, cr, cs, aF, ct, cu, h, cv, cw, aG, aH, aI, ac, B, ad, ae int32
	var cx, C, af, ag, ah, cy, cz, cA, cB, cC, cD, aJ, cE, cF, ai, aj int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, aK, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, aL, cW, cX, cY, cZ, c0, r, s, D, E, c1, c2, c3, F, G int32
	var H, I, J, c4, c5, c6, c7, c8, c9, t, da, db, dc int32
	n = 0
	aM = m.G1
	if aM == 2 {
		goto n
	}
	c = l0
	ak = n
	al = n
	p = n
	u = n
o:
	aW = m.G1
	if aW == 2 {
		goto p
	}
	q = n
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	K = ak
	l = al
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	L = K
	f = u
u:
	a8 = m.G1
	ap = 0
	if base.B2i32(a8 == ap)|base.B2i32(q == ap) != 0 {
		goto v
	}
	y = L
w:
	bD = m.G1
	if bD != 0 {
		goto x
	}
	i = base.B2i32(y != 10)
y:
	bE = m.G1
	if bE == 0 {
		goto z
	}
	Z = y
A:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	h = Z
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
	aI = c
G:
	ac = aI
	B = h
	ad = i
	ae = f
h:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	C = ac
	af = B
	ag = ad
	ah = ae
I:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(q == 2) != 0 {
		goto J
	}
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	r = C
	s = af
	D = ag
	E = ah
e:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
N:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aR
	ak = aV
	al = aS
	p = aT
	u = aU
	goto o
c:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = J
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = I
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	m.StepsLeft = b
	return 0
p:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto q
r:
	a4 = m.G0
	am = a4 - 16
	m.G0 = am
	K = base.B2i32(c&1 == 0)
	l = am
	goto s
t:
	if K == 0 {
		goto P
	}
	if c == 0 {
		goto f
	}
	if c&2 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&31 != 10 {
		goto f
	}
	ac = c
	B = c
	ad = p
	ae = u
	goto h
P:
	ac = c
	B = c
	ad = p
	ae = u
	goto h
f:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = an
	a7 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	L = ao
	f = a7
	goto u
v:
	N = 0
	a9 = m.G1
	if a9 == 2 {
		goto Q
	}
	w = c
	O = 3345
	P = N
	Q = N
R:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto S
	}
	aq = N
T:
	if base.B2i32(bi == 0)|base.B2i32(aq == 0) != 0 {
		goto U
	}
	as = w
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bC = m.G1
	if bC == 1 {
		F = c
		G = L
		H = p
		I = f
		J = 0
		goto c
	}
	y = at
	goto w
Q:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = be
	O = bf
	P = bg
	Q = bh
	goto R
X:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	at = 0
	goto i
S:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aq = bp
	goto T
U:
	ar = 0
	m.StepsLeft = b - 1
	bq = Fn10930(m, w, O, P, Q, 10, ar)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto X
	}
	as = bq
	goto V
W:
	at = as
	goto i
x:
	i = p
	goto y
z:
	if i != 0 {
		h = y
		goto E
	}
	R = 0
	bF = m.G0
	S = bF - 16
	bG = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(bG) <= 209 {
		j = R
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	au = T + 20
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if bH&1 == 0 {
		goto Y
	}
	U = au
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(bJ) <= 0 {
		z = R
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(U+4)))
	av = 0
	V = *(*int32)(unsafe.Add(a, uint32(bK+av)))
	if V == av {
		z = R
		goto j
	}
	aw = V + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if bL&1 == 0 {
		goto aa
	}
	ax = aw
ab:
	z = ax + 1680
j:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = S + 12
	W = 0
	if z == W {
		j = W
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if X == 0 {
		j = W
		goto d
	}
	ay = X + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if bN&32 == 0 {
		j = ay
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = bO
d:
	k = 12
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if az != 116 {
		goto ac
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aA != 111 {
		goto ad
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	Y = 95 - bP
k:
	if Y != 0 {
		g = k
		goto b
	}
	d = j + 3
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A == 105 {
		goto ae
	}
	switch A - 97 {
	case 0:
		goto af
	default:
		g = k
	case 5:
		goto l
	case 7:
		goto ag
	case 15:
		goto ah
	case 17:
		goto m
	case 18:
		goto ai
	}
b:
	e = g
a:
	aB = base.B2i32(uint32(e) <= 6)
	if uint32(e) <= 6 {
		C = c
		af = aB
		ag = i
		ah = f
		goto I
	}
	Z = aB
	goto A
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(au)))
	U = bI
	goto Z
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bM
	goto ab
ac:
	Y = 116 - az
	goto k
ad:
	Y = 111 - aA
	goto k
m:
	m.StepsLeft = b - 1
	b1 = Fn12747(m, 27770840, d)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		g = k
		goto b
	}
	g = 11
	goto b
l:
	m.StepsLeft = b - 1
	b0 = Fn12747(m, 27770832, d)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		g = k
		goto b
	}
	e = 10
	goto a
g:
	if A == 105 {
		goto aj
	}
	switch A - 102 {
	case 0:
		goto l
	default:
		g = k
		goto b
	case 12:
		goto m
	}
ak:
	m.StepsLeft = b - 1
	bY = Fn12747(m, 27770816, d)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto g
	}
	e = 8
	goto a
al:
	m.StepsLeft = b - 1
	bX = Fn12747(m, 27770808, d)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto g
	}
	e = 7
	goto a
am:
	m.StepsLeft = b - 1
	bW = Fn12747(m, 27770800, d)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto g
	}
	e = 6
	goto a
ae:
	m.StepsLeft = b - 1
	bQ = Fn12747(m, 27770752, d)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		goto am
	}
	e = 0
	goto a
ah:
	m.StepsLeft = b - 1
	bV = Fn12747(m, 27770792, d)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		g = k
		goto b
	}
	e = 5
	goto a
ag:
	m.StepsLeft = b - 1
	bU = Fn12747(m, 27770784, d)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		g = k
		goto b
	}
	e = 4
	goto a
ai:
	m.StepsLeft = b - 1
	bS = Fn12747(m, 27770768, d)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bT = Fn12747(m, 27770776, d)
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto ak
	}
	e = 3
	goto a
af:
	m.StepsLeft = b - 1
	bR = Fn12747(m, 27770760, d)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto al
	}
	e = 1
	goto a
an:
	e = 2
	goto a
aj:
	m.StepsLeft = b - 1
	bZ = Fn12747(m, 27770824, d)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		g = k
		goto b
	}
	e = 9
	goto a
B:
	b3 = m.G1
	if b3 == 2 {
		goto ao
	}
	aa = c
	ab = 25219080
ap:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto aq
	}
	aD = 0
ar:
	if base.B2i32(ca == 0)|base.B2i32(aD == 0) != 0 {
		goto as
	}
at:
	cj = m.G1
	if cj == 0 {
		goto au
	}
av:
	aF = 1
	ct = m.G1
	if ct == aF {
		F = c
		G = Z
		H = i
		I = f
		J = aF
		goto c
	}
	goto C
ao:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aa = b8
	ab = b9
	goto ap
aw:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aa
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ab
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	goto av
aq:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aD = ch
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5162(m, aa, ab, 25176626)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if h&1 == 0 {
		goto ax
	}
ay:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aG
	aH = aG + 8
	*(*int32)(unsafe.Add(a, uint32(aH))) = f
	aI = aH
	goto G
ax:
	if h == 0 {
		r = c
		s = h
		D = i
		E = f
		goto e
	}
	if h&2 != 0 {
		r = c
		s = h
		D = i
		E = f
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if cw&31 != 10 {
		r = c
		s = h
		D = i
		E = f
		goto e
	}
	goto ay
H:
	m.G0 = l + 16
	m.StepsLeft = b
	return B
J:
	cz = m.G1
	if cz == 2 {
		goto az
	}
	ai = C
	aj = 25219080
aA:
	cG = m.G1
	cH = m.G1
	if cH == 2 {
		goto aB
	}
	aK = 0
aC:
	if base.B2i32(cG == 0)|base.B2i32(aK == 0) != 0 {
		goto aD
	}
aE:
	cP = m.G1
	if cP == 0 {
		goto aF
	}
aG:
	cZ = m.G1
	if cZ == 1 {
		F = C
		G = af
		H = ag
		I = ah
		J = 2
		goto c
	}
	goto K
az:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cF = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ai = cE
	aj = cF
	goto aA
aH:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ai
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aj
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	goto aG
aB:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aK = cN
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5162(m, ai, aj, 25253605)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5165(m, r, 25219080, 25178195, s)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		F = r
		G = s
		H = D
		I = E
		J = 3
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aS, aT, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2, a3, a4, c int32
	var e, y, ak, al, K, L, N, a5, a6, a7, a8, a9, ba, bb, k, bc int32
	var bd, am, z, g, be, an, bf, ao, ap, bg, bh, bi, bj, bk, O, bl int32
	var bm, bn, A, P, Q, bo, bp, bq, br, bs, bt, bu, R, bv, aq, bw int32
	var bx, S, by, ar, bz, bA, as, at, bB, bC, bD, bE, bF, bG, T, bH int32
	var bI, bJ, bK, bL, bM, au, bN, bO, av, U, aw, bP, bQ, B, C, l int32
	var n, bR, bS, V, bT, bU, bV, bW, bX, ax, bY, bZ, o, ay, b0, b1 int32
	var b2, b3, b4, b5, b6, W, b7, az, D, aA, b8, E, b9, aB, ca, cb int32
	var X, cc, p, aC, cd, ce, Y, cf, cg, aD, ch, aE, ci, aF, aG, aH int32
	var cj, ck, cl, cm, cn, co, aI, cp, cq, cr, Z, aJ, cs, F, ct, aK int32
	var h, i, cu, cv, G, q, cw, H, cx, aL, cy, cz, aa, cA, cB, aM int32
	var cC, cD, cE, ab, ac, I, ad, cF, aN, cG, cH, cI, cJ, cK, ae, cL int32
	var cM, cN, J, af, ag, cO, cP, cQ, cR, cS, cT, cU, ah, cV, aO, cW int32
	var cX, ai, cY, aP, cZ, c0, aQ, aR, c1, c2, c3, c4, c5, c6, aj, c7 int32
	var c8, c9, da, db, r, s, t, u, v, w, x, dc, dd, de, df, dg int32
	var dh, f, di, dj, dk int32
	_, _ = cy, cC
	j = 0
	aS = m.G1
	if aS == 2 {
		goto h
	}
	c = l0
	e = l1
	y = l2
	ak = j
	al = j
	K = j
	L = j
	N = j
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	k = j
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	z = ak
	g = al
m:
	be = m.G1
	if z != 0 {
		goto n
	}
	an = 1
o:
	if an != 0 {
		goto p
	}
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	B = z
	C = K
	l = L
	n = N
s:
	bR = m.G1
	if n&base.B2i32(bR == 0) != 0 {
		h = B
		i = C
		goto c
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	F = C
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	h = B
	i = F
c:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	G = c
	q = e
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	H = G
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aa = H
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
E:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	ab = aa
	ac = q
	I = h
	ad = i
d:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
J:
	db = m.G1
	if db == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 32
	aW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aX
	e = a4
	y = aY
	ak = aZ
	al = a0
	K = a1
	L = a2
	N = a3
	goto i
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = x
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 32
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto k
l:
	bd = m.G0
	am = bd - 16
	m.G0 = am
	z = base.B2i32(0 < c)
	g = am
	goto m
n:
	an = be
	goto o
p:
	bf = m.G1
	ao = 0
	if base.B2i32(bf == ao)|base.B2i32(k == ao) != 0 {
		goto L
	}
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	goto q
L:
	ap = 1
	bg = m.G1
	if bg == 2 {
		goto O
	}
	A = c
	P = ap
	Q = ap
P:
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	R = 0
R:
	bv = m.G1
	aq = 0
	if base.B2i32(bv == aq)|base.B2i32(R == aq) != 0 {
		goto S
	}
	S = A
T:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(R == 1) != 0 {
		goto U
	}
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
X:
	bK = m.G1
	if bK == 1 {
		r = c
		s = e
		t = z
		u = K
		v = L
		w = N
		x = 0
		goto a
	}
	goto M
O:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	bm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	A = bl
	P = bm
	Q = bn
	goto P
e:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = at
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(T))) = as
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	goto X
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	R = bu
	goto R
S:
	m.StepsLeft = b - 1
	bw = Fn10881(m, A, P, Q)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		as = A
		at = 0
		goto e
	}
	S = bw
	goto T
U:
	m.StepsLeft = b - 1
	Fn5273(m, S)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bz = m.G1
	if bz == ar {
		as = S
		at = ar
		goto e
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	au = 2
	bN = *(*int32)(unsafe.Add(a, uint32(c<<(uint(au)%32)+e-4)))
	bO = m.G0
	av = 16
	U = bO - av
	m.G0 = U
	m.StepsLeft = b - 1
	aw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aw
	bP = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	bQ = Fn10861(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + av
	B = c
	C = au
	l = bN
	n = base.B2i32(bQ == 0)
	goto s
t:
	V = 0
	bT = m.G1
	if bT == 2 {
		goto Y
	}
	o = l
	ay = V
Z:
	b0 = m.G1
	if b0 == 2 {
		goto aa
	}
	W = V
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
	D = ay
	aA = V
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	E = D
af:
	b9 = m.G1
	aB = 0
	if base.B2i32(b9 == aB)|base.B2i32(W == aB) != 0 {
		goto ag
	}
	X = o
ah:
	cc = m.G1
	if cc == 0 {
		goto ai
	}
	p = X
	aC = E
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	Y = aC
al:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(W == 1) != 0 {
		goto am
	}
	aE = p
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = 1
	cs = m.G1
	if cs == aJ {
		r = c
		s = e
		t = B
		u = C
		v = l
		w = n
		x = aJ
		goto a
	}
	F = Z
	goto u
Y:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ax)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	o = bY
	ay = bZ
	goto Z
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aH
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	Z = 0
	goto b
aa:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	W = b6
	goto ab
ac:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	D = az
	aA = az & 32768
	goto ad
ae:
	if aA != 0 {
		p = o
		aC = D
		goto aj
	}
	E = int32(uint32(D)>>16) & 15
	goto af
ag:
	m.StepsLeft = b - 1
	ca = Fn6033(m, o, E)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aF = o
		aG = E
		aH = 0
		goto f
	}
	X = ca
	goto ah
ai:
	Z = X
	goto b
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(p+28)))
	Y = ce
	goto al
am:
	m.StepsLeft = b - 1
	cg = Fn6033(m, p, Y)
	a = m.M
	b = m.StepsLeft
	aD = 1
	ch = m.G1
	if ch == aD {
		aF = p
		aG = Y
		aH = aD
		goto f
	}
	aE = cg
	goto an
ao:
	Z = aE
	goto b
v:
	aK = c - 1
	if aK != 0 {
		h = aK
		i = F
		goto c
	}
	ab = c
	ac = e
	I = 0
	ad = F
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	if h != 1 {
		ab = c
		ac = e
		I = h
		ad = i
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	G = base.B2i32(c == 1)
	q = cv
	goto x
y:
	if G != 0 {
		aa = G
		goto C
	}
	H = g + 12
	goto z
A:
	aL = 1
	m.StepsLeft = b - 1
	cy = Fn7660(m, aL, H)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aL {
		r = H
		s = q
		t = h
		u = i
		v = l
		w = n
		x = 2
		goto a
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	goto E
F:
	aM = 1
	m.StepsLeft = b - 1
	cC = Fn10915(m, y, 3297, aM, g)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == aM {
		r = aa
		s = q
		t = h
		u = i
		v = l
		w = n
		x = 3
		goto a
	}
	goto G
H:
	m.G0 = g + 16
	m.StepsLeft = b
	return y
I:
	aN = 1
	cG = m.G1
	if cG == 2 {
		goto ap
	}
	J = I
	af = aN
	ag = aN
aq:
	cO = m.G1
	if cO == 2 {
		goto ar
	}
	ah = 0
as:
	cV = m.G1
	aO = 0
	if base.B2i32(cV == aO)|base.B2i32(ah == aO) != 0 {
		goto at
	}
	ai = J
au:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(ah == 1) != 0 {
		goto av
	}
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
ay:
	da = m.G1
	if da == 1 {
		r = ab
		s = ac
		t = I
		u = ad
		v = l
		w = n
		x = 4
		goto a
	}
	goto J
ap:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	cM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	J = cL
	af = cM
	ag = cN
	goto aq
g:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aR
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	goto ay
ar:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ah = cU
	goto as
at:
	m.StepsLeft = b - 1
	cW = Fn10881(m, J, af, ag)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aQ = J
		aR = 0
		goto g
	}
	ai = cW
	goto au
av:
	m.StepsLeft = b - 1
	Fn5273(m, ai)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cZ = m.G1
	if cZ == aP {
		aQ = ai
		aR = aP
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, I, J, K, L, N, f, O, P, Q, R, S, T, U, h, i int32
	var o, p, j, e, q, V, W, X, Y, Z, aa, ab, r, ac, ad, k int32
	var ae, v, af, ag, c, ah, w, x, ai, aj, l, s, ak, al, am, n int32
	var t, an, ao, y, ap, b, aq, ar, z, as, A, B, at, C, D, E int32
	var F, au, av, aw, ax, ay, az, g, aA, aB, aC int32
	var G, aD, aE, H, aF, aG int64
	u = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	h = l0
	i = l1
	o = l2
	p = l3
	j = l4
	e = l5
	q = u
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	r = u
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	k = i
g:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(r == v) != 0 {
		goto h
	}
	c = j
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	l = k
	s = c
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	n = s
	t = q
m:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	b = n
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 28
	N = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = O
	i = U
	o = P
	p = Q
	j = R
	e = S
	q = T
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 28
	m.StepsLeft = d
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = ab
	goto e
f:
	if i != 0 {
		l = i
		s = j
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h+204)))
	k = ad
	goto g
h:
	m.StepsLeft = d - 1
	af = Fn7443(m, k, 108, 24, 4)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		C = k
		D = j
		E = q
		F = 0
		goto a
	}
	c = af
	goto i
j:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = G
	*(*int64)(unsafe.Add(a, uint32(c+12))) = G
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 27648
	aD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aE
	w = h + 208
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai&32767 | aj<<15
	m.StepsLeft = d
	return c
l:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(h+204)))
	n = am
	t = al
	goto m
n:
	m.StepsLeft = d - 1
	ao = Fn7443(m, n, 35, 40, 4)
	a = m.M
	d = m.StepsLeft
	y = 1
	ap = m.G1
	if ap == y {
		C = l
		D = n
		E = t
		F = y
		goto a
	}
	b = ao
	goto o
p:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = H
	*(*int64)(unsafe.Add(a, uint32(b+12))) = H
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8960
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aG
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ar & 32767
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z | as<<15
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(t)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	A = h + 208
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = B
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z | at&-32768
	m.StepsLeft = d
	return b
}
func Fn8037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a0, a1, a2, a3, a4, e, a5, a6, a7, a8, a9, ba, bb, ah, I int32
	var J, K, L, N, O, bc, P, bd, be, bf, bg, bh, bi, bj, k, bk int32
	var ai, w, bl, bm, bn, bo, bp, Q, bq, br, bs, x, R, aj, bt, bu int32
	var bv, bw, bx, by, bz, ak, bA, bB, S, bC, al, am, bD, bE, an, bF int32
	var bG, bH, bI, bJ, bK, bL, T, bM, bN, bO, ao, bP, c, bQ, ap, aq int32
	var ar, y, as, at, au, av, bR, aw, ax, d, z, f, l, ay, bS, g int32
	var bT, n, bU, az, bV, U, bW, bX, aA, V, bY, aB, bZ, b0, b1, b2 int32
	var b3, W, b4, b5, b6, X, o, Y, b7, b8, b9, ca, cb, cc, cd, Z int32
	var ce, cf, A, cg, aC, aD, ch, ci, B, cj, ck, aa, cl, cm, aE, cn int32
	var aF, co, aG, aH, aI, cp, cq, cr, cs, ct, cu, ab, cv, cw, cx, aJ int32
	var cy, aK, cz, aL, aM, aN, h, cA, aO, aP, aQ, C, aR, aS, D, E int32
	var F, cB, aT, ac, cC, cD, cE, aU, G, ad, ae, af, ag, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, H, cN, cO, cP, cQ, cR, cS, cT, cU, aV, cV int32
	var cW, aW, cX, cY, cZ, c0, c1, c2, aX, c3, c4, c5, c6, c7, aY, c8 int32
	var aZ, c9, p, q, r, s, t, u, v, da, db, dc, dd, de, df, i int32
	var dg, dh, di int32
	j = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	ah = l0
	I = l1
	J = j
	K = j
	L = j
	N = j
	O = j
h:
	bc = m.G1
	if bc != 0 {
		goto i
	}
	P = 0
j:
	bd = m.G1
	if bd == 2 {
		goto k
	}
	k = j
l:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(k == ai) != 0 {
		goto m
	}
	c = L
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	aq = J
	ar = K
p:
	y = P
	as = aq
	at = ar
	au = N
	av = O
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = m.G1
	if bR == 0 {
		goto r
	}
	aw = y
	ax = au
s:
	d = aw
	z = as
	f = at
	l = ax
	ay = av
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS != 0 {
		goto u
	}
	g = base.B2i32(I&f == 0)
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	n = z
x:
	bU = m.G1
	if n != 0 {
		goto y
	}
	az = 1
z:
	if az != 0 {
		goto A
	}
	V = n
B:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aK = V
D:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	h = aK
F:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	aS = d
	D = f
	E = l
	F = g
H:
	cB = m.G1
	if cB == 0 {
		goto I
	}
	ac = aS
J:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
	aU = ac
L:
	G = aU
	ad = h
	ae = D
	af = E
	ag = F
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	aZ = G
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = a5
	I = bb
	J = a6
	K = a7
	L = a8
	N = a9
	O = ba
	goto h
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = v
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 28
	m.StepsLeft = b
	return 0
i:
	P = ah
	goto j
k:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	k = bj
	goto l
m:
	w = 0
	bl = m.G1
	if bl == 2 {
		goto P
	}
	x = w
	R = w
	aj = w
Q:
	bt = m.G1
	if bt == 2 {
		goto R
	}
	ak = w
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
	S = aj
U:
	bC = m.G1
	al = 0
	if base.B2i32(bC == al)|base.B2i32(ak == al) != 0 {
		goto V
	}
	an = x
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		p = P
		q = J
		r = K
		s = L
		t = N
		u = O
		v = 0
		goto a
	}
	c = ao
	goto n
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	x = bq
	R = br
	aj = bs
	goto Q
Y:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = am
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	ao = 0
	goto c
R:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ak = bz
	goto S
T:
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	S = bB
	goto U
V:
	am = 0
	m.StepsLeft = b - 1
	bD = Fn9585(m, S, x, R, am)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto Y
	}
	an = bD
	goto W
X:
	ao = an
	goto c
o:
	ap = 1
	aq = ap
	ar = ap
	goto p
r:
	aw = y + 1
	ax = y<<3 + 27866384
	goto s
u:
	g = ay
	goto v
w:
	if g != 0 {
		h = z
		goto F
	}
	n = z & 1
	goto x
y:
	az = bU
	goto z
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto Z
	}
	aA = n
aa:
	V = aA
	goto B
Z:
	U = 1
	m.StepsLeft = b - 1
	bW = Fn9599(m, c, 25165944, U)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == U {
		p = d
		q = n
		r = f
		s = c
		t = l
		u = g
		v = U
		goto a
	}
	aA = bW
	goto aa
C:
	aB = 0
	bZ = m.G1
	if bZ == 2 {
		goto ab
	}
	X = c
	o = l
	Y = aB
ac:
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	Z = aB
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	A = X
ag:
	cg = m.G1
	aC = 0
	if base.B2i32(cg == aC)|base.B2i32(Z == aC) != 0 {
		goto ah
	}
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
	B = A
ak:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	aa = Y
am:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Z == 1) != 0 {
		goto an
	}
	aF = B
ao:
	co = m.G1
	if co == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cy = m.G1
	if cy == 1 {
		p = d
		q = V
		r = f
		s = c
		t = l
		u = g
		v = 2
		goto a
	}
	aK = aJ
	goto D
ab:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = b4
	o = b5
	Y = b6
	goto ac
e:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aI
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aG
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aH
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aJ = 0
	goto d
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd
	goto ae
af:
	if o != 0 {
		B = X
		goto ak
	}
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	A = cf
	goto ag
ah:
	aD = 0
	m.StepsLeft = b - 1
	Fn5099(m, A, 25235615, aD)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aG = A
		aH = Y
		aI = aD
		goto e
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	ck = Fn12754(m, o)
	a = m.M
	b = m.StepsLeft
	aa = ck
	goto am
an:
	m.StepsLeft = b - 1
	cm = Fn9599(m, B, o, aa)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cn = m.G1
	if cn == aE {
		aG = B
		aH = aa
		aI = aE
		goto e
	}
	aF = cm
	goto ao
ap:
	aJ = aF
	goto d
E:
	aL = f << 1
	aM = 0
	aN = base.B2i32(d != 13)
	if d != 13 {
		y = d
		as = aM
		at = aL
		au = aN
		av = g
		goto q
	}
	G = d
	ad = aM
	ae = aL
	af = aN
	ag = g
	goto b
G:
	aO = l + 8
	aP = 1
	aQ = f << (uint(aP) % 32)
	C = d + aP
	aR = base.B2i32(C != 14)
	if C != 14 {
		d = C
		z = h
		f = aQ
		l = aO
		ay = aR
		goto t
	}
	aS = C
	D = aQ
	E = aO
	F = aR
	goto H
I:
	aT = base.B2i32(h&1 == 0)
	if h&1 == 0 {
		G = aT
		ad = h
		ae = D
		af = E
		ag = F
		goto b
	}
	ac = aT
	goto J
K:
	m.StepsLeft = b - 1
	cD = Fn9599(m, c, 27866372, 4)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		p = ac
		q = h
		r = D
		s = c
		t = E
		u = F
		v = 3
		goto a
	}
	aU = cD
	goto L
M:
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	H = c
ar:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto as
	}
	aV = 0
at:
	if base.B2i32(cN == 0)|base.B2i32(aV == 0) != 0 {
		goto au
	}
	aW = H
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		p = G
		q = ad
		r = ae
		s = c
		t = af
		u = ag
		v = 4
		goto a
	}
	aZ = aY
	goto N
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	H = cM
	goto ar
ax:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + aX
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = H
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + aX
	aY = 0
	goto f
as:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aV = cU
	goto at
au:
	m.StepsLeft = b - 1
	cV = Fn9553(m, H)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto ax
	}
	aW = cV
	goto av
aw:
	aY = aW
	goto f
O:
	m.StepsLeft = b
	return aZ
}
func Fn8188(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aJ, aK, aL, aM, aN, l, aO, aP, aQ, aR, aS, c, n, o, ad int32
	var ae, aT, aU, aV, aW, aX, aY, aZ, h, a0, a1, af, i, j, a2, a3 int32
	var ag, ah, H, p, f, a4, z, I, J, a5, ai, a6, a7, K, a8, aj int32
	var a9, ak, e, ba, al, bb, bc, bd, be, bf, L, bg, bh, bi, A, N int32
	var am, bj, bk, bl, bm, bn, bo, bp, an, bq, br, O, bs, ao, ap, bt int32
	var bu, aq, bv, bw, bx, by, bz, bA, bB, P, bC, bD, bE, ar, as, bF int32
	var g, bG, at, bH, au, q, bI, Q, bJ, bK, bL, bM, bN, R, bO, bP int32
	var bQ, S, d, av, bR, bS, bT, bU, bV, bW, bX, T, bY, bZ, U, aw int32
	var B, b0, b1, b2, ax, b3, b4, V, b5, W, b6, b7, ay, b8, b9, az int32
	var aA, ca, cb, cc, cd, ce, cf, X, cg, ch, ci, cj, ck, aB, Y, cl int32
	var aC, cm, cn, co, cp, cq, C, cr, cs, ct, cu, Z, aa, r, aD, cv int32
	var cw, cx, cy, cz, cA, cB, aE, cC, cD, ab, ac, cE, aF, cF, cG, aG int32
	var cH, cI, cJ, cK, cL, cM, cN, D, cO, cP, cQ, aH, cR, aI, cS, s int32
	var E, F, G, cT, cU, cV, t, u, v, w, x, cW, cX, cY, cZ, c0 int32
	var c1, y, c2, c3, c4 int32
	var c5, c6 int64
	_ = b7
	k = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	c = l0
	n = k
	o = k
	ad = k
	ae = k
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	h = k
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	i = ad
	j = ae
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	H = n
	p = o
	f = j
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	J = H
q:
	a5 = m.G1
	ai = 0
	if base.B2i32(a5 == ai)|base.B2i32(h == ai) != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	K = J
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	e = c
w:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	g = K
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	q = p
A:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	Y = e
E:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
	aI = Y
G:
	cS = m.G1
	if cS == 0 {
		goto H
	}
	s = aI
	E = g
	F = q
	G = f
b:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	cV = m.G1
	if cV == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aO
	n = aS
	o = aP
	ad = aQ
	ae = aR
	goto i
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = x
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	m.StepsLeft = b
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	h = aZ
	goto k
l:
	a1 = m.G0
	af = a1 - 16
	m.G0 = af
	i = af
	j = base.B2i32(c == 0)
	goto m
n:
	if j != 0 {
		s = c
		E = n
		F = o
		G = j
		goto b
	}
	if c&3 != 0 {
		s = c
		E = n
		F = o
		G = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		s = c
		E = n
		F = o
		G = j
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	H = ah
	p = ag
	f = ah
	goto o
p:
	z = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27867440 {
		K = z
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if I != 0 {
		z = I
		goto L
	}
	J = I
	goto q
r:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27867440)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		t = c
		u = J
		v = p
		w = f
		x = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aj = c + 20
	if p&1 != 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a9
N:
	e = ak
	goto w
M:
	ak = aj
	goto N
x:
	al = 0
	bb = m.G1
	if bb == 2 {
		goto O
	}
	A = 25378974
	N = 20
	am = al
P:
	bj = m.G1
	if bj == 2 {
		goto Q
	}
	an = al
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
	O = am
T:
	bs = m.G1
	ao = 0
	if base.B2i32(bs == ao)|base.B2i32(an == ao) != 0 {
		goto U
	}
	aq = A
V:
	bv = m.G1
	if bv == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = 1
	bF = m.G1
	if bF == as {
		t = e
		u = K
		v = p
		w = f
		x = as
		goto a
	}
	g = ar
	goto y
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+8))
	A = bg
	N = bh
	am = bi
	goto P
X:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ap
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(P))) = A
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	ar = 0
	goto c
Q:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	an = bp
	goto R
S:
	br = *(*int32)(unsafe.Add(a, _consts[14]))
	O = br
	goto T
U:
	ap = 0
	m.StepsLeft = b - 1
	bt = Fn9585(m, O, A, N, ap)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto X
	}
	aq = bt
	goto V
W:
	ar = aq
	goto c
z:
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if at == 2 {
		goto Y
	}
	au = at
Z:
	q = au
	goto A
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	au = bH
	goto Z
B:
	Q = 0
	bJ = m.G1
	if bJ == 2 {
		goto aa
	}
	S = g
	d = q
	av = Q
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	T = Q
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	aw = Q
	B = av
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
ah:
	b2 = m.G1
	ax = 0
	if base.B2i32(b2 == ax)|base.B2i32(T == ax) != 0 {
		goto ai
	}
	V = d
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
al:
	W = V
am:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(T == 1) != 0 {
		goto an
	}
ao:
	b9 = m.G1
	if b9 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = m.G1
	if cj == 1 {
		t = e
		u = g
		v = q
		w = f
		x = 2
		goto a
	}
	goto C
aa:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	bP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bO
	d = bP
	av = bQ
	goto ab
e:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aA
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto d
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	T = bX
	goto ad
ae:
	bZ = m.G0
	U = bZ - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = d
	aw = base.B2i32(d == 0)
	B = U
	goto af
ag:
	if aw != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&31 == 5 {
		W = d
		goto am
	}
f:
	goto ah
ai:
	m.StepsLeft = b - 1
	b3 = Fn7699(m, d, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		az = d
		aA = 0
		goto e
	}
	V = b3
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	goto al
an:
	m.StepsLeft = b - 1
	b7 = Fn9688(m, S, W)
	a = m.M
	b = m.StepsLeft
	ay = 1
	b8 = m.G1
	if b8 == ay {
		az = W
		aA = ay
		goto e
	}
	goto ao
ap:
	m.G0 = B + 16
	goto d
D:
	c5 = *(*int64)(unsafe.Add(a, uint32(e+8)))
	aB = e + 16
	c6 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(i))) = c5
	Y = aB
	goto E
F:
	aC = 0
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	Z = g
	aa = 25332600
	r = i
	aD = aC
ar:
	cv = m.G1
	if cv == 2 {
		goto as
	}
	aE = aC
at:
	cC = m.G1
	if cC == 0 {
		goto au
	}
	ac = aD
av:
	cE = m.G1
	aF = 0
	if base.B2i32(cE == aF)|base.B2i32(aE == aF) != 0 {
		goto aw
	}
	aG = r
ax:
	cH = m.G1
	if cH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cR = m.G1
	if cR == 1 {
		t = Y
		u = g
		v = q
		w = f
		x = 3
		goto a
	}
	aI = aH
	goto G
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Z = cr
	aa = cs
	r = ct
	aD = cu
	goto ar
az:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aH = 0
	goto g
as:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aE = cB
	goto at
au:
	cD = m.G0
	ab = cD - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = r
	ac = ab
	goto av
aw:
	m.StepsLeft = b - 1
	cF = Fn9438(m, Z, aa, r)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto az
	}
	aG = cF
	goto ax
ay:
	m.G0 = ac + 16
	aH = aG
	goto g
H:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
I:
	m.StepsLeft = b - 1
	Fn5140(m, s, 25273948)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		t = s
		u = E
		v = F
		w = G
		x = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, V, W, X, Y, g, Z, aa, ab, ac, ad, ae, c, u, q int32
	var H, I, J, af, ag, ah, ai, aj, ak, al, d, am, an, K, L, ao int32
	var v, w, e, ap, N, aq, ar, E, as, at, x, f, au, F, av, y int32
	var h, aw, ax, O, ay, G, az, r, aA, aB, aC, i, z, A, aD, aE int32
	var aF, B, aG, P, aH, Q, s, aI, aJ, aK, C, aL, aM, aN, D, aO int32
	var R, S, T, aP, j, k, l, n, o, aQ, aR, aS, aT, aU, aV, p int32
	var aW, aX, aY int32
	t = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	u = l1
	q = l2
	H = t
	I = t
	J = t
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	d = t
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	v = H
	w = I
	e = J
h:
	ap = m.G1
	N = 0
	if base.B2i32(ap == N)|base.B2i32(d == N) != 0 {
		goto i
	}
	E = w
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	x = v
	f = E
l:
	au = m.G1
	if au == 0 {
		goto m
	}
	y = u
	h = x
n:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	G = c
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	r = G
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	aC = m.G1
	if aC == 0 {
		D = r
		goto b
	}
	i = r
	z = y
	A = h
u:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
	B = z
w:
	aG = m.G1
	if aG == 0 {
		goto x
	}
	s = A
y:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 4) != 0 {
		goto z
	}
	C = i
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
C:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 5) != 0 {
		goto D
	}
E:
	D = C
b:
	aO = m.G1
	if aO != 0 {
		goto F
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(R)
	S = R
G:
	T = S
H:
	aP = m.G1
	if aP == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 24
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = Z
	u = ae
	q = aa
	H = ab
	I = ac
	J = ad
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = o
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = al
	goto f
g:
	an = m.G0
	K = an - 32
	m.G0 = K
	L = q + 4
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	v = L
	w = ao
	e = K
	goto h
i:
	m.StepsLeft = b - 1
	aq = Fn8446(m, c, w)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		j = c
		k = u
		l = v
		n = w
		o = 0
		goto a
	}
	E = aq
	goto j
k:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	x = at
	f = base.B2i32(E == 0)
	goto l
m:
	if f != 0 {
		i = c
		z = u
		A = x
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(x+16)))
	av = base.B2i32(F == 0)
	if F == 0 {
		D = c
		goto b
	}
	y = av
	h = F
	goto n
o:
	m.StepsLeft = b - 1
	ax = Fn8435(m, c, h)
	a = m.M
	b = m.StepsLeft
	O = 1
	ay = m.G1
	if ay == O {
		j = c
		k = y
		l = h
		n = f
		o = O
		goto a
	}
	G = ax
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	r = e + 16
	goto r
s:
	m.StepsLeft = b - 1
	Fn8439(m, h, 25385925, r)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		j = r
		k = y
		l = h
		n = f
		o = 2
		goto a
	}
	goto t
v:
	m.StepsLeft = b - 1
	aE = Fn8446(m, z, A)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		j = i
		k = z
		l = A
		n = f
		o = 3
		goto a
	}
	B = aE
	goto w
x:
	P = 0
	if B == P {
		T = P
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if Q == 0 {
		D = i
		goto b
	}
	s = Q
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn8435(m, i, s)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		j = i
		k = B
		l = s
		n = f
		o = 4
		goto a
	}
	C = aJ
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	goto C
D:
	m.StepsLeft = b - 1
	Fn8439(m, s, 25385894, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		j = C
		k = B
		l = s
		n = f
		o = 5
		goto a
	}
	goto E
F:
	S = D
	goto G
I:
	m.G0 = e + 32
	m.StepsLeft = b
	return T
}
func Fn8707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bv, bw, bx, by, bz, P, bA, bB, bC, s, c, aA, bD, bE, bF int32
	var bG, bH, bI, bJ, d, bK, aB, z, bL, A, bM, aC, aD, Q, bN, aE int32
	var R, bO, bP, bQ, bR, bS, S, bT, bU, bV, t, aF, aG, bW, bX, bY int32
	var bZ, b0, b1, b2, aH, b3, aI, b4, B, C, b5, aJ, T, b6, b7, e int32
	var b8, U, aK, b9, aL, aM, ca, cb, cc, cd, ce, cf, V, cg, ch, ci int32
	var aN, cj, W, ck, f, cl, D, cm, aO, aP, X, cn, Y, co, cp, cq int32
	var cr, cs, Z, ct, cu, cv, u, aQ, aR, cw, cx, cy, cz, cA, cB, cC int32
	var aS, cD, aT, cE, E, F, cF, aU, aa, cG, cH, g, cI, ab, aV, cJ int32
	var aW, aX, cK, cL, cM, cN, cO, cP, ac, cQ, cR, cS, aY, aZ, cT, ad int32
	var cU, n, h, cV, i, cW, a0, cX, ae, cY, cZ, c0, c1, c2, af, c3 int32
	var c4, c5, v, a1, a2, c6, c7, c8, c9, da, db, dc, a3, dd, a4, de int32
	var G, H, df, a5, ag, dg, dh, j, di, ah, a6, dj, a7, a8, dk, dl int32
	var dm, dn, do, dp, ai, dq, dr, ds, a9, dt, w, du, aj, dv, dw, dx int32
	var dy, dz, ak, dA, dB, dC, x, ba, bb, dD, dE, dF, dG, dH, dI, dJ int32
	var bc, dK, bd, dL, I, J, dM, be, al, dN, dO, k, dP, am, bf, dQ int32
	var bg, bh, dR, dS, dT, dU, dV, dW, an, dX, dY, dZ, bi, d0, K, d1 int32
	var d2, d3, ao, d4, ap, aq, d5, ar, bj, as, d6, at, d7, d8, d9, ea int32
	var eb, au, ec, ed, ee, y, bk, bl, ef, eg, eh, ei, ej, ek, el, bm int32
	var em, bn, en, L, N, eo, bo, av, ep, eq, l, er, aw, bp, es, bq int32
	var br, et, eu, ev, ew, ex, ey, ax, ez, eA, eB, bs, eC, bt, ay, eD int32
	var o, p, q, r, eE, eF, eG, eH, eI, eJ, az, eK, eL, eM int32
	var bu int64
	O = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	s = l0
	c = l1
	aA = O
i:
	bD = m.G1
	if bD == 2 {
		goto j
	}
	d = O
k:
	bK = m.G1
	if bK == 0 {
		goto l
	}
	aB = O
	z = aA
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	A = z
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	Q = s
q:
	bN = m.G1
	aE = 0
	if base.B2i32(bN == aE)|base.B2i32(d == aE) != 0 {
		goto r
	}
	W = Q
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	f = W
u:
	cl = m.G1
	if cl != 0 {
		goto v
	}
	D = base.B2i32(c != 1)
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	X = c
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	ad = f
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	n = ad
	h = X
C:
	cV = m.G1
	if cV == 0 {
		goto D
	}
	i = D
E:
	cW = m.G1
	if i != 0 {
		goto F
	}
	a0 = 1
G:
	if a0 != 0 {
		goto H
	}
	ap = n
	aq = h
I:
	d5 = m.G1
	if d5 == 0 {
		goto J
	}
	as = ap
K:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	bt = i
M:
	ay = bt
b:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	s = bA
	c = bB
	aA = bC
	goto i
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = r
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(az))) = o
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = q
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	m.StepsLeft = b
	return 0
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	d = bJ
	goto k
l:
	aB = base.B2i32(s == 0)
	z = 1
	goto m
n:
	if aB != 0 {
		ay = z
		goto b
	}
	if c == 0 {
		ay = z
		goto b
	}
	A = base.B2i32(s != 1)
	goto o
p:
	if A != 0 {
		f = s
		goto u
	}
	aC = base.B2i32(c == 1073741824)
	if aC != 0 {
		Q = aC
		goto q
	}
	aD = 1
	m.StepsLeft = b
	return c<<(uint(aD)%32) | aD
r:
	R = 0
	bO = m.G1
	if bO == 2 {
		goto O
	}
	t = c
	aF = R
	aG = R
P:
	bW = m.G1
	if bW == 2 {
		goto Q
	}
	aH = R
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	B = aF
	C = aG
T:
	b5 = m.G1
	aJ = 0
	if base.B2i32(b5 == aJ)|base.B2i32(aH == aJ) != 0 {
		goto U
	}
	e = B
V:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cj = m.G1
	if cj == 1 {
		o = Q
		p = c
		q = A
		r = 0
		goto a
	}
	W = aN
	goto s
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	t = bT
	aF = bU
	aG = bV
	goto P
X:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = C
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	aN = 0
	goto c
Q:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aH = b2
	goto R
S:
	aI = t >> 31
	b4 = *(*int32)(unsafe.Add(a, _consts[28]))
	B = b4
	C = aI ^ t - aI
	goto T
U:
	T = 1
	m.StepsLeft = b - 1
	b6 = Fn4236(m, B, T, T)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == T {
		goto X
	}
	e = b6
	goto V
W:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U&16384 != 0 {
		goto Y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = C
	aL = U
	aM = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aM
	if t < 0 {
		goto aa
	}
ab:
	aN = e
	goto c
Y:
	aK = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	aL = aK
	aM = C
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(e))) = aL & -8193
	goto ab
t:
	m.StepsLeft = b
	return W
v:
	D = A
	goto w
x:
	if D != 0 {
		n = f
		h = c
		goto C
	}
	aO = base.B2i32(f == 1073741824)
	if aO != 0 {
		X = aO
		goto y
	}
	aP = 1
	m.StepsLeft = b
	return f<<(uint(aP)%32) | aP
z:
	Y = 0
	co = m.G1
	if co == 2 {
		goto ac
	}
	u = f
	aQ = Y
	aR = Y
ad:
	cw = m.G1
	if cw == 2 {
		goto ae
	}
	aS = Y
af:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	E = aQ
	F = aR
ah:
	cF = m.G1
	aU = 0
	if base.B2i32(cF == aU)|base.B2i32(aS == aU) != 0 {
		goto ai
	}
	g = E
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cT = m.G1
	if cT == aZ {
		o = f
		p = X
		q = D
		r = aZ
		goto a
	}
	ad = aY
	goto A
ac:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	u = ct
	aQ = cu
	aR = cv
	goto ad
al:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = F
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	aY = 0
	goto d
ae:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aS = cC
	goto af
ag:
	aT = u >> 31
	cE = *(*int32)(unsafe.Add(a, _consts[28]))
	E = cE
	F = aT ^ u - aT
	goto ah
ai:
	aa = 1
	m.StepsLeft = b - 1
	cG = Fn4236(m, E, aa, aa)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aa {
		goto al
	}
	g = cG
	goto aj
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab&16384 != 0 {
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = F
	aW = ab
	aX = 1
an:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aX
	if u < 0 {
		goto ao
	}
ap:
	aY = g
	goto d
am:
	aV = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	aW = aV
	aX = F
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(g))) = aW & -8193
	goto ap
B:
	m.StepsLeft = b
	return ad
D:
	bu = base.I64_extend_i32_s(n) * base.I64_extend_i32_s(h)
	i = base.B2i32(base.I32_wrap_i64(int64(uint64(bu)>>32)) == base.I32_wrap_i64(bu)>>31)
	goto E
F:
	a0 = cW
	goto G
H:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
	w = n
ar:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 3) != 0 {
		goto as
	}
	K = h
at:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	ao = w
av:
	d4 = m.G1
	if d4 == 0 {
		goto aw
	}
	ap = ao
	aq = K
	goto I
aq:
	ae = 0
	cY = m.G1
	if cY == 2 {
		goto ax
	}
	v = n
	a1 = ae
	a2 = ae
ay:
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	a3 = ae
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	G = a1
	H = a2
aC:
	df = m.G1
	a5 = 0
	if base.B2i32(df == a5)|base.B2i32(a3 == a5) != 0 {
		goto aD
	}
	j = G
aE:
	di = m.G1
	if di == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		o = n
		p = h
		q = i
		r = 2
		goto a
	}
	w = a9
	goto ar
ax:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	v = c3
	a1 = c4
	a2 = c5
	goto ay
aG:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = H
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	a9 = 0
	goto e
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a3 = dc
	goto aA
aB:
	a4 = v >> 31
	de = *(*int32)(unsafe.Add(a, _consts[28]))
	G = de
	H = a4 ^ v - a4
	goto aC
aD:
	ag = 1
	m.StepsLeft = b - 1
	dg = Fn4236(m, G, ag, ag)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == ag {
		goto aG
	}
	j = dg
	goto aE
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah&16384 != 0 {
		goto aH
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = H
	a7 = ah
	a8 = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = a8
	if v < 0 {
		goto aJ
	}
aK:
	a9 = j
	goto e
aH:
	a6 = ah&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	a7 = a6
	a8 = H
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(j))) = a7 & -8193
	goto aK
as:
	aj = 0
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	x = h
	ba = aj
	bb = aj
aM:
	dD = m.G1
	if dD == 2 {
		goto aN
	}
	bc = aj
aO:
	dK = m.G1
	if dK == 0 {
		goto aP
	}
	I = ba
	J = bb
aQ:
	dM = m.G1
	be = 0
	if base.B2i32(dM == be)|base.B2i32(bc == be) != 0 {
		goto aR
	}
	k = I
aS:
	dP = m.G1
	if dP == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		o = w
		p = h
		q = i
		r = 3
		goto a
	}
	K = bi
	goto at
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(ak)))
	dB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	x = dA
	ba = dB
	bb = dC
	goto aM
aU:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = J
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bi = 0
	goto f
aN:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bc = dJ
	goto aO
aP:
	bd = x >> 31
	dL = *(*int32)(unsafe.Add(a, _consts[28]))
	I = dL
	J = bd ^ x - bd
	goto aQ
aR:
	al = 1
	m.StepsLeft = b - 1
	dN = Fn4236(m, I, al, al)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == al {
		goto aU
	}
	k = dN
	goto aS
aT:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if am&16384 != 0 {
		goto aV
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = J
	bg = am
	bh = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bh
	if x < 0 {
		goto aX
	}
aY:
	bi = k
	goto f
aV:
	bf = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	bg = bf
	bh = J
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(k))) = bg & -8193
	goto aY
au:
	m.StepsLeft = b - 1
	d2 = Fn4316(m, w, K)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = w
		p = K
		q = i
		r = 4
		goto a
	}
	ao = d2
	goto av
aw:
	m.StepsLeft = b
	return ao
J:
	ar = ap * aq
	if !(0 <= ar+1073741824) {
		as = ar
		goto K
	}
	bj = 1
	m.StepsLeft = b
	return ar<<(uint(bj)%32) | bj
L:
	at = 0
	d7 = m.G1
	if d7 == 2 {
		goto aZ
	}
	y = as
	bk = at
	bl = at
a0:
	ef = m.G1
	if ef == 2 {
		goto a1
	}
	bm = at
a2:
	em = m.G1
	if em == 0 {
		goto a3
	}
	L = bk
	N = bl
a4:
	eo = m.G1
	bo = 0
	if base.B2i32(eo == bo)|base.B2i32(bm == bo) != 0 {
		goto a5
	}
	l = L
a6:
	er = m.G1
	if er == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eC = m.G1
	if eC == 1 {
		o = as
		p = aq
		q = i
		r = 5
		goto a
	}
	bt = bs
	goto M
aZ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(au)))
	ed = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = ec
	bk = ed
	bl = ee
	goto a0
a8:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = N
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	bs = 0
	goto g
a1:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bm = el
	goto a2
a3:
	bn = y >> 31
	en = *(*int32)(unsafe.Add(a, _consts[28]))
	L = en
	N = bn ^ y - bn
	goto a4
a5:
	av = 1
	m.StepsLeft = b - 1
	ep = Fn4236(m, L, av, av)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == av {
		goto a8
	}
	l = ep
	goto a6
a7:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw&16384 != 0 {
		goto a9
	}
	es = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(es))) = N
	bq = aw
	br = 1
ba:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = br
	if y < 0 {
		goto bb
	}
bc:
	bs = l
	goto g
a9:
	bp = aw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	bq = bp
	br = N
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(l))) = bq & -8193
	goto bc
N:
	m.StepsLeft = b
	return ay
}
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a0, a1, a2, a3, a4, e, a5, a6, a7, a8, a9, ba, bb, bc, f int32
	var x, d, A, an, ao, ap, B, bd, be, bf, bg, bh, bi, bj, i, bk int32
	var bl, S, bm, aq, C, l, D, bn, ar, T, bo, bp, bq, br, bs, n int32
	var bt, bu, bv, bw, bx, by, U, E, F, G, as, at, bz, bA, bB, bC int32
	var bD, bE, bF, V, bG, bH, W, au, bI, bJ, bK, H, I, X, bL, av int32
	var aw, bM, bN, g, bO, bP, ax, J, K, Y, bQ, ay, az, aA, bR, aB int32
	var aC, aD, aE, bS, aF, bT, bU, aG, aH, aI, aJ, bV, bW, bX, bY, bZ int32
	var b0, o, b1, b2, b3, aK, b4, c, b5, aL, aM, j, b6, aN, b7, aO int32
	var b8, p, b9, aP, ca, aQ, cb, cc, cd, ce, cf, L, cg, ch, ci, cj int32
	var N, Z, aa, aR, ck, cl, cm, cn, co, cp, cq, aS, cr, cs, ab, ct int32
	var aT, cu, cv, aU, cw, cx, cy, cz, cA, cB, cC, O, cD, cE, cF, aV int32
	var cG, P, cH, cI, cJ, k, cK, Q, cL, ac, ad, cM, cN, ae, cO, af int32
	var ag, cP, cQ, cR, cS, cT, cU, y, cV, cW, cX, cY, cZ, R, ah, ai int32
	var aj, ak, c0, c1, c2, c3, c4, c5, c6, al, c7, aW, c8, c9, am, da int32
	var aX, db, dc, aY, aZ, dd, de, df, dg, dh, di, z, dj, dk, dl, dm int32
	var dn, q, r, s, t, u, v, do, dp, dq, dr, ds, dt, h, du, dv int32
	var dw int32
	w = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	f = l0
	x = l1
	d = l2
	A = l3
	an = w
	ao = w
	ap = w
	B = w
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	i = w
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	C = an
	l = ao
	D = ap
m:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(i == ar) != 0 {
		goto n
	}
	c = C
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	j = D
q:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	p = B
s:
	b9 = m.G1
	if p != 0 {
		goto t
	}
	aP = 1
u:
	if aP != 0 {
		goto v
	}
	af = f
	ag = d
w:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 5) != 0 {
		goto x
	}
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 32
	a4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = a5
	x = bc
	d = a6
	A = a7
	an = a9
	ao = a8
	ap = ba
	B = bb
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = v
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 32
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
	i = bj
	goto k
l:
	bl = m.G0
	S = bl - 96
	m.G0 = S
	bm = *(*int32)(unsafe.Add(a, _consts[71]))
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(S))) = aq
	C = bm
	l = S
	D = aq
	goto m
n:
	T = 0
	bo = m.G1
	if bo == 2 {
		goto A
	}
	U = D
	E = C
	F = 6
	G = 424
	as = T
	at = T
B:
	bz = m.G1
	if bz == 2 {
		goto C
	}
	V = T
D:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	H = U
	I = as
	X = at
F:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(V == av) != 0 {
		goto G
	}
	g = H
H:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if g&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J&31 != 26 {
		goto b
	}
	if J&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J & -131078
	az = J
	aA = ax
J:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	aB = az
	aC = aA
	aD = base.B2i32(bR&64 == 0)
K:
	if aD != 0 {
		goto L
	}
	aE = 1
M:
	if aE != 0 {
		goto N
	}
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		q = f
		r = d
		s = C
		t = D
		u = B
		v = 0
		goto a
	}
	c = aK
	goto o
A:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = bt
	E = by
	F = bu
	G = bv
	as = bw
	at = bx
	goto B
d:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aJ
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = X
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 24
	aK = 0
	goto c
C:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	V = bF
	goto D
E:
	bH = m.G0
	W = bH - 16
	m.G0 = W
	au = 12
	bI = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+au)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+328)))
	H = bK
	I = W
	X = W + au
	goto F
G:
	aw = 1
	m.StepsLeft = b - 1
	bM = Fn5662(m, H, E, F, aw, G, X)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aw {
		aG = H
		aH = F
		aI = G
		aJ = 0
		goto d
	}
	g = bM
	goto H
I:
	aB = F
	aC = G
	aD = E
	goto K
b:
	K = int32(uint32(ax-12) >> 2)
	Y = 127
	bQ = base.B2i32(uint32(K) < uint32(Y))
	if uint32(K) < uint32(Y) {
		goto Q
	}
	ay = Y
R:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ay<<19 | 1610612736
	az = bQ
	aA = K
	goto J
Q:
	ay = K
	goto R
L:
	aE = bO
	goto M
N:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(V == 1) != 0 {
		goto S
	}
T:
	goto O
S:
	m.StepsLeft = b - 1
	Fn5663(m, g)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bT = m.G1
	if bT == aF {
		aG = g
		aH = aB
		aI = aC
		aJ = aF
		goto d
	}
	goto T
P:
	m.G0 = I + 16
	aK = g
	goto c
p:
	aL = c + 12
	aM = 0
	base.MemoryFill(m, aL, aM, int32(408))
	base.MemoryFill(m, l, aM, int32(90))
	j = aL
	goto q
r:
	aN = 0
	m.StepsLeft = b - 1
	b7 = Fn8842(m, c, f, x, d, A, l, aN, aN)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b8 = m.G1
	if b8 == aO {
		q = f
		r = d
		s = c
		t = j
		u = B
		v = aO
		goto a
	}
	p = b7
	goto s
t:
	aP = b9
	goto u
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	P = f
V:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	k = d
X:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	Q = P
Z:
	cL = m.G1
	if cL == 0 {
		goto aa
	}
	ad = Q
ab:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
ad:
	ae = ad
e:
	cO = m.G1
	if cO == 0 {
		goto ae
	}
	af = ae
	ag = k
	goto w
U:
	aQ = 0
	cb = m.G1
	if cb == 2 {
		goto af
	}
	N = f
	Z = x
	aa = d
	aR = aQ
ag:
	ck = m.G1
	if ck == 2 {
		goto ah
	}
	aS = aQ
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	ab = aR
ak:
	ct = m.G1
	aT = 0
	if base.B2i32(ct == aT)|base.B2i32(aS == aT) != 0 {
		goto al
	}
	aU = N
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		q = f
		r = d
		s = c
		t = j
		u = p
		v = 2
		goto a
	}
	P = aV
	goto V
af:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	ch = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cg
	Z = ch
	aa = ci
	aR = cj
	goto ag
ao:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ab
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aV = 0
	goto f
ah:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aS = cq
	goto ai
aj:
	cs = *(*int32)(unsafe.Add(a, _consts[14]))
	ab = cs
	goto ak
al:
	m.StepsLeft = b - 1
	cu = Fn9554(m, ab, N, Z, aa)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ao
	}
	aU = cu
	goto am
an:
	aV = aU
	goto f
W:
	m.StepsLeft = b - 1
	cI = Fn9553(m, P)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = P
		r = d
		s = c
		t = j
		u = p
		v = 3
		goto a
	}
	k = cI
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	Q = base.B2i32(k == 0)
	goto Z
aa:
	if Q != 0 {
		ae = Q
		goto e
	}
	ac = k & 3
	if ac != 0 {
		ae = ac
		goto e
	}
	ad = ac
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5669(m, c, k)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		q = ad
		r = k
		s = c
		t = j
		u = p
		v = 4
		goto a
	}
	goto ad
ae:
	m.G0 = l + 96
	m.StepsLeft = b
	return c
x:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	R = af
	ah = x
	ai = ag
	aj = A
	ak = l
aq:
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	al = 0
as:
	c7 = m.G1
	aW = 0
	if base.B2i32(c7 == aW)|base.B2i32(al == aW) != 0 {
		goto at
	}
	am = R
au:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(al == 1) != 0 {
		goto av
	}
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
ay:
	dm = m.G1
	if dm == 1 {
		q = af
		r = ag
		s = c
		t = j
		u = p
		v = 5
		goto a
	}
	goto y
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	R = cV
	ah = cW
	ai = cX
	aj = cY
	ak = cZ
	goto aq
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aZ
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ak
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	goto ay
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	al = c6
	goto as
at:
	m.StepsLeft = b - 1
	c8 = Fn8835(m, R, ah, ai, aj, ak)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aY = R
		aZ = 0
		goto g
	}
	am = c8
	goto au
av:
	m.StepsLeft = b - 1
	Fn5273(m, am)
	a = m.M
	b = m.StepsLeft
	aX = 1
	db = m.G1
	if db == aX {
		aY = am
		aZ = aX
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bf, bg, bh, bi, bj, e, bk, bl, bm, bn, bo, bp, bq, j, w int32
	var k, N, an, ao, ap, br, bs, bt, bu, bv, bw, bx, f, by, bz, O int32
	var bA, aq, x, l, P, bB, ar, Q, bC, bD, bE, bF, bG, n, bH, bI int32
	var bJ, bK, bL, bM, R, y, z, A, as, at, bN, bO, bP, bQ, bR, bS int32
	var bT, S, bU, bV, T, au, bW, bX, bY, B, C, U, bZ, av, aw, b0 int32
	var b1, d, b2, b3, ax, D, E, V, b4, ay, az, aA, b5, aB, aC, aD int32
	var aE, b6, aF, b7, b8, aG, aH, aI, aJ, b9, ca, cb, cc, cd, ce, o int32
	var cf, cg, ch, aK, ci, g, cj, aL, ck, aM, cl, F, cm, cn, co, cp int32
	var cq, W, cr, cs, ct, G, X, aN, cu, cv, cw, cx, cy, cz, cA, aO int32
	var cB, cC, Y, cD, aP, aQ, cE, cF, aR, cG, cH, cI, cJ, cK, cL, cM int32
	var Z, cN, cO, cP, aS, aT, cQ, aU, c, cR, cS, cT, aa, cU, ab, cV int32
	var aV, cW, cX, aW, cY, u, p, cZ, aX, c0, c1, c2, c3, c4, aY, c5 int32
	var c6, H, aZ, c7, ac, c8, c9, da, db, dc, dd, de, df, a0, dg, dh int32
	var ad, di, a1, dj, dk, ae, dl, dm, dn, do, dp, dq, a2, dr, ds, dt int32
	var a3, du, I, dv, dw, dx, af, dy, ag, dz, dA, dB, dC, dD, ah, dE int32
	var dF, dG, h, a4, a5, dH, dI, dJ, dK, dL, dM, dN, ai, dO, dP, a6 int32
	var aj, J, dQ, dR, K, dS, a7, dT, dU, ak, dV, dW, L, dX, a8, dY int32
	var dZ, al, d0, a9, ba, bb, bc, d1, d2, d3, d4, d5, d6, am, d7, d8 int32
	var d9, ea, eb, bd, be, ec, q, r, s, t, ed, ee, ef, eg, eh, ei int32
	var i, ej, ek, el int32
	v = 0
	bf = m.G1
	if bf == 2 {
		goto k
	}
	j = l0
	w = l1
	k = l2
	N = l3
	an = v
	ao = v
	ap = v
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	f = v
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	x = an
	l = ao
	P = ap
p:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(f == ar) != 0 {
		goto q
	}
	g = x
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
t:
	ck = m.G1
	if j != 0 {
		goto u
	}
	aM = 1
v:
	if aM != 0 {
		goto w
	}
	c = j
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	aa = k
z:
	cU = m.G1
	if cU != 0 {
		goto A
	}
	ab = base.B2i32(aa == 0)
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
	u = ab
	p = g
D:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	I = c
F:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	af = I
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	eb = m.G1
	if eb != 0 {
		goto K
	}
	bd = 2
L:
	be = bd
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 28
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bk
	w = bq
	k = bl
	N = bm
	an = bn
	ao = bo
	ap = bp
	goto l
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = t
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = P
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 28
	m.StepsLeft = b
	return 0
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	f = bx
	goto n
o:
	bz = m.G0
	O = bz - 96
	m.G0 = O
	bA = *(*int32)(unsafe.Add(a, _consts[71]))
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	x = bA
	l = O
	P = aq
	goto p
q:
	Q = 0
	bC = m.G1
	if bC == 2 {
		goto O
	}
	R = P
	y = x
	z = 6
	A = 424
	as = Q
	at = Q
P:
	bN = m.G1
	if bN == 2 {
		goto Q
	}
	S = Q
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	B = R
	C = as
	U = at
T:
	bZ = m.G1
	av = 0
	if base.B2i32(bZ == av)|base.B2i32(S == av) != 0 {
		goto U
	}
	d = B
V:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d&3 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 26 {
		goto b
	}
	if D&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D & -131078
	az = D
	aA = ax
X:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	aB = az
	aC = aA
	aD = base.B2i32(b5&64 == 0)
Y:
	if aD != 0 {
		goto Z
	}
	aE = 1
aa:
	if aE != 0 {
		goto ab
	}
ac:
	b8 = m.G1
	if b8 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		q = j
		r = k
		s = x
		t = 0
		goto a
	}
	g = aK
	goto r
O:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = bH
	y = bM
	z = bI
	A = bJ
	as = bK
	at = bL
	goto P
d:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aJ
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	aK = 0
	goto c
Q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	S = bT
	goto R
S:
	bV = m.G0
	T = bV - 16
	m.G0 = T
	au = 12
	bW = *(*int32)(unsafe.Add(a, uint32(R+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+au)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	B = bY
	C = T
	U = T + au
	goto T
U:
	aw = 1
	m.StepsLeft = b - 1
	b0 = Fn5662(m, B, y, z, aw, A, U)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aw {
		aG = B
		aH = z
		aI = A
		aJ = 0
		goto d
	}
	d = b0
	goto V
W:
	aB = z
	aC = A
	aD = y
	goto Y
b:
	E = int32(uint32(ax-12) >> 2)
	V = 127
	b4 = base.B2i32(uint32(E) < uint32(V))
	if uint32(E) < uint32(V) {
		goto ae
	}
	ay = V
af:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ay<<19 | 1610612736
	az = b4
	aA = E
	goto X
ae:
	ay = E
	goto af
Z:
	aE = b2
	goto aa
ab:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
ah:
	goto ac
ag:
	m.StepsLeft = b - 1
	Fn5663(m, d)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b7 = m.G1
	if b7 == aF {
		aG = d
		aH = aB
		aI = aC
		aJ = aF
		goto d
	}
	goto ah
ad:
	m.G0 = C + 16
	aK = d
	goto c
s:
	aL = 0
	base.MemoryFill(m, g+12, aL, int32(408))
	base.MemoryFill(m, l, aL, int32(90))
	goto t
u:
	aM = ck
	goto v
w:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 1) != 0 {
		goto ai
	}
	aU = j
aj:
	c = aU
	goto x
ai:
	F = 0
	cm = m.G1
	if cm == 2 {
		goto ak
	}
	G = F
	X = F
	aN = F
al:
	cu = m.G1
	if cu == 2 {
		goto am
	}
	aO = F
an:
	cB = m.G1
	if cB == 0 {
		goto ao
	}
	Y = aN
ap:
	cD = m.G1
	aP = 0
	if base.B2i32(cD == aP)|base.B2i32(aO == aP) != 0 {
		goto aq
	}
	aR = G
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	cQ = m.G1
	if cQ == aT {
		q = j
		r = k
		s = g
		t = aT
		goto a
	}
	aU = aS
	goto aj
ak:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 12
	cq = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	cs = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(W)+8))
	G = cr
	X = cs
	aN = ct
	goto al
at:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aQ
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aS = 0
	goto e
am:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aO = cA
	goto an
ao:
	cC = *(*int32)(unsafe.Add(a, _consts[14]))
	Y = cC
	goto ap
aq:
	aQ = 0
	m.StepsLeft = b - 1
	cE = Fn9585(m, Y, G, X, aQ)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto at
	}
	aR = cE
	goto ar
as:
	aS = aR
	goto e
y:
	m.StepsLeft = b - 1
	cS = Fn8839(m, g, c, w, l, k, N)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		q = c
		r = k
		s = g
		t = 2
		goto a
	}
	aa = cS
	goto z
A:
	ab = aa
	goto B
C:
	if ab != 0 {
		be = g
		goto M
	}
	aV = c + 16
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cW&32 != 0 {
		goto au
	}
	aW = aV
av:
	cY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	u = cY
	p = aW
	goto D
au:
	cX = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cX
	goto av
E:
	aX = 0
	c0 = m.G1
	if c0 == 2 {
		goto aw
	}
	H = c
	aZ = aX
ax:
	c7 = m.G1
	if c7 != 0 {
		goto ay
	}
	ac = 0
az:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aA
	}
	a0 = aX
aB:
	if base.B2i32(c8 == 0)|base.B2i32(a0 == 0) != 0 {
		goto aC
	}
	ad = H
aD:
	di = m.G1
	if di == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	du = m.G1
	if du == 1 {
		q = c
		r = u
		s = p
		t = 3
		goto a
	}
	I = a3
	goto F
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = H
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ac
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	a3 = 0
	goto f
aw:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	H = c5
	aZ = c6
	goto ax
ay:
	ac = aZ
	goto az
aA:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a0 = df
	goto aB
aC:
	m.StepsLeft = b - 1
	dg = Fn4623(m, H)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aF
	}
	ad = dg
	goto aD
aE:
	if ad < 0 {
		ae = ac
		goto g
	}
	a1 = ad & 16777215
	dj = *(*int32)(unsafe.Add(a, _consts[9]))
	if dj <= a1 {
		ae = 0
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a1<<4)+uint32(_consts[10])))
	ae = dk
g:
	a3 = ae
	goto f
G:
	m.StepsLeft = b - 1
	dw = Fn8835(m, p, u, I, w, l)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		q = I
		r = u
		s = p
		t = 4
		goto a
	}
	af = dw
	goto H
I:
	ag = 0
	dz = m.G1
	if dz == 2 {
		goto aG
	}
	h = af
	a4 = ag
	a5 = ag
aH:
	dH = m.G1
	if dH == 2 {
		goto aI
	}
	ai = ag
aJ:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	aj = a4
	J = a5
aL:
	dQ = m.G1
	if dQ == 0 {
		goto aM
	}
	K = aj
aN:
	dS = m.G1
	a7 = 0
	if base.B2i32(dS == a7)|base.B2i32(ai == a7) != 0 {
		goto aO
	}
	ak = K
aP:
	dV = m.G1
	if dV == 0 {
		goto aQ
	}
	L = h
aR:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ai == 1) != 0 {
		goto aS
	}
aT:
	dZ = m.G1
	if dZ == 0 {
		goto aU
	}
	al = L
h:
	d0 = m.G1
	if d0 == 0 {
		goto aV
	}
i:
	ea = m.G1
	if ea == 1 {
		q = af
		r = u
		s = p
		t = 5
		goto a
	}
	goto J
aG:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	dF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = dE
	a4 = dG
	a5 = dF
	goto aH
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bc
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = J
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto i
aI:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ai = dN
	goto aJ
aK:
	dP = m.G0
	a6 = dP - 16
	m.G0 = a6
	aj = base.B2i32(h == 2)
	J = a6
	goto aL
aM:
	if aj != 0 {
		al = h
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, _consts[73]))
	K = dR
	goto aN
aO:
	m.StepsLeft = b - 1
	dT = Fn7675(m, h, K)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ba = h
		bb = K
		bc = 0
		goto j
	}
	ak = dT
	goto aP
aQ:
	if ak != 0 {
		al = h
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, _consts[11]))
	L = dW
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5099(m, L, 25377921, 0)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dY = m.G1
	if dY == a8 {
		ba = L
		bb = ak
		bc = a8
		goto j
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	a9 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9+76))) = al
	m.G0 = J + 16
	goto i
K:
	bd = p
	goto L
N:
	m.G0 = l + 96
	m.StepsLeft = b
	return be
}
func Fn9187(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var g, ad, h, ae, af, t, i, j, k, bd, be, bf, bg, bh, bi, bj int32
	var q, bk, ag, ah, N, r, bl, O, ai, aj, bm, u, P, f, bn, ak int32
	var al, bo, bp, bq, br, bs, am, bt, bu, v, an, bv, bw, bx, by, bz int32
	var bA, bB, ao, bC, bD, Q, bE, ap, bF, bG, aq, bH, bI, bJ, bK, bL int32
	var bM, bN, ar, bO, bP, bQ, as, bR, l, bS, at, bT, au, av, aw, n int32
	var ax, s, ay, az, bU, aA, bV, R, bW, bX, bY, w, o, p, bZ, aB int32
	var b0, b1, b2, b3, b4, x, b5, b6, b7, b8, y, S, T, aC, b9, ca int32
	var cb, cc, cd, ce, cf, aD, cg, ch, U, ci, aE, cj, ck, aF, cl, cm int32
	var cn, co, cp, cq, cr, z, cs, ct, cu, aG, aH, cv, A, cw, cx, cy int32
	var cz, aI, B, aJ, aK, aL, aM, aN, V, W, C, X, Y, Z, aa, cA int32
	var ab, aO, aP, aQ, aR, aS, aT, cB, cC, cD, cE, cF, cG, cH, aU, cI int32
	var cJ, ac, D, cK, cL, cM, cN, cO, cP, cQ, aV, cR, cS, aW, cT, aX int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, aY, c2, c3, c4, c5, c6, E, F int32
	var G, H, I, J, K, L, c7, c8, c9, da, db, dc, e, dd, de, df int32
	_ = cx
	c = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	g = l0
	ad = c
	h = c
	ae = c
	af = c
	t = c
	i = c
	j = c
	k = c
f:
	bd = m.G1
	if bd == 2 {
		goto g
	}
	q = c
h:
	bk = m.G1
	if bk == 0 {
		goto i
	}
	N = ad
	r = af
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	u = N
	P = ae
	f = t
l:
	bn = m.G1
	ak = 0
	if base.B2i32(bn == ak)|base.B2i32(q == ak) != 0 {
		goto m
	}
	l = P
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	av = u
	aw = i
p:
	n = av
	ax = h
	s = aw
	ay = j
	az = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto r
	}
	w = ax
	o = ay
	p = az
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = w
u:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	cz = m.G1
	if cz == 0 {
		goto x
	}
	aL = n
	aM = A
	aN = s
y:
	V = aL
	W = aM
	C = l
	X = f
	Y = aN
	Z = o
	aa = p
b:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	ab = V
	aO = W
	aP = C
	aQ = X
	aR = Y
	aS = Z
	aT = aa
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a4
	ad = bc
	h = bb
	ae = a5
	af = a6
	t = a7
	i = a8
	j = a9
	k = ba
	goto f
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = L
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	m.StepsLeft = b
	return 0
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = bj
	goto h
i:
	ag = m.G0
	ah = ag - 16
	m.G0 = ah
	N = ag
	r = ah
	goto j
k:
	if g == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = base.B2i32(O != 2)
	if O != 2 {
		ab = O
		aO = h
		aP = ai
		aQ = t
		aR = i
		aS = j
		aT = k
		goto A
	}
	aj = g + 8
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	u = bm
	P = ai
	f = aj
	goto l
G:
	V = N
	W = h
	C = 2
	X = t
	Y = i
	Z = j
	aa = k
	goto b
m:
	al = 0
	bo = m.G1
	if bo == 2 {
		goto H
	}
	v = u
	an = al
I:
	bv = m.G1
	if bv == 2 {
		goto J
	}
	ao = al
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	Q = an
M:
	bE = m.G1
	ap = 0
	if base.B2i32(bE == ap)|base.B2i32(ao == ap) != 0 {
		goto N
	}
	aq = v
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = m.G1
	if bR == 1 {
		E = u
		F = h
		G = P
		H = f
		I = i
		J = j
		K = k
		L = 0
		goto a
	}
	l = as
	goto n
H:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	bu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	v = bt
	an = bu
	goto I
Q:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = Q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 8
	as = 0
	goto c
J:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ao = bB
	goto K
L:
	bD = *(*int32)(unsafe.Add(a, _consts[48]))
	Q = bD
	goto M
N:
	m.StepsLeft = b - 1
	bF = Fn4026(m, Q, v)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Q
	}
	aq = bF
	goto O
P:
	as = aq
	goto c
o:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = base.B2i32(at <= 0)
	if at <= 0 {
		V = bT
		W = h
		C = l
		X = f
		Y = i
		Z = j
		aa = k
		goto b
	}
	au = 0
	av = au
	aw = au
	goto p
r:
	aA = 4
	bV = *(*int32)(unsafe.Add(a, uint32(g+aA)))
	R = *(*int32)(unsafe.Add(a, uint32(n+bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(R+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(R+aA)))
	w = bY
	o = bW
	p = bX
	goto s
t:
	aB = 0
	b0 = m.G1
	if b0 == 2 {
		goto R
	}
	y = o
	S = p
	T = w
	aC = aB
S:
	b9 = m.G1
	if b9 == 2 {
		goto T
	}
	aD = aB
U:
	cg = m.G1
	if cg == 0 {
		goto V
	}
	U = aC
W:
	ci = m.G1
	aE = 0
	if base.B2i32(ci == aE)|base.B2i32(aD == aE) != 0 {
		goto X
	}
	aF = y
Y:
	cl = m.G1
	if cl == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	cv = m.G1
	if cv == aH {
		E = n
		F = w
		G = l
		H = f
		I = s
		J = o
		K = p
		L = aH
		goto a
	}
	A = aG
	goto u
R:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = b5
	S = b6
	T = b7
	aC = b8
	goto S
aa:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	aG = 0
	goto d
T:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aD = cf
	goto U
V:
	ch = *(*int32)(unsafe.Add(a, _consts[14]))
	U = ch
	goto W
X:
	m.StepsLeft = b - 1
	cj = Fn9554(m, U, y, S, T)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aa
	}
	aF = cj
	goto Y
Z:
	aG = aF
	goto d
v:
	m.StepsLeft = b - 1
	cx = Fn4046(m, l, A)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		E = n
		F = A
		G = l
		H = f
		I = s
		J = o
		K = p
		L = 2
		goto a
	}
	goto w
x:
	aI = n + 4
	B = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = base.B2i32(B < aJ)
	if B < aJ {
		n = aI
		ax = aK
		s = B
		ay = o
		az = p
		goto q
	}
	aL = aI
	aM = aK
	aN = B
	goto y
z:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	goto C
D:
	cD = m.G1
	if cD == 2 {
		goto ab
	}
	ac = 25198313
	D = r
ac:
	cK = m.G1
	if cK == 2 {
		goto ad
	}
	aV = 0
ae:
	cR = m.G1
	if cR == 0 {
		goto af
	}
ag:
	cT = m.G1
	aX = 0
	if base.B2i32(cT == aX)|base.B2i32(aV == aX) != 0 {
		goto ah
	}
ai:
	cV = m.G1
	if cV == 0 {
		goto aj
	}
ak:
	c5 = m.G1
	if c5 == 1 {
		E = ab
		F = aO
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = 3
		goto a
	}
	goto E
ab:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ac = cI
	D = cJ
	goto ac
al:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = D
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	goto ak
ad:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aV = cQ
	goto ae
af:
	cS = m.G0
	aW = cS - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = D
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5127(m, ac, D)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, n, aA, aB, aC, aD, aE, f, c, o, W int32
	var p, aF, aG, aH, aI, aJ, aK, aL, k, aM, l, aN, aO, X, Y, K int32
	var B, h, aP, C, L, N, aQ, Z, aR, aS, aa, aT, ab, aU, O, aV int32
	var q, D, aW, ac, r, E, aX, ad, P, aY, ae, i, aZ, a0, Q, a1 int32
	var af, a2, a3, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf int32
	var R, bg, ag, F, bh, bi, ah, ai, S, s, aj, bj, ak, T, al, bk int32
	var am, bl, bm, bn, an, bo, bp, U, bq, j, br, bs, ao, bt, ap, bu int32
	var aq, ar, bv, bw, bx, by, bz, as, bA, bB, bC, bD, bE, V, at, bF int32
	var au, e, g, bG, bH, bI, t, bJ, bK, bL, bM, G, H, I, J, bN int32
	var bO, bP, u, v, w, x, y, bQ, bR, bS, bT, bU, bV, z, bW, bX int32
	var bY int32
	A = 0
	av = m.G1
	if av == 2 {
		goto m
	}
	f = l0
	c = l1
	o = A
	W = A
	p = A
n:
	aF = m.G1
	if aF == 2 {
		goto o
	}
	k = A
p:
	aM = m.G1
	if aM != 0 {
		goto q
	}
	l = base.B2i32(f == 0)
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	K = o
	B = l
	h = p
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	N = K
v:
	aQ = m.G1
	Z = 0
	if base.B2i32(aQ == Z)|base.B2i32(k == Z) != 0 {
		goto w
	}
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	aa = N
z:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	q = aa
	D = B
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	Q = D
D:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto E
	}
	au = c
F:
	e = au
	g = Q
a:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	t = q
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
J:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
c:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	G = e
	H = t
	I = g
	J = h
g:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = aA
	c = aE
	o = aB
	W = aC
	p = aD
	goto n
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = y
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	m.StepsLeft = b
	return 0
o:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto p
q:
	l = W
	goto r
s:
	if l != 0 {
		G = c
		H = o
		I = l
		J = p
		goto g
	}
	if f&3 != 0 {
		G = c
		H = o
		I = l
		J = p
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO&31 != 12 {
		G = c
		H = o
		I = l
		J = p
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+16)))
	Y = X & -2
	K = Y
	B = Y
	h = X
	goto t
u:
	C = K
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27874188 {
		aa = C
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if L != 0 {
		C = L
		goto P
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn5139(m, B, 27874188)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		u = c
		v = N
		w = B
		x = h
		y = 0
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ab = f + 20
	if h&1 == 0 {
		goto Q
	}
	O = ab
R:
	aV = *(*int32)(unsafe.Add(a, uint32(O+8)))
	q = O
	D = base.B2i32(aV == 27874252)
	goto B
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	O = aU
	goto R
C:
	if D != 0 {
		e = c
		g = D
		goto a
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	r = c + 4
d:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto S
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aX&8220 != 0 {
		goto T
	}
	ae = E
U:
	i = ae
V:
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	if i != aZ {
		e = c
		g = i
		goto a
	}
	if c == 0 {
		e = c
		g = i
		goto a
	}
	if c&3 != 0 {
		e = c
		g = i
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a0&8 != 0 {
		e = c
		g = i
		goto a
	}
	Q = i
	goto D
k:
	switch c {
	case 0:
		r = 28518452
		goto d
	default:
	case 2:
		goto W
	case 6:
		goto X
	}
	if c&1 != 0 {
		goto Y
	}
	ac = 28520028
Z:
	r = ac
	goto d
X:
	r = 28518448
	goto d
W:
	r = 28518444
	goto d
Y:
	ac = 28518380
	goto Z
S:
	i = 0
	goto V
T:
	ad = E
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aY&8220 != 0 {
		ad = P
		goto aa
	}
	ae = P
	goto U
E:
	af = 0
	a2 = m.G1
	if a2 == 2 {
		goto ab
	}
	d = c
ac:
	a9 = m.G1
	if a9 == 2 {
		goto ad
	}
	R = af
ae:
	bg = m.G1
	if bg == 0 {
		goto af
	}
	F = af
ag:
	bh = m.G1
	if bh == 0 {
		goto ah
	}
ai:
	bn = m.G1
	an = 0
	if base.B2i32(bn == an)|base.B2i32(R == an) != 0 {
		goto aj
	}
	U = d
ak:
	bq = m.G1
	if bq == 0 {
		goto al
	}
	j = U
e:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(R == 1) != 0 {
		goto am
	}
	ap = j
an:
	bu = m.G1
	if bu == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = 1
	bF = m.G1
	if bF == at {
		u = c
		v = q
		w = Q
		x = h
		y = at
		goto b
	}
	au = V
	goto F
ab:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d = a8
	goto ac
l:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ar
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + as
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aq
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + as
	V = 0
	goto h
ad:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	R = bf
	goto ae
af:
	ag = 0
	F = base.B2i32(d == ag) | base.B2i32(d&3 != ag)
	goto ag
ah:
	if F == 0 {
		goto ap
	}
	ah = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(ah)%32)&43 != 0 {
		goto aq
	}
	ai = 0
ar:
	if ai != 0 {
		goto f
	}
	S = d&1 | 20
as:
	if uint32(S) < 4 {
		goto i
	}
	if S == 26 {
		goto at
	}
	if F != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&31 != 26 {
		goto f
	}
	if T&127002 == 53274 {
		goto f
	}
	if T&131072 != 0 {
		goto au
	}
	al = 1610612736
av:
	am = al
aw:
	if am&67633151 != 0 {
		j = d
		goto e
	}
i:
	bl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
	if bl != bm {
		j = d
		goto e
	}
	goto ai
ax:
	if s&131072 != 0 {
		j = d
		goto e
	}
	goto i
f:
	bk = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = bk
	goto aw
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bi & 31
	goto as
aq:
	ai = base.B2i32(uint32(ah) <= 5)
	goto ar
at:
	if F != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&127007 == 53274 {
		goto ax
	}
	if s&31 != 26 {
		goto j
	}
	if s&127002 == 53274 {
		goto j
	}
	if s&131072 != 0 {
		goto ay
	}
	aj = 1610612736
az:
	ak = aj
aA:
	if ak&67633151 == 0 {
		goto i
	}
	j = d
	goto e
j:
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = bj
	goto aA
ay:
	aj = 1879048193
	goto az
au:
	al = 1879048193
	goto av
aj:
	m.StepsLeft = b - 1
	bo = Fn9553(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aq = d
		ar = 0
		goto l
	}
	U = bo
	goto ak
al:
	V = U
	goto h
am:
	m.StepsLeft = b - 1
	bs = Fn9608(m, j)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bt = m.G1
	if bt == ao {
		aq = j
		ar = ao
		goto l
	}
	ap = bs
	goto an
ao:
	V = ap
	goto h
G:
	m.StepsLeft = b - 1
	bH = Fn9513(m, q, e)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		u = e
		v = q
		w = g
		x = h
		y = 2
		goto b
	}
	t = bH
	goto H
I:
	if t != 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5669(m, f, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		u = e
		v = t
		w = g
		x = h
		y = 3
		goto b
	}
	goto c
L:
	m.StepsLeft = b
	return t
M:
	m.StepsLeft = b - 1
	Fn5140(m, f, 25185429)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		u = G
		v = H
		w = I
		x = J
		y = 4
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, J, K, L, N, O, f, P, Q, R, S, c, g, o, t, T int32
	var U, V, W, X, Y, Z, p, aa, ab, ac, h, ad, u, ae, af, i int32
	var ag, v, ah, ai, w, q, x, y, z, aj, A, r, j, B, e, C int32
	var ak, D, E, F, d, al, am, an, ao, k, G, l, H, I, ap, aq int32
	var ar, as, at, au, n, av, aw, ax int32
	s = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	g = l1
	o = l2
	t = s
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	p = s
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	h = t
h:
	ad = m.G1
	u = 0
	if base.B2i32(ad == u)|base.B2i32(p == u) != 0 {
		goto i
	}
	i = h
j:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = P
	g = Q
	o = R
	t = S
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = I
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = Z
	goto f
g:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	h = ac
	goto h
i:
	m.StepsLeft = b - 1
	ae = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		H = h
		I = 0
		goto b
	}
	i = ae
	goto j
k:
	m.StepsLeft = b - 1
	Fn9468(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ah = m.G1
	if ah == v {
		H = i
		I = v
		goto b
	}
	goto l
m:
	w = c + 16
	q = *(*int32)(unsafe.Add(a, uint32(w)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = q + x
	y = 12
	z = c + y
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + x
	A = *(*int32)(unsafe.Add(a, uint32(c+20)))
	r = A + q*y
	if i != -1 {
		goto o
	}
	j = 0
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r+8))) = o
	*(*int32)(unsafe.Add(a, uint32(r+4))) = g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(B) {
		goto q
	}
r:
	goto n
o:
	j = i
	goto p
q:
	e = int32(int64(A) + int64(int32(12)<<(uint(B)%32)))
	C = -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	E = j
	F = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = E & int32(int64(C<<(uint(ak)%32))^int64(C))
	switch D {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+d<<2)))
	k = ao
a:
	if 2 <= uint32(k) {
		goto w
	}
	l = q + 2
	switch D {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e+d<<2))) = l
	goto r
v:
	an = *(*int32)(unsafe.Add(a, uint32(e+d<<2)))
	k = an
	goto a
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	k = am
	goto a
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	k = al
	goto a
w:
	G = int32(uint32(F) >> 11)
	E = G + d*5 + 1
	F = G
	goto s
z:
	*(*int32)(unsafe.Add(a, uint32(e+d<<2))) = l
	m.StepsLeft = b
	return
y:
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1))) = uint16(l)
	m.StepsLeft = b
	return
x:
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(l)
	m.StepsLeft = b
	return
}
func Fn9558(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, b, I, J int32
	var s, K, L, av, aw, ax, ay, az, aA, aB, j, aC, t, aD, aE, N int32
	var u, aF, aG, v, d, O, g, aH, aI, P, Q, k, w, aJ, R, x int32
	var aK, S, aL, aM, h, aN, T, l, y, aO, U, V, n, o, aP, W int32
	var aQ, aR, X, aS, Y, p, aT, Z, aa, aU, aV, z, aW, aX, ab, aY int32
	var q, A, B, aZ, a0, a1, C, a2, a3, ac, a4, ad, ae, af, ag, ah int32
	var ai, r, a5, D, E, F, G, H, a6, a7, a8, a9, ba, bb, i, bc int32
	var bd, be int32
	var aj int64
	e = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	b = l0
	I = e
	J = e
	s = e
	K = e
	L = e
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	j = e
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	v = I
	d = J
	O = K
	g = L
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	k = v
	w = O
k:
	aJ = m.G1
	if k != 0 {
		goto l
	}
	R = 1
m:
	x = 0
	aK = m.G1
	if base.B2i32(aK == x)|base.B2i32(j == x) != 0 {
		goto n
	}
	S = x
o:
	if S != 0 {
		goto p
	}
	h = w
q:
	aN = m.G1
	if aN == 0 {
		goto r
	}
	l = k
	y = s
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	n = l
	o = y
u:
	aP = m.G1
	if o != 0 {
		goto v
	}
	W = 1
w:
	if W != 0 {
		goto x
	}
	p = n
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	q = p
	A = o
	B = g
A:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	C = q
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
E:
	ac = C
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	ai = d
H:
	r = ai
a:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ap
	I = au
	J = aq
	s = ar
	K = at
	L = as
	goto e
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = H
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
	m.StepsLeft = c
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	j = aB
	goto g
h:
	t = b + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aD&32 != 0 {
		goto J
	}
	N = t
K:
	u = b + 12
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	aj = Fn8591(m, 28519112, N, aF)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	v = base.B2i32(aG == 0)
	d = base.I32_wrap_i64(int64(uint64(aj)>>32)^aj) & 2147483647
	O = u
	g = t
	goto i
J:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	N = aE
	goto K
j:
	if v != 0 {
		r = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	P = 127
	Q = int32(uint32(aI)>>22) & P
	k = base.B2i32(Q != P)
	w = Q
	goto k
l:
	R = aJ
	goto m
n:
	S = R
	goto o
p:
	m.StepsLeft = c - 1
	aL = Fn4623(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		D = k
		E = s
		F = w
		G = g
		H = 0
		goto b
	}
	h = aL
	goto q
r:
	if h == 0 {
		r = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T & 3145728
	y = T
	goto s
t:
	if l != 0 {
		ac = l
		goto F
	}
	U = 127
	V = int32(uint32(y)>>22) & U
	n = V
	o = base.B2i32(V != U)
	goto u
v:
	W = aP
	goto w
x:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
	Y = n
M:
	p = Y
	goto y
L:
	m.StepsLeft = c - 1
	aR = Fn4623(m, b)
	a = m.M
	c = m.StepsLeft
	X = 1
	aS = m.G1
	if aS == X {
		D = n
		E = o
		F = h
		G = g
		H = X
		goto b
	}
	Y = aR
	goto M
z:
	Z = 0
	if p < Z {
		z = Z
		goto c
	}
	aa = p & 16777215
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	if aU <= aa {
		z = 0
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[10])))
	z = aV
c:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aW&32 != 0 {
		goto N
	}
	ab = g
O:
	aY = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = z
	A = aY
	B = ab
	goto A
N:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = aX
	goto O
B:
	m.StepsLeft = c - 1
	a0 = Fn9573(m, B, A, q)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		D = q
		E = A
		F = h
		G = B
		H = 2
		goto b
	}
	C = a0
	goto C
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3&-3145729 | C
	goto E
G:
	if ac == 1048576 {
		r = d
		goto a
	}
	ad = h*1520566272 | int32(uint32(h*-862048943)>>15) ^ d
	ae = int32(uint32(ad*461845907)>>21) | ad*967612416
	af = 16
	ag = (int32(uint32(ae)>>(uint(af)%32)) ^ ae) * -2048144789
	ah = (int32(uint32(ag)>>13) ^ ag) * -1028477387
	ai = int32(uint32(ah)>>(uint(af)%32)) ^ ah | -2147483648
	goto H
I:
	m.StepsLeft = c
	return r
}
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aj, ak, al, am, an, i, ao, ap, aq, ar, as, w, d, e, F int32
	var G, at, au, av, aw, ax, ay, az, g, aA, N, O, aB, aC, aD, aE int32
	var aF, P, aG, aH, x, Q, aI, H, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var R, aR, aS, I, aT, S, aU, aV, J, aW, aX, aY, aZ, a0, a1, T int32
	var a2, a3, a4, U, a5, c, a6, V, y, j, a7, W, z, a8, a9, X int32
	var ba, k, bb, bc, A, bd, be, bf, B, bg, C, bh, K, f, D, bi int32
	var bj, bk, h, bl, bm, bn, Y, bo, Z, l, aa, bp, n, bq, L, br int32
	var ab, ac, bs, ad, ae, af, ag, o, p, bt, ah, ai, bu, q, r, s int32
	var t, u, bv, bw, bx, by, bz, bA, v, bB, bC, bD int32
	E = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	w = l0
	d = l1
	e = l2
	F = E
	G = E
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	g = E
h:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(g == N) != 0 {
		goto i
	}
	c = w
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	y = F
	j = G
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	z = y
n:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	k = z
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	A = j
r:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	B = A
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	f = d
	D = k
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	h = D
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 4) != 0 {
		goto y
	}
	Y = c
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	l = f
	aa = h
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
	af = l
	ag = aa
D:
	o = af
	p = ag
b:
	bt = m.G1
	if bt != 0 {
		goto E
	}
	ah = o - e
F:
	ai = ah
G:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = ao
	d = as
	e = ap
	F = aq
	G = ar
	goto f
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = u
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	m.StepsLeft = b
	return 0
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	g = az
	goto h
i:
	O = 0
	aB = m.G1
	if aB == 2 {
		goto I
	}
	x = w
	Q = O
J:
	aI = m.G1
	if aI != 0 {
		goto K
	}
	H = 0
L:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto M
	}
	R = O
N:
	if base.B2i32(aJ == 0)|base.B2i32(R == 0) != 0 {
		goto O
	}
	I = x
P:
	aT = m.G1
	if aT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		q = w
		r = d
		s = F
		t = G
		u = 0
		goto a
	}
	c = U
	goto j
R:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = H
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	U = 0
	goto c
I:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	x = aG
	Q = aH
	goto J
K:
	H = Q
	goto L
M:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	R = aQ
	goto N
O:
	m.StepsLeft = b - 1
	aR = Fn4623(m, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto R
	}
	I = aR
	goto P
Q:
	if I < 0 {
		J = H
		goto d
	}
	S = I & 16777215
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	if aU <= S {
		J = 0
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[10])))
	J = aV
d:
	U = J
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	y = base.B2i32(V < 2)
	j = V
	goto l
m:
	if y != 0 {
		l = d
		aa = y
		goto B
	}
	W = d - e
	if W < j {
		ai = W
		goto G
	}
	z = d - j
	goto n
o:
	m.StepsLeft = b - 1
	a9 = Fn8997(m, c, e, z, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	ba = m.G1
	if ba == X {
		q = c
		r = d
		s = z
		t = j
		u = X
		goto a
	}
	k = a9
	goto p
q:
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = bc
	goto r
s:
	m.StepsLeft = b - 1
	be = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, k, d, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		q = c
		r = d
		s = k
		t = A
		u = 2
		goto a
	}
	B = be
	goto t
u:
	if B != 0 {
		goto S
	}
	C = d
T:
	bh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	K = C - bh
	if uint32(K) < uint32(e) {
		o = C
		p = K
		goto b
	}
	f = C
	D = K
	goto v
S:
	C = k
	goto T
w:
	m.StepsLeft = b - 1
	bj = Fn8997(m, c, e, D, f)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		q = c
		r = f
		s = D
		t = B
		u = 3
		goto a
	}
	h = bj
	goto x
y:
	m.StepsLeft = b - 1
	bm = Fn4669(m, h, f, 0, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		q = c
		r = f
		s = h
		t = B
		u = 4
		goto a
	}
	Y = bm
	goto z
A:
	if Y == 13 {
		goto U
	}
	Z = f
V:
	o = Z
	p = h
	goto b
U:
	Z = h
	goto V
C:
	n = l - 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = bq - 10
	switch L {
	case 0:
		goto W
	default:
		o = l
		p = L
		goto b
	case 3:
		ae = L
	}
X:
	af = n
	ag = ae
	goto D
W:
	br = base.B2i32(uint32(n) <= uint32(e))
	if uint32(n) <= uint32(e) {
		ae = br
		goto X
	}
	ab = l - 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bs = base.B2i32(ac == 13)
	if ac == 13 {
		goto Y
	}
	ad = n
Z:
	o = ad
	p = bs
	goto b
Y:
	ad = ab
	goto Z
E:
	ah = p
	goto F
H:
	m.StepsLeft = b
	return ai
}
func Fn9861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, am, an, ao, ap, aq, r, ar, as, at, au, av, c, f, J, K int32
	var i, aw, ax, ay, az, aA, aB, aC, g, aD, L, w, d, aE, x, aF int32
	var N, O, P, B, C, aG, Q, aH, j, k, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, s, aQ, aR, aS, aT, aU, aV, aW, R, aX, aY, aZ, D, a0 int32
	var S, T, a1, a2, a3, a4, a5, a6, a7, U, a8, a9, ba, bb, bc, V int32
	var bd, be, W, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, bo, bp, bq int32
	var br, bs, E, bt, F, bu, bv, X, Y, Z, G, bw, aa, bx, by, bz int32
	var ab, bA, bB, ac, bC, bD, bE, bF, bG, ad, bH, bI, bJ, bK, bL, bM int32
	var H, I, bN, bO, bP, e, bQ, bR, ae, bS, af, ag, t, y, z, bT int32
	var ah, bU, bV, bW, ai, A, bX, bY, aj, ak, bZ, b0, b1, b2, al, b3 int32
	var b4, b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, u, cc, cd int32
	var ce int32
	_ = b0
	v = 0
	am = m.G1
	if am == 2 {
		goto i
	}
	c = l0
	f = l1
	J = v
	K = v
	i = v
j:
	aw = m.G1
	if aw == 2 {
		goto k
	}
	g = v
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	w = J
	d = K
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	x = w
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	B = x
	C = d
r:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(g == Q) != 0 {
		goto s
	}
t:
	j = B
	k = C
c:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	H = j
	I = k
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	e = H
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	t = f
	y = I
	z = i
C:
	bT = m.G1
	ah = 0
	if z&base.B2i32(bT == ah) == ah {
		goto D
	}
	A = y
E:
	bX = m.G1
	bY = m.G1
	if bY != 0 {
		goto F
	}
	aj = base.B2i32(t == A)
G:
	if aj != 0 {
		goto H
	}
	ak = 1
I:
	if ak == 0 {
		goto d
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	b2 = m.G1
	if b2 == 0 {
		goto L
	}
d:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	at = *(*int32)(unsafe.Add(a, uint32(r)+12))
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ar
	f = av
	J = as
	K = at
	i = au
	goto j
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	m.StepsLeft = b
	return 0
k:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	w = base.B2i32(L&542720 == 0)
	d = L
	goto n
o:
	if w != 0 {
		H = w
		I = d
		goto y
	}
	x = base.B2i32(c == 0)
	goto p
q:
	if x != 0 {
		j = x
		k = d
		goto c
	}
	N = c & 3
	if N != 0 {
		j = N
		k = d
		goto c
	}
	O = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		j = O
		k = d
		goto c
	}
	P = d & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = O
	C = P
	goto r
s:
	m.StepsLeft = b - 1
	Fn5245(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		l = f
		n = B
		o = C
		p = i
		q = 0
		goto a
	}
	goto t
u:
	aJ = m.G1
	if aJ == 2 {
		goto N
	}
	s = c
O:
	aQ = m.G1
	if aQ == 2 {
		goto P
	}
	R = 0
Q:
	aX = m.G1
	if aX == 0 {
		goto R
	}
	D = s
S:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(R == S) != 0 {
		goto T
	}
U:
	a2 = m.G1
	if a2 == 0 {
		goto V
	}
b:
	V = 1
	bd = m.G1
	if bd == V {
		l = f
		n = j
		o = k
		p = i
		q = V
		goto a
	}
	goto v
N:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	s = aP
	goto O
W:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + U
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + U
	goto b
P:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	R = aW
	goto Q
R:
	if s == 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if aY&8 == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[74]))
	D = aZ
	goto S
T:
	T = 0
	m.StepsLeft = b - 1
	Fn5099(m, D, 25292027, T)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto W
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	W = 0
	bf = m.G1
	if bf == 2 {
		goto X
	}
	h = c
Y:
	bm = m.G1
	if bm == 2 {
		goto Z
	}
	E = W
aa:
	bt = m.G1
	if bt != 0 {
		goto ab
	}
	F = base.B2i32(h == 0)
ac:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto ad
	}
	if F != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&2048 != 0 {
		goto e
	}
	Y = base.B2i32(X&16415 != 16389)
ae:
	if Y != 0 {
		goto af
	}
	Z = 1
ag:
	G = 0
	bw = m.G1
	if base.B2i32(bw == G)|base.B2i32(E == G) != 0 {
		goto ah
	}
	aa = G
ai:
	if aa != 0 {
		goto aj
	}
ak:
	by = m.G1
	if by == 0 {
		goto g
	}
e:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
am:
	bB = m.G1
	if bB == 0 {
		goto an
	}
g:
	bM = m.G1
	if bM == 1 {
		l = f
		n = j
		o = k
		p = i
		q = 2
		goto a
	}
	goto x
X:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = bl
	goto Y
h:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ac
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ad
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = h
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ad
	goto g
Z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	E = bs
	goto aa
ab:
	F = W
	goto ac
ad:
	Y = F
	goto ae
af:
	Z = bu
	goto ag
ah:
	aa = Z
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn9598(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ac = 0
		goto h
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5243(m, h)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bA = m.G1
	if bA == ab {
		ac = ab
		goto h
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	bO = Fn4627(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		l = f
		n = H
		o = I
		p = i
		q = 3
		goto a
	}
	e = bO
	goto A
B:
	if e == 0 {
		goto ao
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+68)))
	ae = bR & 16777215
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 127
	ag = int32(uint32(bS)>>22) & af
	t = ae
	y = ag
	z = base.B2i32(ag != af)
	goto C
ao:
	ae = 0
	goto ap
D:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 4) != 0 {
		goto aq
	}
	ai = y
ar:
	A = ai
	goto E
aq:
	m.StepsLeft = b - 1
	bV = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		l = t
		n = e
		o = y
		p = z
		q = 4
		goto a
	}
	ai = bV
	goto ar
F:
	aj = A
	goto G
H:
	ak = bX
	goto I
J:
	m.StepsLeft = b - 1
	b0 = Fn4656(m, c, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = t
		n = e
		o = A
		p = z
		q = 5
		goto a
	}
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto f
	}
	if al&3145728 != 1048576 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b3 != 1 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if b4&1 == 0 {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = al & -3145729
	goto d
M:
	m.StepsLeft = b
	return c
}
func Fn9957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, bC, bD, e, z int32
	var p, t, aC, I, Y, bE, bF, bG, bH, bI, bJ, bK, f, bL, bM, Z int32
	var aa, bN, aD, bO, bP, g, bQ, bR, bS, bT, bU, bV, bW, bX, J, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, aE, aF, b6, b7, aG, b8, b9, ca, cb int32
	var cc, cd, aH, ce, cf, cg, ch, ci, aI, aJ, cj, c, ck, cl, h, cm int32
	var aK, cn, co, cp, cq, cr, ab, cs, ct, cu, u, aL, ac, cv, cw, cx int32
	var cy, cz, cA, cB, K, cC, cD, A, cE, aM, cF, aN, cG, cH, aO, cI int32
	var v, cJ, L, cK, cL, aP, cM, w, cN, ad, cO, cP, cQ, cR, ae, af int32
	var ag, ah, cS, cT, cU, cV, cW, cX, ai, cY, cZ, c0, c1, c2, c3, c4 int32
	var aQ, c5, N, c6, aR, c7, c8, c9, da, db, aS, dc, dd, d, O, de int32
	var df, dg, dh, di, dj, dk, P, dl, aT, dm, aU, aV, dn, B, aW, Q int32
	var aX, do, aY, dp, dq, dr, aZ, ds, dt, du, dv, aj, dw, dx, dy, ak int32
	var al, dz, dA, dB, dC, dD, dE, a0, dF, dG, dH, dI, dJ, R, dK, dL int32
	var x, dM, a1, dN, dO, dP, dQ, dR, am, dS, dT, dU, C, an, a2, dV int32
	var dW, dX, dY, dZ, d0, d1, a3, d2, d3, ao, d4, a4, d5, d6, a5, d7 int32
	var d8, d9, ea, eb, ec, ed, ap, ee, ef, eg, a6, eh, D, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, a7, es, et, y, a8, eu, E, a9, S int32
	var ba, bb, bc, ev, ew, q, T, ex, ey, bd, ez, aq, ar, eA, as, be int32
	var eB, bf, bg, eC, eD, eE, eF, eG, eH, eI, eJ, bh, bi, eK, at, eL int32
	var eM, eN, eO, eP, U, eQ, eR, eS, eT, F, au, bj, bk, eU, eV, eW int32
	var eX, eY, eZ, e0, av, e1, e2, aw, e3, e4, G, V, W, e5, bl, e6 int32
	var bm, e7, e8, ax, e9, ay, fa, bn, az, aA, fb, aB, fc, fd, fe, bo int32
	var bp, bq, br, ff, fg, fh, fi, fj, fk, X, fl, fm, fn, fo, fp, i int32
	var j, k, l, n, o, fq, fr, fs, ft, fu, fv, s, fw, fx, fy int32
	_, _ = c3, fc
	H = 0
	bs = m.G1
	if bs == 2 {
		goto o
	}
	e = l0
	z = l1
	p = l2
	t = l3
	aC = H
	I = H
	Y = H
p:
	bE = m.G1
	if bE == 2 {
		goto q
	}
	f = H
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	aa = aC
t:
	bN = m.G1
	aD = 0
	if base.B2i32(bN == aD)|base.B2i32(f == aD) != 0 {
		goto u
	}
	g = Y
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	c = t
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	h = I
z:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	if p != 0 {
		goto E
	}
	aQ = 4666
F:
	c5 = m.G1
	if c5 != 0 {
		goto G
	}
	N = aQ
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	dJ = m.G1
	if dJ != 0 {
		goto K
	}
	R = base.B2i32(e == 0)
L:
	dK = m.G1
	if dK == 0 {
		goto M
	}
	x = R
N:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	D = e
P:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	bh = D
	bi = x
U:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 8) != 0 {
		goto V
	}
W:
	fp = m.G1
	if fp == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = bx
	z = bD
	p = by
	t = bz
	aC = bA
	I = bB
	Y = bC
	goto p
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = o
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = n
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 28
	m.StepsLeft = b
	return 0
q:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto r
s:
	bM = m.G0
	Z = bM - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = t
	aa = Z
	goto t
u:
	m.StepsLeft = b - 1
	bO = Fn9954(m, t)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = e
		j = p
		k = t
		l = I
		n = Y
		o = 0
		goto a
	}
	g = bO
	goto v
w:
	bR = m.G1
	if bR == 2 {
		goto Y
	}
	J = z
Z:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	aE = 0
ab:
	if base.B2i32(bY == 0)|base.B2i32(aE == 0) != 0 {
		goto ac
	}
	aG = J
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = 1
	cj = m.G1
	if cj == aJ {
		i = e
		j = p
		k = t
		l = I
		n = g
		o = aJ
		goto a
	}
	c = aI
	goto x
Y:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	J = bX
	goto Z
af:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aH
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = J
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aH
	aI = 0
	goto h
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aE = b5
	goto ab
ac:
	aF = 1
	m.StepsLeft = b - 1
	b6 = Fn4433(m, J, aF)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == aF {
		goto af
	}
	aG = b6
	goto ad
ae:
	aI = aG
	goto h
y:
	cl = *(*int32)(unsafe.Add(a, uint32(z+4)))
	h = cl
	goto z
A:
	aK = 0
	cn = m.G1
	if cn == 2 {
		goto ag
	}
	u = c
	aL = h
	ac = aK
ah:
	cv = m.G1
	if cv == 2 {
		goto ai
	}
	K = aK
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
	A = aL
al:
	cE = m.G1
	if A != 0 {
		goto am
	}
	aM = 1
an:
	if aM != 0 {
		goto ao
	}
	v = u
ap:
	cJ = m.G1
	if cJ != 0 {
		goto aq
	}
	L = v + 4
ar:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(K == 1) != 0 {
		goto as
	}
	w = A
at:
	cN = m.G1
	if cN == 0 {
		goto au
	}
	ad = L
av:
	cO = m.G1
	if cO == 0 {
		goto aw
	}
ax:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(K == 2) != 0 {
		goto ay
	}
b:
	cR = m.G1
	if cR == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c1 = m.G1
	if c1 == 1 {
		i = e
		j = p
		k = c
		l = h
		n = g
		o = 2
		goto a
	}
	goto B
ag:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u = cs
	aL = cu
	ac = ct
	goto ah
d:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ah
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ae
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ag
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto c
ai:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	K = cB
	goto aj
ak:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	A = base.B2i32(cD&31 != 2)
	goto al
am:
	aM = cE
	goto an
ao:
	cF = m.G1
	aN = 0
	if base.B2i32(cF == aN)|base.B2i32(K == aN) != 0 {
		goto az
	}
	aO = u
aA:
	cI = m.G1
	if cI == 0 {
		goto c
	}
	v = aO
	goto ap
az:
	m.StepsLeft = b - 1
	cG = Fn4448(m, u)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		ae = u
		af = A
		ag = ac
		ah = 0
		goto d
	}
	aO = cG
	goto aA
aq:
	L = ac
	goto ar
as:
	m.StepsLeft = b - 1
	cL = Fn4450(m, v)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cM = m.G1
	if cM == aP {
		ae = v
		af = A
		ag = L
		ah = aP
		goto d
	}
	w = cL
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	ad = base.B2i32(w == 0)
	goto av
aw:
	if ad != 0 {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5669(m, v, w)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		ae = v
		af = w
		ag = ad
		ah = 2
		goto d
	}
	goto b
C:
	m.StepsLeft = b - 1
	c3 = Fn9955(m, c, g)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = e
		j = p
		k = c
		l = h
		n = g
		o = 3
		goto a
	}
	goto D
E:
	aQ = p
	goto F
G:
	N = p
	goto H
I:
	aR = 0
	c7 = m.G1
	if c7 == 2 {
		goto aB
	}
	d = c
	O = N
aC:
	de = m.G1
	if de == 2 {
		goto aD
	}
	P = aR
aE:
	dl = m.G1
	if dl != 0 {
		goto aF
	}
	aT = base.B2i32(d == 0)
aG:
	dm = m.G1
	if dm == 0 {
		goto aH
	}
aI:
	do = m.G1
	aY = 0
	if base.B2i32(do == aY)|base.B2i32(P == aY) != 0 {
		goto aJ
	}
aK:
	dq = m.G1
	if dq == 0 {
		goto i
	}
e:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(P == 1) != 0 {
		goto aL
	}
aM:
	dt = m.G1
	if dt == 0 {
		goto aN
	}
aO:
	du = m.G1
	if du == 0 {
		goto aP
	}
	aj = d
aQ:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(P == 2) != 0 {
		goto aR
	}
aS:
	dy = m.G1
	if dy == 0 {
		goto aT
	}
i:
	dI = m.G1
	if dI == 1 {
		i = e
		j = N
		k = c
		l = h
		n = g
		o = 4
		goto a
	}
	goto J
aB:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(aS)))
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	d = dc
	O = dd
	goto aC
f:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = al
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ak
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = O
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	goto i
aD:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	P = dk
	goto aE
aF:
	aT = aR
	goto aG
aH:
	if aT != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU&31 != 2 {
		goto e
	}
	aV = 8194
	if aU&aV == aV {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d+68))) = O
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	B = dn
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = B | 131072
	if B != aW {
		goto aV
	}
aW:
	goto aI
aV:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == Q {
		goto aX
	}
	aX = Q
aY:
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if Q != B {
		B = Q
		goto aU
	}
	goto aW
aX:
	aX = aW
	goto aY
aJ:
	m.StepsLeft = b - 1
	Fn4422(m, d, 5049, O)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ak = d
		al = 0
		goto f
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5102(m, d, 2)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	ds = m.G1
	if ds == aZ {
		ak = d
		al = aZ
		goto f
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = dv
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25193039, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		ak = aj
		al = 2
		goto f
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	R = N
	goto L
M:
	if R != 0 {
		bh = e
		bi = R
		goto U
	}
	dL = *(*int32)(unsafe.Add(a, _consts[75]))
	x = dL
	goto N
O:
	a1 = 0
	dN = m.G1
	if dN == 2 {
		goto aZ
	}
	C = e
	an = x
	a2 = a1
a0:
	dV = m.G1
	if dV == 2 {
		goto a1
	}
	a3 = a1
a2:
	d2 = m.G1
	if d2 == 0 {
		goto a3
	}
	ao = a2
a4:
	d4 = m.G1
	a4 = 0
	if base.B2i32(d4 == a4)|base.B2i32(a3 == a4) != 0 {
		goto a5
	}
	a5 = C
a6:
	d7 = m.G1
	if d7 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eh = m.G1
	if eh == 1 {
		i = e
		j = x
		k = c
		l = h
		n = g
		o = 5
		goto a
	}
	D = a6
	goto P
aZ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(am)))
	dT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(am)+8))
	C = dS
	an = dT
	a2 = dU
	goto a0
a8:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	a6 = 0
	goto j
a1:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	a3 = d1
	goto a2
a3:
	m.StepsLeft = b - 1
	d3 = Fn12754(m, C)
	a = m.M
	b = m.StepsLeft
	ao = d3
	goto a4
a5:
	m.StepsLeft = b - 1
	d5 = Fn9745(m, C, ao, an)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a8
	}
	a5 = d5
	goto a6
a7:
	a6 = a5
	goto j
Q:
	m.StepsLeft = b - 1
	Fn9956(m, 0, D, c)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		i = D
		j = x
		k = c
		l = h
		n = g
		o = 6
		goto a
	}
	goto R
S:
	el = m.G1
	if el == 2 {
		goto a9
	}
	a7 = 0
ba:
	es = m.G1
	if es == 0 {
		goto bb
	}
bc:
	eB = m.G1
	bf = 0
	if base.B2i32(eB == bf)|base.B2i32(a7 == bf) != 0 {
		goto bd
	}
be:
	eD = m.G1
	if eD == 0 {
		goto bf
	}
k:
	eJ = m.G1
	if eJ == 1 {
		i = D
		j = x
		k = c
		l = h
		n = g
		o = 7
		goto a
	}
	goto T
bg:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bg
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	goto k
a9:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	a7 = er
	goto ba
bb:
	et = m.G0
	y = et - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8&30 != 2 {
		goto l
	}
	if a8&4096 != 0 {
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	E = eu
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = E | 4096
	if a9 == E {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == S {
		goto bi
	}
	ba = S
bj:
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if E != S {
		E = S
		goto bh
	}
l:
	bb = *(*int32)(unsafe.Add(a, _consts[16]))
	if bb == 0 {
		goto bk
	}
	q = bb
bl:
	T = *(*int32)(unsafe.Add(a, uint32(q+132)))
	ex = *(*int32)(unsafe.Add(a, uint32(q+136)))
	if T != ex {
		goto bm
	}
	bd = q + 128
	ez = *(*int32)(unsafe.Add(a, uint32(bd)))
	if T != 0 {
		goto bn
	}
	aq = 64
bo:
	m.StepsLeft = b - 1
	ar = Fn12773(m, ez, aq<<2)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(q+136))) = aq
	*(*int32)(unsafe.Add(a, uint32(bd))) = ar
	eA = *(*int32)(unsafe.Add(a, uint32(q+132)))
	as = eA
	be = ar
bp:
	*(*int32)(unsafe.Add(a, uint32(q+132))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(be+as<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = y + 8
g:
	m.G0 = y + 16
	goto k
bi:
	ba = a9
	goto bj
bk:
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bc
	ev = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+12)))
	q = ew
	goto bl
bm:
	ey = *(*int32)(unsafe.Add(a, uint32(q+128)))
	as = T
	be = ey
	goto bp
bn:
	aq = T << 1
	goto bo
bd:
	bg = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25167500, bg)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bg
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	at = 0
	eL = m.G1
	if eL == 2 {
		goto bq
	}
	F = z
	au = c
	bj = at
	bk = at
br:
	eU = m.G1
	if eU == 2 {
		goto bs
	}
	av = at
bt:
	e1 = m.G1
	if e1 == 0 {
		goto bu
	}
	G = au
	V = bj
	W = bk
bv:
	e5 = m.G1
	if G != 0 {
		goto bw
	}
	bl = 1
bx:
	if bl != 0 {
		goto by
	}
	ay = G
bz:
	fa = m.G1
	if fa == 0 {
		goto bA
	}
	az = F
	aA = V
bB:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(av == 1) != 0 {
		goto bC
	}
bD:
	fe = m.G1
	if fe == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fo = m.G1
	if fo == 1 {
		i = bh
		j = bi
		k = c
		l = h
		n = g
		o = 8
		goto a
	}
	goto W
bq:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	eR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	F = eQ
	au = eT
	bj = eR
	bk = eS
	goto br
n:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = br
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = W
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 16
	goto m
bs:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	av = e0
	goto bt
bu:
	e2 = m.G0
	aw = e2 - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = au
	e3 = *(*int32)(unsafe.Add(a, _consts[76]))
	e4 = *(*int32)(unsafe.Add(a, _consts[77]))
	G = e4
	V = e3
	W = aw
	goto bv
bw:
	bl = e5
	goto bx
by:
	e6 = m.G1
	bm = 0
	if base.B2i32(e6 == bm)|base.B2i32(av == bm) != 0 {
		goto bF
	}
	ax = G
bG:
	e9 = m.G1
	if e9 == 0 {
		goto bH
	}
bI:
	ay = ax
	goto bz
bF:
	m.StepsLeft = b - 1
	e7 = Fn10027(m, 25287943, 9)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		bo = F
		bp = G
		bq = V
		br = 0
		goto n
	}
	ax = e7
	goto bG
bH:
	*(*int32)(unsafe.Add(a, _consts[77])) = ax
	goto bI
bA:
	if F != 0 {
		goto bJ
	}
	bn = V
bK:
	az = bn
	aA = W + 12
	goto bB
bJ:
	bn = F
	goto bK
bC:
	aB = 1
	m.StepsLeft = b - 1
	fc = Fn10999(m, az, ay, aB, aA)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == aB {
		bo = az
		bp = ay
		bq = aA
		br = aB
		goto n
	}
	goto bD
bE:
	m.G0 = W + 16
	goto m
X:
	m.G0 = aa + 16
	m.StepsLeft = b
	return c
}
func Fn10198(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ab, ac, ad, ae, af, h, ag, ah, ai, aj, ak, al, d, K, L int32
	var i, N, j, am, an, ao, ap, aq, ar, as, p, at, au, O, P, Q int32
	var q, f, e, av, c, aw, R, S, r, y, l, n, ax, s, z, A int32
	var ay, T, az, aA, U, aB, V, aC, B, aD, C, t, aE, D, aF, aG int32
	var aH, E, W, X, u, Y, Z, aa, aI, aJ, o, v, w, x, aK, aL int32
	var aM, F, G, H, I, J, aN, aO, aP, aQ, aR, aS, k, aT, aU, aV int32
	var aW, aX, aY int64
	_ = aF
	g = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	d = l0
	K = g
	L = g
	i = g
	N = g
	j = g
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	p = g
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	q = K
	f = L
	e = N
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	r = q
	y = f
	l = i
	n = j
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	A = y
l:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(p == T) != 0 {
		goto m
	}
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	U = A
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	C = r
	t = U
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	X = C
v:
	u = X
	Y = t
	Z = l
	aa = n
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	o = u
	v = Y
	w = Z
	x = aa
a:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d = ag
	K = ah
	L = ai
	i = al
	N = aj
	j = ak
	goto d
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = H
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	m.StepsLeft = b
	return
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto f
g:
	au = m.G0
	O = au - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Q = 8
	aW = *(*int64)(unsafe.Add(a, uint32(P+Q)))
	aX = *(*int64)(unsafe.Add(a, uint32(d+Q)))
	q = P
	f = base.B2i32(aW == aX)
	e = O
	goto h
i:
	if f != 0 {
		u = q
		Y = f
		Z = i
		aa = j
		goto w
	}
	c = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	if c == 0 {
		o = c
		v = f
		w = i
		x = j
		goto a
	}
	if c&3 != 0 {
		o = c
		v = f
		w = i
		x = j
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		o = c
		v = f
		w = i
		x = j
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = R & -2
	r = c
	y = S
	l = S
	n = R
	goto j
k:
	s = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27877520 {
		U = s
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if z != 0 {
		s = z
		goto B
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, l, 27877520)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = r
		G = A
		H = l
		I = n
		J = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	V = r + 20
	if n&1 == 0 {
		goto C
	}
	B = V
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	C = B
	t = e + 4
	goto r
C:
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	B = aC
	goto D
s:
	D = 1
	m.StepsLeft = b - 1
	aF = Fn10146(m, t, D)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == D {
		F = C
		G = t
		H = l
		I = n
		J = D
		goto b
	}
	goto t
u:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	W = 8
	aY = *(*int64)(unsafe.Add(a, uint32(d+W)))
	*(*int64)(unsafe.Add(a, uint32(E+W))) = aY
	X = E
	goto v
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	m.G0 = e + 16
	m.StepsLeft = b
	return
y:
	m.StepsLeft = b - 1
	Fn5140(m, o, 25171316)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		F = o
		G = v
		H = w
		I = x
		J = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, w, f, g, O int32
	var P, an, ao, ap, aq, ar, as, at, h, au, av, D, i, j, aw, Q int32
	var ax, ay, n, az, R, aA, aB, aC, E, aD, aE, aF, aG, aH, o, aI int32
	var aJ, aK, aL, aM, F, G, x, S, T, aN, aO, aP, aQ, aR, aS, aT int32
	var U, aU, aV, H, V, aW, aX, aY, I, J, aZ, W, a0, a1, X, a2 int32
	var a3, a4, a5, a6, a7, a8, p, a9, ba, bb, Y, bc, c, bd, y, K int32
	var be, bf, z, Z, bg, bh, bi, bj, L, aa, bk, bl, ab, A, d, N int32
	var bm, bn, bo, bp, bq, br, ac, bs, q, r, s, t, u, bt, bu, bv int32
	var bw, bx, by, k, bz, bA, bB int32
	var bC, B, bD, l, v int64
	C = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	w = l0
	f = l1
	g = l2
	O = C
	P = C
	B = 0
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	h = C
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	i = O
	j = P
i:
	aw = m.G1
	Q = 0
	if base.B2i32(aw == Q)|base.B2i32(h == Q) != 0 {
		goto j
	}
k:
	ay = m.G1
	if ay != 0 {
		goto l
	}
	n = i + 8
m:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	l = B
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	c = g
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	A = n
	d = f
	N = j
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	ac = d
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int64)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = ai
	f = am
	g = aj
	O = ak
	P = al
	B = bC
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 28
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	h = at
	goto g
h:
	av = m.G0
	D = av - 32
	m.G0 = D
	i = D
	j = D + 8
	goto i
j:
	m.StepsLeft = b - 1
	Fn10478(m, w, f, j)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = w
		r = f
		s = g
		t = j
		v = B
		u = 0
		goto a
	}
	goto k
l:
	n = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn10479(m, i, n)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		q = n
		r = f
		s = g
		t = j
		v = B
		u = R
		goto a
	}
	goto o
p:
	bD = *(*int64)(unsafe.Add(a, uint32(i)))
	l = bD
	goto q
r:
	E = 0
	aD = m.G1
	if aD == 2 {
		goto B
	}
	F = g
	G = 32
	x = 27878784
	S = E
	T = E
C:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	U = E
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	I = S
	J = T
G:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(U == W) != 0 {
		goto H
	}
	X = x
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		q = n
		r = f
		s = g
		t = j
		v = l
		u = 2
		goto a
	}
	c = Y
	goto s
B:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = aI
	G = aJ
	x = aK
	S = aM
	T = aL
	goto C
K:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	Y = 0
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	U = aT
	goto E
F:
	aV = m.G0
	H = aV - 16
	m.G0 = H
	m.StepsLeft = b - 1
	V = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = V
	aW = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	I = aY
	J = H
	goto G
H:
	m.StepsLeft = b - 1
	a0 = Fn5676(m, I, F, G, x)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto K
	}
	X = a0
	goto I
J:
	m.G0 = J + 16
	Y = X
	goto c
t:
	y = c + 20
	K = c + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if be&1 == 0 {
		goto L
	}
	z = y
M:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	*(*int32)(unsafe.Add(a, uint32(z+20))) = 2
	Z = z + 28
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bh = bg&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bi&1 == 0 {
		goto N
	}
	L = y
O:
	*(*int64)(unsafe.Add(a, uint32(L))) = l
	aa = L + 28
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	bl = bk & 51199
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bl)
	ab = base.I32_wrap_i64(l)
	A = ab & 1
	d = ab
	N = K
	goto u
L:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bf
	goto M
N:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	L = bj
	goto O
v:
	if A != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d&2 != 0 {
		goto b
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = A
		r = d
		s = c
		t = N
		v = l
		u = 3
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	bq = Fn10403(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		q = A
		r = d
		s = c
		t = N
		v = l
		u = 4
		goto a
	}
	ac = bq
	goto z
A:
	m.G0 = i + 32
	m.StepsLeft = b
	return ac
}
func Fn10428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, w, f, g, O int32
	var P, an, ao, ap, aq, ar, as, at, h, au, av, D, i, j, aw, Q int32
	var ax, ay, n, az, R, aA, aB, aC, E, aD, aE, aF, aG, aH, o, aI int32
	var aJ, aK, aL, aM, F, G, x, S, T, aN, aO, aP, aQ, aR, aS, aT int32
	var U, aU, aV, H, V, aW, aX, aY, I, J, aZ, W, a0, a1, X, a2 int32
	var a3, a4, a5, a6, a7, a8, p, a9, ba, bb, Y, bc, c, bd, y, K int32
	var be, bf, z, Z, bg, bh, bi, bj, L, aa, bk, bl, ab, A, d, N int32
	var bm, bn, bo, bp, bq, br, ac, bs, q, r, s, t, u, bt, bu, bv int32
	var bw, bx, by, k, bz, bA, bB int32
	var bC, B, bD, l, v int64
	C = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	w = l0
	f = l1
	g = l2
	O = C
	P = C
	B = 0
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	h = C
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	i = O
	j = P
i:
	aw = m.G1
	Q = 0
	if base.B2i32(aw == Q)|base.B2i32(h == Q) != 0 {
		goto j
	}
k:
	ay = m.G1
	if ay != 0 {
		goto l
	}
	n = i + 8
m:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	l = B
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	c = g
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	A = n
	d = f
	N = j
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	ac = d
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int64)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = ai
	f = am
	g = aj
	O = ak
	P = al
	B = bC
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 28
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	h = at
	goto g
h:
	av = m.G0
	D = av - 32
	m.G0 = D
	i = D
	j = D + 8
	goto i
j:
	m.StepsLeft = b - 1
	Fn10478(m, w, f, j)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = w
		r = f
		s = g
		t = j
		v = B
		u = 0
		goto a
	}
	goto k
l:
	n = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn10480(m, i, n)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		q = n
		r = f
		s = g
		t = j
		v = B
		u = R
		goto a
	}
	goto o
p:
	bD = *(*int64)(unsafe.Add(a, uint32(i)))
	l = bD
	goto q
r:
	E = 0
	aD = m.G1
	if aD == 2 {
		goto B
	}
	F = g
	G = 32
	x = 27878784
	S = E
	T = E
C:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	U = E
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	I = S
	J = T
G:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(U == W) != 0 {
		goto H
	}
	X = x
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		q = n
		r = f
		s = g
		t = j
		v = l
		u = 2
		goto a
	}
	c = Y
	goto s
B:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = aI
	G = aJ
	x = aK
	S = aM
	T = aL
	goto C
K:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	Y = 0
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	U = aT
	goto E
F:
	aV = m.G0
	H = aV - 16
	m.G0 = H
	m.StepsLeft = b - 1
	V = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = V
	aW = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	I = aY
	J = H
	goto G
H:
	m.StepsLeft = b - 1
	a0 = Fn5676(m, I, F, G, x)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto K
	}
	X = a0
	goto I
J:
	m.G0 = J + 16
	Y = X
	goto c
t:
	y = c + 20
	K = c + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if be&1 == 0 {
		goto L
	}
	z = y
M:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	*(*int32)(unsafe.Add(a, uint32(z+20))) = 2
	Z = z + 28
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bh = bg&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bi&1 == 0 {
		goto N
	}
	L = y
O:
	*(*int64)(unsafe.Add(a, uint32(L))) = l
	aa = L + 28
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	bl = bk & 51199
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bl)
	ab = base.I32_wrap_i64(l)
	A = ab & 1
	d = ab
	N = K
	goto u
L:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bf
	goto M
N:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	L = bj
	goto O
v:
	if A != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d&2 != 0 {
		goto b
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = A
		r = d
		s = c
		t = N
		v = l
		u = 3
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	bq = Fn10422(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		q = A
		r = d
		s = c
		t = N
		v = l
		u = 4
		goto a
	}
	ac = bq
	goto z
A:
	m.G0 = i + 32
	m.StepsLeft = b
	return ac
}
func Fn10857(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, cE, cF, cG, cH, cI, aF, cJ, cK, cL, c, bm, bn, cM, cN, cO int32
	var cP, cQ, cR, cS, j, cT, cU, cV, w, aG, bo, bp, bq, ab, br, bs int32
	var bt, ac, bu, bv, bw, bx, ad, by, e, d, f, x, cW, ae, af, aH int32
	var aI, bz, aJ, bA, bB, aK, y, z, A, k, l, n, ag, ah, bC, bD int32
	var aL, bE, bF, bG, B, ai, cX, cY, h, cZ, o, C, aM, D, bH, bI int32
	var E, p, F, bJ, c0, aj, ak, aN, aO, bK, aP, bL, bM, aQ, G, H int32
	var I, aR, aS, aT, al, am, bN, bO, aU, bP, bQ, bR, J, an, c1, bS int32
	var bT, c2, K, c3, g, i, bU, q, c4, ao, ap, aV, aW, bV, aX, bW int32
	var bX, aY, L, N, O, bY, bZ, b0, aq, ar, b1, b2, aZ, b3, b4, b5 int32
	var P, as, c5, b6, b7, c6, r, s, t, a0, Q, b8, b9, R, u, S int32
	var ca, c7, at, au, a1, a2, cb, a3, cc, cd, a4, T, U, V, a5, a6 int32
	var a7, av, aw, ce, cf, a8, cg, ch, ci, W, ax, c8, cj, ck, c9, ay int32
	var a9, ba, da, cl, db, dc, dd, de, df, dg, dh, az, di, dj, dk, dl int32
	var dm, dn, do, bb, dp, cm, dq, dr, aA, ds, dt, cn, du, co, dv, cp int32
	var cq, dw, dx, dy, dz, dA, cr, dB, dC, dD, dE, dF, cs, dG, v, dH int32
	var aB, dI, ct, dJ, dK, dL, dM, dN, bc, dO, dP, dQ, aC, bd, cu, dR int32
	var dS, dT, dU, dV, dW, dX, cv, dY, dZ, be, d0, cw, d1, d2, cx, d3 int32
	var d4, d5, d6, d7, d8, d9, bf, ea, eb, ec, cy, cz, ed, aD, ee, ef int32
	var eg, X, eh, ei, cA, ej, ek, el, em, en, bg, eo, ep, eq, bh, bi int32
	var cB, er, es, et, eu, ev, ew, ex, cC, ey, ez, bj, eA, cD, eB, eC int32
	var eD, eE, eF, eG, eH, bk, eI, eJ, eK, eL, eM, eN, Y, Z, aa, eO int32
	var eP, eQ, eR, eS, eT, bl, eU, eV, eW int32
	var eX, eY, eZ, e0, e1 int64
	aE = 0
	cE = m.G1
	if cE == 2 {
		goto s
	}
	c = l0
	bm = aE
	bn = aE
t:
	cM = m.G1
	if cM == 2 {
		goto u
	}
	j = aE
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	ay = c
	a9 = bm
	ba = bn
x:
	da = m.G1
	cl = 0
	if base.B2i32(da == cl)|base.B2i32(j == cl) != 0 {
		goto y
	}
	v = a9
z:
	dH = m.G1
	if dH != 0 {
		goto A
	}
	aB = ay + ba
B:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	aD = aB
D:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	X = aD
F:
	eh = m.G1
	if eh == 0 {
		goto G
	}
H:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
J:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
l:
	m.StepsLeft = b
	return
s:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	cK = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c = cJ
	bm = cL
	bn = cK
	goto t
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aa
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Y
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ba
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 12
	m.StepsLeft = b
	return
u:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	j = cS
	goto v
w:
	cU = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cU
	eX = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, _consts[81])) = eX
	eY = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, _consts[83])) = eY
	eZ = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, _consts[85])) = eZ
	e0 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, _consts[87])) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, _consts[89])) = e1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cV != 0 {
		goto L
	}
	h = 43
M:
	cZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if cZ != 0 {
		goto N
	}
	K = h
O:
	c3 = *(*int32)(unsafe.Add(a, _consts[91]))
	if c3 == 1 {
		goto P
	}
	r = K
Q:
	s = r + 28520544
	t = 27881931
	a0 = 81 - r
	if a0 == 0 {
		goto R
	}
	Q = a0 - 1
	if (s^t)&3 != 0 {
		goto S
	}
	if Q == 0 {
		goto T
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[89]))) = uint8(b8)
	if b8 == 0 {
		goto U
	}
	b9 = a0 - 2
	R = r + 28520545
	u = 27881932
	S = b9
	ca = base.B2i32(b9 != 0)
V:
	if ca == 0 {
		W = R
		ax = u
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if c7 == 0 {
		T = R
		U = u
		V = S
		goto e
	}
	if uint32(S) < 4 {
		T = R
		U = u
		V = S
		goto e
	}
	at = R
	au = u
	a1 = S
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	cb = -2139062144
	if (16843008-a2|a2)&cb != cb {
		a5 = at
		a6 = au
		a7 = a1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2
	a3 = 4
	cc = at + a3
	cd = au + a3
	a4 = a1 - a3
	if 3 < uint32(a4) {
		at = cc
		au = cd
		a1 = a4
		goto W
	}
	T = cc
	U = cd
	V = a4
e:
	if V == 0 {
		W = T
		ax = U
		goto d
	}
	a5 = T
	a6 = U
	a7 = V
m:
	av = a5
	aw = a6
	ce = a7
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(cf)
	if cf == 0 {
		W = av
		ax = aw
		goto d
	}
	a8 = 1
	cg = av + a8
	ch = aw + a8
	ci = ce - a8
	if ci != 0 {
		av = cg
		aw = ch
		ce = ci
		goto X
	}
	W = cg
	ax = ch
d:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(c8)
	cj = W
	ck = ax
Y:
	m.StepsLeft = b - 1
	c9 = Fn12754(m, ck)
	a = m.M
	b = m.StepsLeft
	ay = r
	a9 = t
	ba = c9 + (cj - s)
	goto x
L:
	w = 28520587
	aG = 37
	if (w^c)&3 != 0 {
		goto Z
	}
	if c&3 == 0 {
		goto aa
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(bo)
	if bo == 0 {
		goto ab
	}
	bp = 28520588
	bq = 36
	ab = c + 1
	if ab&3 == 0 {
		e = bp
		d = ab
		f = bq
		x = 1
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(br)
	if br == 0 {
		k = bp
		l = ab
		n = bq
		goto b
	}
	bs = 28520589
	bt = 35
	ac = c + 2
	if ac&3 == 0 {
		e = bs
		d = ac
		f = bt
		x = 1
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(bu)
	if bu == 0 {
		k = bs
		l = ac
		n = bt
		goto b
	}
	bv = 3
	bw = 28520590
	bx = 34
	ad = c + bv
	if ad&bv == 0 {
		e = bw
		d = ad
		f = bx
		x = 1
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(by)
	if by == 0 {
		k = bw
		l = ad
		n = bx
		goto b
	}
	e = 28520591
	d = c + 4
	f = 33
	x = 1
c:
	if x == 0 {
		B = e
		ai = d
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cW == 0 {
		y = e
		z = d
		A = f
		goto g
	}
	if uint32(f) < 4 {
		y = e
		z = d
		A = f
		goto g
	}
	ae = e
	af = d
	aH = f
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	bz = -2139062144
	if (16843008-aI|aI)&bz != bz {
		k = ae
		l = af
		n = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI
	aJ = 4
	bA = ae + aJ
	bB = af + aJ
	aK = aH - aJ
	if 3 < uint32(aK) {
		ae = bA
		af = bB
		aH = aK
		goto ac
	}
	y = bA
	z = bB
	A = aK
g:
	if A == 0 {
		B = y
		ai = z
		goto f
	}
	k = y
	l = z
	n = A
b:
	ag = k
	ah = l
	bC = n
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bD)
	if bD == 0 {
		B = ag
		ai = ah
		goto f
	}
	aL = 1
	bE = ag + aL
	bF = ah + aL
	bG = bC - aL
	if bG != 0 {
		ag = bE
		ah = bF
		bC = bG
		goto ad
	}
	B = bE
	ai = bF
f:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cX)
	m.StepsLeft = b - 1
	cY = Fn12754(m, ai)
	a = m.M
	b = m.StepsLeft
	h = cY + (B - w) + 43
	goto M
Z:
	y = w
	z = c
	A = aG
	goto g
aa:
	e = w
	d = c
	f = aG
	x = 1
	goto c
ab:
	k = w
	l = c
	n = aG
	goto b
N:
	o = h + 28520544
	C = 25315119
	aM = 81 - h
	if aM == 0 {
		goto ae
	}
	D = aM - 1
	if (o^C)&3 != 0 {
		goto af
	}
	if D == 0 {
		goto ag
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[89]))) = uint8(bH)
	if bH == 0 {
		goto ah
	}
	bI = aM - 2
	E = h + 28520545
	p = 25315120
	F = bI
	bJ = base.B2i32(bI != 0)
ai:
	if bJ == 0 {
		J = E
		an = p
		goto h
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if c0 == 0 {
		G = E
		H = p
		I = F
		goto i
	}
	if uint32(F) < 4 {
		G = E
		H = p
		I = F
		goto i
	}
	aj = E
	ak = p
	aN = F
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	bK = -2139062144
	if (16843008-aO|aO)&bK != bK {
		aR = aj
		aS = ak
		aT = aN
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO
	aP = 4
	bL = aj + aP
	bM = ak + aP
	aQ = aN - aP
	if 3 < uint32(aQ) {
		aj = bL
		ak = bM
		aN = aQ
		goto aj
	}
	G = bL
	H = bM
	I = aQ
i:
	if I == 0 {
		J = G
		an = H
		goto h
	}
	aR = G
	aS = H
	aT = I
n:
	al = aR
	am = aS
	bN = aT
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bO)
	if bO == 0 {
		J = al
		an = am
		goto h
	}
	aU = 1
	bP = al + aU
	bQ = am + aU
	bR = bN - aU
	if bR != 0 {
		al = bP
		am = bQ
		bN = bR
		goto ak
	}
	J = bP
	an = bQ
h:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(c1)
	bS = J
	bT = an
al:
	m.StepsLeft = b - 1
	c2 = Fn12754(m, bT)
	a = m.M
	b = m.StepsLeft
	K = c2 + (bS - o) + h
	goto O
ae:
	bS = o
	bT = C
	goto al
af:
	G = o
	H = C
	I = D
	goto i
ag:
	E = o
	p = C
	F = D
	bJ = base.B2i32(D != 0)
	goto ai
ah:
	aR = o
	aS = C
	aT = D
	goto n
P:
	g = K + 28520544
	i = 25316220
	bU = 81 - K
	if bU == 0 {
		goto am
	}
	q = bU - 1
	if (g^i)&3 != 0 {
		goto an
	}
	if base.B2i32(q != 0) == 0 {
		P = g
		as = i
		goto j
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if c4 == 0 {
		L = g
		N = i
		O = q
		goto k
	}
	if uint32(q) < 4 {
		L = g
		N = i
		O = q
		goto k
	}
	ao = g
	ap = i
	aV = q
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	bV = -2139062144
	if (16843008-aW|aW)&bV != bV {
		bY = ao
		bZ = ap
		b0 = aV
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW
	aX = 4
	bW = ao + aX
	bX = ap + aX
	aY = aV - aX
	if 3 < uint32(aY) {
		ao = bW
		ap = bX
		aV = aY
		goto ao
	}
	L = bW
	N = bX
	O = aY
k:
	if O == 0 {
		P = L
		as = N
		goto j
	}
	bY = L
	bZ = N
	b0 = O
ap:
	aq = bY
	ar = bZ
	b1 = b0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(b2)
	if b2 == 0 {
		P = aq
		as = ar
		goto j
	}
	aZ = 1
	b3 = aq + aZ
	b4 = ar + aZ
	b5 = b1 - aZ
	if b5 != 0 {
		aq = b3
		ar = b4
		b1 = b5
		goto aq
	}
	P = b3
	as = b4
j:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(c5)
	b6 = P
	b7 = as
ar:
	m.StepsLeft = b - 1
	c6 = Fn12754(m, b7)
	a = m.M
	b = m.StepsLeft
	r = c6 + (b6 - g) + K
	goto Q
am:
	b6 = g
	b7 = i
	goto ar
an:
	L = g
	N = i
	O = q
	goto k
R:
	cj = s
	ck = t
	goto Y
S:
	T = s
	U = t
	V = Q
	goto e
T:
	R = s
	u = t
	S = Q
	ca = base.B2i32(Q != 0)
	goto V
U:
	a5 = s
	a6 = t
	a7 = Q
	goto m
y:
	db = m.G1
	if db == 2 {
		goto as
	}
	az = 25169818
at:
	di = m.G1
	if di == 2 {
		goto au
	}
	bb = 0
av:
	dp = m.G1
	cm = 0
	if base.B2i32(dp == cm)|base.B2i32(bb == cm) != 0 {
		goto aw
	}
	aA = az
ax:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(bb == 1) != 0 {
		goto ay
	}
	co = aA
az:
	dv = m.G1
	if dv == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dG = m.G1
	if dG == 1 {
		Y = ay
		Z = a9
		aa = 0
		goto a
	}
	v = cs
	goto z
as:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	az = dh
	goto at
p:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = cq
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + cr
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = cp
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + cr
	cs = 0
	goto o
au:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bb = do
	goto av
aw:
	m.StepsLeft = b - 1
	dq = Fn9580(m, az)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		cp = az
		cq = 0
		goto p
	}
	aA = dq
	goto ax
ay:
	m.StepsLeft = b - 1
	dt = Fn10647(m, aA)
	a = m.M
	b = m.StepsLeft
	cn = 1
	du = m.G1
	if du == cn {
		cp = aA
		cq = cn
		goto p
	}
	co = dt
	goto az
aA:
	cs = co
	goto o
A:
	aB = ay
	goto B
C:
	ct = 0
	dJ = m.G1
	if dJ == 2 {
		goto aB
	}
	aC = 28520544
	bd = aB
	cu = ct
aC:
	dR = m.G1
	if dR == 2 {
		goto aD
	}
	cv = ct
aE:
	dY = m.G1
	if dY == 0 {
		goto aF
	}
	be = cu
aG:
	d0 = m.G1
	cw = 0
	if base.B2i32(d0 == cw)|base.B2i32(cv == cw) != 0 {
		goto aH
	}
	cx = aC
aI:
	d3 = m.G1
	if d3 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cz = 1
	ed = m.G1
	if ed == cz {
		Y = aB
		Z = v
		aa = cz
		goto a
	}
	aD = cy
	goto D
aB:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	dP = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aC = dO
	bd = dP
	cu = dQ
	goto aC
aK:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aC
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	cy = 0
	goto q
aD:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	cv = dX
	goto aE
aF:
	dZ = *(*int32)(unsafe.Add(a, _consts[14]))
	be = dZ
	goto aG
aH:
	m.StepsLeft = b - 1
	d1 = Fn9585(m, be, aC, bd, 2)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto aK
	}
	cx = d1
	goto aI
aJ:
	cy = cx
	goto q
E:
	m.StepsLeft = b - 1
	ef = Fn7679(m, aD)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		Y = aD
		Z = v
		aa = 2
		goto a
	}
	X = ef
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[99])) = 28520544
	goto H
I:
	cA = 0
	ej = m.G1
	if ej == 2 {
		goto aL
	}
	bh = 25314717
	bi = X
	cB = cA
aM:
	er = m.G1
	if er == 2 {
		goto aN
	}
	cC = cA
aO:
	ey = m.G1
	if ey == 0 {
		goto aP
	}
	bj = cB
aQ:
	eA = m.G1
	cD = 0
	if base.B2i32(eA == cD)|base.B2i32(cC == cD) != 0 {
		goto aR
	}
r:
	eL = m.G1
	if eL == 1 {
		Y = X
		Z = v
		aa = 3
		goto a
	}
	goto J
aL:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bg)))
	ep = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	bh = eo
	bi = ep
	cB = eq
	goto aM
aS:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	goto r
aN:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cC = ex
	goto aO
aP:
	ez = *(*int32)(unsafe.Add(a, _consts[76]))
	bj = ez
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn10817(m, bj, bh, bi)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto aS
	}
	goto r
K:
	m.StepsLeft = b - 1
	Fn10817(m, v, 25314722, X)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		Y = X
		Z = v
		aa = 4
		goto a
	}
	goto l
	goto l
}
func Fn11062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, ac, j int32
	var k, l, n, o, A, B, C, ad, ae, af, ag, ah, ai, aj, q, ak int32
	var al, r, b, p, f, am, D, an, ao, g, ap, s, aq, t, ar, as int32
	var u, at, v, E, w, x, y, z, F, au, av, G, aw, H, ax, h int32
	var ay, I, J, K, L, N, O, az, aA, aB, aC, aD, aE, e, aF, aG int32
	var aH int32
	var P int64
	i = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	j = l0
	k = l1
	l = l2
	n = l3
	o = l4
	A = i
	B = i
	C = i
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	q = i
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	b = A
	p = B
	f = C
h:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(q == D) != 0 {
		goto i
	}
	g = k
j:
	ap = m.G1
	if ap != 0 {
		goto k
	}
	s = base.B2i32(g == 0)
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	w = g
	x = l
	y = n
	z = o
	F = s
n:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	H = f
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
r:
	h = H
a:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 32
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = V
	k = ac
	l = W
	n = X
	o = Y
	A = Z
	B = aa
	C = ab
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = O
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 32
	m.StepsLeft = c
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = aj
	goto f
g:
	al = m.G0
	r = al - 96
	m.G0 = r
	b = r
	p = r + 12
	f = 10
	goto h
i:
	m.StepsLeft = c - 1
	an = Fn10906(m, k, 158, p)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		I = k
		J = l
		K = n
		L = o
		N = p
		O = 0
		goto b
	}
	g = an
	goto j
k:
	s = p
	goto l
m:
	if s != 0 {
		h = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t == 0 {
		h = f
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ar&15 == 7 {
		h = f
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if as&16 != 0 {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	u = j + 80
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5023
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42962300954
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	E = 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 158
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 303130
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 60
	w = b + 68
	x = b + 4
	y = at
	z = u
	F = t
	goto n
o:
	m.StepsLeft = c - 1
	av = Fn11020(m, j, w, x)
	a = m.M
	c = m.StepsLeft
	G = 1
	aw = m.G1
	if aw == G {
		I = w
		J = x
		K = y
		L = z
		N = F
		O = G
		goto b
	}
	H = av
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	goto r
s:
	m.G0 = b + 96
	m.StepsLeft = c
	return h
}
func Fn11312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aX, aY, aZ, a0, a1, c, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, k, l, E, aa, ab, F, G, ac, H, I, J, K, be int32
	var bf, bg, bh, bi, bj, bk, L, bl, ad, ae, af, N, n, h, o, bm int32
	var ag, p, bn, bo, bp, bq, br, q, bs, bt, bu, bv, d, ah, O, i int32
	var bw, bx, by, bz, bA, bB, bC, r, bD, s, bE, bF, ai, t, u, bG int32
	var aj, bH, bI, g, bJ, v, bK, bL, ak, w, x, bM, bN, al, bO, am int32
	var bP, bQ, an, ao, ap, aq, ar, bR, as, at, au, av, bS, bT, P, bU int32
	var bV, bW, Q, R, S, T, U, bX, bY, bZ, b0, b1, b2, y, b3, b4 int32
	var b5, aw, b6, z, b7, ax, ay, V, W, A, X, b8, az, aA, aB, j int32
	var B, Y, aC, aD, b9, ca, cb, C, D, cc, cd, aE, ce, aF, cf, aG int32
	var aH, aI, aJ, cg, ch, aK, aL, ci, Z, aM, aN, cj, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, ck, cl, cm, cn, co, cp, e, cq, cr, cs int32
	f = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	k = l0
	l = l1
	E = l2
	aa = f
	ab = f
	F = f
	G = f
	ac = f
	H = f
	I = f
	J = f
	K = f
f:
	be = m.G1
	if be == 2 {
		goto g
	}
	L = f
h:
	bl = m.G1
	if bl == 0 {
		goto i
	}
	N = E
	n = aa
	h = ab
	o = ac
j:
	bm = m.G1
	ag = 0
	if base.B2i32(bm == ag)|base.B2i32(L == ag) != 0 {
		goto k
	}
	z = H
l:
	b7 = m.G1
	if b7 == 0 {
		goto m
	}
	V = N
	W = F
	A = I
	X = J
n:
	b8 = m.G1
	if b8 == 0 {
		goto o
	}
	az = V
	aA = n
	aB = W
p:
	j = az
	B = aA
	Y = aB
	aC = G
	aD = K
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	C = aC
	D = aD
s:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(L == 1) != 0 {
		goto t
	}
	aF = C
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	aJ = j
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	aK = aJ
y:
	aL = aK
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 48
	a1 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = a2
	l = bd
	E = a3
	aa = a4
	ab = a5
	F = a6
	G = a8
	ac = a7
	H = a9
	I = ba
	J = bb
	K = bc
	goto f
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aW
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aV
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 48
	m.StepsLeft = b
	return
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	L = bk
	goto h
i:
	ad = E + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = ad
	n = ae
	h = af
	o = 0 - af
	goto j
k:
	p = 0
	bn = m.G1
	if bn == 2 {
		goto C
	}
	d = h
	ah = p
	O = p
	i = p
D:
	bw = m.G1
	if bw == 2 {
		goto E
	}
	r = p
F:
	bD = m.G1
	if bD != 0 {
		goto G
	}
	s = base.B2i32(d < 0)
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
	t = s
	u = O
J:
	bG = m.G1
	aj = 0
	if base.B2i32(bG == aj)|base.B2i32(r == aj) != 0 {
		goto K
	}
	g = t
L:
	bJ = m.G1
	if bJ == 0 {
		goto M
	}
	v = u
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	w = v
	x = i
P:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(r == 1) != 0 {
		goto Q
	}
	am = d
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	ao = am
T:
	ap = ao
	aq = w
	ar = x
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
	as = ap
	at = g
	au = aq
	av = ar
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	P = as
Y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(r == 2) != 0 {
		goto Z
	}
aa:
	bW = m.G1
	if bW == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b6 = m.G1
	if b6 == 1 {
		aO = N
		aP = n
		aQ = F
		aR = G
		aS = H
		aT = I
		aU = J
		aV = K
		aW = 0
		goto b
	}
	z = aw
	goto l
C:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bs
	ah = bv
	O = bt
	i = bu
	goto D
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = U
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aw = 0
	goto c
E:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	r = bC
	goto F
G:
	s = ah
	goto H
I:
	if s != 0 {
		as = d
		at = s
		au = O
		av = i
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, _consts[100]))
	if 4 < uint32(d) {
		goto d
	}
	if uint32(d) <= 2 {
		goto d
	}
	ai = d<<3 + 20
ac:
	t = bF
	u = ai
	goto J
d:
	ai = 40
	goto ac
K:
	m.StepsLeft = b - 1
	bH = Fn5665(m, t, 8, u)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		Q = d
		R = t
		S = u
		T = i
		U = 0
		goto a
	}
	g = bH
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 2
	v = base.B2i32(uint32(d) < 5)
	goto N
O:
	if v != 0 {
		ap = d
		aq = v
		ar = i
		goto U
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if bL&16777216 != 0 {
		goto ad
	}
	ak = 27761712
ae:
	w = g + 16
	x = ak
	goto P
ad:
	ak = 27761600
	goto ae
Q:
	m.StepsLeft = b - 1
	bN = Fn9448(m, w, x, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	bO = m.G1
	if bO == al {
		Q = d
		R = g
		S = w
		T = x
		U = al
		goto a
	}
	am = bN
	goto R
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	an = bQ | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = an
	goto T
V:
	aw = g
	goto c
X:
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	P = bT
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5099(m, P, 25357497, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		Q = P
		R = at
		S = au
		T = av
		U = 2
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ax = k + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	V = ay
	W = base.B2i32(h <= 0)
	A = ay
	X = ax
	goto n
o:
	if W != 0 {
		aL = V
		goto z
	}
	az = n + 8
	aA = A + o<<2
	aB = h
	goto p
r:
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	C = cb
	D = ca
	goto s
t:
	m.StepsLeft = b - 1
	cd = Fn6067(m, z, C, D)
	a = m.M
	b = m.StepsLeft
	aE = 1
	ce = m.G1
	if ce == aE {
		aO = j
		aP = B
		aQ = Y
		aR = C
		aS = z
		aT = A
		aU = X
		aV = D
		aW = aE
		goto b
	}
	aF = cd
	goto u
v:
	aG = 4
	aH = j + aG
	aI = Y - 1
	if aI != 0 {
		j = aH
		B = B + aG
		Y = aI
		aC = aF
		aD = D
		goto q
	}
	aJ = aH
	goto w
x:
	ch = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aK = ch
	goto y
A:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l+20))) = uint8(Z)
	aM = 2
	*(*int32)(unsafe.Add(a, uint32(A+o<<(uint(aM)%32)))) = z
	*(*int32)(unsafe.Add(a, uint32(X))) = aL + (Z-h)<<(uint(aM)%32)
	aN = l + 16
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cj - h + Z
	goto B
}
func Fn11332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aF, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, h, i, k int32
	var e, U, V, aQ, aR, aS, aT, aU, aV, aW, o, aX, aY, W, c, X int32
	var aZ, Y, a0, Z, a1, z, a2, aa, a3, a4, a5, a6, a7, A, a8, a9 int32
	var ba, B, C, D, bb, bc, bd, be, bf, bg, bh, ab, bi, p, bj, ac int32
	var bk, bl, ad, bm, bn, bo, bp, bq, br, bs, E, bt, bu, bv, ae, bw int32
	var f, bx, af, by, q, F, bz, r, bA, l, bB, bC, bD, bE, bF, s int32
	var bG, bH, bI, bJ, t, ag, ah, ai, bK, bL, bM, bN, bO, bP, bQ, aj int32
	var bR, bS, G, ak, al, am, an, ao, bT, u, bU, ap, v, aq, w, bV int32
	var ar, bW, as, at, au, av, aw, bX, H, I, bY, ax, J, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, x, b7, b8, b9, ay, ca, az, cb, K, aA, cc int32
	var y, cd, ce, cf, aB, cg, L, N, ch, ci, d, cj, aC, ck, cl, O int32
	var cm, aD, cn, co, aE, P, cp, Q, R, S, T, cq, cr, cs, ct, cu int32
	var cv, j, cw, cx, cy int32
	n = 0
	aF = m.G1
	if aF == 2 {
		goto j
	}
	h = l0
	i = l1
	k = l2
	e = l3
	U = n
	V = n
k:
	aQ = m.G1
	if aQ == 2 {
		goto l
	}
	o = n
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	c = U
	X = n
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	z = V
q:
	a2 = m.G1
	aa = 0
	if base.B2i32(a2 == aa)|base.B2i32(o == aa) != 0 {
		goto r
	}
	f = e
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	q = h
	F = i
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	r = q
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
y:
	az = r
z:
	cb = m.G1
	if cb != 0 {
		goto A
	}
	K = z + 628
B:
	aA = az
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = m.G1
	if cc != 0 {
		goto D
	}
	y = c + 12
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
	aB = y
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	N = aB
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	aE = N
K:
	P = aE
c:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aK
	i = aP
	k = aL
	e = aM
	U = aN
	V = aO
	goto k
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = T
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = z
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	m.StepsLeft = b
	return 0
l:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	o = aW
	goto m
n:
	aY = m.G0
	W = aY - 16
	m.G0 = W
	c = W
	X = base.B2i32(32767 < uint32(h))
	goto o
p:
	if X != 0 {
		goto b
	}
	if 8191 < uint32(i) {
		goto b
	}
	if 7 < uint32(k) {
		goto b
	}
	if e == 0 {
		Y = 1
		P = h<<17 | i<<4 | k<<(uint(Y)%32) | Y
		goto c
	}
b:
	a0 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if e != 0 {
		goto M
	}
N:
	z = a0
	goto q
M:
	Z = e + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1 + 1
	goto N
r:
	a3 = m.G1
	if a3 == 2 {
		goto O
	}
	B = 10
	C = e
	D = 20
P:
	bb = m.G1
	if bb == 2 {
		goto Q
	}
	ab = 0
R:
	bi = m.G1
	if bi == 0 {
		goto S
	}
	p = B
T:
	bj = m.G1
	ac = 0
	if base.B2i32(bj == ac)|base.B2i32(ab == ac) != 0 {
		goto U
	}
	ad = p
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bw = m.G1
	if bw == 1 {
		Q = h
		R = i
		S = e
		T = 0
		goto a
	}
	f = ae
	goto s
O:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = a8
	C = a9
	D = ba
	goto P
X:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	ae = 0
	goto d
Q:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ab = bh
	goto R
S:
	p = B<<12 | 256 | 26
	goto T
U:
	m.StepsLeft = b - 1
	bk = Fn5665(m, C, p, D)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto X
	}
	ad = bk
	goto V
W:
	ae = ad
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = k
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	af = f + 8
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	by = *(*int32)(unsafe.Add(a, _consts[16]))
	q = by
	F = af
	goto u
v:
	if q != 0 {
		az = q
		goto z
	}
	r = c + 8
	goto w
x:
	l = 0
	bB = m.G1
	if bB == 2 {
		goto Y
	}
	t = r
	ag = l
	ah = l
	ai = l
Z:
	bK = m.G1
	if bK == 2 {
		goto aa
	}
	aj = l
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	ap = l
	v = ag
	aq = ah
	w = ai
ad:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	I = aq
af:
	bY = m.G1
	ax = 0
	if base.B2i32(bY == ax)|base.B2i32(aj == ax) != 0 {
		goto ag
	}
e:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
f:
	ay = 1
	ca = m.G1
	if ca == ay {
		Q = r
		R = F
		S = f
		T = ay
		goto a
	}
	goto y
Y:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bG
	ag = bJ
	ah = bH
	ai = bI
	goto Z
ai:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = J
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	goto f
aa:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aj = bQ
	goto ab
ac:
	bS = m.G0
	G = bS - 16
	m.G0 = G
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	if al != 0 {
		u = al
		goto g
	}
	m.StepsLeft = b - 1
	am = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if ao == an {
		u = an
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	u = bT
g:
	bU = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	ap = base.B2i32(u != bU)
	v = G
	aq = u
	w = ak
	goto ad
ae:
	if ap == 0 {
		goto aj
	}
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	if at != 0 {
		H = at
		goto h
	}
	m.StepsLeft = b - 1
	au = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if aw == av {
		H = av
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	H = bX
h:
	I = H
	goto af
aj:
	ar = w + 48
	bW = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bW + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	goto e
ag:
	J = 0
	m.StepsLeft = b - 1
	Fn11518(m, I, w, J, J, t)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ai
	}
	goto e
ah:
	m.G0 = v + 16
	goto f
A:
	K = F
	goto B
D:
	y = aA
	goto E
F:
	m.StepsLeft = b - 1
	ce = Fn9481(m, K, f, 5032, y)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		Q = y
		R = K
		S = f
		T = 2
		goto a
	}
	aB = ce
	goto G
H:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		aA = L
		goto C
	}
	N = L
	goto I
J:
	ci = *(*int32)(unsafe.Add(a, _consts[16]))
	if ci != 0 {
		P = N
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	cj = *(*int32)(unsafe.Add(a, uint32(d+184)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if cj != aC {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+188)))
	cl = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if ck != cl {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10133(m, d, aC)
	a = m.M
	b = m.StepsLeft
i:
	O = d + 48
	cm = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = cm - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aD
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aD
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if cn == 0 {
		goto ak
	}
al:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = co
	goto K
ak:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto al
L:
	m.G0 = c + 16
	m.StepsLeft = b
	return P
}
func Fn11400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, P, Q, R, S, T, b, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, g, h, d, i, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, al, am, an, ao, ap, aq, ar int32
	var L, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x, aH, N int32
	var aI, aJ, O, aK, aL, aM, aN, aO, aP, aQ, c, aR, aS, aT int32
	e = 0
	P = m.G1
	if P == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
b:
	al = m.G1
	if al == 2 {
		goto c
	}
	L = e
d:
	as = m.G1
	if as == 0 {
		goto e
	}
	j = d
	k = y
	l = z
	n = A
	o = B
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	x = K
f:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(L == N) != 0 {
		goto g
	}
	O = g
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 68
	T = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = U
	h = V
	d = W
	i = X
	y = ak
	z = Y
	A = Z
	B = aa
	C = ab
	D = ac
	E = ad
	F = ae
	G = af
	H = ag
	I = ah
	J = ai
	K = aj
	goto b
j:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 68
	m.StepsLeft = f
	return 0
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	L = ar
	goto d
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d+4)))
	av = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+20)))
	az = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+40)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+52)))
	j = aG
	k = aF
	l = at
	n = au
	o = av
	p = aw
	q = ax
	r = ay
	s = az
	t = aA
	u = aB
	v = aC
	w = aD
	x = aE
	goto f
g:
	m.StepsLeft = f - 1
	aI = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, v, w, x, k, j)
	a = m.M
	f = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto j
	}
	O = aI
	goto h
i:
	m.StepsLeft = f
	return O
}
func Fn11480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, s, t int32
	var J, aq, ab, ar, ac, be, bf, bg, bh, bi, bj, bk, h, bl, bm, as int32
	var c, u, bn, at, K, bo, bp, bq, br, bs, L, bt, bu, bv, bw, d int32
	var i, v, au, bx, by, bz, bA, bB, bC, bD, ad, bE, j, bF, bG, av int32
	var aw, ax, N, O, bH, ae, ay, bI, az, bJ, bK, bL, aA, bM, aB, P int32
	var Q, bN, bO, af, bP, aC, bQ, bR, aD, aE, aF, aG, bS, bT, bU, bV int32
	var bW, bX, R, bY, bZ, b0, aH, b1, S, b2, aI, ag, k, b3, aJ, b4 int32
	var f, w, l, b5, aK, b6, aL, b7, n, b8, b9, o, ca, aM, cb, p int32
	var cc, cd, ce, cf, cg, x, ch, ci, cj, ck, cl, aN, aO, aP, ah, T int32
	var cm, cn, co, cp, cq, cr, cs, U, ct, cu, aQ, cv, cw, y, V, W int32
	var cx, aR, cy, aS, cz, cA, ai, cB, X, cC, aT, Y, cD, cE, aU, cF int32
	var z, cG, aV, aW, aj, ak, cH, cI, cJ, aX, cK, aY, cL, al, am, an int32
	var ao, cM, cN, cO, cP, cQ, cR, A, cS, cT, cU, aZ, cV, ap, cW, B int32
	var cX, Z, cY, a0, cZ, c0, aa, c1, c2, c3, c4, c5, a1, c6, q, c7 int32
	var C, D, E, F, G, H, I, c8, c9, da, db, dc, dd, g, de, df int32
	var dg int32
	r = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	s = l0
	t = l1
	J = l2
	aq = r
	ab = r
	ar = r
	ac = r
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	h = r
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	c = aq
	u = ar
m:
	bn = m.G1
	at = 0
	if base.B2i32(bn == at)|base.B2i32(h == at) != 0 {
		goto n
	}
	S = ab
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	ag = J
	k = ac
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	f = ag
	w = S
	l = u
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	n = t
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	o = s
w:
	ca = m.G1
	if o != 0 {
		goto x
	}
	aM = 1
y:
	if aM != 0 {
		goto z
	}
	B = l
A:
	cX = m.G1
	if cX != 0 {
		goto B
	}
	Z = c + 4
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	aa = f
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	a1 = B
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
K:
	q = a1
a:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = a7
	t = bd
	J = a8
	aq = a9
	ab = ba
	ar = bb
	ac = bc
	goto i
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = I
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 28
	m.StepsLeft = b
	return 0
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto k
l:
	bm = m.G0
	as = bm - 16
	m.G0 = as
	c = as
	u = 2
	goto m
n:
	K = 0
	bo = m.G1
	if bo == 2 {
		goto M
	}
	d = J
	i = 27882336
	v = K
	au = K
N:
	bx = m.G1
	if bx == 2 {
		goto O
	}
	ad = K
P:
	bE = m.G1
	if bE != 0 {
		goto Q
	}
	j = base.B2i32(d == 0)
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	ax = K
	N = v
	O = j
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
V:
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(ad == az) != 0 {
		goto W
	}
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
Z:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
	P = N
	Q = O
c:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	af = i
ac:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(ad == 1) != 0 {
		goto ad
	}
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		C = s
		D = t
		E = J
		F = ab
		G = u
		H = ac
		I = 0
		goto b
	}
	S = aH
	goto o
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d = bt
	i = bu
	v = bw
	au = bv
	goto N
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aG
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aE
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aH = 0
	goto e
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ad = bD
	goto P
Q:
	j = au
	goto R
S:
	if j != 0 {
		P = v
		Q = j
		goto c
	}
	if d&3 != 0 {
		P = v
		Q = j
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 12 {
		P = v
		Q = j
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aw = av & -2
	ax = aw
	N = av
	O = aw
	goto T
U:
	ae = ax
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ae {
		goto Z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if ay != 0 {
		ae = ay
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5139(m, O, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		aD = i
		aE = N
		aF = O
		aG = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aA = d + 20
	if N&1 != 0 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bM
ai:
	aH = aB
	goto e
ah:
	aB = aA
	goto ai
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bO
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5140(m, d, af)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bQ = m.G1
	if bQ == aC {
		aD = af
		aE = P
		aF = Q
		aG = aC
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S+160))))
	ag = aI
	k = aI & 16
	goto q
r:
	if k != 0 {
		q = u
		goto a
	}
	aJ = 3
	if ag&aJ == aJ {
		q = u
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S+24)))
	f = b4
	w = c + 12
	l = 2
	goto s
t:
	aK = 0
	m.StepsLeft = b - 1
	b6 = Fn11481(m, f, s, t, aK, aK, w)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b7 = m.G1
	if b7 == aL {
		C = s
		D = t
		E = f
		F = w
		G = l
		H = k
		I = aL
		goto b
	}
	n = b6
	goto u
v:
	if n < 0 {
		q = l
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = b9
	goto w
x:
	aM = ca
	goto y
z:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 2) != 0 {
		goto aj
	}
	ap = l
ak:
	cW = m.G1
	if cW == 0 {
		q = ap
		goto a
	}
	B = ap
	goto A
aj:
	p = 0
	cc = m.G1
	if cc == 2 {
		goto al
	}
	aN = p
	aO = p
	aP = p
	ah = p
	T = p
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	U = p
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	y = aN
	V = aO
	W = aP
aq:
	cx = m.G1
	if V != 0 {
		goto ar
	}
	aR = 1
as:
	if aR != 0 {
		goto at
	}
	X = y
au:
	cC = m.G1
	if cC == 0 {
		goto av
	}
	Y = V
aw:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(U == 1) != 0 {
		goto ax
	}
	z = X
ay:
	cG = m.G1
	if cG == 0 {
		goto az
	}
	aj = Y
	ak = T
aA:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(U == 2) != 0 {
		goto aB
	}
	aX = ah
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
aE:
	aY = z
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cV = m.G1
	if cV == 1 {
		C = o
		D = n
		E = f
		F = w
		G = l
		H = k
		I = 2
		goto b
	}
	ap = aZ
	goto ak
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aN = ch
	aO = cl
	aP = ci
	ah = ck
	T = cj
	goto am
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ao
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ah
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	aZ = 0
	goto g
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	U = cs
	goto ao
ap:
	cu = m.G0
	aQ = cu - 16
	m.G0 = aQ
	cv = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	cw = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cv
	V = base.B2i32(cw == 0)
	W = aQ
	goto aq
ar:
	aR = cx
	goto as
at:
	cy = m.G1
	aS = 0
	if base.B2i32(cy == aS)|base.B2i32(U == aS) != 0 {
		goto aH
	}
	ai = y
aI:
	cB = m.G1
	if cB == 0 {
		aY = ai
		goto aF
	}
	X = ai
	goto au
aH:
	m.StepsLeft = b - 1
	cz = Fn5665(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		al = y
		am = V
		an = T
		ao = 0
		goto d
	}
	ai = cz
	goto aI
av:
	m.StepsLeft = b - 1
	aT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aT
	Y = aT
	goto aw
ax:
	m.StepsLeft = b - 1
	cE = Fn5664(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cF = m.G1
	if cF == aU {
		al = X
		am = Y
		an = T
		ao = aU
		goto d
	}
	z = cE
	goto ay
az:
	aV = z + 20
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = z + 12
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	aj = aV
	ak = aW
	goto aA
aB:
	m.StepsLeft = b - 1
	cI = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		al = z
		am = aj
		an = ak
		ao = 2
		goto d
	}
	aX = cI
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	goto aE
aG:
	m.G0 = W + 16
	aZ = aY
	goto g
B:
	Z = w
	goto C
D:
	a0 = 0
	m.StepsLeft = b - 1
	cZ = Fn11468(m, f, n, o, Z, a0, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		C = o
		D = n
		E = f
		F = Z
		G = B
		H = k
		I = 3
		goto b
	}
	aa = cZ
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c2 != 0 {
		q = B
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn11470(m, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		C = o
		D = n
		E = aa
		F = Z
		G = B
		H = k
		I = 4
		goto b
	}
	a1 = c4
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto K
L:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
func Fn11482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, s, t int32
	var J, aq, ab, ar, ac, be, bf, bg, bh, bi, bj, bk, h, bl, bm, as int32
	var c, u, bn, at, K, bo, bp, bq, br, bs, L, bt, bu, bv, bw, d int32
	var i, v, au, bx, by, bz, bA, bB, bC, bD, ad, bE, j, bF, bG, av int32
	var aw, ax, N, O, bH, ae, ay, bI, az, bJ, bK, bL, aA, bM, aB, P int32
	var Q, bN, bO, af, bP, aC, bQ, bR, aD, aE, aF, aG, bS, bT, bU, bV int32
	var bW, bX, R, bY, bZ, b0, aH, b1, S, b2, aI, ag, k, b3, aJ, b4 int32
	var f, w, l, b5, aK, b6, aL, b7, n, b8, b9, o, ca, aM, cb, p int32
	var cc, cd, ce, cf, cg, x, ch, ci, cj, ck, cl, aN, aO, aP, ah, T int32
	var cm, cn, co, cp, cq, cr, cs, U, ct, cu, aQ, cv, cw, y, V, W int32
	var cx, aR, cy, aS, cz, cA, ai, cB, X, cC, aT, Y, cD, cE, aU, cF int32
	var z, cG, aV, aW, aj, ak, cH, cI, cJ, aX, cK, aY, cL, al, am, an int32
	var ao, cM, cN, cO, cP, cQ, cR, A, cS, cT, cU, aZ, cV, ap, cW, B int32
	var cX, Z, cY, a0, cZ, c0, aa, c1, c2, c3, c4, c5, a1, c6, q, c7 int32
	var C, D, E, F, G, H, I, c8, c9, da, db, dc, dd, g, de, df int32
	var dg int32
	r = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	s = l0
	t = l1
	J = l2
	aq = r
	ab = r
	ar = r
	ac = r
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	h = r
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	c = aq
	u = ar
m:
	bn = m.G1
	at = 0
	if base.B2i32(bn == at)|base.B2i32(h == at) != 0 {
		goto n
	}
	S = ab
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	ag = J
	k = ac
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	f = ag
	w = S
	l = u
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	n = t
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	o = s
w:
	ca = m.G1
	if o != 0 {
		goto x
	}
	aM = 1
y:
	if aM != 0 {
		goto z
	}
	B = l
A:
	cX = m.G1
	if cX != 0 {
		goto B
	}
	Z = c + 4
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	aa = f
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	a1 = B
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
K:
	q = a1
a:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = a7
	t = bd
	J = a8
	aq = a9
	ab = ba
	ar = bb
	ac = bc
	goto i
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = I
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 28
	m.StepsLeft = b
	return 0
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto k
l:
	bm = m.G0
	as = bm - 16
	m.G0 = as
	c = as
	u = 2
	goto m
n:
	K = 0
	bo = m.G1
	if bo == 2 {
		goto M
	}
	d = J
	i = 27882336
	v = K
	au = K
N:
	bx = m.G1
	if bx == 2 {
		goto O
	}
	ad = K
P:
	bE = m.G1
	if bE != 0 {
		goto Q
	}
	j = base.B2i32(d == 0)
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	ax = K
	N = v
	O = j
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
V:
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(ad == az) != 0 {
		goto W
	}
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
Z:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
	P = N
	Q = O
c:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	af = i
ac:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(ad == 1) != 0 {
		goto ad
	}
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		C = s
		D = t
		E = J
		F = ab
		G = u
		H = ac
		I = 0
		goto b
	}
	S = aH
	goto o
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d = bt
	i = bu
	v = bw
	au = bv
	goto N
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aG
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aE
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aH = 0
	goto e
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ad = bD
	goto P
Q:
	j = au
	goto R
S:
	if j != 0 {
		P = v
		Q = j
		goto c
	}
	if d&3 != 0 {
		P = v
		Q = j
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 12 {
		P = v
		Q = j
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aw = av & -2
	ax = aw
	N = av
	O = aw
	goto T
U:
	ae = ax
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ae {
		goto Z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if ay != 0 {
		ae = ay
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5139(m, O, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		aD = i
		aE = N
		aF = O
		aG = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aA = d + 20
	if N&1 != 0 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bM
ai:
	aH = aB
	goto e
ah:
	aB = aA
	goto ai
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bO
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5140(m, d, af)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bQ = m.G1
	if bQ == aC {
		aD = af
		aE = P
		aF = Q
		aG = aC
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S+160))))
	ag = aI
	k = aI & 16
	goto q
r:
	if k != 0 {
		q = u
		goto a
	}
	aJ = 3
	if ag&aJ == aJ {
		q = u
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S+24)))
	f = b4
	w = c + 12
	l = 2
	goto s
t:
	aK = 0
	m.StepsLeft = b - 1
	b6 = Fn11481(m, f, s, t, aK, aK, w)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b7 = m.G1
	if b7 == aL {
		C = s
		D = t
		E = f
		F = w
		G = l
		H = k
		I = aL
		goto b
	}
	n = b6
	goto u
v:
	if n < 0 {
		q = l
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = b9
	goto w
x:
	aM = ca
	goto y
z:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 2) != 0 {
		goto aj
	}
	ap = l
ak:
	cW = m.G1
	if cW == 0 {
		q = ap
		goto a
	}
	B = ap
	goto A
aj:
	p = 0
	cc = m.G1
	if cc == 2 {
		goto al
	}
	aN = p
	aO = p
	aP = p
	ah = p
	T = p
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	U = p
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	y = aN
	V = aO
	W = aP
aq:
	cx = m.G1
	if V != 0 {
		goto ar
	}
	aR = 1
as:
	if aR != 0 {
		goto at
	}
	X = y
au:
	cC = m.G1
	if cC == 0 {
		goto av
	}
	Y = V
aw:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(U == 1) != 0 {
		goto ax
	}
	z = X
ay:
	cG = m.G1
	if cG == 0 {
		goto az
	}
	aj = Y
	ak = T
aA:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(U == 2) != 0 {
		goto aB
	}
	aX = ah
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
aE:
	aY = z
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cV = m.G1
	if cV == 1 {
		C = o
		D = n
		E = f
		F = w
		G = l
		H = k
		I = 2
		goto b
	}
	ap = aZ
	goto ak
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aN = ch
	aO = cl
	aP = ci
	ah = ck
	T = cj
	goto am
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ao
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ah
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	aZ = 0
	goto g
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	U = cs
	goto ao
ap:
	cu = m.G0
	aQ = cu - 16
	m.G0 = aQ
	cv = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	cw = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cv
	V = base.B2i32(cw == 0)
	W = aQ
	goto aq
ar:
	aR = cx
	goto as
at:
	cy = m.G1
	aS = 0
	if base.B2i32(cy == aS)|base.B2i32(U == aS) != 0 {
		goto aH
	}
	ai = y
aI:
	cB = m.G1
	if cB == 0 {
		aY = ai
		goto aF
	}
	X = ai
	goto au
aH:
	m.StepsLeft = b - 1
	cz = Fn5665(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		al = y
		am = V
		an = T
		ao = 0
		goto d
	}
	ai = cz
	goto aI
av:
	m.StepsLeft = b - 1
	aT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aT
	Y = aT
	goto aw
ax:
	m.StepsLeft = b - 1
	cE = Fn5664(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cF = m.G1
	if cF == aU {
		al = X
		am = Y
		an = T
		ao = aU
		goto d
	}
	z = cE
	goto ay
az:
	aV = z + 20
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = z + 12
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	aj = aV
	ak = aW
	goto aA
aB:
	m.StepsLeft = b - 1
	cI = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		al = z
		am = aj
		an = ak
		ao = 2
		goto d
	}
	aX = cI
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	goto aE
aG:
	m.G0 = W + 16
	aZ = aY
	goto g
B:
	Z = w
	goto C
D:
	a0 = 0
	m.StepsLeft = b - 1
	cZ = Fn11468(m, f, n, o, Z, a0, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		C = o
		D = n
		E = f
		F = Z
		G = B
		H = k
		I = 3
		goto b
	}
	aa = cZ
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c2 != 0 {
		q = B
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn11473(m, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		C = o
		D = n
		E = aa
		F = Z
		G = B
		H = k
		I = 4
		goto b
	}
	a1 = c4
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto K
L:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
func Fn12002(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, g, am, an, ao, ap, aq, ar, t, b, C int32
	var D, n, j, as, at, au, av, aw, ax, ay, u, az, E, aA, d, k int32
	var aB, aC, l, F, G, e, h, H, o, p, aD, aE, v, I, J, q int32
	var K, aF, L, aG, aH, N, O, r, aI, P, Q, aJ, aK, R, S, s int32
	var w, T, U, aL, x, y, z, A, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, B, a3, Y, Z int32
	var a4, a5, a6, a7, a8, a9, ba, bb, aa, bc, bd, be, bf, bg, ab, bh int32
	var bi, ac, ad, ae, af, ag, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_ = a4
	f = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	t = l0
	b = l1
	C = f
	D = f
	n = f
	j = f
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	u = f
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	d = C
	k = D
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	e = d
	h = k
	H = f
	o = n
	p = j
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
m:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(u == L) != 0 {
		goto n
	}
	N = h
o:
	O = e
	r = N
p:
	aI = m.G1
	if aI == 0 {
		goto q
	}
	S = O
r:
	s = S
	w = r
	T = o
	U = p
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	x = s
	y = w
	z = T
	A = U
a:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = am
	b = ar
	C = an
	D = ao
	n = ap
	j = aq
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = c
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	u = ay
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	d = E
	k = base.B2i32(E == aA)
	goto i
j:
	if k == 0 {
		goto x
	}
	if d < 0 {
		x = d
		y = k
		z = n
		A = j
		goto a
	}
	if d != 0 {
		goto y
	}
	l = 64
z:
	if 1073741824 <= uint32(l) {
		x = d
		y = k
		z = l
		A = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	h = l << 2
	H = base.B2i32(G == 0)
	o = l
	p = F
	goto k
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	s = d
	w = aC
	T = n
	U = j
	goto s
y:
	l = d << 1
	goto z
l:
	if H != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = aE - v
	J = v + e
	q = (-12 - J) & 3
	if uint32(I) < uint32(q) {
		goto c
	}
	if !(uint32(I-q) < uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = q + (v + h)
		K = J + 12
		O = K
		r = q + K
		goto p
	}
c:
	goto m
n:
	m.StepsLeft = c - 1
	aG = Fn11646(m, p, h, 4)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = e
		ad = h
		ae = o
		af = p
		ag = 0
		goto b
	}
	N = aG
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if P != 0 {
		goto A
	}
	R = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = o
	*(*int32)(unsafe.Add(a, uint32(b+32))) = r
	S = R
	goto r
A:
	Q = P << 2
	if Q != 0 {
		goto C
	}
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	R = aK
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	base.MemoryCopy(m, r, aJ, Q)
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(w+s<<2))) = t
	m.StepsLeft = c
	return 0
u:
	V = 0
	aN = m.G1
	if aN == 2 {
		goto E
	}
	W = V
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	X = V
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	B = W
J:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
N:
	ab = 1
	bh = m.G1
	if bh == ab {
		ac = x
		ad = y
		ae = z
		af = A
		ag = ab
		goto b
	}
	goto v
E:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = aT
	goto F
O:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + aa
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = B
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + aa
	goto N
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[101]))
	B = a2
	goto J
K:
	Z = 1
	m.StepsLeft = c - 1
	a4 = Fn12712(m, 25394003, 33, Z, B)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		goto O
	}
	goto L
M:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12094(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, b, l, U, V, W, X, Y, Z, aa, C, D, aY, aZ, a0 int32
	var a1, a2, a3, a4, E, a5, a6, n, ab, a7, ac, ad, o, ae, a8, a9 int32
	var af, ba, p, i, q, r, s, F, G, H, bb, bc, ag, bd, t, u int32
	var v, be, ah, bf, bg, bh, bi, bj, w, bk, bl, bm, bn, x, I, J int32
	var K, bo, bp, bq, br, bs, bt, bu, bv, ai, aj, bw, bx, ak, by, bz int32
	var bA, bB, bC, bD, bE, y, bF, bG, bH, al, bI, L, bJ, am, an, N int32
	var O, ao, ap, aq, bK, bL, z, bM, bN, bO, bP, bQ, j, bR, bS, bT int32
	var bU, bV, bW, A, P, Q, R, S, ar, bX, bY, bZ, b0, b1, b2, b3 int32
	var as, b4, at, g, au, b5, b6, T, av, aw, B, b7, ax, b8, b9, ay int32
	var h, ca, cb, cc, cd, ce, cf, cg, ch, k, ci, cj, ck, az, aA, cl int32
	var aB, cm, aC, aD, aE, aF, aG, aH, cn, co, cp, cq, cr, cs, d, ct int32
	var cu, cv int32
	var cw, cx int64
	e = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	b = l0
	l = l1
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	C = e
	D = e
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	E = e
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	p = l
	i = U
	q = V
	r = W
	s = X
	F = Y
	G = Z
	H = aa
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	t = r
	u = C
	v = D
l:
	be = m.G1
	ah = 0
	if base.B2i32(be == ah)|base.B2i32(E == ah) != 0 {
		goto m
	}
	L = q
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	an = b
p:
	N = an
	O = L
	ao = t
	ap = u
	aq = v
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(E == 1) != 0 {
		goto t
	}
	aB = N
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 44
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
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = aN
	l = aX
	U = aO
	V = aP
	W = aQ
	X = aR
	Y = aS
	Z = aT
	aa = aU
	C = aV
	D = aW
	goto f
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aH
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aG
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 44
	m.StepsLeft = f
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	E = a4
	goto h
i:
	a6 = m.G0
	n = a6 - 16
	m.G0 = n
	ab = b + 28
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ae = ad - o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	a8 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o - a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = b + 32
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	p = o
	i = n
	q = ae
	r = base.B2i32(ba != o)
	s = ad
	F = ac
	G = a9
	H = af
	goto j
k:
	if r != 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if s == bc {
		ag = b + 40
		bd = *(*int32)(unsafe.Add(a, uint32(ag)))
		N = ag
		O = bd
		ao = r
		ap = C
		aq = D
		goto q
	}
w:
	t = b + 40
	u = b + 4
	v = b + 364
	goto l
m:
	bf = m.G1
	if bf == 2 {
		goto x
	}
	x = u
	I = v
	J = p
	K = q
y:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto z
	}
	ai = 0
A:
	if base.B2i32(bo == 0)|base.B2i32(ai == 0) != 0 {
		goto B
	}
	ak = x
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		aC = b
		aD = q
		aE = t
		aF = u
		aG = v
		aH = 0
		goto a
	}
	L = al
	goto n
x:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bk
	I = bl
	J = bm
	K = bn
	goto y
E:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aj
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	al = 0
	goto b
z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ai = bv
	goto A
B:
	aj = 0
	m.StepsLeft = f - 1
	bw = Fn11700(m, x, I, J, K, aj)
	a = m.M
	f = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto E
	}
	ak = bw
	goto C
D:
	al = ak
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	am = b + 36
	*(*int32)(unsafe.Add(a, uint32(am))) = s
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	an = am
	goto p
r:
	cw = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = cw
	goto s
t:
	z = 0
	bM = m.G1
	if bM == 2 {
		goto F
	}
	A = G
	P = F
	Q = z
	R = i
	S = O
	ar = z
G:
	bX = m.G1
	if bX == 2 {
		goto H
	}
	as = z
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	g = ar
	au = z
K:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
M:
	b7 = m.G1
	ax = 0
	if base.B2i32(b7 == ax)|base.B2i32(as == ax) != 0 {
		goto N
	}
	ay = g
O:
	h = ay
P:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	cl = m.G1
	if cl == aA {
		aC = N
		aD = O
		aE = ao
		aF = ap
		aG = aq
		aH = aA
		goto a
	}
	aB = az
	goto u
F:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = bR
	P = bW
	Q = bS
	R = bT
	S = bU
	ar = bV
	goto G
R:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = g
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	az = 0
	goto c
H:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto I
J:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	g = at
	au = base.B2i32(at == 0)
	goto K
L:
	if au != 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	T = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = b6 - T
	aw = g + T
	B = (-12 - aw) & 3
	if uint32(av) < uint32(B) {
		goto d
	}
	if !(uint32(av-B) < 20) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = B + T + 20
		h = B + (aw + 12)
		goto P
	}
d:
	goto M
N:
	m.StepsLeft = f - 1
	b8 = Fn11646(m, A, 20, 4)
	a = m.M
	f = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto R
	}
	ay = b8
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(Q)
	cb = 63
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cb)
	cx = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cx
	az = h
	goto c
v:
	m.G0 = i + 16
	m.StepsLeft = f
	return aB
}
func Fn12165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var d, o, l, p, X, Y, D, q, r, aK, aL, aM, aN, aO, aP, aQ int32
	var s, aR, Z, aa, b, E, aS, ab, ac, aT, aU, n, aV, t, aW, aX int32
	var aY, u, v, w, x, aZ, ad, a0, ae, af, ag, ah, a1, F, a2, ai int32
	var y, a3, aj, a4, ak, a5, a6, a7, z, G, H, al, a8, A, a9, ba int32
	var bb, bc, bd, h, be, bf, bg, bh, bi, bj, bk, bl, B, I, J, K int32
	var L, N, O, am, bm, bn, bo, bp, bq, br, bs, an, bt, ao, j, ap int32
	var bu, bv, P, aq, ar, C, bw, as, bx, by, at, f, bz, bA, bB, bC int32
	var bD, bE, bF, bG, i, bH, bI, bJ, au, bK, av, bL, Q, R, S, T int32
	var U, V, W, bM, bN, bO, bP, bQ, bR, g, bS, bT, bU int32
	var bV, bW, bX, bY int64
	k = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	d = l0
	o = l1
	l = l2
	p = l3
	X = k
	Y = k
	D = k
	q = k
	r = k
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	s = k
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	b = X
	E = Y
i:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(s == ab) != 0 {
		goto j
	}
	n = E
k:
	aV = m.G1
	if aV != 0 {
		goto l
	}
	t = base.B2i32(n == 0)
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	u = n
	v = t
	w = q
	x = r
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	ae = u
	af = v
	ag = w
	ah = x
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	z = d
	G = l
	H = ae
	al = af
t:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	av = z
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aB
	o = aJ
	l = aC
	p = aD
	X = aE
	Y = aF
	D = aG
	q = aH
	r = aI
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = W
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 36
	m.StepsLeft = c
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto g
h:
	Z = m.G0
	aa = Z - 32
	m.G0 = aa
	b = aa
	E = Z
	goto i
j:
	ac = 1
	m.StepsLeft = c - 1
	aT = Fn12159(m, d, o, ac)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == ac {
		Q = d
		R = l
		S = E
		T = D
		U = q
		V = r
		W = 0
		goto a
	}
	n = aT
	goto k
l:
	t = D
	goto m
n:
	if t != 0 {
		ae = n
		af = t
		ag = q
		ah = r
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = aY
	v = d + 4
	w = d + 276
	x = aX
	goto o
p:
	m.StepsLeft = c - 1
	Fn11712(m, v, w, x, u, 295)
	a = m.M
	c = m.StepsLeft
	ad = 1
	a0 = m.G1
	if a0 == ad {
		Q = d
		R = l
		S = u
		T = v
		U = w
		V = x
		W = ad
		goto a
	}
	goto q
s:
	F = d + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	ai = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	y = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(l+y)))
	aj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 - aj
	a4 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj - a4
	ak = *(*int32)(unsafe.Add(a, uint32(o+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	a5 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(p+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5 + (a6 - ak)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	z = a7
	G = b + y
	H = ai
	al = F
	goto t
u:
	A = 0
	a9 = m.G1
	if a9 == 2 {
		goto x
	}
	B = z
	I = H
	J = A
	K = G
	L = o
	N = p
	O = b
	am = A
y:
	bm = m.G1
	if bm == 2 {
		goto z
	}
	an = A
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	j = am
	ap = A
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
E:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(an == as) != 0 {
		goto F
	}
	at = j
G:
	f = at
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G1
	if bK == 1 {
		Q = z
		R = G
		S = H
		T = al
		U = ag
		V = ah
		W = 2
		goto a
	}
	av = au
	goto v
x:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = be
	I = bl
	J = bf
	K = bg
	L = bh
	N = bi
	O = bj
	am = bk
	goto y
J:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	au = 0
	goto b
z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto A
B:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	j = ao
	ap = base.B2i32(ao == 0)
	goto C
D:
	if ap != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	P = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aq = bv - P
	ar = j + P
	C = (-12 - ar) & 3
	if uint32(aq) < uint32(C) {
		goto c
	}
	if !(uint32(aq-C) < 32) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = C + P + 32
		f = C + (ar + 12)
		goto H
	}
c:
	goto E
F:
	m.StepsLeft = c - 1
	bx = Fn11646(m, B, 32, 4)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto J
	}
	at = bx
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(J)
	bA = 4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bA)
	bX = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bY
	au = f
	goto b
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return av
}
func Fn12184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, e int32
	var q, O, P, r, ac, Q, s, aR, aS, aT, aU, aV, aW, aX, j, aY int32
	var aZ, t, k, a0, ad, ae, a1, a2, a3, a4, a5, af, a6, a7, u, l int32
	var a8, a9, ba, bb, bc, bd, be, ag, bf, bg, ah, bh, bi, ai, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, aj, bt, bu, bv, ak, bw, h, bx int32
	var al, v, w, by, am, an, c, i, x, n, bz, bA, ao, o, ap, R int32
	var bB, S, bC, bD, aq, T, p, bE, bF, y, bG, bH, bI, bJ, bK, bL int32
	var z, bM, bN, bO, bP, A, U, V, W, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ar, as, bY, bZ, at, b0, b1, b2, b3, b4, b5, b6, B, b7, b8 int32
	var b9, au, ca, X, cb, Y, av, aw, ax, ay, cc, C, cd, az, ce, cf int32
	var cg, ch, ci, D, cj, ck, cl, cm, E, Z, aa, ab, cn, co, cp, cq int32
	var cr, cs, ct, cu, aA, cv, cw, aB, cx, cy, cz, cA, cB, cC, cD, F int32
	var cE, cF, cG, aC, cH, aD, cI, G, H, I, J, K, L, N, cJ, cK int32
	var cL, cM, cN, cO, f, cP, cQ, cR int32
	g = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	e = l0
	q = l1
	O = l2
	P = g
	r = g
	ac = g
	Q = g
	s = g
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	j = g
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	t = O
	k = ac
k:
	a0 = m.G1
	ad = 0
	if base.B2i32(a0 == ad)|base.B2i32(j == ad) != 0 {
		goto l
	}
	h = Q
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	v = t
	w = P
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	c = v
	i = w
	x = r
	n = s
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	R = x
s:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	aq = i
u:
	T = R
	p = aq
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	y = e
x:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	X = y
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	Y = X
	av = c
	aw = p
	ax = T
	ay = n
B:
	cc = m.G1
	if cc != 0 {
		goto C
	}
	C = Y + 4
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	aD = C
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aJ
	q = aQ
	O = aK
	P = aL
	r = aM
	ac = aN
	Q = aO
	s = aP
	goto g
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = N
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = L
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 32
	m.StepsLeft = b
	return
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto i
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	t = aZ
	k = e + 364
	goto k
l:
	ae = 0
	a1 = m.G1
	if a1 == 2 {
		goto I
	}
	u = k
	l = t
J:
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	ag = ae
L:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto M
	}
	ah = base.B2i32(l == 0)
N:
	if bf|ah == 0 {
		goto O
	}
P:
	bi = m.G1
	ai = 0
	if base.B2i32(bi == ai)|base.B2i32(ag == ai) != 0 {
		goto Q
	}
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		G = e
		H = t
		I = P
		J = r
		K = Q
		L = s
		N = 0
		goto a
	}
	h = ak
	goto m
I:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	u = a6
	l = a7
	goto J
V:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = u
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = l
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	ak = 0
	goto b
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = be
	goto L
M:
	ah = ae
	goto N
O:
	bh = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if uint32(l) <= uint32(bh) {
		goto T
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn12616(m, 25254638, 25299500, 310, 25182324)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto V
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bm = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ak = bm + l<<3 - 8
	goto b
n:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = al
	w = base.B2i32(al == 0)
	goto o
p:
	if w != 0 {
		Y = e
		av = v
		aw = w
		ax = r
		ay = s
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	c = v - 1
	i = an
	x = base.B2i32(an == 0)
	n = am
	goto q
r:
	if x != 0 {
		ap = x
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ao = i + 8
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(bA-o) < uint32(c) {
		ap = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c + o
	T = o
	p = i + o + 12
	goto v
c:
	R = ap
	goto s
t:
	S = 1
	m.StepsLeft = b - 1
	bC = Fn11646(m, n, c, S)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == S {
		G = e
		H = c
		I = i
		J = R
		K = h
		L = n
		N = S
		goto a
	}
	aq = bC
	goto u
w:
	if c != 0 {
		goto W
	}
X:
	y = e + 4
	goto x
W:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, p, bF, c)
	goto X
y:
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	A = y
	U = k
	V = p
	W = c
Z:
	bQ = m.G1
	bR = m.G1
	if bR == 2 {
		goto aa
	}
	ar = 0
ab:
	if base.B2i32(bQ == 0)|base.B2i32(ar == 0) != 0 {
		goto ac
	}
	at = A
ad:
	b0 = m.G1
	if b0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		G = y
		H = c
		I = p
		J = T
		K = h
		L = n
		N = 2
		goto a
	}
	X = au
	goto z
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bM
	U = bN
	V = bO
	W = bP
	goto Z
af:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = W
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	au = 0
	goto d
aa:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ar = bX
	goto ab
ac:
	as = 1
	m.StepsLeft = b - 1
	bY = Fn11700(m, A, U, V, W, as)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == as {
		goto af
	}
	at = bY
	goto ad
ae:
	au = at
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	m.StepsLeft = b
	return
C:
	C = Y
	goto D
E:
	az = 0
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	E = C
	Z = k
	aa = 27899736
	ab = az
ah:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto ai
	}
	aA = az
aj:
	if base.B2i32(cn == 0)|base.B2i32(aA == 0) != 0 {
		goto ak
	}
	aB = E
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cH = m.G1
	if cH == 1 {
		G = C
		H = av
		I = aw
		J = ax
		K = h
		L = ay
		N = 3
		goto a
	}
	aD = aC
	goto F
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	ck = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = cj
	Z = ck
	aa = cl
	ab = cm
	goto ah
an:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ab
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	aC = 0
	goto e
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aA = cu
	goto aj
ak:
	m.StepsLeft = b - 1
	cv = Fn11700(m, E, Z, aa, ab, 2)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto an
	}
	aB = cv
	goto al
am:
	aC = aB
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	goto H
}
func Fn12248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, d, ak, al, am, an, ao, ap, aq, c, t int32
	var D, k, n, E, l, ar, as, at, au, av, aw, ax, u, ay, az, i int32
	var aA, e, aB, v, F, G, H, f, o, j, p, aC, aD, w, I, J int32
	var q, K, aE, L, aF, aG, N, O, r, aH, aI, P, aJ, Q, s, R int32
	var x, S, aK, y, z, A, B, aL, T, aM, aN, aO, aP, aQ, aR, aS int32
	var U, aT, aU, aV, aW, aX, aY, aZ, V, a0, a1, C, a2, W, X, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, Y, bb, bc, bd, be, bf, Z, bg, bh int32
	var aa, ab, ac, ad, ae, bi, bj, bk, bl, bm, bn, g, bo, bp, bq int32
	var br int64
	_ = a3
	h = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l1
	t = l2
	D = h
	k = h
	n = h
	E = h
	l = h
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	u = h
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	i = E
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	H = l0
	f = D
	o = k
	j = n
	p = l
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
n:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(u == L) != 0 {
		goto o
	}
	N = j
p:
	O = f
	r = N
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	Q = O
s:
	s = Q
	R = o
	x = r
	S = p
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	y = s
	z = R
	A = x
	B = S
a:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(u == 1) != 0 {
		goto v
	}
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	m.StepsLeft = b
	return
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = ak
	t = al
	D = am
	k = aq
	n = an
	E = ao
	l = ap
	goto f
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 28
	m.StepsLeft = b
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = ax
	goto h
i:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	i = az
	goto j
k:
	if i != 0 {
		goto y
	}
	v = 4
z:
	F = l0 + 16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = base.B2i32(G == 0)
	f = G
	o = F
	j = v << 3
	p = v
	goto l
y:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e != aB {
		goto A
	}
	if e < 0 {
		y = e
		z = k
		A = n
		B = l
		goto a
	}
	if 268435456 <= uint32(e) {
		y = e
		z = k
		A = n
		B = l
		goto a
	}
	v = e << 1
	goto z
A:
	s = e
	R = k
	x = i
	S = l
	goto t
m:
	if H != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	I = aD - w
	J = f + w
	q = (-12 - J) & 3
	if uint32(I) < uint32(q) {
		goto c
	}
	if !(uint32(I-q) < uint32(j)) {
		K = f + 8
		*(*int32)(unsafe.Add(a, uint32(K))) = j + w + q
		O = K
		r = J + 12 + q
		goto q
	}
c:
	goto n
o:
	m.StepsLeft = b - 1
	aF = Fn11646(m, o, j, 4)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		aa = f
		ab = o
		ac = j
		ad = p
		ae = 0
		goto b
	}
	N = aF
	goto p
r:
	if i == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = aI << 3
	if P == 0 {
		goto d
	}
	base.MemoryCopy(m, r, i, P)
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Q = aJ
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s + 1
	br = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(x+s<<3))) = br
	m.StepsLeft = b
	return
v:
	T = 0
	aM = m.G1
	if aM == 2 {
		goto B
	}
	U = T
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	V = T
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	C = U
G:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(V == W) != 0 {
		goto H
	}
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
K:
	Z = 1
	bg = m.G1
	if bg == Z {
		aa = y
		ab = z
		ac = A
		ad = B
		ae = Z
		goto b
	}
	goto w
B:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	U = aS
	goto C
L:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + Y
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Y
	goto K
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	V = aZ
	goto E
F:
	a1 = *(*int32)(unsafe.Add(a, _consts[101]))
	C = a1
	goto G
H:
	X = 1
	m.StepsLeft = b - 1
	a3 = Fn12712(m, 25394003, 33, X, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == X {
		goto L
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var j, k, v, B, C, D, E, F, G, ao, ap, aq, ar, as, at, au int32
	var w, av, H, I, aw, x, y, J, n, ax, K, o, L, N, d, g int32
	var ay, az, aA, z, p, aB, aC, aD, q, r, aE, O, aF, aG, l, aH int32
	var aI, s, aJ, aK, P, aL, h, aM, aN, aO, A, Q, aP, aQ, R, S int32
	var T, t, aR, aS, aT, u, U, V, aU, W, i, aV, X, Y, Z, aW int32
	var aX, aY, aZ, a0, a1, e, a2, a3, a4 int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	j = l0
	k = l1
	v = l2
	B = f
	C = f
	D = f
	E = f
	F = f
	G = f
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	w = f
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	x = B
	y = D
	J = E
	n = F
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	K = y
	o = G
j:
	L = x
	N = C
	d = K
	g = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto l
	}
	z = L
	p = N
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	q = z
	r = p
o:
	aE = m.G1
	O = 0
	if base.B2i32(aE == O)|base.B2i32(w == O) != 0 {
		goto p
	}
	l = q
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	s = r
s:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	h = s
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
w:
	T = l
	t = h
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	W = d
z:
	i = W
a:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 36
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = af
	k = an
	v = ag
	B = ah
	C = ai
	D = aj
	E = ak
	F = al
	G = am
	goto d
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Z
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 36
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	w = au
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = j + 16
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	x = base.B2i32(uint32(aw) <= uint32(H))
	y = 0
	J = H
	n = I
	goto h
i:
	if x != 0 {
		i = y
		goto a
	}
	K = 0
	o = j + 40
	goto j
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = base.B2i32(base.B2i32(uint32((az-48)&255) < 10) == 0)
	p = aA
	goto m
n:
	if z == 0 {
		goto B
	}
	if 0 <= base.I32_extend8_s(p) {
		i = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aD
	r = aC - g
	goto o
B:
	T = 1
	t = p
	goto x
p:
	m.StepsLeft = b - 1
	aF = Fn11728(m, q, g, r)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		X = q
		Y = r
		Z = 0
		goto b
	}
	l = aF
	goto q
r:
	if l == 0 {
		i = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	s = aI
	goto s
t:
	m.StepsLeft = b - 1
	aK = Fn11727(m, s, g, l)
	a = m.M
	b = m.StepsLeft
	P = 1
	aL = m.G1
	if aL == P {
		X = l
		Y = s
		Z = P
		goto b
	}
	h = aK
	goto u
v:
	if h < 0 {
		i = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+472)))
	if uint32(h) <= 130047 {
		goto C
	}
	S = 0
D:
	if S == 0 {
		i = d
		goto a
	}
	goto w
C:
	A = 3
	Q = 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(Q)%32)))+uint32(_consts[102]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(A)%32))&31|aP<<5)+uint32(_consts[103]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|aQ<<(uint(A)%32))+uint32(_consts[104]))))
	S = base.B2i32(uint32(int32(uint32(R&240)>>4)) <= uint32(aO)) & int32(uint32(R&Q)>>(uint(A)%32))
	goto D
y:
	aS = base.I32_div_u_s(-2147483601-t, int32(10))
	if uint32(aS) < uint32(d) {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	u = T + aT
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	U = d*10 + t - 48
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = base.B2i32(uint32(u) < uint32(V))
	if uint32(u) < uint32(V) {
		L = aU
		N = t
		d = U
		g = u
		goto k
	}
	W = U
	goto z
E:
	m.StepsLeft = b
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	m.StepsLeft = b
	return base.B2i32(uint32(i) < 100001)
}
func Fn12342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aG, aH, aI, aJ, aK, o, aL, aM, aN, aO, aP, p, q, T, D int32
	var E, aQ, aR, aS, aT, aU, aV, aW, g, aX, aY, U, f, aZ, V, W int32
	var a0, a1, a2, a3, a4, a5, a6, F, a7, a8, a9, ba, bb, bc, bd, be int32
	var X, Y, bf, bg, w, bh, bi, bj, bk, bl, bm, Z, bn, bo, bp, bq int32
	var br, aa, bs, c, bt, x, bu, bv, ab, bw, r, bx, ac, by, ad, ae int32
	var bz, af, bA, n, s, G, bB, ag, bC, bD, bE, bF, bG, bH, bI, H int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, ah, ai, bR, bS, aj, bT, bU, bV int32
	var bW, bX, bY, ak, bZ, b0, b1, b2, b3, al, b4, d, b5, am, b6, b7 int32
	var b8, b9, ca, t, cb, cc, cd, ce, cf, I, J, K, L, N, cg, ch int32
	var ci, cj, ck, cl, cm, O, cn, an, co, cp, y, cq, ao, cr, cs, ap int32
	var aq, ct, cu, cv, cw, cx, cy, u, cz, cA, cB, ar, cC, e, cD, cE int32
	var cF, as, cG, z, cH, cI, cJ, at, A, au, cK, av, B, aw, cL, ax int32
	var ay, cM, P, az, cN, aA, cO, cP, aB, aC, aD, cQ, cR, Q, cS, cT int32
	var R, cU, cV, cW, cX, cY, cZ, c0, c1, S, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, aE, da, db, dc, dd, de, df, dg, aF, dh, di, dj, dk, dl int32
	var dm, dn, do, h, i, j, k, l, dp, dq, dr, ds, dt, du, v, dv int32
	var dw, dx int32
	C = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	p = l0
	q = l1
	T = l2
	D = C
	E = C
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	g = C
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	f = T
k:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	c = E
m:
	bt = m.G1
	if bt != 0 {
		goto n
	}
	x = f + 12
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	r = q
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	n = p
	s = r
	G = x
s:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	d = G
u:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	e = s
w:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 4) != 0 {
		goto x
	}
	as = n
y:
	cG = m.G1
	if cG != 0 {
		goto z
	}
	z = f + 4
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 5) != 0 {
		goto B
	}
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	Q = z
E:
	cS = m.G1
	if cS == 0 {
		goto F
	}
	R = Q
G:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 6) != 0 {
		goto H
	}
I:
	dn = m.G1
	if dn == 0 {
		goto J
	}
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aL
	q = aP
	T = aM
	D = aN
	E = aO
	goto g
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = l
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	m.StepsLeft = b
	return 0
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	g = aW
	goto i
j:
	aY = m.G0
	U = aY - 16
	m.G0 = U
	f = U
	goto k
l:
	W = 0
	a0 = m.G1
	if a0 == 2 {
		goto M
	}
	F = W
N:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto O
	}
	X = W
P:
	if base.B2i32(a7 == 0)|base.B2i32(X == 0) != 0 {
		goto Q
	}
	w = F
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		h = p
		i = q
		j = D
		k = E
		l = 0
		goto a
	}
	c = aa
	goto m
M:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	F = a6
	goto N
T:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + Z
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = F
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + Z
	aa = 0
	goto b
O:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	X = be
	goto P
Q:
	Y = 1
	m.StepsLeft = b - 1
	bf = Fn5677(m, Y, 52)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == Y {
		goto T
	}
	w = bf
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1
	aa = w
	goto b
n:
	x = D
	goto o
p:
	m.StepsLeft = b - 1
	bv = Fn12359(m, p, q, c, x)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bw = m.G1
	if bw == ab {
		h = p
		i = q
		j = x
		k = c
		l = ab
		goto a
	}
	r = bv
	goto q
r:
	ac = r + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ad = 0
	ae = base.B2i32(by&32 == ad)
	if ae == ad {
		goto U
	}
	af = ac
V:
	bA = *(*int32)(unsafe.Add(a, uint32(r+12)))
	n = af
	s = bA
	G = ae
	goto s
U:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = bz
	goto V
t:
	ag = 0
	bC = m.G1
	if bC == 2 {
		goto W
	}
	H = ag
X:
	bJ = m.G1
	bK = m.G1
	if bK == 2 {
		goto Y
	}
	ah = ag
Z:
	if base.B2i32(bJ == 0)|base.B2i32(ah == 0) != 0 {
		goto aa
	}
	aj = H
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		h = n
		i = s
		j = G
		k = c
		l = 2
		goto a
	}
	d = al
	goto u
W:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	H = bI
	goto X
ad:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ak
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = H
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + ak
	al = 0
	goto c
Y:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ah = bQ
	goto Z
aa:
	ai = 1
	m.StepsLeft = b - 1
	bR = Fn5677(m, ai, 12)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == ai {
		goto ad
	}
	aj = bR
	goto ab
ac:
	al = aj
	goto c
v:
	am = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	I = d
	J = n
	K = s
	L = c
	N = am
af:
	cg = m.G1
	if cg == 2 {
		goto ag
	}
	O = am
ah:
	cn = m.G1
	an = 0
	if base.B2i32(cn == an)|base.B2i32(O == an) != 0 {
		goto ai
	}
	y = N
aj:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(O == 1) != 0 {
		goto ak
	}
al:
	cs = m.G1
	if cs == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		h = n
		i = s
		j = d
		k = c
		l = 3
		goto a
	}
	e = ar
	goto w
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = cb
	J = cc
	K = cd
	L = ce
	N = cf
	goto af
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aq
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ap
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	ar = 0
	goto d
ag:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	O = cm
	goto ah
ai:
	m.StepsLeft = b - 1
	co = Fn5838(m, 576)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ap = N
		aq = 0
		goto e
	}
	y = co
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12008(m, I, y, J, K, L)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cr = m.G1
	if cr == ao {
		ap = y
		aq = ao
		goto e
	}
	goto al
am:
	ar = y
	goto d
x:
	m.StepsLeft = b - 1
	cE = Fn12016(m, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = n
		i = e
		j = d
		k = c
		l = 4
		goto a
	}
	as = cE
	goto y
z:
	z = as
	goto A
B:
	m.StepsLeft = b - 1
	Fn12363(m, z, e, c, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		h = z
		i = e
		j = d
		k = c
		l = 5
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn11675(m, e+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11648(m, e+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11648(m, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, e, 576)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 0 {
		goto an
	}
ao:
	av = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if av != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, d, 12)
	a = m.M
	b = m.StepsLeft
	ax = 0
	ay = c + 32
	cM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cM != 0 {
		goto ar
	}
	aD = 0
as:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, cQ, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = base.B2i32(cR == 0)
	goto E
an:
	A = at
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	cK = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.StepsLeft = b - 1
	Fn5863(m, A, cK+12)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		A = au
		goto at
	}
	goto ao
ap:
	B = av
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	cL = *(*int32)(unsafe.Add(a, uint32(B+4)))
	m.StepsLeft = b - 1
	Fn5863(m, B, cL+12)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		B = aw
		goto au
	}
	goto aq
ar:
	P = ax
	az = ax
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aA = cN + P
	cO = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = b - 1
	Fn5863(m, cO, cP<<3)
	a = m.M
	b = m.StepsLeft
	aB = az + 1
	aC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(aB) < uint32(aC) {
		P = P + 12
		az = aB
		goto av
	}
	aD = aC * 12
	goto as
F:
	if Q != 0 {
		goto K
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = cT
	goto G
H:
	cV = m.G1
	if cV == 2 {
		goto aw
	}
	S = R
ax:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto ay
	}
	aE = 0
az:
	if base.B2i32(c2 == 0)|base.B2i32(aE == 0) != 0 {
		goto aA
	}
aB:
	db = m.G1
	if db == 0 {
		goto aC
	}
aD:
	dm = m.G1
	if dm == 1 {
		h = R
		i = e
		j = d
		k = c
		l = 6
		goto a
	}
	goto I
aw:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	S = c1
	goto ax
aE:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aF
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = S
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + aF
	goto aD
ay:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aE = c9
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5297(m, S, 6, 10)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn12674(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, h, i int64
	var j, b, k, l, e, z, A, n, o, p, B, C, D, E, F, G float64
	var H, I, J, q, K, r, s, L, N, O, c, t, u, v, f, P float64
	var Q, R, S, T, U, V, w float64
	var x, y, g int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606800540372828160) <= 581272283906047 {
		goto a
	}
	x = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(x-32752) <= 4294934559 {
		goto b
	}
	h = d
c:
	i = h - 4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(i)>>46)) & 63 << 4
	K = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	r = base.F64_add(K, base.F64_convert_i64_s(i>>52))
	s = *(*float64)(unsafe.Add(a, _consts[105]))
	L = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	N = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	O = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	c = base.F64_mul(L, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), N), O))
	t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	u = base.F64_mul(s, t)
	v = base.F64_add(r, u)
	f = base.F64_mul(c, c)
	P = *(*float64)(unsafe.Add(a, _consts[121]))
	Q = *(*float64)(unsafe.Add(a, _consts[122]))
	R = *(*float64)(unsafe.Add(a, _consts[123]))
	S = *(*float64)(unsafe.Add(a, _consts[124]))
	T = *(*float64)(unsafe.Add(a, _consts[125]))
	U = *(*float64)(unsafe.Add(a, _consts[126]))
	V = *(*float64)(unsafe.Add(a, _consts[116]))
	w = base.F64_add(v, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(f, f), base.F64_add(base.F64_mul(c, P), Q)), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(c, T), U)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, t), s), base.F64_mul(V, c)), base.F64_add(u, base.F64_sub(r, v)))))
d:
	return w
a:
	j = *(*float64)(unsafe.Add(a, _consts[105]))
	b = base.F64_add(l0, float64(-1))
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
	l = base.F64_mul(j, k)
	e = base.F64_mul(b, b)
	z = *(*float64)(unsafe.Add(a, _consts[106]))
	A = *(*float64)(unsafe.Add(a, _consts[107]))
	n = base.F64_mul(e, base.F64_add(base.F64_mul(b, z), A))
	o = base.F64_add(l, n)
	p = base.F64_mul(e, e)
	B = *(*float64)(unsafe.Add(a, _consts[108]))
	C = *(*float64)(unsafe.Add(a, _consts[109]))
	D = *(*float64)(unsafe.Add(a, _consts[110]))
	E = *(*float64)(unsafe.Add(a, _consts[111]))
	F = *(*float64)(unsafe.Add(a, _consts[112]))
	G = *(*float64)(unsafe.Add(a, _consts[113]))
	H = *(*float64)(unsafe.Add(a, _consts[114]))
	I = *(*float64)(unsafe.Add(a, _consts[115]))
	J = *(*float64)(unsafe.Add(a, _consts[116]))
	return base.F64_add(o, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, B), C)), base.F64_add(base.F64_mul(b, D), E))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, F), G)), base.F64_add(base.F64_mul(b, H), I)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, k), j), base.F64_mul(b, J)), base.F64_add(n, base.F64_sub(l, o)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		w = l0
		goto d
	}
	y = 32752
	if base.B2i32(x&y != y)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	h = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn12781(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var n, h, a, i, o, p, q, j, k, r, s, d, e, f int64
	var t, b, l, g int32
	n = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	h = base.I64_reinterpret_f64(l1)
	a = h & 4503599627370495
	i = int64(uint64(h)>>52) & 2047
	if i != n {
		if i != 2047 {
			d = i + 15360
			e = int64(uint64(a) >> 4)
			f = a << 60
		} else {
			d = 32767
			e = int64(uint64(a) >> 4)
			f = a << 60
		}
	} else {
		if a == 0 {
			o = 0
			d = o
			e = n
			f = o
		} else {
			p = 0
			l = base.I32_wrap_i64(base.I64_clz(a))
			g = l + 49
			if g&64 != 0 {
				j = 0
				k = a << (uint(base.I64_extend_i32_u(l+-15)) % 64)
			} else {
				if g == 0 {
					j = a
					k = p
				} else {
					q = base.I64_extend_i32_u(g)
					j = a << (uint(q) % 64)
					k = p<<(uint(q)%64) | int64(uint64(a)>>(uint(base.I64_extend_i32_u(64-g))%64))
				}
			}
			*(*int64)(unsafe.Add(c, uint32(b))) = j
			*(*int64)(unsafe.Add(c, uint32(b)+8)) = k
			r = *(*int64)(unsafe.Add(c, uint32(b)+8))
			s = *(*int64)(unsafe.Add(c, uint32(b)))
			d = base.I64_extend_i32_u(15372 - l)
			e = r ^ 281474976710656
			f = s
		}
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = h&int64(-9223372036854775807-1) | d<<48 | e
	m.G0 = b + 16
	return
}
