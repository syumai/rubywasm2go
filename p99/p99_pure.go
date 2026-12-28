package p99

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p89"
	"math"
	"unsafe"
)

func Fn78(m *base.Module, l0 int32) int32 {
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
	if s == 17161200 {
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
	Fn2371(m, g, 17161200)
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
	Fn2345(m, u, 16851260, 0)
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
	Fn2372(m, h, 16818215)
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
	Fn2345(m, v, 16779849, 0)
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
func Fn88(m *base.Module, l0 int32) int32 {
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
	be = Fn4447(m, e, 5, 16845851, 3377)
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
	bw = Fn1919(m, t)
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
	bU = Fn4410(m, n)
	a = m.M
	b = m.StepsLeft
	G = bU
	goto ar
as:
	m.StepsLeft = b - 1
	bW = Fn5911(m, G, n)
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
	cc = Fn1948(m, u, v)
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
	cj = Fn6978(m, w, x, aq, c)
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
	cF = Fn4447(m, f, 5, 16845851, 3377)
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
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, c, h int32
	var i, Y, t, u, k, aL, aM, aN, aO, aP, aQ, aR, l, aS, aT, n int32
	var aU, Z, aV, aa, v, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, a5 int32
	var J, K, w, ab, ac, a6, a7, a8, a9, ba, bb, bc, ad, bd, be, L int32
	var ae, bf, bg, bh, N, O, bi, af, bj, bk, ag, bl, bm, bn, bo, bp int32
	var bq, br, p, bs, bt, bu, ah, bv, f, bw, ai, bx, by, q, bz, aj int32
	var d, x, bA, bB, ak, bC, r, bD, y, al, bE, am, P, Q, R, bF int32
	var S, an, bG, z, s, A, bH, bI, bJ, T, bK, ao, ap, aq, U, ar int32
	var as, bL, at, bM, bN, bO, bP, bQ, au, bR, bS, V, av, bT, bU, bV int32
	var bW, bX, bY, bZ, aw, b0, b1, B, b2, W, X, b3, ax, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, ay, cc, cd, ce, cf, cg, C, D, E, F, G int32
	var H, I, ch, ci, cj, ck, cl, cm, g, cn, co, cp int32
	var cq, cr int64
	j = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	c = l0
	h = l1
	i = l2
	Y = j
	t = j
	u = j
	k = j
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	l = j
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	n = Y
i:
	aU = m.G1
	if n != 0 {
		goto j
	}
	Z = 1
k:
	if Z != 0 {
		goto l
	}
	am = n
	P = t
	Q = u
	R = k
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	z = h
	s = i
	A = am
o:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	T = A
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	ao = z
	ap = s
	aq = T
	U = P
	ar = Q
	as = R
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aE
	h = aK
	i = aF
	Y = aG
	t = aH
	u = aI
	k = aJ
	goto e
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = I
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
	m.StepsLeft = b
	return 0
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto g
h:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.B2i32(aT != 1)
	goto i
j:
	Z = aU
	goto k
l:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(l == aa) != 0 {
		goto w
	}
	f = u
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	d = n
	x = t
z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
	r = k
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	am = d
	P = x
	Q = f
	R = r
	goto m
w:
	v = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	J = v
	K = 16
	w = 17161136
	ab = v
	ac = v
E:
	a6 = m.G1
	if a6 == 2 {
		goto F
	}
	ad = v
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	N = ab
	O = ac
I:
	bi = m.G1
	af = 0
	if base.B2i32(bi == af)|base.B2i32(ad == af) != 0 {
		goto J
	}
	ag = w
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = m.G1
	if bv == 1 {
		C = h
		D = i
		E = n
		F = t
		G = u
		H = k
		I = 0
		goto a
	}
	f = ah
	goto x
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	J = a1
	K = a2
	w = a3
	ab = a5
	ac = a4
	goto E
M:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
	ah = 0
	goto b
F:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = bc
	goto G
H:
	be = m.G0
	L = be - 16
	m.G0 = L
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	N = bh
	O = L
	goto I
J:
	m.StepsLeft = b - 1
	bj = Fn2826(m, N, J, K, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto M
	}
	ag = bj
	goto K
L:
	m.G0 = O + 16
	ah = ag
	goto b
y:
	ai = f + 20
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bx&1 == 0 {
		goto N
	}
	q = ai
O:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cr
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = bz << 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	d = q
	x = aj
	goto z
N:
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = by
	goto O
A:
	m.StepsLeft = b - 1
	bB = Fn2889(m, x, 4)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bC = m.G1
	if bC == ak {
		C = h
		D = i
		E = d
		F = x
		G = f
		H = k
		I = ak
		goto a
	}
	r = bB
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1073741824 <= uint32(y) {
		ao = h
		ap = i
		aq = d
		U = y
		ar = f
		as = r
		goto s
	}
	if y == 0 {
		goto c
	}
	al = y << 2
	if al == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, r, bE, al)
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b
	return d
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto P
	}
	an = 128
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = bG
	s = an
	A = S
	goto o
P:
	an = S << 1
	goto Q
p:
	m.StepsLeft = b - 1
	bI = Fn2965(m, z, s, 4, A)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		C = z
		D = s
		E = A
		F = P
		G = Q
		H = R
		I = 2
		goto a
	}
	T = bI
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	m.StepsLeft = b
	return c
t:
	at = 0
	bM = m.G1
	if bM == 2 {
		goto R
	}
	V = 4
	av = at
S:
	bT = m.G1
	if bT == 2 {
		goto T
	}
	aw = at
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	W = V
	X = av
W:
	b3 = m.G1
	ax = 0
	if base.B2i32(b3 == ax)|base.B2i32(aw == ax) != 0 {
		goto X
	}
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
aa:
	cf = m.G1
	if cf == 1 {
		C = ao
		D = ap
		E = aq
		F = U
		G = ar
		H = as
		I = 3
		goto a
	}
	goto u
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	bS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	V = bR
	av = bS
	goto S
ab:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = W
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = X
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	goto aa
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aw = bZ
	goto U
V:
	b1 = m.G0
	B = b1 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	W = b2
	X = B
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16929902, X)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn259(m *base.Module, l0 int32) int32 {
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
	o = n
	p = n
	e = float64(0)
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
	A = f
	B = h
	C = J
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
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a0 = *(*float64)(unsafe.Add(a, uint32(i)+16))
	c = af
	K = ag
	L = ah
	o = ai
	p = aj
	e = a0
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
		A = o
		B = p
		C = e
		goto b
	}
	if c&3 != 0 {
		r = c
		z = k
		A = o
		B = p
		C = e
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		r = c
		z = k
		A = o
		B = p
		C = e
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
	if y == 17163796 {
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
	Fn2371(m, f, 17163796)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = c
		t = F
		u = f
		v = h
		x = e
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
	aC = Fn356(m, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aD = m.G1
	if aD == V {
		s = d
		t = G
		u = f
		v = h
		x = e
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
	a1 = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = d
		t = q
		u = f
		v = h
		x = e
		w = 2
		goto a
	}
	H = a1
	goto L
A:
	m.StepsLeft = b - 1
	a2 = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		s = d
		t = q
		u = f
		v = h
		x = I
		w = 3
		goto a
	}
	Z = a2
	goto B
D:
	m.StepsLeft = b - 1
	Fn363(m, q, J, g+12, g+8, g+4)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 16
	Y = 1
	m.StepsLeft = b
	return aN<<(uint(Y)%32) | Y
E:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16855314)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = r
		t = z
		u = A
		v = B
		x = C
		w = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, n, T, U, V, W, e, i, w, A, X int32
	var Y, Z, aa, ab, ac, ad, d, ae, af, B, C, j, ag, ah, D, o int32
	var ai, E, F, aj, ak, c, al, am, p, an, ao, G, ap, q, aq, ar int32
	var as, k, at, H, au, I, av, aw, x, ax, r, ay, J, az, aA, s int32
	var aB, aC, aD, y, aE, l, t, aF, K, aG, aH, L, N, aI, aJ, z int32
	var aK, aL, aM, f, g, h, aN, aO, aP, aQ, aR, aS, u, aT, aU, aV int32
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	e = l0
	i = l1
	w = l2
	A = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	d = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	C = v
	j = A
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	o = e
j:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(d == E) != 0 {
		goto k
	}
	c = i
l:
	al = m.G1
	if al == 0 {
		goto m
	}
	p = o
n:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	q = p
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	k = q
r:
	at = m.G1
	if k != 0 {
		goto s
	}
	H = 1
t:
	if H != 0 {
		goto u
	}
	r = k
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
	s = r
x:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
	y = s
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	l = y
	t = c
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 5) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	L = l
	N = t
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	z = L
G:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 6) != 0 {
		goto H
	}
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = T
	i = U
	w = V
	A = W
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = h
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	d = ad
	goto f
g:
	af = m.G0
	B = af - 16
	m.G0 = B
	C = base.B2i32(e < 0)
	j = B
	goto h
i:
	if C != 0 {
		l = e
		t = i
		goto b
	}
	if e != 0 {
		goto K
	}
	D = 3
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	o = D
	goto j
K:
	if e != 1 {
		l = e
		t = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ah
	goto L
k:
	F = 1
	m.StepsLeft = b - 1
	aj = Fn6978(m, o, 42, F, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == F {
		f = o
		g = i
		h = 0
		goto a
	}
	c = aj
	goto l
m:
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	p = am
	goto n
o:
	m.StepsLeft = b - 1
	ao = Fn4428(m, c, p)
	a = m.M
	b = m.StepsLeft
	G = 1
	ap = m.G1
	if ap == G {
		f = p
		g = c
		h = G
		goto a
	}
	q = ao
	goto p
q:
	ar = base.B2i32(q == 0)
	if q == 0 {
		L = ar
		N = c
		goto E
	}
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	k = as
	goto r
s:
	H = at
	goto t
u:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 2) != 0 {
		goto M
	}
	x = k
N:
	ax = m.G1
	if ax == 0 {
		goto O
	}
P:
	r = x
	goto v
M:
	I = 2
	m.StepsLeft = b - 1
	av = Fn6292(m, 16911355, I)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		f = k
		g = c
		h = I
		goto a
	}
	x = av
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[8])) = x
	goto P
w:
	J = 0
	m.StepsLeft = b - 1
	az = Fn6978(m, c, r, J, J)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		f = r
		g = c
		h = 3
		goto a
	}
	s = az
	goto x
y:
	m.StepsLeft = b - 1
	aC = Fn284(m, w, s)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		f = s
		g = c
		h = 4
		goto a
	}
	y = aC
	goto z
A:
	m.G0 = j + 16
	m.StepsLeft = b
	return y
B:
	K = 1
	m.StepsLeft = b - 1
	Fn6954(m, l, 0, K)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == K {
		f = l
		g = t
		h = 5
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	z = aJ
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16885833, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		f = z
		g = N
		h = 6
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn356(m *base.Module, l0 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*float64)(unsafe.Add(a, uint32(f)+20))
	b = ax
	A = ay
	B = az
	C = aA
	r = aB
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
	bg = Fn360(m, b)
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
	Fn365(m, b)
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
func Fn364(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aq, ar, as, at, au, f, av, aw, ax, ay, az, b, O, P, Q int32
	var w, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, R, S, x, h, n int32
	var aJ, y, aK, aL, z, aM, T, aN, aO, U, aP, aQ, V, i, j, d int32
	var aR, W, aS, aT, X, Y, aU, e, Z, aV, aa, ab, ac, ad, aW, aX int32
	var C, D, aY, ae, af, ag, ah, aZ, a0, E, ai, aj, ak, al, am, an int32
	var a1, A, a2, a3, a4, F, G, H, a5, a6, a7, a8, I, a9, ba, J int32
	var bb, ao, o, p, q, r, bc, bd, be, bf, bg, bh, k, bi, bj, bk int32
	var bl, s, bm, K, L, bn, t, bo, N, B, bp, ap, u, bq, v float64
	l = 0
	aq = m.G1
	if aq == 2 {
		goto c
	}
	b = l0
	O = l
	P = l
	Q = l
	w = l
	s = float64(0)
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	g = l
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	x = O
	h = P
	n = Q
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	y = x
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	z = y
l:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(g == T) != 0 {
		goto m
	}
	K = s
n:
	aO = m.G1
	if aO == 0 {
		J = z
		u = K
		goto b
	}
	U = z
	L = K
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	i = U
	j = n
	d = w
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	t = L
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	A = i
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	N = t
w:
	a4 = m.G1
	if a4 == 0 {
		J = A
		u = N
		goto b
	}
	F = A
	G = j
	H = d
	B = N
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	a7 = m.G1
	if a7 == 0 {
		goto A
	}
	I = F
B:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	ap = B
D:
	J = I
	u = ap
b:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 28
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*float64)(unsafe.Add(a, uint32(f)+8))
	b = av
	O = aw
	P = ax
	Q = ay
	w = az
	s = bl
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = r
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = q
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	m.StepsLeft = c
	return 0
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto f
g:
	aI = m.G0
	R = aI - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	x = S
	h = R
	n = S & 128
	goto h
i:
	if n != 0 {
		F = x
		G = n
		H = w
		B = s
		goto x
	}
	y = base.B2i32(x&1 == 0)
	goto j
k:
	if y != 0 {
		U = y
		L = s
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = aL
	goto l
m:
	m.StepsLeft = c - 1
	bm = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		o = z
		p = n
		q = w
		v = s
		r = 0
		goto a
	}
	K = bm
	goto n
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = int32(uint32(V)>>17) & 31
	j = aQ
	d = int32(uint32(V)>>22) & 15
	goto q
r:
	m.StepsLeft = c - 1
	bn = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	W = 1
	aS = m.G1
	if aS == W {
		o = i
		p = j
		q = d
		v = L
		r = W
		goto a
	}
	t = bn
	goto s
t:
	X = h + 12
	Y = h + 8
	aU = base.B2i32(d < 3)
	e = j - aU
	if base.F64_eq(t, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto F
	}
	if d < 3 {
		goto G
	}
	D = d
H:
	aY = base.I32_div_s(D*979-2919, int32(32))
	ae = e * 1461
	af = 2
	if e < 0 {
		goto I
	}
	ag = int32(uint32(ae) >> (uint(af) % 32))
J:
	if e < 0 {
		goto K
	}
	a0 = base.I32_div_u_s(e, int32(100))
	E = a0
L:
	ai = i + aY + ag - E + E>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(ai), t) != 0 {
		goto M
	}
	al = ai
	am = 1
N:
	*(*int32)(unsafe.Add(a, uint32(Y))) = am
	*(*int32)(unsafe.Add(a, uint32(X))) = al
O:
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1 | 1
	A = an
	goto u
F:
	if d < 3 {
		goto P
	}
	Z = d
Q:
	aV = base.I32_div_s(Z*979-2919, int32(32))
	aa = e * 1461
	ab = 2
	if e < 0 {
		goto R
	}
	ac = int32(uint32(aa) >> (uint(ab) % 32))
S:
	if e < 0 {
		goto T
	}
	aX = base.I32_div_u_s(e, int32(100))
	C = aX
U:
	*(*int32)(unsafe.Add(a, uint32(X))) = i + aV + ac - C + C>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	goto O
P:
	Z = d + 12
	goto Q
R:
	ac = aa >> (uint(ab) % 32)
	goto S
T:
	ad = -1
	aW = base.I32_div_u_s(e^ad, int32(100))
	C = aW ^ ad
	goto U
G:
	D = d + 12
	goto H
I:
	ag = ae >> (uint(af) % 32)
	goto J
K:
	ah = -1
	aZ = base.I32_div_u_s(e^ah, int32(100))
	E = aZ ^ ah
	goto L
M:
	aj = 0
	if d < 3 {
		goto V
	}
	ak = aj
W:
	al = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(j+ak+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(D+1), float64(30.6001)))), base.F64_convert_i32_s(i)), float64(-1524)))
	am = aj
	goto N
V:
	ak = -1
	goto W
v:
	m.StepsLeft = c - 1
	bo = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		o = A
		p = j
		q = d
		v = t
		r = 2
		goto a
	}
	N = bo
	goto w
y:
	m.StepsLeft = c - 1
	Fn365(m, b)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		o = F
		p = G
		q = H
		v = B
		r = 3
		goto a
	}
	goto z
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = a8
	goto B
C:
	m.StepsLeft = c - 1
	bp = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		o = I
		p = G
		q = H
		v = B
		r = 4
		goto a
	}
	ap = bp
	goto D
E:
	bq = *(*float64)(unsafe.Add(a, _consts[9]))
	m.G0 = h + 16
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto X
	}
	ao = base.F64_lt(base.F64_convert_i32_s(J), u)
Y:
	m.StepsLeft = c
	return ao
X:
	ao = base.F64_eq(u, bq)
	goto Y
}
func Fn371(m *base.Module, l0 int32, l1 int32) int32 {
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
	if s == 17163796 {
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
	Fn2371(m, i, 17163796)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 17164088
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
	aP = Fn399(m, t, I, u)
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
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	P = bc
	Q = bb
	goto N
O:
	m.StepsLeft = b - 1
	be = Fn5881(m, P, x, O, Q)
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
	bt = *(*int32)(unsafe.Add(a, _consts[12]))
	if bt != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = S + 16
	goto T
U:
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	if ak == 0 {
		goto V
	}
	q = ak
W:
	if q == 0 {
		z = q
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	if bv != 0 {
		z = q
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn2890(m, bw, e)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	bx = Fn2800(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, bx, e)
	a = m.M
	b = m.StepsLeft
	goto d
V:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn2372(m, r, 16855314)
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
func Fn422(m *base.Module, l0 int32, l1 int32) int32 {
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
	c7 = Fn5975(m, aa, ab, Z)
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
	db = *(*int32)(unsafe.Add(a, _consts[6]))
	a4 = db
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, a4, 16887532, 0)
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
	dP = Fn5975(m, af, ag, ae)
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
	dT = *(*int32)(unsafe.Add(a, _consts[6]))
	be = dT
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2345(m, be, 16887532, 0)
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
	d9 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ec = Fn6292(m, 16826563, 3)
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
	*(*int32)(unsafe.Add(a, _consts[15])) = bf
	goto aQ
D:
	m.StepsLeft = b - 1
	eg = Fn6298(m, bg)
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
	eD = Fn5960(m, an)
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
	Fn5964(m, ao)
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
	eO = Fn1633(m, aq, ap, ar, 0, G, 7)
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
	Fn1638(m, as)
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
	e8 = Fn3127(m, W, N, az)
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
	fb = *(*int32)(unsafe.Add(a, _consts[16]))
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
	fe = Fn6292(m, 16781005, 4)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = bk
	goto bo
Q:
	m.StepsLeft = b - 1
	fi = Fn6298(m, bl)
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
	fF = Fn5960(m, aG)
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
	Fn5964(m, aH)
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
	fQ = Fn1633(m, aJ, aI, aK, 0, J, 7)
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
	Fn1638(m, aL)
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
	ga = Fn3127(m, W, aB, bp)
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
func Fn423(m *base.Module, l0 int32, l1 int32) int32 {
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
	c5 = Fn5975(m, ab, ac, aa)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = c9
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, a2, 16887532, 0)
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
	dN = Fn5975(m, ag, ah, af)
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
	dR = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = dR
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2345(m, bc, 16887532, 0)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	d9 = Fn6292(m, 16826563, 3)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = bd
	goto aP
C:
	m.StepsLeft = b - 1
	ed = Fn6298(m, be)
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
	eA = Fn5960(m, an)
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
	Fn5964(m, ao)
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
	eL = Fn1633(m, aq, ap, ar, 0, G, 7)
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
	Fn1638(m, as)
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
	e5 = Fn3127(m, X, O, I)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[18]))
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
	fc = Fn6292(m, 16781005, 4)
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
	*(*int32)(unsafe.Add(a, _consts[18])) = bj
	goto bn
Q:
	m.StepsLeft = b - 1
	fg = Fn6298(m, bk)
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
	fD = Fn5960(m, aE)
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
	Fn5964(m, aF)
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
	fO = Fn1633(m, aH, aG, aI, 0, K, 7)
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
	Fn1638(m, aJ)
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
	f8 = Fn3127(m, X, az, bo)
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
func Fn495(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = base.B2i32(y == 17175504)
	if y == 17175504 {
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
	Fn2371(m, x, 17175504)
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
	Fn514(m, l, d, k, J)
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
	aR = Fn511(m, z)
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
	bb = Fn1416(m, 2, D)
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
	Fn2372(m, q, 16837940)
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
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var s, c, f, n, P, o, t, u, v, w, Q, x, y, z, R, S int32
	var A, g, h, B, C, T, p, d, U, D, E, V, F, W, q, G int32
	var H, I, X, Y, Z, J, i, b, K, j, r, L, k, l, N, O int32
	s = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	if s <= f {
		goto g
	}
	if 0 <= base.I32_extend8_s(c) {
		goto e
	}
	y = -1
	if f == y {
		goto h
	}
	z = y
i:
	b = c
	K = z
j:
	if uint32(b-41921) <= 25 {
		goto k
	}
	if uint32(b-42657) <= 23 {
		goto l
	}
	if uint32(b-42913) < 33 {
		goto m
	}
	j = b
n:
	if uint32(b-41953) <= 25 {
		k = j
		l = b - 32
		goto f
	}
	if 23 < uint32(b-42689) {
		r = j
		goto c
	}
	k = j
	l = b - 32
f:
	if b != k {
		goto o
	}
	if b == l {
		O = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l
q:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	O = N
p:
	m.StepsLeft = e
	return O
b:
	b = d
	K = i
	goto j
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(W|f<<8)+uint32(_consts[19]))))
	if q < 0 {
		goto s
	}
	I = l1 + 2
	if l2 == I {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y|q<<8)+uint32(_consts[19]))))
	if Z == 255 {
		goto u
	}
	J = -1
v:
	i = J
	goto b
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((D-65)&255) < 26 {
		goto w
	}
	if 25 < uint32((D-97)&255) {
		F = 0
		goto x
	}
	E = -32
y:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = E + V
	F = 1
x:
	m.StepsLeft = e
	return F
a:
	if uint32(d) < 128 {
		goto e
	}
	if l2 != n {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[20])))
	i = 0 - U
	goto b
d:
	if g < 2 {
		d = c
		goto a
	}
	if uint32(l2) <= uint32(n) {
		d = c
		goto a
	}
	h = 0
	B = c
z:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	C = l1 + h
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	p = T | B<<8
	if g <= h+2 {
		d = p
		goto a
	}
	if uint32(C+2) < uint32(l2) {
		h = h + 1
		B = p
		goto z
	}
	d = p
	goto a
A:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R|o<<8)+uint32(_consts[19]))))
	if S == 255 {
		goto B
	}
	A = -1
C:
	g = A
	goto d
g:
	n = l1 + 1
	if l2 != n {
		goto D
	}
	w = s
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[20])))
	x = w - Q
	if x == 1 {
		d = c
		goto a
	}
	g = x
	goto d
D:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(P|f<<8)+uint32(_consts[19]))))
	if o < 0 {
		goto F
	}
	v = l1 + 2
	if v != l2 {
		goto A
	}
	w = 1
	goto E
F:
	t = -1
	if o == t {
		goto G
	}
	u = t
H:
	g = u
	goto d
G:
	u = 2
	goto H
h:
	z = 1
	goto i
B:
	A = 3
	goto C
w:
	E = 32
	goto y
s:
	G = -1
	if q == G {
		goto I
	}
	H = G
J:
	i = H
	goto b
I:
	H = 2
	goto J
t:
	X = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[20])))
	i = 1 - X
	goto b
u:
	J = 3
	goto v
c:
	if uint32(b-42961) < 33 {
		goto K
	}
	L = b
L:
	k = r
	l = L
	goto f
k:
	r = b | 32
	goto c
l:
	r = b + 32
	goto c
m:
	j = b + 48
	goto n
K:
	L = b - 48
	goto L
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k
	goto q
}
func Fn695(m *base.Module, l0 int32, l1 int32) {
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
	a1 = Fn8174(m, e, an, j, u)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn2345(m, y, 16819389, 0)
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
	ba = Fn5919(m, z, A, v)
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
	aa = 16783400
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3467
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
	bC = Fn5797(m, ac, aa, F)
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
func Fn699(m *base.Module, l0 int32, l1 int32) {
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
	a1 = Fn8174(m, e, an, j, u)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn2345(m, y, 16819389, 0)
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
	ba = Fn5919(m, z, A, v)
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
	aa = 16884856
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3467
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
	bC = Fn5797(m, ac, aa, F)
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
func Fn701(m *base.Module, l0 int32, l1 int32) {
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
	a1 = Fn8174(m, e, an, j, u)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn2345(m, y, 16819389, 0)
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
	ba = Fn5919(m, z, A, v)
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
	aa = 16783514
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3467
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
	bC = Fn5797(m, ac, aa, F)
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
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, c, w int32
	var i, H, I, J, j, ao, ap, aq, ar, as, at, au, k, av, aw, K int32
	var L, l, x, g, ax, ay, az, n, o, aA, N, O, aB, aC, aD, aE int32
	var aF, p, aG, aH, aI, aJ, q, y, z, P, aK, aL, aM, aN, aO, aP int32
	var aQ, Q, aR, aS, A, aT, R, aU, aV, S, aW, aX, aY, aZ, a0, a1 int32
	var a2, r, a3, a4, a5, T, a6, s, a7, a8, a9, t, u, ba, bb, U int32
	var bc, B, bd, be, V, bf, W, X, Y, C, Z, bg, bh, v, bi, bj int32
	var bk, b, bl, aa, bm, bn, D, E, F, G, bo, bp, bq, br, bs, bt int32
	var f, bu, bv, bw int32
	var ab, bx, by int64
	h = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	c = l0
	w = l1
	i = l2
	H = h
	I = h
	J = h
	j = h
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	k = h
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	l = H
	x = I
	g = J
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	n = l
	o = x
j:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(k == N) != 0 {
		goto k
	}
	s = o
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	t = n
	u = j
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	B = t
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	W = B
	X = s
r:
	Y = W
	C = X
	Z = u
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	v = Y
u:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	b = v
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 28
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ah
	w = an
	i = ai
	H = aj
	I = ak
	J = al
	j = am
	goto d
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = G
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 28
	m.StepsLeft = d
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto f
g:
	aw = m.G0
	K = aw - 16
	m.G0 = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+224))
	l = base.B2i32(L&8 == 0)
	x = L
	g = K
	goto h
i:
	if l != 0 {
		Y = l
		C = x
		Z = j
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+156))
	az = *(*int32)(unsafe.Add(a, uint32(c)+272))
	n = az
	o = ay
	goto j
k:
	O = 0
	aB = m.G1
	if aB == 2 {
		goto y
	}
	q = 16789083
	y = 27
	z = o
	P = O
z:
	aK = m.G1
	if aK == 2 {
		goto A
	}
	Q = O
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	A = P
D:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(Q == R) != 0 {
		goto E
	}
	S = q
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		D = n
		E = o
		F = j
		G = 0
		goto a
	}
	s = T
	goto l
y:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aG
	y = aH
	z = aI
	P = aJ
	goto z
H:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	T = 0
	goto b
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	A = aS
	goto D
E:
	m.StepsLeft = d - 1
	aU = Fn5881(m, A, q, y, z)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto H
	}
	S = aU
	goto F
G:
	T = S
	goto b
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	t = a9
	u = a8
	goto n
o:
	m.StepsLeft = d - 1
	bb = Fn6978(m, u, t, 2, g)
	a = m.M
	d = m.StepsLeft
	U = 1
	bc = m.G1
	if bc == U {
		D = t
		E = s
		F = u
		G = U
		goto a
	}
	B = bb
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = B
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	V = be | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(V)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	W = V
	X = bf
	goto r
t:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+204))
	v = bh
	goto u
v:
	m.StepsLeft = d - 1
	bj = Fn4221(m, v, 29, 40)
	a = m.M
	d = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		D = v
		E = C
		F = Z
		G = 2
		goto a
	}
	b = bj
	goto w
x:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ab
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7424
	bx = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(uint32(C)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aa + 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm&32767 | bn<<15
	m.G0 = g + 16
	m.StepsLeft = d
	return b
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, d, h, p int32
	var at, au, av, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, aw, ax, e int32
	var q, c, bd, ay, be, az, bf, bg, j, bh, bi, bj, J, bk, X, bl int32
	var bm, bn, bo, bp, r, bq, br, bs, bt, bu, s, K, t, aA, Y, bv int32
	var bw, bx, by, bz, bA, bB, L, bC, bD, Z, u, bE, aB, bF, bG, N int32
	var bH, bI, bJ, v, O, bK, aC, bL, bM, aD, bN, aa, bO, ab, bP, bQ int32
	var aE, bR, bS, bT, bU, bV, ac, ad, ae, af, bW, bX, bY, bZ, b0, b1 int32
	var w, b2, b3, b4, aF, b5, ag, ah, b6, aG, aH, ai, b7, aI, k, aJ int32
	var aK, b8, aL, b9, x, l, ca, cb, n, cc, cd, ce, f, cf, cg, aM int32
	var P, ch, aj, ci, cj, ck, cl, cm, y, cn, co, cp, cq, cr, z, Q int32
	var A, aN, ak, cs, ct, cu, cv, cw, cx, cy, R, cz, cA, al, B, cB int32
	var aO, cC, cD, S, cE, cF, cG, C, T, cH, aP, cI, cJ, aQ, cK, am int32
	var cL, an, cM, cN, aR, cO, cP, cQ, cR, cS, ao, ap, aq, ar, cT, cU int32
	var cV, cW, cX, cY, D, cZ, c0, c1, c2, c3, U, as, c4, c5, V, W int32
	var c6, aS, c7, E, F, G, H, c8, c9, da, db, dc, dd, o, de, df int32
	var dg int32
	_, _ = bR, cO
	I = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	d = l0
	h = l1
	p = l2
	at = I
	au = I
	av = I
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	i = I
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	e = at
	q = au
	c = av
m:
	bd = m.G1
	if q != 0 {
		goto n
	}
	ay = 1
o:
	if ay == 0 {
		ag = e
		ah = q
		goto e
	}
	be = m.G1
	az = 0
	if base.B2i32(be == az)|base.B2i32(i == az) != 0 {
		goto p
	}
	j = q
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	J = e
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	ag = J
	ah = j
e:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	aH = h
	ai = ag
w:
	b7 = m.G1
	if ai != 0 {
		goto x
	}
	aI = 1
y:
	if aI != 0 {
		goto z
	}
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aY
	h = a3
	p = aZ
	at = a0
	au = a1
	av = a2
	goto i
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = H
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto k
l:
	bc = m.G0
	aw = bc - 32
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e = ax
	q = base.B2i32(ax == 0)
	c = aw
	goto m
n:
	ay = bd
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn4710(m, d, e, p)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		E = h
		F = e
		G = q
		H = 0
		goto a
	}
	j = bf
	goto q
r:
	if j == 0 {
		ag = e
		ah = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	J = c + 16
	goto s
t:
	X = 0
	bl = m.G1
	if bl == 2 {
		goto D
	}
	s = d
	K = 16943611
	t = J
	aA = X
	Y = X
E:
	bv = m.G1
	if bv == 2 {
		goto F
	}
	L = X
G:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	u = aA
I:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(L == aB) != 0 {
		goto J
	}
	N = K
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	v = t
	O = Y
M:
	bK = m.G1
	if v != 0 {
		goto N
	}
	aC = 1
O:
	if aC != 0 {
		goto P
	}
	ab = v
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
S:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(L == 2) != 0 {
		goto T
	}
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
f:
	aF = 1
	b5 = m.G1
	if b5 == aF {
		E = h
		F = J
		G = j
		H = aF
		goto a
	}
	goto u
D:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	br = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bq
	K = bu
	t = br
	aA = bs
	Y = bt
	goto E
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = af
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ae
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	goto f
F:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	L = bB
	goto G
H:
	bD = m.G0
	Z = bD - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = t
	u = Z
	goto I
J:
	m.StepsLeft = b - 1
	bF = Fn5802(m, K, t)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ac = K
		ad = t
		ae = Y
		af = 0
		goto b
	}
	N = bF
	goto K
L:
	bI = *(*int32)(unsafe.Add(a, uint32(s)+256))
	bJ = *(*int32)(unsafe.Add(a, _consts[23]))
	v = bJ
	O = bI
	goto M
N:
	aC = bK
	goto O
P:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(L == 1) != 0 {
		goto W
	}
	aa = v
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
Z:
	ab = aa
	goto Q
W:
	m.StepsLeft = b - 1
	bM = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bN = m.G1
	if bN == aD {
		ac = N
		ad = v
		ae = O
		af = aD
		goto b
	}
	aa = bM
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[23])) = aa
	goto Z
R:
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	goto S
T:
	aE = 1
	m.StepsLeft = b - 1
	bR = Fn6978(m, O, ab, aE, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aE {
		ac = N
		ad = ab
		ae = O
		af = 2
		goto b
	}
	goto U
V:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(s)+240)))
	bV = bU | 4096
	*(*uint16)(unsafe.Add(a, uint32(s)+240)) = uint16(bV)
	m.G0 = u + 16
	goto f
v:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aH = aG
	ai = base.B2i32(aG == 0)
	goto w
x:
	aI = b7
	goto y
z:
	k = aH
	aJ = ai
	aK = ah
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	x = aJ
	l = aK
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	n = x
ae:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto af
	}
	f = l
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	P = n
ai:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 3) != 0 {
		goto aj
	}
ak:
	c3 = m.G1
	if c3 == 0 {
		V = P
		W = f
		goto c
	}
	U = P
	as = f
al:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 4) != 0 {
		goto am
	}
an:
	V = U
	W = as
c:
	c6 = m.G1
	if c6 == 0 {
		goto ao
	}
ap:
	goto A
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	x = aL
	l = int32(uint32(b9)>>8)&127 - 63
	goto ac
ad:
	switch l {
	case 0:
	case 1:
		U = x
		as = l
		goto al
	default:
		V = x
		W = l
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+24))
	n = cb
	goto ae
af:
	m.StepsLeft = b - 1
	cd = Fn4710(m, d, n, p)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		E = k
		F = n
		G = l
		H = 2
		goto a
	}
	f = cd
	goto ag
ah:
	if f == 0 {
		V = n
		W = f
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	P = aM
	goto ai
aj:
	aj = 0
	ci = m.G1
	if ci == 2 {
		goto aq
	}
	z = d
	Q = 16943611
	A = c
	aN = aj
	ak = aj
ar:
	cs = m.G1
	if cs == 2 {
		goto as
	}
	R = aj
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	B = aN
av:
	cB = m.G1
	aO = 0
	if base.B2i32(cB == aO)|base.B2i32(R == aO) != 0 {
		goto aw
	}
	S = Q
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	C = A
	T = ak
az:
	cH = m.G1
	if C != 0 {
		goto aA
	}
	aP = 1
aB:
	if aP != 0 {
		goto aC
	}
	an = C
aD:
	cM = m.G1
	if cM == 0 {
		goto aE
	}
aF:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(R == 2) != 0 {
		goto aG
	}
aH:
	cQ = m.G1
	if cQ == 0 {
		goto aI
	}
g:
	c2 = m.G1
	if c2 == 1 {
		E = k
		F = P
		G = f
		H = 3
		goto a
	}
	goto ak
aq:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	co = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = cn
	Q = cr
	A = co
	aN = cp
	ak = cq
	goto ar
d:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ar
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aq
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	goto g
as:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	R = cy
	goto at
au:
	cA = m.G0
	al = cA - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = A
	B = al
	goto av
aw:
	m.StepsLeft = b - 1
	cC = Fn5802(m, Q, A)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		ao = Q
		ap = A
		aq = ak
		ar = 0
		goto d
	}
	S = cC
	goto ax
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(z)+256))
	cG = *(*int32)(unsafe.Add(a, _consts[23]))
	C = cG
	T = cF
	goto az
aA:
	aP = cH
	goto aB
aC:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(R == 1) != 0 {
		goto aJ
	}
	am = C
aK:
	cL = m.G1
	if cL == 0 {
		goto aL
	}
aM:
	an = am
	goto aD
aJ:
	m.StepsLeft = b - 1
	cJ = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cK = m.G1
	if cK == aQ {
		ao = S
		ap = C
		aq = T
		ar = aQ
		goto d
	}
	am = cJ
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[23])) = am
	goto aM
aE:
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	goto aF
aG:
	aR = 1
	m.StepsLeft = b - 1
	cO = Fn6978(m, T, an, aR, B)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == aR {
		ao = S
		ap = an
		aq = T
		ar = 2
		goto d
	}
	goto aH
aI:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(z)+240)))
	cS = cR | 4096
	*(*uint16)(unsafe.Add(a, uint32(z)+240)) = uint16(cS)
	m.G0 = B + 16
	goto g
am:
	m.StepsLeft = b - 1
	Fn898(m, d, U, p)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		E = k
		F = U
		G = as
		H = 4
		goto a
	}
	goto an
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if aS != 0 {
		k = aS
		aJ = V
		aK = W
		goto aa
	}
	goto ap
B:
	m.G0 = c + 32
	goto C
}
func Fn902(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, d, I, J int32
	var K, L, N, ax, ay, az, aA, aB, aC, aD, x, aE, aF, n, aG, aH int32
	var O, aI, aJ, y, h, o, p, aK, P, z, Q, aL, A, R, S, T int32
	var i, U, q, e, aM, aN, r, aO, l, aP, V, aQ, aR, s, aS, W int32
	var B, aT, t, X, C, D, Y, Z, aU, j, aa, ab, E, F, aV, ac int32
	var u, ad, aW, ae, G, v, aX, aY, af, aZ, H, a0, w, a1, ag, c int32
	var a2, ah, a3, ai, aj, ak, al, a4, a5, a6, a7, a8, a9, k, ba, bb int32
	var bc int32
	f = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	I = f
	J = f
	K = f
	L = f
	N = f
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	x = f
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	n = I
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	y = n
	h = J
	o = K
	p = N
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	T = y
	i = L
m:
	U = T
	q = h
	e = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto o
	}
	r = U
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	l = r
r:
	aP = m.G1
	V = 0
	if base.B2i32(aP == V)|base.B2i32(x == V) != 0 {
		goto s
	}
	s = q
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	W = l
	B = s
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	D = W
	Y = B
	Z = e
x:
	aU = m.G1
	if aU == 0 {
		c = D
		goto a
	}
	j = D
	aa = Y
	ab = Z
y:
	E = aa
	F = ab
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto A
	}
	G = E
	v = F
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(x == 1) != 0 {
		goto C
	}
	H = G
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	w = j
b:
	a1 = m.G1
	if a1 != 0 {
		goto F
	}
	ag = 2
G:
	c = ag
a:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	ah = c
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = ar
	I = as
	J = aw
	K = at
	L = au
	N = av
	goto e
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = al
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	x = aD
	goto g
h:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	n = aF
	goto i
j:
	if n != 0 {
		ah = n
		goto J
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, _consts[24]))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = base.B2i32(O != aI)
	h = aJ
	o = aH
	p = O
	goto k
l:
	if y == 0 {
		goto L
	}
	S = 1
	if h <= 0 {
		c = S
		goto a
	}
	T = S
	i = h + o
	goto m
L:
	if h <= 0 {
		c = 1
		goto a
	}
	P = h
	z = o
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aL = base.B2i32(Q < 0)
	if Q < 0 {
		w = aL
		goto b
	}
	A = 1
	R = P - A
	if R != 0 {
		P = R
		z = z + A
		goto M
	}
	c = A
	goto a
o:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	r = base.B2i32(0 <= aN)
	goto p
q:
	if r != 0 {
		W = r
		B = q
		goto v
	}
	l = 3
	goto r
s:
	m.StepsLeft = b - 1
	aQ = Fn1960(m, e, i, p)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ai = l
		aj = q
		ak = e
		al = 0
		goto c
	}
	s = aQ
	goto t
u:
	if s <= 0 {
		c = l
		goto a
	}
	j = l
	aa = s
	ab = e
	goto y
w:
	t = 1
	X = e + t
	C = B - t
	if C != 0 {
		U = t
		q = C
		e = X
		goto n
	}
	D = t
	Y = C
	Z = X
	goto x
A:
	ac = E + F
	if uint32(i) <= uint32(ac) {
		w = j
		goto b
	}
	u = ac
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aW = base.B2i32(ad < 0)
	if ad < 0 {
		goto O
	}
	ae = u + 1
	if i != ae {
		u = ae
		goto N
	}
	w = j
	goto b
O:
	G = aW
	v = u
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn1960(m, v, i, p)
	a = m.M
	b = m.StepsLeft
	af = 1
	aZ = m.G1
	if aZ == af {
		ai = j
		aj = G
		ak = v
		al = af
		goto c
	}
	H = aY
	goto D
E:
	if H <= 0 {
		c = j
		goto a
	}
	E = H
	F = v
	goto z
F:
	ag = w
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto I
K:
	m.StepsLeft = b
	return ah
}
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, R, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, ad, g int32
	var b, r, z, A, D, s, E, ae, af, ag, ah, ai, aj, ak, j, al int32
	var am, F, k, l, an, G, ao, H, I, ap, aq, d, ar, t, as, B int32
	var at, au, h, av, J, n, aw, K, ax, ay, az, i, aA, aB, aC, L int32
	var N, o, p, aD, O, C, P, Q, aE, aF, aG, aH, u, v, w, x int32
	var y, aI, aJ, aK, aL, aM, aN, f, aO, aP, aQ int32
	q = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	b = l1
	r = l2
	z = l3
	A = l4
	D = q
	s = q
	E = q
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	j = q
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	k = D
	l = E
i:
	an = m.G1
	if k != 0 {
		goto j
	}
	G = 1
k:
	if G != 0 {
		goto l
	}
	O = g
	C = b
	P = k
	Q = s
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 3) != 0 {
		goto p
	}
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = W
	b = ad
	r = X
	z = Y
	A = Z
	D = aa
	s = ab
	E = ac
	goto e
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = y
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 32
	m.StepsLeft = c
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = ak
	goto g
h:
	am = m.G0
	F = am - 16
	m.G0 = F
	k = base.B2i32(b < 0)
	l = F
	goto i
j:
	G = an
	goto k
l:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(j == H) != 0 {
		goto s
	}
	d = k
t:
	ar = m.G1
	if ar != 0 {
		goto u
	}
	t = b + 1
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	h = t
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	n = g
z:
	aw = m.G1
	if n != 0 {
		goto A
	}
	K = 1
B:
	if K == 0 {
		o = n
		p = b
		goto b
	}
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	i = n
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
	N = b
F:
	o = i
	p = N
b:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	O = o
	C = p
	P = d
	Q = h
	goto m
s:
	I = 1
	m.StepsLeft = c - 1
	ap = Fn2827(m, I, 16)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == I {
		u = g
		v = b
		w = k
		x = s
		y = 0
		goto a
	}
	d = ap
	goto t
u:
	t = s
	goto v
w:
	B = 1
	m.StepsLeft = c - 1
	at = Fn2827(m, t, B)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == B {
		u = g
		v = b
		w = d
		x = t
		y = B
		goto a
	}
	h = at
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if g == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, h, g, b)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(J)
	n = z & 4
	goto z
A:
	K = aw
	goto B
C:
	m.StepsLeft = c - 1
	ay = Fn902(m, d)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		u = n
		v = b
		w = d
		x = h
		y = 2
		goto a
	}
	i = ay
	goto D
E:
	if i == 1 {
		o = i
		p = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	if A != aB {
		o = i
		p = b
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	if r == aC {
		o = i
		p = b
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	N = L
	goto F
G:
	m.G0 = l + 16
	m.StepsLeft = c
	return d
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	goto o
p:
	m.StepsLeft = c - 1
	Fn2365(m, 16875160, l)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = O
		v = C
		w = P
		x = Q
		y = 3
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aP, aQ, aR, aS, aT, Y, aU, aV, v, G, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, Z, a4, a5, a6, a7, a8, l, a9, ba, bb, bc, bd, w int32
	var aa, ab, ac, H, be, bf, bg, bh, bi, bj, bk, I, bl, x, ad, ae int32
	var bm, af, bn, bo, bp, ag, y, h, J, n, ah, ai, bq, f, c, aj int32
	var br, ak, o, al, am, p, bs, an, q, ao, ap, r, bt, K, s, aq int32
	var ar, t, bu, as, at, d, e, g, bv, z, L, bw, au, av, aw, ax int32
	var N, O, A, i, j, B, ay, bx, az, aA, P, Q, C, R, S, by int32
	var aB, bz, bA, bB, bC, bD, T, bE, bF, bG, D, U, E, bH, bI, bJ int32
	var bK, bL, bM, bN, V, bO, aC, bP, bQ, F, bR, aD, bS, bT, aE, aF int32
	var bU, bV, bW, bX, bY, bZ, W, b0, b1, b2, aG, b3, X, b4, b5, aH int32
	var b6, aI, aJ, b7, aK, aL, b8, b9, ca, cb, cc, cd, u, ce, cf, cg int32
	var aM, ch, aN, ci, cj, ck, cl, cm, cn, co, aO, cp, cq, cr int32
	k = 0
	aP = m.G1
	if aP == 2 {
		goto j
	}
	v = l0
	G = l1
k:
	aW = m.G1
	aX = m.G1
	if aX == 2 {
		goto l
	}
	Z = 0
m:
	if base.B2i32(aW == 0)|base.B2i32(Z == 0) != 0 {
		goto n
	}
	aN = v
o:
	ci = m.G1
	if ci == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	v = aU
	G = aV
	goto k
q:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = v
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = G
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	m.StepsLeft = b
	return 0
l:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Z = a3
	goto m
n:
	a4 = m.G1
	if a4 == 2 {
		goto r
	}
	w = G
	aa = k
	ab = k
	ac = k
	H = v
s:
	be = m.G1
	if be == 2 {
		goto t
	}
	I = k
u:
	bl = m.G1
	if bl == 0 {
		goto v
	}
	y = 0
	h = w
	J = aa
	n = ab
	ah = ac
	ai = k
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	C = h
	R = n
	S = ah
y:
	by = m.G1
	aB = 0
	if base.B2i32(by == aB)|base.B2i32(I == aB) != 0 {
		goto z
	}
	X = C
A:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(I == 1) != 0 {
		goto B
	}
	aI = S
C:
	aJ = aI
D:
	b7 = m.G1
	if b7 == 0 {
		aM = aJ
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		goto q
	}
	aN = aM
	goto o
r:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = ba
	aa = bd
	ab = bb
	ac = bc
	H = a9
	goto s
d:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aL
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = J
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aM = 0
	goto c
t:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	I = bk
	goto u
v:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = x + 16
	ae = x + 12
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = w + 4
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bo&32 != 0 {
		goto E
	}
	ag = ad
F:
	y = ag
	h = bn
	J = x
	n = bm
	ah = ae
	ai = af
	goto w
E:
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = bp
	goto F
x:
	if h != 0 {
		goto G
	}
	f = n
	c = y
H:
	aj = 0
	if c&3 == aj {
		goto e
	}
	if f == 0 {
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if br == 10 {
		goto I
	}
	ak = 1
	o = f - ak
	al = 0
	am = base.B2i32(o != al)
	p = c + ak
	if p&3 == al {
		d = p
		e = o
		g = am
		goto a
	}
	if o == 0 {
		d = p
		e = o
		g = am
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bs == 10 {
		i = p
		j = o
		goto b
	}
	an = 2
	q = f - an
	ao = 0
	ap = base.B2i32(q != ao)
	r = c + an
	if r&3 == ao {
		d = r
		e = q
		g = ap
		goto a
	}
	if q == 0 {
		d = r
		e = q
		g = ap
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bt == 10 {
		i = r
		j = q
		goto b
	}
	K = 3
	s = f - K
	aq = 0
	ar = base.B2i32(s != aq)
	t = c + K
	if t&K == aq {
		d = t
		e = s
		g = ar
		goto a
	}
	if s == 0 {
		d = t
		e = s
		g = ar
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bu == 10 {
		i = t
		j = s
		goto b
	}
	as = 4
	at = f - as
	d = c + as
	e = at
	g = base.B2i32(at != 0)
a:
	if g == 0 {
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bv == 10 {
		O = d
		A = e
		goto g
	}
	if uint32(e) < 4 {
		O = d
		A = e
		goto g
	}
	z = d
	L = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	au = bw ^ 168430090
	av = -2139062144
	if (16843008-au|au)&av != av {
		i = z
		j = L
		goto b
	}
	aw = 4
	ax = z + aw
	N = L - aw
	if 3 < uint32(N) {
		z = ax
		L = N
		goto J
	}
	O = ax
	A = N
g:
	if A == 0 {
		goto f
	}
	i = O
	j = A
b:
	B = i
	ay = j
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 10 == bx {
		goto L
	}
	az = 1
	aA = ay - az
	if aA != 0 {
		B = B + az
		ay = aA
		goto K
	}
f:
	P = 0
M:
	if P != 0 {
		goto N
	}
	Q = f
O:
	*(*int32)(unsafe.Add(a, uint32(ai))) = h + Q
	C = c - y
	R = Q
	S = c
	goto y
G:
	if n <= h {
		aJ = 0
		goto D
	}
	f = n - h
	c = y + h
	goto H
e:
	d = c
	e = f
	g = base.B2i32(f != aj)
	goto a
I:
	i = c
	j = f
	goto b
L:
	P = B
	goto M
N:
	Q = P - c + 1
	goto O
z:
	bz = m.G1
	if bz == 2 {
		goto P
	}
	D = J
	U = C
	E = R
Q:
	bH = m.G1
	if bH == 2 {
		goto R
	}
	V = 0
S:
	bO = m.G1
	aC = 0
	if base.B2i32(bO == aC)|base.B2i32(V == aC) != 0 {
		goto T
	}
	F = E
U:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(V == 1) != 0 {
		goto V
	}
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G1
	if b3 == 1 {
		aK = C
		aL = 0
		goto d
	}
	X = aG
	goto A
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	bF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	D = bE
	U = bF
	E = bG
	goto Q
i:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = D
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aE
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aG = 0
	goto h
R:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	V = bN
	goto S
T:
	m.StepsLeft = b - 1
	bP = Fn5976(m, D, U, E)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aE = E
		aF = 0
		goto i
	}
	F = bP
	goto U
V:
	m.StepsLeft = b - 1
	Fn5962(m, F, D)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bS = m.G1
	if bS == aD {
		aE = F
		aF = aD
		goto i
	}
	goto W
X:
	aG = F
	goto h
B:
	m.StepsLeft = b - 1
	b5 = Fn4555(m, H, X)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b6 = m.G1
	if b6 == aH {
		aK = X
		aL = aH
		goto d
	}
	aI = b5
	goto C
p:
	m.StepsLeft = b
	return aN
}
func Fn1114(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17280060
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
	Fn2371(m, z, h)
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
	Fn2372(m, d, U)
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
	bW = Fn1128(m, c, e)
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
	cq = *(*int32)(unsafe.Add(a, _consts[24]))
	cr = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = cr
	ac = cq
	goto aw
ax:
	m.StepsLeft = b - 1
	ct = Fn5881(m, ab, I, aa, ac)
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
	cY = Fn1919(m, N)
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
	c1 = Fn1948(m, ad, af)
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
	Fn2345(m, aj, 16794769, 0)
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
func Fn1346(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, n, aE, aF, aG, aH, c, U, V, o, aI int32
	var aJ, aK, aL, aM, aN, aO, h, aP, aQ, F, aR, aS, W, G, X, aT int32
	var aU, Y, p, i, aV, Z, aW, aa, q, aX, aY, aZ, a0, a1, H, a2 int32
	var a3, a4, r, I, ab, a5, a6, a7, a8, a9, ba, bb, ac, bc, bd, J int32
	var be, ad, ae, bf, bg, af, bh, bi, bj, bk, bl, bm, bn, K, bo, bp int32
	var bq, ag, br, L, bs, e, bt, ah, j, s, bu, ai, bv, bw, t, bx int32
	var N, by, u, v, O, bz, aj, bA, bB, w, ak, bC, bD, al, bE, am int32
	var an, ao, k, P, x, bF, bG, bH, y, bI, ap, bJ, bK, bL, bM, bN int32
	var aq, bO, bP, f, g, bQ, bR, bS, bT, bU, bV, bW, ar, bX, as, bY int32
	var bZ, at, b0, b1, b2, b3, b4, b5, b6, b7, au, b8, b9, ca, cb, d int32
	var Q, R, cc, S, cd, av, T, aw, ce, cf, ax, cg, ch, ci, cj, ay int32
	var z, ck, A, B, C, D, cl, cm, cn, co, cp, cq, E, cr, cs, ct int32
	_ = ch
	l = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	c = l0
	U = l
	V = l
	o = l
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	h = l
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	F = U
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	p = F
	i = V
n:
	aV = m.G1
	if i != 0 {
		goto o
	}
	Z = 1
p:
	if Z != 0 {
		goto q
	}
	e = p
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	j = i
	s = o
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	u = e
	v = j
	O = s
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	an = u
	ao = v
z:
	k = an
	P = ao
	x = O
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	y = P
C:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	d = k
	Q = y
	R = x
d:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	ax = Q
G:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	cj = m.G1
	if cj != 0 {
		goto J
	}
	ay = 2
K:
	z = ay
c:
	ck = m.G1
	if ck == 0 {
		goto L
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
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aE
	U = aH
	V = aF
	o = aG
	goto h
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = D
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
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
	h = aO
	goto j
k:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = aQ & 20
	goto l
m:
	if F == 0 {
		goto M
	}
N:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = Y
	i = base.B2i32(Y != 2)
	goto n
M:
	aS = m.G0
	W = 16
	G = aS - W
	m.G0 = G
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = X
	aT = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	aU = Fn6941(m, aT)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + W
	if aU != 0 {
		z = 2
		goto c
	}
	goto N
o:
	Z = aV
	goto p
q:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(h == aa) != 0 {
		goto O
	}
	L = p
P:
	bs = m.G1
	if bs == 0 {
		d = L
		Q = i
		R = o
		goto d
	}
	e = L
	goto r
O:
	q = 0
	aX = m.G1
	if aX == 2 {
		goto Q
	}
	r = q
	I = q
	ab = q
R:
	a5 = m.G1
	if a5 == 2 {
		goto S
	}
	ac = q
T:
	bc = m.G1
	if bc == 0 {
		goto U
	}
	J = ab
V:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(ac == ad) != 0 {
		goto W
	}
	af = r
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	if br == 1 {
		A = p
		B = i
		C = o
		D = 0
		goto b
	}
	L = ag
	goto P
Q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	r = a2
	I = a3
	ab = a4
	goto R
Z:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	ag = 0
	goto e
S:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ac = bb
	goto T
U:
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	J = bd
	goto V
W:
	ae = 0
	m.StepsLeft = b - 1
	bf = Fn5906(m, J, r, I, ae)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto Z
	}
	af = bf
	goto X
Y:
	ag = af
	goto e
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = ah
	s = base.B2i32(ah == 0)
	goto t
u:
	if s != 0 {
		k = e
		P = j
		x = s
		goto A
	}
	ai = e + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bv&32 != 0 {
		goto aa
	}
	t = ai
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = bx - j
	if N != 0 {
		goto ac
	}
ad:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = N
	v = by
	O = t
	goto v
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	t = bw
	goto ab
ac:
	base.MemoryCopy(m, t, j+t, N)
	goto ad
w:
	m.StepsLeft = b - 1
	Fn5915(m, v, u)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bA = m.G1
	if bA == aj {
		A = u
		B = v
		C = O
		D = aj
		goto b
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = w + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bC&32 != 0 {
		goto ae
	}
	al = ak
af:
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = al + bE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = w
	ao = am
	goto z
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bD
	goto af
B:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bG&32 != 0 {
		d = k
		Q = P
		R = x
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, _consts[11]))
	y = bH
	goto C
D:
	ap = 0
	bJ = m.G1
	if bJ == 2 {
		goto ag
	}
	f = k
	g = y
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	ar = ap
aj:
	bX = m.G1
	if bX != 0 {
		goto ak
	}
	as = base.B2i32(f == 0)
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
an:
	bZ = m.G1
	at = 0
	if base.B2i32(bZ == at)|base.B2i32(ar == at) != 0 {
		goto ao
	}
a:
	b1 = m.G1
	if b1 == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cb = m.G1
	if cb == 1 {
		A = k
		B = y
		C = x
		D = 2
		goto b
	}
	goto E
ag:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	bP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	f = bO
	g = bP
	goto ah
ap:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(au))) = f
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	goto f
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = bW
	goto aj
ak:
	as = ap
	goto al
am:
	if as != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	if g == 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2819(m, f, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ap
	}
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -33
	if S&16 != 0 {
		z = d
		goto c
	}
	cd = m.G0
	av = 16
	T = cd - av
	m.G0 = T
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aw
	ce = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	cf = Fn6941(m, ce)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + av
	if base.B2i32(cf != 0) == 0 {
		z = d
		goto c
	}
	ax = S
	goto G
H:
	m.StepsLeft = b - 1
	ch = Fn7129(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		A = d
		B = ax
		C = R
		D = 3
		goto b
	}
	goto I
J:
	ay = d
	goto K
L:
	m.StepsLeft = b
	return z
}
func Fn1396(m *base.Module, l0 int32) int32 {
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
	Fn1397(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16976656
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
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = at
	bq = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	br = Fn6941(m, bq)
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
	K = 906
	L = d
	N = 907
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
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aA
	P = aA
	Q = O
	goto ab
ac:
	m.StepsLeft = b - 1
	bQ = Fn2501(m, P, K, L, N, u)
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
	Fn1356(m, c, d, 8)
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
	cv = Fn1346(m, e)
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
	cz = *(*int32)(unsafe.Add(a, _consts[26]))
	x = cz
	y = cy
	goto ar
as:
	Z = 1
	m.StepsLeft = b - 1
	cB = Fn6978(m, y, x, Z, p)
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
	cF = *(*int32)(unsafe.Add(a, _consts[27]))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+80))
	z = cG
	A = cF
	goto av
aw:
	m.StepsLeft = b - 1
	cI = Fn7087(m, z, A)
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
	cL = *(*int32)(unsafe.Add(a, _consts[27]))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ab = cM
	ac = cL
	goto az
aA:
	aR = 0
	m.StepsLeft = b - 1
	cO = Fn6978(m, ab, ac, aR, aR)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[28]))
	G = c3
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16798448, 0)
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
	Fn2365(m, 16883477, r)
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
	dt = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	ah = dt
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2494(m, ah, q)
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
func Fn1416(m *base.Module, l0 int32, l1 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, _consts[29]))
	e = F
	j = aw
	t = 0
	goto i
j:
	m.StepsLeft = b - 1
	ay = Fn1414(m, j, h)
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
	Fn2819(m, c, l)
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
func Fn1509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aT = Fn1431(m, c)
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
	Fn5918(m, c)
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
	bn = Fn4254(m, q)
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
	br = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bt = Fn1440(m, n, H, F, G)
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
	Fn6954(m, I, 0, ao)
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
	Fn2345(m, Z, 16849022, 0)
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
	Fn5918(m, c)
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
	Fn2455(m, c)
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
func Fn1672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH, aI, e, i, ab int32
	var ac, K, L, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, ad, t, p int32
	var aS, ae, af, ag, aT, u, N, q, j, aU, ah, O, aV, aW, c, aX int32
	var P, ai, aY, Q, v, aj, d, ak, w, x, aZ, a0, al, am, an, R int32
	var S, a1, ao, a2, a3, a4, a5, a6, y, a7, a8, a9, ba, T, U, V int32
	var ap, bb, bc, bd, be, bf, bg, bh, W, bi, bj, k, z, A, f, bk int32
	var aq, bl, bm, bn, bo, X, bp, Y, bq, br, ar, bs, as, at, bt, bu int32
	var bv, bw, bx, by, B, bz, bA, bB, au, av, bC, Z, bD, g, C, r int32
	var s, bE, D, bF, bG, bH, bI, aa, bJ, bK, bL, aw, ax, bM, E, F int32
	var G, H, I, J, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV int32
	n = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	e = l0
	i = l1
	ab = n
	ac = n
	K = n
	L = n
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	o = n
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	t = ab
	p = ac
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	u = i
	N = t
	q = K
	j = L
m:
	aU = m.G1
	ah = 0
	if base.B2i32(aU == ah)|base.B2i32(o == ah) != 0 {
		goto n
	}
	c = u
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	d = c
	ak = N
	w = q
	x = j
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	S = ak
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	Z = d
u:
	bD = m.G1
	if bD == 0 {
		ax = Z
		goto v
	}
	g = Z
	C = S
	r = w
	s = x
b:
	bE = m.G1
	if bE != 0 {
		goto w
	}
	D = p + 12
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	aa = e
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 3) != 0 {
		goto C
	}
	aw = g
D:
	ax = aw
v:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aD
	i = aI
	ab = aE
	ac = aF
	K = aG
	L = aH
	goto g
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	m.StepsLeft = b
	return 0
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto i
j:
	aR = m.G0
	ad = aR - 16
	m.G0 = ad
	t = base.B2i32(i&1 == 0)
	p = ad
	goto k
l:
	if t != 0 {
		d = i
		ak = t
		w = K
		x = L
		goto q
	}
	ae = i >> 1
	af = i >> 31
	ag = ae ^ af
	aT = *(*int32)(unsafe.Add(a, _consts[30]))
	u = aT
	N = ag
	q = ag - af
	j = ae
	goto m
n:
	O = 1
	m.StepsLeft = b - 1
	aV = Fn1604(m, u, O, O)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == O {
		E = e
		F = u
		G = N
		H = q
		I = j
		J = 0
		goto a
	}
	c = aV
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&16384 != 0 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = q
	Q = P
	v = 1
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v
	if 0 <= j {
		g = c
		C = Q
		r = v
		s = j
		goto b
	}
	aj = Q & -8193
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	g = c
	C = aj
	r = v
	s = j
	goto b
F:
	ai = P&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	Q = ai
	v = q
	goto G
r:
	a0 = base.B2i32(d == 0)
	if d == 0 {
		R = a0
		goto c
	}
	al = d & 2
	if al != 0 {
		R = al
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = base.B2i32(am&31 == 10)
	if am&31 == 10 {
		g = d
		C = an
		r = w
		s = x
		goto b
	}
	R = an
c:
	S = R
	goto s
t:
	ao = 0
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	T = e
	U = d
	V = 37
	ap = ao
I:
	bb = m.G1
	if bb == 2 {
		goto J
	}
	W = ao
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	z = T
	A = U
	f = ap
M:
	bk = m.G1
	aq = 0
	if base.B2i32(bk == aq)|base.B2i32(W == aq) != 0 {
		goto N
	}
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	X = z
Q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(W == 1) != 0 {
		goto R
	}
	ar = A
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	bC = m.G1
	if bC == av {
		E = e
		F = d
		G = S
		H = w
		I = x
		J = av
		goto a
	}
	Z = au
	goto u
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+12))
	T = a7
	U = a8
	V = a9
	ap = ba
	goto I
e:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = at
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	au = 0
	goto d
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	W = bh
	goto K
L:
	bj = m.G0
	k = bj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	z = k + 12
	A = k + 8
	f = k
	goto M
N:
	m.StepsLeft = b - 1
	Fn4236(m, z, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		as = z
		at = 0
		goto e
	}
	goto O
P:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = bo
	goto Q
R:
	Y = 1
	m.StepsLeft = b - 1
	bq = Fn6978(m, X, V, Y, f)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == Y {
		as = X
		at = Y
		goto e
	}
	ar = bq
	goto S
T:
	m.G0 = f + 16
	au = ar
	goto d
w:
	D = C
	goto x
y:
	m.StepsLeft = b - 1
	Fn1670(m, e, g, 0, D)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		E = e
		F = g
		G = D
		H = r
		I = s
		J = 2
		goto a
	}
	goto z
A:
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aa = bI
	goto B
C:
	m.StepsLeft = b - 1
	bK = Fn1619(m, aa)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		E = aa
		F = g
		G = D
		H = r
		I = s
		J = 3
		goto a
	}
	aw = bK
	goto D
E:
	m.G0 = p + 16
	m.StepsLeft = b
	return ax
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ah, ai, aj, ak, al, am, an, t, ao, u, v, w, d, i, j int32
	var x, y, z, e, c, A, B, C, k, D, E, F, G, f, l, H int32
	var I, ap, J, n, aq, ar, as, at, au, K, av, aw, L, N, ax, ay int32
	var az, aA, aB, aC, aD, O, aE, aF, o, P, p, q, aG, Q, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, R, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, r, S, T, U, a0, V, a1, W, X, a2, Y, a3, Z, g int64
	var aa, a4, ab, ac, a5, ad, h, ae, a6, af, ag int64
	s = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	t = s
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
j:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(t == J) != 0 {
		goto k
	}
b:
	m.StepsLeft = b
	return
l:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	t = an
	goto h
i:
	if l3 != 1 {
		goto c
	}
	if l5 != 1 {
		goto c
	}
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY * aZ
	if l1 == 2 {
		goto b
	}
	u = l1<<2 - 8
	if u == 0 {
		goto b
	}
	base.MemoryFill(m, l0+8, int32(0), u)
	m.StepsLeft = b
	return
c:
	if l1 == 0 {
		goto d
	}
	v = l1 << 2
	if v == 0 {
		goto d
	}
	base.MemoryFill(m, l0, int32(0), v)
d:
	if l3 != 0 {
		goto m
	}
n:
	goto j
m:
	w = 1
	d = s
	i = l5<<2 + l0
	j = l0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = d << 2
	y = *(*int32)(unsafe.Add(a, uint32(x+l2)))
	if y == 0 {
		goto a
	}
	r = base.I64_extend_i32_u(y)
	z = 0
	S = 0
	switch l5 {
	case 0:
		goto a
	case 1:
		aa = S
		D = z
		goto p
	default:
	}
	T = S
	e = l4
	c = j
	A = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 0
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	V = a0*r + T
	if V != U {
		goto r
	}
	X = U
s:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(e+4))))
	Y = X + r*a2
	if Y == 0 {
		goto t
	}
	B = c + 4
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	Z = a3 + Y
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(Z)
	g = int64(uint64(Z) >> 32)
u:
	C = 8
	k = A + 2
	if l5&-2 != k {
		T = g
		e = e + C
		c = c + C
		A = k
		goto q
	}
	if l5&w == 0 {
		h = g
		goto e
	}
	aa = g
	D = k
p:
	E = D << 2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(E+l4))))
	ab = r*a4 + aa
	ac = 0
	if ab == ac {
		h = ac
		goto e
	}
	F = l0 + x + E
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	ad = ab + a5
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(ad)
	h = int64(uint64(ad) >> 32)
e:
	G = l1 - d
	if uint32(G) <= uint32(l5) {
		goto a
	}
	if h == 0 {
		goto a
	}
	ae = h
	f = i
	l = l5 + w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	af = a6 + ae
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(af)
	if uint32(G) <= uint32(l) {
		goto a
	}
	ag = int64(uint64(af) >> 32)
	if ag != 0 {
		ae = ag
		f = f + 4
		l = l + 1
		goto v
	}
a:
	H = 4
	I = d + 1
	if I != l3 {
		d = I
		i = i + H
		j = j + H
		goto o
	}
	goto n
r:
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	W = a1 + V
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(W)
	X = int64(uint64(W) >> 32)
	goto s
t:
	g = 0
	goto u
k:
	n = 0
	aq = m.G1
	if aq == 2 {
		goto w
	}
	L = n
	N = n
x:
	ax = m.G1
	if ax == 2 {
		goto y
	}
	O = n
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	p = L
	q = N
B:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(O == Q) != 0 {
		goto C
	}
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
f:
	aS = m.G1
	if aS == 1 {
		goto l
	}
	goto b
w:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aw
	N = av
	goto x
F:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	goto f
y:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	O = aD
	goto z
A:
	aF = m.G0
	o = aF - 16
	m.G0 = o
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	p = P
	q = o
	goto B
C:
	m.StepsLeft = b - 1
	Fn6440(m, p)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto F
	}
	goto D
E:
	m.G0 = q + 16
	goto f
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, Q, R, S, T, r, U, V, W, d, b, l, X, Y, Z, aa int32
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
	b = l1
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
	b = V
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
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = c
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
	switch b {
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
	if b&3 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&31 != 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af&31 != 2 {
		goto a
	}
	y = 8194
	if x&y != y {
		goto m
	}
	s = b + 56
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
	m.StepsLeft = c - 1
	Fn1749(m, b, d)
	a = m.M
	c = m.StepsLeft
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
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
	if b == 0 {
		i = g
		goto c
	}
	if b&3 == 0 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[31]))
	o = aE
	p = G
	goto N
O:
	if o == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	if aG == 0 {
		u = o
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	q = H
	goto P
U:
	u = 18637072
	goto e
Q:
	m.StepsLeft = c - 1
	aI = Fn7216(m, q)
	a = m.M
	c = m.StepsLeft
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
	m.StepsLeft = c - 1
	aZ = Fn1743(m, d, e)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = e
		k = 2
		goto b
	}
	O = aZ
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b
	if b == 0 {
		i = h
		goto c
	}
	if b&3 != 0 {
		i = h
		goto c
	}
	goto z
B:
	m.StepsLeft = c - 1
	Fn2819(m, d, b)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = v
		k = 3
		goto b
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn1755(m, d)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		j = i
		k = 4
		goto b
	}
	goto E
F:
	m.StepsLeft = c
	return b
}
func Fn1796(m *base.Module, l0 int32, l1 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aX = Fn2800(m, G)
	a = m.M
	b = m.StepsLeft
	q = aX
I:
	r = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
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
	F = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[14]))
	if aW == 0 {
		goto J
	}
	goto H
r:
	m.StepsLeft = b - 1
	a9 = Fn1428(m, t, c)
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
	Fn1796(m, K, d)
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
func Fn1924(m *base.Module, l0 int32) int32 {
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
	aV = Fn4447(m, e, 5, 16845851, 3377)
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
	ba = Fn1919(m, c)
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
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	if bd <= ac {
		u = 0
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[35])))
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
	bB = Fn5968(m, w, I)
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
	bQ = Fn1920(m, g)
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
	Fn2345(m, x, 16939880, 0)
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
	Fn2345(m, O, 16936372, 0)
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
func Fn2011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bf, bg, bh, bi, bj, t, bk, bl, bm, bn, bo, c, e, z, ay int32
	var az, bp, bq, br, bs, bt, bu, bv, f, bw, aA, A, B, bx, by, aB int32
	var bz, aC, T, aD, bA, bB, C, U, bC, bD, V, aE, bE, aF, bF, bG int32
	var D, aG, aH, bH, aI, W, E, bI, aJ, X, bJ, bK, bL, bM, bN, k int32
	var bO, bP, bQ, bR, bS, bT, F, Y, Z, aa, ab, aK, bU, bV, bW, bX int32
	var bY, bZ, b0, aL, b1, b2, ac, b3, aM, b4, b5, aN, b6, b7, b8, b9 int32
	var ca, cb, cc, l, cd, ce, cf, aO, cg, ad, ch, ae, G, d, ci, H int32
	var cj, ck, cl, cm, cn, I, co, cp, cq, cr, af, ag, ah, ai, cs, ct int32
	var cu, cv, cw, cx, cy, cz, aP, aQ, cA, cB, u, cC, cD, cE, cF, cG int32
	var cH, cI, J, cJ, cK, cL, aR, aS, cM, g, cN, n, cO, cP, cQ, aj int32
	var aT, cR, v, cS, aU, ak, cT, cU, cV, cW, cX, h, cY, cZ, c0, c1 int32
	var c2, c3, c4, al, am, an, K, aV, L, N, c5, c6, c7, c8, c9, da int32
	var db, ao, dc, dd, i, aW, ap, w, de, aX, aY, df, dg, x, dh, di int32
	var aZ, aq, ar, dj, dk, a0, dl, dm, a1, a2, a3, a4, dn, do, dp, dq int32
	var dr, ds, j, dt, du, dv, dw, dx, dy, dz, O, dA, a5, dB, as, dC int32
	var dD, dE, dF, dG, P, dH, dI, dJ, dK, Q, at, au, av, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, a6, a7, dT, dU, a8, dV, dW, dX, dY, dZ, d0 int32
	var d1, R, d2, d3, d4, a9, d5, ba, aw, d6, ax, bb, bc, bd, d7, be int32
	var d8, d9, o, p, q, r, s, ea, eb, ec, ed, ee, ef, y, eg, eh int32
	var ei int32
	_ = dk
	S = 0
	bf = m.G1
	if bf == 2 {
		goto g
	}
	c = l0
	e = l1
	z = l2
	ay = S
	az = S
h:
	bp = m.G1
	if bp == 2 {
		goto i
	}
	f = S
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	A = ay
	B = az
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	C = A
	U = B
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	W = C
	E = U
p:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(f == aJ) != 0 {
		goto q
	}
	ad = c
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	ae = ad
	G = W
	d = E
t:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	g = ae
v:
	cN = m.G1
	if cN != 0 {
		goto w
	}
	n = 2
x:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	aj = G
z:
	if aj != 0 {
		goto A
	}
	aT = 1295
B:
	cR = m.G1
	if cR != 0 {
		goto C
	}
	v = aT
D:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	O = g
H:
	dA = m.G1
	if O != 0 {
		goto I
	}
	a5 = 1
J:
	if a5 != 0 {
		goto K
	}
	aw = n
L:
	d6 = m.G1
	if d6 == 0 {
		goto M
	}
	ax = O
	bb = aw
	bc = v
	bd = d
N:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bk
	e = bo
	z = bl
	ay = bn
	az = bm
	goto h
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = s
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	m.StepsLeft = b
	return 0
i:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	f = bv
	goto j
k:
	aA = 2
	A = base.B2i32(uint32(aA) <= uint32(c))
	B = aA
	goto l
m:
	if A != 0 {
		ax = c
		bb = e
		bc = A
		bd = B
		goto N
	}
	if c != 0 {
		goto R
	}
	aB = B
S:
	bz = m.G0
	aC = 16
	T = bz - aC
	m.G0 = T
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bB = Fn6941(m, bA)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + aC
	C = base.B2i32(bB != 0)
	U = aB
	goto n
R:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = by
	goto S
o:
	if C != 0 {
		ae = c
		G = C
		d = U
		goto t
	}
	bD = m.G0
	V = bD - 16
	m.G0 = V
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aE
	bE = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	aF = Fn6958(m, bE)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto T
	}
	D = 0
U:
	m.G0 = V + 16
	aG = 0
	aH = base.B2i32(D&1 == aG)
	if aH == aG {
		goto V
	}
	m.StepsLeft = b - 1
	bH = Fn6298(m, D)
	a = m.M
	b = m.StepsLeft
	aI = bH
W:
	W = aH
	E = aI
	goto p
T:
	bF = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+32)))
	D = bG
	goto U
V:
	aI = D<<8 | 14
	goto W
q:
	X = 0
	bJ = m.G1
	if bJ == 2 {
		goto X
	}
	F = z
	Y = E
	Z = c
	aa = e
	ab = X
	aK = X
Y:
	bU = m.G1
	if bU == 2 {
		goto Z
	}
	aL = X
aa:
	b1 = m.G1
	if b1 == 0 {
		goto ab
	}
	ac = aK
ac:
	b3 = m.G1
	aM = 0
	if base.B2i32(b3 == aM)|base.B2i32(aL == aM) != 0 {
		goto ad
	}
	aN = F
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cg = m.G1
	if cg == 1 {
		o = c
		p = e
		q = W
		r = E
		s = 0
		goto a
	}
	ad = aO
	goto r
X:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	F = bO
	Y = bP
	Z = bQ
	aa = bR
	ab = bS
	aK = bT
	goto Y
ag:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ac
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aO = 0
	goto b
Z:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aL = b0
	goto aa
ab:
	m.StepsLeft = b - 1
	b2 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ac = b2
	goto ac
ad:
	m.StepsLeft = b - 1
	b4 = Fn2194(m, F, Y, Z, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ag
	}
	aN = b4
	goto ae
af:
	aO = aN
	goto b
s:
	m.StepsLeft = b
	return ad
u:
	H = 0
	cj = m.G1
	if cj == 2 {
		goto ah
	}
	af = 10
	ag = H
	ah = H
	ai = H
ai:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	aP = H
ak:
	if base.B2i32(cs == 0)|base.B2i32(aP == 0) != 0 {
		goto al
	}
	u = ai
am:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = 1
	cM = m.G1
	if cM == aS {
		o = ae
		p = e
		q = G
		r = d
		s = aS
		goto a
	}
	g = aR
	goto v
ah:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(I)+12))
	af = co
	ag = cp
	ah = cq
	ai = cr
	goto ai
ao:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aQ
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aR = 0
	goto c
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aP = cz
	goto ak
al:
	aQ = 0
	m.StepsLeft = b - 1
	cA = Fn2815(m, aQ, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ao
	}
	u = cA
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ah
	*(*int32)(unsafe.Add(a, uint32(u+8))) = ag
	*(*int32)(unsafe.Add(a, uint32(u+4))) = af
	aR = u
	goto c
w:
	n = e
	goto x
y:
	m.StepsLeft = b - 1
	cP = Fn4780(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		o = g
		p = n
		q = G
		r = d
		s = 2
		goto a
	}
	aj = cP
	goto z
A:
	aT = 1294
	goto B
C:
	v = aj
	goto D
E:
	aU = 2
	ak = 0
	cT = m.G1
	if cT == aU {
		goto ap
	}
	al = z
	am = v
	an = g
	K = aU
	aV = ak
	L = ak
	N = 3169
aq:
	c5 = m.G1
	if c5 == 2 {
		goto ar
	}
	ao = ak
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	ap = al
	w = aV
au:
	de = m.G1
	aX = 0
	if base.B2i32(de == aX)|base.B2i32(ao == aX) != 0 {
		goto av
	}
	x = L
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	aq = ap
	ar = N
ay:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(ao == 1) != 0 {
		goto az
	}
aA:
	dm = m.G1
	if dm == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dw = m.G1
	if dw == 1 {
		o = g
		p = n
		q = v
		r = d
		s = 3
		goto a
	}
	goto F
ap:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 28
	cX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	al = cY
	am = c1
	an = c2
	K = c3
	aV = c4
	L = c0
	N = cZ
	goto aq
e:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a4
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 28
	goto d
ar:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ao = db
	goto as
at:
	dd = m.G0
	i = dd - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	aW = K & 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aW
	ap = aW
	w = i
	goto au
av:
	aY = 0
	m.StepsLeft = b - 1
	df = Fn4766(m, am, an, aY, -1)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		a1 = ap
		a2 = L
		a3 = N
		a4 = aY
		goto e
	}
	x = df
	goto aw
ax:
	if K&2 != 0 {
		goto aC
	}
aD:
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = aZ
	aq = w + 8
	ar = aZ
	goto ay
aC:
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = di | 262144
	goto aD
az:
	m.StepsLeft = b - 1
	dk = Fn7136(m, 4055, aq, x, ar)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dl = m.G1
	if dl == a0 {
		a1 = aq
		a2 = x
		a3 = ar
		a4 = a0
		goto e
	}
	goto aA
aB:
	m.G0 = w + 32
	goto d
G:
	dy = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if dy == 0 {
		O = base.B2i32(d == 2)
		goto H
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b
	return dz
I:
	a5 = dA
	goto J
K:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto aE
	}
	ba = n
aF:
	aw = ba
	goto L
aE:
	as = 0
	dC = m.G1
	if dC == 2 {
		goto aG
	}
	Q = d
	at = 3569
	au = as
	av = as
aH:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto aI
	}
	a6 = as
aJ:
	if base.B2i32(dL == 0)|base.B2i32(a6 == 0) != 0 {
		goto aK
	}
	a8 = Q
aL:
	dV = m.G1
	if dV == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d5 = m.G1
	if d5 == 1 {
		o = O
		p = n
		q = v
		r = d
		s = 4
		goto a
	}
	ba = a9
	goto aF
aG:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(P)))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = dH
	at = dI
	au = dJ
	av = dK
	goto aH
aN:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	a9 = 0
	goto f
aI:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a6 = dS
	goto aJ
aK:
	a7 = 1
	m.StepsLeft = b - 1
	dT = Fn7002(m, Q, at, au, av, a7)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == a7 {
		goto aN
	}
	a8 = dT
	goto aL
aM:
	a9 = a8
	goto f
M:
	m.StepsLeft = b
	return aw
O:
	be = 1
	m.StepsLeft = b - 1
	Fn6954(m, ax, 0, be)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == be {
		o = ax
		p = bb
		q = bc
		r = bd
		s = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, bP, bQ, bR, bS, w, bT, bU, bV, bW, bX, aO, f, c, x, aP int32
	var bY, bZ, b0, b1, b2, b3, b4, g, b5, b6, aQ, G, j, b7, b8, b9 int32
	var aR, ad, ca, cb, cc, cd, ce, H, cf, cg, ch, ci, h, I, aS, ae int32
	var cj, ck, cl, cm, cn, co, cp, af, cq, cr, J, cs, aT, ct, cu, d int32
	var cv, ag, cw, cx, aU, cy, cz, aV, cA, aW, aX, aY, cB, cC, cD, cE int32
	var cF, cG, K, cH, cI, cJ, ah, cK, aZ, L, cL, cM, N, O, cN, cO int32
	var cP, cQ, cR, cS, P, cT, cU, cV, cW, Q, ai, aj, ak, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, a0, a1, c5, c6, a2, c7, c8, c9, da, db, dc int32
	var dd, R, de, df, dg, a3, a4, dh, al, di, dj, a5, a6, a7, am, a8 int32
	var dk, dl, dm, i, k, l, dn, a9, do, n, dp, dq, dr, ds, dt, S int32
	var du, dv, dw, dx, an, ba, bb, bc, dy, dz, dA, dB, dC, dD, dE, ao int32
	var dF, dG, bd, T, ap, dH, be, bf, bg, o, p, bh, aq, U, bi, dI int32
	var bj, dJ, ar, bk, V, y, as, at, z, A, au, av, dK, bl, bm, dL int32
	var dM, W, bn, dN, aw, dO, X, ax, dP, dQ, bo, dR, bp, bq, br, dS int32
	var dT, dU, dV, dW, dX, Y, dY, dZ, d0, bs, d1, ay, d2, az, d3, bt int32
	var d4, B, bu, d5, d6, d7, aA, d8, aB, d9, e, ea, eb, ec, ed, ee int32
	var C, ef, eg, eh, ei, ej, aC, aD, bv, bw, bx, ek, el, em, en, eo int32
	var ep, eq, aE, er, es, by, aF, aG, et, bz, bA, bB, bC, q, aH, aI int32
	var aJ, bD, eu, bE, ev, aK, bF, Z, aL, aM, D, aN, ew, bG, bH, ex int32
	var ey, aa, ez, ab, eA, bI, eB, bJ, eC, bK, bL, eD, eE, eF, eG, eH int32
	var eI, E, eJ, eK, eL, bM, eM, bN, ac, eN, eO, eP, eQ, r, s, t int32
	var u, v, eR, eS, eT, eU, eV, eW, F, eX, eY, eZ int32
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
	G = aO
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
	aZ = G
x:
	L = aZ
f:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	N = L
	O = x
z:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	al = N
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	am = al
	a8 = O
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	i = am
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
	ac = bN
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
	F = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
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
	G = 2
	j = aQ
	goto t
u:
	switch c {
	case 0:
		L = G
		goto f
	case 1:
		goto U
	default:
	}
	goto v
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	L = b8
	goto f
w:
	ad = 0
	ca = m.G1
	if ca == 2 {
		goto V
	}
	h = c
	I = x
	aS = ad
	ae = ad
W:
	cj = m.G1
	if cj == 2 {
		goto X
	}
	af = ad
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	J = aS
aa:
	cs = m.G1
	aT = 0
	if base.B2i32(cs == aT)|base.B2i32(af == aT) != 0 {
		goto ab
	}
	d = J
ac:
	cv = m.G1
	if cv != 0 {
		goto ad
	}
	ag = base.B2i32(h <= 0)
ae:
	cw = m.G1
	if cw == 0 {
		goto af
	}
ag:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(af == 1) != 0 {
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
		r = G
		s = f
		t = c
		u = x
		v = 0
		goto a
	}
	aZ = ah
	goto x
V:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = cf
	I = ci
	aS = cg
	ae = ch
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
	K = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aX
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	ah = 0
	goto e
X:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	af = cp
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, _consts[29]))
	J = cr
	goto aa
ab:
	m.StepsLeft = b - 1
	ct = Fn1414(m, J, h)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aW = J
		aX = ae
		aY = 0
		goto i
	}
	d = ct
	goto ac
ad:
	ag = ae
	goto ae
af:
	if ag != 0 {
		goto d
	}
	if I == 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1418(m, d, 0, h, I, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cy = m.G1
	if cy == aU {
		aW = d
		aX = ag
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
	ah = d
	goto e
ak:
	ah = d
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	cM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	N = cM
	O = j + 12
	goto z
A:
	cO = m.G1
	if cO == 2 {
		goto al
	}
	Q = N
	ai = 141
	aj = 1
	ak = O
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
	a2 = Q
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
		r = N
		s = f
		t = c
		u = O
		v = a4
		goto a
	}
	al = a3
	goto B
al:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cT
	ai = cU
	aj = cV
	ak = cW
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
	R = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ak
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
	c5 = Fn7002(m, Q, ai, aj, ak, a1)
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
	am = a7 ^ base.B2i32(al&a5 != a6)
	a8 = a7
	goto D
E:
	if am != 0 {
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
		ac = ay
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
	an = i
	ba = n
	bb = n
	bc = n
aw:
	dy = m.G1
	if dy == 2 {
		goto ax
	}
	ao = n
ay:
	dF = m.G1
	if dF == 0 {
		goto az
	}
	o = an
	p = ba
	bh = n
	aq = bb
	U = bc
	bi = n
aA:
	dI = m.G1
	if dI == 0 {
		goto aB
	}
	au = o
	av = p
aC:
	dK = m.G1
	bl = 0
	if base.B2i32(dK == bl)|base.B2i32(ao == bl) != 0 {
		goto aD
	}
aE:
	dM = m.G1
	if dM == 0 {
		goto aF
	}
	W = au
	bn = av
aG:
	dN = m.G1
	if dN != 0 {
		goto aH
	}
	aw = U + 12
aI:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ao == 1) != 0 {
		goto aJ
	}
	bo = W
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
	S = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+12))
	an = du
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
	Y = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aq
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
	ao = dE
	goto ay
az:
	dG = m.G0
	bd = 16
	T = dG - bd
	m.G0 = T
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = an
	dH = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	be = *(*int32)(unsafe.Add(a, uint32(dH+bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf & 2147418113
	o = be
	p = bg
	bh = base.B2i32(bg == 858980353)
	aq = ap
	U = T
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
	V = o
	y = p
aN:
	if y == 858980353 {
		z = V
		A = y
		goto b
	}
	as = base.B2i32(y == 1145307137)
	if y == 1145307137 {
		z = V
		A = as
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if at != 0 {
		W = at
		bn = as
		goto aG
	}
	z = at
	A = as
b:
	au = z
	av = A
	goto aC
aM:
	bj = o
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	ar = dJ & -4
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bk&2 == 0 {
		bj = ar
		goto aO
	}
	V = ar
	y = bk & 2147418113
	goto aN
aD:
	bm = 0
	m.StepsLeft = b - 1
	Fn6967(m, 16832027, 2, bm)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bp = au
		bq = av
		br = bm
		goto l
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aw = bn
	goto aI
aJ:
	X = 1
	ax = 0
	m.StepsLeft = b - 1
	dP = Fn7128(m, aq, W, X, aw, ax, ax, ax, X)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == X {
		bp = W
		bq = aw
		br = X
		goto l
	}
	bo = dP
	goto aK
aL:
	m.G0 = U + 16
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
		ac = aA
		goto g
	}
	aB = aA
	goto P
aP:
	m.StepsLeft = b - 1
	d6 = Fn7129(m, i)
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
	aa = aN
a2:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(aE == 1) != 0 {
		goto a3
	}
	bJ = aa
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
	E = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aH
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
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Z = q
	aL = aI
a7:
	if aL == 858980353 {
		D = Z
		goto c
	}
	if aL == 1145307137 {
		D = Z
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if aM != 0 {
		aa = aM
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
	Z = aK
	aL = bF & 2147418113
	goto a7
aZ:
	bH = 0
	m.StepsLeft = b - 1
	Fn6967(m, 16832027, 2, bH)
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
	ab = 0
	m.StepsLeft = b - 1
	eA = Fn7128(m, aH, aa, aC, aD, ab, ab, ab, ab)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eB = m.G1
	if eB == bI {
		bK = aa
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
	eO = Fn1428(m, k, ac)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		r = i
		s = k
		t = ac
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
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if r == 17889684 {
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
	Fn2371(m, g, 17889684)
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
	aF = Fn6978(m, c, 3569, X, X)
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
	Fn2372(m, i, 16819690)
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
	Fn2345(m, L, 16819655, 0)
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
func Fn2372(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a6, a7, a8, a9, ba, p, bb, bc, bd, be, q, J, ax, ay, bf int32
	var bg, bh, bi, bj, bk, bl, K, bm, bn, az, bo, k, L, bp, aA, bq int32
	var br, bs, bt, bu, bv, bw, f, bx, by, bz, bA, bB, bC, bD, r, bE int32
	var bF, aB, aC, bG, bH, bI, bJ, bK, N, bL, bM, bN, s, g, aD, bO int32
	var bP, bQ, bR, bS, bT, bU, t, bV, bW, O, c, bX, aE, P, bY, aF int32
	var bZ, b0, u, b1, b2, b3, v, b4, b5, aG, b6, Q, b7, w, R, b8 int32
	var b9, ca, aH, cb, S, T, U, cc, cd, ce, cf, cg, ch, V, ci, cj int32
	var ck, aI, cl, W, cm, X, cn, aJ, co, cp, cq, cr, cs, Y, ct, cu int32
	var cv, x, h, aK, cw, cx, cy, cz, cA, cB, cC, y, cD, cE, Z, d int32
	var cF, aL, aa, cG, aM, cH, cI, z, cJ, cK, cL, A, cM, cN, aN, cO int32
	var ab, cP, B, ac, cQ, cR, cS, aO, cT, ad, ae, af, cU, cV, cW, cX int32
	var cY, cZ, ag, c0, c1, c2, aP, aQ, c3, ah, c4, ai, c5, aR, c6, c7 int32
	var c8, c9, da, aj, db, dc, dd, C, i, aS, de, df, dg, dh, di, dj int32
	var dk, D, dl, dm, ak, e, dn, aT, al, do, aU, dp, dq, E, dr, ds int32
	var dt, F, du, dv, aV, dw, am, dx, G, an, dy, dz, dA, aW, dB, ao int32
	var ap, aq, dC, dD, dE, dF, dG, dH, ar, dI, dJ, dK, aX, dL, as, dM int32
	var j, dN, aY, l, H, dO, aZ, at, dP, a0, a1, au, av, dQ, dR, dS int32
	var dT, dU, a2, dV, dW, dX, dY, dZ, n, d0, aw, d1, d2, a3, d3, d4 int32
	var a4, a5, d5, d6, d7, d8, d9, ea, I, eb, ec, ed int32
	o = 0
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	q = l0
	J = l1
	ax = o
	ay = o
p:
	bf = m.G1
	if bf == 2 {
		goto q
	}
	K = o
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	k = ax
	L = ay
t:
	bp = m.G1
	aA = 0
	if base.B2i32(bp == aA)|base.B2i32(K == aA) != 0 {
		goto u
	}
	aw = q
v:
	d1 = m.G1
	if d1 == 0 {
		goto w
	}
x:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(K == 1) != 0 {
		goto y
	}
z:
	d4 = m.G1
	if d4 == 0 {
		goto A
	}
	m.StepsLeft = b
	return
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	be = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bb
	J = be
	ax = bc
	ay = bd
	goto p
g:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = a5
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = L
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	m.StepsLeft = b
	return
q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	K = bl
	goto r
s:
	bn = m.G0
	az = bn - 16
	m.G0 = az
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	k = az
	L = bo
	goto t
u:
	bq = m.G1
	if bq == 2 {
		goto B
	}
	f = q
C:
	bx = m.G1
	if bx == 2 {
		goto D
	}
	r = o
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
G:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(r == aB) != 0 {
		goto H
	}
	W = f
I:
	cm = m.G1
	if cm == 0 {
		n = W
		goto a
	}
	X = W
J:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(r == 1) != 0 {
		goto K
	}
	ah = X
L:
	c4 = m.G1
	if c4 == 0 {
		n = ah
		goto a
	}
	ai = ah
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(r == 2) != 0 {
		goto N
	}
	as = ai
O:
	dM = m.G1
	if dM == 0 {
		n = as
		goto a
	}
	j = as
P:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d0 = m.G1
	if d0 == 1 {
		a4 = q
		a5 = 0
		goto g
	}
	aw = n
	goto v
B:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	f = bw
	goto C
c:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = av
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + a2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = au
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + a2
	n = 0
	goto a
D:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	r = bD
	goto E
F:
	switch f {
	case 0:
	default:
		j = f
		goto P
	case 2:
		X = f
		goto J
	case 6:
		ai = f
		goto M
	}
	goto G
H:
	aC = 0
	bG = m.G1
	if bG == 2 {
		goto R
	}
	s = 16856317
	g = 5
	aD = aC
S:
	bO = m.G1
	if bO == 2 {
		goto T
	}
	t = aC
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	c = aD
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	P = s
Y:
	bY = m.G1
	aF = 0
	if base.B2i32(bY == aF)|base.B2i32(t == aF) != 0 {
		goto Z
	}
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	u = P
h:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	v = u
ad:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(t == 1) != 0 {
		goto ae
	}
	Q = v
af:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	w = Q
	R = g
ah:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(t == 2) != 0 {
		goto ai
	}
	aH = w
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cl = m.G1
	if cl == 1 {
		au = f
		av = 0
		goto c
	}
	W = aI
	goto I
R:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = bL
	g = bN
	aD = bM
	goto S
d:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = U
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aI = 0
	goto i
T:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	t = bU
	goto U
V:
	bW = m.G0
	O = bW - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 1610612736
	c = O
	goto W
X:
	if s != 0 {
		u = s
		goto h
	}
	aE = 16976656
	if g == 0 {
		u = aE
		goto h
	}
	P = aE
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		S = P
		T = g
		U = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b2 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(b3)
	v = c + 4
	goto ad
ae:
	m.StepsLeft = b - 1
	b5 = Fn5883(m, v)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b6 = m.G1
	if b6 == aG {
		S = v
		T = g
		U = aG
		goto d
	}
	Q = b5
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	w = c + 4
	R = c + 30
	goto ah
ai:
	m.StepsLeft = b - 1
	b9 = Fn5867(m, 18654384, w, R)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		S = w
		T = R
		U = 2
		goto d
	}
	aH = b9
	goto aj
ak:
	m.G0 = c + 32
	aI = aH
	goto i
K:
	aJ = 0
	co = m.G1
	if co == 2 {
		goto al
	}
	x = 16836156
	h = 3
	aK = aJ
am:
	cw = m.G1
	if cw == 2 {
		goto an
	}
	y = aJ
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	d = aK
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	aa = x
as:
	cG = m.G1
	aM = 0
	if base.B2i32(cG == aM)|base.B2i32(y == aM) != 0 {
		goto at
	}
au:
	cI = m.G1
	if cI == 0 {
		goto av
	}
	z = aa
j:
	cJ = m.G1
	if cJ == 0 {
		goto aw
	}
	A = z
ax:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(y == 1) != 0 {
		goto ay
	}
	ab = A
az:
	cP = m.G1
	if cP == 0 {
		goto aA
	}
	B = ab
	ac = h
aB:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(y == 2) != 0 {
		goto aC
	}
	aO = B
aD:
	cT = m.G1
	if cT == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = 1
	c3 = m.G1
	if c3 == aQ {
		au = X
		av = aQ
		goto c
	}
	ah = aP
	goto L
al:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = ct
	h = cv
	aK = cu
	goto am
e:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = af
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	aP = 0
	goto k
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	y = cC
	goto ao
ap:
	cE = m.G0
	Z = cE - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 1610612736
	d = Z
	goto aq
ar:
	if x != 0 {
		z = x
		goto j
	}
	aL = 16976656
	if h == 0 {
		z = aL
		goto j
	}
	aa = aL
	goto as
at:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		ad = aa
		ae = h
		af = 0
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	cK = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cK
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(cL)
	A = d + 4
	goto ax
ay:
	m.StepsLeft = b - 1
	cN = Fn5883(m, A)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cO = m.G1
	if cO == aN {
		ad = A
		ae = h
		af = aN
		goto e
	}
	ab = cN
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	B = d + 4
	ac = d + 30
	goto aB
aC:
	m.StepsLeft = b - 1
	cR = Fn5867(m, 18654384, B, ac)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ad = B
		ae = ac
		af = 2
		goto e
	}
	aO = cR
	goto aD
aE:
	m.G0 = d + 32
	aP = aO
	goto k
N:
	aR = 0
	c6 = m.G1
	if c6 == 2 {
		goto aF
	}
	C = 16850792
	i = 4
	aS = aR
aG:
	de = m.G1
	if de == 2 {
		goto aH
	}
	D = aR
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	e = aS
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	al = C
aM:
	do = m.G1
	aU = 0
	if base.B2i32(do == aU)|base.B2i32(D == aU) != 0 {
		goto aN
	}
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
	E = al
l:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	F = E
aR:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(D == 1) != 0 {
		goto aS
	}
	am = F
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	G = am
	an = i
aV:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(D == 2) != 0 {
		goto aW
	}
	aW = G
aX:
	dB = m.G1
	if dB == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dL = m.G1
	if dL == 1 {
		au = ai
		av = 2
		goto c
	}
	as = aX
	goto O
aF:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	dc = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	C = db
	i = dd
	aS = dc
	goto aG
f:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aq
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = e
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	aX = 0
	goto m
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	D = dk
	goto aI
aJ:
	dm = m.G0
	ak = dm - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 1610612736
	e = ak
	goto aK
aL:
	if C != 0 {
		E = C
		goto l
	}
	aT = 16976656
	if i == 0 {
		E = aT
		goto l
	}
	al = aT
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ao = al
		ap = i
		aq = 0
		goto f
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	ds = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ds
	dt = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+30)) = uint16(dt)
	F = e + 4
	goto aR
aS:
	m.StepsLeft = b - 1
	dv = Fn5883(m, F)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dw = m.G1
	if dw == aV {
		ao = F
		ap = i
		aq = aV
		goto f
	}
	am = dv
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am
	G = e + 4
	an = e + 30
	goto aV
aW:
	m.StepsLeft = b - 1
	dz = Fn5867(m, 18654384, G, an)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		ao = G
		ap = an
		aq = 2
		goto f
	}
	aW = dz
	goto aX
aY:
	m.G0 = e + 32
	aX = aW
	goto m
Q:
	if j == 0 {
		goto n
	}
	if j&3 != 0 {
		goto n
	}
	l = j + 4
b:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H == 0 {
		goto aZ
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if dO&8220 != 0 {
		goto a0
	}
	a0 = H
a1:
	a1 = a0
a2:
	n = a1
	goto a
n:
	switch j {
	case 0:
		l = 18652948
		goto b
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if j&1 != 0 {
		goto a5
	}
	aY = 18654428
a6:
	l = aY
	goto b
a4:
	l = 18652944
	goto b
a3:
	l = 18652940
	goto b
a5:
	aY = 18652876
	goto a6
aZ:
	a1 = 0
	goto a2
a0:
	aZ = H
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(aZ+20)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if dP&8220 != 0 {
		aZ = at
		goto a7
	}
	a0 = at
	goto a1
w:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, L, 16933026, k)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	d3 = m.G1
	if d3 == a3 {
		a4 = aw
		a5 = a3
		goto g
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, c, d int32
	var x, ae, af, J, K, ba, bb, bc, bd, be, bf, bg, j, bh, bi, ag int32
	var y, f, bj, L, ah, bk, ai, N, aj, bl, bm, z, o, O, bn, ak int32
	var P, bo, bp, bq, br, bs, al, bt, bu, k, am, bv, bw, bx, by, bz int32
	var bA, bB, Q, bC, an, A, ao, bD, B, bE, ap, bF, bG, R, bH, p int32
	var aq, bI, bJ, S, bK, bL, ar, bM, as, bN, at, au, av, bO, bP, bQ int32
	var bR, bS, bT, aw, bU, bV, bW, T, bX, U, bY, ax, ay, az, bZ, C int32
	var aA, aB, aC, aD, aE, g, V, h, b0, b1, D, l, b2, W, b3, b4 int32
	var X, b5, b6, b7, b8, b9, ca, aF, cb, cc, E, Y, cd, ce, cf, cg int32
	var ch, ci, cj, ck, aG, aH, cl, cm, aI, cn, co, cp, cq, cr, cs, ct int32
	var aJ, cu, cv, cw, aK, cx, aL, cy, aM, q, F, cz, cA, G, cB, cC int32
	var cD, cE, cF, cG, Z, cH, cI, cJ, H, aa, I, cK, cL, cM, cN, cO int32
	var cP, cQ, ab, cR, aN, cS, cT, cU, aO, cV, cW, aP, cX, cY, cZ, c0 int32
	var c1, c2, ac, c3, c4, c5, aQ, c6, aR, aS, aT, c7, ad, aU, aV, aW int32
	var aX, c8, c9, da, r, s, t, u, v, w, db, dc, dd, de, df, dg int32
	var i, dh, di, dj int32
	_ = cU
	n = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	c = l0
	d = l1
	x = l2
	ae = n
	af = n
	J = n
	K = n
i:
	ba = m.G1
	if ba == 2 {
		goto j
	}
	j = n
k:
	bh = m.G1
	if bh == 0 {
		goto l
	}
	y = ae
	f = af
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	z = y
	o = J
	O = K
o:
	bn = m.G1
	ak = 0
	if base.B2i32(bn == ak)|base.B2i32(j == ak) != 0 {
		goto p
	}
	U = O
q:
	bY = m.G1
	if bY == 0 {
		g = z
		V = o
		h = U
		goto c
	}
	ax = z
	ay = o
	az = U
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	aC = ax
	aD = ay
	aE = az
t:
	g = aC
	V = aD
	h = aE
c:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	D = c
	l = V
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	X = D
x:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	aL = X
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	q = aL
	F = d
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	G = F
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	aR = q
F:
	aS = aR
	aT = G
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	ad = aS
	aU = aT
	aV = g
	aW = l
	aX = h
I:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	da = m.G1
	if da == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a3
	d = a9
	x = a4
	ae = a5
	af = a6
	J = a7
	K = a8
	goto i
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = w
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 28
	m.StepsLeft = b
	return 0
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	j = bg
	goto k
l:
	bi = m.G0
	ag = bi - 16
	m.G0 = ag
	y = base.B2i32(c <= 0)
	f = ag
	goto m
n:
	if y != 0 {
		ax = y
		ay = J
		az = K
		goto r
	}
	L = 2
	ah = *(*int32)(unsafe.Add(a, uint32(c<<(uint(L)%32)+d-4)))
	bk = m.G0
	ai = 16
	N = bk - ai
	m.G0 = N
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	bl = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	bm = Fn6940(m, bl)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ai
	if bm != 0 {
		z = c - 1
		o = ah
		O = L
		goto o
	}
	g = c
	V = ah
	h = L
	goto c
p:
	P = 0
	bo = m.G1
	if bo == 2 {
		goto M
	}
	k = o
	am = P
N:
	bv = m.G1
	if bv == 2 {
		goto O
	}
	Q = P
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
	A = am
	ao = P
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	B = A
T:
	bE = m.G1
	ap = 0
	if base.B2i32(bE == ap)|base.B2i32(Q == ap) != 0 {
		goto U
	}
	R = k
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	p = R
	aq = B
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	S = aq
Z:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(Q == 1) != 0 {
		goto aa
	}
	as = p
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		r = c
		s = d
		t = z
		u = o
		v = O
		w = 0
		goto a
	}
	U = T
	goto q
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	bu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	k = bt
	am = bu
	goto N
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = av
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	T = 0
	goto b
O:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Q = bB
	goto P
Q:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	A = an
	ao = an & 32768
	goto R
S:
	if ao != 0 {
		p = k
		aq = A
		goto X
	}
	B = int32(uint32(A)>>16) & 15
	goto T
U:
	m.StepsLeft = b - 1
	bF = Fn3097(m, k, B)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		at = k
		au = B
		av = 0
		goto d
	}
	R = bF
	goto V
W:
	T = R
	goto b
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(p+28)))
	S = bJ
	goto Z
aa:
	m.StepsLeft = b - 1
	bL = Fn3097(m, p, S)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bM = m.G1
	if bM == ar {
		at = p
		au = S
		av = ar
		goto d
	}
	as = bL
	goto ab
ac:
	T = as
	goto b
s:
	C = 0
	aA = 2
	aB = base.B2i32(c < C)
	if c < C {
		ad = c
		aU = d
		aV = C
		aW = aB
		aX = aA
		goto I
	}
	aC = C
	aD = aB
	aE = aA
	goto t
u:
	b1 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b1
	D = f + 12
	l = f + 8
	goto v
w:
	W = 1
	m.StepsLeft = b - 1
	b3 = Fn1828(m, h, D, W, l)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == W {
		r = D
		s = d
		t = g
		u = l
		v = h
		w = W
		goto a
	}
	X = b3
	goto x
y:
	b6 = m.G1
	if b6 == 2 {
		goto ad
	}
	E = g
	Y = d
ae:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto af
	}
	aG = 0
ag:
	if base.B2i32(cd == 0)|base.B2i32(aG == 0) != 0 {
		goto ah
	}
	aI = E
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		r = X
		s = d
		t = g
		u = l
		v = h
		w = 2
		goto a
	}
	aL = aK
	goto z
ad:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	E = cb
	Y = cc
	goto ae
ak:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = E
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = Y
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aK = 0
	goto e
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aG = ck
	goto ag
ah:
	aH = 0
	m.StepsLeft = b - 1
	cl = Fn7050(m, E, Y, aH)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ak
	}
	aI = cl
	goto ai
aj:
	aK = aI
	goto e
A:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = aM
	F = base.B2i32(aM == 10)
	goto B
C:
	if F != 0 {
		aS = q
		aT = F
		goto G
	}
	cA = *(*int32)(unsafe.Add(a, _consts[37]))
	G = cA
	goto D
E:
	cC = m.G1
	if cC == 2 {
		goto al
	}
	H = x
	aa = G
	I = q
am:
	cK = m.G1
	if cK == 2 {
		goto an
	}
	ab = 0
ao:
	cR = m.G1
	aN = 0
	if base.B2i32(cR == aN)|base.B2i32(ab == aN) != 0 {
		goto ap
	}
aq:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ab == 1) != 0 {
		goto ar
	}
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c6 = m.G1
	if c6 == 1 {
		r = q
		s = G
		t = g
		u = l
		v = h
		w = 3
		goto a
	}
	aR = aQ
	goto F
al:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	H = cH
	aa = cI
	I = cJ
	goto am
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aP
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = I
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	aQ = 0
	goto f
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ab = cQ
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6851(m, H)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aP = 0
		goto g
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	cU = Fn6854(m, H, aa, I)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cV = m.G1
	if cV == aO {
		aP = aO
		goto g
	}
	goto as
at:
	aQ = I
	goto f
H:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
J:
	m.StepsLeft = b - 1
	Fn6954(m, ad, 0, -1)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		r = ad
		s = aU
		t = aV
		u = aW
		v = aX
		w = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2431(m *base.Module, l0 int32, l1 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, _consts[38]))
	g = 0
	q = a3
	goto l
m:
	m.StepsLeft = b - 1
	a5 = Fn4428(m, d, q)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	N = ae
	O = L
	goto aa
ab:
	ag = 0
	m.StepsLeft = b - 1
	bt = Fn6988(m, N, K, u, ag)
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
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	bI = base.B2i32(am == c)
	if am == c {
		X = al
		goto b
	}
	an = al
	ao = bI
	goto v
x:
	bK = *(*int32)(unsafe.Add(a, _consts[39]))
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
	b1 = Fn6838(m, y, Q, 2)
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
	cg = *(*int32)(unsafe.Add(a, _consts[39]))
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
	cz = Fn7002(m, C, S, T, U, aw)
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
	cN = *(*int32)(unsafe.Add(a, _consts[40]))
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
	c4 = Fn6891(m, F, V, W, aC, W)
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
	dk = Fn1474(m, f, o)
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
func Fn2508(m *base.Module, l0 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = az
	X = aA
	Y = aE
	Z = aB
	k = aC
	e = aD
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
	a8 = *(*int32)(unsafe.Add(a, _consts[31]))
	s = a8
	t = ah
	goto S
T:
	if s == 0 {
		goto Z
	}
	ba = *(*int32)(unsafe.Add(a, _consts[32]))
	if ba == 0 {
		J = s
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ai
	u = ai
	goto U
Z:
	J = 18637072
	goto e
V:
	m.StepsLeft = c - 1
	bc = Fn7216(m, u)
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
	bv = Fn5818(m, n, w, o)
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
	bB = *(*int32)(unsafe.Add(a, _consts[41]))
	bC = *(*int32)(unsafe.Add(a, uint32(B+44)))
	C = bC
	Q = bB
	goto G
H:
	m.StepsLeft = c - 1
	bE = Fn1779(m, C, Q)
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
func Fn2723(m *base.Module, l0 int32, l1 int32) int32 {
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
	bu = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bx = Fn6292(m, 16842056, 7)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = ag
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
	bT = Fn6990(m, H, ai, aj, ak, al, ay)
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
	cq = Fn4447(m, i, 5, 16845851, 3377)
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
	cN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c = cM
	aN = cN
	aO = cP
	y = cO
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
	c1 = Fn1919(m, c)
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
	R = *(*int32)(unsafe.Add(a, _consts[43]))
	if R == e {
		j = c
		r = R
		s = e
		t = y
		goto c
	}
	m.StepsLeft = b - 1
	aT = Fn1972(m)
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
	c6 = Fn5896(m, c)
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
	c9 = Fn1926(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	da = Fn1926(m, z)
	a = m.M
	b = m.StepsLeft
	S = da
	T = c9
	goto aL
aM:
	m.StepsLeft = b - 1
	dc = Fn5920(m, c, T, S)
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
	df = Fn2636(m, j)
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
	di = Fn5926(m, U)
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
	dx = Fn2666(m, k, aZ)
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
	dB = Fn2719(m, a0, X, k)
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
	dV = Fn1416(m, 2, ab)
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
func Fn2774(m *base.Module, l0 int32, l1 int32) int32 {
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
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bJ = Fn6292(m, 16842056, 7)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = am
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
	b5 = Fn6990(m, K, ao, ap, aq, ar, aL)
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
	cC = Fn4447(m, h, 5, 16845851, 3377)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = cY
	a0 = cZ
	a1 = c1
	w = c0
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
	dd = Fn1919(m, c)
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
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	if U == f {
		i = c
		l = U
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn1972(m)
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
	di = Fn5896(m, c)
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
	dl = Fn1926(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn1926(m, x)
	a = m.M
	b = m.StepsLeft
	V = dm
	W = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn5920(m, c, W, V)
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
	dr = Fn2636(m, i)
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
	du = Fn5926(m, X)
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
	d3 = Fn4447(m, j, 5, 16845851, 3377)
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
	d8 = Fn5968(m, ab, H)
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
	Fn2345(m, ad, 16852035, 0)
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
	Fn2345(m, aD, 16821241, 0)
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
	ev = Fn6445(m, 1828, ah, -1, 0, 4)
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
func Fn2775(m *base.Module, l0 int32, l1 int32) int32 {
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
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bJ = Fn6292(m, 16842056, 7)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = am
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
	b5 = Fn6990(m, K, ao, ap, aq, ar, aL)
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
	cC = Fn4447(m, h, 5, 16845851, 3377)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = cY
	a0 = cZ
	a1 = c1
	w = c0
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
	dd = Fn1919(m, c)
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
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	if U == f {
		i = c
		l = U
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn1972(m)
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
	di = Fn5896(m, c)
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
	dl = Fn1926(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn1926(m, x)
	a = m.M
	b = m.StepsLeft
	V = dm
	W = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn5920(m, c, W, V)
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
	dr = Fn2636(m, i)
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
	du = Fn5926(m, X)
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
	d3 = Fn4447(m, j, 5, 16845851, 3377)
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
	d8 = Fn5968(m, ab, H)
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
	Fn2345(m, ad, 16852035, 0)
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
	Fn2345(m, aD, 16821241, 0)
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
	ev = Fn6445(m, 1829, ah, -1, 0, 4)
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
func Fn3020(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, aE, aF, aG, aH, aI, e, aJ, aK, aL, b, N, O, aM, aN, aO int32
	var aP, aQ, aR, aS, x, aT, aU, P, aV, n, f, aW, y, aX, Q, R int32
	var z, aY, S, aZ, a0, a1, a2, a3, T, a4, c, a5, a6, a7, a8, a9 int32
	var ba, bb, U, bc, V, bd, be, W, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, X, bq, br, bs, o, bt, p, bu, bv, bw, Y, Z, q int32
	var bx, A, aa, ab, by, bz, B, bA, C, ac, D, ad, bB, ae, bC, bD int32
	var bE, af, ag, ah, bF, bG, bH, bI, bJ, bK, g, bL, bM, bN int32
	var E, bO, bP, bQ, F, G, h, ai, aj, i, j, bR, H, bS, I, ak int64
	var al, am, r, s, k, bT, an, ao, ap, aq, l, t, u, ar, as, at int64
	var au, av, aw, J, bU, bV, K, v, bW, L, ax, ay, az, aA, aB, aC int64
	var aD int64
	w = 0
	E = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	b = l0
	N = w
	O = w
	F = E
	G = E
	h = E
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	x = w
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	n = N
	f = O
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	y = n
	i = F
	j = G
l:
	aX = m.G1
	if aX|y == 0 {
		goto m
	}
	z = y
n:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(x == S) != 0 {
		goto o
	}
	p = z
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	Z = p
	ao = i
	ap = j
	aq = h
r:
	q = Z
	l = ao
	t = ap
	u = aq
b:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	aa = q
	at = l
	au = t
t:
	ab = aa
	av = at
	aw = au
	J = u
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	B = ab
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	D = b
	ad = B
	K = av
	v = aw
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(x == 1) != 0 {
		goto z
	}
	L = J
A:
	bD = m.G1
	if bD == 0 {
		goto B
	}
c:
	bE = m.G1
	if bE == 0 {
		goto C
	}
D:
	m.StepsLeft = d
	return
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 36
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aJ
	N = aL
	O = aK
	F = bO
	G = bP
	h = bQ
	goto f
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ah
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = aD
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 36
	m.StepsLeft = d
	return
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	x = aS
	goto h
i:
	aU = m.G0
	P = aU - 32
	m.G0 = P
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	n = base.B2i32(aV&64 == 0)
	f = P
	goto j
k:
	if n != 0 {
		ab = n
		av = F
		aw = G
		J = h
		goto u
	}
	ai = 0
	aj = *(*int64)(unsafe.Add(a, uint32(b+728)))
	y = base.B2i32(ai < aj)
	i = ai
	j = aj
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b+736)))
	R = base.B2i32(Q <= 0)
	if Q <= 0 {
		q = R
		l = i
		t = j
		u = h
		goto b
	}
	z = R
	goto n
o:
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	c = f
	H = 0
F:
	a5 = m.G1
	if a5 == 2 {
		goto G
	}
	U = 0
H:
	bc = m.G1
	if bc != 0 {
		goto I
	}
	V = 0
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
L:
	be = m.G1
	W = 0
	if base.B2i32(be == W)|base.B2i32(U == W) != 0 {
		goto M
	}
	I = H
N:
	bg = m.G1
	if bg == 0 {
		goto O
	}
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bt = m.G1
	if bt == 1 {
		af = b
		ag = z
		aB = i
		aC = j
		aD = h
		ah = 0
		goto d
	}
	p = o
	goto p
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	bR = *(*int64)(unsafe.Add(a, uint32(T)+4))
	c = a4
	H = bR
	goto F
T:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = H
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	o = 0
	goto a
G:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	U = bb
	goto H
I:
	V = 1
	goto J
K:
	switch V {
	case 0:
	case 1:
		goto P
	default:
		goto R
	}
	goto L
M:
	m.StepsLeft = d - 1
	bS = Fn8025(m)
	a = m.M
	d = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto T
	}
	I = bS
	goto N
O:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	al = 1000000000
	am = base.I64_div_u_s(I, al)
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	bh = base.I32_div_u_s(base.I32_wrap_i64(I-am*al), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(bh)
	o = 0
	goto a
Q:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	o = 0
	goto a
S:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	o = -1
	goto a
q:
	if p != 0 {
		q = p
		l = i
		t = j
		u = h
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	k = *(*int64)(unsafe.Add(a, uint32(b+728)))
	bv = base.B2i32(s < k)
	if s < k {
		q = bv
		l = i
		t = s
		u = k
		goto b
	}
	bT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b+736)))
	Y = base.I32_wrap_i64(bT)*1000 - bw
	an = base.I64_extend_i32_s(Y)
	Z = Y
	ao = (s-k)*1000000000 + an
	ap = an
	aq = k
	goto r
s:
	A = b + 720
	ar = *(*int64)(unsafe.Add(a, uint32(A)))
	as = ar + l
	*(*int64)(unsafe.Add(a, uint32(A))) = as
	aa = A
	at = as
	au = ar
	goto t
v:
	bz = *(*int32)(unsafe.Add(a, uint32(b+560)))
	B = base.B2i32(bz == 0)
	goto w
x:
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+572)))
	if C == 0 {
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b+696)))
	ac = C - -64
	bV = *(*int64)(unsafe.Add(a, uint32(ac)))
	D = ac
	ad = C
	K = bU
	v = bV
	goto y
z:
	m.StepsLeft = d - 1
	bW = Fn6406(m)
	a = m.M
	d = m.StepsLeft
	ae = 1
	bC = m.G1
	if bC == ae {
		af = D
		ag = ad
		aB = K
		aC = v
		aD = J
		ah = ae
		goto d
	}
	L = bW
	goto A
B:
	ax = L - K
	if uint64(L) < uint64(ax) {
		goto U
	}
	ay = ax
V:
	az = v + ay
	if uint64(az) < uint64(v) {
		goto W
	}
	aA = az
X:
	*(*int64)(unsafe.Add(a, uint32(D))) = aA
	goto c
U:
	ay = 0
	goto V
W:
	aA = -1
	goto X
C:
	m.G0 = f + 32
	goto D
}
func Fn3063(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2864(m, q, e)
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
	Fn2864(m, B, o)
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
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn3108(m, e, c, d, l)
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
	as = Fn3077(m, c, 1924)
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
	Fn3108(m, e, c, d, n)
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
	az = Fn5821(m, t, c, d)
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
	Fn2819(m, e, c)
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
	Fn2819(m, e, d)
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
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d = ai
	t = aj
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
	Fn5918(m, d)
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
	Fn5918(m, d)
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
	Fn2455(m, d)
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
func Fn3137(m *base.Module, l0 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[29]))
	C = aZ
	goto C
D:
	m.StepsLeft = b - 1
	a1 = Fn1414(m, C, p)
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
	Fn2896(m, e)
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
	Fn1446(m, e, z)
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
func Fn3341(m *base.Module, l0 int32, l1 int32) int32 {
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
	if A == 17892224 {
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
	Fn2371(m, e, 17892224)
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
		v = 18652948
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
	ay = 18654428
Z:
	v = ay
	goto b
X:
	v = 18652944
	goto b
W:
	v = 18652940
	goto b
Y:
	ay = 18652876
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
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bG
	aC = bJ
	aD = bH
	aE = bI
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
	bU = Fn6783(m, E, G, 3956)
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
	bZ = Fn5914(m, H)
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
	J = 16915547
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
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = ct
	goto ax
ay:
	aU = 0
	m.StepsLeft = b - 1
	cv = Fn5906(m, ab, J, aa, aU)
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
	c3 = Fn4447(m, d, 5, 16845851, 3377)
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
	c7 = Fn5987(m, af, aj)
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
	am = 16914112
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
	dF = Fn5794(m, al, am, N)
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
	Fn2372(m, x, 16829536)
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
func Fn3406(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aO, aP, aQ, aR, aS, p, aT, aU, aV, aW, c, V, y, z, aX int32
	var aY, aZ, a0, a1, a2, a3, q, a4, a5, r, a6, W, A, a7, X, Y int32
	var a8, a9, Z, aa, ab, ac, ad, ae, af, s, t, u, ba, ag, bb, f int32
	var bc, bd, be, bf, bg, g, bh, bi, bj, bk, bl, bm, d, ah, B, ai int32
	var aj, ak, bn, bo, bp, bq, br, bs, bt, al, bu, bv, bw, bx, am, an int32
	var by, C, ao, D, bz, ap, aq, v, l, E, ar, bA, bB, bC, F, bD int32
	var as, bE, bF, bG, bH, G, at, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, h, bS, bT, bU, au, bV, bW, bX, av, aw, ax, ay, az, H, I int32
	var J, bY, aA, bZ, i, b0, b1, b2, b3, b4, j, b5, b6, b7, b8, b9 int32
	var ca, e, aB, K, aC, aD, aE, cb, cc, cd, ce, cf, cg, ch, aF, ci int32
	var cj, ck, cl, aG, aH, cm, L, aI, N, cn, aJ, aK, w, n, O, aL int32
	var co, cp, cq, P, cr, aM, cs, ct, cu, cv, Q, aN, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, k, cG, cH, cI, cJ, cK, cL, R, S, T int32
	var U, cM, cN, cO, cP, cQ, cR, x, cS, cT, cU int32
	o = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	c = l0
	V = o
	y = o
	z = o
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	q = o
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	r = V
k:
	a6 = m.G1
	if r != 0 {
		goto l
	}
	W = 1
m:
	A = 0
	a7 = m.G1
	if base.B2i32(a7 == A)|base.B2i32(q == A) != 0 {
		goto n
	}
	X = A
o:
	if X != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	s = r
	t = y
	u = z
s:
	ba = m.G1
	ag = 0
	if t&base.B2i32(ba == ag) == ag {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	H = s
	I = t
	J = u
w:
	bY = m.G1
	aA = 0
	if I&base.B2i32(bY == aA) == aA {
		goto x
	}
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = aT
	V = aU
	y = aW
	z = aV
	goto g
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = U
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	q = a3
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = base.B2i32(a5 < 0)
	goto k
l:
	W = a6
	goto m
n:
	X = W
	goto o
p:
	Y = 1
	m.StepsLeft = b - 1
	Fn3407(m, c, Y)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == Y {
		R = r
		S = y
		T = z
		U = 0
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c+124))) = 2
	Z = c + 48
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	ab = c + 32
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		goto D
	}
E:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ad
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 0
	ae = c + 84
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = ae
	t = base.B2i32(af == ad)
	u = af
	goto s
B:
	m.StepsLeft = b - 1
	Fn2967(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn2967(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	goto E
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
I:
	goto u
F:
	f = 0
	bc = m.G1
	if bc == 2 {
		goto J
	}
	d = u
	ah = f
	B = f
	ai = f
	aj = f
	ak = f
K:
	bn = m.G1
	if bn == 2 {
		goto L
	}
	al = f
M:
	bu = m.G1
	if bu == 0 {
		goto N
	}
	C = ah
	ao = B
	D = ak
O:
	bz = m.G1
	if bz == 0 {
		goto P
	}
	ap = C
	aq = ao
	v = aj
Q:
	l = ap
	E = aq
	ar = ai
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto S
	}
	F = ar
T:
	bD = m.G1
	as = 0
	if base.B2i32(bD == as)|base.B2i32(al == as) != 0 {
		goto U
	}
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
b:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
c:
	au = 1
	bV = m.G1
	if bV == au {
		R = s
		S = t
		T = u
		U = au
		goto a
	}
	goto G
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bh
	ah = bm
	B = bi
	ai = bj
	aj = bk
	ak = bl
	goto K
Y:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	goto c
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	al = bt
	goto M
N:
	bv = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if bv != 0 {
		goto Z
	}
	am = B
aa:
	an = d + 60
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	C = base.B2i32(by <= 0)
	ao = am
	D = an
	goto O
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn2967(m, bw)
	a = m.M
	b = m.StepsLeft
	am = bx
	goto aa
P:
	if C != 0 {
		goto b
	}
	ap = 16
	aq = 0
	v = d + 48
	goto Q
S:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+l-16)))
	F = bC
	goto T
U:
	m.StepsLeft = b - 1
	Fn6694(m, F)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto Y
	}
	goto V
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+l-12)))
	m.StepsLeft = b - 1
	Fn2967(m, bH)
	a = m.M
	b = m.StepsLeft
	G = E + 1
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	bI = base.B2i32(G < at)
	if G < at {
		l = l + 24
		E = G
		ar = bI
		goto R
	}
	goto b
X:
	bK = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn2967(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn2967(m, bL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto I
v:
	av = c + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		goto ab
	}
ac:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = ax
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	ay = c + 104
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = ay
	I = base.B2i32(az == ax)
	J = az
	goto w
ab:
	m.StepsLeft = b - 1
	Fn2967(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto ac
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 2) != 0 {
		goto ad
	}
ae:
	cK = m.G1
	if cK == 0 {
		goto af
	}
ag:
	goto y
ad:
	i = 0
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	e = J
	aB = i
	K = i
	aC = i
	aD = i
	aE = i
ai:
	cb = m.G1
	if cb == 2 {
		goto aj
	}
	aF = i
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	L = aB
	aI = K
	N = aE
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	aJ = L
	aK = aI
	w = aD
ao:
	n = aJ
	O = aK
	aL = aC
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto aq
	}
	P = aL
ar:
	cr = m.G1
	aM = 0
	if base.B2i32(cr == aM)|base.B2i32(aF == aM) != 0 {
		goto as
	}
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
d:
	cx = m.G1
	if cx == 0 {
		goto av
	}
e:
	cJ = m.G1
	if cJ == 1 {
		R = H
		S = I
		T = J
		U = 2
		goto a
	}
	goto ae
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = b5
	aB = ca
	K = b6
	aC = b7
	aD = b8
	aE = b9
	goto ai
aw:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	goto e
aj:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aF = ch
	goto ak
al:
	cj = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if cj != 0 {
		goto ax
	}
	aG = K
ay:
	aH = e + 60
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = base.B2i32(cm <= 0)
	aI = aG
	N = aH
	goto am
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn2967(m, ck)
	a = m.M
	b = m.StepsLeft
	aG = cl
	goto ay
an:
	if L != 0 {
		goto d
	}
	aJ = 16
	aK = 0
	w = e + 48
	goto ao
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+n-16)))
	P = cq
	goto ar
as:
	m.StepsLeft = b - 1
	Fn6694(m, P)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aw
	}
	goto at
au:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+n-12)))
	m.StepsLeft = b - 1
	Fn2967(m, cv)
	a = m.M
	b = m.StepsLeft
	Q = O + 1
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	cw = base.B2i32(Q < aN)
	if Q < aN {
		n = n + 24
		O = Q
		aL = cw
		goto ap
	}
	goto d
av:
	cy = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn2967(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn2967(m, cz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto ag
z:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto A
}
func Fn3407(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, c, f, U, V, aX int32
	var aY, aZ, a0, a1, a2, a3, n, a4, W, o, p, a5, X, a6, Y, a7 int32
	var a8, a9, Z, ba, bb, aa, ab, ac, ad, ae, af, ag, t, u, v, bc int32
	var ah, bd, g, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, d int32
	var ai, E, aj, ak, al, bp, bq, br, bs, bt, bu, bv, am, bw, bx, by int32
	var bz, an, ao, bA, F, ap, G, bB, aq, ar, w, q, H, as, bC, bD int32
	var bE, I, bF, at, bG, bH, bI, bJ, J, au, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, i, bU, bV, bW, bX, bY, bZ, av, aw, ax, ay, az int32
	var K, L, N, b0, aA, b1, j, b2, b3, b4, b5, b6, k, b7, b8, b9 int32
	var ca, cb, cc, e, aB, O, aC, aD, aE, cd, ce, cf, cg, ch, ci, cj int32
	var aF, ck, cl, cm, cn, aG, aH, co, P, aI, Q, cp, aJ, aK, x, r int32
	var R, aL, cq, cr, cs, S, ct, aM, cu, cv, cw, cx, T, aN, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, l, cI, cJ, cK, cL, cM, cN, y int32
	var z, A, B, cO, cP, cQ, cR, cS, cT, C, cU, cV, cW int32
	D = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	c = l0
	f = l1
	U = D
	V = D
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	n = D
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	o = U
	p = V
k:
	a5 = m.G1
	X = 0
	if o&base.B2i32(a5 == X) == X {
		goto l
	}
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	t = f
	u = o
	v = p
q:
	bc = m.G1
	ah = 0
	if u&base.B2i32(bc == ah) == ah {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	K = t
	L = u
	N = v
u:
	b0 = m.G1
	aA = 0
	if L&base.B2i32(b0 == aA) == aA {
		goto v
	}
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = aT
	f = aU
	U = aW
	V = aV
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
	C = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	n = a3
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(c+28)))
	o = base.B2i32(W == 0)
	p = W
	goto k
l:
	a6 = m.G1
	Y = 0
	if base.B2i32(a6 == Y)|base.B2i32(n == Y) != 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	goto m
z:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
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
	Fn3410(m, c, f)
	a = m.M
	b = m.StepsLeft
	Z = 1
	ba = m.G1
	if ba == Z {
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
	m.StepsLeft = b - 1
	Fn2967(m, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto D
E:
	m.StepsLeft = b - 1
	Fn2967(m, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	goto F
r:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
H:
	bY = m.G1
	if bY == 0 {
		goto I
	}
J:
	goto s
G:
	g = 0
	be = m.G1
	if be == 2 {
		goto K
	}
	d = v
	ai = g
	E = g
	aj = g
	ak = g
	al = g
L:
	bp = m.G1
	if bp == 2 {
		goto M
	}
	am = g
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	F = ai
	ap = E
	G = al
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	aq = F
	ar = ap
	w = ak
R:
	q = aq
	H = ar
	as = aj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto T
	}
	I = as
U:
	bF = m.G1
	at = 0
	if base.B2i32(bF == at)|base.B2i32(am == at) != 0 {
		goto V
	}
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
b:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
c:
	bX = m.G1
	if bX == 1 {
		y = t
		z = u
		A = v
		B = 2
		goto a
	}
	goto H
K:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bj
	ai = bo
	E = bk
	aj = bl
	ak = bm
	al = bn
	goto L
Z:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	goto c
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	am = bv
	goto N
O:
	bx = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if bx != 0 {
		goto aa
	}
	an = E
ab:
	ao = d + 60
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = base.B2i32(bA <= 0)
	ap = an
	G = ao
	goto P
aa:
	by = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn2967(m, by)
	a = m.M
	b = m.StepsLeft
	an = bz
	goto ab
Q:
	if F != 0 {
		goto b
	}
	aq = 16
	ar = 0
	w = d + 48
	goto R
T:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+q-16)))
	I = bE
	goto U
V:
	m.StepsLeft = b - 1
	Fn6694(m, I)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Z
	}
	goto W
X:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+q-12)))
	m.StepsLeft = b - 1
	Fn2967(m, bJ)
	a = m.M
	b = m.StepsLeft
	J = H + 1
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	bK = base.B2i32(J < au)
	if J < au {
		q = q + 24
		H = J
		as = bK
		goto S
	}
	goto b
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn2967(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn2967(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto J
t:
	av = c + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		goto ac
	}
ad:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = ax
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	ay = c + 104
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	K = ay
	L = base.B2i32(az == ax)
	N = az
	goto u
ac:
	m.StepsLeft = b - 1
	Fn2967(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto ad
v:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 3) != 0 {
		goto ae
	}
af:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
ah:
	goto w
ae:
	j = 0
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	e = N
	aB = j
	O = j
	aC = j
	aD = j
	aE = j
aj:
	cd = m.G1
	if cd == 2 {
		goto ak
	}
	aF = j
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	P = aB
	aI = O
	Q = aE
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	aJ = P
	aK = aI
	x = aD
ap:
	r = aJ
	R = aK
	aL = aC
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	S = aL
as:
	ct = m.G1
	aM = 0
	if base.B2i32(ct == aM)|base.B2i32(aF == aM) != 0 {
		goto at
	}
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
d:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
e:
	cL = m.G1
	if cL == 1 {
		y = K
		z = L
		A = N
		B = 3
		goto a
	}
	goto af
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = b7
	aB = cc
	O = b8
	aC = b9
	aD = ca
	aE = cb
	goto aj
ax:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	goto e
ak:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aF = cj
	goto al
am:
	cl = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if cl != 0 {
		goto ay
	}
	aG = O
az:
	aH = e + 60
	co = *(*int32)(unsafe.Add(a, uint32(aH)))
	P = base.B2i32(co <= 0)
	aI = aG
	Q = aH
	goto an
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cn = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn2967(m, cm)
	a = m.M
	b = m.StepsLeft
	aG = cn
	goto az
ao:
	if P != 0 {
		goto d
	}
	aJ = 16
	aK = 0
	x = e + 48
	goto ap
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+r-16)))
	S = cs
	goto as
at:
	m.StepsLeft = b - 1
	Fn6694(m, S)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ax
	}
	goto au
av:
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+r-12)))
	m.StepsLeft = b - 1
	Fn2967(m, cx)
	a = m.M
	b = m.StepsLeft
	T = R + 1
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	cy = base.B2i32(T < aN)
	if T < aN {
		r = r + 24
		R = T
		aL = cy
		goto aq
	}
	goto d
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn2967(m, cA)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn2967(m, cB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, e)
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
func Fn3438(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, U, V, W, X, Y, f, Z, aa, ab, ac, ad, c, q, K, r int32
	var s, ae, af, ag, ah, ai, aj, ak, i, al, am, t, d, an, L, ao int32
	var ap, j, aq, N, u, k, ar, as, O, at, P, au, av, aw, Q, ax int32
	var l, n, g, ay, v, az, aA, w, aB, x, y, R, aC, aD, z, A int32
	var aE, aF, aG, aH, aI, aJ, o, aK, aL, aM, aN, B, C, D, E, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, S, T, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, p, a5, a6, a7, a8, a9, F, G, H, I, J, ba, bb, bc int32
	var bd, be, bf, h, bg, bh, bi int32
	_ = aW
	e = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	c = l0
	q = e
	K = e
	r = e
	s = e
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	i = e
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	d = K
i:
	an = m.G1
	L = 0
	if base.B2i32(an == L)|base.B2i32(i == L) != 0 {
		goto j
	}
	j = q
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	u = r
	k = s
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	l = c
	n = j
	g = u
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	w = l
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	x = w
	y = n
	R = g
s:
	aC = m.G1
	if aC == 0 {
		goto t
	}
	z = x
	A = R
u:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
a:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = Z
	q = ad
	K = aa
	r = ab
	s = ac
	goto e
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = J
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	m.StepsLeft = b
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	i = ak
	goto g
h:
	am = m.G0
	t = am - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	d = t
	goto i
j:
	m.StepsLeft = b - 1
	ao = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		F = c
		G = q
		H = r
		I = s
		J = 0
		goto b
	}
	j = ao
	goto k
l:
	N = *(*int32)(unsafe.Add(a, _consts[46]))
	u = N
	k = base.B2i32(j == N)
	goto m
n:
	if k == 0 {
		goto y
	}
z:
	P = c + 16
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if av&32 != 0 {
		goto A
	}
	Q = P
B:
	ax = *(*int32)(unsafe.Add(a, _consts[48]))
	l = ax
	n = Q
	g = au
	goto o
y:
	as = *(*int32)(unsafe.Add(a, uint32(u+12)))
	O = *(*int32)(unsafe.Add(a, uint32(as+8)))
	at = base.B2i32(0 <= O)
	if 0 <= O {
		x = c
		y = j
		R = at
		goto s
	}
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aw
	goto B
p:
	v = 1
	m.StepsLeft = b - 1
	az = Fn8174(m, n, v, g, l)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == v {
		F = l
		G = n
		H = g
		I = k
		J = v
		goto b
	}
	w = az
	goto q
r:
	if uint32(g) <= uint32(w) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	aD = *(*int32)(unsafe.Add(a, _consts[47]))
	z = aD
	A = d + 12
	goto u
v:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	B = y
	C = z
	D = 1
	E = A
D:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto E
	}
	S = 0
F:
	if base.B2i32(aO == 0)|base.B2i32(S == 0) != 0 {
		goto G
	}
H:
	aY = m.G1
	if aY == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		F = z
		G = y
		H = A
		I = k
		J = 2
		goto b
	}
	goto a
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	B = aK
	C = aL
	D = aM
	E = aN
	goto D
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	goto c
E:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	S = aV
	goto F
G:
	T = 1
	m.StepsLeft = b - 1
	aW = Fn7002(m, B, C, D, E, T)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == T {
		goto I
	}
	goto H
w:
	m.G0 = d + 16
	goto x
}
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	aT = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	aU = Fn6941(m, aT)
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
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ag
	aX = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn6958(m, aX)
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
	a0 = Fn6298(m, z)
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
	bl = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	S = bl
	goto P
Q:
	m.StepsLeft = b - 1
	bn = Fn2194(m, B, O, P, Q, R, S)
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
	Fn3608(m, h, d, j, c)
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
	bG = Fn3393(m, f, e, g, c)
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
	bK = Fn7129(m, F)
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
	bN = Fn3393(m, f, e, g, c)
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
	Fn2345(m, ab, 16858887, 0)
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
func Fn3566(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = D
	r = D
	h = 0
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
		aj = u
		al = h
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
	aj = w
	al = i
c:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aQ = L
	aR = ah
	aS = ai
	aT = aj
	aW = al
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
	am = a4
	r = a5
	h = cX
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
	bh = Fn3446(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		x = l
		y = n
		z = N
		A = r
		C = h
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
		aT = r
		aW = h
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
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	bp = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	aq = Fn6958(m, bp)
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
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	bt = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	bu = Fn6940(m, bt)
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
		A = u
		C = h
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
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bV = Fn7121(m, ab, S, T, U, V, I, Z)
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
	cY = Fn3620(m, J, p, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		x = J
		y = p
		z = v
		A = w
		C = h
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
	aj = w
	al = i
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
		A = w
		C = i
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
		cr = *(*int32)(unsafe.Add(a, _consts[30]))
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
	ct = Fn1604(m, K, 2, aK)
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
	Fn2345(m, ak, 16827228, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		x = ak
		y = aR
		z = aS
		A = aT
		C = aW
		B = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3607(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, K, L, N, O, P, l, Q, R, c, n, S, T, U, V, W int32
	var X, Y, o, Z, aa, p, k, g, q, ab, r, s, t, u, v, w int32
	var ac, ad, i, ae, x, af, ag, j, y, z, ah, f, ai, A, B, C int32
	var d, aj, D, E, F, G, H, I, b, ak, al, am, an, ao, ap, aq int32
	var J, ar, as, at int32
	h = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	c = l0
	n = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	o = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	k = h
	g = n
	q = h
g:
	ab = m.G1
	if ab|q == 0 {
		goto h
	}
	ac = m.G1
	if ac == 0 {
		goto i
	}
	i = c
j:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(o == x) != 0 {
		goto k
	}
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	j = i
n:
	if j&4096 != 0 {
		goto o
	}
	y = 16821354
p:
	if j&4 != 0 {
		goto q
	}
	z = y
r:
	ah = m.G1
	if ah == 0 {
		b = z
		goto a
	}
	f = j
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	d = f
u:
	aj = m.G1
	if aj != 0 {
		goto v
	}
	if d&128 != 0 {
		goto w
	}
	if d&4096 != 0 {
		goto x
	}
	G = 16928960
y:
	if d&4 != 0 {
		goto z
	}
	H = G
A:
	I = H
B:
	b = I
a:
	ak = m.G1
	if ak == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = Q
	n = R
	goto c
D:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	m.StepsLeft = e
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto e
f:
	aa = m.G0
	p = aa - 16
	m.G0 = p
	k = c & 3
	g = p
	q = base.B2i32(c&64 == 0)
	goto g
h:
	r = c & 4096
	if r != 0 {
		goto E
	}
	s = 16928975
F:
	t = c & 4
	if t != 0 {
		goto G
	}
	u = s
H:
	if k == 3 {
		b = u
		goto a
	}
	if r != 0 {
		goto I
	}
	v = 16888209
J:
	if t != 0 {
		goto K
	}
	w = v
L:
	b = w
	goto a
E:
	s = 16928956
	goto F
G:
	u = 16928971
	goto H
I:
	v = 16796312
	goto J
K:
	w = 16887350
	goto L
i:
	switch k - 1 {
	case 0:
		j = c
		goto n
	case 1:
		f = c
		goto s
	case 2:
		d = c
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ad
	goto j
k:
	m.StepsLeft = e - 1
	Fn2345(m, i, 16782489, g)
	a = m.M
	e = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto D
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	y = 16786507
	goto p
q:
	z = 16887276
	goto r
t:
	A = f & 4
	if f&1024 != 0 {
		goto M
	}
	if A != 0 {
		b = 16886975
		goto a
	}
	if f&4096 != 0 {
		goto N
	}
	C = 16783016
O:
	b = C
	goto a
M:
	if A != 0 {
		b = 16782201
		goto a
	}
	if f&4096 != 0 {
		goto P
	}
	B = 16781217
Q:
	b = B
	goto a
P:
	B = 16781220
	goto Q
N:
	C = 16784377
	goto O
v:
	I = d
	goto B
w:
	D = d & 4
	if d&1024 != 0 {
		goto R
	}
	if D != 0 {
		b = 16928963
		goto a
	}
	if d&4096 != 0 {
		goto S
	}
	F = 16928945
T:
	b = F
	goto a
R:
	if D != 0 {
		b = 16782457
		goto a
	}
	if d&4096 != 0 {
		goto U
	}
	E = 16782448
V:
	b = E
	goto a
U:
	E = 16782452
	goto V
S:
	F = 16928948
	goto T
x:
	G = 16928952
	goto y
z:
	H = 16928967
	goto A
C:
	m.G0 = g + 16
	m.StepsLeft = e
	return b
}
func Fn3616(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = bk
	ao = bl
	ap = bm
	X = bo
	J = bn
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
	by = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	bz = Fn2931(m, 24)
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
	bC = Fn2815(m, p, 8199, 24)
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
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = at
	P = at
	goto Y
Z:
	m.StepsLeft = b - 1
	bH = Fn2814(m, P, O, 7, 24)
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
	bL = Fn2889(m, 0, 4)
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
	b4 = Fn3393(m, R, Q, s, E)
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
	b9 = Fn1428(m, g, U)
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
	cg = Fn3393(m, V, W, u, E)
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
	Fn2345(m, ah, 16803388, 0)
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
func Fn3620(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ab, ac, ad, ae, af, r, ag, ah, ai, c, j, w, aj, ak, al int32
	var am, an, ao, ap, e, aq, ar, K, L, as, N, at, O, au, k, av int32
	var aw, s, l, P, Q, ax, R, ay, az, o, aA, t, aB, aC, aD, n int32
	var p, aE, aF, aG, S, x, aH, aI, u, aJ, aK, aL, y, z, aM, A int32
	var aN, aO, aP, aQ, aR, T, aS, aT, U, V, aU, aV, aW, aX, aY, aZ int32
	var a0, W, a1, a2, B, X, C, D, a3, Y, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, Z, bc, bd, be, bf, bg, bh, E, bi, bj, bk, f, g, h int32
	var bl, bm, bn, bo, bp, bq, v, br, bs, bt int32
	var bu, F, bv, aa, d, bw, G, q, H, I, i int64
	J = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	j = l1
	w = l2
	F = 0
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	e = J
g:
	aq = m.G1
	ar = m.G1
	if ar != 0 {
		goto h
	}
	K = base.B2i32(j&1 == 0)
i:
	if aq|K == 0 {
		goto j
	}
	as = m.G1
	N = 0
	if base.B2i32(as == N)|base.B2i32(e == N) != 0 {
		goto k
	}
	aa = F
l:
	O = j
	d = aa
m:
	au = m.G1
	if au != 0 {
		goto n
	}
	k = base.B2i32(c == 0)
o:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto p
	}
	if k != 0 {
		n = c
		p = k
		q = d
		goto b
	}
	if c&3 != 0 {
		n = c
		p = k
		q = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&2048 != 0 {
		n = c
		p = s
		q = d
		goto b
	}
	l = s
	P = base.B2i32(s&16415 != 16389)
q:
	if P != 0 {
		goto r
	}
	Q = 1
s:
	if Q != 0 {
		goto t
	}
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	t = c
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	G = d
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	n = t
	p = l
	q = G
b:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	S = n
	x = p
	H = q
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	u = S
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	y = u
	z = x
	I = H
J:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	bg = m.G1
	if bg == 0 {
		goto M
	}
	E = y
N:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(r)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ag
	j = ai
	w = ah
	F = bu
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = h
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = i
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto g
h:
	K = J
	goto i
j:
	L = j >> 1
	O = L
	d = base.I64_extend_i32_s(L)
	goto m
k:
	m.StepsLeft = b - 1
	bv = Fn4281(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		f = c
		g = j
		i = F
		h = 0
		goto a
	}
	aa = bv
	goto l
n:
	k = O
	goto o
p:
	l = k
	P = k
	goto q
r:
	Q = av
	goto s
t:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
S:
	goto u
R:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	ay = m.G1
	if ay == R {
		f = c
		g = l
		i = d
		h = R
		goto a
	}
	goto S
v:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		S = o
		x = l
		H = d
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aA < 0 {
		y = o
		z = l
		I = d
		goto J
	}
	t = o
	goto w
x:
	m.StepsLeft = b - 1
	bw = Fn3621(m, t, d, w)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		f = t
		g = l
		i = d
		h = 2
		goto a
	}
	G = bw
	goto y
z:
	m.StepsLeft = b
	return G
A:
	m.StepsLeft = b - 1
	Fn2455(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		f = n
		g = p
		i = q
		h = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aI = *(*int32)(unsafe.Add(a, _consts[21]))
	u = aI
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		f = u
		g = x
		i = H
		h = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	A = 0
	aN = m.G1
	if aN == 2 {
		goto T
	}
	U = A
	V = A
U:
	aU = m.G1
	if aU == 2 {
		goto V
	}
	W = A
W:
	a1 = m.G1
	if a1 == 0 {
		goto X
	}
	C = U
	D = V
Y:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(W == Y) != 0 {
		goto Z
	}
aa:
	a5 = m.G1
	if a5 == 0 {
		goto ab
	}
c:
	bf = m.G1
	if bf == 1 {
		f = y
		g = z
		i = I
		h = 5
		goto a
	}
	goto L
T:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = aT
	V = aS
	goto U
ac:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = C
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	goto c
V:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	W = a0
	goto W
X:
	a2 = m.G0
	B = a2 - 16
	m.G0 = B
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = X
	C = X
	D = B
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6440(m, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = D + 16
	goto c
M:
	bh = *(*int32)(unsafe.Add(a, _consts[21]))
	E = bh
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, E, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = E
		g = z
		i = I
		h = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	as = Fn3644(m, v, e, z)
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
	Fn6784(m, c)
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
	aD = Fn5933(m, c, B, 256, C, l)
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
	aI = Fn3378(m, n, D, e, g)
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
	Fn5932(m, I, J)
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
func Fn3689(m *base.Module, l0 int32) int32 {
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
	if u == 17892528 {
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
	Fn2371(m, f, 17892528)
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
	Fn8210(m, I-24)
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
	Fn8210(m, G)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = an
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	goto c
s:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16819401)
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
	au = *(*int32)(unsafe.Add(a, _consts[49]))
	o = au
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, o, 16949004, 0)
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
	az = *(*int32)(unsafe.Add(a, _consts[50]))
	x = az
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, x, 16950304, 0)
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
func Fn3754(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, j, P int32
	var Q, R, S, G, T, ax, ay, az, aA, aB, aC, aD, k, aE, aF, q int32
	var U, aG, aH, aI, r, l, c, n, s, t, aJ, V, aK, aL, aM, aN int32
	var u, g, v, aO, W, aP, aQ, H, X, Y, h, o, i, w, aR, x int32
	var aS, Z, aa, ab, p, ac, y, aT, aU, ad, z, aV, aW, aX, I, aY int32
	var ae, af, J, ag, ah, ai, aj, ak, aZ, K, L, N, a0, a1, O, a2 int32
	var a3, a4, A, B, C, D, E, F, a5, a6, a7, a8, a9, ba, f, bb int32
	var bc, bd int32
	d = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	j = l0
	P = d
	Q = d
	R = d
	S = d
	G = d
	T = d
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	k = d
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	r = j
	l = P
	c = Q
	n = R
	s = S
	t = T
h:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(k == V) != 0 {
		goto i
	}
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	u = r
	g = s
	v = G
l:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	h = u
	o = l
	i = n
	w = v
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	x = o
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	aa = h
	ab = x
t:
	p = aa
	ac = ab
	y = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto v
	}
	z = ac
w:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	I = z
y:
	aY = m.G1
	if aY == 0 {
		goto z
	}
	ag = p
	ah = y
A:
	ai = ag
	aj = I
	ak = ah
B:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	K = ai
	L = aj
	N = ak
b:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	O = K
E:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 28
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aq
	P = aw
	Q = ar
	R = as
	S = at
	G = au
	T = av
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = F
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = b
	return 0
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	k = aD
	goto f
g:
	aF = m.G0
	q = aF - 16
	m.G0 = q
	U = 8
	aG = *(*int32)(unsafe.Add(a, uint32(j+U)))
	aH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	r = q + 12
	l = aH
	c = q
	n = aG
	s = q + U
	t = aI
	goto h
i:
	m.StepsLeft = b - 1
	Fn3678(m, t, r, s)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		A = r
		B = l
		C = n
		D = s
		E = G
		F = 0
		goto a
	}
	goto j
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, _consts[51]))
	u = aN
	g = aM
	v = c + 4
	goto l
m:
	m.StepsLeft = b - 1
	Fn3753(m, u, g, l, n, v, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	aP = m.G1
	if aP == W {
		A = u
		B = l
		C = n
		D = g
		E = v
		F = W
		goto a
	}
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = H + X
	h = H
	o = Y
	i = X
	w = base.B2i32(uint32(Y) < uint32(H))
	goto p
q:
	if w != 0 {
		K = h
		L = o
		N = i
		goto b
	}
	if uint32(g) < uint32(o) {
		K = h
		L = o
		N = i
		goto b
	}
	x = base.B2i32(i == 0)
	goto r
s:
	if x != 0 {
		ai = h
		aj = x
		ak = i
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = Z + h
	ab = Z
	goto t
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = 1
	z = aU<<(uint(ad)%32) | ad
	goto w
x:
	m.StepsLeft = b - 1
	aW = Fn7129(m, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		A = p
		B = z
		C = y
		D = g
		E = w
		F = 2
		goto a
	}
	I = aW
	goto y
z:
	ae = 1
	af = p + ae
	J = y - ae
	if J != 0 {
		p = af
		ac = I
		y = J
		goto u
	}
	ag = af
	ah = J
	goto A
C:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
D:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a1
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16949235, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		A = O
		B = L
		C = N
		D = g
		E = w
		F = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ai, aj, ak, al, am, d, an, ao, ap, aq, ar, as, at, au, av int32
	var h, o, p, i, A, q, G, H, I, aw, ax, ay, az, aA, aB, aC int32
	var B, aD, r, J, aE, aF, K, C, s, D, aG, L, aH, aI, c, aJ int32
	var N, O, P, Q, R, E, S, T, U, t, V, W, u, aK, X, Y int32
	var v, w, f, aL, aM, aN, g, aO, F, x, j, aP, Z, aQ, aR, y int32
	var z, aS, k, l, aT, aa, ab, ac, ad, ae, af, ag, ah, aU, aV, aW int32
	var aX, aY, aZ, e, a0, a1, a2 int32
	n = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	h = l0
	o = l1
	p = l2
	i = l3
	A = l4
	q = l5
	G = n
	H = n
	I = n
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	B = n
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	C = G
	s = H
	D = I
i:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(B == L) != 0 {
		goto j
	}
	c = C
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	R = o
	E = p
	S = i
	T = s
m:
	U = R
	t = S
	V = q
	W = T
	u = D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G1
	if aK == 0 {
		goto o
	}
	v = U
	w = V
	f = W
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	x = v
	j = f
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(B == 1) != 0 {
		goto s
	}
t:
	aR = m.G1
	if aR == 0 {
		k = x
		l = j
		goto a
	}
	y = x
	z = j
b:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	k = y
	l = z
a:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 36
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, uint32(d)+28))
	au = *(*int32)(unsafe.Add(a, uint32(d)+32))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = an
	o = av
	p = ao
	i = ap
	A = aq
	q = ar
	G = at
	H = as
	I = au
	goto e
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ah
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 36
	m.StepsLeft = b
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	B = aC
	goto g
h:
	r = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	aE = base.B2i32(J&16 == r)
	if J&16 == r {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	K = aF
x:
	C = aE
	s = K + 52
	D = r
	goto i
w:
	K = r
	goto x
j:
	m.StepsLeft = b - 1
	aH = Fn3771(m, s, 40)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		aa = o
		ab = p
		ac = i
		ad = q
		ae = C
		af = s
		ag = D
		ah = 0
		goto c
	}
	c = aH
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(c+36))) = uint16(N)
	O = c + 32
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	*(*int32)(unsafe.Add(a, uint32(c+28))) = o
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	P = c + 24
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(c+16))) = A
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[52]))))
	R = Q
	E = P
	S = Q + 17897504
	T = O
	goto m
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = X - 67
	v = base.B2i32(19 < uint32(Y))
	w = X
	f = Y
	goto p
q:
	if v != 0 {
		y = v
		z = f
		goto b
	}
	aM = base.B2i32(int32(1)<<(uint(f)%32)&589857 == 0)
	if int32(1)<<(uint(f)%32)&589857 == 0 {
		y = aM
		z = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	g = *(*int32)(unsafe.Add(a, uint32(u+aN)))
	aO = base.B2i32(g == 0)
	if g == 0 {
		k = aO
		l = g
		goto a
	}
	F = g & 3
	if F != 0 {
		k = F
		l = g
		goto a
	}
	x = F
	j = g
	goto r
s:
	m.StepsLeft = b - 1
	Fn2819(m, h, j)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aQ = m.G1
	if aQ == Z {
		aa = x
		ab = E
		ac = t
		ad = w
		ae = c
		af = j
		ag = u
		ah = Z
		goto c
	}
	goto t
u:
	if w != 0 {
		k = y
		l = z
		goto a
	}
	m.StepsLeft = b
	return c
v:
	U = k
	t = t + 1
	V = w
	W = l
	u = u + 4
	goto n
}
func Fn3935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aa, ab, ac, ad, ae, l, af, ag, ah, n, w, x, ai, aj, ak int32
	var al, am, an, ao, o, ap, aq, y, z, A, B, C, c, d, f, D int32
	var E, F, ar, as, g, at, G, H, I, p, q, J, K, L, N, O int32
	var r, P, Q, au, R, S, T, i, j, h, av, aw, k, ax, U, ay int32
	var az, V, aA, aB, aC, s, t, aD, aE, u, aF, W, aG, aH, X, Y int32
	var Z, aI, aJ, aK, aL, aM, aN, v, aO, aP, aQ int32
	e = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	n = l0
	w = l1
	x = e
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	o = e
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	c = n
	d = w
	f = x
	D = e
	E = e
	F = e
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	j = c
	h = d
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	k = j
m:
	ax = m.G1
	U = 0
	if base.B2i32(ax == U)|base.B2i32(o == U) != 0 {
		goto n
	}
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	V = k
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	s = V
	t = h
a:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	u = s
t:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = af
	w = ag
	x = ah
	goto e
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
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
	o = ao
	goto g
h:
	aq = m.G0
	y = aq - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A + l2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	c = C
	d = z
	f = y
	D = C & 1
	E = A
	F = B
	goto i
j:
	if D == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(at) < uint32(l2+1) {
		s = c
		t = d
		goto a
	}
	i = int32(uint32(c) >> 1)
c:
	j = base.B2i32(uint32(i) < 6)
	h = i
	goto k
y:
	G = g - 1
	H = 3
	I = G & H
	if uint32(g-2) < uint32(H) {
		goto z
	}
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p + 4
	if G&-4 != q {
		p = q
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(q+F-3)))
	K = 16711935
	L = base.I32_rotr(J&K, int32(8)) | base.I32_rotr(J, int32(24))&K
	if I == 0 {
		i = L
		goto c
	}
	N = L
	O = p + 5
B:
	r = E + (O + l2)
	P = N
	Q = I
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	R = au | P<<8
	S = 1
	T = Q - S
	if T != 0 {
		r = r + S
		P = R
		Q = T
		goto C
	}
	i = R
	goto c
x:
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != 0 {
		goto D
	}
	g = 9
E:
	if uint32(g+l2) <= uint32(as) {
		goto y
	}
	s = c
	t = d
	goto a
D:
	g = base.I32_ctz(c) + 1
	goto E
z:
	N = int32(uint32(c) >> (uint(g) % 32))
	O = 1
	goto B
l:
	if j != 0 {
		V = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aw
	goto m
n:
	m.StepsLeft = b - 1
	Fn2345(m, k, 16938628, f)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		X = k
		Y = h
		Z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aB = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[53])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.G0 = f + 16
	m.StepsLeft = b
	return aC
s:
	aE = *(*int32)(unsafe.Add(a, _consts[54]))
	u = aE
	goto t
u:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16870244, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	aG = m.G1
	if aG == W {
		X = u
		Y = t
		Z = W
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, L, d, o, u, N, g, O, P, v, Q, h, R, S, w int32
	var T, x, U, i, y, V, c, p, W, q, X, z, A, Y, j, Z int32
	var aa, B, ab, C, e, D, ac, E, f, r, F, ad, k, ae, af, G int32
	var ag, l, ah, ai, H, aj, I, ak, n, J, al, K int32
	s = 0
	t = l0 + 16
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if L != 0 {
		d = l4
		o = s
		u = s
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			g = *(*int32)(unsafe.Add(a, uint32(N+o)))
			O = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
			if O == 128 {
				P = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
				if P&4 != 0 {
					i = d
				} else {
					v = 2
					Q = *(*int32)(unsafe.Add(a, uint32(l3+84)))
					h = *(*int32)(unsafe.Add(a, uint32(g+16)))
					R = *(*int32)(unsafe.Add(a, uint32(Q+h<<(uint(v)%32)-4)))
					*(*int32)(unsafe.Add(a, uint32(l2+4+d<<(uint(v)%32)))) = R
					S = *(*int32)(unsafe.Add(a, uint32(l1)))
					if 0 <= h {
						x = h - 1
					} else {
						w = 4
						T = *(*int32)(unsafe.Add(a, uint32(l1+w)))
						x = T + h&2147483647 - w
					}
					*(*int32)(unsafe.Add(a, uint32(S+x<<2))) = d
					i = d + 1
				}
			} else {
				m.StepsLeft = b - 1
				U = Fn3975(m, g, l1, l2, l3, d)
				a = m.M
				b = m.StepsLeft
				i = U
			}
			y = u + 1
			V = *(*int32)(unsafe.Add(a, uint32(t)))
			if uint32(y) < uint32(V) {
				d = i
				o = o + 4
				u = y
				continue
			}
			break
			break
		}
		c = i
	} else {
		c = l4
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p == 0 {
		e = c
	} else {
		W = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
		if W != 140 {
			e = c
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(p+24)))
			if q == 0 {
				e = c
			} else {
				X = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
				if X&4 != 0 {
					e = c
				} else {
					z = 2
					A = 4
					Y = *(*int32)(unsafe.Add(a, uint32(l3+84)))
					j = *(*int32)(unsafe.Add(a, uint32(q+16)))
					Z = *(*int32)(unsafe.Add(a, uint32(Y+j<<(uint(z)%32)-A)))
					*(*int32)(unsafe.Add(a, uint32(l2+c<<(uint(z)%32)+A))) = Z
					aa = *(*int32)(unsafe.Add(a, uint32(l1)))
					if 0 <= j {
						C = j - 1
					} else {
						B = 4
						ab = *(*int32)(unsafe.Add(a, uint32(l1+B)))
						C = ab + j&2147483647 - B
					}
					*(*int32)(unsafe.Add(a, uint32(aa+C<<2))) = c
					e = c + 1
				}
			}
		}
	}
	D = l0 + 28
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac != 0 {
		E = 0
		f = e
		r = E
		F = E
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ad = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			k = *(*int32)(unsafe.Add(a, uint32(ad+r)))
			ae = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
			if ae == 128 {
				af = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
				if af&4 != 0 {
					n = f
				} else {
					G = 2
					ag = *(*int32)(unsafe.Add(a, uint32(l3+84)))
					l = *(*int32)(unsafe.Add(a, uint32(k+16)))
					ah = *(*int32)(unsafe.Add(a, uint32(ag+l<<(uint(G)%32)-4)))
					*(*int32)(unsafe.Add(a, uint32(l2+4+f<<(uint(G)%32)))) = ah
					ai = *(*int32)(unsafe.Add(a, uint32(l1)))
					if 0 <= l {
						I = l - 1
					} else {
						H = 4
						aj = *(*int32)(unsafe.Add(a, uint32(l1+H)))
						I = aj + l&2147483647 - H
					}
					*(*int32)(unsafe.Add(a, uint32(ai+I<<2))) = f
					n = f + 1
				}
			} else {
				m.StepsLeft = b - 1
				ak = Fn3975(m, k, l1, l2, l3, f)
				a = m.M
				b = m.StepsLeft
				n = ak
			}
			J = F + 1
			al = *(*int32)(unsafe.Add(a, uint32(D)))
			if uint32(J) < uint32(al) {
				f = n
				r = r + 4
				F = J
				continue
			}
			break
			break
		}
		K = n
	} else {
		K = e
	}
	m.StepsLeft = b
	return K
}
func Fn4202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, bf, bg, bh, bi, N, bj, bk, O, P, bl, bm, bn, bo, bp, bq int32
	var br, i, bs, aq, bt, bu, s, bv, l, bw, ar, bx, t, by, bz, bA int32
	var bB, bC, u, bD, bE, bF, as, at, au, bG, bH, bI, bJ, bK, bL, bM int32
	var Q, bN, bO, R, av, bP, v, w, S, bQ, aw, bR, bS, e, bT, T int32
	var bU, bV, bW, ax, bX, bY, ay, az, aA, bZ, b0, b1, b2, b3, b4, x int32
	var b5, b6, b7, aB, aC, b8, U, b9, aD, ca, cb, n, aE, cc, y, cd int32
	var ce, cf, cg, ch, z, ci, cj, ck, aF, aG, aH, cl, cm, cn, co, cp int32
	var cq, cr, V, cs, ct, W, aI, cu, A, B, X, cv, aJ, cw, cx, f int32
	var cy, Y, cz, cA, cB, aK, cC, cD, aL, aM, aN, cE, cF, cG, cH, cI int32
	var cJ, C, cK, cL, cM, aO, cN, Z, cO, aa, cP, aP, D, cQ, E, cR int32
	var cS, cT, cU, cV, F, cW, cX, cY, aQ, aR, aS, cZ, c0, c1, c2, c3 int32
	var c4, c5, ab, c6, c7, ac, aT, c8, G, H, ad, c9, aU, da, db, g int32
	var dc, ae, dd, de, df, aV, dg, dh, aW, aX, aY, di, dj, dk, dl, dm int32
	var dn, I, do, dp, dq, aZ, dr, af, ds, a0, dt, du, ag, dv, dw, dx int32
	var o, p, dy, dz, dA, dB, dC, dD, ah, dE, dF, dG int32
	var dH, ai, dI, d, dJ, aj, dK, ak, h, a1, a2, c, al, J, a3, a4 float64
	var a5, j, a6, a7, am, a8, an, k, a9, K, ao, ba, L, dL, ap, bb float64
	var q float64
	var bc, r, bd int64
	be = m.G1
	if be == 2 {
		goto o
	}
	O = l0
	P = l1
	ai = float64(0)
p:
	bl = m.G1
	if bl == 2 {
		goto q
	}
	i = 0
r:
	bs = m.G1
	aq = 0
	if base.B2i32(bs == aq)|base.B2i32(i == aq) != 0 {
		goto s
	}
	d = ai
t:
	bu = m.G1
	if bu != 0 {
		goto u
	}
	s = base.F64_gt(base.F64_abs(d), float64(1))
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	l = s
x:
	bw = m.G1
	if l != 0 {
		goto y
	}
	ar = 1
z:
	if ar != 0 {
		goto A
	}
	aD = l
B:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto C
	}
	n = base.F64_ne(d, float64(1))
D:
	if n != 0 {
		goto E
	}
	aE = 1
F:
	if aE != 0 {
		goto G
	}
	aa = n
H:
	cP = m.G1
	if cP == 0 {
		goto I
	}
	L = d
J:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	af = aa
L:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	a0 = af
	bb = L
N:
	dt = m.G1
	if dt == 0 {
		goto O
	}
	ag = a0
P:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	dH = *(*float64)(unsafe.Add(a, uint32(N)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = bj
	P = bk
	ai = dH
	goto p
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = p
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = P
	*(*float64)(unsafe.Add(a, uint32(ah)+8)) = q
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	m.StepsLeft = b
	return 0
q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	i = br
	goto r
s:
	m.StepsLeft = b - 1
	dI = Fn4470(m, P)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = O
		q = ai
		p = 0
		goto a
	}
	d = dI
	goto t
u:
	s = O
	goto v
w:
	if s != 0 {
		a0 = s
		bb = d
		goto N
	}
	l = base.F64_ne(d, float64(-1))
	goto x
y:
	ar = bw
	goto z
A:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto T
	}
	U = l
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	aD = U
	goto B
T:
	t = 0
	by = m.G1
	if by == 2 {
		goto W
	}
	aj = math.Float64frombits(uint64(0xfff0000000000000))
	as = t
	at = t
	au = t
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	Q = t
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	v = as
	w = at
	S = au
ab:
	bQ = m.G1
	aw = 0
	if base.B2i32(bQ == aw)|base.B2i32(Q == aw) != 0 {
		goto ac
	}
	e = v
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	T = w
af:
	bU = m.G1
	if bU == 0 {
		goto ag
	}
ah:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(Q == 1) != 0 {
		goto ai
	}
b:
	bY = m.G1
	if bY == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	b8 = m.G1
	if b8 == aC {
		o = l
		q = d
		p = aC
		goto a
	}
	U = aB
	goto U
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bC)))
	dJ = *(*float64)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aj = dJ
	as = bF
	at = bD
	au = bE
	goto X
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*float64)(unsafe.Add(a, uint32(x))) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = S
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aB = 0
	goto f
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	Q = bM
	goto Z
aa:
	bO = m.G0
	R = bO - 16
	m.G0 = R
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	bP = *(*int32)(unsafe.Add(a, _consts[56]))
	v = av
	w = bP
	S = R
	goto ab
ac:
	m.StepsLeft = b - 1
	bR = Fn2814(m, v, w, 4, 20)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ay = v
		az = w
		aA = 0
		goto g
	}
	e = bR
	goto ad
ae:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = aj
	T = base.B2i32(e == 0)
	goto af
ag:
	if T != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bV&8 != 0 {
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bX = m.G1
	if bX == ax {
		ay = e
		az = T
		aA = ax
		goto g
	}
	goto b
aj:
	m.G0 = S + 16
	aB = e
	goto f
V:
	m.StepsLeft = b
	return U
C:
	n = aD
	goto D
E:
	aE = ca
	goto F
G:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto ak
	}
	Z = n
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	aa = Z
	goto H
ak:
	y = 0
	cd = m.G1
	if cd == 2 {
		goto an
	}
	ak = math.Float64frombits(uint64(0x7ff0000000000000))
	aF = y
	aG = y
	aH = y
ao:
	cl = m.G1
	if cl == 2 {
		goto ap
	}
	V = y
aq:
	cs = m.G1
	if cs == 0 {
		goto ar
	}
	A = aF
	B = aG
	X = aH
as:
	cv = m.G1
	aJ = 0
	if base.B2i32(cv == aJ)|base.B2i32(V == aJ) != 0 {
		goto at
	}
	f = A
au:
	cy = m.G1
	if cy == 0 {
		goto av
	}
	Y = B
aw:
	cz = m.G1
	if cz == 0 {
		goto ax
	}
ay:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(V == 1) != 0 {
		goto az
	}
c:
	cD = m.G1
	if cD == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cN = m.G1
	if cN == 1 {
		o = n
		q = d
		p = 2
		goto a
	}
	Z = aO
	goto al
an:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ch)))
	dK = *(*float64)(unsafe.Add(a, uint32(z)))
	ci = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ak = dK
	aF = ck
	aG = ci
	aH = cj
	goto ao
i:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aN
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*float64)(unsafe.Add(a, uint32(C))) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = X
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	aO = 0
	goto h
ap:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	V = cr
	goto aq
ar:
	ct = m.G0
	W = ct - 16
	m.G0 = W
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aI
	cu = *(*int32)(unsafe.Add(a, _consts[56]))
	A = aI
	B = cu
	X = W
	goto as
at:
	m.StepsLeft = b - 1
	cw = Fn2814(m, A, B, 4, 20)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aL = A
		aM = B
		aN = 0
		goto i
	}
	f = cw
	goto au
av:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = ak
	Y = base.B2i32(f == 0)
	goto aw
ax:
	if Y != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cA&8 != 0 {
		goto c
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn6784(m, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cC = m.G1
	if cC == aK {
		aL = f
		aM = Y
		aN = aK
		goto i
	}
	goto c
aA:
	m.G0 = X + 16
	aO = f
	goto h
am:
	m.StepsLeft = b
	return Z
I:
	h = base.F64_abs(d)
	bc = base.I64_reinterpret_f64(d)
	aP = base.I32_wrap_i64(int64(uint64(bc)>>52)) & 2047
	if uint32(aP) <= 1021 {
		goto aB
	}
	a2 = base.F64_div(h, base.F64_sub(float64(1), h))
	c = base.F64_add(a2, a2)
aC:
	al = float64(0)
	r = base.I64_reinterpret_f64(c)
	if r <= 4601133429810003967 {
		goto aD
	}
	if uint64(r) <= 9218868437227405311 {
		goto j
	}
	K = c
e:
	ao = base.F64_mul(K, float64(0.5))
aE:
	if bc < 0 {
		goto aF
	}
	ba = ao
aG:
	L = ba
	goto J
aB:
	if uint32(aP) < 991 {
		ao = h
		goto aE
	}
	a1 = base.F64_add(h, h)
	c = base.F64_add(a1, base.F64_div(base.F64_mul(h, a1), base.F64_sub(float64(1), h)))
	goto aC
k:
	K = a9
	goto e
l:
	am = base.F64_div(j, base.F64_add(j, float64(2)))
	a8 = base.F64_mul(j, base.F64_mul(j, float64(0.5)))
	an = base.F64_mul(am, am)
	k = base.F64_mul(an, an)
	a9 = base.F64_add(base.F64_mul(a6, float64(0.6931471803691238)), base.F64_add(j, base.F64_sub(base.F64_add(base.F64_mul(am, base.F64_add(a8, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(an, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), a7), a8)))
	goto k
j:
	J = base.F64_add(c, float64(1))
	bd = base.I64_reinterpret_f64(J)
	D = base.I32_wrap_i64(int64(uint64(bd)>>32)) + 614242
	if uint32(D) <= 1129316351 {
		goto aH
	}
	a4 = al
aI:
	a5 = base.F64_convert_i32_s(int32(uint32(D)>>20) - 1023)
	j = base.F64_add(base.F64_reinterpret_i64(bd&4294967295|base.I64_extend_i32_u(D&1048575+1072079006)<<32), float64(-1))
	a6 = a5
	a7 = base.F64_add(base.F64_mul(a5, float64(1.9082149292705877e-10)), a4)
	goto l
aD:
	if 13830554455654793216 <= uint64(r) {
		goto aJ
	}
	if uint32(base.I32_wrap_i64(int64(uint64(r)>>31))) < 2034237440 {
		goto aK
	}
	if 13822319959671308288 <= uint64(r) {
		goto j
	}
	j = c
	a6 = al
	a7 = al
	goto l
aJ:
	if base.F64_eq(c, float64(-1)) != 0 {
		a9 = math.Float64frombits(uint64(0xfff0000000000000))
		goto k
	}
	K = base.F64_div(base.F64_sub(c, c), float64(0))
	goto e
aK:
	K = c
	goto e
aH:
	if 1074790399 < uint32(D) {
		goto aL
	}
	a3 = base.F64_sub(c, base.F64_add(J, float64(-1)))
aM:
	a4 = base.F64_div(a3, J)
	goto aI
aL:
	a3 = base.F64_add(base.F64_sub(c, J), float64(1))
	goto aM
aF:
	ba = base.F64_neg(ao)
	goto aG
K:
	E = 0
	cR = m.G1
	if cR == 2 {
		goto aN
	}
	ap = L
	aQ = E
	aR = E
	aS = E
aO:
	cZ = m.G1
	if cZ == 2 {
		goto aP
	}
	ab = E
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	G = aQ
	H = aR
	ad = aS
aS:
	c9 = m.G1
	aU = 0
	if base.B2i32(c9 == aU)|base.B2i32(ab == aU) != 0 {
		goto aT
	}
	g = G
aU:
	dc = m.G1
	if dc == 0 {
		goto aV
	}
	ae = H
aW:
	dd = m.G1
	if dd == 0 {
		goto aX
	}
aY:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ab == 1) != 0 {
		goto aZ
	}
d:
	dh = m.G1
	if dh == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dr = m.G1
	if dr == 1 {
		o = aa
		q = L
		p = 3
		goto a
	}
	af = aZ
	goto L
aN:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	dL = *(*float64)(unsafe.Add(a, uint32(F)))
	cW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ap = dL
	aQ = cY
	aR = cW
	aS = cX
	goto aO
n:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aY
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*float64)(unsafe.Add(a, uint32(I))) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ad
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	aZ = 0
	goto m
aP:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ab = c5
	goto aQ
aR:
	c7 = m.G0
	ac = c7 - 16
	m.G0 = ac
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aT
	c8 = *(*int32)(unsafe.Add(a, _consts[56]))
	G = aT
	H = c8
	ad = ac
	goto aS
aT:
	m.StepsLeft = b - 1
	da = Fn2814(m, G, H, 4, 20)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		aW = G
		aX = H
		aY = 0
		goto n
	}
	g = da
	goto aU
aV:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = ap
	ae = base.B2i32(g == 0)
	goto aW
aX:
	if ae != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if de&8 != 0 {
		goto d
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn6784(m, g)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dg = m.G1
	if dg == aV {
		aW = g
		aX = ae
		aY = aV
		goto n
	}
	goto d
a0:
	m.G0 = ad + 16
	aZ = g
	goto m
M:
	m.StepsLeft = b
	return af
O:
	du = *(*int32)(unsafe.Add(a, _consts[55]))
	ag = du
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16843097, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = ag
		q = bb
		p = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aH, aI, aJ, aK, aL, j, aM, aN, aO, aP, aQ, aR, e, k, c int32
	var af, ag, K, aS, aT, aU, aV, aW, aX, aY, l, aZ, C, n, a0, L int32
	var ah, a1, ai, N, aj, a2, a3, q, O, a4, ak, P, a5, a6, a7, a8 int32
	var a9, al, ba, bb, o, am, bc, bd, be, bf, bg, bh, bi, Q, bj, an int32
	var D, ao, bk, E, bl, ap, bm, bn, R, bo, r, aq, bp, bq, S, br int32
	var bs, ar, bt, as, bu, at, au, av, bv, bw, bx, by, bz, bA, aw, bB int32
	var bC, bD, T, bE, F, bF, ax, U, V, bG, ay, G, W, X, bH, bI int32
	var az, aA, aB, s, f, g, h, d, bJ, bK, H, bL, bM, bN, aC, bO int32
	var aD, i, bP, bQ, bR, t, bS, aE, bT, bU, bV, aF, Y, I, Z, bW int32
	var J, aa, ab, ac, ad, ae, bX, aG, bY, bZ, u, v, w, x, y, z int32
	var A, b0, b1, b2, b3, b4, b5, p, b6, b7, b8 int32
	B = 0
	aH = m.G1
	if aH == 2 {
		goto h
	}
	e = l0
	k = l1
	c = l2
	af = B
	ag = B
	K = B
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	l = B
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	C = af
	n = ag
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	q = C
	O = K
o:
	a4 = m.G1
	ak = 0
	if base.B2i32(a4 == ak)|base.B2i32(l == ak) != 0 {
		goto p
	}
	F = O
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	U = q
	V = F
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	G = e
	W = U
	X = V
c:
	bH = m.G1
	if bH != 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	az = base.B2i32(G == 1)
	aA = 0
	aB = bI
v:
	s = G
	f = az
	g = aA
	h = X
	d = aB
d:
	bJ = m.G1
	if bJ|f == 0 {
		J = s
		aa = d
		ab = c
		ac = f
		ad = g
		ae = h
		goto e
	}
	bK = m.G1
	if bK == 0 {
		goto w
	}
	H = s
x:
	bL = m.G1
	if bL|H != 0 {
		goto y
	}
	i = d >> 1
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	t = g
B:
	bS = m.G1
	aE = 0
	if base.B2i32(bS == aE)&base.B2i32(aE <= i) != 0 {
		Y = i
		I = c
		Z = t
		goto f
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	aF = c
D:
	Y = i
	I = aF
	Z = t
f:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	J = Y
	aa = d
	ab = I
	ac = f
	ad = Z
	ae = h
e:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aM
	k = aR
	c = aN
	af = aO
	ag = aP
	K = aQ
	goto i
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	l = aY
	goto k
l:
	C = base.B2i32(e <= 0)
	n = 1
	goto m
n:
	if C != 0 {
		U = C
		V = K
		goto s
	}
	L = 2
	ah = *(*int32)(unsafe.Add(a, uint32(e<<(uint(L)%32)+k-4)))
	a1 = m.G0
	ai = 16
	N = a1 - ai
	m.G0 = N
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	a3 = Fn6940(m, a2)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ai
	if a3 == 0 {
		G = e
		W = ah
		X = L
		goto c
	}
	q = ah
	O = L
	goto o
p:
	P = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	o = q
	am = P
J:
	bc = m.G1
	if bc == 2 {
		goto K
	}
	Q = P
L:
	bj = m.G1
	if bj == 0 {
		goto M
	}
	D = am
	ao = P
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	E = D
P:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(Q == ap) != 0 {
		goto Q
	}
	R = o
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	r = R
	aq = E
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
	S = aq
V:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(Q == 1) != 0 {
		goto W
	}
	as = r
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		u = e
		v = k
		w = c
		x = q
		y = n
		z = O
		A = 0
		goto a
	}
	F = T
	goto q
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	bb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o = ba
	am = bb
	goto J
g:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = av
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	T = 0
	goto b
K:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	Q = bi
	goto L
M:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	D = an
	ao = an & 32768
	goto N
O:
	if ao != 0 {
		r = o
		aq = D
		goto T
	}
	E = int32(uint32(D)>>16) & 15
	goto P
Q:
	m.StepsLeft = b - 1
	bm = Fn3097(m, o, E)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		at = o
		au = E
		av = 0
		goto g
	}
	R = bm
	goto R
S:
	T = R
	goto b
U:
	bq = *(*int32)(unsafe.Add(a, uint32(r+28)))
	S = bq
	goto V
W:
	m.StepsLeft = b - 1
	bs = Fn3097(m, r, S)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bt = m.G1
	if bt == ar {
		at = r
		au = S
		av = ar
		goto g
	}
	as = bs
	goto X
Y:
	T = as
	goto b
r:
	ax = e - 1
	if ax != 0 {
		G = ax
		W = q
		X = F
		goto c
	}
	s = 0
	f = 1
	g = n
	h = F
	d = 2
	goto d
t:
	if e < 0 {
		J = e
		aa = k
		ab = c
		ac = U
		ad = n
		ae = V
		goto e
	}
	ay = 2
	s = 0
	f = 1
	g = n
	h = ay
	d = ay
	goto d
u:
	az = W
	aA = n
	aB = k
	goto v
w:
	if g != 0 {
		Y = s
		I = c
		Z = g
		goto f
	}
	H = base.B2i32(d&1 == 0)
	goto x
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 1) != 0 {
		goto Z
	}
	aD = H
aa:
	i = aD
	goto z
Z:
	m.StepsLeft = b - 1
	bN = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bO = m.G1
	if bO == aC {
		u = H
		v = d
		w = c
		x = f
		y = g
		z = h
		A = aC
		goto a
	}
	aD = bN
	goto aa
A:
	m.StepsLeft = b - 1
	bQ = Fn4230(m, h)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = i
		v = d
		w = c
		x = f
		y = g
		z = h
		A = 2
		goto a
	}
	t = bQ
	goto B
C:
	m.StepsLeft = b - 1
	bU = Fn4379(m, c, i, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		u = i
		v = d
		w = c
		x = f
		y = t
		z = h
		A = 3
		goto a
	}
	aF = bU
	goto D
E:
	m.StepsLeft = b
	return I
F:
	aG = 1
	m.StepsLeft = b - 1
	Fn6954(m, J, 0, aG)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == aG {
		u = J
		v = aa
		w = ab
		x = ac
		y = ad
		z = ae
		A = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, aH, c int32
	var e, y, Y, Z, I, J, K, aI, aJ, aK, aL, aM, aN, aO, k, aP int32
	var aQ, aa, z, g, aR, ab, aS, ac, L, aT, aU, aV, aW, aX, ad, N int32
	var ae, aY, aZ, A, B, l, n, a0, a1, O, a2, a3, a4, a5, a6, af int32
	var a7, a8, o, ag, a9, ba, bb, bc, bd, be, bf, P, bg, ah, C, ai int32
	var bh, D, bi, aj, bj, bk, Q, bl, p, ak, bm, bn, R, bo, bp, al int32
	var bq, am, br, an, ao, ap, bs, bt, bu, bv, bw, bx, aq, by, bz, bA int32
	var S, ar, bB, E, bC, as, h, i, bD, bE, F, q, bF, G, bG, at int32
	var bH, bI, T, bJ, bK, au, bL, bM, bN, U, V, H, W, bO, X, bP int32
	var bQ, r, s, t, u, v, w, x, bR, bS, bT, bU, bV, bW, f, bX int32
	var bY, bZ int32
	_, _ = bH, bL
	j = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	e = l1
	y = l2
	Y = j
	Z = j
	I = j
	J = j
	K = j
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	k = j
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	z = Y
	g = Z
k:
	aR = m.G1
	if z != 0 {
		goto l
	}
	ab = 1
m:
	if ab != 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	A = z
	B = I
	l = J
	n = K
q:
	a0 = m.G1
	if n&base.B2i32(a0 == 0) != 0 {
		h = A
		i = B
		goto c
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	E = B
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	h = A
	i = E
c:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	F = c
	q = e
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	G = F
x:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	T = G
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
C:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	bN = m.G1
	if bN == 0 {
		goto F
	}
	U = T
	V = q
	H = h
	W = i
d:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aA
	e = aH
	y = aB
	Y = aC
	Z = aD
	I = aE
	J = aF
	K = aG
	goto g
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 32
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	k = aO
	goto i
j:
	aQ = m.G0
	aa = aQ - 16
	m.G0 = aa
	z = base.B2i32(0 < c)
	g = aa
	goto k
l:
	ab = aR
	goto m
n:
	aS = m.G1
	ac = 0
	if base.B2i32(aS == ac)|base.B2i32(k == ac) != 0 {
		goto J
	}
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	goto o
J:
	L = 1
	m.StepsLeft = b - 1
	Fn6954(m, c, L, L)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == L {
		r = c
		s = e
		t = z
		u = I
		v = J
		w = K
		x = 0
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aW = *(*int32)(unsafe.Add(a, uint32(c<<2+e-4)))
	aX = m.G0
	ad = 16
	N = aX - ad
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	aY = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aZ = Fn6940(m, aY)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ad
	A = c
	B = 2
	l = aW
	n = base.B2i32(aZ == 0)
	goto q
r:
	O = 0
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	o = l
	ag = O
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	P = O
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	C = ag
	ai = O
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	D = C
T:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(P == aj) != 0 {
		goto U
	}
	Q = o
V:
	bl = m.G1
	if bl == 0 {
		goto W
	}
	p = Q
	ak = D
X:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	R = ak
Z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(P == 1) != 0 {
		goto aa
	}
	am = p
ab:
	br = m.G1
	if br == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 1
	bB = m.G1
	if bB == ar {
		r = c
		s = e
		t = A
		u = B
		v = l
		w = n
		x = ar
		goto a
	}
	E = S
	goto s
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	o = a7
	ag = a8
	goto N
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ap
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	S = 0
	goto b
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	P = bf
	goto P
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ah
	ai = ah & 32768
	goto R
S:
	if ai != 0 {
		p = o
		ak = C
		goto X
	}
	D = int32(uint32(C)>>16) & 15
	goto T
U:
	m.StepsLeft = b - 1
	bj = Fn3097(m, o, D)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		an = o
		ao = D
		ap = 0
		goto e
	}
	Q = bj
	goto V
W:
	S = Q
	goto b
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(p+28)))
	R = bn
	goto Z
aa:
	m.StepsLeft = b - 1
	bp = Fn3097(m, p, R)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		an = p
		ao = R
		ap = al
		goto e
	}
	am = bp
	goto ab
ac:
	S = am
	goto b
t:
	as = c - 1
	if as != 0 {
		h = as
		i = E
		goto c
	}
	U = c
	V = e
	H = 0
	W = E
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	if h != 1 {
		U = c
		V = e
		H = h
		W = i
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	F = base.B2i32(c == 1)
	q = bE
	goto v
w:
	if F != 0 {
		T = F
		goto A
	}
	G = g + 12
	goto x
y:
	at = 1
	m.StepsLeft = b - 1
	bH = Fn4413(m, at, G)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == at {
		r = G
		s = q
		t = h
		u = i
		v = l
		w = n
		x = 2
		goto a
	}
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	goto C
D:
	au = 1
	m.StepsLeft = b - 1
	bL = Fn6978(m, y, 3297, au, g)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == au {
		r = T
		s = q
		t = h
		u = i
		v = l
		w = n
		x = 3
		goto a
	}
	goto E
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return y
G:
	X = 1
	m.StepsLeft = b - 1
	Fn6954(m, H, X, X)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == X {
		r = U
		s = V
		t = H
		u = W
		v = l
		w = n
		x = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	af = Fn4221(m, k, 108, 24)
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
	ao = Fn4221(m, n, 35, 40)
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
func Fn4634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, C, a3, a4, a5, j, ad, ae, a6, a7, a8 int32
	var a9, ba, bb, bc, af, bd, be, ag, ah, bf, bg, p, D, k, bh, ai int32
	var i, q, r, s, E, aj, F, ak, bi, al, am, G, bj, an, l, ao int32
	var ap, aq, ar, as, t, H, bk, bl, bm, I, at, bn, J, au, bo, av int32
	var u, aw, v, K, bp, bq, br, L, ax, bs, N, ay, bt, az, w, n int32
	var O, x, P, aA, Q, aB, bu, aC, R, bv, aD, aE, aF, f, S, bw int32
	var aG, g, bx, by, bz, bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, c, o, T, y, U, aH, aI, aJ, V, bL, bM, bN, bO, bP, bQ int32
	var bR, W, bS, bT, aK, bU, bV, bW, aL, aM, bX, bY, z, A, X, Y int32
	var bZ, aN, b0, b1, aO, b2, aP, b3, b4, aQ, b5, b6, b7, B, Z, aa int32
	var ab, b8, b9, aR, ca, aS, cb, aT, aU, aV, aW, aX, cc, cd, ce, cf int32
	var cg, ch, e, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ac, ct int32
	var cu, cv int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	j = l0
	ad = h
	ae = h
k:
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	af = h
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	p = ad
	D = h
	k = ae
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	S = p
q:
	bw = m.G1
	aG = 0
	if base.B2i32(bw == aG)|base.B2i32(af == aG) != 0 {
		goto r
	}
e:
	cm = m.G1
	if cm == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = a3
	ad = a5
	ae = a4
	goto k
u:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = k
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	m.StepsLeft = b
	return
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = bc
	goto m
n:
	be = m.G0
	ag = be - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j+128)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	p = bg
	D = bf
	k = ag
	goto o
p:
	if p == 0 {
		goto v
	}
	ai = p
	i = D
	q = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if uint32(r) < 2 {
		goto x
	}
	s = 0
	if uint32(i) < 2 {
		l = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if E <= 0 {
		l = s
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	F = aj
	ak = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if bi == l1 {
		goto z
	}
	al = ak - 1
	if al != 0 {
		F = F + 4
		ak = al
		goto y
	}
	l = s
b:
	ao = l | q&1
	ap = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if r != 0 {
		ai = r
		i = ap
		q = ao
		goto w
	}
	n = ap
	O = ao
f:
	x = 16817096
	if uint32(n) < 2 {
		f = x
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if P <= 0 {
		f = x
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = aA
	aB = P
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l1 == bu {
		goto B
	}
	aE = aB - 1
	if aE != 0 {
		Q = Q + 4
		aB = aE
		goto A
	}
	f = x
a:
	*(*int32)(unsafe.Add(a, uint32(k))) = l2
	S = f
	goto q
g:
	if aF&1 == 0 {
		goto e
	}
	f = 16839596
	goto a
v:
	n = D
	O = h
	goto f
x:
	if r != 1 {
		n = i
		O = q
		goto f
	}
	aq = 16817096
	ar = j + 236
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	t = 0
	if as == t {
		u = t
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(as+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(H+86))))
	if bk&32 != 0 {
		goto C
	}
	I = H
D:
	at = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if at == 0 {
		u = t
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I+24)))
	J = bn
	au = at
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if l1 != bo {
		goto F
	}
	u = 1
c:
	if u == 0 {
		f = aq
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ar)))
	v = 0
	if aw == v {
		w = v
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K+86))))
	if bp&32 != 0 {
		goto G
	}
	L = K
H:
	ax = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if ax == 0 {
		w = v
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L+24)))
	N = bs
	ay = ax
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 129 != bt {
		goto J
	}
	w = 1
d:
	if w != 0 {
		f = aq
		goto a
	}
	aF = q
	goto g
z:
	am = E
	G = aj
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if bj == 129 {
		l = s
		goto b
	}
	an = am - 1
	if an != 0 {
		am = an
		G = G + 4
		goto K
	}
	l = 1
	goto b
C:
	bl = *(*int32)(unsafe.Add(a, uint32(H+108)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	I = bm
	goto D
F:
	av = au - 1
	if av != 0 {
		J = J + 4
		au = av
		goto E
	}
	u = t
	goto c
G:
	bq = *(*int32)(unsafe.Add(a, uint32(K+108)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	L = br
	goto H
J:
	az = ay - 1
	if az != 0 {
		N = N + 4
		ay = az
		goto I
	}
	w = v
	goto d
B:
	aC = P
	R = aA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	if bv == 129 {
		f = x
		goto a
	}
	aD = aC - 1
	if aD != 0 {
		aC = aD
		R = R + 4
		goto L
	}
	aF = O
	goto g
r:
	g = 0
	bx = m.G1
	if bx == 2 {
		goto M
	}
	c = j
	o = g
	T = S
	y = k
	U = g
	aH = g
	aI = g
	aJ = g
	V = g
N:
	bL = m.G1
	if bL == 2 {
		goto O
	}
	W = g
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	z = o
	A = aH
	X = aI
	Y = aJ
R:
	bZ = m.G1
	aN = 0
	if base.B2i32(bZ == aN)|base.B2i32(W == aN) != 0 {
		goto S
	}
	aO = z
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	B = c
	Z = aO
	aa = U
	ab = V
V:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(W == 1) != 0 {
		goto W
	}
	aS = B
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
h:
	cl = m.G1
	if cl == 1 {
		goto u
	}
	goto e
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 36
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bC
	o = bK
	T = bD
	y = bE
	U = bF
	aH = bG
	aI = bH
	aJ = bI
	V = bJ
	goto N
i:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aX
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aW
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 36
	goto h
O:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	W = bR
	goto P
Q:
	bT = m.G0
	aK = bT - 16
	m.G0 = aK
	if o != 0 {
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bW = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aL = bV - bW
	aM = c + 144
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	bY = *(*int32)(unsafe.Add(a, uint32(c+180)))
	z = bY
	A = aK
	X = aL
	Y = bX
	goto R
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aL = bU
	aM = o + 8
	goto aa
S:
	m.StepsLeft = b - 1
	b0 = Fn3384(m, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aT = c
		aU = z
		aV = U
		aW = V
		aX = 0
		goto i
	}
	aO = b0
	goto T
U:
	aP = c + 240
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	b4 = b3 | 4096
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	aQ = c + 260
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b6 = *(*int32)(unsafe.Add(a, uint32(c+152)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	B = b7
	Z = aQ
	aa = b5
	ab = b6
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn2344(m, aa, ab, Y, X, B, T, y)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ca = m.G1
	if ca == aR {
		aT = B
		aU = Z
		aV = aa
		aW = ab
		aX = aR
		goto i
	}
	aS = b9
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS
	m.G0 = A + 16
	goto h
s:
	m.G0 = k + 16
	goto t
}
func Fn4727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, R, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, ad, g int32
	var b, r, z, A, D, s, E, ae, af, ag, ah, ai, aj, ak, j, al int32
	var am, F, k, l, an, G, ao, H, I, ap, aq, d, ar, t, as, B int32
	var at, au, h, av, J, n, aw, K, ax, ay, az, i, aA, aB, aC, L int32
	var N, o, p, aD, O, C, P, Q, aE, aF, aG, aH, u, v, w, x int32
	var y, aI, aJ, aK, aL, aM, aN, f, aO, aP, aQ int32
	q = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	b = l1
	r = l2
	z = l3
	A = l4
	D = q
	s = q
	E = q
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	j = q
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	k = D
	l = E
i:
	an = m.G1
	if k != 0 {
		goto j
	}
	G = 1
k:
	if G != 0 {
		goto l
	}
	O = g
	C = b
	P = k
	Q = s
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 3) != 0 {
		goto p
	}
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = W
	b = ad
	r = X
	z = Y
	A = Z
	D = aa
	s = ab
	E = ac
	goto e
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = y
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 32
	m.StepsLeft = c
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = ak
	goto g
h:
	am = m.G0
	F = am - 16
	m.G0 = F
	k = base.B2i32(b < 0)
	l = F
	goto i
j:
	G = an
	goto k
l:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(j == H) != 0 {
		goto s
	}
	d = k
t:
	ar = m.G1
	if ar != 0 {
		goto u
	}
	t = b + 1
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	h = t
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	n = g
z:
	aw = m.G1
	if n != 0 {
		goto A
	}
	K = 1
B:
	if K == 0 {
		o = n
		p = b
		goto b
	}
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	i = n
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
	N = b
F:
	o = i
	p = N
b:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	O = o
	C = p
	P = d
	Q = h
	goto m
s:
	I = 1
	m.StepsLeft = c - 1
	ap = Fn2827(m, I, 16)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == I {
		u = g
		v = b
		w = k
		x = s
		y = 0
		goto a
	}
	d = ap
	goto t
u:
	t = s
	goto v
w:
	B = 1
	m.StepsLeft = c - 1
	at = Fn2827(m, t, B)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == B {
		u = g
		v = b
		w = d
		x = t
		y = B
		goto a
	}
	h = at
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if g == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, h, g, b)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(J)
	n = z & 4
	goto z
A:
	K = aw
	goto B
C:
	m.StepsLeft = c - 1
	ay = Fn4711(m, d)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		u = n
		v = b
		w = d
		x = h
		y = 2
		goto a
	}
	i = ay
	goto D
E:
	if i == 1 {
		o = i
		p = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	if A != aB {
		o = i
		p = b
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	if r == aC {
		o = i
		p = b
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	N = L
	goto F
G:
	m.G0 = l + 16
	m.StepsLeft = c
	return d
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	goto o
p:
	m.StepsLeft = c - 1
	Fn2365(m, 16875160, l)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = O
		v = C
		w = P
		x = Q
		y = 3
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aD, aE, aF, aG, aH, d, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var c, C, D, o, E, U, V, W, X, aR, aS, aT, aU, aV, aW, aX int32
	var p, aY, aZ, Y, q, Z, aa, ab, a0, a1, F, a2, ac, G, H, j int32
	var k, a3, a4, a5, r, a6, ad, I, a7, ae, a8, a9, ba, s, bb, bc int32
	var bd, be, bf, bg, af, bh, bi, t, J, bj, bk, bl, bm, bn, bo, bp int32
	var bq, ag, br, bs, ah, bt, bu, bv, bw, bx, by, bz, ai, bA, bB, bC int32
	var aj, ak, bD, l, bE, bF, bG, al, am, bH, an, ao, ap, K, aq, bI int32
	var u, bJ, L, bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, n, i, v, w, x, y, N, ar, bX, bY, bZ, b0, b1, b2, b3 int32
	var O, b4, b5, z, as, b6, b7, b8, at, b9, A, au, av, ca, aw, ax int32
	var cb, cc, P, cd, B, ce, cf, ay, cg, az, ch, aA, aB, ci, cj, ck int32
	var cl, cm, cn, g, co, cp, cq, Q, cr, aC, cs, R, S, T, ct, cu int32
	var cv, cw, cx, cy, e, cz, cA, cB int32
	h = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	c = l0
	C = l1
	D = l2
	o = l3
	E = l4
	U = h
	V = h
	W = h
	X = h
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	p = h
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	ac = h
	G = U
	H = V
	j = W
	k = X
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	r = H
m:
	a6 = m.G1
	if r != 0 {
		goto n
	}
	ad = 1
o:
	I = 0
	a7 = m.G1
	if base.B2i32(a7 == I)|base.B2i32(p == I) != 0 {
		goto p
	}
	ae = I
q:
	if ae != 0 {
		goto r
	}
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	s = r
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	l = c
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	an = l
	ao = s
y:
	ap = an
	K = ao
z:
	if o != 2 {
		goto A
	}
	aq = 0
B:
	bI = m.G1
	if bI != 0 {
		goto C
	}
	u = aq
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
	aC = u
F:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 36
	aH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = aI
	C = aJ
	D = aK
	o = aL
	E = aM
	U = aQ
	V = aN
	W = aO
	X = aP
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = T
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 36
	m.StepsLeft = b
	return 0
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	p = aX
	goto i
j:
	aZ = m.G0
	Y = 16
	q = aZ - Y
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	aa = c + 20
	ab = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+Y))))
	if a0&1 == ab {
		goto H
	}
	F = aa
I:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	ac = base.B2i32(a2&8 == 0)
	G = Z
	H = ab
	j = q
	k = F
	goto k
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = a1
	goto I
l:
	if ac != 0 {
		ap = c
		K = H
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	r = a5 & 64
	goto m
n:
	ad = a6
	goto o
p:
	ae = ad
	goto q
r:
	m.StepsLeft = b - 1
	Fn4760(m, c, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		R = c
		S = r
		T = 0
		goto a
	}
	goto s
t:
	ba = *(*int32)(unsafe.Add(a, _consts[57]))
	s = ba
	goto u
v:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	t = c
	J = s
K:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto L
	}
	ag = 0
M:
	if base.B2i32(bj == 0)|base.B2i32(ag == 0) != 0 {
		goto N
	}
	ah = t
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bD = m.G1
	if bD == ak {
		R = c
		S = s
		T = ak
		goto a
	}
	l = aj
	goto w
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t = bh
	J = bi
	goto K
Q:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = J
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	aj = 0
	goto c
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ag = bq
	goto M
N:
	m.StepsLeft = b - 1
	br = Fn6838(m, t, J, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto Q
	}
	ah = br
	goto O
P:
	aj = ah
	goto c
x:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bF&32 != 0 {
		goto R
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l+20)))
	al = bG
S:
	am = al + 4
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bH
	goto y
R:
	al = l + 12
	goto S
A:
	aq = o
	goto B
C:
	u = ap
	goto D
E:
	L = 0
	bK = m.G1
	if bK == 2 {
		goto T
	}
	n = G
	i = k
	v = C
	w = D
	x = E
	y = u
	N = K
	ar = L
U:
	bX = m.G1
	if bX == 2 {
		goto V
	}
	O = L
W:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto X
	}
	z = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if as != 3 {
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+20)))
	z = b8
	goto Y
b:
	cr = m.G1
	if cr == 1 {
		R = u
		S = K
		T = 2
		goto a
	}
	aC = Q
	goto F
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	n = bP
	i = bQ
	v = bR
	w = bS
	x = bT
	y = bU
	N = bV
	ar = bW
	goto U
d:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	Q = 0
	goto b
V:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	O = b3
	goto W
X:
	A = ar
	au = L
aa:
	if au != 0 {
		goto ab
	}
	av = 1
ac:
	if av != 0 {
		goto ad
	}
	B = n
ae:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(O == 1) != 0 {
		goto af
	}
	az = B
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	A = at
	au = base.B2i32(b9&1 == 0)
	goto aa
ai:
	at = 10
	goto e
Z:
	if as == 2 {
		goto ai
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	at = b6
	goto e
ab:
	av = b4
	goto ac
ad:
	ca = m.G1
	aw = 0
	if base.B2i32(ca == aw)|base.B2i32(O == aw) != 0 {
		goto aj
	}
	P = n
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	B = P
	goto ae
aj:
	ax = 0
	m.StepsLeft = b - 1
	cb = Fn7192(m, n, i, A, v, w, x, y, ax)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aA = n
		aB = ax
		goto d
	}
	P = cb
	goto ak
al:
	Q = P
	goto b
af:
	m.StepsLeft = b - 1
	cf = Fn7193(m, B, i, A, v, w, x, y, N)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cg = m.G1
	if cg == ay {
		aA = B
		aB = ay
		goto d
	}
	az = cf
	goto ag
ah:
	Q = az
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 8
	m.G0 = j + 16
	m.StepsLeft = b
	return aC
}
func Fn4814(m *base.Module, l0 int32) int32 {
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
	if z == 17997408 {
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
	Fn2371(m, f, 17997408)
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
	A = 16951432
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
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	O = br
	goto T
U:
	ap = 0
	m.StepsLeft = b - 1
	bt = Fn5906(m, O, A, N, ap)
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
	b3 = Fn4447(m, d, 5, 16845851, 3377)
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
	b7 = Fn5987(m, S, W)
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
	aa = 16914452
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
	cF = Fn5794(m, Z, aa, r)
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
	Fn2372(m, s, 16864814)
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
func Fn5001(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, L, N, O, P, Q, i, R, S, T, p, q, r, U, V, W int32
	var X, Y, Z, aa, s, ab, ac, t, ad, j, e, d, ae, u, v, af int32
	var ag, ah, w, x, ai, aj, y, k, z, l, f, ak, A, B, al, am int32
	var an, ao, ap, C, aq, ar, D, E, as, at, au, av, aw, ax, ay, F int32
	var az, aA, aB, g, n, aC, G, aD, aE, H, aF, aG, aH, aI, aJ, aK int32
	var aL, I, aM, aN, aO, J, aP, K, aQ, h, aR, aS, aT, aU, aV, aW int32
	var aX, aY, o, aZ, a0, a1 int32
	c = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	p = c
	q = c
	r = c
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	s = c
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	j = p
	e = q
	d = r
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	l = j
	f = e
j:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(s == A) != 0 {
		goto k
	}
	K = l
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
n:
	h = f
a:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = T
	q = R
	r = S
	goto d
p:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	m.StepsLeft = b
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = aa
	goto f
g:
	ac = m.G0
	t = ac - 16
	m.G0 = t
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	j = ad
	e = 18649488
	d = t
	goto h
i:
	if j != 0 {
		h = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u+28)))
	af = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	if af == ah {
		h = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	if w != 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	ai = *(*int32)(unsafe.Add(a, uint32(x+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	y = aj
r:
	k = y + 304
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		h = k
		goto a
	}
	l = z
	f = k
	goto j
q:
	y = w
	goto r
k:
	B = 0
	al = m.G1
	if al == 2 {
		goto s
	}
	D = B
	E = c
t:
	as = m.G1
	if as == 2 {
		goto u
	}
	F = B
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	g = D
	n = E
x:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(F == G) != 0 {
		goto y
	}
	H = g
z:
	aF = m.G1
	if aF == 0 {
		J = H
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		goto p
	}
	K = J
	goto l
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aq
	E = ar
	goto t
A:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	J = 0
	goto b
u:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, _consts[58]))
	aB = *(*int32)(unsafe.Add(a, _consts[59]))
	g = aB
	n = aA
	goto x
y:
	m.StepsLeft = b - 1
	aD = Fn3443(m, g, 131074, n, 16914259)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto A
	}
	H = aD
	goto z
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aS
}
func Fn5002(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, L, N, O, P, Q, i, R, S, T, p, q, r, U, V, W int32
	var X, Y, Z, aa, s, ab, ac, t, ad, j, e, d, ae, u, v, af int32
	var ag, ah, w, x, ai, aj, y, k, z, l, f, ak, A, B, al, am int32
	var an, ao, ap, C, aq, ar, D, E, as, at, au, av, aw, ax, ay, F int32
	var az, aA, aB, g, n, aC, G, aD, aE, H, aF, aG, aH, aI, aJ, aK int32
	var aL, I, aM, aN, aO, J, aP, K, aQ, h, aR, aS, aT, aU, aV, aW int32
	var aX, aY, o, aZ, a0, a1 int32
	c = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	p = c
	q = c
	r = c
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	s = c
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	j = p
	e = q
	d = r
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	l = j
	f = e
j:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(s == A) != 0 {
		goto k
	}
	K = l
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
n:
	h = f
a:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = T
	q = R
	r = S
	goto d
p:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	m.StepsLeft = b
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = aa
	goto f
g:
	ac = m.G0
	t = ac - 16
	m.G0 = t
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	j = ad
	e = 18649492
	d = t
	goto h
i:
	if j != 0 {
		h = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u+28)))
	af = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	if af == ah {
		h = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	if w != 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	ai = *(*int32)(unsafe.Add(a, uint32(x+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	y = aj
r:
	k = y + 308
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		h = k
		goto a
	}
	l = z
	f = k
	goto j
q:
	y = w
	goto r
k:
	B = 0
	al = m.G1
	if al == 2 {
		goto s
	}
	D = B
	E = c
t:
	as = m.G1
	if as == 2 {
		goto u
	}
	F = B
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	g = D
	n = E
x:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(F == G) != 0 {
		goto y
	}
	H = g
z:
	aF = m.G1
	if aF == 0 {
		J = H
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		goto p
	}
	K = J
	goto l
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aq
	E = ar
	goto t
A:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	J = 0
	goto b
u:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, _consts[58]))
	aB = *(*int32)(unsafe.Add(a, _consts[48]))
	g = aB
	n = aA
	goto x
y:
	m.StepsLeft = b - 1
	aD = Fn3443(m, g, 10, n, 16914268)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto A
	}
	H = aD
	goto z
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aS
}
func Fn5084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bv, bw, bx, by, bz, j, bA, bB, bC, bD, bE, bF, v, ay, e int32
	var L, az, aA, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, w, bP, aB int32
	var aC, aD, g, d, N, O, bQ, aE, P, bR, bS, bT, bU, bV, Q, bW int32
	var bX, bY, c, aF, aG, bZ, b0, b1, b2, b3, b4, b5, x, b6, b7, aH int32
	var y, n, b8, z, b9, R, ca, aI, cb, S, T, cc, aJ, cd, ce, A int32
	var cf, B, cg, ch, aK, ci, aL, C, U, cj, V, aM, ck, cl, W, cm int32
	var cn, co, X, Y, Z, cp, cq, cr, cs, ct, cu, aa, cv, cw, cx, aN int32
	var cy, D, cz, cA, aO, cB, f, cC, cD, aP, cE, aQ, ab, cF, cG, cH int32
	var cI, cJ, ac, cK, cL, cM, h, ad, ae, cN, cO, cP, cQ, cR, cS, cT int32
	var af, cU, aR, cV, cW, i, cX, ag, cY, ah, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, E, a0, cZ, ai, c0, c1, a1, c2, c3, a2, a3, a4, a5, c4 int32
	var c5, c6, c7, c8, c9, aj, da, db, dc, a6, dd, o, de, F, df, a7 int32
	var ak, al, G, a8, a9, ba, bb, bc, am, bd, be, an, bf, bg, ao, bh int32
	var bi, dg, H, dh, di, ap, aq, dj, bj, dk, p, I, dl, bk, dm, ar int32
	var dn, do, dp, dq, dr, bl, ds, dt, bm, as, du, dv, dw, dx, dy, dz int32
	var dA, bn, dB, dC, at, dD, bo, dE, dF, J, dG, bp, dH, dI, au, av int32
	var dJ, dK, dL, dM, dN, dO, bq, dP, dQ, dR, br, dS, aw, dT, K, dU int32
	var ax, dV, dW, dX, bs, bt, dY, q, r, s, t, dZ, d0, d1, d2, d3 int32
	var d4, l, d5, d6, d7 int32
	var bu int64
	u = 0
	bv = m.G1
	if bv == 2 {
		goto l
	}
	v = l0
	ay = l1
	e = l2
	L = u
	az = u
	aA = u
m:
	bG = m.G1
	if bG == 2 {
		goto n
	}
	k = u
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	g = v
	d = ay
	N = az
	O = aA
q:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(k == aE) != 0 {
		goto r
	}
	D = L
s:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	f = D
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
w:
	cD = m.G1
	if g != 0 {
		goto x
	}
	aP = 1
y:
	if aP != 0 {
		goto z
	}
	F = g
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	ap = F
	aq = e
d:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	p = ap
	I = aq
D:
	dl = m.G1
	if p != 0 {
		goto E
	}
	bk = 1
F:
	if bk != 0 {
		goto G
	}
	K = p
H:
	dU = m.G1
	if dU != 0 {
		goto I
	}
	ax = d + 16
J:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	bs = K
L:
	bt = bs
M:
	dY = m.G1
	if dY == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = bA
	ay = bF
	e = bB
	L = bC
	az = bD
	aA = bE
	goto m
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = t
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = O
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	m.StepsLeft = b
	return 0
n:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto o
p:
	bO = m.G0
	w = bO - 32
	m.G0 = w
	bP = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = v
	aC = aB + 292
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	g = aD
	d = w
	N = aB
	O = aC
	goto q
r:
	P = 0
	bR = m.G1
	if bR == 2 {
		goto O
	}
	c = e
	aF = P
	aG = P
P:
	bZ = m.G1
	if bZ == 2 {
		goto Q
	}
	x = P
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	y = aF
	n = aG
T:
	b8 = m.G1
	if b8 == 0 {
		goto U
	}
	z = y
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	T = z
X:
	cc = m.G1
	aJ = 0
	if base.B2i32(cc == aJ)|base.B2i32(x == aJ) != 0 {
		goto Y
	}
	A = T
Z:
	cf = m.G1
	if base.B2i32(cf == 0)&base.B2i32(A == 2) != 0 {
		V = c
		aM = A
		goto aa
	}
	B = A
ab:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(x == 1) != 0 {
		goto ac
	}
	aL = c
ad:
	C = aL
	U = B
e:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	V = C
	aM = U
aa:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	W = V
ag:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(x == 2) != 0 {
		goto ah
	}
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		q = g
		r = e
		s = L
		t = 0
		goto a
	}
	D = aN
	goto s
O:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = bW
	aF = bY
	aG = bX
	goto P
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = n
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aN = 0
	goto f
Q:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	x = b5
	goto R
S:
	b7 = m.G0
	aH = b7 - 16
	m.G0 = aH
	y = base.B2i32(c&255 == 14)
	n = aH
	goto T
U:
	if y != 0 {
		C = c
		U = y
		goto e
	}
	z = base.B2i32(c == 0)
	goto V
W:
	if z != 0 {
		S = z
		goto c
	}
	R = c & 3
	if R != 0 {
		S = R
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&31 == 20 {
		C = c
		U = R
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(aI&31 != 5)
	if aI&31 != 5 {
		S = cb
		goto c
	}
	B = c
	goto ab
c:
	T = S
	goto X
Y:
	m.StepsLeft = b - 1
	cd = Fn4449(m, c, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		X = c
		Y = T
		Z = 0
		goto b
	}
	A = cd
	goto Z
ac:
	m.StepsLeft = b - 1
	ch = Fn6297(m, B)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ci = m.G1
	if ci == aK {
		X = c
		Y = B
		Z = aK
		goto b
	}
	aL = ch
	goto ad
ae:
	m.G0 = n + 16
	aN = C
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	W = cl
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16845794, n)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		X = W
		Y = aM
		Z = 2
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	cA = Fn6285(m, D)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cB = m.G1
	if cB == aO {
		q = g
		r = e
		s = D
		t = aO
		goto a
	}
	f = cA
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	goto w
x:
	aP = cD
	goto y
z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 2) != 0 {
		goto ak
	}
	o = g
al:
	de = m.G1
	if de == 0 {
		goto am
	}
	F = o
	goto A
ak:
	aQ = 2
	ab = 0
	cF = m.G1
	if cF == aQ {
		goto an
	}
	h = aQ
	ad = ab
	ae = ab
ao:
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	af = ab
aq:
	cU = m.G1
	aR = 0
	if base.B2i32(cU == aR)|base.B2i32(af == aR) != 0 {
		goto ar
	}
	i = ae
as:
	cX = m.G1
	if cX == 0 {
		goto at
	}
	ag = ad
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	E = h
	a0 = ag
aw:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
	a1 = E
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
g:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		q = g
		r = e
		s = f
		t = 2
		goto a
	}
	o = a6
	goto al
an:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	h = cK
	ad = cL
	ae = cM
	goto ao
i:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a5
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a4
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	a6 = 0
	goto h
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	af = cT
	goto aq
ar:
	m.StepsLeft = b - 1
	cV = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		a2 = h
		a3 = ad
		a4 = ae
		a5 = 0
		goto i
	}
	i = cV
	goto as
at:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(i))) = bu
	ag = base.B2i32(h <= 0)
	goto au
av:
	if ag != 0 {
		goto g
	}
	ah = 2
	aS = 3
	aT = int32(uint32(h) >> (uint(aS) % 32))
	aU = aT | int32(uint32(int32(uint32(h)>>(uint(ah)%32))|h|aT)>>(uint(ah)%32))
	aV = 4
	aW = aU | int32(uint32(aU)>>(uint(aV)%32))
	aX = aW | int32(uint32(aW)>>8)
	aY = int32(uint32(aX) >> 16)
	aZ = (aX|aY)<<(uint(ah)%32) + aV
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	E = aZ << (uint(aS) % 32)
	a0 = aY
	goto aw
ax:
	ai = 1
	m.StepsLeft = b - 1
	c0 = Fn2827(m, ai, E)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == ai {
		a2 = E
		a3 = a0
		a4 = i
		a5 = ai
		goto i
	}
	a1 = c0
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1
	goto g
aA:
	a6 = i
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	ap = o
	aq = e
	goto d
B:
	a7 = d + 12
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if al <= ak {
		H = ak
		goto j
	}
	if 174 < uint32(f) {
		goto aB
	}
	G = f
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	a9 = 2
	ba = a8 + al<<(uint(a9)%32)
	bb = 1
	bc = al - bb
	am = G & bc
	bd = *(*int32)(unsafe.Add(a, uint32(ba+am<<(uint(a9)%32))))
	if G != int32(uint32(bd)>>(uint(bb)%32)) {
		goto aD
	}
	bi = am
aE:
	dg = *(*int32)(unsafe.Add(a, uint32(a8+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dg
	H = 1
j:
	dh = base.B2i32(H == 0)
	if H == 0 {
		ap = dh
		aq = a7
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = di
	goto M
aB:
	G = int32(uint32(f) >> 4)
	goto aC
aD:
	be = am
	an = 1
	bf = bd
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf&1 == 0 {
		H = ak
		goto j
	}
	bg = 1
	ao = (be + an) & bc
	bh = *(*int32)(unsafe.Add(a, uint32(ba+ao<<2)))
	if G != int32(uint32(bh)>>(uint(bg)%32)) {
		be = ao
		an = an + bg
		bf = bh
		goto aF
	}
	bi = ao
	goto aE
C:
	bj = N + 296
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	p = dk
	I = bj
	goto D
E:
	bk = dl
	goto F
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 3) != 0 {
		goto aG
	}
	aw = p
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
aJ:
	K = aw
	goto H
aG:
	ar = 0
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	bm = ar
	as = ar
aL:
	du = m.G1
	if du == 2 {
		goto aM
	}
	bn = ar
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	at = bm
aP:
	dD = m.G1
	bo = 0
	if base.B2i32(dD == bo)|base.B2i32(bn == bo) != 0 {
		goto aQ
	}
	J = as
aR:
	dG = m.G1
	if dG == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		q = p
		r = I
		s = f
		t = 3
		goto a
	}
	aw = br
	goto aH
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = ds
	as = dt
	goto aL
aT:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = at
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = as
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	br = 0
	goto k
aM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bn = dA
	goto aN
aO:
	dC = *(*int32)(unsafe.Add(a, _consts[60]))
	at = dC
	goto aP
aQ:
	m.StepsLeft = b - 1
	dE = Fn2825(m, at, 24, 18007488)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aT
	}
	J = dE
	goto aR
aS:
	bp = J + 20
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if dH&1 == 0 {
		goto aU
	}
	au = bp
aV:
	av = au + 16
	*(*int32)(unsafe.Add(a, uint32(au+20))) = av
	*(*int32)(unsafe.Add(a, uint32(av))) = av
	br = J
	goto k
aU:
	dI = *(*int32)(unsafe.Add(a, uint32(bp)))
	au = dI
	goto aV
aI:
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	goto aJ
I:
	ax = I
	goto J
K:
	m.StepsLeft = b - 1
	dW = Fn6386(m, K, 3058, ax)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		q = K
		r = ax
		s = f
		t = 4
		goto a
	}
	bs = dW
	goto L
N:
	m.G0 = d + 32
	m.StepsLeft = b
	return bt
}
func Fn5096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, U, V, W, X, Y, d, Z, aa, ab, ac, ad, A, o, c, e int32
	var B, ae, af, ag, ah, ai, aj, ak, C, al, am, D, p, f, an, ao int32
	var q, r, E, j, ap, F, g, k, aq, G, s, ar, H, t, u, v int32
	var w, as, I, at, au, x, J, av, K, L, N, aw, y, O, ax, ay int32
	var az, aA, z, P, h, l, Q, aB, aC, aD, aE, R, S, T, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, i, aO, aP, aQ int32
	n = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	A = l0
	o = l1
	c = l2
	e = n
	B = n
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	C = n
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	p = A
	f = B
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	u = p
	v = o
	w = e
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(C == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	x = v
	J = w
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = Z
	o = aa
	c = ab
	e = ad
	B = ac
	goto g
s:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	m.StepsLeft = b
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	C = ak
	goto i
j:
	am = m.G0
	D = am - 16
	m.G0 = D
	p = base.B2i32(c == 0)
	f = D
	goto k
l:
	if p != 0 {
		j = e
		goto b
	}
	if c&3 != 0 {
		j = e
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 12 {
		j = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17998848 {
		x = o
		J = q
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if E != 0 {
		r = E
		goto t
	}
	j = q
b:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	g = c + 4
a:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto u
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aq&8220 != 0 {
		goto v
	}
	H = k
w:
	t = H
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = ap
	v = t
	w = j
	goto m
c:
	switch c {
	case 0:
		g = 18652948
		goto a
	default:
	case 2:
		goto y
	case 6:
		goto z
	}
	if c&1 != 0 {
		goto A
	}
	F = 18654428
B:
	g = F
	goto a
z:
	g = 18652944
	goto a
y:
	g = 18652940
	goto a
A:
	F = 18652876
	goto B
u:
	t = 0
	goto x
v:
	G = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(G+20)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if ar&8220 != 0 {
		G = s
		goto C
	}
	H = s
	goto w
n:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16930315, f)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto s
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	K = 20
	L = c + K
	N = *(*int32)(unsafe.Add(a, uint32(x+K)))
	if J&1 == 0 {
		goto D
	}
	y = L
E:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if O != 0 {
		goto F
	}
G:
	aA = *(*int32)(unsafe.Add(a, uint32(N+120)))
	if aA != 10 {
		goto d
	}
	z = N + 108
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if P == z {
		goto d
	}
	h = P
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = h - 8
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if aB != aC {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h-4)))
	aE = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aD != aE {
		goto e
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(h+R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(l+R))) = S
	m.StepsLeft = b - 1
	Fn2967(m, Q)
	a = m.M
	b = m.StepsLeft
e:
	if l != z {
		h = l
		goto H
	}
d:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if T != 0 {
		goto I
	}
J:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
D:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	y = aw
	goto E
F:
	ax = *(*int32)(unsafe.Add(a, uint32(O+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+320))) = uint8(az)
	goto G
I:
	aF = *(*int32)(unsafe.Add(a, uint32(T+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+320))) = uint8(aH)
	goto J
}
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aq = Fn5017(m, c, w)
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
	ax = Fn5007(m, c, h)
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
	Fn5011(m, h, 16957794, r)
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
	aE = Fn5017(m, z, A)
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
	aJ = Fn5007(m, i, s)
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
	Fn5011(m, s, 16957763, e)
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
func Fn5182(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ap, aq, ar, as, at, e, au, av, aw, ax, ay, az, c, C, D int32
	var h, E, F, aA, aB, aC, aD, aE, aF, aG, i, aH, j, y, aI, aJ int32
	var G, aK, aL, aM, H, aN, l, z, A, n, aO, I, aP, aQ, aR, aS int32
	var aT, aU, aV, o, aW, aX, aY, aZ, a0, a1, a2, a3, J, a4, a5, K int32
	var a6, L, a7, a8, a9, ba, bb, N, bc, bd, be, bf, bg, O, bh, f int32
	var P, bi, p, bj, bk, bl, Q, bm, R, q, bn, bo, bp, S, bq, r int32
	var br, bs, bt, bu, bv, bw, bx, by, s, bz, bA, bB, bC, bD, bE, bF int32
	var bG, T, bH, bI, U, bJ, V, bK, bL, bM, bN, bO, W, bP, bQ, bR int32
	var bS, bT, X, bU, k, Y, bV, t, bW, bX, bY, bZ, Z, aa, b0, b1 int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, B, u int32
	var v, w, x, b2, b3, b4, b5, b6, b7, g, b8, b9, ca int32
	d = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	c = l0
	C = d
	D = d
	h = d
	E = d
	F = d
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	i = d
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	l = C
	z = D
	A = E
	n = F
i:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(i == I) != 0 {
		goto j
	}
	f = l
k:
	P = 1
	bi = m.G1
	if bi != 0 {
		goto l
	}
	p = base.B2i32(f&P == 0)
m:
	bj = m.G1
	if p|bj == 0 {
		q = f >> (uint(P) % 32)
		goto n
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	R = p
p:
	q = R
n:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	r = f
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	k = r
t:
	Y = 1
	bV = m.G1
	if bV != 0 {
		goto u
	}
	t = base.B2i32(k&Y == 0)
v:
	bW = m.G1
	if t|bW == 0 {
		aa = k >> (uint(Y) % 32)
		goto w
	}
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
	Z = t
y:
	aa = Z
w:
	b0 = m.G1
	if b0 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = au
	C = az
	D = av
	h = aw
	E = ax
	F = ay
	goto e
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = x
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	m.StepsLeft = b
	return 0
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	i = aG
	goto g
h:
	j = 0
	y = base.B2i32(c&3 == j) & base.B2i32(c != j)
	aI = base.B2i32(y == j)
	if y == j {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(uint32(aJ) >> 31)
B:
	aK = *(*int32)(unsafe.Add(a, _consts[45]))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if aL&4064 != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+20)))
	H = aM
D:
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	l = aN
	z = aI
	A = y
	n = aK + G
	goto i
A:
	G = j
	goto B
C:
	H = c + 16
	goto D
j:
	aP = m.G1
	if aP == 2 {
		goto E
	}
	o = l
F:
	aW = m.G1
	aX = m.G1
	if aX == 2 {
		goto G
	}
	J = 0
H:
	if base.B2i32(aW == 0)|base.B2i32(J == 0) != 0 {
		goto I
	}
	K = o
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G1
	if bh == 1 {
		u = l
		v = z
		w = h
		x = 0
		goto a
	}
	f = O
	goto k
E:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	o = aV
	goto F
L:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + N
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = o
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + N
	O = 0
	goto b
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	J = a3
	goto H
I:
	m.StepsLeft = b - 1
	a4 = Fn3077(m, o, 1924)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto L
	}
	K = a4
	goto J
K:
	L = 1
	O = K<<(uint(L)%32) | L
	goto b
l:
	p = z
	goto m
o:
	m.StepsLeft = b - 1
	bl = Fn4254(m, f)
	a = m.M
	b = m.StepsLeft
	Q = 1
	bm = m.G1
	if bm == Q {
		u = f
		v = p
		w = h
		x = Q
		goto a
	}
	R = bl
	goto p
q:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bo&4064 != 0 {
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	S = bp
N:
	bq = *(*int32)(unsafe.Add(a, uint32(S+4)))
	r = bq
	goto r
M:
	S = c + 16
	goto N
s:
	bs = m.G1
	if bs == 2 {
		goto O
	}
	s = r
P:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto Q
	}
	T = 0
R:
	if base.B2i32(bz == 0)|base.B2i32(T == 0) != 0 {
		goto S
	}
	U = s
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = m.G1
	if bU == 1 {
		u = r
		v = q
		w = h
		x = 2
		goto a
	}
	k = X
	goto t
O:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	s = by
	goto P
V:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + W
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = s
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + W
	X = 0
	goto c
Q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	T = bG
	goto R
S:
	m.StepsLeft = b - 1
	bH = Fn3077(m, s, 1924)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto V
	}
	U = bH
	goto T
U:
	V = 1
	X = U<<(uint(V)%32) | V
	goto c
u:
	t = h
	goto v
x:
	m.StepsLeft = b - 1
	bY = Fn4254(m, k)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		u = k
		v = q
		w = t
		x = 3
		goto a
	}
	Z = bY
	goto y
z:
	if A != 0 {
		goto W
	}
	ab = 0
X:
	ac = n + q
	ad = int32(uint32(ac*-862048943)>>15) | ac*1520566272 ^ n
	ae = int32(uint32(ad*461845907)>>21) | ad*967612416
	af = ae + aa
	ag = int32(uint32(af*-862048943)>>15) | af*1520566272 ^ ae
	ah = int32(uint32(ag*461845907)>>21) | ag*967612416
	ai = ah + ab
	aj = int32(uint32(ai*-862048943)>>15) | ai*1520566272 ^ ah
	ak = int32(uint32(aj*461845907)>>21) | aj*967612416
	al = 16
	am = (int32(uint32(ak)>>(uint(al)%32)) ^ ak) * -2048144789
	an = (int32(uint32(am)>>13) ^ am) * -1028477387
	ao = int32(uint32(an)>>(uint(al)%32)) ^ an
	B = 1
	m.StepsLeft = b
	return (int32(uint32(ao)>>(uint(B)%32))&1073741824|ao&1073741823)<<(uint(B)%32) | B
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = int32(uint32(b1)>>7) & 16777216
	goto X
}
func Fn5232(m *base.Module, l0 int32, l1 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	B = b4
	C = aI ^ t - aI
	goto T
U:
	T = 1
	m.StepsLeft = b - 1
	b6 = Fn1604(m, B, T, T)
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
	cE = *(*int32)(unsafe.Add(a, _consts[30]))
	E = cE
	F = aT ^ u - aT
	goto ah
ai:
	aa = 1
	m.StepsLeft = b - 1
	cG = Fn1604(m, E, aa, aa)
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
	de = *(*int32)(unsafe.Add(a, _consts[30]))
	G = de
	H = a4 ^ v - a4
	goto aC
aD:
	ag = 1
	m.StepsLeft = b - 1
	dg = Fn1604(m, G, ag, ag)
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
	dL = *(*int32)(unsafe.Add(a, _consts[30]))
	I = dL
	J = bd ^ x - bd
	goto aQ
aR:
	al = 1
	m.StepsLeft = b - 1
	dN = Fn1604(m, I, al, al)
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
	d2 = Fn1665(m, w, K)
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
	en = *(*int32)(unsafe.Add(a, _consts[30]))
	L = en
	N = bn ^ y - bn
	goto a4
a5:
	av = 1
	m.StepsLeft = b - 1
	ep = Fn1604(m, L, av, av)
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
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = *(*int32)(unsafe.Add(a, _consts[61]))
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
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
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	b0 = Fn2812(m, B, y, z, aw, A, U)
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
	Fn2813(m, d)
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
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = cC
	goto ap
aq:
	aQ = 0
	m.StepsLeft = b - 1
	cE = Fn5906(m, Y, G, X, aQ)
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
	cS = Fn5323(m, g, c, w, l, k, N)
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
	dg = Fn1919(m, H)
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
	dj = *(*int32)(unsafe.Add(a, _consts[34]))
	if dj <= a1 {
		ae = 0
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a1<<4)+uint32(_consts[35])))
	ae = dk
g:
	a3 = ae
	goto f
G:
	m.StepsLeft = b - 1
	dw = Fn5320(m, p, u, I, w, l)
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
	dR = *(*int32)(unsafe.Add(a, _consts[63]))
	K = dR
	goto aN
aO:
	m.StepsLeft = b - 1
	dT = Fn4428(m, h, K)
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
	dW = *(*int32)(unsafe.Add(a, _consts[6]))
	L = dW
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2345(m, L, 16950620, 0)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn5379(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, av, aw, ax, ay, az, g, aA, aB, aC, aD, aE, b, p, D, Z int32
	var h, aF, aG, aH, aI, aJ, aK, aL, i, aM, aN, aa, j, aO, ab, aP int32
	var aQ, d, aR, aS, f, aT, E, aU, F, q, aV, ac, G, aW, ad, H int32
	var aX, aY, aZ, ae, af, I, ag, J, ah, ai, r, K, L, a0, N, a1 int32
	var a2, a3, a4, a5, O, a6, a7, a8, k, aj, ak, a9, ba, bb, bc, bd int32
	var be, bf, al, bg, am, bh, s, t, bi, an, P, bj, bk, e, bl, Q int32
	var ao, bm, ap, aq, bn, bo, bp, bq, br, bs, R, bt, bu, bv, ar, as int32
	var bw, at, u, v, l, bx, au, S, T, U, by, bz, w, bA, bB, bC int32
	var V, x, W, X, bD, bE, Y, bF, bG, bH, y, z, A, B, C, bI int32
	var bJ, bK, bL, bM, bN, n, bO, bP, bQ int32
	o = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	b = l0
	p = l1
	D = o
	Z = o
	h = o
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	i = o
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	j = Z
j:
	aO = m.G1
	ab = 0
	if base.B2i32(aO == ab)|base.B2i32(i == ab) != 0 {
		goto k
	}
	d = p
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	f = D
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	F = f
	q = h
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	r = b
	K = d
	L = F
r:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	at = L
t:
	u = r
	v = K
	l = at
b:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	au = u
	S = v
	T = l
	U = q
v:
	by = m.G1
	if by == 0 {
		goto w
	}
	w = au
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	V = w
	x = S
	W = T
	X = U
c:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	Y = V
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aA
	p = aE
	D = aB
	Z = aC
	h = aD
	goto f
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = C
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	m.StepsLeft = c
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	i = aL
	goto h
i:
	aN = m.G0
	aa = aN - 16
	m.G0 = aa
	j = aa
	goto j
k:
	m.StepsLeft = c - 1
	aP = Fn5298(m, b, p)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		y = b
		z = p
		A = D
		B = h
		C = 0
		goto a
	}
	d = aP
	goto l
m:
	aS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = base.B2i32(aS == 0)
	goto n
o:
	if f != 0 {
		au = b
		S = d
		T = f
		U = h
		goto v
	}
	if d < 0 {
		V = b
		x = d
		W = f
		X = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if E <= d {
		V = b
		x = d
		W = f
		X = E
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	F = aU & 32
	q = E
	goto p
q:
	if F == 0 {
		goto G
	}
	H = 2
	aX = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+d<<(uint(H)%32))))
	if aY < 0 {
		u = b
		v = d
		l = H
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ae = H
	af = aZ
H:
	I = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	ag = 0
	J = base.B2i32(I+1073741824 < ag)
	if J == ag {
		goto I
	}
	r = I
	K = J
	L = ae
	goto r
G:
	ac = 2
	G = b + 36
	aW = *(*int32)(unsafe.Add(a, uint32(G+d<<(uint(ac)%32))))
	if aW < 0 {
		u = G
		v = d
		l = ac
		goto b
	}
	ad = q << 2
	ae = ad
	af = ad + G
	goto H
I:
	ah = 1
	ai = I << (uint(ah) % 32)
	u = ai
	v = J
	l = ai | ah
	goto b
s:
	N = 0
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	k = r
	aj = N
	ak = N
K:
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	al = N
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	s = aj
	t = ak
O:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(al == an) != 0 {
		goto P
	}
	e = s
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	bw = m.G1
	if bw == as {
		y = r
		z = K
		A = L
		B = q
		C = as
		goto a
	}
	at = ar
	goto t
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	k = a6
	aj = a7
	ak = a8
	goto K
S:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = t
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	ar = 0
	goto d
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	al = bf
	goto M
N:
	am = k >> 31
	bh = *(*int32)(unsafe.Add(a, _consts[30]))
	s = bh
	t = am ^ k - am
	goto O
P:
	P = 1
	m.StepsLeft = c - 1
	bj = Fn1604(m, s, P, P)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == P {
		goto S
	}
	e = bj
	goto Q
R:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto T
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = t
	ap = Q
	aq = 1
U:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aq
	if k < 0 {
		goto V
	}
W:
	ar = e
	goto d
T:
	ao = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = ao
	aq = t
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap & -8193
	goto W
u:
	m.G0 = j + 16
	m.StepsLeft = c
	return l
w:
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	w = bz
	goto x
y:
	m.StepsLeft = c - 1
	Fn2345(m, w, 16887532, 0)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		y = w
		z = S
		A = T
		B = U
		C = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	bE = *(*int32)(unsafe.Add(a, _consts[64]))
	Y = bE
	goto C
D:
	m.StepsLeft = c - 1
	Fn2345(m, Y, 16803948, j)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		y = Y
		z = x
		A = W
		B = X
		C = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5380(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aq, ar, as, at, au, i, av, aw, ax, ay, az, b, v, C, W int32
	var f, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, X, j, aJ, Y, aK int32
	var aL, d, aM, aN, h, aO, aP, aQ, aR, Z, aa, aS, k, l, aT, aU int32
	var aV, ab, aW, D, aX, E, ac, F, ad, ae, w, G, aY, H, aZ, a0 int32
	var a1, a2, a3, I, a4, a5, a6, n, af, ag, a7, a8, a9, ba, bb, bc int32
	var bd, ah, be, ai, bf, x, y, bg, aj, J, bh, bi, e, bj, K, ak int32
	var bk, al, am, bl, bm, bn, bo, bp, bq, L, br, bs, bt, an, bu, ao int32
	var N, O, z, bv, ap, P, Q, R, bw, bx, A, by, bz, bA, S, B int32
	var T, U, bB, bC, V, bD, bE, bF, o, p, q, r, s, bG, bH, bI int32
	var bJ, bK, bL, t, bM, bN, bO int32
	u = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	b = l0
	v = l1
	C = u
	W = u
	f = u
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = u
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	j = W
j:
	aJ = m.G1
	Y = 0
	if base.B2i32(aJ == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	d = v
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	h = C
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	k = h
	l = f
p:
	aT = m.G1
	if l&base.B2i32(aT == 0) != 0 {
		N = b
		O = d
		z = k
		goto b
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	D = b
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = D
	G = d
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ao = k
v:
	N = w
	O = G
	z = ao
b:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	ap = N
	P = O
	Q = z
	R = l
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	A = ap
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	S = A
	B = P
	T = Q
	U = R
c:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	V = S
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = av
	v = az
	C = aw
	W = ax
	f = ay
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = s
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = c
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto h
i:
	aI = m.G0
	X = aI - 16
	m.G0 = X
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aK = Fn5298(m, b, v)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		o = b
		p = v
		q = C
		r = f
		s = 0
		goto a
	}
	d = aK
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(aN == 0)
	goto n
o:
	if h != 0 {
		ap = b
		P = d
		Q = h
		R = f
		goto x
	}
	if d < 0 {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aP <= d {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQ&32 != 0 {
		goto I
	}
	Z = b + 36
J:
	aa = 2
	aS = *(*int32)(unsafe.Add(a, uint32(Z+d<<(uint(aa)%32))))
	k = aa
	l = base.B2i32(aS < 0)
	goto p
I:
	aR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Z = aR
	goto J
q:
	m.StepsLeft = c - 1
	aV = Fn5401(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		o = b
		p = d
		q = k
		r = l
		s = ab
		goto a
	}
	D = aV
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(d<<3+D)))
	ac = 0
	F = base.B2i32(E+1073741824 < ac)
	if F != ac {
		w = E
		G = F
		goto t
	}
	ad = 1
	ae = E << (uint(ad) % 32)
	N = ae
	O = F
	z = ae | ad
	goto b
u:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	n = w
	af = H
	ag = H
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	ah = H
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	x = af
	y = ag
P:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(ah == aj) != 0 {
		goto Q
	}
	e = x
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		o = w
		p = G
		q = k
		r = l
		s = 2
		goto a
	}
	ao = an
	goto v
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = a4
	af = a5
	ag = a6
	goto L
T:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	an = 0
	goto d
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto N
O:
	ai = n >> 31
	bf = *(*int32)(unsafe.Add(a, _consts[30]))
	x = bf
	y = ai ^ n - ai
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bh = Fn1604(m, x, J, J)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == J {
		goto T
	}
	e = bh
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	al = K
	am = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = am
	if n < 0 {
		goto W
	}
X:
	an = e
	goto d
U:
	ak = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = ak
	am = y
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = al & -8193
	goto X
w:
	m.G0 = j + 16
	m.StepsLeft = c
	return z
y:
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	A = bx
	goto z
A:
	m.StepsLeft = c - 1
	Fn2345(m, A, 16887532, 0)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = A
		p = P
		q = Q
		r = R
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	bC = *(*int32)(unsafe.Add(a, _consts[64]))
	V = bC
	goto E
F:
	m.StepsLeft = c - 1
	Fn2345(m, V, 16803948, j)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = V
		p = B
		q = T
		r = U
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5381(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aq, ar, as, at, au, i, av, aw, ax, ay, az, b, v, C, W int32
	var f, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, X, j, aJ, Y, aK int32
	var aL, d, aM, aN, h, aO, aP, aQ, aR, Z, aa, aS, k, l, aT, aU int32
	var aV, ab, aW, D, aX, E, ac, F, ad, ae, w, G, aY, H, aZ, a0 int32
	var a1, a2, a3, I, a4, a5, a6, n, af, ag, a7, a8, a9, ba, bb, bc int32
	var bd, ah, be, ai, bf, x, y, bg, aj, J, bh, bi, e, bj, K, ak int32
	var bk, al, am, bl, bm, bn, bo, bp, bq, L, br, bs, bt, an, bu, ao int32
	var N, O, z, bv, ap, P, Q, R, bw, bx, A, by, bz, bA, S, B int32
	var T, U, bB, bC, V, bD, bE, bF, o, p, q, r, s, bG, bH, bI int32
	var bJ, bK, bL, t, bM, bN, bO int32
	u = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	b = l0
	v = l1
	C = u
	W = u
	f = u
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = u
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	j = W
j:
	aJ = m.G1
	Y = 0
	if base.B2i32(aJ == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	d = v
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	h = C
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	k = h
	l = f
p:
	aT = m.G1
	if l&base.B2i32(aT == 0) != 0 {
		N = b
		O = d
		z = k
		goto b
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	D = b
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = D
	G = d
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ao = k
v:
	N = w
	O = G
	z = ao
b:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	ap = N
	P = O
	Q = z
	R = l
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	A = ap
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	S = A
	B = P
	T = Q
	U = R
c:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	V = S
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = av
	v = az
	C = aw
	W = ax
	f = ay
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = s
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = c
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto h
i:
	aI = m.G0
	X = aI - 16
	m.G0 = X
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aK = Fn5298(m, b, v)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		o = b
		p = v
		q = C
		r = f
		s = 0
		goto a
	}
	d = aK
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(aN == 0)
	goto n
o:
	if h != 0 {
		ap = b
		P = d
		Q = h
		R = f
		goto x
	}
	if d < 0 {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aP <= d {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQ&32 != 0 {
		goto I
	}
	Z = b + 36
J:
	aa = 2
	aS = *(*int32)(unsafe.Add(a, uint32(Z+d<<(uint(aa)%32))))
	k = aa
	l = base.B2i32(aS < 0)
	goto p
I:
	aR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Z = aR
	goto J
q:
	m.StepsLeft = c - 1
	aV = Fn5401(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		o = b
		p = d
		q = k
		r = l
		s = ab
		goto a
	}
	D = aV
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(d<<3+D+4)))
	ac = 0
	F = base.B2i32(E+1073741824 < ac)
	if F != ac {
		w = E
		G = F
		goto t
	}
	ad = 1
	ae = E << (uint(ad) % 32)
	N = ae
	O = F
	z = ae | ad
	goto b
u:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	n = w
	af = H
	ag = H
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	ah = H
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	x = af
	y = ag
P:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(ah == aj) != 0 {
		goto Q
	}
	e = x
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		o = w
		p = G
		q = k
		r = l
		s = 2
		goto a
	}
	ao = an
	goto v
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = a4
	af = a5
	ag = a6
	goto L
T:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	an = 0
	goto d
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto N
O:
	ai = n >> 31
	bf = *(*int32)(unsafe.Add(a, _consts[30]))
	x = bf
	y = ai ^ n - ai
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bh = Fn1604(m, x, J, J)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == J {
		goto T
	}
	e = bh
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	al = K
	am = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = am
	if n < 0 {
		goto W
	}
X:
	an = e
	goto d
U:
	ak = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = ak
	am = y
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = al & -8193
	goto X
w:
	m.G0 = j + 16
	m.StepsLeft = c
	return z
y:
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	A = bx
	goto z
A:
	m.StepsLeft = c - 1
	Fn2345(m, A, 16887532, 0)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = A
		p = P
		q = Q
		r = R
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	bC = *(*int32)(unsafe.Add(a, _consts[64]))
	V = bC
	goto E
F:
	m.StepsLeft = c - 1
	Fn2345(m, V, 16803948, j)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = V
		p = B
		q = T
		r = U
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5600(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aS, aT, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var g, ab, h, ac, ad, t, i, j, k, a6, a7, a8, a9, ba, bb, bc int32
	var q, bd, ae, af, L, r, be, N, ag, ah, bf, u, O, f, bg, ai int32
	var aj, bh, bi, bj, bk, bl, ak, bm, bn, v, al, bo, bp, bq, br, bs int32
	var bt, bu, am, bv, bw, P, bx, an, by, bz, ao, bA, bB, bC, bD, bE int32
	var bF, bG, ap, bH, bI, bJ, aq, bK, l, bL, ar, bM, as, at, au, n int32
	var av, s, aw, ax, bN, ay, bO, Q, bP, bQ, bR, w, o, p, bS, az int32
	var bT, bU, bV, bW, bX, x, bY, bZ, b0, b1, y, R, S, aA, b2, b3 int32
	var b4, b5, b6, b7, b8, aB, b9, ca, T, cb, aC, cc, cd, aD, ce, cf int32
	var cg, ch, ci, cj, ck, z, cl, cm, cn, aE, aF, co, A, cp, cq, cr int32
	var cs, aG, B, aH, aI, aJ, aK, aL, U, V, C, W, X, Y, Z, ct int32
	var aa, aM, aN, aO, aP, aQ, aR, cu, cv, cw, cx, D, E, F, G, H int32
	var I, J, K, cy, cz, cA, cB, cC, cD, e, cE, cF, cG int32
	_ = cq
	c = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	g = l0
	ab = c
	h = c
	ac = c
	ad = c
	t = c
	i = c
	j = c
	k = c
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	q = c
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	L = ab
	r = ad
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	u = L
	O = ac
	f = t
l:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(q == ai) != 0 {
		goto m
	}
	l = O
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	at = u
	au = i
p:
	n = at
	av = h
	s = au
	aw = j
	ax = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto r
	}
	w = av
	o = aw
	p = ax
s:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = w
u:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aJ = n
	aK = A
	aL = s
y:
	U = aJ
	V = aK
	C = l
	W = f
	X = aL
	Y = o
	Z = p
b:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	aa = U
	aM = V
	aN = C
	aO = W
	aP = X
	aQ = Y
	aR = Z
A:
	cu = m.G1
	if cu == 0 {
		goto B
	}
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
	aW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = aX
	ab = aY
	h = a5
	ac = aZ
	ad = a0
	t = a1
	i = a2
	j = a3
	k = a4
	goto f
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = K
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 36
	m.StepsLeft = b
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	q = bc
	goto h
i:
	ae = m.G0
	af = ae - 16
	m.G0 = af
	L = ae
	r = af
	goto j
k:
	if g == 0 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = base.B2i32(N != 2)
	if N != 2 {
		aa = N
		aM = h
		aN = ag
		aO = t
		aP = i
		aQ = j
		aR = k
		goto A
	}
	ah = g + 8
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = bf
	O = ag
	f = ah
	goto l
G:
	U = L
	V = h
	C = 2
	W = t
	X = i
	Y = j
	Z = k
	goto b
m:
	aj = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	v = u
	al = aj
I:
	bo = m.G1
	if bo == 2 {
		goto J
	}
	am = aj
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	P = al
M:
	bx = m.G1
	an = 0
	if base.B2i32(bx == an)|base.B2i32(am == an) != 0 {
		goto N
	}
	ao = v
O:
	bA = m.G1
	if bA == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		D = u
		E = h
		F = O
		G = f
		H = i
		I = j
		J = k
		K = 0
		goto a
	}
	l = aq
	goto n
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = bm
	al = bn
	goto I
Q:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = P
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	aq = 0
	goto c
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	am = bu
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, _consts[29]))
	P = bw
	goto M
N:
	m.StepsLeft = b - 1
	by = Fn1414(m, P, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Q
	}
	ao = by
	goto O
P:
	aq = ao
	goto c
o:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	bM = base.B2i32(ar <= 0)
	if ar <= 0 {
		U = bM
		V = h
		C = l
		W = f
		X = i
		Y = j
		Z = k
		goto b
	}
	as = 0
	at = as
	au = as
	goto p
r:
	ay = 4
	bO = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(Q+ay)))
	w = bR
	o = bP
	p = bQ
	goto s
t:
	az = 0
	bT = m.G1
	if bT == 2 {
		goto R
	}
	y = o
	R = p
	S = w
	aA = az
S:
	b2 = m.G1
	if b2 == 2 {
		goto T
	}
	aB = az
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	T = aA
W:
	cb = m.G1
	aC = 0
	if base.B2i32(cb == aC)|base.B2i32(aB == aC) != 0 {
		goto X
	}
	aD = y
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	co = m.G1
	if co == aF {
		D = n
		E = w
		F = l
		G = f
		H = s
		I = o
		J = p
		K = aF
		goto a
	}
	A = aE
	goto u
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bY
	R = bZ
	S = b0
	aA = b1
	goto S
aa:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aE = 0
	goto d
T:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aB = b8
	goto U
V:
	ca = *(*int32)(unsafe.Add(a, _consts[11]))
	T = ca
	goto W
X:
	m.StepsLeft = b - 1
	cc = Fn5881(m, T, y, R, S)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aa
	}
	aD = cc
	goto Y
Z:
	aE = aD
	goto d
v:
	m.StepsLeft = b - 1
	cq = Fn1428(m, l, A)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		D = n
		E = A
		F = l
		G = f
		H = s
		I = o
		J = p
		K = 2
		goto a
	}
	goto w
x:
	aG = n + 4
	B = s + 1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = base.B2i32(B < aH)
	if B < aH {
		n = aG
		av = aI
		s = B
		aw = o
		ax = p
		goto q
	}
	aJ = aG
	aK = aI
	aL = B
	goto y
z:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	goto C
D:
	m.StepsLeft = b - 1
	Fn2365(m, 16803459, r)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		D = aa
		E = aM
		F = aN
		G = aO
		H = aP
		I = aQ
		J = aR
		K = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5667(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == 18004156 {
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
	Fn2371(m, B, 18004156)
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
	D = base.B2i32(aV == 18004220)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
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
		r = 18652948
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
	ac = 18654428
Z:
	r = ac
	goto d
X:
	r = 18652944
	goto d
W:
	r = 18652940
	goto d
Y:
	ac = 18652876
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
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bo = Fn5880(m, d)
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
	bs = Fn5926(m, j)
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
	bH = Fn5854(m, q, e)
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
	Fn2819(m, f, e)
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
	Fn2372(m, f, 16793575)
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
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5822(m, c)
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
func Fn5883(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, c, W, X int32
	var z, Y, Z, bG, bH, bI, bJ, bK, bL, bM, n, bN, A, bO, bP, B int32
	var C, D, aa, d, E, ab, bQ, F, g, ac, j, bR, bS, ad, ae, o int32
	var G, bT, af, H, bU, ag, bV, bW, k, bX, ah, p, I, bY, ai, aj int32
	var q, r, bZ, ak, b0, b1, al, b2, am, s, b3, an, ao, b4, b5, J int32
	var b6, b7, ap, b8, t, K, L, b9, ca, cb, N, cc, cd, aq, ce, ar int32
	var as, at, au, av, aw, u, cf, O, P, Q, R, S, cg, ch, ci, cj int32
	var ck, cl, l, cm, cn, co int32
	var ax, ay, az, aA, aB, aC, T, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, U, aT, aU, aV, e, cp, aW, cq, aX int64
	var cr, aY, cs, aZ, ct, a0, cu, a1, cv, V, a2, v, a3, a4, w, a5 int64
	var f, a6, a7, x, a8, a9, ba, bb, y, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	h = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	c = l0
	W = h
	X = h
	z = h
	Y = h
	Z = h
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	n = h
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	F = W
	g = X
	ac = Y
	j = Z
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	o = F
	G = ac
q:
	bT = m.G1
	if o != 0 {
		goto r
	}
	af = 1
s:
	H = 0
	bU = m.G1
	if base.B2i32(bU == H)|base.B2i32(n == H) != 0 {
		goto t
	}
	ag = H
u:
	if ag != 0 {
		goto v
	}
	k = G
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	p = o
	I = z
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	q = p
	r = I
A:
	bZ = m.G1
	if r != 0 {
		goto B
	}
	ak = 1
C:
	if ak != 0 {
		goto D
	}
	s = q
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	t = s
	K = r
	L = j
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	N = t
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
K:
	aq = N
L:
	ce = m.G1
	if ce == 0 {
		goto M
	}
	aw = g
N:
	u = aw
a:
	cf = m.G1
	if cf == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bA
	W = bF
	X = bB
	z = bC
	Y = bE
	Z = bD
	goto k
b:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = S
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	m.StepsLeft = b
	return 0
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto m
n:
	A = c + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bO&32 != 0 {
		goto P
	}
	B = A
Q:
	C = c + 12
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = *(*int64)(unsafe.Add(a, _consts[65]))
	ay = ax ^ 7816392313619706465
	az = ax ^ 8317987319222330741
	aa = D & -8
	d = B + aa
	aA = *(*int64)(unsafe.Add(a, _consts[66]))
	aB = aA ^ 8387220255154660723
	aC = aA ^ 7237128888997146477
	if aa != 0 {
		goto R
	}
	U = aC
	aT = ay
	aU = az
	aV = aB
S:
	e = base.I64_extend_i32_u(D) << 56
	switch D&7 - 1 {
	case 0:
		a1 = e
		goto c
	case 1:
		a0 = e
		goto d
	case 2:
		aZ = e
		goto e
	case 3:
		aY = e
		goto f
	case 4:
		aX = e
		goto g
	case 5:
		aW = e
		goto h
	case 6:
		goto T
	default:
		V = e
	}
U:
	a2 = V ^ aV
	v = 16
	a3 = aT + a2
	a4 = base.I64_rotl(a2, v) ^ a3
	w = 21
	a5 = U + aU
	f = 32
	a6 = a4 + base.I64_rotl(a5, f)
	a7 = base.I64_rotl(a4, w) ^ a6
	x = 13
	a8 = a5 ^ base.I64_rotl(U, x)
	a9 = a3 + a8
	ba = base.I64_rotl(a9, f) ^ 255 + a7
	bb = base.I64_rotl(a7, v) ^ ba
	y = 17
	bc = a9 ^ base.I64_rotl(a8, y)
	bd = bc + (V ^ a6)
	be = base.I64_rotl(bd, f) + bb
	bf = base.I64_rotl(bb, w) ^ be
	bg = bd ^ base.I64_rotl(bc, x)
	bh = bg + ba
	bi = base.I64_rotl(bh, f) + bf
	bj = base.I64_rotl(bf, v) ^ bi
	bk = base.I64_rotl(bg, y) ^ bh
	bl = bk + be
	bm = base.I64_rotl(bl, f) + bj
	bn = base.I64_rotl(bj, w) ^ bm
	bo = base.I64_rotl(bk, x) ^ bl
	bp = bo + bi
	bq = base.I64_rotl(bp, f) + bn
	br = base.I64_rotl(bo, y) ^ bp
	bs = base.I64_rotl(br, x) ^ (br + bm)
	bt = bs + bq
	bu = base.I64_rotl(base.I64_rotl(bn, v)^bq, w) ^ base.I64_rotl(bs, y) ^ base.I64_rotl(bt, f) ^ bt
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	F = base.B2i32(bQ == 0)
	g = base.I32_wrap_i64(int64(uint64(bu)>>(uint(f)%64))^bu) & 2147483647
	ac = C
	j = A
	goto o
P:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	B = bP
	goto Q
R:
	E = B
	T = aC
	aD = ay
	aE = az
	aF = aB
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int64)(unsafe.Add(a, uint32(E)))
	aH = aG ^ aF
	aI = aH + aD
	aJ = T + aE
	aK = aJ ^ base.I64_rotl(T, int64(13))
	aL = aI + aK
	aM = aL ^ base.I64_rotl(aK, int64(17))
	aN = base.I64_rotl(aH, int64(16)) ^ aI
	aO = 32
	aP = aN + base.I64_rotl(aJ, aO)
	aQ = base.I64_rotl(aN, int64(21)) ^ aP
	aR = base.I64_rotl(aL, aO)
	aS = aG ^ aP
	ab = E + 8
	if ab != d {
		E = ab
		T = aM
		aD = aR
		aE = aS
		aF = aQ
		goto V
	}
	U = aM
	aT = aR
	aU = aS
	aV = aQ
	goto S
c:
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = a1 | cv
	goto U
d:
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	a1 = cu<<8 | a0
	goto c
e:
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	a0 = ct<<16 | aZ
	goto d
f:
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aZ = cs<<24 | aY
	goto e
g:
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aY = cr<<32 | aX
	goto f
h:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aX = cq<<40 | aW
	goto g
T:
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aW = cp<<48 | e
	goto h
p:
	if F != 0 {
		u = g
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = 127
	ae = int32(uint32(bS)>>22) & ad
	o = base.B2i32(ae != ad)
	G = ae
	goto q
r:
	af = bT
	goto s
t:
	ag = af
	goto u
v:
	m.StepsLeft = b - 1
	bV = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		O = o
		P = z
		Q = G
		R = j
		S = 0
		goto b
	}
	k = bV
	goto w
x:
	if k == 0 {
		u = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ah & 3145728
	I = ah
	goto y
z:
	if p != 0 {
		aq = p
		goto L
	}
	ai = 127
	aj = int32(uint32(I)>>22) & ai
	q = aj
	r = base.B2i32(aj != ai)
	goto A
B:
	ak = bZ
	goto C
D:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 1) != 0 {
		goto W
	}
	am = q
X:
	s = am
	goto E
W:
	m.StepsLeft = b - 1
	b1 = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	b2 = m.G1
	if b2 == al {
		O = q
		P = r
		Q = k
		R = j
		S = al
		goto b
	}
	am = b1
	goto X
F:
	an = 0
	if s < an {
		J = an
		goto i
	}
	ao = s & 16777215
	b4 = *(*int32)(unsafe.Add(a, _consts[34]))
	if b4 <= ao {
		J = 0
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[35])))
	J = b5
i:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b6&32 != 0 {
		goto Y
	}
	ap = j
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	t = J
	K = b8
	L = ap
	goto G
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = b7
	goto Z
H:
	m.StepsLeft = b - 1
	ca = Fn5894(m, L, K, t)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		O = t
		P = K
		Q = k
		R = L
		S = 2
		goto b
	}
	N = ca
	goto I
J:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cd&-3145729 | N
	goto K
M:
	if aq == 1048576 {
		u = g
		goto a
	}
	ar = k*1520566272 | int32(uint32(k*-862048943)>>15) ^ g
	as = int32(uint32(ar*461845907)>>21) | ar*967612416
	at = 16
	au = (int32(uint32(as)>>(uint(at)%32)) ^ as) * -2048144789
	av = (int32(uint32(au)>>13) ^ au) * -1028477387
	aw = int32(uint32(av)>>(uint(at)%32)) ^ av | -2147483648
	goto N
O:
	m.StepsLeft = b
	return u
}
func Fn5939(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, c, L, N int32
	var l, n, o, az, aA, aB, aC, aD, aE, aF, p, aG, O, r, d, aH int32
	var s, aI, P, Q, R, A, B, aJ, S, aK, h, i, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, q, aT, aU, aV, aW, aX, aY, aZ, T, a0, a1, a2 int32
	var C, a3, U, V, a4, a5, a6, a7, a8, a9, ba, W, bb, bc, bd, be int32
	var bf, X, bg, bh, Y, bi, bj, bk, bl, bm, bn, bo, e, bp, bq, br int32
	var bs, bt, bu, bv, D, bw, E, bx, by, Z, aa, ab, F, bz, ac, bA int32
	var bB, bC, ad, bD, bE, ae, bF, bG, bH, bI, bJ, af, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, ag, ah, j, bS, G, bT, bU, bV, ai, H, aj, I int32
	var bW, ak, al, J, t, bX, am, bY, bZ, b0, an, K, b1, b2, b3, u int32
	var v, w, x, y, z, b4, b5, b6, b7, b8, b9, k, ca, cb, cc int32
	f = 0
	ao = m.G1
	if ao == 2 {
		goto j
	}
	c = l0
	L = f
	N = f
	l = f
	n = f
	o = f
k:
	az = m.G1
	if az == 2 {
		goto l
	}
	p = f
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	r = L
	d = N
o:
	aH = m.G1
	if aH == 0 {
		goto p
	}
	s = r
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	A = s
	B = d
s:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(p == S) != 0 {
		goto t
	}
u:
	h = A
	i = B
c:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	ag = i
A:
	ah = h
	j = ag
B:
	bS = m.G1
	if bS != 0 {
		goto C
	}
	G = base.B2i32(j&8192 == 0)
D:
	bT = m.G1
	if bT == 0 {
		goto E
	}
	ai = G
	H = l
	aj = n
	I = o
F:
	bW = m.G1
	if bW == 0 {
		goto G
	}
	J = ai
	t = j
H:
	bX = m.G1
	if J != 0 {
		goto I
	}
	am = 1
J:
	if am != 0 {
		goto K
	}
	K = t
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
f:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
d:
	m.StepsLeft = b
	return
j:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = at
	L = au
	N = ay
	l = ax
	n = av
	o = aw
	goto k
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = z
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
	m.StepsLeft = b
	return
l:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	p = aF
	goto m
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = base.B2i32(O&542720 == 0)
	d = O
	goto o
p:
	if r != 0 {
		ah = r
		j = d
		goto B
	}
	s = base.B2i32(c == 0)
	goto q
r:
	if s != 0 {
		h = s
		i = d
		goto c
	}
	P = c & 3
	if P != 0 {
		h = P
		i = d
		goto c
	}
	Q = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		h = Q
		i = d
		goto c
	}
	R = d & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	A = Q
	B = R
	goto s
t:
	m.StepsLeft = b - 1
	Fn2457(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		u = A
		v = B
		w = l
		x = n
		y = o
		z = 0
		goto a
	}
	goto u
v:
	aM = m.G1
	if aM == 2 {
		goto O
	}
	q = c
P:
	aT = m.G1
	if aT == 2 {
		goto Q
	}
	T = 0
R:
	a0 = m.G1
	if a0 == 0 {
		goto S
	}
	C = q
T:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(T == U) != 0 {
		goto U
	}
V:
	a5 = m.G1
	if a5 == 0 {
		goto W
	}
b:
	X = 1
	bg = m.G1
	if bg == X {
		u = h
		v = i
		w = l
		x = n
		y = o
		z = X
		goto a
	}
	goto w
O:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	q = aS
	goto P
X:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + W
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + W
	goto b
Q:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	T = aZ
	goto R
S:
	if q == 0 {
		goto b
	}
	if q&3 != 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if a1&8 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[54]))
	C = a2
	goto T
U:
	V = 0
	m.StepsLeft = b - 1
	Fn2345(m, C, 16880680, V)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto X
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Y = 0
	bi = m.G1
	if bi == 2 {
		goto Y
	}
	e = c
Z:
	bp = m.G1
	if bp == 2 {
		goto aa
	}
	D = Y
ab:
	bw = m.G1
	if bw != 0 {
		goto ac
	}
	E = base.B2i32(e == 0)
ad:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto ae
	}
	if E != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z&2048 != 0 {
		goto e
	}
	aa = base.B2i32(Z&16415 != 16389)
af:
	if aa != 0 {
		goto ag
	}
	ab = 1
ah:
	F = 0
	bz = m.G1
	if base.B2i32(bz == F)|base.B2i32(D == F) != 0 {
		goto ai
	}
	ac = F
aj:
	if ac != 0 {
		goto ak
	}
al:
	bB = m.G1
	if bB == 0 {
		goto g
	}
e:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(D == 1) != 0 {
		goto am
	}
an:
	bE = m.G1
	if bE == 0 {
		goto ao
	}
g:
	bP = m.G1
	if bP == 1 {
		u = h
		v = i
		w = l
		x = n
		y = o
		z = 2
		goto a
	}
	goto y
Y:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	e = bo
	goto Z
h:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ae
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + af
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = e
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + af
	goto g
aa:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	D = bv
	goto ab
ac:
	E = Y
	goto ad
ae:
	aa = E
	goto af
ag:
	ab = bx
	goto ah
ai:
	ac = ab
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5918(m, e)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ae = 0
		goto h
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn2455(m, e)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bD = m.G1
	if bD == ad {
		ae = ad
		goto h
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = bR
	goto A
C:
	G = ah
	goto D
E:
	if G != 0 {
		goto d
	}
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	if j&1073745920 != 0 {
		goto d
	}
i:
	bU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ai = 1
	H = base.B2i32(uint32(j&532676608) < 12582912)
	aj = bU
	I = bV
	goto F
G:
	if H != 0 {
		goto f
	}
	ak = 127
	al = int32(uint32(j)>>22) & ak
	J = base.B2i32(al != ak)
	t = al
	goto H
I:
	am = bX
	goto J
K:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(p == 3) != 0 {
		goto ap
	}
	an = t
aq:
	K = an
	goto L
ap:
	m.StepsLeft = b - 1
	bZ = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		u = J
		v = t
		w = H
		x = aj
		y = I
		z = 3
		goto a
	}
	an = bZ
	goto aq
M:
	if K < 0 {
		goto ar
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[34]))
	if !(b2 <= K&16777215) {
	}
ar:
	goto f
N:
	m.StepsLeft = b - 1
	Fn2967(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	goto d
}
func Fn5994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ap, aq, ar, as, at, g, au, av, aw, ax, ay, az, c, d, H int32
	var I, J, K, aA, aB, aC, aD, aE, aF, aG, l, aH, s, f, aI, L int32
	var N, O, P, aJ, aK, aL, aM, t, aN, aO, u, v, Q, h, i, R int32
	var aP, w, x, y, S, aQ, aR, T, z, U, A, k, aS, V, aT, W int32
	var aU, aV, B, aW, aX, X, Y, n, o, aY, Z, aZ, a0, aa, a1, ab int32
	var p, a2, a3, ac, ad, q, r, a4, ae, a5, a6, a7, af, ag, a8, ah int32
	var ai, aj, a9, ak, al, am, ba, an, ao, C, bb, D, E, F, G, bc int32
	var bd, be, bf, bg, bh, j, bi, bj, bk int32
	e = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	c = l0
	d = l1
	H = e
	I = e
	J = e
	K = e
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	l = e
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	s = H
	f = J
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	v = s
	Q = e
	h = I
	i = K
	R = e
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	k = v
l:
	aS = m.G1
	if k != 0 {
		goto m
	}
	V = 1
n:
	if V != 0 {
		goto o
	}
	ai = k
	aj = f
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	al = ai
	am = aj
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	ao = am
t:
	C = ao
b:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = au
	d = av
	H = aw
	I = az
	J = ay
	K = ax
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = G
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	m.StepsLeft = b
	return 0
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto f
g:
	s = base.B2i32(c == d)
	f = 0
	goto h
i:
	if s != 0 {
		C = f
		goto b
	}
	L = 16
	N = c + L
	O = d + L
	P = 12
	aJ = *(*int32)(unsafe.Add(a, uint32(d+P)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+P)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aL&32 != 0 {
		goto v
	}
	t = N
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aN&32 != 0 {
		goto x
	}
	u = O
y:
	v = t
	Q = base.B2i32(t == u)
	h = aJ
	i = aK
	R = u
	goto j
v:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	t = aM
	goto w
x:
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	u = aO
	goto y
k:
	if Q == 0 {
		goto z
	}
A:
	k = base.B2i32(h != i)
	goto l
z:
	if i < h {
		goto B
	}
	w = h
C:
	if w != 0 {
		goto D
	}
E:
	A = 0
F:
	if A != 0 {
		al = A
		am = f
		goto r
	}
	goto A
B:
	w = i
	goto C
D:
	x = v
	y = R
	S = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	T = aQ - aR
	if T != 0 {
		A = T
		goto F
	}
	z = 1
	U = S - z
	if U != 0 {
		x = x + z
		y = y + z
		S = U
		goto G
	}
	goto E
m:
	V = aS
	goto n
o:
	aT = m.G1
	W = 0
	if base.B2i32(aT == W)|base.B2i32(l == W) != 0 {
		goto H
	}
	B = k
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	n = B
	o = f
K:
	aY = m.G1
	if n != 0 {
		goto L
	}
	Z = 1
M:
	if Z != 0 {
		goto N
	}
	p = o
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	q = c
	r = n
Q:
	a4 = m.G1
	if r != 0 {
		goto R
	}
	ae = 1
S:
	if ae != 0 {
		goto T
	}
	ag = q
U:
	a8 = m.G1
	if a8 == 0 {
		goto V
	}
	ai = r
	aj = p
	goto p
H:
	m.StepsLeft = b - 1
	aU = Fn5993(m, c, d)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		D = c
		E = k
		F = f
		G = 0
		goto a
	}
	B = aU
	goto I
J:
	if B != 0 {
		C = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 127
	Y = int32(uint32(aX)>>22) & X
	n = base.B2i32(Y != X)
	o = Y
	goto K
L:
	Z = aY
	goto M
N:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto W
	}
	ab = o
X:
	p = ab
	goto O
W:
	m.StepsLeft = b - 1
	a0 = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a1 = m.G1
	if a1 == aa {
		D = c
		E = n
		F = o
		G = aa
		goto a
	}
	ab = a0
	goto X
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = 127
	ad = int32(uint32(a3)>>22) & ac
	q = ad
	r = base.B2i32(ad != ac)
	goto Q
R:
	ae = a4
	goto S
T:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 2) != 0 {
		goto Y
	}
	af = q
Z:
	ag = af
	goto U
Y:
	m.StepsLeft = b - 1
	a6 = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		D = q
		E = r
		F = p
		G = 2
		goto a
	}
	af = a6
	goto Z
V:
	if ag < p {
		goto aa
	}
	ah = -1
ab:
	m.StepsLeft = b
	return ah
aa:
	ah = 1
	goto ab
q:
	if h < i {
		goto ac
	}
	ak = -1
ad:
	m.StepsLeft = b
	return ak
ac:
	ak = 1
	goto ad
s:
	if al <= 0 {
		goto ae
	}
	an = 1
af:
	ao = an
	goto t
ae:
	an = -1
	goto af
u:
	m.StepsLeft = b
	return C
}
func Fn6020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aR = Fn1919(m, x)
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
	aU = *(*int32)(unsafe.Add(a, _consts[34]))
	if aU <= S {
		J = 0
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[35])))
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
	a9 = Fn5463(m, c, e, z, d)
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
	bj = Fn5463(m, c, e, D, f)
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
	bm = Fn1961(m, h, f, 0, c)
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
func Fn6150(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2457(m, c)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	D = aZ
	goto S
T:
	T = 0
	m.StepsLeft = b - 1
	Fn2345(m, D, 16880680, T)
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
	Fn5918(m, h)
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
	Fn2455(m, h)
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
	bO = Fn1923(m, f)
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
	bV = Fn1919(m, c)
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
	b0 = Fn1948(m, c, t)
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
func Fn6232(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aJ, aK, aL, aM, aN, f, aO, aP, aQ, aR, aS, aT, d, J, Z int32
	var q, aa, k, aU, aV, aW, aX, aY, aZ, a0, l, a1, ab, ac, K, n int32
	var a2, ad, a3, a4, a5, a6, a7, a8, a9, ae, ba, bb, L, bc, N, bd int32
	var O, be, af, P, ag, bf, bg, Q, r, R, bh, bi, ah, ai, bj, bk int32
	var bl, bm, bn, bo, bp, S, bq, c, br, s, bs, t, bt, aj, u, v int32
	var w, bu, T, bv, bw, o, bx, ak, al, am, U, an, ao, ap, aq, ar int32
	var g, as, at, au, p, V, x, y, by, av, z, bz, aw, bA, bB, h int32
	var bC, ax, ay, W, X, bD, bE, bF, A, bG, az, Y, aA, aB, aC, aD int32
	var aE, i, aF, aG, aH, aI, bH, B, C, D, E, F, G, bI, bJ, bK int32
	var bL, bM, bN, j, bO, bP, bQ int32
	var H, I int64
	e = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	d = l0
	J = e
	Z = e
	q = e
	aa = e
	k = e
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	l = e
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	K = Z
	n = aa
l:
	a2 = m.G1
	ad = 0
	if base.B2i32(a2 == ad)|base.B2i32(l == ad) != 0 {
		goto m
	}
	c = K
n:
	br = m.G1
	if br != 0 {
		goto o
	}
	s = base.B2i32(126 < uint32(c-1))
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	u = s
	v = q
	w = k
r:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	o = d
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	p = o
	V = u
	x = v
	y = w
d:
	by = m.G1
	if by == 0 {
		goto v
	}
	z = V
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	h = p
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	W = z
	X = x
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
	A = X
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
E:
	aI = h
F:
	bH = m.G1
	if bH == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = aO
	J = aP
	Z = aT
	q = aQ
	aa = aR
	k = aS
	goto h
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = G
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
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
	l = a0
	goto j
k:
	ab = m.G0
	ac = ab - 16
	m.G0 = ac
	K = ab
	n = ac
	goto l
m:
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	ae = 0
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
K:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(ae == ah) != 0 {
		goto L
	}
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		B = d
		C = J
		D = K
		E = q
		F = k
		G = 0
		goto b
	}
	c = S
	goto n
O:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ai
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	S = 0
	goto c
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = a9
	goto I
J:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if bb&32 == 0 {
		goto P
	}
	O = d
Q:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if be&1 != 0 {
		goto R
	}
	af = 96
S:
	P = *(*int32)(unsafe.Add(a, uint32(af+O)))
	if P == 2 {
		goto a
	}
	ag = P + 20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bf&1 == 0 {
		goto T
	}
	Q = ag
U:
	if Q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	if r == 0 {
		goto a
	}
	if r&3 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R&31 != 7 {
		goto a
	}
	if R&8192 != 0 {
		goto V
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r+12)))
	S = bh
	goto c
a:
	goto K
P:
	L = d
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if bc&8223 != 8194 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4409(m, L)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(N+94))))
	if bd&32 == 0 {
		L = N
		goto W
	}
	O = N
	goto Q
R:
	af = 104
	goto S
T:
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	Q = bg
	goto U
V:
	S = int32(uint32(R)>>15) & 127
	goto c
L:
	ai = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16800699, ai)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s = J
	goto p
q:
	if s != 0 {
		p = d
		V = s
		x = q
		y = k
		goto d
	}
	t = c<<2 + 16
	bt = base.B2i32(base.B2i32(uint32(t) < 513) == 0)
	if base.B2i32(uint32(t) < 513) == 0 {
		p = d
		V = t
		x = bt
		y = k
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aj
	u = t
	v = aj
	w = c<<13 | 9
	goto r
s:
	T = 1
	m.StepsLeft = b - 1
	bv = Fn2811(m, v, d, w, 1073741824, T, u)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == T {
		B = d
		C = u
		D = c
		E = v
		F = w
		G = T
		goto b
	}
	o = bv
	goto t
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(o+12))) = ak
	al = o + 16
	if c == ak {
		goto e
	}
	am = c & 7
	if am == 0 {
		goto X
	}
	U = al
	an = am
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 2
	ao = U + 4
	ap = an - 1
	if ap != 0 {
		U = ao
		an = ap
		goto Y
	}
	aq = ao
	ar = c & -8
Z:
	if uint32(c) < 8 {
		goto e
	}
	g = aq
	as = ar
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 8589934594
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	*(*int64)(unsafe.Add(a, uint32(g+24))) = H
	*(*int64)(unsafe.Add(a, uint32(g+16))) = H
	at = 8
	*(*int64)(unsafe.Add(a, uint32(g+at))) = H
	au = as - at
	if au != 0 {
		g = g + 32
		as = au
		goto aa
	}
e:
	aI = o
	goto F
X:
	aq = al
	ar = c
	goto Z
v:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	z = av
	goto w
x:
	aw = 1
	m.StepsLeft = b - 1
	bA = Fn2811(m, z, p, 9, 1073741824, aw, 24)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == aw {
		B = p
		C = z
		D = c
		E = x
		F = y
		G = 2
		goto b
	}
	h = bA
	goto y
z:
	ax = h + 20
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = h + 12
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	W = ax
	X = ay
	goto A
B:
	m.StepsLeft = b - 1
	bE = Fn2889(m, c, 4)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = h
		C = W
		D = c
		E = X
		F = y
		G = 3
		goto b
	}
	A = bE
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	if c == 0 {
		goto f
	}
	az = c & 7
	if az == 0 {
		goto ab
	}
	Y = A
	aA = az
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 2
	aB = Y + 4
	aC = aA - 1
	if aC != 0 {
		Y = aB
		aA = aC
		goto ac
	}
	aD = aB
	aE = c & -8
ad:
	if uint32(c) < 8 {
		goto f
	}
	i = aD
	aF = aE
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 8589934594
	*(*int64)(unsafe.Add(a, uint32(i))) = I
	*(*int64)(unsafe.Add(a, uint32(i+24))) = I
	*(*int64)(unsafe.Add(a, uint32(i+16))) = I
	aG = 8
	*(*int64)(unsafe.Add(a, uint32(i+aG))) = I
	aH = aF - aG
	if aH != 0 {
		i = i + 32
		aF = aH
		goto ae
	}
f:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = c
	goto E
ab:
	aD = A
	aE = c
	goto ad
G:
	m.G0 = n + 16
	m.StepsLeft = b
	return aI
}
func Fn6279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, R, S, T, U, V, j, W, X, Y, Z, aa, n, o, w, p int32
	var E, ab, ac, ad, ae, af, ag, ah, e, ai, aj, F, f, ak, G, H int32
	var al, am, an, ao, ap, q, aq, ar, as, at, r, x, y, I, au, av int32
	var aw, ax, ay, az, aA, J, aB, aC, z, aD, K, aE, aF, L, aG, aH int32
	var aI, aJ, aK, aL, aM, s, aN, aO, aP, N, aQ, c, aR, t, aS, O int32
	var aT, A, B, aU, P, aV, k, aW, aX, aY, C, aZ, Q, u, a0, a1 int32
	var a2, d, a3, v, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, g int32
	var h, i, bf, bg, bh, bi, bj, bk, l, bl, bm, bn int32
	D = 0
	R = m.G1
	if R == 2 {
		goto f
	}
	n = l0
	o = l1
	w = l2
	p = l3
	E = D
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	e = D
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	f = E
k:
	ak = m.G1
	G = 0
	if base.B2i32(ak == G)|base.B2i32(e == G) != 0 {
		goto l
	}
	c = p
m:
	aR = m.G1
	if aR != 0 {
		goto n
	}
	t = base.B2i32(c == 0)
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	B = t
q:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	k = B
b:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	C = k
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	u = C
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	d = c
y:
	a3 = m.G1
	if a3 != 0 {
		goto z
	}
	v = base.B2i32(d&1 == 0)
A:
	a4 = m.G1
	if a4 == 0 {
		goto B
	}
C:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	a8 = m.G1
	if a8 == 0 {
		goto F
	}
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
c:
	be = m.G1
	if be == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = W
	o = aa
	w = X
	p = Y
	E = Z
	goto g
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = i
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	m.StepsLeft = b
	return 0
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	e = ah
	goto i
j:
	aj = m.G0
	F = aj - 16
	m.G0 = F
	f = F
	goto k
l:
	H = 0
	al = m.G1
	if al == 2 {
		goto N
	}
	r = o
	x = w
	y = p
	I = H
O:
	au = m.G1
	if au == 2 {
		goto P
	}
	J = H
Q:
	aB = m.G1
	if aB == 0 {
		goto R
	}
	z = I
S:
	aD = m.G1
	K = 0
	if base.B2i32(aD == K)|base.B2i32(J == K) != 0 {
		goto T
	}
	L = r
U:
	aG = m.G1
	if aG == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = m.G1
	if aQ == 1 {
		g = o
		h = p
		i = 0
		goto a
	}
	c = N
	goto m
N:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aq
	x = ar
	y = as
	I = at
	goto O
W:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	N = 0
	goto d
P:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	J = aA
	goto Q
R:
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	z = aC
	goto S
T:
	m.StepsLeft = b - 1
	aE = Fn5881(m, z, r, x, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto W
	}
	L = aE
	goto U
V:
	N = L
	goto d
n:
	t = o
	goto o
p:
	if t != 0 {
		k = t
		goto b
	}
	O = c & 3
	if O != 0 {
		k = O
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	A = aT & 8
	if A != 0 {
		k = A
		goto b
	}
	B = A
	goto q
r:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aV = m.G1
	if aV == P {
		g = B
		h = c
		i = P
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	aX = Fn5880(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = k
		h = c
		i = 2
		goto a
	}
	C = aX
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n<<(uint(Q)%32) | 14
	u = f + Q | 1
	goto w
x:
	m.StepsLeft = b - 1
	a1 = Fn5867(m, 18620560, u, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = u
		h = c
		i = 3
		goto a
	}
	d = a1
	goto y
z:
	v = u
	goto A
B:
	if v != 0 {
		goto G
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d&-2))))
	if a5 == 14 {
		goto c
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		g = v
		h = d
		i = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if d == 0 {
		goto e
	}
	if d&2 != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&31 == 20 {
		goto c
	}
e:
	goto I
J:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = v
		h = d
		i = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
}
func Fn6423(m *base.Module, l0 int32) {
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
	if s == 18007488 {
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
	Fn2371(m, l, 18007488)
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
	aF = Fn6372(m, t, D)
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
	Fn2372(m, o, 16782005)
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
func Fn6433(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, ak, j, J, K int32
	var L, k, l, al, am, an, ao, ap, aq, ar, n, as, at, N, O, c int32
	var f, g, au, av, P, Q, D, r, h, aw, s, E, F, ax, R, ay int32
	var az, S, aA, T, aB, U, aC, aD, t, o, p, aE, V, aF, aG, W int32
	var aH, G, aI, u, aJ, X, aK, H, aL, Y, aM, aN, I, aO, Z, q int32
	var v, w, x, aP, aQ, aR, y, z, A, B, C, aS, aT, aU, aV, aW int32
	var aX, i, aY, aZ, a0 int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	j = l0
	J = d
	K = d
	L = d
	k = d
	l = d
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	n = d
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	c = J
	f = K
	g = L
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	D = f
	r = k
	h = l
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	F = D
l:
	ax = m.G1
	R = 0
	if base.B2i32(ax == R)|base.B2i32(n == R) != 0 {
		goto m
	}
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	S = F
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	t = c
	o = S
	p = r
r:
	aE = m.G1
	if o != 0 {
		goto s
	}
	V = 1
t:
	if V != 0 {
		goto u
	}
	u = o
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	H = t
x:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	I = H
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	q = I
	v = u
	w = p
	x = h
b:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = af
	J = ak
	K = ag
	L = ah
	k = ai
	l = aj
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 24
	m.StepsLeft = b
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	n = ar
	goto f
g:
	at = m.G0
	N = at - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	c = O
	f = base.B2i32(O == 0)
	g = N
	goto h
i:
	if f != 0 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	if c&3 != 0 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 12 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	D = Q
	r = P
	h = Q
	goto j
k:
	s = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18008384 {
		S = s
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto E
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, h, 18008384)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		y = c
		z = F
		A = r
		B = h
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = c + 20
	if r&1 == 0 {
		goto F
	}
	U = T
G:
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[67]))
	t = U
	o = aD
	p = aC
	goto r
F:
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aB
	goto G
s:
	V = aE
	goto t
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	G = o
I:
	aI = m.G1
	if aI == 0 {
		goto J
	}
K:
	u = G
	goto v
H:
	m.StepsLeft = b - 1
	aG = Fn6292(m, 16792196, 4)
	a = m.M
	b = m.StepsLeft
	W = 1
	aH = m.G1
	if aH == W {
		y = t
		z = o
		A = p
		B = h
		C = W
		goto a
	}
	G = aG
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[67])) = G
	goto K
w:
	X = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	H = X
	goto x
y:
	Y = 2
	m.StepsLeft = b - 1
	aM = Fn6978(m, p, u, Y, g)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		y = H
		z = u
		A = p
		B = h
		C = Y
		goto a
	}
	I = aM
	goto z
A:
	m.G0 = g + 16
	if I&-3 != 0 {
		goto L
	}
	Z = 0
M:
	m.StepsLeft = b
	return Z
L:
	Z = 6
	goto M
B:
	m.StepsLeft = b - 1
	Fn2372(m, q, 16811070)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		y = q
		z = v
		A = w
		B = x
		C = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6492(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aF, aG, aH, aI, aJ, aK, aL, w, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, X, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, x, Y, y int32
	var z, Z, a4, a5, a6, a7, a8, a9, ba, A, bb, bc, B, aa, ab, C int32
	var f, ac, bd, D, E, F, G, n, H, I, be, ad, d, bf, bg, bh int32
	var bi, bj, g, bk, bl, bm, bn, bo, ae, af, ag, J, o, bp, bq, br int32
	var bs, bt, bu, bv, p, bw, bx, ah, by, bz, h, q, r, bA, ai, bB int32
	var aj, bC, bD, K, bE, s, bF, ak, t, bG, bH, al, bI, i, bJ, am int32
	var an, L, N, bK, bL, bM, ao, bN, ap, bO, O, P, Q, R, bP, bQ int32
	var bR, bS, bT, bU, j, bV, bW, bX, aq, bY, u, bZ, S, ar, as, T int32
	var v, b0, at, k, au, b1, b2, av, U, b3, b4, V, b5, b6, aw, b7 int32
	var b8, W, b9, ca, ax, ay, az, aA, aB, cb, cc, cd, ce, cf, cg, l int32
	var ch, ci, cj, aC, ck, aD, cl, cm, cn, co, cp, cq, aE, cr, cs, ct int32
	var cu, cv int32
	_ = b6
	c = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	w = l0
h:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto i
	}
	X = 0
j:
	if base.B2i32(aM == 0)|base.B2i32(X == 0) != 0 {
		goto k
	}
	aD = w
l:
	cl = m.G1
	if cl == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto h
n:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aE
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = w
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aE
	m.StepsLeft = b
	return 0
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	X = aT
	goto j
k:
	aU = m.G1
	if aU == 2 {
		goto o
	}
	x = c
	Y = c
	y = c
	z = c
	Z = c
p:
	a4 = m.G1
	if a4 == 2 {
		goto q
	}
	A = c
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	G = x
	n = Y
	H = z
	I = Z
t:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(A == ad) != 0 {
		goto u
	}
	u = G
v:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	as = n
	T = y
	v = H
x:
	b0 = m.G1
	if T != 0 {
		goto y
	}
	at = 1
z:
	if at != 0 {
		goto A
	}
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ck = m.G1
	if ck == 1 {
		goto n
	}
	aD = aC
	goto l
o:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = a3
	Y = aZ
	y = a0
	z = a1
	Z = a2
	goto p
c:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aB
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ax
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	aC = 0
	goto b
q:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	A = ba
	goto r
s:
	bc = m.G0
	B = bc - 16
	m.G0 = B
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	if aa != 0 {
		D = x
		E = aa
		F = z
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	C = 0
	f = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	ac = base.B2i32(f == C)
	if f == C {
		D = ac
		E = C
		F = f
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	D = ac
	E = bd
	F = f
d:
	G = D
	n = E
	H = F
	I = B
	goto t
u:
	d = 0
	bf = m.G1
	if bf == 2 {
		goto D
	}
	ae = d
	af = d
	ag = d
	J = d
	o = d
E:
	bp = m.G1
	if bp == 2 {
		goto F
	}
	p = d
G:
	bw = m.G1
	if bw == 0 {
		goto H
	}
	h = ae
	q = af
	r = ag
I:
	bA = m.G1
	if q != 0 {
		goto J
	}
	ai = 1
K:
	if ai != 0 {
		goto L
	}
	s = h
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	t = q
O:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(p == 1) != 0 {
		goto P
	}
	i = s
Q:
	bJ = m.G1
	if bJ == 0 {
		goto R
	}
	L = t
	N = o
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 2) != 0 {
		goto T
	}
	ao = J
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
W:
	ap = i
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		ax = G
		ay = n
		az = y
		aA = H
		aB = 0
		goto c
	}
	u = aq
	goto v
D:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = bk
	af = bl
	ag = bm
	J = bo
	o = bn
	goto E
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = R
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	aq = 0
	goto e
F:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	p = bv
	goto G
H:
	bx = m.G0
	ah = bx - 16
	m.G0 = ah
	by = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	bz = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	h = by
	q = base.B2i32(bz == 0)
	r = ah
	goto I
J:
	ai = bA
	goto K
L:
	bB = m.G1
	aj = 0
	if base.B2i32(bB == aj)|base.B2i32(p == aj) != 0 {
		goto Z
	}
	K = h
aa:
	bE = m.G1
	if bE == 0 {
		ap = K
		goto X
	}
	s = K
	goto M
Z:
	m.StepsLeft = b - 1
	bC = Fn2815(m, h, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		O = h
		P = q
		Q = o
		R = 0
		goto a
	}
	K = bC
	goto aa
N:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ak
	t = ak
	goto O
P:
	m.StepsLeft = b - 1
	bH = Fn2814(m, t, s, 7, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	bI = m.G1
	if bI == al {
		O = s
		P = t
		Q = o
		R = al
		goto a
	}
	i = bH
	goto Q
R:
	am = i + 20
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = i + 12
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	L = am
	N = an
	goto S
T:
	m.StepsLeft = b - 1
	bL = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		O = i
		P = L
		Q = N
		R = 2
		goto a
	}
	ao = bL
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = ao
	goto W
Y:
	m.G0 = r + 16
	aq = ap
	goto e
w:
	S = n + 160
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	as = ar
	T = base.B2i32(ar == S)
	v = S
	goto x
y:
	at = b0
	goto z
A:
	k = as
	au = T
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	U = au
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	V = U
af:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(A == 1) != 0 {
		goto ag
	}
f:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
ai:
	goto B
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+160))))
	av = 3
	U = base.B2i32(b2&av == av)
	goto ad
ae:
	if U != 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	V = b4
	goto af
ag:
	m.StepsLeft = b - 1
	b6 = Fn1428(m, u, V)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b7 = m.G1
	if b7 == aw {
		ax = u
		ay = k
		az = V
		aA = v
		aB = aw
		goto c
	}
	goto f
ah:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	b9 = base.B2i32(v != W)
	if v != W {
		k = W
		au = b9
		goto ab
	}
	goto ai
C:
	m.G0 = I + 16
	aC = u
	goto b
m:
	m.StepsLeft = b
	return aD
}
func Fn6504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, be, bf, bg, bh, bi, e, bj, bk, bl, bm, bn, t, Y, as, at int32
	var au, bo, bp, bq, br, bs, bt, bu, u, bv, bw, Z, av, E, i, F int32
	var bx, aw, G, v, by, aa, H, j, ab, ax, bz, ac, bA, ay, az, bB int32
	var bC, bD, bE, bF, ad, bG, bH, c, aA, bI, bJ, bK, bL, bM, bN, bO int32
	var k, bP, ae, bQ, bR, aB, aC, af, bS, aD, bT, bU, aE, bV, bW, l int32
	var bX, bY, aF, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aG, b8, b9, aH int32
	var ca, w, x, cb, cc, cd, ce, cf, cg, ag, ch, ci, cj, ck, cl, ah int32
	var aI, aJ, aK, aL, aM, cm, aN, I, n, o, cn, J, co, cp, cq, cr int32
	var cs, K, ct, cu, cv, cw, d, p, y, aO, cx, cy, cz, cA, cB, cC int32
	var cD, ai, cE, q, cF, cG, aP, aQ, aR, L, N, cH, aj, aS, cI, aT int32
	var cJ, cK, cL, aU, cM, aV, O, P, cN, cO, ak, cP, aW, cQ, cR, aX int32
	var aY, aZ, a0, cS, cT, cU, cV, cW, cX, Q, cY, cZ, c0, a1, a2, c1 int32
	var R, c2, c3, c4, al, c5, am, a3, a4, c6, a5, c7, c8, S, T, U int32
	var V, c9, da, db, dc, dd, de, f, df, dg, dh int32
	var di, g, dj, h, dk, dl, an, ao, dm, ap, aq, a6, dn, z, r, A float64
	var a7, B, a8, W float64
	var do, s, a9, ba, bb, bc, ar, C, bd, X int64
	D = 0
	be = m.G1
	if be == 2 {
		goto h
	}
	t = l0
	Y = l2
	as = D
	at = D
	au = D
	g = float64(0)
	s = 0
i:
	bo = m.G1
	if bo == 2 {
		goto j
	}
	u = D
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	E = as
	i = at
	F = au
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	G = t
	v = F
o:
	by = m.G1
	if by != 0 {
		goto p
	}
	if G != 0 {
		I = G
		n = E
		o = v
		B = g
		C = s
		goto e
	}
	aa = 2
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == aa {
		I = H
		n = aa
		o = v
		B = g
		C = s
		goto e
	}
	j = H
	ab = aa
	ax = base.B2i32(H&1 == 0)
q:
	bz = m.G1
	if ax|bz == 0 {
		goto r
	}
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(u == ay) != 0 {
		goto s
	}
	A = g
t:
	cl = m.G1
	if cl != 0 {
		goto u
	}
	if base.F64_le(A, float64(0)) != 0 {
		goto v
	}
	ba = base.I64_trunc_sat_f64_u(base.F64_mul(A, float64(1e+09)))
w:
	ah = base.F64_ge(A, float64(9.223372036854776e+18))
	if ah != 0 {
		goto x
	}
	bb = ba
y:
	if ah != 0 {
		goto z
	}
	aI = i + 8
A:
	aJ = ah
	bc = bb
	aK = aI
B:
	aL = aJ
	a7 = A
	ar = bc
	aM = aK
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	aN = aL
E:
	I = j
	n = aN
	o = aM
	B = a7
	C = ar
e:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(u == 1) != 0 {
		goto F
	}
	R = I
G:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 2) != 0 {
		goto H
	}
	al = R
I:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
	am = al
	a3 = n
	a4 = o
	a8 = B
	bd = C
K:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(u == 3) != 0 {
		goto L
	}
M:
	c8 = m.G1
	if c8 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 36
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	di = *(*float64)(unsafe.Add(a, uint32(e)+20))
	do = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = bj
	Y = bn
	as = bk
	at = bl
	au = bm
	g = di
	s = do
	goto i
c:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = V
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = X
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 36
	m.StepsLeft = b
	return 0
j:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	u = bu
	goto k
l:
	bw = m.G0
	Z = bw - 16
	m.G0 = Z
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	av = 2
	E = av
	i = Z
	F = base.B2i32(uint32(av) <= uint32(t))
	goto m
n:
	if F != 0 {
		am = t
		a3 = E
		a4 = F
		a8 = g
		bd = s
		goto K
	}
	aw = 0
	G = base.B2i32(t == aw)
	v = aw
	goto o
p:
	j = G
	ab = E
	ax = l1
	goto q
r:
	ac = j >> 1
	if 0 < ac {
		goto O
	}
	a9 = 0
P:
	aL = ac
	a7 = g
	ar = a9
	aM = i + 8
	goto C
O:
	a9 = base.I64_extend_i32_s(ac) * 1000000000
	goto P
s:
	az = 0
	bB = m.G1
	if bB == 2 {
		goto Q
	}
	c = j
	aA = az
	h = float64(0)
R:
	bI = m.G1
	if bI == 2 {
		goto S
	}
	k = az
T:
	bP = m.G1
	if bP != 0 {
		goto U
	}
	ae = base.B2i32(c == 0)
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	af = ae
X:
	bS = m.G1
	aD = 0
	if base.B2i32(bS == aD)|base.B2i32(k == aD) != 0 {
		goto Y
	}
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	aE = af
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	l = aE
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
af:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto ag
	}
	an = h
ah:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
	ao = an
aj:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 2) != 0 {
		goto ak
	}
	ap = ao
al:
	b3 = m.G1
	if b3 == 0 {
		goto am
	}
	aq = ap
an:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 3) != 0 {
		goto ao
	}
ap:
	b6 = m.G1
	if b6 == 0 {
		goto aq
	}
	a6 = aq
ar:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 4) != 0 {
		goto as
	}
	aH = c
at:
	ca = m.G1
	if ca == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ck = m.G1
	if ck == 1 {
		S = j
		T = ab
		U = v
		W = g
		X = s
		V = 0
		goto c
	}
	A = r
	goto t
Q:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dj = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	c = bG
	aA = bH
	h = dj
	goto R
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = x
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = w
	*(*float64)(unsafe.Add(a, uint32(ag)+8)) = z
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	r = float64(0)
	goto a
S:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	k = bO
	goto T
U:
	ae = aA
	goto V
W:
	if ae == 0 {
		goto av
	}
aw:
	aB = 0
	aC = base.B2i32(c&1 == aB)
	if aC == aB {
		goto ax
	}
	af = aC
	goto X
av:
	bR = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aE = bR
		goto ab
	}
	goto aw
ax:
	r = base.F64_convert_i32_s(c >> 1)
	goto a
Y:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		w = af
		z = h
		x = 0
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	l = bW&31 - 4
	goto ad
ae:
	switch l {
	case 0:
		goto ay
	case 1:
		aq = h
		goto an
	default:
		a6 = h
		goto ar
	case 6:
	case 11:
		ao = h
		goto aj
	}
	goto af
ay:
	dk = *(*float64)(unsafe.Add(a, uint32(c+12)))
	r = dk
	goto a
ag:
	m.StepsLeft = b - 1
	dl = Fn1650(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bZ = m.G1
	if bZ == aF {
		w = l
		z = h
		x = aF
		goto b
	}
	an = dl
	goto ah
ai:
	r = an
	goto a
ak:
	m.StepsLeft = b - 1
	dm = Fn4468(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		w = l
		z = ao
		x = 2
		goto b
	}
	ap = dm
	goto al
am:
	r = ap
	goto a
ao:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		w = l
		z = aq
		x = 3
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aG = 4
	m.StepsLeft = b - 1
	b8 = Fn4447(m, c, aG, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		w = l
		z = a6
		x = aG
		goto b
	}
	aH = b8
	goto at
au:
	dn = *(*float64)(unsafe.Add(a, uint32(aH+12)))
	r = dn
	goto a
u:
	aJ = ab
	bc = s
	aK = v
	goto B
v:
	ba = 0
	goto w
x:
	bb = -1
	goto y
z:
	aI = 0
	goto A
D:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ar
	aN = j
	goto E
F:
	J = 0
	co = m.G1
	if co == 2 {
		goto az
	}
	d = Y
	p = 18012304
	y = J
	aO = J
aA:
	cx = m.G1
	if cx == 2 {
		goto aB
	}
	ai = J
aC:
	cE = m.G1
	if cE != 0 {
		goto aD
	}
	q = base.B2i32(d == 0)
aE:
	cF = m.G1
	if cF == 0 {
		goto aF
	}
	aR = J
	L = y
	N = q
aG:
	cH = m.G1
	if cH == 0 {
		goto aH
	}
aI:
	cI = m.G1
	aT = 0
	if base.B2i32(cI == aT)|base.B2i32(ai == aT) != 0 {
		goto aJ
	}
aK:
	cK = m.G1
	if cK == 0 {
		goto aL
	}
aM:
	cL = m.G1
	if cL == 0 {
		goto aN
	}
	O = L
	P = N
d:
	cN = m.G1
	if cN == 0 {
		goto aO
	}
	ak = p
aP:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(ai == 1) != 0 {
		goto aQ
	}
aR:
	cR = m.G1
	if cR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		S = I
		T = n
		U = o
		W = B
		X = C
		V = a2
		goto c
	}
	R = a1
	goto G
az:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	cu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d = ct
	p = cu
	y = cw
	aO = cv
	goto aA
g:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = a0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aY
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	a1 = 0
	goto f
aB:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ai = cD
	goto aC
aD:
	q = aO
	goto aE
aF:
	if q != 0 {
		O = y
		P = q
		goto d
	}
	if d&3 != 0 {
		O = y
		P = q
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if cG&31 != 12 {
		O = y
		P = q
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aQ = aP & -2
	aR = aQ
	L = aP
	N = aQ
	goto aG
aH:
	aj = aR
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == aj {
		goto aM
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aS != 0 {
		aj = aS
		goto aT
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2371(m, N, p)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aX = p
		aY = L
		aZ = N
		a0 = 0
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aU = d + 20
	if L&1 != 0 {
		goto aU
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cM
aV:
	a1 = aV
	goto f
aU:
	aV = aU
	goto aV
aO:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = cO
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2372(m, d, ak)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cQ = m.G1
	if cQ == aW {
		aX = ak
		aY = O
		aZ = P
		a0 = aW
		goto g
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	c3 = Fn6539(m, R, n, o)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		S = R
		T = n
		U = o
		W = B
		X = C
		V = 2
		goto c
	}
	al = c3
	goto I
J:
	m.G0 = i + 16
	m.StepsLeft = b
	return al
L:
	a5 = 1
	m.StepsLeft = b - 1
	Fn6954(m, am, 0, a5)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == a5 {
		S = am
		T = a3
		U = a4
		W = a8
		X = bd
		V = 3
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6640(m, w, f, j)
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
	Fn6641(m, i, n)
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
	x = 18008752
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
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = V
	aW = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	I = aY
	J = H
	goto G
H:
	m.StepsLeft = b - 1
	a0 = Fn2826(m, I, F, G, x)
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
	Fn2819(m, c, d)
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
	bq = Fn6568(m, c)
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
func Fn6590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6640(m, w, f, j)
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
	Fn6642(m, i, n)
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
	x = 18008752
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
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = V
	aW = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	I = aY
	J = H
	goto G
H:
	m.StepsLeft = b - 1
	a0 = Fn2826(m, I, F, G, x)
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
	Fn2819(m, c, d)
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
	bq = Fn6586(m, c)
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
func Fn6620(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a2, a3, a4, a5, a6, t, a7, a8, a9, ba, bb, c, S, T, U int32
	var V, bc, bd, be, bf, bg, bh, bi, h, bj, ap, u, bk, bl, bm, bn int32
	var bo, v, bp, bq, br, bs, bt, d, w, x, aq, ar, bu, bv, bw, bx int32
	var by, bz, bA, J, bB, bC, as, k, y, bD, bE, at, au, W, z, A int32
	var bF, K, X, Y, bG, av, bH, bI, aw, bJ, ax, bK, L, bL, B, C int32
	var D, bM, ay, bN, bO, az, aA, aB, bP, bQ, bR, Z, bS, bT, bU, aa int32
	var ab, ac, ad, bV, bW, bX, bY, bZ, b0, E, b1, b2, b3, aC, b4, f int32
	var b5, aD, aE, i, N, j, b6, g, b7, b8, b9, aF, ca, ae, cb, O int32
	var cc, cd, ce, af, cf, P, cg, ch, ci, aG, Q, F, cj, ck, G, cl int32
	var aH, cm, aI, cn, co, cp, cq, cr, ag, cs, ct, cu, R, ah, aJ, cv int32
	var cw, cx, cy, cz, cA, cB, aK, cC, cD, ai, cE, aL, cF, cG, aM, cH int32
	var cI, cJ, cK, cL, cM, cN, aj, cO, cP, cQ, aN, cR, ak, cS, aO, cT int32
	var aP, aQ, e, al, am, cU, cV, aR, an, cW, aS, cX, cY, cZ, c0, c1 int32
	var aT, c2, c3, H, aU, c4, c5, c6, c7, c8, c9, da, aV, db, dc, ao int32
	var dd, aW, de, df, aX, dg, dh, di, dj, dk, dl, dm, aY, dn, do, dp int32
	var aZ, dq, a0, a1, dr, l, n, o, p, q, r, ds, dt, du, dv, dw int32
	var dx, I, dy, dz, dA int32
	s = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	S = s
	T = s
	U = s
	V = s
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	h = s
k:
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(h == ap) != 0 {
		goto l
	}
	f = T
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	i = S
	N = U
	j = V
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	g = N
q:
	b7 = m.G1
	if b7 == 0 {
		goto r
	}
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	ae = c
u:
	cb = m.G1
	if cb == 0 {
		Q = ae
		F = g
		goto b
	}
	O = ae
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	af = O
x:
	cf = m.G1
	if cf == 0 {
		Q = af
		F = g
		goto b
	}
	P = af
y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	aG = P
A:
	Q = aG
	F = g
b:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	G = Q
C:
	cl = m.G1
	if G != 0 {
		goto D
	}
	aH = 1
E:
	if aH != 0 {
		goto F
	}
	aO = G
G:
	cT = m.G1
	if cT == 0 {
		goto H
	}
	e = aO
	al = i
	am = f
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	an = al
K:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	a0 = an
M:
	a1 = a0
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a7
	S = bb
	T = a8
	U = a9
	V = ba
	goto i
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = r
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = q
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	m.StepsLeft = b
	return 0
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto k
l:
	u = 0
	bk = m.G1
	if bk == 2 {
		goto P
	}
	d = c
	w = u
	x = u
	aq = u
	ar = u
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	J = u
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	k = aq
	y = ar
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	W = w
	z = x
	A = k
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	Y = W
Y:
	bG = m.G1
	av = 0
	if base.B2i32(bG == av)|base.B2i32(J == av) != 0 {
		goto Z
	}
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	aw = Y
ac:
	bJ = m.G1
	if bJ == 0 {
		goto ad
	}
	B = aw
	C = z
	D = A
c:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(J == 1) != 0 {
		goto ae
	}
af:
	bO = m.G1
	if bO == 0 {
		goto ag
	}
	az = B
	aA = C
	aB = D
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	Z = az
aj:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(J == 2) != 0 {
		goto ak
	}
al:
	bU = m.G1
	if bU == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b4 = m.G1
	if b4 == 1 {
		l = c
		n = S
		o = T
		p = U
		q = V
		r = 0
		goto a
	}
	f = aC
	goto m
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	br = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = bp
	w = bq
	x = bt
	aq = br
	ar = bs
	goto Q
d:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ad
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ab
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	aC = 0
	goto e
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	J = bA
	goto S
T:
	bC = m.G0
	as = bC - 16
	m.G0 = as
	k = base.B2i32(d == 0)
	y = as
	goto U
V:
	if k != 0 {
		B = w
		C = x
		D = k
		goto c
	}
	if d&3 != 0 {
		B = w
		C = x
		D = k
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 12 {
		B = w
		C = x
		D = k
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+16)))
	au = at & -2
	W = au
	z = at
	A = au
	goto W
X:
	K = W
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 18008752 {
		aw = K
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if X != 0 {
		K = X
		goto an
	}
	Y = X
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2371(m, A, 18008752)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aa = Y
		ab = z
		ac = A
		ad = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ax = d + 20
	if z&1 == 0 {
		goto ao
	}
	L = ax
ap:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(L+28))))
	if bL&14336 == 6144 {
		az = L
		aA = z
		aB = A
		goto ah
	}
	m.G0 = y + 16
	aC = L
	goto e
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(ax)))
	L = bK
	goto ap
ae:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16859712)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bN = m.G1
	if bN == ay {
		aa = B
		ab = C
		ac = D
		ad = ay
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	bR = Fn4410(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	Z = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16958983, y)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aa = Z
		ab = aA
		ac = aB
		ad = 2
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aD = f + 28
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	i = aD
	N = aE
	j = aE & 16384
	goto o
p:
	if j != 0 {
		Q = c
		F = N
		goto b
	}
	g = int32(uint32(N)>>11)&7 - 1
	goto q
r:
	switch g {
	case 0:
	case 1:
		O = c
		goto v
	default:
		P = c
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	b9 = Fn6568(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ca = m.G1
	if ca == aF {
		l = c
		n = i
		o = f
		p = g
		q = j
		r = aF
		goto a
	}
	ae = b9
	goto u
w:
	m.StepsLeft = b - 1
	cd = Fn6585(m, O)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		l = O
		n = i
		o = f
		p = g
		q = j
		r = 2
		goto a
	}
	af = cd
	goto x
z:
	m.StepsLeft = b - 1
	ch = Fn6586(m, P)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = P
		n = i
		o = f
		p = g
		q = j
		r = 3
		goto a
	}
	aG = ch
	goto A
B:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	G = base.B2i32(ck&14336 != 2048)
	goto C
D:
	aH = cl
	goto E
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 4) != 0 {
		goto aq
	}
	ak = G
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	aO = ak
	goto G
aq:
	aI = 0
	cn = m.G1
	if cn == 2 {
		goto at
	}
	R = 16910486
	ah = 3
	aJ = aI
au:
	cv = m.G1
	if cv == 2 {
		goto av
	}
	aK = aI
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	ai = aJ
ay:
	cE = m.G1
	aL = 0
	if base.B2i32(cE == aL)|base.B2i32(aK == aL) != 0 {
		goto az
	}
	aM = R
aA:
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		l = G
		n = i
		o = f
		p = F
		q = j
		r = 4
		goto a
	}
	ak = aN
	goto ar
at:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	R = cs
	ah = ct
	aJ = cu
	goto au
aC:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = R
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aN = 0
	goto f
av:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aK = cB
	goto aw
ax:
	cD = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = cD
	goto ay
az:
	m.StepsLeft = b - 1
	cF = Fn5906(m, ai, R, ah, 2)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aC
	}
	aM = cF
	goto aA
aB:
	aN = aM
	goto f
as:
	m.StepsLeft = b
	return ak
H:
	aP = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aQ = 2
	e = aP
	al = aQ
	am = base.B2i32(aP == aQ)
	goto I
J:
	if am != 0 {
		a1 = al
		goto N
	}
	if e == 0 {
		goto aD
	}
	if e&3 != 0 {
		goto aE
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = base.B2i32(cV&31 == 5)
	if aR == 0 {
		goto aF
	}
	an = aR
	goto K
aD:
	m.StepsLeft = b
	return e
aE:
	m.StepsLeft = b
	return e
aF:
	m.StepsLeft = b
	return e
L:
	aS = 0
	cX = m.G1
	if cX == 2 {
		goto aG
	}
	H = e
	aU = aS
aH:
	c4 = m.G1
	if c4 == 2 {
		goto aI
	}
	aV = aS
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	ao = aU
aL:
	dd = m.G1
	aW = 0
	if base.B2i32(dd == aW)|base.B2i32(aV == aW) != 0 {
		goto aM
	}
	aX = H
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		l = e
		n = an
		o = am
		p = F
		q = j
		r = 5
		goto a
	}
	a0 = aZ
	goto M
aG:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	H = c2
	aU = c3
	goto aH
aP:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = H
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ao
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	aZ = 0
	goto g
aI:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aV = da
	goto aJ
aK:
	m.StepsLeft = b - 1
	dc = Fn4410(m, H)
	a = m.M
	b = m.StepsLeft
	ao = dc
	goto aL
aM:
	m.StepsLeft = b - 1
	de = Fn5911(m, ao, H)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aP
	}
	aX = de
	goto aN
aO:
	aZ = aX
	goto g
O:
	m.StepsLeft = b
	return a1
}
func Fn6753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, aW, aX, c int32
	var q, H, ad, ae, af, ag, ah, aY, aZ, a0, a1, a2, a3, a4, k, a5 int32
	var a6, I, ai, J, K, r, l, a7, L, aj, a8, ak, N, al, a9, ba int32
	var i, am, an, O, P, Q, s, bb, ao, R, bc, bd, be, bf, bg, ap int32
	var bh, bi, j, aq, bj, bk, bl, bm, bn, bo, bp, S, bq, ar, t, as int32
	var br, u, bs, at, bt, bu, T, bv, n, au, bw, bx, U, by, bz, av int32
	var bA, aw, bB, ax, ay, az, bC, bD, bE, bF, bG, bH, aA, bI, bJ, bK int32
	var V, bL, aB, d, f, v, w, bM, bN, aC, x, W, X, Y, Z, bO int32
	var aD, bP, bQ, aE, o, aF, p, aG, bR, aH, aa, y, z, bS, A, bT int32
	var bU, bV, aI, bW, bX, aJ, ab, ac, bY, bZ, b0, aK, b1, B, C, D int32
	var E, F, G, b2, b3, b4, b5, b6, b7, g, b8, b9, ca int32
	h = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	c = l0
	q = l1
	H = l2
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	k = h
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	J = ad
	K = ae
	r = af
	l = ag
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	O = J
	P = K
	Q = r
	s = ah
l:
	bb = m.G1
	ao = 0
	if base.B2i32(bb == ao)|base.B2i32(k == ao) != 0 {
		goto m
	}
	aB = Q
n:
	d = O
	f = P
	v = aB
	w = s
c:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	aC = c
p:
	x = aC
	W = d
	X = f
	Y = v
	Z = w
q:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	aE = x
	o = W
	aF = X
	p = Y
	aG = Z
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	aa = aE
	y = aF
	z = aG
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	A = aa
y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	aI = A
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	aJ = y
C:
	ab = aI
	ac = aJ
D:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aK = o
F:
	b1 = m.G1
	if b1 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aQ
	q = aX
	H = aR
	ad = aS
	ae = aT
	af = aV
	ag = aU
	ah = aW
	goto f
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = G
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 32
	m.StepsLeft = b
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	k = a4
	goto h
i:
	a6 = m.G0
	I = a6 - 16
	m.G0 = I
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	J = base.B2i32(c <= 0)
	K = 1
	r = ai
	l = I
	goto j
k:
	if J == 0 {
		goto H
	}
	i = 0
	am = base.B2i32(i <= c)
	if i <= c {
		d = i
		f = i
		v = r
		w = am
		goto c
	}
	x = c
	W = i
	X = i
	Y = r
	Z = am
	goto q
I:
	an = c - 1
	O = an
	P = base.B2i32(an != 0)
	Q = L
	s = aj
	goto l
H:
	L = 2
	aj = *(*int32)(unsafe.Add(a, uint32(c<<(uint(L)%32)+q-4)))
	a8 = m.G0
	ak = 16
	N = a8 - ak
	m.G0 = N
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = al
	a9 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	ba = Fn6940(m, a9)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ak
	if ba != 0 {
		goto I
	}
	d = c
	f = K
	v = L
	w = aj
	goto c
m:
	R = 0
	bc = m.G1
	if bc == 2 {
		goto J
	}
	j = s
	aq = R
K:
	bj = m.G1
	if bj == 2 {
		goto L
	}
	S = R
M:
	bq = m.G1
	if bq == 0 {
		goto N
	}
	t = aq
	as = R
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	u = t
Q:
	bs = m.G1
	at = 0
	if base.B2i32(bs == at)|base.B2i32(S == at) != 0 {
		goto R
	}
	T = j
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	n = T
	au = u
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	U = au
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(S == 1) != 0 {
		goto X
	}
	aw = n
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		B = c
		C = O
		D = P
		E = Q
		F = s
		G = 0
		goto a
	}
	aB = V
	goto n
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	j = bh
	aq = bi
	goto K
d:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = az
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	V = 0
	goto b
L:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	S = bp
	goto M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	t = ar
	as = ar & 32768
	goto O
P:
	if as != 0 {
		n = j
		au = t
		goto U
	}
	u = int32(uint32(t)>>16) & 15
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn3097(m, j, u)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		ax = j
		ay = u
		az = 0
		goto d
	}
	T = bt
	goto S
T:
	V = T
	goto b
V:
	bx = *(*int32)(unsafe.Add(a, uint32(n+28)))
	U = bx
	goto W
X:
	m.StepsLeft = b - 1
	bz = Fn3097(m, n, U)
	a = m.M
	b = m.StepsLeft
	av = 1
	bA = m.G1
	if bA == av {
		ax = n
		ay = U
		az = av
		goto d
	}
	aw = bz
	goto Y
Z:
	V = aw
	goto b
o:
	bN = base.B2i32(d == f+base.B2i32(uint32(f) < uint32(d)))
	if d == f+base.B2i32(uint32(f) < uint32(d)) {
		aE = bN
		o = d
		aF = f
		p = v
		aG = w
		goto u
	}
	aC = d
	goto p
r:
	m.StepsLeft = b - 1
	Fn6954(m, x, 0, 2)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bP = m.G1
	if bP == aD {
		B = x
		C = W
		D = X
		E = Y
		F = Z
		G = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aH = 2
	aa = 0
	y = aH
	z = base.B2i32(p == aH)
	goto w
x:
	if z != 0 {
		ab = aa
		ac = y
		goto D
	}
	A = l + 12
	goto y
z:
	m.StepsLeft = b - 1
	bU = Fn6711(m, p, A, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		B = A
		C = o
		D = y
		E = p
		F = z
		G = 2
		goto a
	}
	aI = bU
	goto A
B:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = bX
	goto C
E:
	m.StepsLeft = b - 1
	bZ = Fn6715(m, o, q, H, ab, ac)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		B = ab
		C = o
		D = ac
		E = p
		F = z
		G = 3
		goto a
	}
	aK = bZ
	goto F
G:
	m.G0 = l + 16
	m.StepsLeft = b
	return aK
}
func Fn6859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, d int32
	var f, D, s, i, af, ag, ah, aV, aW, aX, aY, aZ, a0, a1, t, a2 int32
	var E, a3, ai, F, a4, aj, a5, G, u, v, a6, H, j, g, p, a7 int32
	var ak, w, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, bi, I, x int32
	var J, al, am, an, bj, bk, bl, bm, bn, bo, bp, ao, bq, br, K, bs int32
	var bt, ap, aq, y, L, N, O, P, bu, ar, as, bv, bw, at, bx, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG, au, bH, h, bI, z, n, bJ int32
	var bK, av, aw, ax, ay, az, aA, q, A, aB, aC, bL, aD, o, B, bM int32
	var Q, R, bN, aE, bO, C, bP, aF, S, aG, aH, T, U, V, W, bQ int32
	var X, bR, bS, bT, bU, Y, Z, aa, ab, ac, ad, ae, bV, bW, bX, bY int32
	var bZ, b0, e, b1, b2, b3 int32
	r = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	d = l0
	f = l1
	D = l2
	s = l3
	i = l4
	af = r
	ag = r
	ah = r
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	t = r
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	H = D
	j = af
	g = ag
	p = ah
l:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(t == ak) != 0 {
		goto m
	}
	h = H
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	z = d
	n = s
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	ay = z
	az = f
	aA = j
r:
	q = ay
	A = az
	aB = aA
	aC = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto t
	}
	o = aB
	B = aC
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	R = B
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
y:
	C = R
d:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	aG = q
	aH = A
A:
	T = aG
	U = aH
	V = o
	W = C
e:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	X = T
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(t == 2) != 0 {
		goto F
	}
a:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aN
	f = aU
	D = aO
	s = aP
	i = aQ
	af = aR
	ag = aS
	ah = aT
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ae
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ad
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 32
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
	t = a1
	goto j
k:
	E = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[68]))
	ai = a3 + D&524287*20 + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = base.B2i32(F&256 == E)
	if F&256 == E {
		u = E
		v = a4
		goto c
	}
	aj = 1
	a5 = base.B2i32(d == 0)
	if d == 0 {
		u = aj
		v = a5
		goto c
	}
	G = d & 3
	if G != 0 {
		u = aj
		v = G
		goto c
	}
	u = base.B2i32(F&30 != 2)
	v = G
c:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	H = ai
	j = u
	g = a6
	p = v
	goto l
m:
	w = 0
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	I = d
	x = s
	J = j
	al = w
	am = w
	an = w
I:
	bj = m.G1
	if bj == 2 {
		goto J
	}
	ao = w
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	y = x
	L = J
	N = al
	O = am
	P = an
M:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(ao == ar) != 0 {
		goto N
	}
	at = y
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = m.G1
	if bH == 1 {
		Y = d
		Z = f
		aa = H
		ab = s
		ac = j
		ad = p
		ae = 0
		goto b
	}
	h = au
	goto n
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	I = bd
	x = be
	J = bf
	al = bi
	am = bg
	an = bh
	goto I
Q:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	au = 0
	goto f
J:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ao = bp
	goto K
L:
	br = m.G0
	K = br - 16
	m.G0 = K
	bs = *(*int32)(unsafe.Add(a, _consts[68]))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+x&524287*20+17))))
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ap
	if J != 0 {
		goto R
	}
	aq = 53274
S:
	y = x & -1610612737
	L = aq
	N = ap
	O = K
	P = bt<<2 + 12
	goto M
R:
	aq = 53530
	goto S
N:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn2811(m, N, I, L, y, as, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto Q
	}
	at = bv
	goto O
P:
	m.G0 = O + 16
	au = at
	goto f
o:
	z = base.B2i32(f == 0)
	n = h + 12
	goto p
q:
	if z != 0 {
		T = z
		U = f
		V = j
		W = p
		goto e
	}
	bK = base.B2i32(g == 0)
	if g == 0 {
		T = bK
		U = f
		V = j
		W = p
		goto e
	}
	av = g << 2
	aw = 0
	ax = base.B2i32(av == aw)
	if ax == aw {
		goto T
	}
U:
	ay = n
	az = g
	aA = ax
	goto r
T:
	base.MemoryCopy(m, n, f+12, av)
	goto U
t:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	o = aD
	B = base.B2i32(aD == 0)
	goto u
v:
	if B != 0 {
		C = B
		goto d
	}
	Q = o & 3
	if Q != 0 {
		C = Q
		goto d
	}
	R = Q
	goto w
x:
	m.StepsLeft = b - 1
	Fn2819(m, h, o)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bO = m.G1
	if bO == aE {
		Y = q
		Z = A
		aa = h
		ab = n
		ac = o
		ad = R
		ae = aE
		goto b
	}
	goto y
z:
	aF = q + 4
	S = A - 1
	if S != 0 {
		q = aF
		A = S
		aB = o
		aC = C
		goto s
	}
	aG = aF
	aH = S
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(n+g<<2))) = i
	X = base.B2i32(i == 0)
	goto C
D:
	if X != 0 {
		goto a
	}
	if i&3 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn2819(m, h, i)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		Y = X
		Z = U
		aa = h
		ab = n
		ac = V
		ad = W
		ae = 2
		goto b
	}
	goto a
G:
	m.StepsLeft = b
	return h
}
func Fn7086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	an = Fn6971(m, k, 158, p)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4007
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
	av = Fn7053(m, j, w, x)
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
func Fn7291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, g, h, j int32
	var d, T, U, aO, aP, aQ, aR, aS, aT, aU, n, aV, aW, V, c, W int32
	var aX, X, aY, Y, aZ, z, a0, Z, a1, a2, a3, a4, a5, A, a6, a7 int32
	var a8, B, C, D, a9, ba, bb, bc, bd, be, bf, aa, bg, o, bh, ab int32
	var bi, bj, ac, bk, bl, bm, bn, bo, bp, bq, E, br, bs, bt, ad, bu int32
	var e, bv, ae, bw, p, F, bx, q, by, k, bz, bA, bB, bC, bD, r int32
	var bE, bF, bG, bH, s, af, ag, ah, bI, bJ, bK, bL, bM, bN, bO, ai int32
	var bP, bQ, G, aj, ak, al, am, an, bR, t, bS, ao, u, ap, v, bT int32
	var aq, bU, ar, as, at, au, av, bV, H, I, bW, aw, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, w, b5, b6, b7, ax, b8, ay, b9, J, az, ca, x int32
	var cb, cc, cd, aA, ce, K, L, cf, cg, y, ch, ci, N, cj, aB, ck int32
	var cl, aC, O, cm, P, Q, R, S, cn, co, cp, cq, cr, cs, i, ct int32
	var cu, cv int32
	l = 0
	aD = m.G1
	if aD == 2 {
		goto i
	}
	g = l0
	h = l1
	j = l2
	d = l3
	T = l
	U = l
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	n = l
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	c = T
	W = l
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	z = U
p:
	a0 = m.G1
	Z = 0
	if base.B2i32(a0 == Z)|base.B2i32(n == Z) != 0 {
		goto q
	}
	e = d
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	p = g
	F = h
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	q = p
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	ay = q
y:
	b9 = m.G1
	if b9 != 0 {
		goto z
	}
	J = z + 628
A:
	az = ay
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca != 0 {
		goto C
	}
	x = c + 12
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	aA = x
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	L = aA
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	aC = L
J:
	O = aC
c:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aI
	h = aN
	j = aJ
	d = aK
	T = aL
	U = aM
	goto j
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = S
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	m.StepsLeft = b
	return 0
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	n = aU
	goto l
m:
	aW = m.G0
	V = aW - 16
	m.G0 = V
	c = V
	W = base.B2i32(32767 < uint32(g))
	goto n
o:
	if W != 0 {
		goto b
	}
	if 8191 < uint32(h) {
		goto b
	}
	if 7 < uint32(j) {
		goto b
	}
	if d == 0 {
		X = 1
		O = g<<17 | h<<4 | j<<(uint(X)%32) | X
		goto c
	}
b:
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if d != 0 {
		goto L
	}
M:
	z = aY
	goto p
L:
	Y = d + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aZ + 1
	goto M
q:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	B = 10
	C = d
	D = 20
O:
	a9 = m.G1
	if a9 == 2 {
		goto P
	}
	aa = 0
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	o = B
S:
	bh = m.G1
	ab = 0
	if base.B2i32(bh == ab)|base.B2i32(aa == ab) != 0 {
		goto T
	}
	ac = o
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		P = g
		Q = h
		R = d
		S = 0
		goto a
	}
	e = ad
	goto r
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = a6
	C = a7
	D = a8
	goto O
W:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	ad = 0
	goto d
P:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aa = bf
	goto Q
R:
	o = B<<12 | 256 | 26
	goto S
T:
	m.StepsLeft = b - 1
	bi = Fn2815(m, C, o, D)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto W
	}
	ac = bi
	goto U
V:
	ad = ac
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = j
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	ae = e + 8
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	bw = *(*int32)(unsafe.Add(a, _consts[13]))
	p = bw
	F = ae
	goto t
u:
	if p != 0 {
		ay = p
		goto y
	}
	q = c + 8
	goto v
w:
	k = 0
	bz = m.G1
	if bz == 2 {
		goto X
	}
	s = q
	af = k
	ag = k
	ah = k
Y:
	bI = m.G1
	if bI == 2 {
		goto Z
	}
	ai = k
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	ao = k
	u = af
	ap = ag
	v = ah
ac:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	I = ap
ae:
	bW = m.G1
	aw = 0
	if base.B2i32(bW == aw)|base.B2i32(ai == aw) != 0 {
		goto af
	}
e:
	bY = m.G1
	if bY == 0 {
		goto ag
	}
f:
	ax = 1
	b8 = m.G1
	if b8 == ax {
		P = q
		Q = F
		R = e
		S = ax
		goto a
	}
	goto x
X:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = bE
	af = bH
	ag = bF
	ah = bG
	goto Y
ah:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	goto f
Z:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ai = bO
	goto aa
ab:
	bQ = m.G0
	G = bQ - 16
	m.G0 = G
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	if ak != 0 {
		t = ak
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = al
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if an == am {
		t = am
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an+12)))
	t = bR
g:
	bS = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	ao = base.B2i32(t != bS)
	u = G
	ap = t
	v = aj
	goto ac
ad:
	if ao == 0 {
		goto ai
	}
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	if as != 0 {
		H = as
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if av == au {
		H = au
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(av+12)))
	H = bV
h:
	I = H
	goto ae
ai:
	aq = v + 48
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bU + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	goto e
af:
	m.StepsLeft = b - 1
	Fn7437(m, I, v, s)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ah
	}
	goto e
ag:
	m.G0 = u + 16
	goto f
z:
	J = F
	goto A
C:
	x = az
	goto D
E:
	m.StepsLeft = b - 1
	cc = Fn5831(m, J, e, 4016, x)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		P = x
		Q = J
		R = e
		S = 2
		goto a
	}
	aA = cc
	goto F
G:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		az = K
		goto B
	}
	L = K
	goto H
I:
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	if cg != 0 {
		O = L
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	ch = *(*int32)(unsafe.Add(a, uint32(y+184)))
	ci = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if ch == ci {
	}
	N = y + 48
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	aB = cj - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if ck == 0 {
		goto aj
	}
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = cl
	goto J
aj:
	*(*int32)(unsafe.Add(a, uint32(y+44))) = 0
	goto ak
K:
	m.G0 = c + 16
	m.StepsLeft = b
	return O
}
func Fn7343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, R, S, T, U, V, b, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, g, h, d, i, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, ao, ap, aq, ar, as int32
	var at, au, O, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, aL, P, aM, aN, Q, aO, aP, aQ, aR, aS, aT, aU, c, aV int32
	var aW, aX int32
	e = 0
	R = m.G1
	if R == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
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
	L = e
	N = e
b:
	ao = m.G1
	if ao == 2 {
		goto c
	}
	O = e
d:
	av = m.G1
	if av == 0 {
		goto e
	}
	j = d
	k = z
	l = A
	n = B
	o = C
	p = D
	q = E
	r = F
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
	y = N
f:
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(O == P) != 0 {
		goto g
	}
	Q = g
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 72
	V = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = W
	h = X
	d = Y
	i = Z
	z = an
	A = aa
	B = ab
	C = ac
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	I = ai
	J = aj
	K = ak
	L = al
	N = am
	goto b
j:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 72
	m.StepsLeft = f
	return 0
c:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	O = au
	goto d
e:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+40)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aI = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+52)))
	aK = *(*int32)(unsafe.Add(a, uint32(d+56)))
	j = aK
	k = aJ
	l = aw
	n = ax
	o = ay
	p = az
	q = aA
	r = aB
	s = aC
	t = aD
	u = aE
	v = aF
	w = aG
	x = aH
	y = aI
	goto f
g:
	m.StepsLeft = f - 1
	aM = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, v, w, x, y, k, j)
	a = m.M
	f = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto j
	}
	Q = aM
	goto h
i:
	m.StepsLeft = f
	return Q
}
func Fn7368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, h, O, b, k, l, n, o, p, q, r, s int32
	var t, u, v, aF, aG, aH, aI, aJ, aK, aL, w, aM, aN, i, aO, aP int32
	var x, y, P, Q, R, aQ, S, T, aR, j, z, aS, U, V, aT, aU int32
	var g, A, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, B int32
	var C, D, E, F, G, H, I, J, K, L, N, a8, a9, W, ba, X int32
	var bb, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, bc int32
	var bd, be, bf, bg, bh, d, bi, bj, bk int32
	e = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	h = l0
	O = l1
	b = l2
	k = l3
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
	s = e
	t = e
	u = e
	v = e
d:
	aF = m.G1
	if aF == 2 {
		goto e
	}
	w = e
f:
	aM = m.G1
	if aM == 0 {
		goto g
	}
	i = O
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	j = h
	z = i
j:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(w == U) != 0 {
		goto k
	}
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	g = j
	A = z
a:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	B = A
	C = b
	D = l
	E = n
	F = o
	G = p
	H = q
	I = r
	J = s
	K = t
	L = u
	N = v
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(w == 1) != 0 {
		goto p
	}
	X = g
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 56
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = ar
	O = as
	b = at
	k = au
	l = aE
	n = av
	o = aw
	p = ax
	q = ay
	r = az
	s = aA
	t = aB
	u = aC
	v = aD
	goto d
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = al
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 56
	m.StepsLeft = f
	return 0
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto f
g:
	aN = *(*int32)(unsafe.Add(a, _consts[13]))
	i = aN
	goto h
i:
	if i != 0 {
		g = h
		A = i
		goto a
	}
	aP = m.G0
	x = 16
	y = aP - x
	m.G0 = y
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P+28)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+x)))
	S = *(*int32)(unsafe.Add(a, uint32(aQ+32)))
	m.G0 = y + x
	T = base.B2i32(S == R)
	if S == R {
		g = h
		A = T
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[69]))
	j = aR
	z = T
	goto j
k:
	V = 0
	m.StepsLeft = f - 1
	Fn2345(m, j, 16811110, V)
	a = m.M
	f = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Y = j
		Z = z
		aa = b
		ab = l
		ac = n
		ad = o
		ae = p
		af = q
		ag = r
		ah = s
		ai = t
		aj = u
		ak = v
		al = V
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	B = aW
	C = a7
	D = a6
	E = aX
	F = aY
	G = aZ
	H = a0
	I = a1
	J = a2
	K = a3
	L = a4
	N = a5
	goto o
p:
	m.StepsLeft = f - 1
	a9 = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, B, E, F, G, H, I, J, K, L, N, D, C)
	a = m.M
	f = m.StepsLeft
	W = 1
	ba = m.G1
	if ba == W {
		Y = g
		Z = B
		aa = C
		ab = D
		ac = E
		ad = F
		ae = G
		af = H
		ag = I
		ah = J
		ai = K
		aj = L
		ak = N
		al = W
		goto b
	}
	X = a9
	goto q
r:
	m.StepsLeft = f
	return X
}
func Fn7607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, c, g, s int32
	var A, B, k, ar, as, at, au, av, aw, ax, t, ay, C, l, d, az int32
	var D, n, u, aA, aB, E, v, aC, F, G, e, H, o, aD, aE, w int32
	var I, J, p, aF, K, aG, aH, L, aI, aJ, N, q, O, aK, h, r int32
	var x, aL, y, P, Q, R, S, T, U, aM, V, aN, aO, aP, aQ, aR int32
	var aS, aT, W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, z, a3, Y int32
	var Z, a4, a5, a6, a7, a8, a9, ba, bb, aa, bc, bd, be, bf, bg, ab int32
	var bh, bi, ac, ad, ae, af, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_ = a4
	j = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	g = l1
	s = l2
	A = j
	B = j
	k = j
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	t = j
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	l = A
	d = B
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	n = l
	u = j
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	e = n
	H = u
	o = k
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
o:
	aF = m.G1
	K = 0
	if base.B2i32(aF == K)|base.B2i32(t == K) != 0 {
		goto p
	}
	L = e
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	N = d
s:
	q = L
	O = N
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
v:
	h = q
	r = O
	x = o
a:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	S = h
	T = r
	U = x
x:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	m.StepsLeft = b
	return
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = al
	g = aq
	s = am
	A = an
	B = ao
	k = ap
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = af
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = b
	return
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = ax
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	l = base.B2i32(C == -1)
	d = C
	goto i
j:
	if l != 0 {
		S = l
		T = d
		U = k
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D
	u = base.B2i32(D == 0)
	goto k
l:
	if u == 0 {
		goto B
	}
	E = c + 4
	v = *(*int32)(unsafe.Add(a, uint32(E)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != aC {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	H = base.B2i32(G == 0)
	o = F
	goto m
B:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	h = n
	r = d
	x = k
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(E))) = v + 32
	h = v
	r = d
	x = k
	goto a
n:
	if H != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = aE - w
	J = e + w
	p = (-12 - J) & 31
	if uint32(I) < uint32(p) {
		goto c
	}
	if !(uint32(I-p) < 1024) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = p + w + 1024
		q = p + (J + 12)
		O = d
		goto t
	}
c:
	goto o
p:
	m.StepsLeft = b - 1
	aG = Fn7533(m, o, 1024, 32)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = e
		ad = d
		ae = o
		af = 0
		goto b
	}
	L = aG
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aJ
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q + 1024
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q + 32
	goto v
w:
	y = 4
	*(*int32)(unsafe.Add(a, uint32(h+y))) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	P = g + y
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 8
	if Q != 0 {
		goto D
	}
	R = 0
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	m.StepsLeft = b
	return
D:
	R = (Q - y) & -32
	goto E
y:
	V = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	W = V
G:
	aU = m.G1
	if aU == 2 {
		goto H
	}
	X = V
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
	z = W
K:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
O:
	ab = 1
	bh = m.G1
	if bh == ab {
		ac = S
		ad = T
		ae = U
		af = ab
		goto b
	}
	goto z
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = aT
	goto G
P:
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
	*(*int32)(unsafe.Add(a, uint32(bd))) = z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + aa
	goto O
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto I
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	z = a2
	goto K
L:
	Z = 1
	m.StepsLeft = b - 1
	a4 = Fn8174(m, 16965872, 33, Z, z)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7712(m *base.Module, l0 int32, l1 int32) int32 {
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
	aG = Fn7533(m, p, h, 4)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	B = a2
	goto J
K:
	Z = 1
	m.StepsLeft = c - 1
	a4 = Fn8174(m, 16965872, 33, Z, B)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7836(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, c int32
	var h, e, N, O, E, F, G, an, ao, ap, aq, ar, as, at, j, au int32
	var P, av, p, i, aw, Q, R, ax, ay, q, k, l, n, az, S, aA int32
	var aB, aC, r, aD, aE, T, aF, U, aG, V, W, X, H, aH, Y, aI int32
	var o, I, aJ, Z, J, aK, aL, s, t, K, u, v, aM, aN, aO, aP int32
	var L, aQ, aR, aS, aT, w, x, y, z, A, B, C, D, aU, aV, aW int32
	var aX, aY, aZ, f, a0, a1, a2 int32
	_ = aR
	g = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	h = l1
	e = l2
	N = g
	O = g
	E = g
	F = g
	G = g
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	j = g
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	p = N
	i = O
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	q = p
	k = E
	l = F
	n = G
j:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(j == S) != 0 {
		goto k
	}
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	r = q
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	U = r
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
r:
	V = U
	W = k
	X = l
	H = n
s:
	aH = m.G1
	if aH == 0 {
		goto t
	}
	o = h
	I = i
u:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	s = e
	t = V
	K = I
	u = W
	v = X
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	L = s
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
b:
	m.StepsLeft = b
	return
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = af
	h = am
	e = ag
	N = ah
	O = ai
	E = aj
	F = ak
	G = al
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = D
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 32
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	goto f
g:
	P = h + 48
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	p = base.B2i32(av == 0)
	i = P
	goto h
i:
	if p != 0 {
		V = p
		W = E
		X = F
		H = G
		goto s
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = ay - R
	k = c + Q
	l = c + 276
	n = R - ax
	goto j
k:
	m.StepsLeft = b - 1
	Fn7578(m, k, l, n, q, 203)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		w = h
		x = e
		y = q
		z = i
		A = k
		B = l
		C = n
		D = 0
		goto a
	}
	goto l
m:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aC
	goto n
o:
	m.StepsLeft = b - 1
	aE = Fn7610(m, r, 4319, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		w = h
		x = e
		y = r
		z = i
		A = k
		B = l
		C = n
		D = T
		goto a
	}
	U = aE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto r
t:
	Y = h + 68
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Y
	I = base.B2i32(aI == 0)
	goto u
v:
	if I != 0 {
		goto b
	}
	Z = 4
	J = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = aL - J
	t = c + Z
	K = J
	u = c + 276
	v = J - aK
	goto w
x:
	m.StepsLeft = b - 1
	Fn7578(m, t, u, v, s, 204)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		w = o
		x = s
		y = t
		z = K
		A = u
		B = v
		C = H
		D = 2
		goto a
	}
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	L = aP
	goto A
B:
	m.StepsLeft = b - 1
	aR = Fn7610(m, L, 4319, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = o
		x = L
		y = t
		z = K
		A = u
		B = v
		C = H
		D = 3
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto b
}
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn8100(m, 16848877, 16886418, 310, 16791026)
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
	bC = Fn7533(m, n, c, S)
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
	bY = Fn7572(m, A, U, V, W, as)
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
	aa = 18029704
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
	cv = Fn7572(m, E, Z, aa, ab, 2)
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
func Fn7857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var p, av, aw, ax, ay, az, g, aA, aB, aC, aD, aE, aF, aG, aH, i int32
	var n, o, k, l, O, P, u, aI, aJ, aK, aL, aM, aN, aO, v, aP int32
	var Q, R, b, w, aQ, S, T, aR, aS, U, V, x, aT, y, W, aU int32
	var X, Y, aV, aW, aX, aY, Z, aZ, aa, ab, ac, q, z, A, B, C int32
	var a0, r, a1, a2, a3, a4, a5, d, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, s, D, E, F, G, H, I, J, K, ad, L, bh, bi int32
	var bj, bk, bl, bm, bn, ae, bo, af, j, ag, bp, bq, N, ah, ai, t int32
	var br, aj, bs, bt, ak, c, bu, bv, bw, bx, by, bz, bA, bB, e, bC int32
	var bD, bE, al, am, bF, an, bG, ao, ap, aq, ar, as, at, bH, bI, bJ int32
	var bK, bL, bM, h, bN, bO, bP int32
	var au, bQ, bR, bS, bT, bU, bV, bW int64
	p = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	i = l0
	n = l1
	o = l2
	k = l3
	l = l4
	O = p
	P = p
	u = p
e:
	aI = m.G1
	if aI == 2 {
		goto f
	}
	v = p
g:
	aP = m.G1
	if aP == 0 {
		goto h
	}
	b = O
	w = P
i:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(v == S) != 0 {
		goto j
	}
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	q = i
	z = n
	A = k
	B = w
	C = u
m:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(v == 1) != 0 {
		goto n
	}
	an = q
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aA
	n = aH
	o = aB
	k = aC
	l = aD
	O = aE
	P = aF
	u = aG
	goto e
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = at
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = as
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 32
	m.StepsLeft = f
	return 0
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	v = aO
	goto g
h:
	Q = m.G0
	R = Q + -64
	m.G0 = R
	b = R
	w = Q
	goto i
j:
	T = 0
	m.StepsLeft = f - 1
	Fn7833(m, i, o, T)
	a = m.M
	f = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ao = i
		ap = n
		aq = k
		ar = w
		as = u
		at = T
		goto a
	}
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(n+4)))
	V = *(*int32)(unsafe.Add(a, uint32(i+172)))
	x = U - V
	if l != 0 {
		goto q
	}
r:
	y = o
s:
	W = i + 28
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aU + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	Y = 8
	aV = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV - U
	aW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(y+Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + aX - x
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = 0
	if k != 0 {
		goto t
	}
	ab = Z
	ac = Z
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	bS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	q = b + 24
	z = b + 16
	A = b + 8
	B = aY
	C = X
	goto m
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if aT != 0 {
		y = l
		goto s
	}
	goto r
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ab = aa - V
	ac = aZ - aa
	goto u
n:
	r = 0
	a1 = m.G1
	if a1 == 2 {
		goto v
	}
	s = B
	D = C
	E = q
	F = z
	G = o
	H = A
	I = l
	J = r
	K = b
	ad = r
	L = 1
w:
	bh = m.G1
	if bh == 2 {
		goto x
	}
	ae = r
y:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	j = ad
	ag = r
A:
	bp = m.G1
	if bp == 0 {
		goto B
	}
C:
	br = m.G1
	aj = 0
	if base.B2i32(br == aj)|base.B2i32(ae == aj) != 0 {
		goto D
	}
	ak = j
E:
	c = ak
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = 1
	bF = m.G1
	if bF == am {
		ao = q
		ap = z
		aq = A
		ar = B
		as = C
		at = am
		goto a
	}
	an = al
	goto o
v:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 44
	a5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	be = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = a6
	D = bg
	E = a8
	F = a9
	G = ba
	H = bb
	I = bc
	J = bd
	K = be
	ad = bf
	L = a7
	goto w
H:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 44
	al = 0
	goto b
x:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ae = bn
	goto y
z:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	j = af
	ag = base.B2i32(af == 0)
	goto A
B:
	if ag != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	N = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ah = bq - N
	ai = j + N
	t = (-12 - ai) & 3
	if uint32(ah) < uint32(t) {
		goto c
	}
	if !(uint32(ah-t) < 52) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = t + N + 52
		c = t + (ai + 12)
		goto F
	}
c:
	goto C
D:
	m.StepsLeft = f - 1
	bs = Fn7533(m, s, 52, 4)
	a = m.M
	f = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto H
	}
	ak = bs
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(L)
	bv = 68
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bv)
	bT = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
	al = c
	goto b
p:
	m.G0 = b - -64
	m.StepsLeft = f
	return an
}
func Fn7890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, d, ak, al, am, an, ao, ap, aq, b, t int32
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
	b = l1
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
	m.StepsLeft = c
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
	b = ak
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
	*(*int32)(unsafe.Add(a, uint32(g))) = b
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
	m.StepsLeft = c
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
	az = *(*int32)(unsafe.Add(a, uint32(b)))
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
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(b+8)))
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
	m.StepsLeft = c - 1
	aF = Fn7533(m, o, j, 4)
	a = m.M
	c = m.StepsLeft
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
	aI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = aI << 3
	if P == 0 {
		goto d
	}
	base.MemoryCopy(m, r, i, P)
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b+8))) = p
	aJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Q = aJ
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = s + 1
	br = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(x+s<<3))) = br
	m.StepsLeft = c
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
	a1 = *(*int32)(unsafe.Add(a, _consts[48]))
	C = a1
	goto G
H:
	X = 1
	m.StepsLeft = c - 1
	a3 = Fn8174(m, 16965872, 33, X, C)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == X {
		goto L
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aF = Fn7588(m, q, g, r)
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
	aK = Fn7587(m, s, g, l)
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(Q)%32)))+uint32(_consts[70]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(A)%32))&31|aP<<5)+uint32(_consts[71]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|aQ<<(uint(A)%32))+uint32(_consts[72]))))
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
func Fn7924(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ac, ad, ae, af, ag, q, ah, ai, aj, ak, k, d, G, H, al int32
	var am, an, ao, ap, aq, ar, e, as, I, o, l, at, J, au, K, av int32
	var aw, L, y, r, ax, N, c, O, z, ay, az, s, aA, P, aB, aC int32
	var Q, A, n, t, aD, aE, aF, aG, f, aH, aI, aJ, aK, u, aL, aM int32
	var aN, aO, v, aP, aQ, aR, R, aS, aT, p, aU, aV, aW, B, S, T int32
	var U, V, aX, C, D, E, aY, W, aZ, a0, a1, a2, a3, a4, a5, X int32
	var a6, a7, a8, a9, ba, bb, bc, Y, bd, be, F, bf, Z, aa, bg, bh int32
	var bi, bj, bk, bl, bm, bn, ab, bo, bp, bq, br, bs, bt, bu, g, h int32
	var i, j, bv, bw, bx, by, bz, bA, w, bB, bC, bD int32
	_ = bg
	x = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	k = l0
	d = l1
	G = x
	H = x
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	e = x
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	o = G
	l = H
h:
	at = m.G1
	if l != 0 {
		goto i
	}
	J = 1
j:
	if J == 0 {
		C = k
		D = o
		E = l
		goto b
	}
	au = m.G1
	K = 0
	if base.B2i32(au == K)|base.B2i32(e == K) != 0 {
		goto k
	}
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	y = k
	r = o
n:
	ax = m.G1
	if r != 0 {
		goto o
	}
	N = 1
p:
	if N != 0 {
		goto q
	}
	T = y
	U = r
	V = l
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	C = T
	D = U
	E = V
b:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 7) != 0 {
		goto t
	}
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	m.StepsLeft = b
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k = ah
	d = ai
	G = aj
	H = ak
	goto d
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = j
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	m.StepsLeft = b
	return
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	e = ar
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	o = I
	l = base.B2i32(I == -1)
	goto h
i:
	J = at
	goto j
k:
	m.StepsLeft = b - 1
	Fn7550(m, d, o)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		g = k
		h = o
		i = l
		j = 0
		goto a
	}
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(k+4)))
	y = L
	r = base.B2i32(L == 0)
	goto n
o:
	N = ax
	goto p
q:
	c = y
	O = r
	z = l
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto x
	}
	s = O
y:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	n = s
	t = z
C:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
	f = t
G:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	aJ = m.G1
	if aJ == 0 {
		goto J
	}
	u = n
K:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	v = u
O:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	aR = m.G1
	if aR == 0 {
		goto R
	}
	p = v
S:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	S = c
W:
	T = S
	U = p
	V = f
	goto r
x:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = az
	goto y
z:
	m.StepsLeft = b - 1
	Fn7550(m, d, s)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		g = c
		h = s
		i = z
		j = P
		goto a
	}
	goto A
B:
	Q = c + 16
	A = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if A == -1 {
		C = c
		D = A
		E = Q
		goto b
	}
	n = A
	t = Q
	goto C
D:
	m.StepsLeft = b - 1
	Fn7550(m, d, n)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		g = c
		h = n
		i = t
		j = 2
		goto a
	}
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	f = aG
	goto G
H:
	m.StepsLeft = b - 1
	Fn7543(m, d, f, n)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = c
		h = n
		i = f
		j = 3
		goto a
	}
	goto I
J:
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = aK
	goto K
L:
	m.StepsLeft = b - 1
	Fn7550(m, d, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		g = c
		h = u
		i = f
		j = 4
		goto a
	}
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = aO
	goto O
P:
	m.StepsLeft = b - 1
	Fn7550(m, d, v)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = c
		h = v
		i = f
		j = 5
		goto a
	}
	goto Q
R:
	R = 12
	aS = *(*int32)(unsafe.Add(a, uint32(c+R)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS*R)+uint32(_consts[73]))))
	p = aT
	goto S
T:
	m.StepsLeft = b - 1
	Fn7549(m, d, p)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = c
		h = p
		i = f
		j = 6
		goto a
	}
	goto U
V:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 0 {
		c = B
		O = p
		z = f
		goto w
	}
	S = B
	goto W
s:
	m.StepsLeft = b
	return
t:
	W = 0
	aZ = m.G1
	if aZ == 2 {
		goto X
	}
	X = W
Y:
	a6 = m.G1
	if a6 == 2 {
		goto Z
	}
	Y = W
aa:
	bd = m.G1
	if bd == 0 {
		goto ab
	}
	F = X
ac:
	bf = m.G1
	Z = 0
	if base.B2i32(bf == Z)|base.B2i32(Y == Z) != 0 {
		goto ad
	}
ae:
	bi = m.G1
	if bi == 0 {
		goto af
	}
ag:
	bt = m.G1
	if bt == 1 {
		g = C
		h = D
		i = E
		j = 7
		goto a
	}
	goto u
X:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	X = a5
	goto Y
ah:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ab
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = F
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ab
	goto ag
Z:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Y = bc
	goto aa
ab:
	be = *(*int32)(unsafe.Add(a, _consts[48]))
	F = be
	goto ac
ad:
	aa = 1
	m.StepsLeft = b - 1
	bg = Fn8174(m, 16965872, 33, aa, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == aa {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, aM, p, q, T, B int32
	var C, aN, aO, aP, aQ, aR, aS, aT, g, aU, aV, U, f, aW, V, W int32
	var aX, aY, aZ, a0, a1, a2, a3, D, a4, a5, a6, a7, a8, a9, ba, bb int32
	var X, Y, bc, bd, w, be, bf, bg, bh, bi, bj, Z, bk, bl, bm, bn int32
	var bo, aa, bp, c, bq, x, br, bs, ab, bt, r, bu, ac, bv, ad, ae int32
	var bw, af, bx, n, s, E, by, ag, bz, bA, bB, bC, bD, bE, bF, F int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, ah, ai, bO, bP, aj, bQ, bR, bS int32
	var bT, bU, bV, ak, bW, bX, bY, bZ, b0, al, b1, d, b2, am, b3, b4 int32
	var b5, b6, b7, t, b8, b9, ca, cb, cc, G, H, I, J, K, cd, ce int32
	var cf, cg, ch, ci, cj, L, ck, an, cl, cm, y, cn, ao, co, cp, ap int32
	var aq, cq, cr, cs, ct, cu, cv, u, cw, cx, cy, ar, cz, e, cA, cB int32
	var cC, as, cD, z, cE, cF, cG, at, N, au, av, O, aw, ax, ay, cH int32
	var P, az, cI, cJ, aA, cK, cL, cM, Q, cN, cO, R, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, S, cX, cY, cZ, c0, c1, c2, c3, c4, aB, c5, c6 int32
	var c7, c8, c9, da, db, aC, dc, dd, de, df, dg, dh, di, dj, h, i int32
	var j, k, l, dk, dl, dm, dn, do, dp, v, dq, dr, ds int32
	A = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	p = l0
	q = l1
	T = l2
	B = A
	C = A
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	g = A
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	f = T
k:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	c = C
m:
	bq = m.G1
	if bq != 0 {
		goto n
	}
	x = f + 12
o:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	r = q
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	n = p
	s = r
	E = x
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	d = E
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	e = s
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 4) != 0 {
		goto x
	}
	as = n
y:
	cD = m.G1
	if cD != 0 {
		goto z
	}
	z = f + 4
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto B
	}
C:
	cG = m.G1
	if cG == 0 {
		goto D
	}
	Q = z
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	R = Q
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 6) != 0 {
		goto H
	}
I:
	di = m.G1
	if di == 0 {
		goto J
	}
K:
	dj = m.G1
	if dj == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aI
	q = aM
	T = aJ
	B = aK
	C = aL
	goto g
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = l
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	m.StepsLeft = b
	return 0
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	g = aT
	goto i
j:
	aV = m.G0
	U = aV - 16
	m.G0 = U
	f = U
	goto k
l:
	W = 0
	aX = m.G1
	if aX == 2 {
		goto M
	}
	D = W
N:
	a4 = m.G1
	a5 = m.G1
	if a5 == 2 {
		goto O
	}
	X = W
P:
	if base.B2i32(a4 == 0)|base.B2i32(X == 0) != 0 {
		goto Q
	}
	w = D
R:
	be = m.G1
	if be == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bp = m.G1
	if bp == 1 {
		h = p
		i = q
		j = B
		k = C
		l = 0
		goto a
	}
	c = aa
	goto m
M:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	goto N
T:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + Z
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = D
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + Z
	aa = 0
	goto b
O:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = bb
	goto P
Q:
	Y = 1
	m.StepsLeft = b - 1
	bc = Fn2827(m, Y, 52)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == Y {
		goto T
	}
	w = bc
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1
	aa = w
	goto b
n:
	x = B
	goto o
p:
	m.StepsLeft = b - 1
	bs = Fn7969(m, p, q, c, x)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bt = m.G1
	if bt == ab {
		h = p
		i = q
		j = x
		k = c
		l = ab
		goto a
	}
	r = bs
	goto q
r:
	ac = r + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ad = 0
	ae = base.B2i32(bv&32 == ad)
	if ae == ad {
		goto U
	}
	af = ac
V:
	bx = *(*int32)(unsafe.Add(a, uint32(r+12)))
	n = af
	s = bx
	E = ae
	goto s
U:
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = bw
	goto V
t:
	ag = 0
	bz = m.G1
	if bz == 2 {
		goto W
	}
	F = ag
X:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	ah = ag
Z:
	if base.B2i32(bG == 0)|base.B2i32(ah == 0) != 0 {
		goto aa
	}
	aj = F
ab:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		h = n
		i = s
		j = E
		k = c
		l = 2
		goto a
	}
	d = al
	goto u
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	F = bF
	goto X
ad:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ak
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = F
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ak
	al = 0
	goto c
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ah = bN
	goto Z
aa:
	ai = 1
	m.StepsLeft = b - 1
	bO = Fn2827(m, ai, 12)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == ai {
		goto ad
	}
	aj = bO
	goto ab
ac:
	al = aj
	goto c
v:
	am = 0
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	G = d
	H = n
	I = s
	J = c
	K = am
af:
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	L = am
ah:
	ck = m.G1
	an = 0
	if base.B2i32(ck == an)|base.B2i32(L == an) != 0 {
		goto ai
	}
	y = K
aj:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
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
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	G = b8
	H = b9
	I = ca
	J = cb
	K = cc
	goto af
e:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aq
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ap
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	ar = 0
	goto d
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	L = cj
	goto ah
ai:
	m.StepsLeft = b - 1
	cl = Fn2944(m, 576)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		ap = K
		aq = 0
		goto e
	}
	y = cl
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn7714(m, G, y, H, I, J)
	a = m.M
	b = m.StepsLeft
	ao = 1
	co = m.G1
	if co == ao {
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
	cB = Fn7721(m, e)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		h = n
		i = e
		j = d
		k = c
		l = 4
		goto a
	}
	as = cB
	goto y
z:
	z = as
	goto A
B:
	m.StepsLeft = b - 1
	Fn7973(m, z, e, c, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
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
	Fn7555(m, e+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7535(m, e+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7535(m, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, e)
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
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	ax = 0
	ay = c + 32
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cH != 0 {
		goto ar
	}
as:
	cL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, cL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = base.B2i32(cM == 0)
	goto E
an:
	N = at
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn2967(m, N)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		N = au
		goto at
	}
	goto ao
ap:
	O = av
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn2967(m, O)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		O = aw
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
	cI = *(*int32)(unsafe.Add(a, uint32(c+36)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+P+4)))
	m.StepsLeft = b - 1
	Fn2967(m, cJ)
	a = m.M
	b = m.StepsLeft
	aA = az + 1
	cK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(aA) < uint32(cK) {
		P = P + 12
		az = aA
		goto av
	}
	goto as
F:
	if Q != 0 {
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = cO
	goto G
H:
	cQ = m.G1
	if cQ == 2 {
		goto aw
	}
	S = R
ax:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto ay
	}
	aB = 0
az:
	if base.B2i32(cX == 0)|base.B2i32(aB == 0) != 0 {
		goto aA
	}
aB:
	c6 = m.G1
	if c6 == 0 {
		goto aC
	}
aD:
	dh = m.G1
	if dh == 1 {
		h = R
		i = e
		j = d
		k = c
		l = 6
		goto a
	}
	goto I
aw:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	S = cW
	goto ax
aE:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + aC
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = S
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aC
	goto aD
ay:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aB = c4
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2486(m, S, 6, 10)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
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
func Fn8147(m *base.Module, l0 float64) float64 {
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
	K = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	r = base.F64_add(K, base.F64_convert_i64_s(i>>52))
	s = *(*float64)(unsafe.Add(a, _consts[74]))
	L = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	N = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	O = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	c = base.F64_mul(L, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), N), O))
	t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	u = base.F64_mul(s, t)
	v = base.F64_add(r, u)
	f = base.F64_mul(c, c)
	P = *(*float64)(unsafe.Add(a, _consts[90]))
	Q = *(*float64)(unsafe.Add(a, _consts[91]))
	R = *(*float64)(unsafe.Add(a, _consts[92]))
	S = *(*float64)(unsafe.Add(a, _consts[93]))
	T = *(*float64)(unsafe.Add(a, _consts[94]))
	U = *(*float64)(unsafe.Add(a, _consts[95]))
	V = *(*float64)(unsafe.Add(a, _consts[85]))
	w = base.F64_add(v, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(f, f), base.F64_add(base.F64_mul(c, P), Q)), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(c, T), U)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, t), s), base.F64_mul(V, c)), base.F64_add(u, base.F64_sub(r, v)))))
d:
	return w
a:
	j = *(*float64)(unsafe.Add(a, _consts[74]))
	b = base.F64_add(l0, float64(-1))
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
	l = base.F64_mul(j, k)
	e = base.F64_mul(b, b)
	z = *(*float64)(unsafe.Add(a, _consts[75]))
	A = *(*float64)(unsafe.Add(a, _consts[76]))
	n = base.F64_mul(e, base.F64_add(base.F64_mul(b, z), A))
	o = base.F64_add(l, n)
	p = base.F64_mul(e, e)
	B = *(*float64)(unsafe.Add(a, _consts[77]))
	C = *(*float64)(unsafe.Add(a, _consts[78]))
	D = *(*float64)(unsafe.Add(a, _consts[79]))
	E = *(*float64)(unsafe.Add(a, _consts[80]))
	F = *(*float64)(unsafe.Add(a, _consts[81]))
	G = *(*float64)(unsafe.Add(a, _consts[82]))
	H = *(*float64)(unsafe.Add(a, _consts[83]))
	I = *(*float64)(unsafe.Add(a, _consts[84]))
	J = *(*float64)(unsafe.Add(a, _consts[85]))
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
