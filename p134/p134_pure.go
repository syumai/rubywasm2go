package p134

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p124"
	"math"
	"unsafe"
)

func Fn89(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aA, aB, aC, aD, aE, h, aF, aG, aH, aI, aJ, c, i, ad, j int32
	var k, aK, aL, aM, aN, aO, aP, aQ, l, aR, e, aS, aT, ae, af, J int32
	var f, n, aU, o, ag, K, L, N, aV, ah, aW, aX, ai, O, aY, aj int32
	var aZ, P, a0, r, d, a1, ak, a2, Q, a3, a4, a5, a6, a7, R, a8 int32
	var a9, ba, s, S, al, bb, bc, bd, be, bf, bg, bh, am, bi, bj, T int32
	var bk, an, ao, bl, bm, ap, bn, bo, bp, bq, br, bs, bt, U, bu, bv int32
	var bw, aq, ar, bx, V, by, t, bz, W, bA, bB, as, bC, bD, at, bE int32
	var u, X, v, bF, Y, bG, bH, bI, bJ, bK, w, bL, bM, bN, bO, x int32
	var Z, au, av, bP, bQ, bR, bS, bT, bU, bV, aw, bW, bX, bY, aa, ab int32
	var bZ, ax, b0, b1, ay, b2, b3, b4, b5, b6, b7, b8, y, b9, ca, cb int32
	var az, cc, ac, cd, p, z, A, B, C, ce, cf, cg, D, E, F, G int32
	var H, I, ch, ci, cj, ck, cl, cm, q, cn, co, cp int32
	g = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	c = l0
	i = g
	ad = g
	j = g
	k = g
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	l = g
h:
	aR = m.G1
	if aR != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	J = i
	f = e
	n = j
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	L = J
	N = k
n:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(l == ah) != 0 {
		goto o
	}
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	ai = L
	O = N
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	r = c
	d = ai
t:
	a1 = m.G1
	if d != 0 {
		goto u
	}
	ak = 1
v:
	if ak != 0 {
		goto w
	}
	t = r
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	u = t
	X = n
	v = O
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ac = u
B:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	p = ac
	z = d
	A = f
	B = X
	C = v
b:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aF
	i = aJ
	ad = aG
	j = aH
	k = aI
	goto f
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = I
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = H
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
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
	l = aQ
	goto h
i:
	e = ad
	goto j
k:
	if e != 0 {
		p = c
		z = i
		A = e
		B = j
		C = k
		goto b
	}
	if c&3 != 0 {
		p = c
		z = i
		A = e
		B = j
		C = k
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 12 {
		p = c
		z = i
		A = e
		B = j
		C = k
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = ae & -2
	J = af
	f = af
	n = ae
	goto l
m:
	o = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = base.B2i32(o == 17198480)
	if o == 17198480 {
		ai = o
		O = ag
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if K != 0 {
		o = K
		goto G
	}
	L = K
	N = ag
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17198480)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		D = c
		E = L
		F = f
		G = n
		H = N
		I = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = c + 20
	if n&1 == 0 {
		goto H
	}
	P = aj
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+360))
	r = P
	d = a0
	goto t
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	P = aZ
	goto I
u:
	ak = a1
	goto v
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 1) != 0 {
		goto J
	}
	V = r
K:
	by = m.G1
	if by == 0 {
		goto L
	}
	t = V
	goto x
J:
	Q = 0
	a3 = m.G1
	if a3 == 2 {
		goto M
	}
	s = 17013876
	S = Q
	al = Q
N:
	bb = m.G1
	if bb == 2 {
		goto O
	}
	am = Q
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	T = al
R:
	bk = m.G1
	an = 0
	if base.B2i32(bk == an)|base.B2i32(am == an) != 0 {
		goto S
	}
	ap = s
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	bx = m.G1
	if bx == ar {
		D = r
		E = d
		F = f
		G = n
		H = O
		I = ar
		goto a
	}
	V = aq
	goto K
M:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(R)+8))
	s = a8
	S = a9
	al = ba
	goto N
V:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	aq = 0
	goto c
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	am = bh
	goto P
Q:
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bj
	goto R
S:
	ao = 1
	m.StepsLeft = b - 1
	bl = Fn7552(m, T, s, S, ao)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == ao {
		goto V
	}
	ap = bl
	goto T
U:
	aq = ap
	goto c
L:
	m.StepsLeft = b
	return V
y:
	W = d + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bA&32 != 0 {
		goto W
	}
	as = W
X:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+32))
	at = bC - bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = bE - at
	X = W
	v = as + at
	goto z
W:
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	as = bB
	goto X
A:
	Y = 0
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	x = v
	Z = u
	au = Y
	av = Y
Z:
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	aw = Y
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	aa = au
	ab = av
ad:
	bZ = m.G1
	ax = 0
	if base.B2i32(bZ == ax)|base.B2i32(aw == ax) != 0 {
		goto ae
	}
	ay = x
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		D = u
		E = d
		F = f
		G = X
		H = v
		I = 2
		goto a
	}
	ac = az
	goto B
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bL
	Z = bM
	au = bO
	av = bN
	goto Z
ah:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aa
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	az = 0
	goto d
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aw = bV
	goto ab
ac:
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = bY
	ab = bX
	goto ad
ae:
	m.StepsLeft = b - 1
	b0 = Fn7527(m, aa, x, Z, ab)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ah
	}
	ay = b0
	goto af
ag:
	az = ay
	goto d
C:
	m.StepsLeft = b
	return ac
D:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16828288)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		D = p
		E = z
		F = A
		G = B
		H = C
		I = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn256(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, au, av, aw, ax, ay, l, az, aA, aB, aC, aD, d, T, n, U int32
	var o, aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, V, i, p, aN, aO int32
	var W, X, K, j, f, aP, z, L, N, aQ, Y, aR, aS, Z, aT, aa int32
	var aU, O, aV, g, A, aW, ab, aX, B, aY, aZ, a0, a1, a2, C, a3 int32
	var a4, a5, c, ac, ad, a6, a7, a8, a9, ba, bb, bc, ae, bd, be, af int32
	var ag, D, ah, e, bf, bg, bh, P, ai, aj, q, ak, al, Q, am, an int32
	var bi, ao, ap, R, bj, aq, bk, bl, ar, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, E, by, bz, bA, as, bB, bC, bD, r, bE, bF int32
	var bG, F, bH, G, bI, bJ, bK, bL, s, H, I, J, bM, bN, bO, t int32
	var u, v, w, x, bP, bQ, bR, bS, bT, bU, y, bV, bW, bX int32
	var bY, S, bZ, at float64
	k = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	d = l0
	T = k
	n = k
	U = k
	o = k
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	h = k
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	i = T
	p = U
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	K = i
	j = n
	f = o
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	N = K
n:
	aQ = m.G1
	Y = 0
	if base.B2i32(aQ == Y)|base.B2i32(h == Y) != 0 {
		goto o
	}
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	Z = N
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	g = d
	A = Z
t:
	aW = m.G1
	if A != 0 {
		goto u
	}
	ab = 1
v:
	if ab != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	r = A
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	F = g
B:
	bH = m.G1
	if bH != 0 {
		goto C
	}
	G = p + 12
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	s = F
	H = r
	I = G
	J = f
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = az
	T = aD
	n = aA
	U = aB
	o = aC
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = x
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	m.StepsLeft = b
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h = aK
	goto h
i:
	aM = m.G0
	V = aM - 16
	m.G0 = V
	i = base.B2i32(d == 0)
	p = V
	goto j
k:
	if i != 0 {
		s = d
		H = i
		I = n
		J = o
		goto b
	}
	if d&3 != 0 {
		s = d
		H = i
		I = n
		J = o
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO&31 != 12 {
		s = d
		H = i
		I = n
		J = o
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = W & -2
	K = X
	j = X
	f = W
	goto l
m:
	z = K
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17201076 {
		Z = z
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if L != 0 {
		z = L
		goto K
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, j, 17201076)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		t = d
		u = N
		v = j
		w = f
		x = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aa = d + 20
	if f&1 == 0 {
		goto L
	}
	O = aa
M:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	g = O
	A = base.B2i32(aV&128 == 0)
	goto t
L:
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	O = aU
	goto M
u:
	ab = aW
	goto v
w:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
O:
	goto x
N:
	B = 0
	aY = m.G1
	if aY == 2 {
		goto P
	}
	c = g
	ac = B
	ad = B
	S = float64(0)
Q:
	a6 = m.G1
	if a6 == 2 {
		goto R
	}
	ae = B
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	D = ac
	ah = B
	e = ad
U:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	R = D
W:
	bj = m.G1
	aq = 0
	if base.B2i32(bj == aq)|base.B2i32(ae == aq) != 0 {
		goto X
	}
	at = S
Y:
	bl = m.G1
	if bl == 0 {
		goto Z
	}
c:
	br = m.G1
	if br == 0 {
		goto aa
	}
d:
	as = 1
	bB = m.G1
	if bB == as {
		t = g
		u = A
		v = j
		w = f
		x = as
		goto a
	}
	goto O
P:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bY = *(*float64)(unsafe.Add(a, uint32(C)+12))
	c = a3
	ac = a4
	ad = a5
	S = bY
	goto Q
ab:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(E)+12)) = S
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	goto d
R:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ae = bc
	goto S
T:
	be = m.G0
	af = be - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ag
	ah = ag & 4
	e = af
	goto U
V:
	if ah != 0 {
		goto c
	}
	if D&2 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D | 2
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = 63
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = P&ai - aj + int32(uint32(P)>>12)&31*3600 + int32(uint32(P)>>6)&ai*60
	ak = 86400
	if 86399 < uint32(q) {
		goto ad
	}
	al = q
ae:
	if q < 0 {
		goto af
	}
	Q = al
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	am = Q
	an = aj
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = am + an
	if ao < 0 {
		goto ai
	}
	ap = base.B2i32(86399 < uint32(ao))
aj:
	R = bi + ap
	goto W
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = bh
	an = bg
	goto ah
ad:
	al = q - ak
	goto ae
af:
	Q = q + ak
	goto ag
ai:
	ap = -1
	goto aj
X:
	m.StepsLeft = b - 1
	bZ = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto ab
	}
	at = bZ
	goto Y
Z:
	ar = 4
	m.StepsLeft = b - 1
	Fn367(m, R, at, e+12, e+8, e+ar)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bn | ar
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo&131071 | bp<<22 | bq<<17
	goto c
aa:
	m.G0 = e + 16
	goto d
y:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = bD
	goto z
A:
	m.StepsLeft = b - 1
	bF = Fn362(m, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		t = g
		u = r
		v = j
		w = f
		x = 2
		goto a
	}
	F = bF
	goto B
C:
	G = j
	goto D
E:
	m.StepsLeft = b - 1
	Fn363(m, r, F, G)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		t = F
		u = r
		v = G
		w = f
		x = 3
		goto a
	}
	goto F
G:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.G0 = p + 16
	m.StepsLeft = b
	return bL
H:
	m.StepsLeft = b - 1
	Fn4020(m, s, 16871513)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		t = s
		u = H
		v = I
		w = J
		x = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ak, al, am, an, ao, o, ap, aq, ar, as, at, d, c, P, p int32
	var Q, au, av, aw, ax, ay, az, aA, e, aB, aC, z, A, aD, B, R int32
	var aE, aF, q, t, aG, S, aH, T, aI, aJ, u, aK, aL, U, aM, C int32
	var aN, V, k, D, aO, aP, aQ, v, aR, W, aS, aT, f, aU, aV, aW int32
	var w, aX, aY, aZ, x, a0, X, Y, a1, Z, aa, a2, a3, E, ab, a4 int32
	var ac, a5, a6, ad, a7, F, G, a8, H, a9, ba, bb, bc, bd, l, be int32
	var bf, bg, bh, bi, bj, y, I, J, K, L, ae, bk, bl, bm, bn, bo int32
	var bp, bq, af, br, bs, N, bt, ag, bu, bv, ah, bw, bx, by, bz, bA int32
	var bB, bC, n, bD, bE, bF, ai, bG, aj, O, bH, g, h, i, j, bI int32
	var bJ, bK, bL, bM, bN, r, bO, bP, bQ int32
	s = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	c = l1
	P = s
	p = s
	Q = s
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	e = s
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	q = P
	t = Q
i:
	aG = m.G1
	if q != 0 {
		goto j
	}
	S = 1
k:
	if S != 0 {
		goto l
	}
	Z = q
	aa = p
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	F = c
	G = Z
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 6) != 0 {
		goto p
	}
	aj = d
q:
	O = aj
b:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	as = *(*int32)(unsafe.Add(a, uint32(o)+16))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ap
	c = at
	P = aq
	p = ar
	Q = as
	goto e
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = j
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = t
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	e = aA
	goto g
h:
	aC = m.G0
	z = 16
	A = aC - z
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	aD = m.G0
	B = aD - z
	m.G0 = B
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aF = Fn8588(m, aE)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + z
	q = base.B2i32(base.B2i32(aF != 0) == 0)
	t = A
	goto i
j:
	S = aG
	goto k
l:
	aH = m.G1
	T = 0
	if base.B2i32(aH == T)|base.B2i32(e == T) != 0 {
		goto s
	}
	u = q
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	C = u
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	V = C
x:
	k = V
	D = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	v = D
A:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	f = k
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
	w = v
E:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
	x = w
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	Y = x
I:
	a1 = m.G1
	if a1 == 0 {
		O = d
		goto b
	}
	Z = f
	aa = Y
	goto m
s:
	m.StepsLeft = b - 1
	aI = Fn299(m, d, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		g = c
		h = q
		i = p
		j = 0
		goto a
	}
	u = aI
	goto t
u:
	m.StepsLeft = b - 1
	aL = Fn3263(m, u, d, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aM = m.G1
	if aM == U {
		g = c
		h = u
		i = p
		j = U
		goto a
	}
	C = aL
	goto v
w:
	if 0 < C {
		O = d
		goto b
	}
	V = d
	goto x
z:
	m.StepsLeft = b - 1
	aP = Fn8777(m, k)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = c
		h = k
		i = D
		j = 2
		goto a
	}
	v = aP
	goto A
B:
	W = 3
	m.StepsLeft = b - 1
	aS = Fn285(m, k, W)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = c
		h = k
		i = v
		j = W
		goto a
	}
	f = aS
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn299(m, f, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = c
		h = f
		i = v
		j = 4
		goto a
	}
	w = aV
	goto E
F:
	m.StepsLeft = b - 1
	aY = Fn3263(m, w, f, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		g = c
		h = f
		i = w
		j = 5
		goto a
	}
	x = aY
	goto G
H:
	X = base.B2i32(x <= 0)
	if x <= 0 {
		k = f
		D = X
		goto y
	}
	Y = X
	goto I
n:
	a3 = m.G0
	E = a3 - 16
	m.G0 = E
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn8605(m, a4)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto J
	}
	ad = 0
K:
	m.G0 = E + 16
	m.StepsLeft = b - 1
	a7 = Fn7945(m, ad)
	a = m.M
	b = m.StepsLeft
	F = a7
	G = t + 12
	goto o
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	ad = a6
	goto K
p:
	H = 0
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	y = d
	I = F
	J = 1
	K = G
	L = H
	ae = H
M:
	bk = m.G1
	if bk == 2 {
		goto N
	}
	af = H
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	N = ae
Q:
	bt = m.G1
	ag = 0
	if base.B2i32(bt == ag)|base.B2i32(af == ag) != 0 {
		goto R
	}
	ah = y
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		g = F
		h = G
		i = aa
		j = 6
		goto a
	}
	aj = ai
	goto q
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = be
	I = bf
	J = bg
	K = bh
	L = bi
	ae = bj
	goto M
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = N
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	ai = 0
	goto c
N:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	af = bq
	goto O
P:
	m.StepsLeft = b - 1
	bs = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	N = bs
	goto Q
R:
	m.StepsLeft = b - 1
	bu = Fn3843(m, y, I, J, K, L, N)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto U
	}
	ah = bu
	goto S
T:
	ai = ah
	goto c
r:
	m.G0 = t + 16
	m.StepsLeft = b
	return O
}
func Fn298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aj, ak, al, am, an, o, ao, ap, aq, ar, as, d, c, P, p int32
	var Q, at, au, av, aw, ax, ay, az, e, aA, aB, z, A, aC, B, R int32
	var aD, aE, q, t, aF, S, aG, T, aH, aI, u, aJ, aK, U, aL, C int32
	var aM, V, k, D, aN, aO, aP, v, aQ, aR, aS, f, aT, aU, aV, w int32
	var aW, aX, aY, x, aZ, W, X, a0, Y, Z, a1, a2, E, aa, a3, ab int32
	var a4, a5, ac, a6, F, G, a7, H, a8, a9, ba, bb, bc, l, bd, be int32
	var bf, bg, bh, bi, y, I, J, K, L, ad, bj, bk, bl, bm, bn, bo int32
	var bp, ae, bq, br, N, bs, af, bt, bu, ag, bv, bw, bx, by, bz, bA int32
	var bB, n, bC, bD, bE, ah, bF, ai, O, bG, g, h, i, j, bH, bI int32
	var bJ, bK, bL, bM, r, bN, bO, bP int32
	s = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	d = l0
	c = l1
	P = s
	p = s
	Q = s
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	e = s
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	q = P
	t = Q
i:
	aF = m.G1
	if q != 0 {
		goto j
	}
	S = 1
k:
	if S != 0 {
		goto l
	}
	Y = q
	Z = p
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	F = c
	G = Y
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 6) != 0 {
		goto p
	}
	ai = d
q:
	O = ai
b:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+16))
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ao
	c = as
	P = ap
	p = aq
	Q = ar
	goto e
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = j
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = t
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = az
	goto g
h:
	aB = m.G0
	z = 16
	A = aB - z
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	aC = m.G0
	B = aC - z
	m.G0 = B
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aD = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aE = Fn8588(m, aD)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + z
	q = base.B2i32(base.B2i32(aE != 0) == 0)
	t = A
	goto i
j:
	S = aF
	goto k
l:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(e == T) != 0 {
		goto s
	}
	u = q
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	C = u
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	V = C
x:
	k = V
	D = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	v = D
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	f = k
C:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
	w = v
E:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
	x = w
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	X = x
I:
	a0 = m.G1
	if a0 == 0 {
		O = d
		goto b
	}
	Y = f
	Z = X
	goto m
s:
	m.StepsLeft = b - 1
	aH = Fn299(m, d, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = c
		h = q
		i = p
		j = 0
		goto a
	}
	u = aH
	goto t
u:
	m.StepsLeft = b - 1
	aK = Fn3263(m, u, d, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		g = c
		h = u
		i = p
		j = U
		goto a
	}
	C = aK
	goto v
w:
	if C < 0 {
		O = d
		goto b
	}
	V = d
	goto x
z:
	m.StepsLeft = b - 1
	aO = Fn8777(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		g = c
		h = k
		i = D
		j = 2
		goto a
	}
	v = aO
	goto A
B:
	m.StepsLeft = b - 1
	aR = Fn285(m, k, -1)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = c
		h = k
		i = v
		j = 3
		goto a
	}
	f = aR
	goto C
D:
	m.StepsLeft = b - 1
	aU = Fn299(m, f, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = c
		h = f
		i = v
		j = 4
		goto a
	}
	w = aU
	goto E
F:
	m.StepsLeft = b - 1
	aX = Fn3263(m, w, f, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = c
		h = f
		i = w
		j = 5
		goto a
	}
	x = aX
	goto G
H:
	W = base.B2i32(0 <= x)
	if 0 <= x {
		k = f
		D = W
		goto y
	}
	X = W
	goto I
n:
	a2 = m.G0
	E = a2 - 16
	m.G0 = E
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn8605(m, a3)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto J
	}
	ac = 0
K:
	m.G0 = E + 16
	m.StepsLeft = b - 1
	a6 = Fn7945(m, ac)
	a = m.M
	b = m.StepsLeft
	F = a6
	G = t + 12
	goto o
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	ac = a5
	goto K
p:
	H = 0
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	y = d
	I = F
	J = 1
	K = G
	L = H
	ad = H
M:
	bj = m.G1
	if bj == 2 {
		goto N
	}
	ae = H
O:
	bq = m.G1
	if bq == 0 {
		goto P
	}
	N = ad
Q:
	bs = m.G1
	af = 0
	if base.B2i32(bs == af)|base.B2i32(ae == af) != 0 {
		goto R
	}
	ag = y
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = m.G1
	if bF == 1 {
		g = F
		h = G
		i = Z
		j = 6
		goto a
	}
	ai = ah
	goto q
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = bd
	I = be
	J = bf
	K = bg
	L = bh
	ad = bi
	goto M
U:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = N
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	ah = 0
	goto c
N:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ae = bp
	goto O
P:
	m.StepsLeft = b - 1
	br = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	N = br
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn3843(m, y, I, J, K, L, N)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto U
	}
	ag = bt
	goto S
T:
	ah = ag
	goto c
r:
	m.G0 = t + 16
	m.StepsLeft = b
	return O
}
func Fn580(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, k, af, ag, ah, ai, aj, c, K, d, E int32
	var e, ak, al, am, an, ao, ap, aq, f, ar, L, l, y, as, N, F int32
	var at, O, P, z, au, Q, av, aw, g, ax, h, ay, az, R, S, A int32
	var G, i, aA, B, H, I, aB, T, aC, aD, U, aE, V, aF, W, aG int32
	var C, n, aH, aI, aJ, D, aK, o, p, q, aL, aM, aN, X, Y, Z int32
	var aO, aP, J, aQ, aR, aS, r, s, t, u, v, w, aT, aU, aV, aW int32
	var aX, aY, x, aZ, a0, a1 int32
	j = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	K = j
	d = j
	E = j
	e = j
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	f = j
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	z = K
j:
	au = m.G1
	Q = 0
	if base.B2i32(au == Q)|base.B2i32(f == Q) != 0 {
		goto k
	}
	g = E
l:
	ax = m.G1
	if ax != 0 {
		goto m
	}
	h = base.B2i32(c == 0)
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	A = h
	G = d
	i = e
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	I = G
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	U = I
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	C = A
	n = U
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	D = C
z:
	aK = m.G1
	if aK == 0 {
		goto A
	}
	o = D
	p = n
	q = i
c:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	X = o
	Y = p
	Z = q
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	J = c
G:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	aS = m.G1
	if aS == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = af
	K = aj
	d = ag
	E = ah
	e = ai
	goto f
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = w
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	f = aq
	goto h
i:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	l = c + 4
b:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if y == 0 {
		goto K
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if as&8220 != 0 {
		goto L
	}
	O = y
M:
	P = O
N:
	z = P
	goto j
d:
	switch c {
	case 0:
		l = 18725124
		goto b
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if c&1 != 0 {
		goto Q
	}
	L = 18726620
R:
	l = L
	goto b
P:
	l = 18725120
	goto b
O:
	l = 18725116
	goto b
Q:
	L = 18725052
	goto R
K:
	P = 0
	goto N
L:
	N = y
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(N+20)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if at&8220 != 0 {
		N = F
		goto S
	}
	O = F
	goto M
k:
	m.StepsLeft = b - 1
	av = Fn586(m, z)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = c
		s = z
		t = d
		u = E
		v = e
		w = 0
		goto a
	}
	g = av
	goto l
m:
	h = z
	goto n
o:
	if h != 0 {
		o = h
		p = d
		q = e
		goto c
	}
	if c&3 != 0 {
		o = h
		p = d
		q = e
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 12 {
		o = h
		p = d
		q = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	A = S
	G = S
	i = R
	goto p
q:
	B = G
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17213280 {
		U = B
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if H != 0 {
		B = H
		goto T
	}
	I = H
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, A, 17213280)
	a = m.M
	b = m.StepsLeft
	T = 1
	aC = m.G1
	if aC == T {
		r = c
		s = A
		t = I
		u = g
		v = i
		w = T
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	V = c + 20
	if i&1 == 0 {
		goto U
	}
	W = V
V:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = aG
	n = W
	goto x
U:
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aF
	goto V
y:
	m.StepsLeft = b - 1
	aI = m.T0[C].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		r = c
		s = C
		t = n
		u = g
		v = i
		w = 2
		goto a
	}
	D = aI
	goto z
A:
	if D != 1 {
		X = D
		Y = n
		Z = i
		goto E
	}
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16787299)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		r = c
		s = o
		t = p
		u = g
		v = q
		w = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	J = aP
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16956860, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = J
		s = X
		t = Y
		u = g
		v = Z
		w = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, G, H, I, J, K, g, L, N, O, P, Q, R, S, e, i int32
	var o, p, j, f, q, T, U, V, W, X, Y, Z, r, aa, ab, k int32
	var ac, v, ad, ae, c, af, w, ag, ah, l, s, ai, aj, ak, n, t int32
	var al, am, x, an, b, ao, ap, y, aq, z, ar, A, B, C, D, as int32
	var at, au, av, aw, ax, h, ay, az, aA int32
	var E, aB, aC, F, aD, aE int64
	u = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	e = l0
	i = l1
	o = l2
	p = l3
	j = l4
	f = l5
	q = u
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	r = u
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	k = i
g:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(r == v) != 0 {
		goto h
	}
	c = j
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	l = k
	s = c
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	n = s
	t = q
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	b = n
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 28
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	R = *(*int32)(unsafe.Add(a, uint32(g)+24))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = L
	i = S
	o = N
	p = O
	j = P
	f = Q
	q = R
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 28
	m.StepsLeft = d
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	r = Z
	goto e
f:
	if i != 0 {
		l = i
		s = j
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+204))
	k = ab
	goto g
h:
	m.StepsLeft = d - 1
	ad = Fn5868(m, k, 108, 24)
	a = m.M
	d = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		A = k
		B = j
		C = q
		D = 0
		goto a
	}
	c = ad
	goto i
j:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = E
	*(*int64)(unsafe.Add(a, uint32(c+12))) = E
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 27648
	aB = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aC
	w = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = w + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag&32767 | ah<<15
	m.StepsLeft = d
	return c
l:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+204))
	n = ak
	t = aj
	goto m
n:
	m.StepsLeft = d - 1
	am = Fn5868(m, n, 35, 40)
	a = m.M
	d = m.StepsLeft
	x = 1
	an = m.G1
	if an == x {
		A = l
		B = n
		C = t
		D = x
		goto a
	}
	b = am
	goto o
p:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = F
	*(*int64)(unsafe.Add(a, uint32(b+12))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8960
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aE
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ap & 32767
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y | aq<<15
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(uint32(t)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	z = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = z + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y | ar&-32768
	m.StepsLeft = d
	return b
}
func Fn882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, aS, aT, aU, aV, aW, ai, aX, aY, c, g, aZ, a0, a1, a2, a3 int32
	var a4, a5, d, a6, aj, ak, a7, a8, h, a9, al, am, ba, bb, bc, bd int32
	var be, i, bf, bg, bh, bi, j, C, D, an, bj, bk, bl, bm, bn, bo int32
	var bp, ao, bq, br, bs, E, F, bt, ap, bu, bv, aq, bw, bx, by, bz int32
	var bA, bB, bC, k, bD, bE, bF, ar, bG, G, bH, H, bI, bJ, l, bK int32
	var as, bL, bM, bN, bO, bP, n, bQ, bR, bS, bT, o, I, J, at, bU int32
	var bV, bW, bX, bY, bZ, b0, au, b1, b2, b3, K, L, b4, av, b5, b6 int32
	var aw, b7, b8, b9, ca, cb, cc, cd, p, ce, cf, cg, ax, ay, ch, N int32
	var ci, O, cj, ck, q, cl, az, cm, cn, co, cp, cq, r, cr, cs, ct int32
	var cu, s, P, Q, aA, cv, cw, cx, cy, cz, cA, cB, aB, cC, cD, cE int32
	var R, S, cF, aC, cG, cH, aD, cI, cJ, cK, cL, cM, cN, cO, t, cP int32
	var cQ, cR, aE, cS, T, cT, U, cU, cV, u, cW, aF, cX, cY, cZ, c0 int32
	var c1, v, c2, c3, c4, c5, w, V, W, aG, c6, c7, c8, c9, da, db int32
	var dc, aH, dd, de, df, X, Y, dg, aI, dh, di, aJ, dj, dk, dl, dm int32
	var dn, do, dp, x, dq, dr, ds, aK, dt, Z, du, aa, dv, dw, y, dx int32
	var aL, dy, dz, dA, dB, dC, z, dD, dE, dF, dG, A, ab, ac, aM, dH int32
	var dI, dJ, dK, dL, dM, dN, aN, dO, dP, dQ, ad, ae, dR, aO, dS, dT int32
	var aP, dU, dV, dW, dX, dY, dZ, d0, B, d1, d2, d3, aQ, d4, af, d5 int32
	var ag, d6, d7, d8, d9, e, f, ea, eb, ec, ed, ee, ef, aR, eg, eh int32
	var ei int32
	_ = d7
	ah = 0
	aS = m.G1
	if aS == 2 {
		goto g
	}
	c = l0
	g = l1
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	d = ah
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	ak = ah
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	h = c
n:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(d == al) != 0 {
		goto o
	}
	G = h
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	H = G
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	l = H
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	N = l
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	O = N
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	q = O
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	T = q
B:
	cT = m.G1
	if cT == 0 {
		goto C
	}
	U = T
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	u = U
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	Z = u
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	aa = Z
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	y = aa
L:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	af = y
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
	ag = af
P:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	d9 = m.G1
	if d9 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c = aX
	g = aY
	goto h
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = f
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = e
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = g
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	m.StepsLeft = b
	return 0
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d = a5
	goto j
k:
	if uint32(g) <= 174 {
		goto T
	}
	aj = int32(uint32(g)>>1) & 7
U:
	ak = aj
	goto l
T:
	aj = -1
	goto U
m:
	switch ak {
	case 0:
		ag = c
		goto P
	case 1:
		H = c
		goto r
	default:
		aa = c
		goto J
	case 3:
		O = c
		goto x
	case 5:
	case 6:
		U = c
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	h = a8
	goto n
o:
	am = 0
	ba = m.G1
	if ba == 2 {
		goto V
	}
	j = 17312704
	C = 36
	D = h
	an = am
W:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	ao = am
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	E = D
	F = an
aa:
	bt = m.G1
	ap = 0
	if base.B2i32(bt == ap)|base.B2i32(ao == ap) != 0 {
		goto ab
	}
	aq = j
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bG = m.G1
	if bG == 1 {
		e = h
		f = 0
		goto a
	}
	G = ar
	goto p
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = bf
	C = bg
	D = bh
	an = bi
	goto W
ae:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	ar = 0
	goto b
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ao = bp
	goto Y
Z:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bs = Fn3564(m, D)
	a = m.M
	b = m.StepsLeft
	E = bs
	F = br
	goto aa
ab:
	m.StepsLeft = b - 1
	bu = Fn7552(m, F, j, C, E)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto ae
	}
	aq = bu
	goto ac
ad:
	ar = aq
	goto b
q:
	m.StepsLeft = b
	return G
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+156))
	l = bJ
	goto t
u:
	as = 0
	bL = m.G1
	if bL == 2 {
		goto af
	}
	o = 17312752
	I = 46
	J = l
	at = as
ag:
	bU = m.G1
	if bU == 2 {
		goto ah
	}
	au = as
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	K = J
	L = at
ak:
	b4 = m.G1
	av = 0
	if base.B2i32(b4 == av)|base.B2i32(au == av) != 0 {
		goto al
	}
	aw = o
am:
	b7 = m.G1
	if b7 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = 1
	ch = m.G1
	if ch == ay {
		e = l
		f = ay
		goto a
	}
	N = ax
	goto v
af:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = bQ
	I = bR
	J = bS
	at = bT
	goto ag
ao:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	ax = 0
	goto c
ah:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	au = b0
	goto ai
aj:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	b3 = Fn3564(m, J)
	a = m.M
	b = m.StepsLeft
	K = b3
	L = b2
	goto ak
al:
	m.StepsLeft = b - 1
	b5 = Fn7552(m, L, o, I, K)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ao
	}
	aw = b5
	goto am
an:
	ax = aw
	goto c
w:
	m.StepsLeft = b
	return N
y:
	ck = *(*int32)(unsafe.Add(a, uint32(O)+156))
	q = ck
	goto z
A:
	az = 0
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	s = 17312800
	P = 43
	Q = q
	aA = az
aq:
	cv = m.G1
	if cv == 2 {
		goto ar
	}
	aB = az
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	R = Q
	S = aA
au:
	cF = m.G1
	aC = 0
	if base.B2i32(cF == aC)|base.B2i32(aB == aC) != 0 {
		goto av
	}
	aD = s
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cS = m.G1
	if cS == 1 {
		e = q
		f = 2
		goto a
	}
	T = aE
	goto B
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = cr
	P = cs
	Q = ct
	aA = cu
	goto aq
ay:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	aE = 0
	goto d
ar:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aB = cB
	goto as
at:
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cE = Fn3564(m, Q)
	a = m.M
	b = m.StepsLeft
	R = cE
	S = cD
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn7552(m, S, s, P, R)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ay
	}
	aD = cG
	goto aw
ax:
	aE = aD
	goto d
C:
	m.StepsLeft = b
	return T
E:
	cV = *(*int32)(unsafe.Add(a, uint32(U)+156))
	u = cV
	goto F
G:
	aF = 0
	cX = m.G1
	if cX == 2 {
		goto az
	}
	w = 17312848
	V = 42
	W = u
	aG = aF
aA:
	c6 = m.G1
	if c6 == 2 {
		goto aB
	}
	aH = aF
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	X = W
	Y = aG
aE:
	dg = m.G1
	aI = 0
	if base.B2i32(dg == aI)|base.B2i32(aH == aI) != 0 {
		goto aF
	}
	aJ = w
aG:
	dj = m.G1
	if dj == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		e = u
		f = 3
		goto a
	}
	Z = aK
	goto H
az:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = c2
	V = c3
	W = c4
	aG = c5
	goto aA
aI:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Y
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	aK = 0
	goto e
aB:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aH = dc
	goto aC
aD:
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	df = Fn3564(m, W)
	a = m.M
	b = m.StepsLeft
	X = df
	Y = de
	goto aE
aF:
	m.StepsLeft = b - 1
	dh = Fn7552(m, Y, w, V, X)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aI
	}
	aJ = dh
	goto aG
aH:
	aK = aJ
	goto e
I:
	m.StepsLeft = b
	return Z
K:
	dw = *(*int32)(unsafe.Add(a, uint32(aa)+156))
	y = dw
	goto L
M:
	aL = 0
	dy = m.G1
	if dy == 2 {
		goto aJ
	}
	A = 16881942
	ab = 38
	ac = y
	aM = aL
aK:
	dH = m.G1
	if dH == 2 {
		goto aL
	}
	aN = aL
aM:
	dO = m.G1
	if dO == 0 {
		goto aN
	}
	ad = ac
	ae = aM
aO:
	dR = m.G1
	aO = 0
	if base.B2i32(dR == aO)|base.B2i32(aN == aO) != 0 {
		goto aP
	}
	aP = A
aQ:
	dU = m.G1
	if dU == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d4 = m.G1
	if d4 == 1 {
		e = y
		f = 4
		goto a
	}
	af = aQ
	goto N
aJ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(z)))
	dE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = dD
	ab = dE
	ac = dF
	aM = dG
	goto aK
aS:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ae
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	aQ = 0
	goto f
aL:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aN = dN
	goto aM
aN:
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	dQ = Fn3564(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = dQ
	ae = dP
	goto aO
aP:
	m.StepsLeft = b - 1
	dS = Fn7552(m, ae, A, ab, ad)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aS
	}
	aP = dS
	goto aQ
aR:
	aQ = aP
	goto f
O:
	m.StepsLeft = b
	return af
Q:
	m.StepsLeft = b - 1
	d7 = Fn884(m, ag, g)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		e = ag
		f = 5
		goto a
	}
	goto R
S:
	m.StepsLeft = b
	return 0
}
func Fn883(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aq, ar, as, at, au, f, av, aw, ax, ay, az, aA, d, g, Z int32
	var s, aa, t, aB, aC, aD, aE, aF, aG, aH, u, aI, aJ, ab, v, e int32
	var aK, ac, w, ad, x, F, aL, ae, G, aM, aN, aO, aP, aQ, k, aR int32
	var aS, aT, aU, aV, l, y, n, af, H, aW, aX, aY, aZ, a0, a1, a2 int32
	var z, a3, a4, I, o, a5, ag, a6, a7, A, a8, a9, ba, p, B, bb int32
	var ah, bc, bd, ai, be, J, bf, K, bg, bh, aj, bi, bj, bk, bl, bm int32
	var L, N, O, P, bn, bo, bp, bq, br, bs, q, bt, bu, bv, bw, C int32
	var D, bx, by, ak, c, E, bz, bA, al, bB, bC, bD, am, bE, bF, h int32
	var r, Q, bG, an, R, bH, bI, bJ, S, bK, bL, ao, T, ap, bM, bN int32
	var U, V, W, X, Y, bO, bP, bQ, bR, bS, bT, i, bU, bV, bW int32
	_ = bi
	j = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	g = l1
	Z = j
	s = j
	aa = j
	t = j
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	u = j
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	v = Z
	e = aa
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	x = v
	F = s
m:
	aL = m.G1
	ae = 0
	if base.B2i32(aL == ae)|base.B2i32(u == ae) != 0 {
		goto n
	}
o:
	C = x
	D = F
a:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	c = C
	E = D
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
s:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
u:
	bC = m.G1
	if bC == 0 {
		goto d
	}
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	h = d
	r = E
	Q = t
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	R = Q
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(u == 2) != 0 {
		goto A
	}
	S = r
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	ao = h
D:
	T = ao
	ap = S
E:
	bM = m.G1
	if bM == 0 {
		goto F
	}
d:
	bN = m.G1
	if bN == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = av
	g = aA
	Z = aw
	s = ax
	aa = ay
	t = az
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = Y
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = X
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	m.StepsLeft = b
	return
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	u = aH
	goto i
j:
	aJ = m.G0
	ab = aJ - 32
	m.G0 = ab
	v = base.B2i32(uint32(g) < 3904)
	e = ab
	goto k
l:
	if v != 0 {
		C = v
		D = s
		goto a
	}
	ac = g & 14
	if ac != 0 {
		C = ac
		D = s
		goto a
	}
	w = int32(uint32(g)>>4) - 243
	ad = base.B2i32(9 < uint32(w))
	if 9 < uint32(w) {
		C = w
		D = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	x = e + 16
	F = ad
	goto m
n:
	G = 0
	aM = m.G1
	if aM == 2 {
		goto I
	}
	l = d
	y = 16827576
	n = x
	af = G
	H = G
J:
	aW = m.G1
	if aW == 2 {
		goto K
	}
	z = G
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	o = af
N:
	a5 = m.G1
	ag = 0
	if base.B2i32(a5 == ag)|base.B2i32(z == ag) != 0 {
		goto O
	}
	A = y
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	p = n
	B = H
R:
	bb = m.G1
	if p != 0 {
		goto S
	}
	ah = 1
T:
	if ah != 0 {
		goto U
	}
	K = p
V:
	bg = m.G1
	if bg == 0 {
		goto W
	}
X:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(z == 2) != 0 {
		goto Y
	}
Z:
	bk = m.G1
	if bk == 0 {
		goto aa
	}
e:
	bw = m.G1
	if bw == 1 {
		U = d
		V = x
		W = F
		X = t
		Y = 0
		goto b
	}
	goto o
I:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aR
	y = aV
	n = aS
	af = aT
	H = aU
	goto J
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = P
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = O
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	goto e
K:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	z = a2
	goto L
M:
	a4 = m.G0
	I = a4 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	o = I
	goto N
O:
	m.StepsLeft = b - 1
	a6 = Fn7448(m, y, n)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		L = y
		N = n
		O = H
		P = 0
		goto c
	}
	A = a6
	goto P
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+256))
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	p = ba
	B = a9
	goto R
S:
	ah = bb
	goto T
U:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(z == 1) != 0 {
		goto ab
	}
	J = p
ac:
	bf = m.G1
	if bf == 0 {
		goto ad
	}
ae:
	K = J
	goto V
ab:
	m.StepsLeft = b - 1
	bd = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	ai = 1
	be = m.G1
	if be == ai {
		L = A
		N = p
		O = B
		P = ai
		goto c
	}
	J = bd
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[4])) = J
	goto ae
W:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto X
Y:
	aj = 1
	m.StepsLeft = b - 1
	bi = Fn8625(m, B, K, aj, o)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == aj {
		L = A
		N = K
		O = B
		P = 2
		goto c
	}
	goto Z
aa:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l)+240)))
	bm = bl | 4096
	*(*uint16)(unsafe.Add(a, uint32(l)+240)) = uint16(bm)
	m.G0 = o + 16
	goto e
p:
	by = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ak = *(*int32)(unsafe.Add(a, uint32(by)))
	c = ak
	E = base.B2i32(1 < uint32(ak))
	goto q
r:
	if E != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	goto s
t:
	m.StepsLeft = b - 1
	Fn6343(m, d, 16964450, e)
	a = m.M
	b = m.StepsLeft
	al = 1
	bB = m.G1
	if bB == al {
		U = d
		V = c
		W = E
		X = t
		Y = al
		goto b
	}
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	h = am
	r = bF
	Q = base.B2i32(am != bE)
	goto x
y:
	if Q != 0 {
		T = h
		ap = r
		goto E
	}
	an = h << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	R = an
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn4613(m, r, R, 4, h)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		U = h
		V = c
		W = r
		X = R
		Y = 2
		goto b
	}
	S = bI
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = bL
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(ap+T<<2))) = g
	goto d
G:
	m.G0 = e + 32
	goto H
}
func Fn1233(m *base.Module, l0 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var f, A, B, b, C, i, j, D, k, q, l, r, s, n, o, t int32
	var u, v, c, E, e, d, F, w, G, p, x, H, y, I, h, J int32
	var K, L, N int32
	var z int64
	f = -2
	if l0 == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A == 0 {
		e = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if B == 0 {
		e = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != l0 {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch i - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = f
		goto a
	default:
	}
	if i == 666 {
		goto b
	}
	if i != 42 {
		e = f
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k < j {
		goto c
	}
	l = k
d:
	if l == 2 {
		goto e
	}
	r = 42
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l == 2 {
		goto g
	}
	s = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 17922536
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 17922516
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 17922496
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	o = n
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	t = b + o
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(t+152))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(t+148))) = uint16(u)
	v = o + 8
	if v != 1144 {
		o = v
		goto i
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 0
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1172)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	e = 0
a:
	if e == 0 {
		goto j
	}
k:
	m.StepsLeft = g
	return e
c:
	q = 0 - k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	l = q
	goto d
e:
	r = 57
	goto f
g:
	s = 0
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(a, uint32(d)+44))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = F << (uint(w) % 32)
	G = *(*int32)(unsafe.Add(a, uint32(d)+76))
	p = G<<(uint(w)%32) - 2
	x = *(*int32)(unsafe.Add(a, uint32(d)+68))
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(p+x))) = uint16(H)
	if p != 0 {
		goto l
	}
m:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = y
	z = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = y
	I = *(*int32)(unsafe.Add(a, uint32(d)+132))
	h = I * 12
	J = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[11]))))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[12]))))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = K
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = N
	goto k
l:
	base.MemoryFill(m, x, int32(0), p)
	goto m
}
func Fn1239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, t, aa, w, u, ab, x, y, z, p, A, B, c, C, ac, ad int32
	var ae, af, q, d, D, i, j, r, E, ag, ah, ai, aj, ak, al, n int32
	var e, F, G, am, f, an, H, I, ao, ap, J, K, aq, ar, L, N int32
	var as, at, O, P, au, av, Q, R, aw, ax, S, T, ay, az, U, V int32
	var aA, aB, g, W, o, aC, aD, h, k, l, X, Y, s, Z int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(t) < uint32(aa) {
		goto d
	}
	w = int32(uint32(v) >> 2)
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = u - ab + 262
	if uint32(x) <= uint32(u) {
		goto f
	}
	y = 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(z) < uint32(p) {
		goto h
	}
	A = p
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = B + u
	C = t + c
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C-1))))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = l1
	d = t
	D = w
	i = ac
	j = ad
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + B
	E = r + d
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ag != i {
		h = d
		k = i
		l = j
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if ah != j {
		h = d
		k = i
		l = j
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != aj {
		h = d
		k = i
		l = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ak != al {
		h = d
		k = i
		l = j
		goto b
	}
	n = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + n
	F = 3
	G = e + F
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	f = n + r
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	if am != an {
		g = G
		goto a
	}
	H = 4
	I = e + H
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	if ao != ap {
		g = I
		goto a
	}
	J = 5
	K = e + J
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	if aq != ar {
		g = K
		goto a
	}
	L = 6
	N = e + L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+L))))
	if as != at {
		g = N
		goto a
	}
	O = 7
	P = e + O
	au = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	if au != av {
		g = P
		goto a
	}
	Q = 8
	R = e + Q
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+Q))))
	if aw != ax {
		g = R
		goto a
	}
	S = 9
	T = e + S
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	if ay != az {
		g = T
		goto a
	}
	U = n + 8
	V = 10
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+V))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f+V))))
	if aA == aB {
		goto l
	}
m:
	g = U + c + 2
a:
	W = g - (c + 258)
	o = W + 258
	if o <= d {
		h = d
		k = i
		l = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = q
	if A <= o {
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+c))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W+c+257))))
	h = o
	k = aC
	l = aD
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(af+q&ae<<1))))
	if uint32(X) <= uint32(y) {
		s = h
		goto c
	}
	Y = D - 1
	if Y != 0 {
		q = X
		d = h
		D = Y
		i = k
		j = l
		goto j
	}
	s = h
c:
	if uint32(s) < uint32(p) {
		goto o
	}
	Z = p
p:
	m.StepsLeft = b
	return Z
d:
	w = v
	goto e
f:
	y = x
	goto g
h:
	A = z
	goto i
l:
	if uint32(n+2) < 250 {
		n = U
		goto k
	}
	goto m
n:
	s = o
	goto c
o:
	Z = s
	goto p
}
func Fn1485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, T, U, V, W, X, i, Y, Z, aa, ab, ac, c, f, j, k int32
	var L, ad, ae, af, ag, ah, ai, aj, g, ak, h, al, am, N, O, E int32
	var d, e, an, x, F, G, ao, P, ap, aq, Q, ar, R, H, l, as int32
	var y, at, S, au, av, n, o, p, aw, ax, ay, I, J, K, az, aA int32
	var z, aB, aC, aD, A, B, C, D, aE, aF, aG, q, r, s, t, u int32
	var aH, aI, aJ, aK, aL, aM, v, aN, aO, aP int32
	w = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	f = l1
	j = w
	k = w
	L = w
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	g = w
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	d = k
	e = h
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	G = E
m:
	ao = m.G1
	P = 0
	if base.B2i32(ao == P)|base.B2i32(g == P) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	Q = G
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	y = Q
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	n = y
	o = d
	p = e
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	I = n
	J = o
	K = p
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	z = c
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	A = z
	B = I
	C = J
	D = K
c:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	aG = m.G1
	if aG == 0 {
		goto H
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
	c = Y
	f = Z
	j = aa
	k = ac
	L = ab
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = u
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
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
	g = aj
	goto g
h:
	h = L
	goto i
j:
	if h != 0 {
		n = j
		o = k
		p = h
		goto b
	}
	if c&3 != 0 {
		n = j
		o = k
		p = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		n = j
		o = k
		p = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = N & -2
	E = O
	d = N
	e = O
	goto k
l:
	x = E
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17924852 {
		Q = x
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if F != 0 {
		x = F
		goto I
	}
	G = F
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17924852)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		q = c
		r = G
		s = d
		t = e
		u = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = c + 20
	if d&1 == 0 {
		goto J
	}
	l = R
K:
	if f == 0 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	if f&3 != 0 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&31 != 5 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	y = l
	goto s
J:
	H = *(*int32)(unsafe.Add(a, uint32(R)))
	if H == 0 {
		I = H
		J = d
		K = e
		goto z
	}
	l = H
	goto K
t:
	m.StepsLeft = b - 1
	Fn1506(m, y, f)
	a = m.M
	b = m.StepsLeft
	S = 1
	au = m.G1
	if au == S {
		q = c
		r = y
		s = d
		t = e
		u = S
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828834)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = c
		r = n
		s = o
		t = p
		u = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	z = aA
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		q = z
		r = I
		s = J
		t = K
		u = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn3996(m, f, 5)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		q = A
		r = B
		s = C
		t = D
		u = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, T, U, V, W, X, i, Y, Z, aa, ab, ac, c, f, j, k int32
	var L, ad, ae, af, ag, ah, ai, aj, g, ak, h, al, am, N, O, E int32
	var d, e, an, x, F, G, ao, P, ap, aq, Q, ar, R, H, l, as int32
	var y, at, S, au, av, n, o, p, aw, ax, ay, I, J, K, az, aA int32
	var z, aB, aC, aD, A, B, C, D, aE, aF, aG, q, r, s, t, u int32
	var aH, aI, aJ, aK, aL, aM, v, aN, aO, aP int32
	w = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	f = l1
	j = w
	k = w
	L = w
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	g = w
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	d = k
	e = h
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	G = E
m:
	ao = m.G1
	P = 0
	if base.B2i32(ao == P)|base.B2i32(g == P) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	Q = G
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	y = Q
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	n = y
	o = d
	p = e
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	I = n
	J = o
	K = p
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	z = c
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	A = z
	B = I
	C = J
	D = K
c:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	aG = m.G1
	if aG == 0 {
		goto H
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
	c = Y
	f = Z
	j = aa
	k = ac
	L = ab
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = u
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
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
	g = aj
	goto g
h:
	h = L
	goto i
j:
	if h != 0 {
		n = j
		o = k
		p = h
		goto b
	}
	if c&3 != 0 {
		n = j
		o = k
		p = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		n = j
		o = k
		p = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = N & -2
	E = O
	d = N
	e = O
	goto k
l:
	x = E
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17924852 {
		Q = x
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if F != 0 {
		x = F
		goto I
	}
	G = F
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17924852)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		q = c
		r = G
		s = d
		t = e
		u = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = c + 20
	if d&1 == 0 {
		goto J
	}
	l = R
K:
	if f == 0 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	if f&3 != 0 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&31 != 7 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	y = l
	goto s
J:
	H = *(*int32)(unsafe.Add(a, uint32(R)))
	if H == 0 {
		I = H
		J = d
		K = e
		goto z
	}
	l = H
	goto K
t:
	m.StepsLeft = b - 1
	Fn1458(m, y, f)
	a = m.M
	b = m.StepsLeft
	S = 1
	au = m.G1
	if au == S {
		q = c
		r = y
		s = d
		t = e
		u = S
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828834)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = c
		r = n
		s = o
		t = p
		u = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	z = aA
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		q = z
		r = I
		s = J
		t = K
		u = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn3996(m, f, 7)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		q = A
		r = B
		s = C
		t = D
		u = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, T, U, V, W, X, i, Y, Z, aa, ab, ac, c, f, j, k int32
	var L, ad, ae, af, ag, ah, ai, aj, g, ak, h, al, am, N, O, E int32
	var d, e, an, x, F, G, ao, P, ap, aq, Q, ar, R, H, l, as int32
	var y, at, S, au, av, n, o, p, aw, ax, ay, I, J, K, az, aA int32
	var z, aB, aC, aD, A, B, C, D, aE, aF, aG, q, r, s, t, u int32
	var aH, aI, aJ, aK, aL, aM, v, aN, aO, aP int32
	w = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	f = l1
	j = w
	k = w
	L = w
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	g = w
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	d = k
	e = h
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	G = E
m:
	ao = m.G1
	P = 0
	if base.B2i32(ao == P)|base.B2i32(g == P) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	Q = G
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	y = Q
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	n = y
	o = d
	p = e
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	I = n
	J = o
	K = p
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	z = c
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	A = z
	B = I
	C = J
	D = K
c:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	aG = m.G1
	if aG == 0 {
		goto H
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
	c = Y
	f = Z
	j = aa
	k = ac
	L = ab
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = u
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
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
	g = aj
	goto g
h:
	h = L
	goto i
j:
	if h != 0 {
		n = j
		o = k
		p = h
		goto b
	}
	if c&3 != 0 {
		n = j
		o = k
		p = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		n = j
		o = k
		p = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = N & -2
	E = O
	d = N
	e = O
	goto k
l:
	x = E
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17924852 {
		Q = x
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if F != 0 {
		x = F
		goto I
	}
	G = F
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17924852)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		q = c
		r = G
		s = d
		t = e
		u = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = c + 20
	if d&1 == 0 {
		goto J
	}
	l = R
K:
	if f == 0 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	if f&3 != 0 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&31 != 8 {
		A = c
		B = l
		C = d
		D = e
		goto c
	}
	y = l
	goto s
J:
	H = *(*int32)(unsafe.Add(a, uint32(R)))
	if H == 0 {
		I = H
		J = d
		K = e
		goto z
	}
	l = H
	goto K
t:
	m.StepsLeft = b - 1
	Fn1462(m, y, f)
	a = m.M
	b = m.StepsLeft
	S = 1
	au = m.G1
	if au == S {
		q = c
		r = y
		s = d
		t = e
		u = S
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828834)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = c
		r = n
		s = o
		t = p
		u = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	z = aA
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		q = z
		r = I
		s = J
		t = K
		u = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn3996(m, f, 8)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		q = A
		r = B
		s = C
		t = D
		u = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ac, ad, ae, af, ag, u, ah, ai, aj, ak, c, z, F, j, al int32
	var am, an, ao, ap, aq, ar, e, as, f, at, au, G, H, I, k, d int32
	var av, A, J, aw, K, ax, ay, az, L, B, N, aA, v, l, aB, aC int32
	var O, aD, g, aE, P, aF, Q, aG, aH, aI, aJ, aK, R, aL, aM, w int32
	var S, aN, aO, aP, aQ, aR, aS, aT, T, aU, aV, x, aW, U, C, aX int32
	var aY, h, aZ, V, a0, W, a1, a2, a3, a4, a5, a6, X, a7, a8, a9 int32
	var Y, ba, D, bb, i, n, o, bc, bd, be, Z, aa, ab, bf, bg, E int32
	var bh, bi, bj, p, q, r, s, bk, bl, bm, bn, bo, bp, y, bq, br int32
	var bs int32
	t = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	c = l0
	z = l1
	F = t
	j = t
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	e = t
g:
	as = m.G1
	if as != 0 {
		goto h
	}
	f = base.B2i32(c == 0)
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	I = t
	k = f
	d = j
k:
	av = m.G1
	if av == 0 {
		goto l
	}
m:
	aw = m.G1
	K = 0
	if base.B2i32(aw == K)|base.B2i32(e == K) != 0 {
		goto n
	}
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	v = c
	l = k
s:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	g = v
u:
	aE = m.G1
	if base.B2i32(aE == 0)&base.B2i32(uint32(g) <= 1073741823) != 0 {
		goto v
	}
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	D = g
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	i = D
	n = l
	o = d
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	Z = i
	aa = n
	ab = o
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	E = Z
E:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c = ah
	z = ai
	F = aj
	j = ak
	goto e
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = s
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = b
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	e = ar
	goto g
h:
	f = F
	goto i
j:
	if f != 0 {
		i = c
		n = f
		o = j
		goto b
	}
	if c&3 != 0 {
		i = c
		n = f
		o = j
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		i = c
		n = f
		o = j
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = G & -2
	I = H
	k = H
	d = G
	goto k
l:
	A = I
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17924852 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if J != 0 {
		A = J
		goto I
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, k, 17924852)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = c
		q = k
		r = d
		s = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	L = c + 20
	if d&1 == 0 {
		goto J
	}
	N = L
K:
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	v = N
	l = aA
	goto s
J:
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	if B == 0 {
		Z = B
		aa = k
		ab = d
		goto C
	}
	N = B
	goto K
t:
	m.StepsLeft = b - 1
	aC = Fn1427(m, v, z, l)
	a = m.M
	b = m.StepsLeft
	O = 1
	aD = m.G1
	if aD == O {
		p = v
		q = l
		r = d
		s = O
		goto a
	}
	g = aC
	goto u
v:
	P = 1
	m.StepsLeft = b
	return g<<(uint(P)%32) | P
w:
	Q = 0
	aG = m.G1
	if aG == 2 {
		goto L
	}
	w = g
	S = Q
M:
	aN = m.G1
	if aN == 2 {
		goto N
	}
	T = Q
O:
	aU = m.G1
	if aU == 0 {
		goto P
	}
	x = S
Q:
	aW = m.G1
	U = 0
	if base.B2i32(aW == U)|base.B2i32(T == U) != 0 {
		goto R
	}
	h = x
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		p = g
		q = l
		r = d
		s = 2
		goto a
	}
	D = Y
	goto x
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	w = aL
	S = aM
	goto M
U:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = x
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	Y = 0
	goto c
N:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	T = aT
	goto O
P:
	aV = *(*int32)(unsafe.Add(a, _consts[17]))
	x = aV
	goto Q
R:
	C = 1
	m.StepsLeft = b - 1
	aX = Fn3252(m, x, C, C)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == C {
		goto U
	}
	h = aX
	goto S
T:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V&16384 != 0 {
		goto V
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = w
	W = 1
W:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = W
	Y = h
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = V&-16744449 | 32768
	W = w
	goto W
y:
	m.StepsLeft = b
	return D
z:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16828834)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		p = i
		q = n
		r = o
		s = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	E = bg
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		p = E
		q = aa
		r = ab
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, g, U, V, W, X, Y, d, c, h, C int32
	var i, Z, aa, ab, ac, ad, ae, af, j, ag, ah, D, v, k, ai, aj int32
	var E, F, G, e, f, ak, w, H, al, I, am, an, ao, J, K, x int32
	var ap, l, n, aq, L, ar, as, y, z, at, au, q, av, aw, ax, A int32
	var N, O, ay, az, B, aA, aB, aC, r, s, t, u, aD, aE, aF, aG int32
	var aH, aI, o, aJ, aK, aL int32
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	d = l0
	c = l2
	h = p
	C = p
	i = p
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	j = p
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	v = l1
	k = C
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	G = v
	e = h
	f = i
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(j == I) != 0 {
		goto m
	}
n:
	an = m.G1
	if an == 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	l = e
	n = f
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	y = l
	z = n
u:
	at = m.G1
	if at == 0 {
		goto v
	}
	q = d
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	A = q
	N = y
	O = z
A:
	ay = m.G1
	if ay == 0 {
		goto B
	}
	B = A
C:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = U
	c = V
	h = Y
	C = W
	i = X
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = s
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	m.StepsLeft = b
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	j = af
	goto f
g:
	ah = m.G0
	D = ah - 16
	m.G0 = D
	v = base.B2i32(c == 0)
	k = D
	goto h
i:
	if v != 0 {
		l = h
		n = i
		goto b
	}
	if c&3 != 0 {
		l = h
		n = i
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		l = h
		n = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E & -2
	G = F
	e = F
	f = E
	goto j
k:
	w = G
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17924916 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if H != 0 {
		w = H
		goto G
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17924916)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		r = d
		s = e
		t = f
		u = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if f&1 == 0 {
		goto H
	}
	x = J
I:
	*(*int64)(unsafe.Add(a, uint32(x))) = 8589934594
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+13)) = uint8(ap)
	if d != 0 {
		A = d
		N = e
		O = f
		goto A
	}
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
H:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		y = e
		z = f
		goto u
	}
	x = K
	goto I
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16778620)
	a = m.M
	b = m.StepsLeft
	L = 1
	ar = m.G1
	if ar == L {
		r = d
		s = l
		t = n
		u = L
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	q = au
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16797618, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = q
		s = y
		t = z
		u = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	az = *(*int32)(unsafe.Add(a, _consts[15]))
	B = az
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16972533, k)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		r = B
		s = N
		t = O
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1565(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as, c, C, r int32
	var v, s, D, at, au, av, aw, ax, ay, az, d, aA, J, aB, aC, e int32
	var aD, aE, w, aF, K, aG, aH, aI, aJ, aK, L, aL, aM, x, N, aN int32
	var aO, aP, aQ, aR, aS, aT, O, aU, aV, E, aW, P, aX, aY, Q, aZ int32
	var a0, a1, a2, a3, a4, a5, R, a6, a7, a8, S, T, a9, f, ba, bb int32
	var y, bc, U, V, W, i, X, t, bd, be, bf, z, bg, bh, bi, A int32
	var bj, bk, bl, bm, Y, B, Z, aa, ab, ac, ad, ae, F, G, bn, bo int32
	var u, bp, af, bq, ag, br, bs, H, bt, I, bu, bv, bw, ah, bx, j int32
	var k, l, n, o, p, by, bz, bA, bB, bC, bD, q, bE, bF, bG int32
	_ = bk
	g = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	c = l0
	C = g
	r = g
	v = g
	s = g
	D = g
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	d = g
f:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(d == J) != 0 {
		goto g
	}
	e = D
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	w = C
j:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
	f = v
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	y = w
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	V = y
	W = s
p:
	i = V
	X = r
	t = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto r
	}
	z = X
s:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	A = z
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	ab = i
	ac = A
	ad = t
y:
	ae = ab
	F = ac
	G = ad
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	u = ae
B:
	bp = m.G1
	if u != 0 {
		goto C
	}
	af = 1
D:
	if af != 0 {
		goto E
	}
	I = u
F:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
	ah = c
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+20))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = an
	C = as
	r = ao
	v = ap
	s = aq
	D = ar
	goto d
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = p
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = b
	return 0
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	d = az
	goto f
g:
	m.StepsLeft = b - 1
	aB = Fn1567(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		j = C
		k = r
		l = v
		n = s
		o = D
		p = 0
		goto a
	}
	e = aB
	goto h
i:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aE
	goto j
k:
	K = 0
	aG = m.G1
	if aG == 2 {
		goto J
	}
	x = w
	N = K
K:
	aN = m.G1
	if aN == 2 {
		goto L
	}
	O = K
M:
	aU = m.G1
	if aU == 0 {
		goto N
	}
	E = N
O:
	aW = m.G1
	P = 0
	if base.B2i32(aW == P)|base.B2i32(O == P) != 0 {
		goto P
	}
	Q = x
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = 1
	a9 = m.G1
	if a9 == T {
		j = w
		k = r
		l = v
		n = s
		o = e
		p = T
		goto a
	}
	f = S
	goto l
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	x = aL
	N = aM
	goto K
S:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = x
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	S = 0
	goto b
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = aT
	goto M
N:
	aV = *(*int32)(unsafe.Add(a, _consts[18]))
	E = aV
	goto O
P:
	m.StepsLeft = b - 1
	aX = Fn3063(m, E, x)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto S
	}
	Q = aX
	goto Q
R:
	S = Q
	goto b
m:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = base.B2i32(bb <= 0)
	goto n
o:
	if y != 0 {
		ae = y
		F = r
		G = s
		goto z
	}
	U = 0
	V = U
	W = U
	goto p
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be+i)))
	z = bf
	goto s
t:
	m.StepsLeft = b - 1
	bh = Fn1578(m, z)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = i
		k = z
		l = f
		n = t
		o = e
		p = 2
		goto a
	}
	A = bh
	goto u
v:
	m.StepsLeft = b - 1
	bk = Fn3077(m, f, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		j = i
		k = A
		l = f
		n = t
		o = e
		p = 3
		goto a
	}
	goto w
x:
	Y = i + 4
	B = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = base.B2i32(B < Z)
	if B < Z {
		i = Y
		X = aa
		t = B
		goto q
	}
	ab = Y
	ac = aa
	ad = B
	goto y
A:
	bo = *(*int32)(unsafe.Add(a, _consts[19]))
	u = bo
	goto B
C:
	af = bp
	goto D
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 4) != 0 {
		goto T
	}
	H = u
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	I = H
	goto F
T:
	ag = 4
	m.StepsLeft = b - 1
	br = Fn7939(m, 16833914, ag)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = u
		k = F
		l = f
		n = G
		o = e
		p = ag
		goto a
	}
	H = br
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[19])) = H
	goto W
G:
	m.StepsLeft = b - 1
	bv = Fn8770(m, e, I, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = I
		k = F
		l = f
		n = G
		o = e
		p = 5
		goto a
	}
	ah = bv
	goto H
I:
	m.StepsLeft = b
	return ah
}
func Fn1594(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, X, Y, Z, aa, ab, i, ac, ad, ae, af, ag, c, j, I, J int32
	var k, ah, ai, aj, ak, al, am, an, l, ao, ap, K, e, d, aq, ar int32
	var L, N, C, q, f, as, r, D, E, at, O, au, av, P, aw, Q int32
	var R, ax, F, ay, s, g, G, az, S, n, aA, aB, T, aC, aD, aE int32
	var t, aF, aG, aH, U, aI, V, W, H, aJ, o, u, v, w, aK, aL int32
	var aM, x, y, z, A, B, aN, aO, aP, aQ, aR, aS, p, aT, aU, aV int32
	_ = aB
	h = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	c = l0
	j = h
	I = h
	J = h
	k = h
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	l = h
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	e = I
	d = J
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	C = j
	q = e
	f = k
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	E = C
l:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(l == O) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	P = E
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	s = c
	g = P
	G = q
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	n = G
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	t = s
x:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	U = t
z:
	aI = m.G1
	if aI != 0 {
		goto A
	}
	V = 6
B:
	W = n
	H = V
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	o = H
	u = g
	v = W
	w = f
b:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = ac
	j = ag
	I = af
	J = ad
	k = ae
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = B
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = A
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	m.StepsLeft = b
	return 0
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	l = an
	goto f
g:
	ap = m.G0
	K = ap - 32
	m.G0 = K
	e = base.B2i32(c == 0)
	d = K
	goto h
i:
	if e != 0 {
		o = c
		u = j
		v = e
		w = k
		goto b
	}
	if c&3 != 0 {
		o = c
		u = j
		v = e
		w = k
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		o = c
		u = j
		v = e
		w = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = L & -2
	C = N
	q = N
	f = L
	goto j
k:
	r = C
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17925172 {
		P = r
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if D != 0 {
		r = D
		goto H
	}
	E = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17925172)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		x = c
		y = E
		z = q
		A = f
		B = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = c + 20
	R = f & 1
	if R == 0 {
		goto I
	}
	F = Q
J:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	s = F
	g = ay
	G = R
	goto r
I:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	F = ax
	goto J
s:
	S = 0
	if g == S {
		W = G
		H = S
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	n = d + 16
	goto t
u:
	m.StepsLeft = b - 1
	aB = Fn1887(m, g, 1014, n)
	a = m.M
	b = m.StepsLeft
	T = 1
	aC = m.G1
	if aC == T {
		x = s
		y = g
		z = n
		A = f
		B = T
		goto a
	}
	goto v
w:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	t = aE
	goto x
y:
	m.StepsLeft = b - 1
	aG = Fn1887(m, t, 1013, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		x = t
		y = g
		z = n
		A = f
		B = 2
		goto a
	}
	U = aG
	goto z
A:
	V = U
	goto B
D:
	m.G0 = d + 32
	m.StepsLeft = b
	return H
E:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16873807)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		x = o
		y = u
		z = v
		A = w
		B = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1597(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aO, aP, aQ, aR, aS, I, aT, aU, aV, c, r, ac, aW, aX, aY int32
	var aZ, a0, a1, a2, e, a3, i, a4, a5, ad, ae, af, f, g, a6, J int32
	var ag, a7, ah, a8, a9, ba, ai, bb, aj, K, z, bc, s, bd, be, bf int32
	var bg, bh, L, bi, bj, bk, j, ak, al, bl, bm, bn, bo, bp, bq, br int32
	var N, bs, bt, am, t, d, O, bu, an, ao, ap, bv, A, B, bw, aq int32
	var bx, by, bz, ar, bA, bB, u, C, bC, bD, bE, bF, as, D, bG, at int32
	var bH, bI, bJ, bK, bL, bM, P, bN, bO, bP, au, av, bQ, k, bR, aw int32
	var ax, bS, Q, bT, bU, bV, bW, bX, R, bY, bZ, b0, v, ay, az, b1 int32
	var b2, b3, b4, b5, b6, b7, aA, b8, aB, b9, E, F, ca, aC, S, cb int32
	var cc, h, cd, T, aD, ce, aE, aF, cf, cg, ch, ci, cj, ck, U, cl int32
	var cm, cn, aG, co, V, cp, l, w, x, cq, cr, cs, W, X, Y, ct int32
	var cu, cv, cw, cx, cy, cz, cA, G, cB, cC, cD, cE, cF, cG, cH, Z int32
	var cI, aH, cJ, cK, H, cL, cM, aI, cN, aJ, cO, aK, aL, cP, cQ, cR int32
	var cS, cT, aM, cU, cV, cW, cX, cY, aN, cZ, aa, c0, c1, c2, n, o int32
	var p, q, c3, c4, c5, c6, c7, c8, ab, c9, da, db int32
	y = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	c = l0
	r = y
	ac = y
k:
	aW = m.G1
	if aW == 2 {
		goto l
	}
	e = y
m:
	a3 = m.G1
	if a3 != 0 {
		goto n
	}
	i = base.B2i32(c == 0)
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	af = y
	f = r
	g = i
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
s:
	a7 = m.G1
	ah = 0
	if base.B2i32(a7 == ah)|base.B2i32(e == ah) != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	z = c
y:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	k = z
A:
	bR = m.G1
	aw = 0
	if base.B2i32(bR == aw)&base.B2i32(aw <= k+1073741824) != 0 {
		goto B
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	V = k
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	l = V
	w = f
	x = g
b:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	W = l
	X = w
	Y = x
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	aa = W
K:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = aT
	r = aV
	ac = aU
	goto k
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = q
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = o
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	m.StepsLeft = b
	return 0
l:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	e = a2
	goto m
n:
	i = ac
	goto o
p:
	if i != 0 {
		l = c
		w = r
		x = i
		goto b
	}
	if c&3 != 0 {
		l = c
		w = r
		x = i
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&31 != 12 {
		l = c
		w = r
		x = i
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = ad & -2
	af = ae
	f = ad
	g = ae
	goto q
r:
	J = af
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17925172 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if ag != 0 {
		J = ag
		goto O
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17925172)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		n = c
		o = f
		p = g
		q = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ai = c + 20
	if f&1 != 0 {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bb
Q:
	K = *(*int32)(unsafe.Add(a, uint32(aj)))
	if K == 0 {
		W = K
		X = f
		Y = g
		goto I
	}
	z = K
	goto y
P:
	aj = ai
	goto Q
z:
	s = 0
	bd = m.G1
	if bd == 2 {
		goto R
	}
	j = z
	ak = s
	al = s
S:
	bl = m.G1
	if bl == 2 {
		goto T
	}
	N = s
U:
	bs = m.G1
	if bs == 0 {
		goto V
	}
	t = ak
	d = al
	O = s
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	ao = O
	ap = s
Y:
	bv = m.G1
	if bv == 0 {
		goto Z
	}
	A = j
	B = t
aa:
	bw = m.G1
	aq = 0
	if base.B2i32(bw == aq)|base.B2i32(N == aq) != 0 {
		goto ab
	}
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
ae:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(N == 1) != 0 {
		goto af
	}
ag:
	bB = m.G1
	if bB == 0 {
		D = B
		goto c
	}
	u = A
	C = B
d:
	bC = m.G1
	if bC == 0 {
		goto ah
	}
	as = C
ai:
	D = as
c:
	bG = m.G1
	if bG == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	bQ = m.G1
	if bQ == av {
		n = z
		o = f
		p = g
		q = av
		goto a
	}
	k = au
	goto A
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	j = bi
	ak = bk
	al = bj
	goto S
f:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = at
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(P))) = A
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = B
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	au = 0
	goto e
T:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	N = br
	goto U
V:
	bt = m.G0
	am = bt - 32
	m.G0 = am
	t = 7
	d = am
	O = base.B2i32(j == 0)
	goto W
X:
	if O != 0 {
		D = t
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+93)))
	ao = an
	ap = an - 109
	goto Y
Z:
	switch ap {
	case 0, 9:
		u = j
		C = t
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto ak
	default:
	}
	if ao == 186 {
		u = j
		C = t
		goto d
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16895168
	A = d + 16
	B = 21
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16826349, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		at = 0
		goto f
	}
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(d))) = 16871545
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, d)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bA = m.G1
	if bA == ar {
		at = ar
		goto f
	}
	goto ag
ah:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	if bD != 0 {
		D = C
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+72))
	as = bE & bF
	goto ai
aj:
	m.G0 = d + 32
	au = D
	goto e
B:
	ax = 1
	m.StepsLeft = b
	return k<<(uint(ax)%32) | ax
C:
	Q = 0
	bT = m.G1
	if bT == 2 {
		goto al
	}
	v = k
	ay = Q
	az = Q
am:
	b1 = m.G1
	if b1 == 2 {
		goto an
	}
	aA = Q
ao:
	b8 = m.G1
	if b8 == 0 {
		goto ap
	}
	E = ay
	F = az
aq:
	ca = m.G1
	aC = 0
	if base.B2i32(ca == aC)|base.B2i32(aA == aC) != 0 {
		goto ar
	}
	h = E
as:
	cd = m.G1
	if cd == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	co = m.G1
	if co == 1 {
		n = k
		o = f
		p = g
		q = 2
		goto a
	}
	V = aG
	goto D
al:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	v = bY
	ay = bZ
	az = b0
	goto am
au:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aG = 0
	goto g
an:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aA = b7
	goto ao
ap:
	aB = v >> 31
	b9 = *(*int32)(unsafe.Add(a, _consts[17]))
	E = b9
	F = aB ^ v - aB
	goto aq
ar:
	S = 1
	m.StepsLeft = b - 1
	cb = Fn3252(m, E, S, S)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == S {
		goto au
	}
	h = cb
	goto as
at:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T&16384 != 0 {
		goto av
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = F
	aE = T
	aF = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aF
	if v < 0 {
		goto ax
	}
ay:
	aG = h
	goto g
av:
	aD = T&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	aE = aD
	aF = F
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(h))) = aE & -8193
	goto ay
E:
	m.StepsLeft = b
	return V
F:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16873807)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = l
		o = w
		p = x
		q = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cu = m.G1
	if cu == 2 {
		goto az
	}
	G = 16839278
aA:
	cB = m.G1
	if cB == 2 {
		goto aB
	}
	Z = 0
aC:
	cI = m.G1
	aH = 0
	if base.B2i32(cI == aH)|base.B2i32(Z == aH) != 0 {
		goto aD
	}
	H = G
aE:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(Z == 1) != 0 {
		goto aF
	}
	aJ = H
aG:
	cO = m.G1
	if cO == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		n = W
		o = X
		p = Y
		q = 4
		goto a
	}
	aa = aN
	goto K
az:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	G = cA
	goto aA
i:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aL
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aM
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aK
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aM
	aN = 0
	goto h
aB:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	Z = cH
	goto aC
aD:
	m.StepsLeft = b - 1
	cJ = Fn7547(m, G)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aK = G
		aL = 0
		goto i
	}
	H = cJ
	goto aE
aF:
	m.StepsLeft = b - 1
	cM = Fn8435(m, H)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cN = m.G1
	if cN == aI {
		aK = H
		aL = aI
		goto i
	}
	aJ = cM
	goto aG
aH:
	aN = aJ
	goto h
L:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = aa
		o = X
		p = Y
		q = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1719(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, H, I, J, K, L, h, N, O, P, Q, R, d, t, u, v int32
	var w, S, T, U, V, W, X, Y, x, Z, l, n, b, aa, y, o int32
	var p, ab, ac, ad, ae, af, k, q, r, ag, z, A, ah, ai, c, aj int32
	var f, B, C, i, ak, D, s, E, al, am, an, ao, ap, aq, ar, as int32
	var j, at, au, av int32
	var aw, F, G, ax int64
	g = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	d = l0
	t = g
	u = g
	v = g
	w = g
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	x = g
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	n = t
	b = u
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	o = n
	p = v
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
	k = d
	q = o
	r = w
n:
	ag = m.G1
	z = 0
	if base.B2i32(ag == z)|base.B2i32(x == z) != 0 {
		goto o
	}
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	c = k
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
a:
	m.StepsLeft = e
	return
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = N
	t = O
	u = P
	v = R
	w = Q
	goto f
t:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
	m.StepsLeft = e
	return
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	x = Y
	goto h
i:
	aw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	F = 1
	G = aw - F
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ax - F
	n = base.B2i32(G != 0)
	b = l
	goto j
k:
	if n != 0 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	o = base.B2i32(y&1 == 0)
	p = y
	goto l
m:
	if o != 0 {
		c = d
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ac == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ae = *(*int32)(unsafe.Add(a, _consts[20]))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	k = af
	q = ad
	r = ae
	goto n
o:
	A = 0
	m.StepsLeft = e - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, q, k, A)
	a = m.M
	e = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto t
	}
	goto p
q:
	m.StepsLeft = e
	return
s:
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == B {
		goto u
	}
	C = B
v:
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if i == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = f
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	E = i
x:
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = c
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if p&8 != 0 {
		goto a
	}
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	C = f
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if al == 0 {
		goto c
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(am)
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = i
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if s == D {
		goto d
	}
	E = s
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f != 0 {
		goto b
	}
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, k, l int32
	var i, F, G, H, I, am, an, ao, ap, aq, ar, as, n, at, r, au int32
	var J, av, s, aw, ax, f, o, g, t, u, ay, K, L, v, N, az int32
	var w, x, aA, O, aB, aC, y, aD, c, z, aE, aF, P, Q, aG, p int32
	var R, S, aH, aI, T, aJ, A, aK, B, aL, aM, aN, U, j, aO, V int32
	var W, aP, X, Y, Z, q, aQ, C, D, E, aR, aS, aT, aU, aV, aW int32
	var e, aX, aY, aZ int32
	h = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	k = l0
	l = l1
	i = l2
	F = h
	G = h
	H = h
	I = h
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	n = h
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	f = k
	o = F
	g = G
	t = H
	u = I
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	w = f
	x = o
l:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(n == O) != 0 {
		goto m
	}
	y = x
n:
	aD = m.G1
	if aD == 0 {
		j = y
		goto c
	}
	c = w
	z = y
d:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if P != 0 {
		q = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+168))
	p = Q
	R = base.B2i32(uint32(Q) <= uint32(aG))
p:
	if R != 0 {
		goto q
	}
	S = 1
r:
	if S != 0 {
		goto s
	}
	B = p
t:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	U = B
v:
	j = U
c:
	aO = m.G1
	if j != 0 {
		goto w
	}
	V = 1
x:
	if V == 0 {
		q = j
		goto a
	}
	W = j
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	Z = W
A:
	q = Z
a:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = af
	l = al
	i = ag
	F = ah
	G = ai
	H = aj
	I = ak
	goto f
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = E
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 28
	m.StepsLeft = b
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	n = as
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = au
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int32)(unsafe.Add(a, uint32(J)+56))
	s = *(*int32)(unsafe.Add(a, uint32(J)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	f = aw
	o = base.B2i32(ax&4 == 0)
	g = s
	t = r
	u = av
	goto j
k:
	if o != 0 {
		c = f
		z = o
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+28))
	L = *(*int32)(unsafe.Add(a, uint32(g)+24))
	v = base.B2i32(uint32(K) < uint32(L))
	if uint32(K) < uint32(L) {
		c = f
		z = v
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+104))
	az = base.B2i32(N == 0)
	if N == 0 {
		W = v
		goto y
	}
	w = az
	x = v
	goto l
m:
	m.StepsLeft = b - 1
	aB = Fn1753(m, g)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		C = w
		D = x
		E = 0
		goto b
	}
	y = aB
	goto n
o:
	p = z
	R = c
	goto p
q:
	S = aE
	goto r
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto C
	}
	A = p
D:
	aK = m.G1
	if aK == 0 {
		j = A
		goto c
	}
	B = A
	goto t
C:
	m.StepsLeft = b - 1
	aI = Fn1754(m, g)
	a = m.M
	b = m.StepsLeft
	T = 1
	aJ = m.G1
	if aJ == T {
		C = c
		D = p
		E = T
		goto b
	}
	A = aI
	goto D
u:
	m.StepsLeft = b - 1
	aM = Fn1755(m, g)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		C = c
		D = B
		E = 2
		goto b
	}
	U = aM
	goto v
w:
	V = aO
	goto x
z:
	X = 16711935
	*(*int32)(unsafe.Add(a, uint32(u+l<<2+36))) = base.I32_rotr(i, int32(24))&X | base.I32_rotr(i&X, int32(8))
	Y = 0
	if l != 7 {
		q = Y
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(i)
	Z = Y
	goto A
B:
	m.StepsLeft = b
	return q
}
func Fn1764(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ao, c, n, o, p, j, O, P, q, r, s, Q, g, t, R, u int32
	var S, v, ap, w, x, d, y, aq, T, U, V, W, X, Y, ar, h int32
	var z, Z, A, aa, B, as, C, D, e, E, at, ab, ac, ad, ae, au int32
	var av, af, ag, k, F, G, i, H, ah, I, ai, J, aw, K, L, f int32
	var N, ax, aj, ak, al, am, ay, l, an int32
	ao = m.G0
	c = ao - 176
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		goto b
	}
	af = 0
	base.MemoryFill(m, c, af, int32(128))
	ag = af
c:
	k = ag
	F = 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(c+F<<2)))
	if G == 0 {
		l = k
		goto a
	}
	if k == 0 {
		goto e
	}
	H = k
	I = c + 128
	J = G
	i = H
	ah = I
	ai = J
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = *(*int32)(unsafe.Add(b, uint32(i)+24))
	L = ah
	N = ai
	K = L
	f = N
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if uint32(aw) < uint32(ax) {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(K)+16)) = f
	ak = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if ak != 0 {
		L = f
		N = ak
		K = L
		f = N
		goto g
	}
	al = i
	am = f
i:
	*(*int32)(unsafe.Add(b, uint32(am)+16)) = al
	ay = *(*int32)(unsafe.Add(b, uint32(c)+144))
	l = ay
a:
	an = F + 1
	if an != 32 {
		k = l
		F = an
		goto d
	}
	m.G0 = c + 176
	m.StepsLeft = a
	return l
b:
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)+40))
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = p
	if p != 0 {
		o = p
		goto j
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	j = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(j)+16))
	P = 0
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = P
	q = j
	r = P
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = c + r<<2
	Q = *(*int32)(unsafe.Add(b, uint32(s)))
	if Q == 0 {
		goto m
	}
	t = Q
	u = c + 128
	v = q
	g = t
	R = u
	S = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(g)+24))
	x = R
	y = S
	w = x
	d = y
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if uint32(ap) < uint32(aq) {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(w)+16)) = d
	U = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if U != 0 {
		x = d
		y = U
		w = x
		d = y
		goto o
	}
	V = g
	W = d
q:
	*(*int32)(unsafe.Add(b, uint32(W)+16)) = V
	X = *(*int32)(unsafe.Add(b, uint32(c)+144))
	*(*int32)(unsafe.Add(b, uint32(s))) = 0
	Y = r + 1
	if Y != 31 {
		q = X
		r = Y
		goto l
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+124))
	z = ar
	A = c + 128
	B = X
	h = z
	Z = A
	aa = B
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(h)+24))
	D = Z
	E = aa
	C = D
	e = E
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if uint32(as) < uint32(at) {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(C)+16)) = e
	ac = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if ac != 0 {
		D = e
		E = ac
		C = D
		e = E
		goto s
	}
	ad = h
	ae = e
u:
	*(*int32)(unsafe.Add(b, uint32(ae)+16)) = ad
	au = *(*int32)(unsafe.Add(b, uint32(c)+144))
	*(*int32)(unsafe.Add(b, uint32(c)+124)) = au
v:
	if O != 0 {
		j = O
		goto k
	}
	av = *(*int32)(unsafe.Add(b, uint32(c)))
	ag = av
	goto c
m:
	*(*int32)(unsafe.Add(b, uint32(s))) = q
	goto v
p:
	*(*int32)(unsafe.Add(b, uint32(w)+16)) = g
	T = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if T != 0 {
		t = T
		u = g
		v = d
		g = t
		R = u
		S = v
		goto n
	}
	V = d
	W = g
	goto q
t:
	*(*int32)(unsafe.Add(b, uint32(C)+16)) = h
	ab = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if ab != 0 {
		z = ab
		A = h
		B = e
		h = z
		Z = A
		aa = B
		goto r
	}
	ad = e
	ae = h
	goto u
e:
	l = G
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(K)+16)) = i
	aj = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if aj != 0 {
		H = aj
		I = i
		J = f
		i = H
		ah = I
		ai = J
		goto f
	}
	al = f
	am = i
	goto i
}
func Fn1777(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, L, N, O, P, Q, q, R, S, T, b, A, B, U, V, W int32
	var X, Y, Z, aa, e, ab, r, ac, s, k, C, ad, ae, f, af, D int32
	var ag, E, ah, ai, g, aj, ak, l, al, am, F, an, t, ao, G, H int32
	var u, ap, h, aq, ar, v, w, as, I, at, au, i, av, aw, ax, x int32
	var ay, az, aA, J, d, aB, aC, K, y, aD, n, o, p, aE, aF, aG int32
	var aH, aI, aJ, z, aK, aL, aM int32
	j = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	b = l0
	A = j
	B = j
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	e = j
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	s = A
	k = B
	C = j
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	f = s
k:
	af = m.G1
	if f != 0 {
		goto l
	}
	D = 1
m:
	if D != 0 {
		goto n
	}
	H = f
	u = k
o:
	ap = m.G1
	if ap != 0 {
		goto p
	}
	h = base.B2i32(u == 2)
q:
	aq = m.G1
	if h|aq == 0 {
		goto r
	}
	w = H
s:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	i = w
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	x = i
w:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	J = x
y:
	d = J
b:
	aB = m.G1
	if aB == 0 {
		goto z
	}
A:
	y = d
c:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b = R
	A = S
	B = T
	goto e
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = p
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	m.StepsLeft = c
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = aa
	goto g
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if r != 6 {
		s = 0
		k = r
		C = base.B2i32(uint32(r) < 2)
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c
	return ac
j:
	if C != 0 {
		y = s
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+232))
	f = base.B2i32(ae == 0)
	goto k
l:
	D = af
	goto m
n:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(e == E) != 0 {
		goto C
	}
	g = f
D:
	aj = m.G1
	if aj == 0 {
		goto E
	}
	l = k
F:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	t = l
H:
	ao = m.G1
	if ao == 0 {
		goto I
	}
	H = g
	u = t
	goto o
C:
	m.StepsLeft = c - 1
	ah = Fn1988(m, b, 2, -1)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		n = f
		o = k
		p = 0
		goto a
	}
	g = ah
	goto D
E:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	l = ak
	goto F
G:
	m.StepsLeft = c - 1
	am = Fn1770(m, b, l, 0)
	a = m.M
	c = m.StepsLeft
	F = 1
	an = m.G1
	if an == F {
		n = g
		o = l
		p = F
		goto a
	}
	t = am
	goto H
I:
	if g != 0 {
		goto J
	}
	G = t
K:
	d = G
	goto b
J:
	G = g
	goto K
p:
	h = u
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v != 0 {
		x = v
		goto w
	}
	w = v
	goto s
t:
	I = 0
	m.StepsLeft = c - 1
	at = Fn1770(m, b, I, I)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		n = w
		o = h
		p = 2
		goto a
	}
	i = at
	goto u
v:
	if h != 0 {
		d = i
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if aw != 0 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 1155
	ax = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 4
	m.StepsLeft = c
	return i
x:
	m.StepsLeft = c - 1
	az = Fn1968(m, b, 0)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		n = x
		o = h
		p = 3
		goto a
	}
	J = az
	goto y
z:
	switch d&255 - 10 {
	case 0, 3:
	default:
		y = d
		goto c
	}
	aC = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d != 0 {
		goto L
	}
	K = 1156
M:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = K
	goto A
L:
	K = 1155
	goto M
B:
	m.StepsLeft = c
	return y
}
func Fn1783(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, I, J, K, L, N, l, O, P, Q, b, t, u, R, S, T int32
	var U, V, W, X, f, Y, v, n, w, Z, x, y, d, aa, ab, ac int32
	var o, ad, ae, z, af, A, ag, e, ah, B, ai, C, aj, ak, al, am int32
	var g, an, ao, h, ap, aq, D, ar, p, as, at, au, av, aw, E, F int32
	var G, ax, ay, i, az, aA, j, aB, H, aC, aD, q, r, aE, aF, aG int32
	var aH, aI, aJ, s, aK, aL, aM int32
	_, _ = at, av
	k = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	b = l0
	t = k
	u = k
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	f = k
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	n = t
	w = u
h:
	Z = m.G1
	if n != 0 {
		goto i
	}
	x = 1
j:
	if x != 0 {
		goto k
	}
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = O
	t = Q
	u = P
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = r
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	m.StepsLeft = c
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+516))
	n = base.B2i32(v == 0)
	w = v
	goto h
i:
	x = Z
	goto j
k:
	y = n
	d = w
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = m.G1
	if aa == 0 {
		goto p
	}
	o = y
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	e = o
s:
	ah = m.G1
	if e != 0 {
		goto t
	}
	B = 1
u:
	if B != 0 {
		goto v
	}
w:
	al = m.G1
	if al == 0 {
		goto x
	}
	g = e
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	h = g
A:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	p = h
C:
	as = m.G1
	if as == 0 {
		goto D
	}
	F = p
E:
	G = F
F:
	ax = m.G1
	if ax == 0 {
		goto G
	}
	i = G
H:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	j = i
b:
	aB = m.G1
	if aB == 0 {
		goto K
	}
L:
	goto l
p:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+380))
	o = base.B2i32(uint32(ac) <= uint32(d))
	goto q
r:
	if o != 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(ae) <= uint32(d) {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(af)) {
		A = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		j = A
		goto b
	}
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+552))
	e = base.B2i32(ag == 0)
	goto s
N:
	z = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	j = z
	goto b
t:
	B = ah
	goto u
v:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(f == C) != 0 {
		goto O
	}
P:
	ak = m.G1
	if ak == 0 {
		j = e
		goto b
	}
	goto w
O:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		q = e
		r = 0
		goto a
	}
	goto P
x:
	am = *(*int32)(unsafe.Add(a, _consts[21]))
	g = base.B2i32(am == 0)
	goto y
z:
	if g != 0 {
		G = g
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
	h = ao
	goto A
B:
	m.StepsLeft = c - 1
	aq = m.T0[h].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	D = 1
	ar = m.G1
	if ar == D {
		q = h
		r = D
		goto a
	}
	p = aq
	goto C
D:
	at = 18699368
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = au - p
	av = 18699404
	aw = *(*int32)(unsafe.Add(a, _consts[24]))
	E = aw - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = E
	F = E
	goto E
G:
	ay = *(*int32)(unsafe.Add(a, _consts[25]))
	i = ay
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		q = i
		r = 2
		goto a
	}
	goto J
K:
	H = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if H != 0 {
		y = j
		d = H
		goto o
	}
	goto L
m:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 0
	goto n
}
func Fn1787(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, E, F, G, H, I, n, J, K, L, b, u, o, N, O, P int32
	var Q, R, S, T, e, U, V, p, W, v, w, q, X, x, Y, y int32
	var Z, z, d, f, aa, ab, ac, ad, ae, af, ag, ah, A, ai, aj, ak int32
	var al, g, am, an, h, ao, ap, aq, r, ar, as, at, au, av, B, C int32
	var D, aw, ax, s, ay, az, i, j, k, aA, aB, aC, aD, aE, aF, t int32
	var aG, aH, aI int32
	_, _ = as, au
	l = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	b = l0
	u = l
	o = l
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	e = l
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	p = u
i:
	W = m.G1
	if W|p == 0 {
		goto j
	}
	q = p
k:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(e == x) != 0 {
		goto l
	}
m:
	y = q
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	d = y
	f = o
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
r:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
c:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	g = d
w:
	am = m.G1
	if am == 0 {
		goto x
	}
	h = g
y:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	r = h
A:
	ar = m.G1
	if ar == 0 {
		goto B
	}
	C = r
C:
	D = C
D:
	aw = m.G1
	if aw == 0 {
		goto E
	}
	s = D
F:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
b:
	m.StepsLeft = c
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = J
	u = L
	o = K
	goto e
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = k
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	m.StepsLeft = c
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto g
h:
	if b == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	p = V & 144
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = base.B2i32(v == 0)
	if v == 0 {
		y = w
		goto n
	}
	q = w
	goto k
l:
	m.StepsLeft = c - 1
	Fn1789(m, b)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		i = q
		j = o
		k = 0
		goto a
	}
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = z
	f = base.B2i32(z == 0)
	goto p
q:
	if f != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ab) <= uint32(b) {
		goto H
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ac) <= uint32(b) {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(ae)) {
		af = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = af
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return
	}
H:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if ag == 0 {
		goto c
	}
	goto r
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return
s:
	m.StepsLeft = c - 1
	Fn1663(m, d, b)
	a = m.M
	c = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		i = d
		j = f
		k = A
		goto a
	}
	goto t
u:
	m.StepsLeft = c
	return
v:
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	g = base.B2i32(al == 0)
	goto w
x:
	if g != 0 {
		D = g
		goto D
	}
	an = *(*int32)(unsafe.Add(a, _consts[22]))
	h = an
	goto y
z:
	m.StepsLeft = c - 1
	ap = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		i = h
		j = f
		k = 2
		goto a
	}
	r = ap
	goto A
B:
	as = 18699368
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = at - r
	au = 18699404
	av = *(*int32)(unsafe.Add(a, _consts[24]))
	B = av - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = B
	C = B
	goto C
E:
	ax = *(*int32)(unsafe.Add(a, _consts[25]))
	s = ax
	goto F
G:
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		i = s
		j = f
		k = 3
		goto a
	}
	goto b
	goto b
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, B, C, D, E, F, e, G, H, I, J, K, f, g, h, s int32
	var t, L, N, O, P, Q, R, S, k, T, U, u, V, d, b, W int32
	var X, v, Y, Z, aa, w, ab, ac, x, ad, ae, af, ag, ah, l, ai int32
	var y, aj, z, ak, A, o, al, am, i, an, p, q, r, ao, ap, aq int32
	var ar, as, at, j, au, av, aw int32
	n = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	f = l0
	g = l1
	h = l2
	s = n
	t = n
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	k = n
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	d = s
	b = t
h:
	W = m.G1
	if W == 0 {
		goto i
	}
j:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(k == v) != 0 {
		goto k
	}
l:
	Z = m.G1
	if Z == 0 {
		z = g
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	l = g
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	z = l
m:
	ak = m.G1
	if ak == 0 {
		goto s
	}
	o = h
t:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	i = o
a:
	an = m.G1
	if an == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 20
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = G
	g = H
	h = I
	s = K
	t = J
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = r
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = c
	return 0
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = S
	goto f
g:
	U = m.G0
	u = U - 32
	m.G0 = u
	V = *(*int32)(unsafe.Add(a, uint32(f)+428))
	d = V
	b = u
	goto h
i:
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 167677
	*(*int32)(unsafe.Add(a, uint32(b))) = 16871545
	goto j
k:
	m.StepsLeft = c - 1
	Fn1658(m, 21, 16913046, b)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		p = g
		q = h
		r = 0
		goto b
	}
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	switch g - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 167699
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16871545
	l = b + 16
	goto p
A:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+17)) = uint8(ah)
	i = 0
	goto a
z:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(ae)+18)) = uint8(af)
	i = 0
	goto a
y:
	x = 0
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(ad)+18)) = uint8(x)
	i = x
	goto a
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 4
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(ac)
	i = 0
	goto a
q:
	m.StepsLeft = c - 1
	Fn1658(m, 21, 16913046, l)
	a = m.M
	c = m.StepsLeft
	y = 1
	aj = m.G1
	if aj == y {
		p = l
		q = h
		r = y
		goto b
	}
	goto r
s:
	A = 21
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = A
	o = A
	goto t
u:
	m.StepsLeft = c - 1
	Fn1732(m, f, 21)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		p = z
		q = o
		r = 2
		goto b
	}
	goto v
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return i
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, U, V, W, X, Y, d, Z, aa, ab, ac, ad, r, s, h, D int32
	var E, ae, af, ag, ah, ai, aj, ak, F, al, t, G, b, j, u, am int32
	var k, an, v, ao, ap, aq, w, l, ar, H, as, at, x, au, y, av int32
	var z, aw, ax, I, A, J, K, ay, az, L, n, aA, aB, aC, aD, aE int32
	var aF, aG, e, aH, aI, aJ int32
	var N, aK, aL, aM, f, O, P, Q, R, B, g, aN, o, C, S, i int64
	var aO, T, p int64
	q = 0
	N = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	r = l0
	s = l1
	h = l2
	f = l3
	D = q
	E = q
	O = N
	P = N
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	F = q
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	b = r
	j = D
	u = E
	B = O
	g = P
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	k = j
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	w = k
	l = u
	i = B
l:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(F == H) != 0 {
		goto m
	}
	x = l
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	T = i
p:
	y = w
	p = T
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	J = y
s:
	K = J
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	L = K
v:
	n = L
a:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 44
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aM = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = Z
	s = ad
	h = aa
	f = aK
	D = ab
	E = ac
	O = aL
	P = aM
	goto d
x:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = g
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 44
	m.StepsLeft = c
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = ak
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if G&4 == 0 {
		Q = *(*int64)(unsafe.Add(a, uint32(t)))
		R = base.I64_extend_i32_s(h) + f
		b = t
		j = base.B2i32(R <= Q)
		u = G
		B = Q
		g = R
		goto h
	}
	m.StepsLeft = c
	return 778
i:
	if j != 0 {
		K = j
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = base.B2i32(g <= aN)
	goto j
k:
	if k != 0 {
		y = k
		p = B
		goto q
	}
	v = 13
	if u&2 == 0 {
		n = v
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < ao {
		n = v
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if o < g {
		n = v
		goto a
	}
	C = g << 1
	ap = base.B2i32(C < o)
	if C < o {
		goto y
	}
	S = o
z:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = ap
	l = aq
	i = S
	goto l
y:
	S = C
	goto z
m:
	m.StepsLeft = c - 1
	as = Fn1672(m, l, i)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto x
	}
	x = as
	goto n
o:
	if x != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
		aO = *(*int64)(unsafe.Add(a, uint32(b)))
		T = aO
		goto p
	}
	m.StepsLeft = c
	return 3082
r:
	if f <= p {
		A = y
		goto b
	}
	z = base.I32_wrap_i64(f - p)
	aw = base.B2i32(z == 0)
	if z == 0 {
		A = aw
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = ax + base.I32_wrap_i64(p)
	base.MemoryFill(m, I, int32(0), z)
	A = I
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	J = A
	goto s
u:
	if h != 0 {
		goto A
	}
B:
	L = 0
	goto v
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, az+base.I32_wrap_i64(f), s, h)
	goto B
w:
	m.StepsLeft = c
	return n
}
func Fn2043(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b9, ca, cb, cc, cd, u, ce, cf, cg, ch, c, aU, aV, aW, ci int32
	var cj, ck, cl, cm, cn, co, V, cp, cq, aX, aY, l, A, n, cr, cs int32
	var ct, aZ, a0, a1, a2, a3, W, B, cu, a4, a5, cv, cw, C, cx, a6 int32
	var cy, cz, cA, cB, cC, a7, a8, D, X, cD, cE, a9, cF, E, cG, ba int32
	var Y, F, Z, bb, aa, bc, ab, ac, bd, G, be, bf, ad, ae, af, bg int32
	var bh, d, ag, H, h, o, bi, cH, ah, ai, p, i, I, cI, aj, f int32
	var J, cJ, ak, al, am, bj, bk, bl, bm, v, an, bn, cK, cL, bo, q int32
	var bp, K, ao, ap, aq, cM, cN, ar, bq, br, as, bs, at, L, au, bt int32
	var av, bu, aw, ax, bv, N, bw, bx, ay, az, aA, by, bz, e, aB, O int32
	var j, r, bA, cO, aC, aD, s, k, P, cP, aE, g, Q, cQ, aF, aG int32
	var aH, bB, bC, bD, bE, w, aI, bF, cR, cS, bG, t, bH, R, aJ, aK int32
	var aL, cT, cU, aM, bI, bJ, aN, bK, bL, bM, bN, cV, bO, x, cW, bP int32
	var bQ, bR, cX, cY, cZ, c0, c1, c2, y, c3, c4, c5 int32
	var c6, S, T, U, bS, aO, bT, aP, bU, aQ, bV, bW, bX, bY, bZ, aR int64
	var b0, aS, b1, aT, b2, b3, b4, b5, c7, b6, b7, b8 int64
	z = 0
	b9 = m.G1
	if b9 == 2 {
		goto t
	}
	c = l0
	aU = z
	aV = z
	aW = z
	S = 0
u:
	ci = m.G1
	if ci == 2 {
		goto v
	}
	V = z
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	l = aU
	A = aV
	n = aW
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	W = l
	B = A
	T = S
A:
	cu = m.G1
	a4 = 0
	if base.B2i32(cu == a4)|base.B2i32(V == a4) != 0 {
		goto B
	}
	C = W
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	a8 = C
E:
	D = a8
	X = B
	U = T
d:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(V == 1) != 0 {
		goto F
	}
	E = D
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	bM = E
	b6 = U
I:
	bN = bM
	b7 = b6
J:
	cV = m.G1
	if cV == 0 {
		goto K
	}
	bO = bN
L:
	x = bO
a:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c6 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = ce
	aU = ch
	aV = cf
	aW = cg
	S = c6
	goto u
e:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bR
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = b8
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	m.StepsLeft = b
	return 0
v:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	V = co
	goto w
x:
	cq = m.G0
	aX = cq - 16
	m.G0 = aX
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	l = aY
	A = base.B2i32(aY&1024 == 0)
	n = aX
	goto y
z:
	if A != 0 {
		D = l
		X = A
		U = S
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = cs + ct
	if aZ <= 0 {
		goto N
	}
	a2 = l
	a3 = aZ
O:
	W = a2
	B = a3
	T = 0
	goto A
N:
	a0 = 1
	a1 = base.B2i32(l&16 == 0)
	if l&16 == 0 {
		D = a1
		X = a0
		U = S
		goto d
	}
	a2 = a1
	a3 = a0
	goto O
B:
	a5 = 1
	m.StepsLeft = b - 1
	cv = Fn1726(m, c, B, a5)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == a5 {
		bP = W
		bQ = B
		b8 = T
		bR = 0
		goto e
	}
	C = cv
	goto C
D:
	if C != 0 {
		bN = C
		b7 = T
		goto J
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 != 0 {
		goto P
	}
Q:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA + cB
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a7 = cC & 63999
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a7)
	a8 = a7
	goto E
P:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, cy+cz, int32(0), a6)
	goto Q
F:
	m.StepsLeft = b - 1
	cE = Fn1837(m, c, c)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cF = m.G1
	if cF == a9 {
		bP = D
		bQ = X
		b8 = U
		bR = a9
		goto e
	}
	E = cE
	goto G
H:
	ba = E & 2
	if E <= 0 {
		goto R
	}
	at = 8
	if ba != 0 {
		x = at
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = n + 8
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bu = 0
	bZ = 0
	aw = 1
	if av == aw {
		goto S
	}
	ax = 3 - av
	bv = bt & -2
	if bv <= ax {
		az = ax
		aA = bu
		goto f
	}
	N = ax
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	bx = base.B2i32(bw != 0)
	if bw != 0 {
		az = N
		aA = bx
		goto f
	}
	ay = N + 2
	if ay < bv {
		N = ay
		goto T
	}
	az = ay
	aA = bx
f:
	by = 1
	bz = az ^ by
	e = 2
	aB = aA
	O = L + av&by
U:
	j = L + bz
	if uint32(j) <= uint32(O) {
		s = O
		k = aw
		goto g
	}
	r = O
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[26]))))
	if cO&1 != 0 {
		goto W
	}
	switch bA - 43 {
	case 0:
		goto X
	default:
		aD = r
	case 2:
		goto Y
	}
h:
	s = aD
	k = aw
g:
	if uint32(j) <= uint32(s) {
		g = s
		goto i
	}
	P = s
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cP != 48 {
		g = P
		goto i
	}
	aE = P + e
	if uint32(aE) < uint32(j) {
		P = aE
		goto Z
	}
	g = aE
i:
	if uint32(j) <= uint32(g) {
		goto aa
	}
	Q = 0
	aR = bZ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(Q+g))))
	aF = cQ - 48
	if uint32(aF) <= 9 {
		goto ac
	}
	aH = Q
	aS = aR
ad:
	bB = base.B2i32(uint32(aF) < 10)
	if 0 <= aS {
		bC = bB
		bD = aH
		aT = aS
		goto j
	}
	if k != 0 {
		goto ae
	}
	b1 = int64(-9223372036854775807 - 1)
af:
	bE = bB
	w = aH
	b3 = b1
ag:
	*(*int64)(unsafe.Add(a, uint32(au))) = b3
	if w != 0 {
		goto k
	}
	if s != g {
		goto k
	}
	t = -1
b:
	bH = e * 19
	if uint32(w) < uint32(bH) {
		aN = t
		goto l
	}
	if uint32(bH) < uint32(w) {
		goto ah
	}
	R = 0
	aJ = g
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[27]))))
	cT = base.B2i32(aK != aL)
	if cT == 0 {
		goto aj
	}
ak:
	if aK != aL {
		goto al
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(g+e*18))))
	aM = cU - 56
am:
	if aM < 0 {
		aN = t
		goto l
	}
	if k != 0 {
		goto an
	}
	b4 = int64(-9223372036854775807 - 1)
ao:
	*(*int64)(unsafe.Add(a, uint32(au))) = b4
	if k != 0 {
		goto ap
	}
	bI = t
aq:
	if aM != 0 {
		goto ar
	}
	bJ = bI
as:
	aN = bJ
l:
	bK = aN
at:
	if bK != 0 {
		x = at
		goto a
	}
	bL = at
au:
	c7 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	bM = bL
	b6 = c7
	goto I
R:
	Y = 8
	if ba != 0 {
		x = Y
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = n + 8
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bc = 0
	bS = 0
	ab = 1
	if aa == ab {
		goto av
	}
	ac = 3 - aa
	bd = bb & -2
	if bd <= ac {
		ae = ac
		af = bc
		goto m
	}
	G = ac
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F+G))))
	bf = base.B2i32(be != 0)
	if be != 0 {
		ae = G
		af = bf
		goto m
	}
	ad = G + 2
	if ad < bd {
		G = ad
		goto aw
	}
	ae = ad
	af = bf
m:
	bg = 1
	bh = ae ^ bg
	d = 2
	ag = af
	H = F + aa&bg
ax:
	h = F + bh
	if uint32(h) <= uint32(H) {
		p = H
		i = ab
		goto n
	}
	o = H
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[26]))))
	if cH&1 != 0 {
		goto az
	}
	switch bi - 43 {
	case 0:
		goto aA
	default:
		ai = o
	case 2:
		goto aB
	}
o:
	p = ai
	i = ab
n:
	if uint32(h) <= uint32(p) {
		f = p
		goto p
	}
	I = p
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cI != 48 {
		f = I
		goto p
	}
	aj = I + d
	if uint32(aj) < uint32(h) {
		I = aj
		goto aC
	}
	f = aj
p:
	if uint32(h) <= uint32(f) {
		goto aD
	}
	J = 0
	aO = bS
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(J+f))))
	ak = cJ - 48
	if uint32(ak) <= 9 {
		goto aF
	}
	am = J
	aP = aO
aG:
	bj = base.B2i32(uint32(ak) < 10)
	if 0 <= aP {
		bk = bj
		bl = am
		aQ = aP
		goto q
	}
	if i != 0 {
		goto aH
	}
	bU = int64(-9223372036854775807 - 1)
aI:
	bm = bj
	v = am
	bW = bU
aJ:
	*(*int64)(unsafe.Add(a, uint32(Z))) = bW
	if v != 0 {
		goto r
	}
	if p != f {
		goto r
	}
	q = -1
c:
	bp = d * 19
	if uint32(v) < uint32(bp) {
		as = q
		goto s
	}
	if uint32(bp) < uint32(v) {
		goto aK
	}
	K = 0
	ao = f
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[27]))))
	cM = base.B2i32(ap != aq)
	if cM == 0 {
		goto aM
	}
aN:
	if ap != aq {
		goto aO
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(f+d*18))))
	ar = cN - 56
aP:
	if ar < 0 {
		as = q
		goto s
	}
	if i != 0 {
		goto aQ
	}
	bX = int64(-9223372036854775807 - 1)
aR:
	*(*int64)(unsafe.Add(a, uint32(Z))) = bX
	if i != 0 {
		goto aS
	}
	bq = q
aT:
	if ar != 0 {
		goto aU
	}
	br = bq
aV:
	as = br
s:
	bs = as
aW:
	if bs <= 1 {
		bL = Y
		goto au
	}
	x = Y
	goto a
av:
	bh = bb
	d = 1
	ag = bc
	H = F
	goto ax
az:
	ah = o + d
	if uint32(ah) < uint32(h) {
		o = ah
		goto ay
	}
	ai = ah
	goto o
aA:
	ai = o + d
	goto o
aB:
	p = o + d
	i = 0
	goto n
q:
	if i != 0 {
		goto aX
	}
	bV = 0 - aQ
aY:
	bm = bk
	v = bl
	bW = bV
	goto aJ
aD:
	bk = 1
	bl = 0
	aQ = bS
	goto q
aF:
	bT = base.I64_extend_i32_u(ak) + aO*10
	al = J + d
	if uint32(f+al) < uint32(h) {
		J = al
		aO = bT
		goto aE
	}
	am = al
	aP = bT
	goto aG
aH:
	bU = 9223372036854775807
	goto aI
aX:
	bV = aQ
	goto aY
r:
	if bm|ag != 0 {
		q = ag
		goto c
	}
	an = v + f
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[26]))))
	if cL&bn == 0 {
		q = bn
		goto c
	}
	bo = an + d
	if uint32(bo) < uint32(h) {
		an = bo
		goto aZ
	}
	q = 0
	goto c
aK:
	if i != 0 {
		goto a0
	}
	bY = int64(-9223372036854775807 - 1)
a1:
	*(*int64)(unsafe.Add(a, uint32(Z))) = bY
	bs = 2
	goto aW
aM:
	if uint32(K) < 17 {
		K = K + 1
		ao = ao + d
		goto aL
	}
	goto aN
aO:
	ar = (base.I32_extend8_s(ap) - base.I32_extend8_s(aq)) * 10
	goto aP
aQ:
	bX = 9223372036854775807
	goto aR
aS:
	bq = 3
	goto aT
aU:
	br = 2
	goto aV
a0:
	bY = 9223372036854775807
	goto a1
S:
	bz = bt
	e = 1
	aB = bu
	O = L
	goto U
W:
	aC = r + e
	if uint32(aC) < uint32(j) {
		r = aC
		goto V
	}
	aD = aC
	goto h
X:
	aD = r + e
	goto h
Y:
	s = r + e
	k = 0
	goto g
j:
	if k != 0 {
		goto a2
	}
	b2 = 0 - aT
a3:
	bE = bC
	w = bD
	b3 = b2
	goto ag
aa:
	bC = 1
	bD = 0
	aT = bZ
	goto j
ac:
	b0 = base.I64_extend_i32_u(aF) + aR*10
	aG = Q + e
	if uint32(g+aG) < uint32(j) {
		Q = aG
		aR = b0
		goto ab
	}
	aH = aG
	aS = b0
	goto ad
ae:
	b1 = 9223372036854775807
	goto af
a2:
	b2 = aT
	goto a3
k:
	if bE|aB != 0 {
		t = aB
		goto b
	}
	aI = w + g
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[26]))))
	if cS&bF == 0 {
		t = bF
		goto b
	}
	bG = aI + e
	if uint32(bG) < uint32(j) {
		aI = bG
		goto a4
	}
	t = 0
	goto b
ah:
	if k != 0 {
		goto a5
	}
	b5 = int64(-9223372036854775807 - 1)
a6:
	*(*int64)(unsafe.Add(a, uint32(au))) = b5
	bK = 2
	goto at
aj:
	if uint32(R) < 17 {
		R = R + 1
		aJ = aJ + e
		goto ai
	}
	goto ak
al:
	aM = (base.I32_extend8_s(aK) - base.I32_extend8_s(aL)) * 10
	goto am
an:
	b4 = 9223372036854775807
	goto ao
ap:
	bI = 3
	goto aq
ar:
	bJ = 2
	goto as
a5:
	b5 = 9223372036854775807
	goto a6
K:
	*(*int64)(unsafe.Add(a, uint32(c))) = b7
	bO = 4
	goto L
M:
	m.G0 = n + 16
	m.StepsLeft = b
	return x
}
func Fn2248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, R, S, T, U, V, d, W, X, Y, Z, aa, ab, u, i, l int32
	var A, B, C, ac, ad, ae, af, ag, ah, ai, D, aj, v, ak, al, E int32
	var f, g, n, h, j, am, an, F, ao, w, x, ap, G, aq, ar, c int32
	var as, H, o, at, p, q, r, I, y, au, J, K, L, av, N, s int32
	var t, aw, O, P, ax, ay, az, aA, aB, aC, aD, aE, aF, e, aG, aH int32
	var aI int32
	var aJ, Q, z int64
	k = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	u = l0
	i = l1
	l = l2
	A = k
	B = k
	C = k
	Q = 0
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	D = k
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	f = i
	g = l
	n = A
	h = B
	j = C
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	w = u
	x = n
	z = Q
k:
	ap = m.G1
	G = 0
	if base.B2i32(ap == G)|base.B2i32(D == G) != 0 {
		goto l
	}
	c = x
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	N = f
o:
	s = N
	t = c
a:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	O = s
q:
	P = O
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
b:
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = W
	i = ab
	l = X
	A = Y
	B = Z
	C = aa
	Q = aJ
	goto e
t:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 32
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	D = ai
	goto g
h:
	if i == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	E = 1
	f = E
	g = al
	n = base.B2i32(v != E)
	h = v
	j = ak*48 + i - 40
	goto i
j:
	if n == 0 {
		goto u
	}
	if g != 0 {
		F = n
		goto c
	}
	s = f
	t = 0
	goto a
c:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	w = ao
	x = F
	z = base.I64_extend_i32_u(h) + 1
	goto k
u:
	an = base.B2i32(g == 0)
	if g == 0 {
		P = f
		goto r
	}
	F = an
	goto c
l:
	m.StepsLeft = b - 1
	aq = Fn1684(m, w, z)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto t
	}
	c = aq
	goto m
n:
	if c == 0 {
		goto v
	}
	if h != 0 {
		goto w
	}
x:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(H)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[26]))))
	if H <= at {
		s = o
		t = c
		goto a
	}
	if o == 91 {
		goto y
	}
	p = o
z:
	q = 1
	r = c
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q+c))))
	if p == I {
		goto B
	}
	J = q
	K = I
C:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(K)
	L = 1
	q = J + L
	r = r + L
	goto A
v:
	s = f
	t = 0
	goto a
w:
	base.MemoryCopy(m, c, g, h)
	goto x
y:
	p = 93
	goto z
D:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(av)
	N = y
	goto o
B:
	y = q + 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+y))))
	if p != au {
		goto D
	}
	J = y
	K = p
	goto C
p:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	O = 2
	goto q
s:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	az = P | ay
	*(*uint16)(unsafe.Add(a, uint32(j)+13)) = uint16(az)
	goto b
}
func Fn2302(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, I, J, K, L, N, g, O, P, Q, R, S, c, e, r, s int32
	var t, T, U, V, W, X, Y, Z, l, aa, ab, u, b, ac, v, n int32
	var h, ad, ae, w, x, y, af, z, A, o, j, B, ag, ah, C, ai int32
	var aj, ak, p, al, am, D, an, ao, E, q, ap, aq, ar, as, at, F int32
	var k, au, G, H, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	_ = am
	f = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	e = l1
	r = f
	s = f
	t = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	l = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	b = s
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	A = f
	o = r
	j = t
	B = f
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(l == C) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		k = 1
		goto a
	}
o:
	ak = m.G1
	if ak != 0 {
		goto p
	}
	p = b + 4
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao != 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E | o&134254608
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+248))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+248)) = ap - aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar | E&32784
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < as {
		k = 1
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+40))
	F = base.B2i32(0 < at)
u:
	k = F
a:
	au = m.G1
	if au == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = O
	e = P
	r = S
	s = Q
	t = R
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = H
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = d
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = Z
	goto f
g:
	ab = m.G0
	u = ab - 32
	m.G0 = u
	b = u
	goto h
i:
	v = 0
	if e == v {
		k = v
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n & -134254609
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+248))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	w = ad + ae
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if n&524288 != 0 {
		goto w
	}
	y = 1212
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(af)+140))
	A = base.B2i32(w <= z)
	o = n
	j = h
	B = z
	goto j
w:
	y = x
	goto x
k:
	if A != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	goto l
m:
	m.StepsLeft = d - 1
	Fn1725(m, j, 16970054, b)
	a = m.M
	d = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		G = j
		H = 0
		goto b
	}
	goto n
p:
	p = j
	goto q
r:
	m.StepsLeft = d - 1
	am = Fn1844(m, p, e)
	a = m.M
	d = m.StepsLeft
	D = 1
	an = m.G1
	if an == D {
		G = p
		H = D
		goto b
	}
	goto s
t:
	F = c
	goto u
v:
	m.G0 = b + 32
	m.StepsLeft = d
	return k
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, U, V, W, X, Y, b, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var h, i, r, j, A, B, C, D, E, ai, aj, ak, al, am, an, ao int32
	var s, ap, aq, F, G, H, ar, e, t, k, as, I, at, u, au, av int32
	var l, g, n, o, aw, J, ax, ay, az, K, aA, aB, p, aC, L, aD int32
	var aE, v, w, x, y, z, aF, N, aG, aH, aI, aJ, aK, aL, aM, q int32
	var aN, O, P, Q, R, S, T, aO, aP, aQ, aR, aS, aT, c, aU, aV int32
	var aW int32
	f = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	h = l0
	i = l1
	r = l2
	j = l3
	A = f
	B = f
	C = f
	D = f
	E = f
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	s = f
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	e = h
	t = B
	k = C
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	l = A
	g = t
	n = D
	o = E
k:
	aw = m.G1
	J = 0
	if base.B2i32(aw == J)|base.B2i32(s == J) != 0 {
		goto l
	}
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	v = l
	w = g
	x = k
	y = n
	z = o
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
a:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
b:
	m.StepsLeft = d
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 36
	Y = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = Z
	i = aa
	r = ab
	j = ac
	A = ah
	B = ad
	C = ae
	D = af
	E = ag
	goto e
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = T
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 36
	m.StepsLeft = d
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	s = ao
	goto g
h:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aq != 0 {
		goto b
	}
	F = 1
	if uint32(F) < uint32(i-F) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H)+83)))
	e = G
	t = ar
	k = H
	goto i
j:
	if t != 0 {
		goto a
	}
	I = j * 20
	at = *(*int32)(unsafe.Add(a, uint32(e)+104))
	u = I + at
	au = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	av = *(*int32)(unsafe.Add(a, uint32(u)+16))
	l = I
	g = u
	n = au
	o = av
	goto k
l:
	m.StepsLeft = d - 1
	Fn1862(m, k, n, o)
	a = m.M
	d = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		O = l
		P = g
		Q = k
		R = n
		S = o
		T = 0
		goto c
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	az = 191
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(az)
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+83)))
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+104))
	p = l + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p+20))))
	if aC != 192 {
		goto a
	}
	L = p + 36
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(p+21))))
	v = L
	w = K
	x = p
	y = aE
	z = aD
	goto o
p:
	m.StepsLeft = d - 1
	Fn1862(m, w, y, z)
	a = m.M
	d = m.StepsLeft
	N = 1
	aG = m.G1
	if aG == N {
		O = v
		P = w
		Q = x
		R = y
		S = z
		T = N
		goto c
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	aI = 191
	*(*uint16)(unsafe.Add(a, uint32(x+20))) = uint16(aI)
	goto a
s:
	if i != 2 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+83)))
	if aL == 0 {
		goto t
	}
	q = 18699784
u:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	aN = 76
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aN)
	goto b
t:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+104))
	q = aM + j*20
	goto u
}
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, b, d, w, F int32
	var G, af, ag, ah, ai, aj, ak, al, g, am, H, an, n, h, ao, I int32
	var ap, J, o, aq, ar, x, as, p, at, K, i, au, L, N, O, j int32
	var av, aw, P, ax, e, Q, R, ay, y, az, aA, z, aB, A, aC, aD int32
	var k, S, B, C, aE, T, aF, aG, aH, aI, D, aJ, aK, E, aL, aM int32
	var aN, q, r, s, t, u, aO, aP, aQ, aR, aS, aT, l, aU, aV, aW int32
	var U int64
	_ = aM
	v = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	b = l0
	d = l1
	w = l2
	F = v
	G = v
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	g = v
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	n = F
	h = G
h:
	ao = m.G1
	if h != 0 {
		goto i
	}
	I = 1
j:
	if I != 0 {
		goto k
	}
	p = n
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	L = p
	N = h
n:
	O = L
	j = N
o:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e = P
	Q = base.B2i32(P < ax)
q:
	if Q != 0 {
		goto r
	}
	R = 1
s:
	if R != 0 {
		goto t
	}
	A = d
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	S = e
w:
	B = A
	C = S
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	D = B
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	E = b
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
b:
	m.StepsLeft = c
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aa
	d = ae
	w = ab
	F = ac
	G = ad
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = c
	return
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = al
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	n = H
	h = base.B2i32(H < an)
	goto h
i:
	I = ao
	goto j
k:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(g == J) != 0 {
		goto F
	}
	x = n
G:
	as = m.G1
	if as == 0 {
		O = x
		j = h
		goto o
	}
	p = x
	goto l
F:
	o = 0
	m.StepsLeft = c - 1
	aq = Fn1858(m, b, 84, o, o, o)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		q = b
		r = d
		s = n
		t = h
		u = o
		goto a
	}
	x = aq
	goto G
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = K + p*20
	U = 0
	*(*int64)(unsafe.Add(a, uint32(i)+1)) = U
	au = 84
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(i)+9)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	L = i
	N = K
	goto n
p:
	e = O
	Q = j
	goto q
r:
	R = av
	goto s
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	z = d
I:
	aB = m.G1
	if aB == 0 {
		B = z
		C = e
		goto x
	}
	A = z
	goto u
H:
	y = 1
	m.StepsLeft = c - 1
	az = Fn1858(m, b, 85, d, y, 0)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == y {
		q = b
		r = d
		s = e
		t = j
		u = y
		goto a
	}
	z = az
	goto I
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aD + e*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = 85
	S = k
	goto w
y:
	T = 1
	m.StepsLeft = c - 1
	Fn2427(m, b, T)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == T {
		q = b
		r = B
		s = C
		t = j
		u = 2
		goto a
	}
	goto z
A:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+83)))
	D = aI
	goto B
C:
	if D != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	E = aK
	goto D
E:
	m.StepsLeft = c - 1
	aM = Fn1801(m, E, w, -1, 0)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		q = E
		r = D
		s = C
		t = j
		u = 3
		goto a
	}
	goto b
	goto b
}
func Fn2496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var d, j, e, t, f, u, P, v, w, x, y, c, z, Q, R, A int32
	var S, T, B, C, g, U, k, V, W, X, l, n, Y, Z, D, E int32
	var aa, F, ab, G, ac, o, p, H, q, h, I, J, ad, ae, r, K int32
	var L, i, af, s, ag int32
	var N, O int64
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if e != 0 {
		goto d
	}
	c = d
	z = d
e:
	if c < 2 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c-1))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[28]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[28]))))
	T = base.I32_rem_u_s(R*3^S<<2^c, int32(127))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[29]))))
	if B == 0 {
		goto b
	}
	C = B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = C & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	if c != U {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[31]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))))
	if A&223 != V {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if W != X&223 {
		goto a
	}
	if c == 2 {
		goto g
	}
	l = l2 + 2
	n = k + 17926194
	N = base.I64_extend_i32_u(c) - 2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y != Z&223 {
		goto a
	}
	D = 1
	O = N - 1
	if O != 0 {
		l = l + D
		n = n + D
		N = O
		goto h
	}
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
	F = aa
i:
	if z != 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	if F == 60 {
		o = j
		p = e
		H = d
		goto j
	}
c:
	ab = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(ab)
	G = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = j + G
	p = ac
	H = G
j:
	if p&255 != 0 {
		goto k
	}
	i = o
l:
	if H != 0 {
		goto m
	}
	s = i
n:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
d:
	t = e
	f = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t & 255
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[26]))))
	v = base.B2i32(u != 95) & base.B2i32(P&6 == 0)
	if v != 0 {
		goto p
	}
	w = f + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1+f))))
	if x != 0 {
		t = x
		f = w
		goto o
	}
	y = w
q:
	if 245 < uint32((e-58)&255) {
		goto c
	}
	c = y
	z = v
	goto e
p:
	y = f
	goto q
b:
	F = 60
	goto i
a:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))))
	if E != 0 {
		C = E
		goto f
	}
	goto b
k:
	q = l2
	h = o
	I = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(I)
	J = h + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad != 34 {
		goto s
	}
	ae = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+J))) = uint8(ae)
	r = h + 2
t:
	K = q + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L != 0 {
		q = K
		h = r
		I = L
		goto r
	}
	i = r
	goto l
s:
	r = J
	goto t
m:
	af = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+i))) = uint8(af)
	s = i + 1
	goto n
}
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, al, am, an, ao, ap, c, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, f, h, g, D, E, s, t, u, v, w, aA, aB, aC, aD, aE int32
	var aF, aG, x, aH, F, y, n, aI, aJ, aK, G, H, aL, aM, aN, aO int32
	var I, J, K, o, p, i, j, L, k, N, aP, O, aQ, q, l, aR int32
	var P, aS, aT, z, aU, A, Q, r, R, S, T, U, B, aV, aW, V int32
	var C, W, X, Y, Z, aa, ab, aX, ac, aY, ad, ae, af, ag, ah, ai int32
	var aj, ak, aZ, a0, a1, a2, a3, a4, d, a5, a6, a7 int32
	var a8, a9 int64
	e = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	f = l0
	h = l1
	g = l2
	D = e
	E = e
	s = e
	t = e
	u = e
	v = e
	w = e
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	x = e
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	y = D
	n = E
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	I = y
	J = n
	K = t
	o = v
	p = w
j:
	i = I
	j = J
	L = s
	k = K
	N = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP == 0 {
		goto l
	}
	q = L
	l = N
m:
	aR = m.G1
	P = 0
	if base.B2i32(aR == P)|base.B2i32(x == P) != 0 {
		goto n
	}
	z = q
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	S = i
	T = j
	U = z
	B = k
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	V = S
s:
	C = V
	W = T
	X = U
	Y = B
	Z = l
	aa = o
	ab = p
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(x == 1) != 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 40
	ap = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aq
	h = az
	g = ar
	D = as
	E = at
	s = av
	t = au
	u = aw
	v = ay
	w = ax
	goto d
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ak
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 40
	m.StepsLeft = b
	return
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = aG
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = int64(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	if int64(1)<<(uint(a8)%64)&-6148914691236517206 != 0 {
		goto a
	}
	y = F
	n = base.B2i32(h < 2)
	goto h
i:
	if n != 0 {
		C = y
		W = n
		X = s
		Y = t
		Z = u
		aa = v
		ab = w
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK != 0 {
		goto v
	}
	G = 0
w:
	H = 4
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(aM+aN*20-H)))
	I = g + H
	J = 1
	K = 0
	o = aO
	p = G
	goto j
v:
	G = -1
	goto w
l:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = int64(*(*uint16)(unsafe.Add(a, uint32(O)+16)))
	if int64(1)<<(uint(a9)%64)&-6148914691236517206 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k<<2+g)))
	q = O
	l = aQ
	goto m
n:
	m.StepsLeft = b - 1
	aS = Fn2046(m, l, q, o)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		ad = i
		ae = j
		af = q
		ag = k
		ah = l
		ai = o
		aj = p
		ak = 0
		goto b
	}
	z = aS
	goto o
p:
	if z^p < 0 {
		goto x
	}
	A = j
y:
	Q = i + 4
	r = j + 1
	R = base.B2i32(r != h)
	if r != h {
		i = Q
		j = r
		L = R
		k = A
		N = l
		goto k
	}
	S = Q
	T = r
	U = R
	B = A
	goto q
x:
	A = k
	goto y
r:
	aW = *(*int32)(unsafe.Add(a, uint32(g+B<<2)))
	V = aW
	goto s
u:
	m.StepsLeft = b - 1
	Fn1808(m, f, C)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aY = m.G1
	if aY == ac {
		ad = C
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = aa
		aj = ab
		ak = ac
		goto b
	}
	goto a
	goto a
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, N, O, P, Q, n, R, S, T, U, e, f, d, B, V int32
	var W, X, Y, Z, aa, ab, g, ac, ad, C, u, h, ae, D, af, ag int32
	var E, ah, ai, c, aj, ak, o, al, v, am, an, F, ao, ap, p, aq int32
	var ar, q, as, at, au, w, av, aw, G, ax, ay, H, I, J, K, x int32
	var az, aA, r, aB, aC, aD, y, z, A, aE, aF, aG, i, j, k, l int32
	var aH, aI, aJ, aK, aL, aM, s, aN, aO, aP int32
	_, _ = aw, ax
	t = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	e = l0
	f = l1
	d = l2
	B = t
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	g = t
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	u = t
	h = B
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	D = u
j:
	af = m.G1
	if af == 0 {
		goto k
	}
l:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(g == E) != 0 {
		goto m
	}
	c = f
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	o = e
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	F = o
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	p = F
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	q = p
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	w = q
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	I = w
	J = d
z:
	K = I
	x = J
A:
	az = m.G1
	if az == 0 {
		goto B
	}
	r = K
C:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	aD = m.G1
	if aD == 0 {
		goto b
	}
	y = r
	z = c
	A = x
F:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
b:
	aG = m.G1
	if aG == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = R
	f = S
	d = T
	B = U
	goto d
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	m.StepsLeft = b
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = ab
	goto f
g:
	ad = m.G0
	C = ad - 16
	m.G0 = C
	u = base.B2i32(f <= 0)
	h = C
	goto h
i:
	if u != 0 {
		goto b
	}
	D = f & 1
	goto j
k:
	if D != 0 {
		y = e
		z = f
		A = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16891005
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn1689(m, 16800807, h)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		i = e
		j = f
		k = d
		l = 0
		goto a
	}
	c = ah
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	o = ak
	goto p
q:
	v = 1
	m.StepsLeft = b - 1
	am = Fn1729(m, o, c, -1, v, -1)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == v {
		i = o
		j = c
		k = d
		l = v
		goto a
	}
	F = am
	goto r
s:
	if c == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	p = base.B2i32(ap == 0)
	goto t
u:
	if p != 0 {
		K = p
		x = d
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	q = ar
	goto v
w:
	m.StepsLeft = b - 1
	at = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		i = q
		j = c
		k = d
		l = 2
		goto a
	}
	w = at
	goto x
y:
	aw = 18699368
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = G - w
	ax = 18699404
	ay = *(*int32)(unsafe.Add(a, _consts[24]))
	H = ay - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = H
	I = H
	J = G
	goto z
B:
	aA = *(*int32)(unsafe.Add(a, _consts[25]))
	r = aA
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = r
		j = c
		k = x
		l = 3
		goto a
	}
	goto E
G:
	m.StepsLeft = b - 1
	Fn2734(m, y, z, A, 2)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = y
		j = z
		k = A
		l = 4
		goto a
	}
	goto b
H:
	m.G0 = h + 16
	goto I
}
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, h int32
	var d, u, i, v, D, E, w, ap, aq, ar, as, at, au, av, x, aw int32
	var ax, ay, n, az, o, aA, F, p, aB, y, g, G, H, I, J, z int32
	var K, L, N, A, O, P, aC, j, Q, aD, q, k, aE, R, aF, S int32
	var aG, aH, r, aI, B, aJ, T, s, aK, aL, U, aM, c, aN, V, W int32
	var X, Y, Z, aa, aO, aP, aQ, aR, aS, aT, f, aU, aV, aW int32
	var aX, C, t, aY, aZ, ab int64
	l = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	h = l0
	d = l1
	u = l2
	i = l3
	v = l4
	D = l
	E = l
	w = l
	C = 0
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	x = l
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	q = D
	k = E
j:
	aE = m.G1
	if k != 0 {
		goto k
	}
	R = 1
l:
	if R == 0 {
		B = k
		goto c
	}
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(x == S) != 0 {
		goto m
	}
	r = k
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	B = r
c:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	s = w
	t = C
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(x == 1) != 0 {
		goto r
	}
	c = q
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 40
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int64)(unsafe.Add(a, uint32(e)+28))
	an = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ah
	d = ao
	u = ai
	i = aj
	v = ak
	D = al
	E = am
	w = an
	C = aX
	goto f
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Z
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 40
	m.StepsLeft = b
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	x = av
	goto h
i:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 < ax {
		goto u
	}
	if d&3 == 0 {
		g = d
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay == 0 {
		goto v
	}
	n = d + 1
	if n&3 == 0 {
		g = n
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if az == 0 {
		j = n
		goto b
	}
	o = d + 2
	if o&3 == 0 {
		g = o
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aA == 0 {
		j = o
		goto b
	}
	F = 3
	p = d + F
	if p&F == 0 {
		g = p
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aB == 0 {
		j = p
		goto b
	}
	y = d + 4
	if y&3 != 0 {
		j = y
		goto b
	}
	g = y
a:
	G = g - 5
	H = g - 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	z = H + I
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = z
		goto w
	}
	N = J
	A = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC != 0 {
		N = P
		A = A + O
		goto x
	}
	j = P
b:
	Q = j - d
y:
	aD = *(*int32)(unsafe.Add(a, _consts[36]))
	q = Q
	k = aD
	goto j
u:
	m.StepsLeft = b
	return 1
v:
	Q = 0
	goto y
k:
	R = aE
	goto l
m:
	m.StepsLeft = b - 1
	aG = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		Y = k
		Z = w
		ab = C
		aa = 0
		goto d
	}
	r = aG
	goto n
o:
	if r == 0 {
		B = r
		goto c
	}
	m.StepsLeft = b
	return 7
p:
	T = q + 1
	s = T
	t = base.I64_extend_i32_u(T) + 48
	goto q
r:
	m.StepsLeft = b - 1
	aL = Fn1669(m, t)
	a = m.M
	b = m.StepsLeft
	U = 1
	aM = m.G1
	if aM == U {
		Y = B
		Z = s
		ab = t
		aa = U
		goto d
	}
	c = aL
	goto s
t:
	if c == 0 {
		goto z
	}
	V = base.I32_wrap_i64(t)
	if V != 0 {
		goto A
	}
B:
	W = c + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if s != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	X = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	if X == 0 {
		goto E
	}
F:
	aY = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1269
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1270
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1271
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b
	return 7
A:
	base.MemoryFill(m, c, int32(0), V)
	goto B
C:
	base.MemoryCopy(m, W, d, s)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c
	goto F
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ap, aq, ar, as, at, g, au, av, aw, ax, ay, n, h, o, P int32
	var Q, az, aA, aB, aC, aD, aE, aF, p, aG, aH, R, aI, z, b, S int32
	var aJ, aK, i, aL, T, aM, U, aN, aO, q, aP, V, W, aQ, A, r int32
	var aR, X, aS, aT, Y, B, f, aU, aV, Z, aW, aX, C, aY, D, aZ int32
	var a0, a1, a2, a3, s, a4, a5, a6, d, aa, ab, a7, a8, a9, ba, bb int32
	var bc, bd, t, be, ac, j, u, bf, ad, bg, ae, bh, bi, E, bj, F int32
	var bk, bl, af, bm, ag, e, bn, bo, bp, ah, bq, br, bs, bt, bu, ai int32
	var aj, bv, bw, bx, G, H, by, bz, bA, bB, bC, bD, v, bE, bF, bG int32
	var I, bH, J, bI, w, bJ, bK, ak, x, bL, al, am, bM, an, K, bN int32
	var L, N, O, bO, bP, bQ, bR, bS, bT, k, bU, bV, bW int32
	var bX, ao, bY, y int64
	l = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	n = l0
	h = l1
	o = l2
	P = l
	Q = l
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	p = l
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	z = P
	b = Q
	S = l
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	i = z
m:
	aL = m.G1
	if i != 0 {
		goto n
	}
	T = 1
o:
	if T != 0 {
		goto p
	}
	W = i
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	r = W
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	B = h
	f = r
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	C = B
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	J = f
A:
	bI = m.G1
	if bI == 0 {
		x = J
		goto B
	}
	w = J
a:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	ak = w
D:
	x = ak
B:
	bL = m.G1
	if x != 0 {
		goto E
	}
	al = 1
F:
	if al == 0 {
		K = x
		goto e
	}
	am = x
G:
	bM = m.G1
	if bM == 0 {
		goto H
	}
	an = am
I:
	K = an
e:
	bN = m.G1
	if bN == 0 {
		goto J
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
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = au
	h = ay
	o = av
	P = aw
	Q = ax
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = O
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = c
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	p = aF
	goto i
j:
	aH = m.G0
	R = aH - 112
	m.G0 = R
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	z = 0
	b = R
	S = aI
	goto k
l:
	if S != 0 {
		K = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	aK = *(*int32)(unsafe.Add(a, _consts[36]))
	i = aK
	goto m
n:
	T = aL
	goto o
p:
	aM = m.G1
	U = 0
	if base.B2i32(aM == U)|base.B2i32(p == U) != 0 {
		goto K
	}
	q = i
L:
	aP = m.G1
	if q != 0 {
		goto M
	}
	V = 1
N:
	if V == 0 {
		am = q
		goto G
	}
	W = q
	goto q
K:
	m.StepsLeft = c - 1
	aN = Fn1668(m)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		L = h
		N = i
		O = 0
		goto b
	}
	q = aN
	goto L
M:
	V = aP
	goto N
r:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	r = b + 8
	goto s
t:
	m.StepsLeft = c - 1
	Fn1673(m, r, h, o)
	a = m.M
	c = m.StepsLeft
	X = 1
	aS = m.G1
	if aS == X {
		L = h
		N = r
		O = X
		goto b
	}
	goto u
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = base.B2i32(Y == 0)
	f = Y
	goto w
x:
	if B != 0 {
		w = f
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aV))) = uint8(Z)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aW == Z {
		w = f
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if aX&4 != 0 {
		w = f
		goto a
	}
	C = b + 8
	goto y
z:
	D = 0
	aZ = m.G1
	if aZ == 2 {
		goto O
	}
	d = C
	aa = D
	ab = D
	ao = 0
P:
	a7 = m.G1
	if a7 == 2 {
		goto Q
	}
	t = D
R:
	be = m.G1
	if be == 0 {
		goto S
	}
	j = aa
	u = ab
	y = ao
T:
	bf = m.G1
	if u != 0 {
		goto U
	}
	ad = 1
V:
	if ad != 0 {
		goto W
	}
	F = j
X:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(t == 1) != 0 {
		goto Y
	}
	ag = F
Z:
	e = ag
aa:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto ab
	}
	if e != 0 {
		goto ac
	}
	bt = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = base.B2i32(bu == 0)
ad:
	if ai != 0 {
		goto ae
	}
	aj = 1
af:
	if aj != 0 {
		goto ag
	}
ah:
	bx = m.G1
	if bx == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		L = C
		N = f
		O = 2
		goto b
	}
	J = I
	goto A
O:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(s)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = a4
	aa = a6
	ab = a5
	ao = bX
	goto P
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = H
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = y
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	I = 0
	goto c
Q:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	t = bd
	goto R
S:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	j = ac
	u = base.B2i32(ac == 0)
	y = bY + 1
	goto T
U:
	ad = bf
	goto V
W:
	bg = m.G1
	ae = 0
	if base.B2i32(bg == ae)|base.B2i32(t == ae) != 0 {
		goto aj
	}
	E = j
ak:
	bj = m.G1
	if bj == 0 {
		e = E
		goto aa
	}
	F = E
	goto X
aj:
	m.StepsLeft = c - 1
	bh = Fn1684(m, j, y)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		G = j
		H = 0
		goto d
	}
	E = bh
	goto ak
Y:
	m.StepsLeft = c - 1
	bl = Fn1669(m, y)
	a = m.M
	c = m.StepsLeft
	af = 1
	bm = m.G1
	if bm == af {
		G = F
		H = af
		goto d
	}
	ag = bl
	goto Z
ab:
	ai = u
	goto ad
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = bp + 1
	if ah != 0 {
		goto al
	}
am:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bs = br | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	I = e
	goto c
al:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, e, bq, ah)
	goto am
ae:
	aj = bn
	goto af
ag:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 2) != 0 {
		goto an
	}
ao:
	goto ah
an:
	m.StepsLeft = c - 1
	Fn1680(m, d)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		G = e
		H = 2
		goto d
	}
	goto ao
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	I = e
	goto c
C:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = bK
	goto D
E:
	al = bL
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(n))) = 7
	an = 0
	goto I
J:
	m.G0 = b + 112
	m.StepsLeft = c
	return K
}
func Fn2878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, i, j, x int32
	var T, U, V, az, aA, aB, aC, aD, aE, aF, o, aG, aH, y, aI, z int32
	var b, aJ, aK, aL, p, k, A, aM, W, aN, X, aO, aP, B, aQ, Y int32
	var C, aR, D, q, aS, Z, aT, aU, aa, E, f, aV, aW, ab, aX, aY int32
	var F, aZ, G, a0, a1, a2, a3, a4, r, a5, a6, a7, d, ac, ad, a8 int32
	var a9, ba, bb, bc, bd, be, s, bf, ae, l, t, bg, af, bh, ag, bi int32
	var bj, H, bk, I, bl, bm, ah, bn, ai, e, bo, bp, bq, aj, br, bs int32
	var bt, bu, bv, ak, al, bw, bx, by, J, K, bz, bA, bB, bC, bD, bE int32
	var u, bF, bG, bH, L, bI, N, bJ, v, bK, bL, am, O, bM, bN, P int32
	var Q, R, S, bO, bP, bQ, bR, bS, bT, h, bU, bV, bW int32
	var bX, an, bY, w int64
	n = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	i = l0
	j = l1
	x = l2
	T = n
	U = n
	V = n
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	o = n
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	z = x
	b = T
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	p = z
	k = U
	A = V
n:
	aM = m.G1
	if k != 0 {
		goto o
	}
	W = 1
p:
	if W != 0 {
		goto q
	}
	C = k
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	q = p
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	E = j
	f = q
x:
	aV = m.G1
	if aV == 0 {
		goto y
	}
	F = E
z:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	N = f
B:
	bJ = m.G1
	if bJ == 0 {
		O = N
		goto e
	}
	v = N
a:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	am = v
D:
	O = am
e:
	bM = m.G1
	if bM == 0 {
		goto E
	}
f:
	bN = m.G1
	if bN == 0 {
		goto F
	}
G:
	m.StepsLeft = c
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = at
	j = ay
	x = au
	T = av
	U = aw
	V = ax
	goto h
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = S
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	m.StepsLeft = c
	return
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	o = aF
	goto j
k:
	aH = m.G0
	y = aH - 112
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = aI
	b = y
	goto l
m:
	if z != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, _consts[36]))
	p = 0
	k = aL
	A = aK
	goto n
o:
	W = aM
	goto p
q:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(o == X) != 0 {
		goto H
	}
	B = k
I:
	aQ = m.G1
	if B != 0 {
		goto J
	}
	Y = 1
K:
	if Y == 0 {
		O = p
		goto e
	}
	C = B
	goto r
H:
	m.StepsLeft = c - 1
	aO = Fn1668(m)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		P = j
		Q = p
		R = k
		S = 0
		goto b
	}
	B = aO
	goto I
J:
	Y = aQ
	goto K
s:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	q = b + 8
	goto t
u:
	m.StepsLeft = c - 1
	Fn1673(m, q, j, A)
	a = m.M
	c = m.StepsLeft
	Z = 1
	aT = m.G1
	if aT == Z {
		P = j
		Q = q
		R = C
		S = Z
		goto b
	}
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = base.B2i32(aa == 0)
	f = aa
	goto x
y:
	if E != 0 {
		v = f
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aW))) = uint8(ab)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aX == ab {
		v = f
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if aY&4 != 0 {
		v = f
		goto a
	}
	F = b + 8
	goto z
A:
	G = 0
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	d = F
	ac = G
	ad = G
	an = 0
M:
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	s = G
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	l = ac
	t = ad
	w = an
Q:
	bg = m.G1
	if t != 0 {
		goto R
	}
	af = 1
S:
	if af != 0 {
		goto T
	}
	I = l
U:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(s == 1) != 0 {
		goto V
	}
	ai = I
W:
	e = ai
X:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto Y
	}
	if e != 0 {
		goto Z
	}
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = base.B2i32(bv == 0)
aa:
	if ak != 0 {
		goto ab
	}
	al = 1
ac:
	if al != 0 {
		goto ad
	}
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		P = F
		Q = f
		R = C
		S = 2
		goto b
	}
	N = L
	goto B
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(r)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = a5
	ac = a7
	ad = a6
	an = bX
	goto M
d:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = K
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = w
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	L = 0
	goto c
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	s = be
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	l = ae
	t = base.B2i32(ae == 0)
	w = bY + 1
	goto Q
R:
	af = bg
	goto S
T:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(s == ag) != 0 {
		goto ag
	}
	H = l
ah:
	bk = m.G1
	if bk == 0 {
		e = H
		goto X
	}
	I = H
	goto U
ag:
	m.StepsLeft = c - 1
	bi = Fn1684(m, l, w)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		J = l
		K = 0
		goto d
	}
	H = bi
	goto ah
V:
	m.StepsLeft = c - 1
	bm = Fn1669(m, w)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bn = m.G1
	if bn == ah {
		J = I
		K = ah
		goto d
	}
	ai = bm
	goto W
Y:
	ak = t
	goto aa
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = bq + 1
	if aj != 0 {
		goto ai
	}
aj:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bt = bs | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	L = e
	goto c
ai:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, e, br, aj)
	goto aj
ab:
	al = bo
	goto ac
ad:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 2) != 0 {
		goto ak
	}
al:
	goto ae
ak:
	m.StepsLeft = c - 1
	Fn1680(m, d)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		J = e
		K = 2
		goto d
	}
	goto al
af:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	L = e
	goto c
C:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bL
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	goto f
F:
	m.G0 = b + 112
	goto G
}
func Fn2895(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, c, R, n int32
	var o, x, y, aH, aI, aJ, aK, aL, aM, aN, p, aO, aP, q, aQ, aR int32
	var S, r, g, h, aS, T, j, U, V, aT, W, aU, k, s, aV, X int32
	var z, aW, Y, Z, aX, aY, t, aZ, aa, ab, ac, ad, ae, A, B, a0 int32
	var af, C, a1, ag, a2, a3, ah, ai, aj, ak, al, a4, a5, D, a6, a7 int32
	var a8, am, a9, E, F, G, H, I, J, ba, bb, bc, bd, be, bf, e int32
	var bg, bh, bi int32
	var an, bj, bk, K, u, ao, L, ap, l, v, aq, ar, bl, as, i, w int64
	var at, N, O, au, av, P, Q int64
	f = 0
	an = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	c = l0
	R = f
	n = f
	o = f
	x = f
	y = f
	K = an
	u = an
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	p = f
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	q = R
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	r = q
	g = x
	h = y
	L = K
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	T = r
	ap = u
m:
	j = T
	U = n
	V = o
	l = L
	v = ap
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto o
	}
	k = U
	s = V
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	z = s
r:
	aW = m.G1
	Y = 0
	if base.B2i32(aW == Y)|base.B2i32(p == Y) != 0 {
		goto s
	}
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	as = l
v:
	t = z
	i = as
c:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	ac = j
	ad = k
	at = v
x:
	ae = ac
	A = ad
	B = t
	N = i
	O = at
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	C = ae
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto a
	}
	ah = C
	ai = A
	aj = B
	ak = g
	al = h
	au = N
	av = O
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	D = ah
F:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 40
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bk = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aB
	R = aG
	n = aC
	o = aD
	x = aE
	y = aF
	K = bj
	u = bk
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
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 40
	m.StepsLeft = b
	return 0
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	p = aN
	goto g
h:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	q = aP
	goto i
j:
	if q != 0 {
		ah = q
		ai = n
		aj = o
		ak = x
		al = y
		au = K
		av = u
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int64)(unsafe.Add(a, uint32(S)+32))
	r = base.B2i32(ao <= 0)
	g = aR
	h = S
	L = ao
	goto k
l:
	if r != 0 {
		ae = r
		A = n
		B = o
		N = L
		O = u
		goto y
	}
	T = h + 56
	ap = 0
	goto m
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	k = W
	s = aU
	goto p
q:
	if s != 0 {
		t = s
		i = l
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(k)))
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	X = base.B2i32(aq != ar)
	if aq != ar {
		t = X
		i = l
		goto c
	}
	z = X
	goto r
s:
	Z = 0
	m.StepsLeft = b - 1
	Fn2894(m, g, k, Z, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		E = j
		F = k
		G = z
		H = g
		I = h
		P = l
		Q = v
		J = Z
		goto b
	}
	goto t
u:
	bl = *(*int64)(unsafe.Add(a, uint32(h)+32))
	as = bl
	goto v
w:
	aa = j + 4
	w = v + 1
	ab = base.B2i32(w < i)
	if w < i {
		j = aa
		U = ab
		V = t
		l = i
		v = w
		goto n
	}
	ac = aa
	ad = ab
	at = w
	goto x
z:
	af = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if af != 0 {
		goto a
	}
	C = af
	goto A
B:
	m.StepsLeft = b - 1
	Fn2899(m, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a2 = m.G1
	if a2 == ag {
		E = C
		F = A
		G = B
		H = g
		I = h
		P = N
		Q = O
		J = ag
		goto b
	}
	goto C
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = a5
	goto F
G:
	m.StepsLeft = b - 1
	Fn2894(m, D, c, 0, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		E = D
		F = ai
		G = aj
		H = ak
		I = al
		P = au
		Q = av
		J = 2
		goto b
	}
	goto a
H:
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)+44))
	*(*int32)(unsafe.Add(a, uint32(am)+44)) = 0
	m.StepsLeft = b
	return a9
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, V, W, X, Y, Z, c, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var w, h, j, k, l, I, x, J, n, aj, ak, al, am, an, ao, ap int32
	var o, aq, K, L, e, y, ar, as, i, at, N, au, O, av, aw, p int32
	var ax, P, Q, ay, R, q, r, az, aA, aB, s, t, aC, aD, S, aE int32
	var z, aF, f, T, aG, aH, aI, aJ, aK, aL, A, u, B, C, aM, aN int32
	var aO, U, v, aP, aQ, D, E, F, G, H, aR, aS, aT, aU, aV, aW int32
	var d, aX, aY, aZ int32
	g = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	w = l0
	h = l1
	j = l2
	k = l3
	l = l4
	I = g
	x = g
	J = g
	n = g
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	o = g
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	e = w
	y = J
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	i = I
j:
	at = m.G1
	if i != 0 {
		goto k
	}
	N = 1
l:
	if N != 0 {
		goto m
	}
	Q = i
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	q = Q
	r = x
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	s = e
	t = q
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	z = t
t:
	aF = m.G1
	if aF == 0 {
		v = z
		goto a
	}
	f = s
	T = z
u:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	A = f
	u = T
	B = r
	C = n
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	U = u
y:
	v = U
a:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 36
	Z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = aa
	h = ai
	j = ab
	k = ac
	l = ad
	I = ae
	x = af
	J = ag
	n = ah
	goto d
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = H
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 36
	m.StepsLeft = b
	return 0
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	o = ap
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int64)(unsafe.Add(a, uint32(L)+100)) = 0
	e = L
	y = K
	goto h
i:
	if h != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(e)+76))
		i = as
		goto j
	}
	v = 0
	goto a
k:
	N = at
	goto l
m:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(o == O) != 0 {
		goto A
	}
	p = i
B:
	ax = m.G1
	if p != 0 {
		goto C
	}
	P = 1
D:
	if P == 0 {
		v = p
		goto a
	}
	Q = p
	goto n
A:
	m.StepsLeft = b - 1
	av = Fn2840(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		D = e
		E = i
		F = x
		G = n
		H = 0
		goto b
	}
	p = av
	goto B
C:
	P = ax
	goto D
o:
	R = *(*int32)(unsafe.Add(a, uint32(e)+84))
	q = R
	r = base.B2i32(R == 0)
	goto p
q:
	if r != 0 {
		f = e
		T = q
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+76))
	s = aB
	t = aA
	goto r
s:
	m.StepsLeft = b - 1
	aD = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, s, k, 8, h, j, l)
	a = m.M
	b = m.StepsLeft
	S = 1
	aE = m.G1
	if aE == S {
		D = s
		E = t
		F = r
		G = n
		H = S
		goto b
	}
	z = aD
	goto t
v:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+100))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	A = aL
	u = aH
	B = aI
	C = aJ
	goto w
x:
	m.StepsLeft = b - 1
	aN = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, u, k, 8, h, j, B, C, l)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		D = A
		E = u
		F = B
		G = C
		H = 2
		goto b
	}
	U = aN
	goto y
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int64)(unsafe.Add(a, uint32(aQ)+100)) = 0
	m.StepsLeft = b
	return v
}
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, W, X, Y, Z, aa, c, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var x, g, j, y, h, k, l, K, n, ak, al, am, an, ao, ap, aq int32
	var o, ar, L, z, e, A, as, at, p, au, N, av, O, aw, ax, q int32
	var ay, P, Q, az, R, r, i, aA, aB, aC, s, t, aD, aE, S, aF int32
	var B, aG, f, T, U, aH, aI, aJ, aK, aL, aM, C, D, u, E, aN int32
	var aO, aP, V, v, aQ, aR, F, G, H, I, J, aS, aT, aU, aV, aW int32
	var aX, d, aY, aZ, a0 int32
	w = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	x = l0
	g = l1
	j = l2
	y = l3
	h = l4
	k = l5
	l = l6
	K = w
	n = w
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	o = w
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	e = x
	A = K
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	p = y
j:
	au = m.G1
	if p != 0 {
		goto k
	}
	N = 1
l:
	if N != 0 {
		goto m
	}
	Q = h
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	r = p
	i = Q
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	s = e
	t = r
r:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	B = i
t:
	aG = m.G1
	if aG == 0 {
		v = B
		goto a
	}
	f = s
	T = t
	U = B
u:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	C = f
	D = T
	u = U
	E = n
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	V = u
y:
	v = V
a:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 36
	aa = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = ab
	g = aj
	j = ac
	y = ad
	h = ae
	k = af
	l = ag
	K = ah
	n = ai
	goto d
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 36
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
	o = aq
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+100)) = y
	e = z
	A = L
	goto h
i:
	if g != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(e)+76))
		p = at
		goto j
	}
	v = 0
	goto a
k:
	N = au
	goto l
m:
	av = m.G1
	O = 0
	if base.B2i32(av == O)|base.B2i32(o == O) != 0 {
		goto A
	}
	q = h
B:
	ay = m.G1
	if q != 0 {
		goto C
	}
	P = 1
D:
	if P == 0 {
		v = q
		goto a
	}
	Q = q
	goto n
A:
	m.StepsLeft = b - 1
	aw = Fn2840(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		F = e
		G = p
		H = h
		I = n
		J = 0
		goto b
	}
	q = aw
	goto B
C:
	P = ay
	goto D
o:
	R = *(*int32)(unsafe.Add(a, uint32(e)+84))
	r = base.B2i32(R == 0)
	i = R
	goto p
q:
	if r != 0 {
		f = e
		T = r
		U = i
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	s = aC
	t = aB
	goto r
s:
	m.StepsLeft = b - 1
	aE = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, s, k, 8, g, j, l)
	a = m.M
	b = m.StepsLeft
	S = 1
	aF = m.G1
	if aF == S {
		F = s
		G = t
		H = i
		I = n
		J = S
		goto b
	}
	B = aE
	goto t
v:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+100))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	C = aM
	D = aI
	u = aJ
	E = aK
	goto w
x:
	m.StepsLeft = b - 1
	aO = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, D, k, 8, g, j, u, E, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		F = C
		G = D
		H = u
		I = E
		J = 2
		goto b
	}
	V = aO
	goto y
z:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, uint32(aR)+100)) = 0
	m.StepsLeft = b
	return v
}
func Fn3090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, T, U, V, W, X, o, Y, Z, aa, ab, i, e, f, F, ac int32
	var ad, ae, af, ag, ah, ai, g, aj, p, ak, al, q, c, am, an, r int32
	var d, ao, ap, G, aq, ar, H, h, as, s, at, au, av, I, aw, J int32
	var t, ax, K, L, N, ay, x, O, P, u, y, az, aA, aB, z, aC int32
	var A, B, v, aD, aE, aF, C, aG, D, Q, R, aH, S, aI, aJ, j int32
	var k, l, n, aK, aL, aM, aN, aO, aP, w, aQ, aR, aS int32
	E = 0
	T = m.G1
	if T == 2 {
		goto b
	}
	i = l0
	e = l1
	f = l2
	F = E
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	g = E
e:
	aj = m.G1
	if aj != 0 {
		goto f
	}
	p = base.B2i32(uint32(i-3) <= 4294967293)
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	q = i
	c = p
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	r = q
	d = e
k:
	ao = m.G1
	if ao|r != 0 {
		goto l
	}
	h = c >> 1
m:
	as = m.G1
	if as != 0 {
		goto n
	}
	s = base.B2i32(d&1 == 0)
o:
	at = m.G1
	if s|at != 0 {
		goto p
	}
	t = d >> 1
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	u = h
	y = s
s:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	z = u
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	A = z
	B = t
	v = y
w:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
	C = A
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	D = C
	Q = B
	R = v
A:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 4) != 0 {
		goto B
	}
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = Y
	e = ab
	f = Z
	F = aa
	goto c
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = n
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	m.StepsLeft = b
	return 0
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto e
f:
	p = F
	goto g
h:
	if p != 0 {
		D = i
		Q = e
		R = p
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	q = base.B2i32(i != 2)
	c = al
	goto i
j:
	if q != 0 {
		A = q
		B = e
		v = c
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	r = base.B2i32(c&1 == 0)
	d = an
	goto k
l:
	ap = m.G1
	G = 0
	if base.B2i32(ap == G)|base.B2i32(g == G) != 0 {
		goto E
	}
	H = r
F:
	h = H
	goto m
E:
	m.StepsLeft = b - 1
	aq = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		j = r
		k = d
		l = c
		n = 0
		goto a
	}
	H = aq
	goto F
n:
	s = c
	goto o
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	J = d
H:
	t = J
	goto q
G:
	m.StepsLeft = b - 1
	av = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	aw = m.G1
	if aw == I {
		j = h
		k = d
		l = s
		n = I
		goto a
	}
	J = av
	goto H
r:
	K = 0
	L = base.B2i32(K <= h)
	if L == K {
		goto I
	}
	O = h
	P = L
J:
	u = O
	y = P
	goto s
I:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N&8192 != 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	x = ay
L:
	O = x + h
	P = x
	goto J
K:
	x = int32(uint32(N)>>15) & 127
	goto L
t:
	m.StepsLeft = b - 1
	aA = Fn3088(m, f, u, t)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		j = u
		k = t
		l = y
		n = 2
		goto a
	}
	z = aA
	goto u
v:
	m.StepsLeft = b
	return z
x:
	m.StepsLeft = b - 1
	aE = Fn3091(m, f, v)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		j = A
		k = B
		l = v
		n = 3
		goto a
	}
	C = aE
	goto y
z:
	m.StepsLeft = b
	return C
B:
	S = 1
	m.StepsLeft = b - 1
	Fn8601(m, D, S, 2)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == S {
		j = D
		k = Q
		l = R
		n = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3103(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, aK, i int32
	var v, O, w, P, x, y, z, aL, aM, aN, aO, aP, aQ, aR, A, aS int32
	var aT, B, Q, aU, C, R, aV, aW, k, l, aX, aY, D, S, aZ, T int32
	var a0, a1, n, U, V, W, a2, X, Y, o, E, a3, Z, p, a4, a5 int32
	var a6, a7, a8, g, a9, ba, bb, bc, bd, be, q, F, G, H, I, aa int32
	var bf, bg, bh, bi, bj, bk, bl, ab, bm, bn, J, bo, ac, bp, bq, ad int32
	var br, bs, bt, bu, bv, bw, bx, h, by, bz, bA, ae, bB, K, bC, e int32
	var af, ag, bD, ah, ai, aj, r, ak, L, N, j, al, s, bE, am, bF int32
	var bG, an, bH, t, bI, bJ, ao, bK, ap, bL, u, bM, aq, ar, as, at int32
	var au, av, aw, ax, bN, bO, bP, bQ, bR, bS, f, bT, bU, bV int32
	c = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	i = l0
	v = c
	O = c
	w = c
	P = c
	x = c
	y = c
	z = c
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	A = c
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	k = O
	l = P
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	o = v
	E = k
k:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(A == Z) != 0 {
		goto l
	}
	K = i
m:
	bC = m.G1
	if bC == 0 {
		u = K
		goto a
	}
	e = K
	af = o
	ag = E
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	aj = af
	r = ag
	ak = x
	L = y
	N = z
p:
	j = aj
	al = w
	s = ak
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	if bE == 0 {
		goto r
	}
	t = al
s:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(A == 1) != 0 {
		goto t
	}
	ap = t
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	u = e
a:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 32
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = aD
	v = aE
	O = aF
	w = aK
	P = aG
	x = aH
	y = aI
	z = aJ
	goto e
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ax
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aw
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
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
	A = aR
	goto g
h:
	aT = m.G0
	B = 16
	Q = aT - B
	m.G0 = Q
	aU = m.G0
	C = aU - B
	m.G0 = C
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = R
	aV = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aW = Fn8588(m, aV)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + B
	k = base.B2i32(aW != 0)
	l = Q
	goto i
j:
	if k != 0 {
		e = i
		af = v
		ag = k
		goto n
	}
	aY = m.G0
	D = aY - 16
	m.G0 = D
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = S
	aZ = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	T = Fn8605(m, aZ)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto x
	}
	n = 0
y:
	m.G0 = D + 16
	U = 0
	V = base.B2i32(n&1 == U)
	if V == U {
		goto z
	}
	m.StepsLeft = b - 1
	a2 = Fn7945(m, n)
	a = m.M
	b = m.StepsLeft
	X = V
	Y = a2
A:
	o = Y
	E = X
	goto k
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	n = a1
	goto y
z:
	W = n << 8
	X = W
	Y = W | 14
	goto A
l:
	p = 0
	a4 = m.G1
	if a4 == 2 {
		goto B
	}
	q = i
	F = o
	G = p
	H = p
	I = 1637
	aa = p
C:
	bf = m.G1
	if bf == 2 {
		goto D
	}
	ab = p
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	J = aa
G:
	bo = m.G1
	ac = 0
	if base.B2i32(bo == ac)|base.B2i32(ab == ac) != 0 {
		goto H
	}
	ad = q
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		aq = i
		ar = o
		as = E
		at = w
		au = x
		av = y
		aw = z
		ax = 0
		goto b
	}
	K = ae
	goto m
B:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	q = a9
	F = ba
	G = bb
	H = bc
	I = bd
	aa = be
	goto C
K:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	ae = 0
	goto c
D:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ab = bl
	goto E
F:
	m.StepsLeft = b - 1
	bn = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	J = bn
	goto G
H:
	m.StepsLeft = b - 1
	bp = Fn3843(m, q, F, G, H, I, J)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto K
	}
	ad = bp
	goto I
J:
	ae = ad
	goto c
o:
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ah
	ai = 0
	aj = ai
	r = e + 12
	ak = ai
	L = ah
	N = e + 20
	goto p
r:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am&8192 == 0 {
		goto L
	}
	if uint32(int32(uint32(am)>>15)&127) <= uint32(j) {
		u = e
		goto a
	}
	an = r
M:
	bH = *(*int32)(unsafe.Add(a, uint32(an+s)))
	t = bH
	goto s
L:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if bF <= j {
		u = e
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	an = bG
	goto M
t:
	m.StepsLeft = b - 1
	bJ = Fn8778(m, L, t)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bK = m.G1
	if bK == ao {
		aq = e
		ar = j
		as = r
		at = t
		au = s
		av = L
		aw = N
		ax = ao
		goto b
	}
	ap = bJ
	goto u
v:
	j = j + 1
	al = ap
	s = s + 4
	goto q
w:
	m.G0 = l + 16
	m.StepsLeft = b
	return u
}
func Fn3118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, C, D, i, W int32
	var X, aL, aM, aN, aO, aP, aQ, aR, d, aS, aT, s, Y, Z, aU, aV int32
	var e, E, t, u, aW, v, aX, aa, ab, c, aY, aZ, a0, a1, a2, j int32
	var a3, a4, a5, a6, a7, F, G, ac, ad, ae, a8, a9, ba, bb, bc, bd int32
	var be, H, bf, bg, af, I, J, bh, ag, ah, ai, aj, f, K, L, N int32
	var ak, bi, al, bj, O, am, w, P, Q, k, R, bk, an, ao, bl, bm int32
	var x, bn, y, bo, ap, bp, aq, bq, ar, as, br, bs, bt, bu, bv, bw int32
	var l, bx, by, bz, at, bA, g, bB, bC, au, bD, n, bE, S, av, bF int32
	var aw, bG, bH, ax, T, bI, bJ, z, bK, bL, bM, ay, U, bN, bO, A int32
	var bP, bQ, bR, az, aA, bS, bT, V, bU, bV, bW, o, p, q, bX, bY int32
	var bZ, b0, b1, b2, r, b3, b4, b5 int32
	B = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	C = l0
	D = l1
	i = l2
	W = B
	X = B
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	d = B
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	e = C
	E = D
	t = W
	u = X
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	v = t
m:
	aX = m.G1
	aa = 0
	if base.B2i32(aX == aa)|base.B2i32(d == aa) != 0 {
		goto n
	}
	g = v
o:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	n = e
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	ax = n
	T = g
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	z = ax
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
	ay = z
	U = T
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	A = ay
A:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	az = A
	aA = U
E:
	bS = m.G1
	if bS == 0 {
		goto F
	}
	V = az
G:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = aG
	D = aK
	i = aH
	W = aI
	X = aJ
	goto g
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = q
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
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
	d = aR
	goto i
j:
	aT = m.G0
	s = aT - 16
	m.G0 = s
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Y
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	e = Y
	E = Z
	t = aV
	u = s
	goto k
l:
	if t != 0 {
		ax = e
		T = t
		goto s
	}
	v = u + 8
	goto m
n:
	ab = 2
	c = 0
	aY = m.G1
	if aY == ab {
		goto K
	}
	F = ab
	G = v
	ac = c
	ad = c
	ae = c
L:
	a8 = m.G1
	if a8 == 2 {
		goto M
	}
	H = c
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	aj = c
	f = ac
	K = ad
	L = c
	N = ae
	ak = c
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	R = f
R:
	bk = m.G1
	an = 0
	if base.B2i32(bk == an)|base.B2i32(H == an) != 0 {
		goto S
	}
T:
	bm = m.G1
	if bm == 0 {
		goto U
	}
	x = R
V:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(H == 1) != 0 {
		goto W
	}
	aq = x
X:
	bq = m.G1
	if bq == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		o = e
		p = v
		q = 0
		goto a
	}
	g = at
	goto o
K:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	F = a3
	G = a4
	ac = a5
	ad = a7
	ae = a6
	goto L
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = as
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = K
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	at = 0
	goto c
M:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	H = be
	goto N
O:
	bg = m.G0
	af = 16
	I = bg - af
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	bh = *(*int32)(unsafe.Add(a, uint32(J+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(bh+af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = ah & 2147418113
	aj = base.B2i32(ai == 858980353)
	f = ag
	K = J
	L = ai
	N = I
	ak = ah
	goto P
Q:
	if aj != 0 {
		k = f
		goto b
	}
	if L == 1145307137 {
		k = f
		goto b
	}
	if ak&2 == 0 {
		goto Z
	}
	w = f
	P = L
aa:
	if P == 858980353 {
		k = w
		goto b
	}
	if P == 1145307137 {
		k = w
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w-4)))
	if Q != 0 {
		x = Q
		goto V
	}
	k = Q
b:
	R = k
	goto R
Z:
	al = f
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al-4)))
	O = bj & -4
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if am&2 == 0 {
		al = O
		goto ab
	}
	w = O
	P = am & 2147418113
	goto aa
S:
	ao = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, ao)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ar = R
		as = ao
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	y = 0
	m.StepsLeft = b - 1
	bo = Fn8776(m, K, x, F, G, y, y, y, y)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bp = m.G1
	if bp == ap {
		ar = x
		as = ap
		goto d
	}
	aq = bo
	goto X
Y:
	m.G0 = N + 16
	at = aq
	goto c
p:
	m.StepsLeft = b - 1
	bC = Fn3263(m, g, e, E)
	a = m.M
	b = m.StepsLeft
	au = 1
	bD = m.G1
	if bD == au {
		o = e
		p = g
		q = au
		goto a
	}
	n = bC
	goto q
r:
	S = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if S == 0 {
		goto e
	}
	if S&3 != 0 {
		goto e
	}
	av = 0
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if bF&2048 == av {
		aw = av
		goto ac
	}
e:
	aw = 6
ac:
	if aw != 0 {
		ay = n
		U = g
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	if bH != 0 {
		az = n
		aA = g
		goto E
	}
	m.G0 = u + 16
	m.StepsLeft = b
	return n
t:
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	z = bJ
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16899805, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = z
		p = T
		q = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bO = *(*int32)(unsafe.Add(a, _consts[37]))
	A = bO
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16787489, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		o = A
		p = U
		q = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	V = bT
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16899805, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		o = V
		p = aA
		q = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aF, aG, aH, aI, aJ, p, aK, aL, aM, aN, aO, d, c, y, X int32
	var Y, aP, aQ, aR, aS, aT, aU, aV, G, aW, H, q, aX, aY, z, aZ int32
	var g, Z, a0, h, f, k, a1, a2, aa, I, ab, a3, J, r, a4, ac int32
	var a5, a6, K, a7, ad, a8, a9, L, ae, ba, bb, N, O, P, af, bc int32
	var bd, ag, Q, ah, ai, aj, ak, R, be, bf, l, i, n, bg, A, bh int32
	var bi, bj, bk, bl, s, bm, bn, bo, bp, bq, o, B, al, am, an, br int32
	var bs, bt, bu, bv, bw, bx, S, by, bz, j, ao, t, C, D, bA, ap int32
	var bB, bC, u, bD, T, bE, U, E, bF, bG, aq, F, ar, bH, V, bI int32
	var bJ, W, bK, as, at, au, bL, av, aw, ax, bM, bN, bO, bP, bQ, bR int32
	var v, bS, bT, bU, ay, az, bV, aA, e, bW, aB, aC, aD, aE, bX, bY int32
	var bZ, b0, b1, b2, w, b3, b4, b5 int32
	x = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = l0
	c = l1
	y = x
	X = x
	Y = x
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	G = x
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	H = X
	q = Y
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	z = H
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	h = y
	f = z
	k = q
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	J = h
	r = k
r:
	a4 = m.G1
	ac = 0
	if base.B2i32(a4 == ac)|base.B2i32(G == ac) != 0 {
		goto s
	}
	K = J
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	ak = K
	R = r
v:
	be = m.G1
	if be == 0 {
		goto w
	}
x:
	l = ak
	i = f
	n = R
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(G == 1) != 0 {
		goto y
	}
	aA = i
z:
	e = aA
a:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aK
	c = aO
	y = aL
	X = aM
	Y = aN
	goto h
d:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aD
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	G = aV
	goto j
k:
	H = 6
	q = base.B2i32(d == c)
	goto l
m:
	if q != 0 {
		e = H
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	z = aY & 32
	goto n
o:
	if z != 0 {
		l = y
		i = z
		n = q
		goto b
	}
	g = 0
	if d == g {
		e = g
		goto a
	}
	if d&3 == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		h = base.B2i32(Z != a0)
		f = g
		k = Z
		goto p
	}
	if d&1 == 0 {
		e = g
		goto a
	}
	if c == 0 {
		e = g
		goto a
	}
	if c&3 == 0 {
		l = y
		i = g
		n = q
		goto b
	}
	e = g
	goto a
q:
	if h != 0 {
		ak = h
		R = k
		goto v
	}
	if c == 0 {
		l = h
		i = f
		n = k
		goto b
	}
	if c&3 != 0 {
		l = h
		i = f
		n = k
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 5 {
		l = h
		i = f
		n = k
		goto b
	}
	aa = 12
	I = *(*int32)(unsafe.Add(a, uint32(d+aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	a3 = base.B2i32(I != ab)
	if I != ab {
		e = f
		goto a
	}
	J = a3
	r = I
	goto r
s:
	m.StepsLeft = b - 1
	a5 = Fn7639(m, d, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		aB = J
		aC = f
		aD = r
		aE = 0
		goto d
	}
	K = a5
	goto t
u:
	if K == 0 {
		e = f
		goto a
	}
	ad = d + 16
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if a8&32 != 0 {
		goto B
	}
	L = ad
C:
	ae = c + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ba&32 != 0 {
		goto D
	}
	N = ae
E:
	if N == L {
		e = 6
		goto a
	}
	if r != 0 {
		goto F
	}
G:
	ai = 0
H:
	if ai != 0 {
		goto I
	}
	aj = 6
J:
	m.StepsLeft = b
	return aj
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	L = a9
	goto C
D:
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = bb
	goto E
F:
	O = L
	P = N
	af = r
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ag = bc - bd
	if ag != 0 {
		ai = ag
		goto H
	}
	Q = 1
	ah = af - Q
	if ah != 0 {
		O = O + Q
		P = P + Q
		af = ah
		goto K
	}
	goto G
I:
	aj = 0
	goto J
w:
	bf = *(*int32)(unsafe.Add(a, _consts[39]))
	if bf == R {
		e = f
		goto a
	}
	goto x
y:
	A = 0
	bh = m.G1
	if bh == 2 {
		goto L
	}
	o = d
	B = c
	al = A
	am = A
	an = A
M:
	br = m.G1
	if br == 2 {
		goto N
	}
	S = A
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	t = al
	C = am
	D = an
Q:
	bA = m.G1
	ap = 0
	if base.B2i32(bA == ap)|base.B2i32(S == ap) != 0 {
		goto R
	}
	u = C
S:
	bD = m.G1
	if bD != 0 {
		goto T
	}
	T = base.B2i32(u == 0)
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	ar = u
W:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(S == 1) != 0 {
		goto X
	}
	W = o
Y:
	bK = m.G1
	if bK != 0 {
		goto Z
	}
	if W&-3 != 0 {
		goto aa
	}
	as = 0
ab:
	at = as
ac:
	au = at
ad:
	bL = m.G1
	if bL == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	bV = m.G1
	if bV == az {
		aB = l
		aC = i
		aD = n
		aE = az
		goto d
	}
	aA = ay
	goto z
L:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bm
	B = bq
	al = bn
	am = bo
	an = bp
	goto M
f:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ax
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aw
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	ay = 0
	goto e
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto O
P:
	bz = m.G0
	j = bz - 32
	m.G0 = j
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 303130
	t = j
	C = ao
	D = j + 8
	goto Q
R:
	m.StepsLeft = b - 1
	bB = Fn8624(m, C, o, 140, D)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		av = C
		aw = D
		ax = 0
		goto f
	}
	u = bB
	goto S
T:
	T = D
	goto U
V:
	if T != 0 {
		F = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if U == 0 {
		F = U
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bF&15 != 1 {
		F = E
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if bG != 3406 {
		F = E
		goto c
	}
	if o == B {
		goto af
	}
	aq = 0
ag:
	au = aq
	goto ad
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = B
	ar = F
	goto W
af:
	aq = 6
	goto ag
X:
	V = 1
	m.StepsLeft = b - 1
	bI = Fn8625(m, o, 140, V, t)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == V {
		av = ar
		aw = T
		ax = V
		goto f
	}
	W = bI
	goto Y
Z:
	at = W
	goto ac
aa:
	as = 6
	goto ab
ae:
	m.G0 = t + 32
	ay = au
	goto e
A:
	m.StepsLeft = b
	return e
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, at, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, aE, aF, p int32
	var y, z, c, V, W, q, r, aG, aH, aI, aJ, aK, aL, aM, s, aN int32
	var aO, X, t, f, aP, Y, Z, aa, A, B, C, D, aQ, ab, E, aR int32
	var aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, a1, u, v, F, w, G int32
	var ac, a2, l, a3, a4, a5, a6, a7, a8, a9, H, ba, ad, I, bb, bc int32
	var d, bd, be, ae, n, bf, J, K, af, bg, L, ag, bh, ah, bi, bj int32
	var ai, aj, ak, al, bk, bl, bm, bn, bo, bp, j, bq, br, bs, am, bt int32
	var an, o, ao, bu, x, bv, bw, N, bx, by, ap, g, bz, aq, bA, bB int32
	var ar, as, O, P, Q, bC, bD, bE, R, S, T, U, bF, bG, bH, bI int32
	var bJ, bK, h, bL, bM, bN int32
	k = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	p = l0
	y = l1
	z = l2
	c = l3
	V = k
	W = k
	q = k
	r = k
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	s = k
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	t = V
	f = W
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	C = t
	D = q
n:
	aQ = m.G1
	ab = 0
	if base.B2i32(aQ == ab)|base.B2i32(s == ab) != 0 {
		goto o
	}
	an = C
p:
	o = an
	ao = D
q:
	bu = m.G1
	if bu != 0 {
		goto r
	}
	x = base.B2i32(o != 2)
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	ap = o
w:
	g = ap
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	O = g
	P = x
	Q = r
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(s == 2) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 32
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = ay
	y = aF
	z = az
	c = aA
	V = aB
	W = aC
	q = aD
	r = aE
	goto h
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = U
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = T
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 32
	m.StepsLeft = b
	return 0
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	s = aM
	goto j
k:
	aO = m.G0
	X = aO - 16
	m.G0 = X
	t = base.B2i32(c == 0)
	f = X
	goto l
m:
	if t != 0 {
		A = t
		B = q
		goto b
	}
	Y = c & 3
	if Y != 0 {
		A = Y
		B = q
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = base.B2i32(Z&31 == 7)
	if Z&31 == 7 {
		o = c
		ao = aa
		goto q
	}
	A = c
	B = aa
b:
	C = A
	D = B
	goto n
o:
	E = 0
	aR = m.G1
	if aR == 2 {
		goto D
	}
	u = c
	v = 7
	F = 16781400
	w = 3361
	G = E
	ac = E
E:
	a2 = m.G1
	if a2 != 0 {
		goto F
	}
	l = 2
G:
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	H = E
I:
	ba = m.G1
	ad = 0
	if base.B2i32(ba == ad)|base.B2i32(H == ad) != 0 {
		goto J
	}
	d = G
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
	L = v
	ag = l
M:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(H == 1) != 0 {
		goto N
	}
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		R = C
		S = D
		T = r
		U = 0
		goto a
	}
	an = am
	goto p
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = al
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aj
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	am = 0
	goto c
D:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	u = aW
	v = aX
	F = aY
	w = aZ
	G = a0
	ac = a1
	goto E
F:
	l = ac
	goto G
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	H = a9
	goto I
J:
	I = 0
	m.StepsLeft = b - 1
	bb = Fn8762(m, u, w, I, I)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ai = v
		aj = l
		ak = G
		al = I
		goto d
	}
	d = bb
	goto K
L:
	switch d - 2 {
	case 0, 8:
		af = l
		goto Q
	default:
	}
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	J = l
	K = be & 31
f:
	if K != v {
		goto R
	}
	af = d
Q:
	am = af
	goto c
R:
	m.StepsLeft = b - 1
	bg = Fn7947(m, w)
	a = m.M
	b = m.StepsLeft
	L = bg
	ag = J
	goto M
e:
	ae = 1
	n = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(n) <= 5)&(int32(base.Ui32(int32(43))>>(uint(n)%32))&ae) == 0 {
		J = n
		K = d&ae | 20
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[40])))
	J = n
	K = bf
	goto f
N:
	m.StepsLeft = b - 1
	Fn4040(m, u, F, L, d)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bi = m.G1
	if bi == ah {
		ai = L
		aj = ag
		ak = d
		al = ah
		goto d
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	x = ao
	goto s
t:
	if x != 0 {
		g = o
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto u
v:
	N = 1
	m.StepsLeft = b - 1
	bx = Fn3065(m, N, f)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == N {
		R = o
		S = x
		T = r
		U = N
		goto a
	}
	ap = bx
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aq&8192 != 0 {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ar = bA
	as = bB
T:
	O = base.B2i32(p == g)
	P = as
	Q = ar
	goto z
S:
	ar = g + 12
	as = int32(uint32(aq)>>15) & 127
	goto T
A:
	m.StepsLeft = b - 1
	Fn3129(m, p, y, z, Q, P, O)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		R = O
		S = P
		T = Q
		U = 2
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return c
}
func Fn3223(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, h, x, y, z, A, B, C, D, E, F, aq, ar, as, at, au int32
	var av, aw, q, ax, r, s, G, H, i, I, j, t, u, J, f, K int32
	var g, k, ay, l, az, aA, aB, L, N, O, aC, v, n, aD, P, aE int32
	var aF, w, aG, o, aH, p, aI, Q, aJ, R, aK, aL, S, T, U, V int32
	var aM, W, X, Y, Z, aa, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	c = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	h = l0
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	F = c
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	q = c
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	G = y
	H = A
	i = B
	I = C
	j = D
	t = E
	u = F
h:
	J = x
	f = G
	K = z
	g = H
	k = I
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto j
	}
	v = J
	n = K
k:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(q == P) != 0 {
		goto l
	}
	w = v
m:
	aG = m.G1
	if aG != 0 {
		goto n
	}
	o = base.B2i32(w&-3 == 0)
o:
	aH = m.G1
	if aH == 0 {
		goto p
	}
	p = o
q:
	aI = m.G1
	if p != 0 {
		goto r
	}
	Q = 1
s:
	if Q != 0 {
		goto t
	}
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	T = g
w:
	U = p
	V = T
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 40
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = ag
	x = ap
	y = ah
	z = ai
	A = aj
	B = ak
	C = al
	D = ao
	E = am
	F = an
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aa
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 40
	m.StepsLeft = b
	return 0
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	q = aw
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 0
	G = s
	H = s
	i = r
	I = s
	j = r + 12
	t = r + 20
	u = h + 8
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l&8192 == 0 {
		goto z
	}
	aB = base.B2i32(uint32(f) < uint32(int32(uint32(l)>>15)&127))
	if uint32(f) < uint32(int32(uint32(l)>>15)&127) {
		N = aB
		O = j
		goto b
	}
A:
	if f == g {
		goto B
	}
	L = i
C:
	m.StepsLeft = b
	return L
b:
	aC = *(*int32)(unsafe.Add(a, uint32(O+k)))
	v = N
	n = aC
	goto k
z:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az <= f {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	N = l
	O = aA
	goto b
B:
	L = 2
	goto C
l:
	m.StepsLeft = b - 1
	aE = Fn8777(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		Z = v
		aa = 0
		goto a
	}
	w = aE
	goto m
n:
	o = w
	goto o
p:
	if o != 0 {
		U = o
		V = g
		goto x
	}
	p = base.B2i32(f == g)
	goto q
r:
	Q = aI
	goto s
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	goto u
D:
	m.StepsLeft = b - 1
	Fn3075(m, i, g, n)
	a = m.M
	b = m.StepsLeft
	R = 1
	aK = m.G1
	if aK == R {
		Z = p
		aa = R
		goto a
	}
	goto E
v:
	S = g + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	T = S
	goto w
y:
	W = 4
	X = h + W
	Y = f + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	J = U
	f = Y
	K = X
	g = V
	k = k + W
	goto i
}
func Fn3225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, h, x, y, z, A, B, C, D, E, F, aq, ar, as, at, au int32
	var av, aw, q, ax, r, s, G, H, i, I, j, t, u, J, f, K int32
	var g, k, ay, l, az, aA, aB, L, N, O, aC, v, n, aD, P, aE int32
	var aF, w, aG, o, aH, p, aI, Q, aJ, R, aK, aL, S, T, U, V int32
	var aM, W, X, Y, Z, aa, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	c = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	h = l0
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	F = c
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	q = c
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	G = y
	H = A
	i = B
	I = C
	j = D
	t = E
	u = F
h:
	J = x
	f = G
	K = z
	g = H
	k = I
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto j
	}
	v = J
	n = K
k:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(q == P) != 0 {
		goto l
	}
	w = v
m:
	aG = m.G1
	if aG != 0 {
		goto n
	}
	o = w & -3
o:
	aH = m.G1
	if aH == 0 {
		goto p
	}
	p = o
q:
	aI = m.G1
	if p != 0 {
		goto r
	}
	Q = 1
s:
	if Q != 0 {
		goto t
	}
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	T = g
w:
	U = p
	V = T
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 40
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = ag
	x = ap
	y = ah
	z = ai
	A = aj
	B = ak
	C = al
	D = ao
	E = am
	F = an
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aa
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 40
	m.StepsLeft = b
	return 0
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	q = aw
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 0
	G = s
	H = s
	i = r
	I = s
	j = r + 12
	t = r + 20
	u = h + 8
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l&8192 == 0 {
		goto z
	}
	aB = base.B2i32(uint32(f) < uint32(int32(uint32(l)>>15)&127))
	if uint32(f) < uint32(int32(uint32(l)>>15)&127) {
		N = aB
		O = j
		goto b
	}
A:
	if f == g {
		goto B
	}
	L = i
C:
	m.StepsLeft = b
	return L
b:
	aC = *(*int32)(unsafe.Add(a, uint32(O+k)))
	v = N
	n = aC
	goto k
z:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az <= f {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	N = l
	O = aA
	goto b
B:
	L = 2
	goto C
l:
	m.StepsLeft = b - 1
	aE = Fn8777(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		Z = v
		aa = 0
		goto a
	}
	w = aE
	goto m
n:
	o = w
	goto o
p:
	if o != 0 {
		U = o
		V = g
		goto x
	}
	p = base.B2i32(f == g)
	goto q
r:
	Q = aI
	goto s
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	goto u
D:
	m.StepsLeft = b - 1
	Fn3075(m, i, g, n)
	a = m.M
	b = m.StepsLeft
	R = 1
	aK = m.G1
	if aK == R {
		Z = p
		aa = R
		goto a
	}
	goto E
v:
	S = g + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	T = S
	goto w
y:
	W = 4
	X = h + W
	Y = f + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	J = U
	f = Y
	K = X
	g = V
	k = k + W
	goto i
}
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, ax, ay, az, aA, C, aB, aC, aD, t, h, R, aE, aF, aG, aH int32
	var aI, aJ, aK, g, aL, S, aM, T, aN, aO, U, V, c, i, u, aP int32
	var aQ, W, aR, aS, X, d, aT, Y, v, aU, aV, D, aW, aX, aY, aZ int32
	var a0, E, a1, a2, a3, j, Z, aa, a4, a5, a6, a7, a8, a9, ba, ab int32
	var bb, ac, bc, w, x, bd, ad, F, be, bf, e, bg, G, ae, bh, af int32
	var ag, bi, bj, bk, bl, bm, bn, H, bo, bp, bq, ah, ai, br, aj, ak int32
	var k, bs, l, bt, al, y, bu, bv, bw, I, bx, n, z, by, J, bz int32
	var bA, bB, bC, bD, K, bE, bF, bG, o, am, an, bH, bI, bJ, bK, bL int32
	var bM, bN, ao, bO, ap, bP, A, B, bQ, aq, L, bR, bS, f, bT, N int32
	var ar, bU, as, at, bV, bW, bX, bY, bZ, b0, O, b1, b2, b3, au, b4 int32
	var P, b5, b6, b7, av, b8, p, q, r, s, b9, ca, cb, cc, cd, ce int32
	var Q, cf, cg, ch int32
	aw = m.G1
	if aw == 2 {
		goto d
	}
	t = l0
	h = l1
	R = l2
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	g = 0
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	c = t
	i = h
	u = R
i:
	aP = m.G1
	if aP|u == 0 {
		d = i >> 1
		goto j
	}
	aQ = m.G1
	W = 0
	if base.B2i32(aQ == W)|base.B2i32(g == W) != 0 {
		goto k
	}
	X = i
l:
	d = X
j:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	v = u
n:
	aU = m.G1
	if aU|v != 0 {
		goto o
	}
	ak = 1
	k = c<<(uint(ak)%32) | ak
p:
	bs = m.G1
	if bs != 0 {
		goto q
	}
	l = base.B2i32(1073741823 < uint32(d))
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	y = d
t:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	I = k
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	n = I
	z = y
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	P = z
z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	av = n
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	t = aB
	h = aC
	R = aD
	goto e
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = s
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = r
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	m.StepsLeft = b
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g = aK
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S&8192 != 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t+12)))
	T = aM
E:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aN&32 != 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+20)))
	U = aO
G:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	c = T
	i = V
	u = base.B2i32(V&1 == 0)
	goto i
D:
	T = int32(uint32(S)>>15) & 127
	goto E
F:
	U = h + 12
	goto G
k:
	m.StepsLeft = b - 1
	aR = Fn5901(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		p = c
		q = i
		r = u
		s = 0
		goto a
	}
	X = aR
	goto l
m:
	if d < 0 {
		goto H
	}
	if c <= 0 {
		goto I
	}
	v = base.B2i32(1073741823 < uint32(c))
	goto n
H:
	m.StepsLeft = b
	return 1
I:
	if d != 0 {
		goto J
	}
	Y = 3
K:
	m.StepsLeft = b
	return Y
J:
	Y = 1
	goto K
o:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 1) != 0 {
		goto L
	}
	aj = c
M:
	k = aj
	goto p
L:
	D = 0
	aW = m.G1
	if aW == 2 {
		goto N
	}
	j = c
	Z = D
	aa = D
O:
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	ab = D
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	w = Z
	x = aa
S:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(ab == ad) != 0 {
		goto T
	}
	e = w
U:
	bg = m.G1
	if bg == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = 1
	br = m.G1
	if br == ai {
		p = c
		q = d
		r = v
		s = ai
		goto a
	}
	aj = ah
	goto M
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	j = a1
	Z = a2
	aa = a3
	goto O
W:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	ah = 0
	goto b
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ab = ba
	goto Q
R:
	ac = j >> 31
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	w = bc
	x = ac ^ j - ac
	goto S
T:
	F = 1
	m.StepsLeft = b - 1
	be = Fn3252(m, w, F, F)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == F {
		goto W
	}
	e = be
	goto U
V:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G&16384 != 0 {
		goto X
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = x
	af = G
	ag = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ag
	if j < 0 {
		goto Z
	}
aa:
	ah = e
	goto b
X:
	ae = G&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	af = ae
	ag = x
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = af & -8193
	goto aa
q:
	l = v
	goto r
s:
	if l != 0 {
		n = k
		z = d
		goto x
	}
	al = 1
	y = d<<(uint(al)%32) | al
	goto t
u:
	m.StepsLeft = b - 1
	bv = Fn5950(m, k, y)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		p = k
		q = y
		r = l
		s = 2
		goto a
	}
	I = bv
	goto v
w:
	m.StepsLeft = b
	return I
y:
	J = 0
	bz = m.G1
	if bz == 2 {
		goto ab
	}
	o = z
	am = J
	an = J
ac:
	bH = m.G1
	if bH == 2 {
		goto ad
	}
	ao = J
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	A = am
	B = an
ag:
	bQ = m.G1
	aq = 0
	if base.B2i32(bQ == aq)|base.B2i32(ao == aq) != 0 {
		goto ah
	}
	f = A
ai:
	bT = m.G1
	if bT == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		p = n
		q = z
		r = l
		s = 3
		goto a
	}
	P = au
	goto z
ab:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	o = bE
	am = bF
	an = bG
	goto ac
ak:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = B
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	au = 0
	goto c
ad:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ao = bN
	goto ae
af:
	ap = o >> 31
	bP = *(*int32)(unsafe.Add(a, _consts[17]))
	A = bP
	B = ap ^ o - ap
	goto ag
ah:
	L = 1
	m.StepsLeft = b - 1
	bR = Fn3252(m, A, L, L)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == L {
		goto ak
	}
	f = bR
	goto ai
aj:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N&16384 != 0 {
		goto al
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = B
	as = N
	at = 1
am:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = at
	if o < 0 {
		goto an
	}
ao:
	au = f
	goto c
al:
	ar = N&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	as = ar
	at = B
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(f))) = as & -8193
	goto ao
A:
	m.StepsLeft = b - 1
	b6 = Fn5950(m, n, P)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		p = n
		q = P
		r = l
		s = 4
		goto a
	}
	av = b6
	goto B
C:
	m.StepsLeft = b
	return av
}
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var s, t, e, u, b, i, j, d, v, k, f, w, x, l, g, y int32
	var n, z, A, ab, B, o, C, ac, h, D, E, F, G, ad int32
	var ae, H, I, J, p, af, K, L, N, q, O, ag, P, Q, ah, R int64
	var S, T, U, V, r, ai, W, X, aj, Y, Z, aa int64
	_ = ab
	s = 0
	if l1 == s {
	} else {
		t = l1 << 2
		if t == 0 {
		} else {
			base.MemoryFill(m, l0, int32(0), t)
		}
	}
	if l3 == 0 {
	} else {
		e = l3 - 1
		if e != 0 {
			u = 2
			b = s
			i = l0
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				j = b << 2
				d = *(*int32)(unsafe.Add(a, uint32(l2+j)))
				if d == 0 {
					h = b + 1
				} else {
					v = l0 + b<<3
					ae = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
					H = base.I64_extend_i32_u(d)
					I = ae + H*H
					*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(I)
					k = 1
					f = b + k
					J = int64(uint64(I) >> 32)
					p = base.I64_extend_i32_u(d << (uint(k) % 32))
					if (e-b)&k != 0 {
						w = f << 2
						x = w + (l0 + j)
						af = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
						K = int64(*(*uint32)(unsafe.Add(a, uint32(w+l2))))
						L = J + af + K*p
						*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(L)
						if d < 0 {
							N = K
						} else {
							N = 0
						}
						q = int64(uint64(L)>>32) + N
						l = b + 2
					} else {
						q = J
						l = f
					}
					if b != l3-u {
						g = l << 2
						O = q
						y = l3 - l
						for {
							c--
							if c < 0 {
								c = base.StepsOut(m, c)
							}
							n = g + i
							ag = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
							z = g + l2
							P = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
							Q = O + ag + P*p
							*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(Q)
							A = n + 4
							ah = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
							ab = base.B2i32(d < 0)
							if d < 0 {
								R = P
							} else {
								R = 0
							}
							S = int64(*(*uint32)(unsafe.Add(a, uint32(z+4))))
							T = ah + (int64(uint64(Q)>>32) + R) + S*p
							*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(T)
							if d < 0 {
								U = S
							} else {
								U = 0
							}
							V = int64(uint64(T)>>32) + U
							B = y - 2
							if B != 0 {
								g = g + 8
								O = V
								y = B
								continue
							}
							break
							break
						}
						r = V
					} else {
						r = q
					}
					if r == 0 {
						h = f
					} else {
						o = j + (l0 + l3<<(uint(u)%32))
						ai = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
						W = r + ai
						*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(W)
						X = int64(uint64(W) >> 32)
						if X == 0 {
							h = f
						} else {
							C = o + 4
							ac = *(*int32)(unsafe.Add(a, uint32(C)))
							*(*int32)(unsafe.Add(a, uint32(C))) = ac + base.I32_wrap_i64(X)
							h = f
						}
					}
				}
				if e != h {
					b = b + 1
					i = i + 4
					continue
				}
				break
				break
			}
		} else {
		}
		D = *(*int32)(unsafe.Add(a, uint32(l2+e<<2)))
		if D == 0 {
		} else {
			E = l0 + e<<3
			aj = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
			Y = base.I64_extend_i32_u(D)
			Z = aj + Y*Y
			*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(Z)
			aa = int64(uint64(Z) >> 32)
			if aa == 0 {
			} else {
				F = 2
				G = l0 + e<<(uint(F)%32) + l3<<(uint(F)%32)
				ad = *(*int32)(unsafe.Add(a, uint32(G)))
				*(*int32)(unsafe.Add(a, uint32(G))) = ad + base.I32_wrap_i64(aa)
			}
		}
	}
	m.StepsLeft = c
	return
}
func Fn3267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, G, H, I, J, t, K, L, c, u, N, O, P, Q, R int32
	var S, T, v, U, w, V, g, W, X, n, h, o, p, Y, x, i int32
	var y, z, d, q, A, Z, aa, B, j, f, r, ab, ac, C, k, s int32
	var ad, D, ae, e, af, ag, ah, ai, aj, ak, al, E, am, an, ao int32
	l = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	u = l
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	v = l
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	w = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	k = c
	s = u
j:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(v == D) != 0 {
		goto k
	}
l:
	e = k
a:
	af = m.G1
	if af == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = K
	u = L
	goto d
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
	m.StepsLeft = b
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = T
	goto f
g:
	w = l
	goto h
i:
	if w != 0 {
		e = c
		goto a
	}
	if c&3 != 0 {
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&31 != 10 {
		e = c
		goto a
	}
	if g&16384 != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = W
	h = X
p:
	if h == 0 {
		goto q
	}
	o = h
	p = n + h<<2 - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y != 0 {
		goto s
	}
	x = o - 1
	if x != 0 {
		o = x
		p = p - 4
		goto r
	}
	m.StepsLeft = b
	return 1
o:
	n = c + 12
	h = int32(uint32(g)>>15) & 511
	goto p
q:
	m.StepsLeft = b
	return 1
s:
	if o != 1 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if g&8192 != 0 {
		goto t
	}
	if 1073741824 < uint32(i) {
		d = c
		goto b
	}
	z = 1
	d = z - i<<(uint(z)%32)
b:
	if d&1 != 0 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	A = q & 16384
	if A != 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = Z
	j = aa
v:
	if j == 0 {
		e = d
		goto a
	}
	f = j
	r = j<<2 + B - 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 1 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab == 0 {
		f = f - 1
		r = r - 4
		goto w
	}
x:
	if A == 0 {
		goto y
	}
	C = int32(uint32(q)>>15) & 511
z:
	if uint32(C) <= uint32(f) {
		e = d
		goto a
	}
	k = d
	s = f
	goto j
t:
	if 1073741823 < uint32(i) {
		d = c
		goto b
	}
	y = 1
	d = i<<(uint(y)%32) | y
	goto b
u:
	B = d + 12
	j = int32(uint32(q)>>15) & 511
	goto v
y:
	ac = *(*int32)(unsafe.Add(a, uint32(d+12)))
	C = ac
	goto z
k:
	m.StepsLeft = b - 1
	Fn3260(m, k, s)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto n
	}
	goto l
m:
	m.StepsLeft = b
	return e
}
func Fn3452(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, at, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, aE, b, D int32
	var U, k, l, V, f, aF, aG, aH, aI, aJ, aK, aL, q, aM, aN, W int32
	var aO, r, n, aP, E, X, F, aQ, Y, G, aR, aS, aT, aU, aV, Z int32
	var aW, aX, aa, ab, aY, aZ, a0, a1, a2, a3, a4, ac, a5, a6, ad, a7 int32
	var s, t, a8, a9, ae, u, ba, af, bb, bc, ag, H, bd, be, bf, bg int32
	var bh, bi, bj, ah, bk, bl, bm, ai, bn, d, bo, bp, bq, aj, br, i int32
	var v, bs, I, bt, w, o, p, bu, bv, ak, bw, x, bx, al, by, am int32
	var an, y, j, z, A, ao, bz, ap, B, J, K, L, C, bA, bB, aq int32
	var N, ar, as, bC, bD, bE, O, P, Q, R, S, T, bF, bG, bH, bI int32
	var bJ, bK, g, bL, bM, bN int32
	h = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	b = l0
	D = l1
	U = h
	k = h
	l = h
	V = h
	f = h
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	q = h
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	r = U
	n = V
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	F = r
n:
	aQ = m.G1
	Y = 0
	if base.B2i32(aQ == Y)|base.B2i32(q == Y) != 0 {
		goto o
	}
	d = F
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	i = k
	v = l
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	w = d
	o = v
	p = f
t:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	x = w
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	am = x
	an = i
x:
	y = am
	j = an
	z = o
	A = p
a:
	if j != 0 {
		goto y
	}
	ao = b + 16
z:
	bz = m.G1
	if bz != 0 {
		goto A
	}
	ap = ao
B:
	B = y
	J = j
	K = z
	L = A
	C = ap
c:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C+16)))
	N = aq
	ar = base.B2i32(aq == 0)
D:
	if ar != 0 {
		goto E
	}
	as = 1
F:
	if as != 0 {
		goto G
	}
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
J:
	m.StepsLeft = c
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 28
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ay
	D = aE
	U = az
	k = aA
	l = aC
	V = aB
	f = aD
	goto h
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = T
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = c
	return
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	q = aL
	goto j
k:
	aN = m.G0
	W = aN - 16
	m.G0 = W
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = base.B2i32(aO&1 == 0)
	n = W
	goto l
m:
	if r == 0 {
		goto K
	}
	X = r
L:
	B = X
	J = k
	K = l
	L = f
	C = b + 16
	goto c
M:
	F = E
	goto n
K:
	E = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if E != 0 {
		goto M
	}
	X = E
	goto L
o:
	G = 0
	aR = m.G1
	if aR == 2 {
		goto N
	}
	aa = G
	ab = G
O:
	aY = m.G1
	if aY == 2 {
		goto P
	}
	ac = G
Q:
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	s = aa
	t = ab
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	u = s
U:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(ac == af) != 0 {
		goto V
	}
	ag = u
W:
	H = ag
d:
	bd = m.G1
	if bd == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bn = m.G1
	if bn == 1 {
		O = b
		P = F
		Q = k
		R = l
		S = f
		T = 0
		goto b
	}
	d = ai
	goto p
N:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 8
	aV = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = aW
	ab = aX
	goto O
Y:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = t
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	ai = 0
	goto e
P:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ac = a4
	goto Q
R:
	a6 = m.G0
	ad = a6 - 16
	m.G0 = ad
	a7 = *(*int32)(unsafe.Add(a, _consts[41]))
	s = a7
	t = ad
	goto S
T:
	if s == 0 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a9 == 0 {
		H = s
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	u = ae
	goto U
Z:
	H = 18709248
	goto d
V:
	m.StepsLeft = c - 1
	bb = Fn8865(m, u)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto Y
	}
	ag = bb
	goto W
X:
	m.G0 = t + 16
	ai = H
	goto e
q:
	if d == 0 {
		goto f
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bp != 0 {
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bq == 0 {
		B = d
		J = k
		K = l
		L = f
		C = b + 16
		goto c
	}
f:
	aj = 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	i = aj
	v = base.B2i32(br&1 == aj)
	goto r
s:
	if v != 0 {
		y = d
		j = i
		z = v
		A = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if I == 0 {
		y = d
		j = i
		z = I
		A = f
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bt
	o = I
	p = n + 12
	goto t
u:
	m.StepsLeft = c - 1
	bv = Fn7464(m, o, w, p)
	a = m.M
	c = m.StepsLeft
	ak = 1
	bw = m.G1
	if bw == ak {
		O = b
		P = w
		Q = i
		R = o
		S = p
		T = ak
		goto b
	}
	x = bv
	goto v
w:
	al = base.B2i32(x == 0)
	if x == 0 {
		y = al
		j = i
		z = o
		A = p
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	am = al
	an = by
	goto x
y:
	ao = j
	goto z
A:
	ap = b
	goto B
C:
	N = C
	ar = B
	goto D
E:
	as = bA
	goto F
G:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(q == 2) != 0 {
		goto aa
	}
ab:
	goto H
aa:
	m.StepsLeft = c - 1
	Fn7978(m, N, 1829, D)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		O = N
		P = B
		Q = J
		R = K
		S = L
		T = 2
		goto b
	}
	goto ab
I:
	m.G0 = n + 16
	goto J
}
func Fn3482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ac, ad, ae, af, ag, o, ah, ai, aj, d, e, C, ak, al, am int32
	var an, ao, ap, aq, p, ar, D, q, as, E, at, au, av, aw, ax, f int32
	var ay, az, aA, aB, aC, i, r, j, s, t, aD, aE, aF, aG, aH, aI int32
	var aJ, u, aK, F, G, aL, aM, aN, aO, aP, aQ, aR, c, aS, aT, aU int32
	var aV, aW, aX, aY, H, aZ, I, a0, J, a1, K, a2, a3, v, a4, L int32
	var a5, a6, a7, a8, a9, ba, N, bb, bc, bd, be, bf, k, bg, w, bh int32
	var bi, x, l, bj, y, O, bk, P, Q, bl, bm, R, z, bn, A, bo int32
	var bp, S, bq, T, U, V, br, bs, bt, bu, bv, bw, g, bx, by, bz int32
	var W, bA, n, bB, bC, bD, X, bE, Y, bF, Z, aa, ab, bG, bH, bI int32
	var bJ, bK, bL, B, bM, bN, bO int32
	h = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	d = l0
	e = l1
	C = h
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	p = h
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	q = C
j:
	as = m.G1
	E = 0
	if base.B2i32(as == E)|base.B2i32(p == E) != 0 {
		goto k
	}
	n = q
l:
	bB = m.G1
	if base.B2i32(bB == 0)&base.B2i32(n == 2) != 0 {
		goto m
	}
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	Y = d
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ah
	e = aj
	C = ai
	goto f
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = aq
	goto h
i:
	D = base.B2i32(d != e)
	if D != 0 {
		q = D
		goto j
	}
	m.StepsLeft = b
	return 6
k:
	at = m.G1
	if at == 2 {
		goto q
	}
	i = e
	r = h
	j = 1843
	s = d
	t = e
r:
	aD = m.G1
	if aD == 2 {
		goto s
	}
	u = h
t:
	aK = m.G1
	F = 0
	if base.B2i32(aK == F)|base.B2i32(u == F) != 0 {
		goto u
	}
	w = i
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	z = r
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	S = j
z:
	bq = m.G1
	if bq == 0 {
		W = S
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		aa = q
		ab = 0
		goto b
	}
	n = W
	goto l
q:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = aC
	r = aA
	j = ay
	s = aB
	t = az
	goto r
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = V
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	W = 0
	goto c
s:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto t
u:
	G = 0
	aL = m.G1
	if aL == 2 {
		goto A
	}
	c = i
B:
	aS = m.G1
	if aS == 2 {
		goto C
	}
	H = G
D:
	aZ = m.G1
	if aZ != 0 {
		goto E
	}
	I = base.B2i32(c == 0)
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
H:
	a1 = m.G1
	K = 0
	if base.B2i32(a1 == K)|base.B2i32(H == K) != 0 {
		goto I
	}
	v = c
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
	L = v
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bg = m.G1
	if bg == 1 {
		T = i
		U = r
		V = 0
		goto d
	}
	w = k
	goto v
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c = aR
	goto B
N:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + N
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = c
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + N
	k = 0
	goto a
C:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	H = aY
	goto D
E:
	I = G
	goto F
G:
	if I|c&3 == 0 {
		L = c
		goto L
	}
	if !(0 <= c+1073741824) {
		goto H
	}
	J = 1
	k = c<<(uint(J)%32) | J
	goto a
I:
	m.StepsLeft = b - 1
	a2 = Fn3269(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto N
	}
	v = a2
	goto J
K:
	k = v
	goto a
M:
	k = L | 1
	goto a
w:
	bi = m.G0
	x = bi - 16
	m.G0 = x
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	y = bj
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	O = Fn8605(m, y)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto P
	}
Q:
	Q = y + 28
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(Q) < uint32(bl+bm<<2) {
		y = Q
		goto O
	}
	R = 0
R:
	m.G0 = x + 16
	z = R
	goto x
P:
	bk = *(*int32)(unsafe.Add(a, uint32(O+8)))
	P = *(*int32)(unsafe.Add(a, uint32(bk+32)))
	if P != 0 {
		R = P
		goto R
	}
	goto Q
y:
	A = 1
	m.StepsLeft = b - 1
	bo = Fn8127(m, j, s, w, t, A, z)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == A {
		T = w
		U = z
		V = A
		goto d
	}
	S = bo
	goto z
m:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	bD = Fn3263(m, n, d, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	bE = m.G1
	if bE == X {
		aa = n
		ab = X
		goto b
	}
	Y = bD
	goto o
p:
	if Y != 0 {
		goto S
	}
	Z = 6
T:
	m.StepsLeft = b
	return Z
S:
	Z = 0
	goto T
}
func Fn3542(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ap, aq, ar, as, at, v, au, av, aw, e, Q, R, ax, ay, az int32
	var aA, aB, aC, aD, w, aE, S, b, i, aF, x, aG, aH, y, aI, f int32
	var aJ, T, z, aK, aL, aM, aN, aO, j, aP, aQ, aR, aS, k, A, B int32
	var C, aT, aU, aV, aW, aX, aY, aZ, a0, U, V, a1, a2, W, a3, a4 int32
	var a5, a6, a7, a8, a9, l, ba, bb, bc, X, bd, n, be, Y, D, Z int32
	var bf, E, aa, o, p, bg, F, ab, d, G, ac, bh, ad, bi, bj, g int32
	var H, bk, I, bl, bm, bn, bo, bp, q, bq, br, bs, bt, r, J, K int32
	var L, bu, bv, bw, bx, by, bz, bA, bB, ae, af, bC, bD, ag, bE, bF int32
	var bG, bH, bI, bJ, bK, s, bL, bM, bN, ah, ai, bO, N, bP, aj, O int32
	var bQ, t, bR, ak, h, bS, al, am, an, ao, bT, bU, bV, bW, bX, bY int32
	var P, bZ, b0, b1 int32
	var b2, b3 float64
	u = 0
	ap = m.G1
	if ap == 2 {
		goto i
	}
	e = l0
	Q = u
	R = u
j:
	ax = m.G1
	if ax == 2 {
		goto k
	}
	w = u
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	b = Q
	i = R
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	x = i
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	f = x
r:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(w == T) != 0 {
		goto s
	}
	n = b
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	D = n
	Z = f
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	aa = D
x:
	o = aa
	p = Z
b:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	d = e
	G = o
	ac = p
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	g = G
	H = ac
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
	N = d
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	aj = N
	O = g
F:
	bQ = m.G1
	if bQ == 0 {
		goto G
	}
H:
	t = O
c:
	bR = m.G1
	if bR != 0 {
		goto I
	}
	ak = 3
J:
	h = ak
a:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = au
	Q = aw
	R = av
	goto j
d:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ao
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(P))) = al
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = an
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	m.StepsLeft = c
	return 0
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	w = aD
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(e+12)))
	b = S
	i = S & 1
	goto n
o:
	if i != 0 {
		o = b
		p = i
		goto b
	}
	x = base.B2i32(b == 0)
	goto p
q:
	if x != 0 {
		goto e
	}
	if b&2 != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	y = aH&31 - 4
	switch y {
	case 0:
		D = b
		Z = y
		goto v
	default:
	case 6, 11:
		o = b
		p = y
		goto b
	}
e:
	aI = *(*int32)(unsafe.Add(a, _consts[43]))
	f = aI
	goto r
s:
	z = 0
	aK = m.G1
	if aK == 2 {
		goto L
	}
	k = b
	A = f
	B = z
	C = z
M:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto N
	}
	U = z
O:
	if base.B2i32(aT == 0)|base.B2i32(U == 0) != 0 {
		goto P
	}
	W = k
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = m.G1
	if bd == 1 {
		al = e
		am = b
		an = f
		ao = 0
		goto d
	}
	n = X
	goto t
L:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = aP
	A = aQ
	B = aR
	C = aS
	goto M
S:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	X = 0
	goto f
N:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	U = a0
	goto O
P:
	V = 1
	m.StepsLeft = c - 1
	a1 = Fn8649(m, k, A, B, C, V)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == V {
		goto S
	}
	W = a1
	goto Q
R:
	X = W
	goto f
u:
	Y = base.B2i32(n&-3 == 0)
	if n&-3 == 0 {
		o = Y
		p = f
		goto b
	}
	t = Y
	goto c
w:
	b2 = *(*float64)(unsafe.Add(a, uint32(D+12)))
	E = base.F64_eq(base.F64_abs(b2), math.Float64frombits(uint64(0x7ff0000000000000)))
	if E != 0 {
		t = E
		goto c
	}
	aa = E
	goto x
y:
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ab = F & 1
	if ab != 0 {
		h = 2
		goto a
	}
	d = F
	G = base.B2i32(F == 0)
	ac = ab
	goto z
A:
	if G != 0 {
		goto g
	}
	if d&2 != 0 {
		goto g
	}
	ad = 2
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bi&31 - 4 {
	case 0:
		aj = d
		O = ad
		goto F
	default:
	case 6, 11:
		h = ad
		goto a
	}
g:
	bj = *(*int32)(unsafe.Add(a, _consts[43]))
	g = 2
	H = bj
	goto B
C:
	I = 0
	bl = m.G1
	if bl == 2 {
		goto T
	}
	r = d
	J = H
	K = I
	L = I
U:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto V
	}
	ae = I
W:
	if base.B2i32(bu == 0)|base.B2i32(ae == 0) != 0 {
		goto X
	}
	ag = r
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = 1
	bO = m.G1
	if bO == ai {
		al = d
		am = g
		an = H
		ao = ai
		goto d
	}
	N = ah
	goto D
T:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bq
	J = br
	K = bs
	L = bt
	goto U
aa:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	ah = 0
	goto h
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ae = bB
	goto W
X:
	af = 1
	m.StepsLeft = c - 1
	bC = Fn8649(m, r, J, K, L, af)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == af {
		goto aa
	}
	ag = bC
	goto Y
Z:
	ah = ag
	goto h
E:
	if N&-3 != 0 {
		t = g
		goto c
	}
	h = g
	goto a
G:
	b3 = *(*float64)(unsafe.Add(a, uint32(aj+12)))
	if base.F64_ne(base.F64_abs(b3), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		h = O
		goto a
	}
	goto H
I:
	ak = t
	goto J
K:
	m.StepsLeft = c
	return h
}
func Fn3558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, a1, a2, a3, a4, a5, z, a6, a7, a8, a9, d, p, at, h, ba int32
	var bb, bc, bd, be, bf, bg, e, bh, bi, V, c, bj, au, W, bk, bl int32
	var bm, bn, bo, X, bp, bq, br, A, av, Y, bs, bt, bu, bv, bw, bx int32
	var by, B, bz, bA, aw, q, bB, ax, bC, bD, r, bE, C, bF, D, bG int32
	var bH, bI, E, bJ, ay, bK, bL, F, bM, bN, bO, Z, bP, bQ, bR, aa int32
	var ab, ac, bS, bT, bU, bV, bW, bX, ad, bY, bZ, b0, b1, b2, f, b3 int32
	var ae, b4, b5, b6, b7, b8, af, b9, ca, cb, G, az, aA, cc, cd, ce int32
	var cf, cg, ch, ci, aB, cj, ck, ag, ah, ai, cl, aC, cm, cn, aD, co int32
	var cp, cq, cr, cs, ct, cu, aj, cv, cw, cx, aE, aF, cy, i, cz, j int32
	var cA, aG, cB, cC, s, cD, aH, ak, t, cE, H, cF, I, cG, cH, cI int32
	var cJ, cK, al, cL, cM, cN, u, aI, aJ, cO, cP, cQ, cR, cS, cT, cU int32
	var v, cV, cW, aK, aL, g, aM, w, cX, cY, cZ, aN, c0, c1, am, c2 int32
	var J, c3, x, c4, c5, aO, c6, K, c7, aP, c8, L, c9, da, db, an int32
	var dc, ao, dd, de, df, N, O, P, dg, dh, di, dj, dk, dl, ap, dm int32
	var dn, do, aQ, dp, Q, dq, y, dr, aR, ds, dt, R, du, aS, aT, aU int32
	var aV, aW, dv, dw, aX, aq, S, ar, dx, aY, aZ, a0, dy, dz, dA, as int32
	var dB, dC, dD, k, l, n, o, dE, dF, dG, dH, dI, dJ, T, dK, dL int32
	var dM int32
	U = 0
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	d = l0
	p = l1
	at = U
	h = U
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	e = U
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	c = at
o:
	bj = m.G1
	au = 0
	if base.B2i32(bj == au)|base.B2i32(e == au) != 0 {
		goto p
	}
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	f = p
s:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	i = d
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	j = h
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	s = i
y:
	cD = m.G1
	if cD == 0 {
		goto z
	}
	aH = s
	ak = f
	t = j
A:
	cE = m.G1
	if cE != 0 {
		goto B
	}
	H = c + 12
C:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	Q = H
E:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	y = c + 8
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	R = Q
I:
	du = m.G1
	if du == 0 {
		goto J
	}
	aT = R
K:
	aU = aT
	aV = y
	aW = t
L:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	aX = aV
N:
	aq = aU
	S = aX
	ar = aW
d:
	dx = m.G1
	if dx == 0 {
		goto O
	}
	aY = aq
	aZ = S
	a0 = ar
P:
	dy = m.G1
	if dy == 0 {
		goto Q
	}
	as = aY
R:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	dD = m.G1
	if dD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = a6
	p = a9
	at = a7
	h = a8
	goto k
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = o
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = n
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	m.StepsLeft = b
	return 0
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = bg
	goto m
n:
	bi = m.G0
	V = bi - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d
	c = V
	goto o
p:
	W = 0
	bk = m.G1
	if bk == 2 {
		goto V
	}
	A = d
	av = W
	Y = W
W:
	bs = m.G1
	if bs == 2 {
		goto X
	}
	B = W
Y:
	bz = m.G1
	if bz == 0 {
		goto Z
	}
	q = av
aa:
	bB = m.G1
	ax = 0
	if base.B2i32(bB == ax)|base.B2i32(B == ax) != 0 {
		goto ab
	}
	r = A
ac:
	bE = m.G1
	if bE != 0 {
		goto ad
	}
	C = base.B2i32(r == -1)
ae:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	E = r
ag:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(B == 1) != 0 {
		goto ah
	}
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
	F = E
e:
	bM = m.G1
	if bM == 0 {
		goto ak
	}
	Z = F
al:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(B == 2) != 0 {
		goto am
	}
an:
	bR = m.G1
	if bR == 0 {
		goto ao
	}
f:
	b1 = m.G1
	if b1 == 1 {
		k = d
		l = p
		n = h
		o = 0
		goto a
	}
	goto q
V:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)+8))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	A = bp
	av = br
	Y = bq
	goto W
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ac
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	goto f
X:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	B = by
	goto Y
Z:
	bA = m.G0
	aw = bA - 16
	m.G0 = aw
	q = aw
	goto aa
ab:
	m.StepsLeft = b - 1
	bC = Fn3568(m, A)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aa = A
		ab = Y
		ac = 0
		goto c
	}
	r = bC
	goto ac
ad:
	C = Y
	goto ae
af:
	if C != 0 {
		bI = *(*int32)(unsafe.Add(a, _consts[44]))
		E = bI
		goto ag
	}
	if 3 <= uint32(r) {
		goto ap
	}
aq:
	m.G0 = q + 16
	goto f
ap:
	m.StepsLeft = b - 1
	D = Fn3575(m, r)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if bG != 1 {
		F = D
		goto e
	}
	m.StepsLeft = b - 1
	bH = Fn3565(m, D)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		F = D
		goto e
	}
	goto aq
ah:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bK = m.G1
	if bK == ay {
		aa = E
		ab = C
		ac = ay
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[45]))
	Z = bO
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16816984, q)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aa = Z
		ab = C
		ac = 2
		goto c
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if p != 0 {
		aH = d
		ak = p
		t = h
		goto A
	}
	f = 2
	goto s
t:
	ae = 0
	b4 = m.G1
	if b4 == 2 {
		goto ar
	}
	G = d
	az = ae
	aA = ae
as:
	cc = m.G1
	if cc == 2 {
		goto at
	}
	aB = ae
au:
	cj = m.G1
	if cj == 0 {
		goto av
	}
	ah = az
	ai = aA
aw:
	cl = m.G1
	aC = 0
	if base.B2i32(cl == aC)|base.B2i32(aB == aC) != 0 {
		goto ax
	}
	aD = G
ay:
	co = m.G1
	if co == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = 1
	cy = m.G1
	if cy == aF {
		k = d
		l = f
		n = h
		o = aF
		goto a
	}
	i = aE
	goto u
ar:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 12
	b8 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	ca = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(af)+8))
	G = b9
	az = cb
	aA = ca
	goto as
aA:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aE = 0
	goto g
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aB = ci
	goto au
av:
	ck = m.G0
	ag = ck - 16
	m.G0 = ag
	ah = ag + 12
	ai = ag
	goto aw
ax:
	m.StepsLeft = b - 1
	cm = Fn7614(m, G, ah)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aA
	}
	aD = cm
	goto ay
az:
	m.G0 = ai + 16
	aE = aD
	goto g
v:
	if i == 0 {
		aq = i
		S = f
		ar = h
		goto d
	}
	j = c + 8
	goto w
x:
	aG = 1
	m.StepsLeft = b - 1
	cB = Fn3557(m, i, aG, j)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aG {
		k = i
		l = f
		n = j
		o = 2
		goto a
	}
	s = cB
	goto y
z:
	if s != 0 {
		aU = s
		aV = f
		aW = j
		goto L
	}
	aq = s
	S = f
	ar = j
	goto d
B:
	H = aH
	goto C
D:
	I = 0
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	u = H
	aI = I
	aJ = I
aC:
	cO = m.G1
	if cO == 2 {
		goto aD
	}
	v = I
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	g = aI
	aM = I
	w = aJ
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
aI:
	cZ = m.G1
	aN = 0
	if base.B2i32(cZ == aN)|base.B2i32(v == aN) != 0 {
		goto aJ
	}
	am = g
aK:
	c2 = m.G1
	if c2 == 0 {
		goto aL
	}
aM:
	J = am
aN:
	c3 = m.G1
	if c3 != 0 {
		goto aO
	}
	x = w + 12
aP:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(v == 1) != 0 {
		goto aQ
	}
	K = J
aR:
	c7 = m.G1
	if c7 == 0 {
		goto aS
	}
	L = K
aT:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(v == 2) != 0 {
		goto aU
	}
aV:
	db = m.G1
	if db == 0 {
		goto aW
	}
	an = L
aX:
	dc = m.G1
	if dc == 0 {
		goto aY
	}
	ao = an
aZ:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(v == 3) != 0 {
		goto a0
	}
a1:
	df = m.G1
	if df == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dp = m.G1
	if dp == 1 {
		k = H
		l = ak
		n = t
		o = 3
		goto a
	}
	Q = aQ
	goto E
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	cM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(al)+8))
	u = cL
	aI = cM
	aJ = cN
	goto aC
b:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = P
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = w
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	aQ = 0
	goto h
aD:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	v = cU
	goto aE
aF:
	cW = m.G0
	aK = cW - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	g = aL
	aM = base.B2i32(aL == 0)
	w = aK
	goto aG
aH:
	if aM != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if cY&31 == 5 {
		J = g
		goto aN
	}
i:
	goto aI
aJ:
	m.StepsLeft = b - 1
	c0 = Fn6094(m, g, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		N = u
		O = g
		P = 0
		goto b
	}
	am = c0
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	goto aM
aO:
	x = u
	goto aP
aQ:
	m.StepsLeft = b - 1
	c5 = Fn7614(m, J, x)
	a = m.M
	b = m.StepsLeft
	aO = 1
	c6 = m.G1
	if c6 == aO {
		N = x
		O = J
		P = aO
		goto b
	}
	K = c5
	goto aR
aS:
	if K != 0 {
		an = K
		goto aX
	}
	aP = *(*int32)(unsafe.Add(a, _consts[15]))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if c8 != 0 {
		ao = aP
		goto aZ
	}
	L = aP
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		N = x
		O = L
		P = 2
		goto b
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.G0 = w + 16
	aQ = an
	goto h
a0:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		N = x
		O = ao
		P = 3
		goto b
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	y = ak
	goto G
H:
	aR = 1
	m.StepsLeft = b - 1
	ds = Fn3557(m, Q, aR, y)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == aR {
		k = Q
		l = y
		n = t
		o = 4
		goto a
	}
	R = ds
	goto I
J:
	aS = base.B2i32(R == 0)
	if R == 0 {
		aY = aS
		aZ = y
		a0 = t
		goto P
	}
	aT = aS
	goto K
M:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = dw
	goto N
O:
	m.G0 = c + 16
	m.StepsLeft = b
	return S
Q:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	dA = *(*int32)(unsafe.Add(a, _consts[15]))
	as = dA
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, as, 16994670, c)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		k = as
		l = aZ
		n = a0
		o = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3581(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ar, as, at, au, av, e, aw, ax, ay, az, aA, d, J, K, j int32
	var w, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ, L, aK, l, b, aL int32
	var n, aM, N, f, aN, aO, aP, aQ, aR, o, aS, aT, aU, aV, p, O int32
	var P, Q, aW, aX, aY, aZ, a0, a1, a2, R, a3, a4, x, S, T, U int32
	var V, W, a5, q, a6, X, r, Y, s, a7, Z, a8, aa, ab, ac, ad int32
	var ae, a9, y, z, ba, af, bb, bc, bd, be, bf, bg, bh, bi, t, bj int32
	var bk, bl, bm, ag, bn, bo, g, bp, u, bq, br, ah, bs, A, bt, bu int32
	var ai, bv, aj, ak, B, C, al, bw, D, bx, by, bz, bA, am, an, bB int32
	var ao, bC, bD, ap, bE, bF, v, bG, bH, E, bI, aq, bJ, F, G, H int32
	var I, bK, bL, bM, bN, bO, bP, h, bQ, bR, bS int32
	_ = by
	i = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	d = l0
	J = i
	K = i
	j = i
	w = 16947239
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	k = i
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	l = J
	b = K
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	n = l
m:
	aM = m.G1
	N = 0
	if base.B2i32(aM == N)|base.B2i32(k == N) != 0 {
		goto n
	}
o:
	ag = n
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	g = ag
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	u = j
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	A = g
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	aj = d
	ak = A
x:
	B = aj
	C = ak
	al = u
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	D = al
A:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
E:
	m.StepsLeft = c
	return
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = aw
	J = aA
	K = ax
	j = ay
	w = az
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = I
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	m.StepsLeft = c
	return
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = aH
	goto i
j:
	aJ = m.G0
	L = aJ - 16
	m.G0 = L
	aK = *(*int32)(unsafe.Add(a, _consts[46]))
	l = aK
	b = L
	goto k
l:
	if l != 0 {
		ag = l
		goto p
	}
	n = b + 4
	goto m
n:
	f = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	p = n
	O = f
	P = f
	Q = f
G:
	aW = m.G1
	if aW == 2 {
		goto H
	}
	R = f
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	X = f
	r = O
	Y = P
	s = Q
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
	z = Y
M:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(R == af) != 0 {
		goto N
	}
b:
	bc = m.G1
	if bc == 0 {
		goto O
	}
c:
	bm = m.G1
	if bm == 1 {
		F = d
		G = n
		H = j
		I = 0
		goto a
	}
	goto o
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aS
	O = aV
	P = aT
	Q = aU
	goto G
P:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto c
H:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	R = a2
	goto I
J:
	a4 = m.G0
	x = a4 - 16
	m.G0 = x
	S = *(*int32)(unsafe.Add(a, _consts[50]))
	T = *(*int32)(unsafe.Add(a, _consts[46]))
	if T != 0 {
		q = T
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if W == V {
		q = V
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W+12)))
	q = a5
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(S+44)))
	X = base.B2i32(q != a6)
	r = x
	Y = q
	s = S
	goto K
L:
	if X == 0 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	if ab != 0 {
		y = ab
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if ae == ad {
		y = ad
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	y = a9
e:
	z = y
	goto M
Q:
	Z = s + 48
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	goto b
N:
	m.StepsLeft = c - 1
	Fn9086(m, z, s, p)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto P
	}
	goto b
O:
	m.G0 = r + 16
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[47]))
	g = bo
	goto r
s:
	if d != 0 {
		u = b + 8
		goto t
	}
	B = -1
	C = g
	al = j
	goto y
u:
	m.StepsLeft = c - 1
	br = Fn7464(m, g, d, u)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bs = m.G1
	if bs == ah {
		F = d
		G = g
		H = u
		I = ah
		goto a
	}
	A = br
	goto v
w:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto R
	}
	ai = -1
S:
	bv = *(*int32)(unsafe.Add(a, _consts[47]))
	aj = ai
	ak = bv
	goto x
R:
	ai = bu
	goto S
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	D = b + 12
	goto A
B:
	m.StepsLeft = c - 1
	by = Fn7464(m, C, w, D)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		F = B
		G = C
		H = D
		I = 2
		goto a
	}
	goto C
D:
	am = 4
	an = B << (uint(am) % 32)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(bB&16777215<<(uint(am)%32))+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[49]))) = ao
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	if bC&1 != 0 {
		goto T
	}
U:
	bF = *(*int32)(unsafe.Add(a, _consts[46]))
	if bF == 0 {
		goto V
	}
W:
	m.G0 = b + 16
	goto E
T:
	bD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	ap = bD + 68
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE | 16777216
	goto U
V:
	v = *(*int32)(unsafe.Add(a, _consts[50]))
	bG = *(*int32)(unsafe.Add(a, uint32(v+184)))
	bH = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if bG == bH {
	}
	E = v + 48
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = bI - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aq
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if bJ == 0 {
		goto X
	}
Y:
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	goto Y
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bw, bx, by, bz, bA, t, bB, bC, bD, bE, bF, u, i, aa, aM int32
	var j, bG, bH, bI, bJ, bK, bL, bM, d, bN, v, bO, H, bP, bQ, I int32
	var k, bR, aN, ab, bS, bT, bU, bV, bW, J, bX, bY, bZ, b0, ac, ad int32
	var ae, af, b1, b2, b3, b4, b5, b6, b7, b8, aO, aP, b9, ca, w, cb int32
	var cc, cd, ce, cf, cg, ch, K, ci, cj, ck, aQ, cl, x, cm, cn, aR int32
	var ag, aS, co, aT, aU, L, cp, y, cq, cr, cs, ct, cu, z, cv, cw int32
	var cx, cy, cz, A, l, aV, aW, ah, cA, cB, cC, cD, cE, cF, cG, N int32
	var cH, cI, aX, cJ, cK, ai, c, cL, O, cM, aY, cN, cO, P, cP, cQ int32
	var Q, cR, cS, aZ, cT, aj, cU, cV, cW, ak, al, am, cX, a0, cY, cZ int32
	var c0, an, ao, ap, aq, ar, c1, c2, c3, c4, c5, c6, B, c7, c8, c9 int32
	var a1, da, db, as, at, au, dc, R, dd, de, df, dg, dh, S, di, dj int32
	var dk, dl, av, aw, ax, ay, dm, dn, do, dp, dq, dr, ds, dt, a2, a3 int32
	var du, dv, C, dw, dx, dy, dz, dA, dB, dC, T, dD, dE, dF, a4, dG int32
	var a5, dH, dI, a6, az, a7, dJ, a8, dK, a9, ba, bb, e, aA, n, dL int32
	var dM, bc, aB, bd, dN, dO, be, U, D, dP, bf, dQ, dR, dS, aC, bg int32
	var dT, bh, V, dU, aD, dV, dW, dX, dY, dZ, f, d0, d1, d2, d3, d4 int32
	var d5, d6, aE, aF, aG, W, bi, X, Y, d7, d8, d9, ea, eb, ec, ed int32
	var aH, ee, ef, g, bj, aI, E, eg, bk, bl, eh, ei, F, ej, ek, bm int32
	var aJ, aK, el, em, bn, en, eo, bo, bp, bq, br, ep, eq, er, es, et int32
	var eu, h, ev, ew, ex, ey, ez, eA, aL, bs, bt, bu, eB, bv, eC, eD int32
	var o, p, q, r, s, eE, eF, eG, eH, eI, eJ, G, eK, eL, eM int32
	_, _ = cY, em
	Z = 0
	bw = m.G1
	if bw == 2 {
		goto j
	}
	u = l0
	i = l1
	aa = l2
	aM = Z
	j = Z
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	d = Z
m:
	bN = m.G1
	if bN != 0 {
		goto n
	}
	v = base.B2i32(2 <= uint32(u))
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	H = u
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	I = H
	k = v
s:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(d == aN) != 0 {
		goto t
	}
	x = I
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	L = i
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	db = m.G1
	if db == 0 {
		e = x
		aA = L
		n = k
		goto c
	}
	as = x
	at = L
	au = k
z:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	a5 = as
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
	ba = at
	bb = au
D:
	e = a5
	aA = ba
	n = bb
c:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	U = aA
	D = j
F:
	dP = m.G1
	if D != 0 {
		goto G
	}
	bf = 1
H:
	if bf != 0 {
		goto I
	}
	V = U
J:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	ez = m.G1
	if ez == 0 {
		goto M
	}
	aL = e
	bs = V
	bt = n
	bu = D
N:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	eD = m.G1
	if eD == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = bB
	i = bF
	aa = bC
	aM = bD
	j = bE
	goto k
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = s
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = r
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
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
	d = bM
	goto m
n:
	v = aM
	goto o
p:
	if v != 0 {
		aL = u
		bs = i
		bt = v
		bu = j
		goto N
	}
	H = base.B2i32(u == 0)
	goto q
r:
	if H != 0 {
		as = H
		at = i
		au = v
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	I = bQ
	k = 1998
	goto s
t:
	ab = 0
	bS = m.G1
	if bS == 2 {
		goto R
	}
	ac = 6
	ad = I
	ae = ab
	af = ab
S:
	b1 = m.G1
	b2 = m.G1
	if b2 == 2 {
		goto T
	}
	aO = ab
U:
	if base.B2i32(b1 == 0)|base.B2i32(aO == 0) != 0 {
		goto V
	}
	w = af
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cl = m.G1
	if cl == 1 {
		o = I
		p = i
		q = k
		r = j
		s = 0
		goto a
	}
	x = aQ
	goto u
R:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ac = bX
	ad = bY
	ae = bZ
	af = b0
	goto S
Y:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aP
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aQ = 0
	goto d
T:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aO = b8
	goto U
V:
	aP = 0
	m.StepsLeft = b - 1
	b9 = Fn4463(m, aP, 20506, 16)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto Y
	}
	w = b9
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ac
	aQ = w
	goto d
v:
	cn = m.G0
	aR = 16
	ag = cn - aR
	m.G0 = ag
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	co = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn8588(m, co)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aR
	aU = base.B2i32(base.B2i32(aT != 0) == 0)
	if base.B2i32(aT != 0) == 0 {
		e = x
		aA = aU
		n = k
		goto c
	}
	L = aU
	goto w
x:
	y = 0
	cq = m.G1
	if cq == 2 {
		goto Z
	}
	A = 16898753
	l = y
	aV = y
	aW = y
	ah = y
aa:
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	N = y
ac:
	cH = m.G1
	if cH == 0 {
		goto ad
	}
	ai = aV
	c = aW
ae:
	cL = m.G1
	if cL == 0 {
		goto af
	}
	O = ai
ag:
	cM = m.G1
	aY = 0
	if base.B2i32(cM == aY)|base.B2i32(N == aY) != 0 {
		goto ah
	}
	P = O
ai:
	cP = m.G1
	if cP == 0 {
		goto aj
	}
	Q = ah
ak:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
	aj = l
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	ak = A
	al = aj
	am = P
ao:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(N == 2) != 0 {
		goto ap
	}
e:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
f:
	a1 = 1
	da = m.G1
	if da == a1 {
		o = x
		p = L
		q = k
		r = j
		s = a1
		goto a
	}
	goto y
Z:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cv
	l = cz
	aV = cw
	aW = cx
	ah = cy
	goto aa
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ar
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	goto f
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	N = cG
	goto ac
ad:
	cI = m.G0
	aX = cI - 16
	m.G0 = aX
	m.StepsLeft = b - 1
	cJ = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ai = base.B2i32(cK == 2)
	c = aX
	goto ae
af:
	if ai != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	O = c + 8
	goto ag
ah:
	m.StepsLeft = b - 1
	cN = Fn8830(m, O)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		an = A
		ao = l
		ap = O
		aq = ah
		ar = 0
		goto b
	}
	P = cN
	goto ai
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = cQ
	goto ak
al:
	m.StepsLeft = b - 1
	cS = Fn4000(m, 0, P, Q, A, l)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cT = m.G1
	if cT == aZ {
		an = A
		ao = l
		ap = P
		aq = Q
		ar = aZ
		goto b
	}
	aj = cS
	goto am
an:
	cV = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cW = *(*int32)(unsafe.Add(a, _consts[52]))
	ak = cV
	al = cW
	am = c + 12
	goto ao
ap:
	a0 = 1
	m.StepsLeft = b - 1
	cY = Fn8712(m, ak, al, a0, am)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == a0 {
		an = ak
		ao = al
		ap = am
		aq = Q
		ar = 2
		goto b
	}
	goto e
aq:
	m.G0 = c + 16
	goto f
A:
	R = 0
	dd = m.G1
	if dd == 2 {
		goto ar
	}
	av = 6
	aw = R
	ax = R
	ay = R
as:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto at
	}
	a2 = R
au:
	if base.B2i32(dm == 0)|base.B2i32(a2 == 0) != 0 {
		goto av
	}
	C = ay
aw:
	dw = m.G1
	if dw == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		o = as
		p = at
		q = au
		r = j
		s = 2
		goto a
	}
	a5 = a4
	goto B
ar:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(S)))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = di
	aw = dj
	ax = dk
	ay = dl
	goto as
ay:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a3
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(T))) = av
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a4 = 0
	goto g
at:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a2 = dt
	goto au
av:
	a3 = 0
	m.StepsLeft = b - 1
	du = Fn4463(m, a3, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto ay
	}
	C = du
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(C+4))) = av
	a4 = C
	goto g
C:
	dI = m.G0
	a6 = 16
	az = dI - a6
	m.G0 = az
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a7
	dJ = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	a8 = Fn8588(m, dJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + a6
	dK = base.B2i32(a8 != 0)
	if a8 != 0 {
		goto az
	}
	a9 = 2000
aA:
	ba = dK
	bb = a9
	goto D
az:
	a9 = 1999
	goto aA
E:
	dM = m.G0
	bc = 16
	aB = dM - bc
	m.G0 = aB
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bd
	dN = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	dO = Fn8588(m, dN)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bc
	be = 0
	U = be
	D = base.B2i32(base.B2i32(dO != 0) == be)
	goto F
G:
	bf = dP
	goto H
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 3) != 0 {
		goto aB
	}
	aC = U
aC:
	if aC != 0 {
		goto aD
	}
	bg = 0
aE:
	dT = m.G1
	if dT != 0 {
		goto aF
	}
	bh = bg
aG:
	V = bh
	goto J
aB:
	m.StepsLeft = b - 1
	dR = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		o = e
		p = U
		q = n
		r = D
		s = 3
		goto a
	}
	aC = dR
	goto aC
aD:
	bg = 2
	goto aE
aF:
	bh = aC
	goto aG
K:
	aD = 0
	dV = m.G1
	if dV == 2 {
		goto aH
	}
	aE = aa
	aF = n
	aG = e
	W = V
	bi = aD
	X = aD
	Y = 3169
aI:
	d7 = m.G1
	if d7 == 2 {
		goto aJ
	}
	aH = aD
aK:
	ee = m.G1
	if ee == 0 {
		goto aL
	}
	aI = aE
	E = bi
aM:
	eg = m.G1
	bk = 0
	if base.B2i32(eg == bk)|base.B2i32(aH == bk) != 0 {
		goto aN
	}
	F = X
aO:
	ej = m.G1
	if ej == 0 {
		goto aP
	}
	aJ = aI
	aK = Y
aQ:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aH == 1) != 0 {
		goto aR
	}
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ey = m.G1
	if ey == 1 {
		o = e
		p = V
		q = n
		r = D
		s = 4
		goto a
	}
	goto L
aH:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 28
	dZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aE = d0
	aF = d3
	aG = d4
	W = d5
	bi = d6
	X = d2
	Y = d1
	goto aI
i:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = br
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 28
	goto h
aJ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aH = ed
	goto aK
aL:
	ef = m.G0
	g = ef - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	bj = W & 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bj
	aI = bj
	E = g
	goto aM
aN:
	bl = 0
	m.StepsLeft = b - 1
	eh = Fn6413(m, aF, aG, bl, -1)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bo = aI
		bp = X
		bq = Y
		br = bl
		goto i
	}
	F = eh
	goto aO
aP:
	if W&2 != 0 {
		goto aU
	}
aV:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bm
	aJ = E + 8
	aK = bm
	goto aQ
aU:
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ek | 262144
	goto aV
aR:
	m.StepsLeft = b - 1
	em = Fn8784(m, 4743, aJ, F, aK)
	a = m.M
	b = m.StepsLeft
	bn = 1
	en = m.G1
	if en == bn {
		bo = aJ
		bp = F
		bq = aK
		br = bn
		goto i
	}
	goto aS
aT:
	m.G0 = E + 32
	goto h
M:
	eA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return eA
O:
	bv = 1
	m.StepsLeft = b - 1
	Fn8601(m, aL, 0, bv)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bv {
		o = aL
		p = bs
		q = bt
		r = bu
		s = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bw, bx, by, bz, bA, t, bB, bC, bD, bE, bF, u, i, ab, aM int32
	var j, bG, bH, bI, bJ, bK, bL, bM, d, bN, v, bO, I, bP, bQ, J int32
	var k, bR, aN, K, bS, bT, bU, bV, bW, L, bX, bY, bZ, b0, ac, ad int32
	var ae, af, b1, b2, b3, b4, b5, b6, b7, b8, aO, aP, b9, ca, w, cb int32
	var cc, cd, ce, cf, cg, ch, N, ci, cj, ck, aQ, cl, x, cm, cn, aR int32
	var ag, aS, co, aT, aU, O, cp, y, cq, cr, cs, ct, cu, z, cv, cw int32
	var cx, cy, cz, A, l, aV, aW, ah, cA, cB, cC, cD, cE, cF, cG, P int32
	var cH, cI, aX, cJ, cK, ai, c, cL, Q, cM, aY, cN, cO, R, cP, cQ int32
	var S, cR, cS, aZ, cT, aj, cU, cV, cW, ak, al, am, cX, a0, cY, cZ int32
	var c0, an, ao, ap, aq, ar, c1, c2, c3, c4, c5, c6, B, c7, c8, c9 int32
	var a1, da, db, as, at, au, dc, C, dd, de, df, dg, dh, T, di, dj int32
	var dk, dl, av, aw, ax, ay, dm, dn, do, dp, dq, dr, ds, dt, a2, a3 int32
	var du, dv, D, dw, dx, dy, dz, dA, dB, dC, U, dD, dE, dF, a4, dG int32
	var a5, dH, dI, a6, az, a7, dJ, a8, dK, a9, ba, bb, e, aA, n, dL int32
	var dM, bc, aB, bd, dN, dO, be, V, E, dP, bf, dQ, dR, dS, aC, bg int32
	var dT, bh, W, dU, aD, dV, dW, dX, dY, dZ, f, d0, d1, d2, d3, d4 int32
	var d5, d6, aE, aF, aG, X, bi, Y, Z, d7, d8, d9, ea, eb, ec, ed int32
	var aH, ee, ef, g, bj, aI, F, eg, bk, bl, eh, ei, G, ej, ek, bm int32
	var aJ, aK, el, em, bn, en, eo, bo, bp, bq, br, ep, eq, er, es, et int32
	var eu, h, ev, ew, ex, ey, ez, eA, aL, bs, bt, bu, eB, bv, eC, eD int32
	var o, p, q, r, s, eE, eF, eG, eH, eI, eJ, H, eK, eL, eM int32
	_, _ = cY, em
	aa = 0
	bw = m.G1
	if bw == 2 {
		goto j
	}
	u = l0
	i = l1
	ab = l2
	aM = aa
	j = aa
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	d = aa
m:
	bN = m.G1
	if bN != 0 {
		goto n
	}
	v = base.B2i32(2 <= uint32(u))
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	I = u
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	J = I
	k = v
s:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(d == aN) != 0 {
		goto t
	}
	x = J
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	O = i
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	db = m.G1
	if db == 0 {
		e = x
		aA = O
		n = k
		goto c
	}
	as = x
	at = O
	au = k
z:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	a5 = as
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
	ba = at
	bb = au
D:
	e = a5
	aA = ba
	n = bb
c:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	V = aA
	E = j
F:
	dP = m.G1
	if E != 0 {
		goto G
	}
	bf = 1
H:
	if bf != 0 {
		goto I
	}
	W = V
J:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	ez = m.G1
	if ez == 0 {
		goto M
	}
	aL = e
	bs = W
	bt = n
	bu = E
N:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	eD = m.G1
	if eD == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = bB
	i = bF
	ab = bC
	aM = bD
	j = bE
	goto k
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = s
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = r
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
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
	d = bM
	goto m
n:
	v = aM
	goto o
p:
	if v != 0 {
		aL = u
		bs = i
		bt = v
		bu = j
		goto N
	}
	I = base.B2i32(u == 0)
	goto q
r:
	if I != 0 {
		as = I
		at = i
		au = v
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	J = bQ
	k = 2001
	goto s
t:
	K = 0
	bS = m.G1
	if bS == 2 {
		goto R
	}
	ac = K
	ad = J
	ae = K
	af = K
S:
	b1 = m.G1
	b2 = m.G1
	if b2 == 2 {
		goto T
	}
	aO = K
U:
	if base.B2i32(b1 == 0)|base.B2i32(aO == 0) != 0 {
		goto V
	}
	w = af
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cl = m.G1
	if cl == 1 {
		o = J
		p = i
		q = k
		r = j
		s = 0
		goto a
	}
	x = aQ
	goto u
R:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ac = bX
	ad = bY
	ae = bZ
	af = b0
	goto S
Y:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aP
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aQ = 0
	goto d
T:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aO = b8
	goto U
V:
	aP = 0
	m.StepsLeft = b - 1
	b9 = Fn4463(m, aP, 20506, 16)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto Y
	}
	w = b9
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ac
	aQ = w
	goto d
v:
	cn = m.G0
	aR = 16
	ag = cn - aR
	m.G0 = ag
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	co = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn8588(m, co)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aR
	aU = base.B2i32(base.B2i32(aT != 0) == 0)
	if base.B2i32(aT != 0) == 0 {
		e = x
		aA = aU
		n = k
		goto c
	}
	O = aU
	goto w
x:
	y = 0
	cq = m.G1
	if cq == 2 {
		goto Z
	}
	A = 16898753
	l = y
	aV = y
	aW = y
	ah = y
aa:
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	P = y
ac:
	cH = m.G1
	if cH == 0 {
		goto ad
	}
	ai = aV
	c = aW
ae:
	cL = m.G1
	if cL == 0 {
		goto af
	}
	Q = ai
ag:
	cM = m.G1
	aY = 0
	if base.B2i32(cM == aY)|base.B2i32(P == aY) != 0 {
		goto ah
	}
	R = Q
ai:
	cP = m.G1
	if cP == 0 {
		goto aj
	}
	S = ah
ak:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(P == 1) != 0 {
		goto al
	}
	aj = l
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	ak = A
	al = aj
	am = R
ao:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(P == 2) != 0 {
		goto ap
	}
e:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
f:
	a1 = 1
	da = m.G1
	if da == a1 {
		o = x
		p = O
		q = k
		r = j
		s = a1
		goto a
	}
	goto y
Z:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cv
	l = cz
	aV = cw
	aW = cx
	ah = cy
	goto aa
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ar
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	goto f
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	P = cG
	goto ac
ad:
	cI = m.G0
	aX = cI - 16
	m.G0 = aX
	m.StepsLeft = b - 1
	cJ = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ai = base.B2i32(cK == 2)
	c = aX
	goto ae
af:
	if ai != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	Q = c + 8
	goto ag
ah:
	m.StepsLeft = b - 1
	cN = Fn8830(m, Q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		an = A
		ao = l
		ap = Q
		aq = ah
		ar = 0
		goto b
	}
	R = cN
	goto ai
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = cQ
	goto ak
al:
	m.StepsLeft = b - 1
	cS = Fn4000(m, 0, R, S, A, l)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cT = m.G1
	if cT == aZ {
		an = A
		ao = l
		ap = R
		aq = S
		ar = aZ
		goto b
	}
	aj = cS
	goto am
an:
	cV = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cW = *(*int32)(unsafe.Add(a, _consts[52]))
	ak = cV
	al = cW
	am = c + 12
	goto ao
ap:
	a0 = 1
	m.StepsLeft = b - 1
	cY = Fn8712(m, ak, al, a0, am)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == a0 {
		an = ak
		ao = al
		ap = am
		aq = S
		ar = 2
		goto b
	}
	goto e
aq:
	m.G0 = c + 16
	goto f
A:
	C = 0
	dd = m.G1
	if dd == 2 {
		goto ar
	}
	av = C
	aw = C
	ax = C
	ay = C
as:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto at
	}
	a2 = C
au:
	if base.B2i32(dm == 0)|base.B2i32(a2 == 0) != 0 {
		goto av
	}
	D = ay
aw:
	dw = m.G1
	if dw == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		o = as
		p = at
		q = au
		r = j
		s = 2
		goto a
	}
	a5 = a4
	goto B
ar:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(T)))
	dj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(T)+12))
	av = di
	aw = dj
	ax = dk
	ay = dl
	goto as
ay:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a3
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ay
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a4 = 0
	goto g
at:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a2 = dt
	goto au
av:
	a3 = 0
	m.StepsLeft = b - 1
	du = Fn4463(m, a3, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto ay
	}
	D = du
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(D+4))) = av
	a4 = D
	goto g
C:
	dI = m.G0
	a6 = 16
	az = dI - a6
	m.G0 = az
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a7
	dJ = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	a8 = Fn8588(m, dJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + a6
	dK = base.B2i32(a8 != 0)
	if a8 != 0 {
		goto az
	}
	a9 = 2003
aA:
	ba = dK
	bb = a9
	goto D
az:
	a9 = 2002
	goto aA
E:
	dM = m.G0
	bc = 16
	aB = dM - bc
	m.G0 = aB
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bd
	dN = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	dO = Fn8588(m, dN)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bc
	be = 0
	V = be
	E = base.B2i32(base.B2i32(dO != 0) == be)
	goto F
G:
	bf = dP
	goto H
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 3) != 0 {
		goto aB
	}
	aC = V
aC:
	if aC != 0 {
		goto aD
	}
	bg = 0
aE:
	dT = m.G1
	if dT != 0 {
		goto aF
	}
	bh = bg
aG:
	W = bh
	goto J
aB:
	m.StepsLeft = b - 1
	dR = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		o = e
		p = V
		q = n
		r = E
		s = 3
		goto a
	}
	aC = dR
	goto aC
aD:
	bg = 2
	goto aE
aF:
	bh = aC
	goto aG
K:
	aD = 0
	dV = m.G1
	if dV == 2 {
		goto aH
	}
	aE = ab
	aF = n
	aG = e
	X = W
	bi = aD
	Y = aD
	Z = 3169
aI:
	d7 = m.G1
	if d7 == 2 {
		goto aJ
	}
	aH = aD
aK:
	ee = m.G1
	if ee == 0 {
		goto aL
	}
	aI = aE
	F = bi
aM:
	eg = m.G1
	bk = 0
	if base.B2i32(eg == bk)|base.B2i32(aH == bk) != 0 {
		goto aN
	}
	G = Y
aO:
	ej = m.G1
	if ej == 0 {
		goto aP
	}
	aJ = aI
	aK = Z
aQ:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aH == 1) != 0 {
		goto aR
	}
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ey = m.G1
	if ey == 1 {
		o = e
		p = W
		q = n
		r = E
		s = 4
		goto a
	}
	goto L
aH:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 28
	dZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aE = d0
	aF = d3
	aG = d4
	X = d5
	bi = d6
	Y = d2
	Z = d1
	goto aI
i:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = br
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 28
	goto h
aJ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aH = ed
	goto aK
aL:
	ef = m.G0
	g = ef - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	bj = X & 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bj
	aI = bj
	F = g
	goto aM
aN:
	bl = 0
	m.StepsLeft = b - 1
	eh = Fn6413(m, aF, aG, bl, -1)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bo = aI
		bp = Y
		bq = Z
		br = bl
		goto i
	}
	G = eh
	goto aO
aP:
	if X&2 != 0 {
		goto aU
	}
aV:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bm
	aJ = F + 8
	aK = bm
	goto aQ
aU:
	ek = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ek | 262144
	goto aV
aR:
	m.StepsLeft = b - 1
	em = Fn8784(m, 4743, aJ, G, aK)
	a = m.M
	b = m.StepsLeft
	bn = 1
	en = m.G1
	if en == bn {
		bo = aJ
		bp = G
		bq = aK
		br = bn
		goto i
	}
	goto aS
aT:
	m.G0 = F + 32
	goto h
M:
	eA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return eA
O:
	bv = 1
	m.StepsLeft = b - 1
	Fn8601(m, aL, 0, bv)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bv {
		o = aL
		p = bs
		q = bt
		r = bu
		s = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bw, bx, by, bz, bA, t, bB, bC, bD, bE, bF, u, i, aa, aM int32
	var j, bG, bH, bI, bJ, bK, bL, bM, d, bN, v, bO, H, bP, bQ, I int32
	var k, bR, aN, ab, bS, bT, bU, bV, bW, J, bX, bY, bZ, b0, ac, ad int32
	var ae, af, b1, b2, b3, b4, b5, b6, b7, b8, aO, aP, b9, ca, w, cb int32
	var cc, cd, ce, cf, cg, ch, K, ci, cj, ck, aQ, cl, x, cm, cn, aR int32
	var ag, aS, co, aT, aU, L, cp, y, cq, cr, cs, ct, cu, z, cv, cw int32
	var cx, cy, cz, A, l, aV, aW, ah, cA, cB, cC, cD, cE, cF, cG, N int32
	var cH, cI, aX, cJ, cK, ai, c, cL, O, cM, aY, cN, cO, P, cP, cQ int32
	var Q, cR, cS, aZ, cT, aj, cU, cV, cW, ak, al, am, cX, a0, cY, cZ int32
	var c0, an, ao, ap, aq, ar, c1, c2, c3, c4, c5, c6, B, c7, c8, c9 int32
	var a1, da, db, as, at, au, dc, R, dd, de, df, dg, dh, S, di, dj int32
	var dk, dl, av, aw, ax, ay, dm, dn, do, dp, dq, dr, ds, dt, a2, a3 int32
	var du, dv, C, dw, dx, dy, dz, dA, dB, dC, T, dD, dE, dF, a4, dG int32
	var a5, dH, dI, a6, az, a7, dJ, a8, dK, a9, ba, bb, e, aA, n, dL int32
	var dM, bc, aB, bd, dN, dO, be, U, D, dP, bf, dQ, dR, dS, aC, bg int32
	var dT, bh, V, dU, aD, dV, dW, dX, dY, dZ, f, d0, d1, d2, d3, d4 int32
	var d5, d6, aE, aF, aG, W, bi, X, Y, d7, d8, d9, ea, eb, ec, ed int32
	var aH, ee, ef, g, bj, aI, E, eg, bk, bl, eh, ei, F, ej, ek, bm int32
	var aJ, aK, el, em, bn, en, eo, bo, bp, bq, br, ep, eq, er, es, et int32
	var eu, h, ev, ew, ex, ey, ez, eA, aL, bs, bt, bu, eB, bv, eC, eD int32
	var o, p, q, r, s, eE, eF, eG, eH, eI, eJ, G, eK, eL, eM int32
	_, _ = cY, em
	Z = 0
	bw = m.G1
	if bw == 2 {
		goto j
	}
	u = l0
	i = l1
	aa = l2
	aM = Z
	j = Z
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	d = Z
m:
	bN = m.G1
	if bN != 0 {
		goto n
	}
	v = base.B2i32(2 <= uint32(u))
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	H = u
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	I = H
	k = v
s:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(d == aN) != 0 {
		goto t
	}
	x = I
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	L = i
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	db = m.G1
	if db == 0 {
		e = x
		aA = L
		n = k
		goto c
	}
	as = x
	at = L
	au = k
z:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	a5 = as
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
	ba = at
	bb = au
D:
	e = a5
	aA = ba
	n = bb
c:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	U = aA
	D = j
F:
	dP = m.G1
	if D != 0 {
		goto G
	}
	bf = 1
H:
	if bf != 0 {
		goto I
	}
	V = U
J:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	ez = m.G1
	if ez == 0 {
		goto M
	}
	aL = e
	bs = V
	bt = n
	bu = D
N:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	eD = m.G1
	if eD == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = bB
	i = bF
	aa = bC
	aM = bD
	j = bE
	goto k
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = s
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = r
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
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
	d = bM
	goto m
n:
	v = aM
	goto o
p:
	if v != 0 {
		aL = u
		bs = i
		bt = v
		bu = j
		goto N
	}
	H = base.B2i32(u == 0)
	goto q
r:
	if H != 0 {
		as = H
		at = i
		au = v
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	I = bQ
	k = 2007
	goto s
t:
	ab = 0
	bS = m.G1
	if bS == 2 {
		goto R
	}
	ac = 6
	ad = I
	ae = ab
	af = ab
S:
	b1 = m.G1
	b2 = m.G1
	if b2 == 2 {
		goto T
	}
	aO = ab
U:
	if base.B2i32(b1 == 0)|base.B2i32(aO == 0) != 0 {
		goto V
	}
	w = af
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cl = m.G1
	if cl == 1 {
		o = I
		p = i
		q = k
		r = j
		s = 0
		goto a
	}
	x = aQ
	goto u
R:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ac = bX
	ad = bY
	ae = bZ
	af = b0
	goto S
Y:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aP
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aQ = 0
	goto d
T:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aO = b8
	goto U
V:
	aP = 0
	m.StepsLeft = b - 1
	b9 = Fn4463(m, aP, 20506, 16)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto Y
	}
	w = b9
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ac
	aQ = w
	goto d
v:
	cn = m.G0
	aR = 16
	ag = cn - aR
	m.G0 = ag
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	co = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn8588(m, co)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aR
	aU = base.B2i32(base.B2i32(aT != 0) == 0)
	if base.B2i32(aT != 0) == 0 {
		e = x
		aA = aU
		n = k
		goto c
	}
	L = aU
	goto w
x:
	y = 0
	cq = m.G1
	if cq == 2 {
		goto Z
	}
	A = 16898753
	l = y
	aV = y
	aW = y
	ah = y
aa:
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	N = y
ac:
	cH = m.G1
	if cH == 0 {
		goto ad
	}
	ai = aV
	c = aW
ae:
	cL = m.G1
	if cL == 0 {
		goto af
	}
	O = ai
ag:
	cM = m.G1
	aY = 0
	if base.B2i32(cM == aY)|base.B2i32(N == aY) != 0 {
		goto ah
	}
	P = O
ai:
	cP = m.G1
	if cP == 0 {
		goto aj
	}
	Q = ah
ak:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
	aj = l
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	ak = A
	al = aj
	am = P
ao:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(N == 2) != 0 {
		goto ap
	}
e:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
f:
	a1 = 1
	da = m.G1
	if da == a1 {
		o = x
		p = L
		q = k
		r = j
		s = a1
		goto a
	}
	goto y
Z:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cv
	l = cz
	aV = cw
	aW = cx
	ah = cy
	goto aa
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ar
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	goto f
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	N = cG
	goto ac
ad:
	cI = m.G0
	aX = cI - 16
	m.G0 = aX
	m.StepsLeft = b - 1
	cJ = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ai = base.B2i32(cK == 2)
	c = aX
	goto ae
af:
	if ai != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	O = c + 8
	goto ag
ah:
	m.StepsLeft = b - 1
	cN = Fn8830(m, O)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		an = A
		ao = l
		ap = O
		aq = ah
		ar = 0
		goto b
	}
	P = cN
	goto ai
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = cQ
	goto ak
al:
	m.StepsLeft = b - 1
	cS = Fn4000(m, 0, P, Q, A, l)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cT = m.G1
	if cT == aZ {
		an = A
		ao = l
		ap = P
		aq = Q
		ar = aZ
		goto b
	}
	aj = cS
	goto am
an:
	cV = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cW = *(*int32)(unsafe.Add(a, _consts[52]))
	ak = cV
	al = cW
	am = c + 12
	goto ao
ap:
	a0 = 1
	m.StepsLeft = b - 1
	cY = Fn8712(m, ak, al, a0, am)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == a0 {
		an = ak
		ao = al
		ap = am
		aq = Q
		ar = 2
		goto b
	}
	goto e
aq:
	m.G0 = c + 16
	goto f
A:
	R = 0
	dd = m.G1
	if dd == 2 {
		goto ar
	}
	av = 6
	aw = R
	ax = R
	ay = R
as:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto at
	}
	a2 = R
au:
	if base.B2i32(dm == 0)|base.B2i32(a2 == 0) != 0 {
		goto av
	}
	C = ay
aw:
	dw = m.G1
	if dw == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		o = as
		p = at
		q = au
		r = j
		s = 2
		goto a
	}
	a5 = a4
	goto B
ar:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(S)))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = di
	aw = dj
	ax = dk
	ay = dl
	goto as
ay:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a3
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(T))) = av
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a4 = 0
	goto g
at:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a2 = dt
	goto au
av:
	a3 = 0
	m.StepsLeft = b - 1
	du = Fn4463(m, a3, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto ay
	}
	C = du
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(C+4))) = av
	a4 = C
	goto g
C:
	dI = m.G0
	a6 = 16
	az = dI - a6
	m.G0 = az
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a7
	dJ = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	a8 = Fn8588(m, dJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + a6
	dK = base.B2i32(a8 != 0)
	if a8 != 0 {
		goto az
	}
	a9 = 2009
aA:
	ba = dK
	bb = a9
	goto D
az:
	a9 = 2008
	goto aA
E:
	dM = m.G0
	bc = 16
	aB = dM - bc
	m.G0 = aB
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bd
	dN = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	dO = Fn8588(m, dN)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bc
	be = 0
	U = be
	D = base.B2i32(base.B2i32(dO != 0) == be)
	goto F
G:
	bf = dP
	goto H
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 3) != 0 {
		goto aB
	}
	aC = U
aC:
	if aC != 0 {
		goto aD
	}
	bg = 0
aE:
	dT = m.G1
	if dT != 0 {
		goto aF
	}
	bh = bg
aG:
	V = bh
	goto J
aB:
	m.StepsLeft = b - 1
	dR = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		o = e
		p = U
		q = n
		r = D
		s = 3
		goto a
	}
	aC = dR
	goto aC
aD:
	bg = 2
	goto aE
aF:
	bh = aC
	goto aG
K:
	aD = 0
	dV = m.G1
	if dV == 2 {
		goto aH
	}
	aE = aa
	aF = n
	aG = e
	W = V
	bi = aD
	X = aD
	Y = 3169
aI:
	d7 = m.G1
	if d7 == 2 {
		goto aJ
	}
	aH = aD
aK:
	ee = m.G1
	if ee == 0 {
		goto aL
	}
	aI = aE
	E = bi
aM:
	eg = m.G1
	bk = 0
	if base.B2i32(eg == bk)|base.B2i32(aH == bk) != 0 {
		goto aN
	}
	F = X
aO:
	ej = m.G1
	if ej == 0 {
		goto aP
	}
	aJ = aI
	aK = Y
aQ:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aH == 1) != 0 {
		goto aR
	}
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ey = m.G1
	if ey == 1 {
		o = e
		p = V
		q = n
		r = D
		s = 4
		goto a
	}
	goto L
aH:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 28
	dZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aE = d0
	aF = d3
	aG = d4
	W = d5
	bi = d6
	X = d2
	Y = d1
	goto aI
i:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = br
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 28
	goto h
aJ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aH = ed
	goto aK
aL:
	ef = m.G0
	g = ef - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	bj = W & 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bj
	aI = bj
	E = g
	goto aM
aN:
	bl = 0
	m.StepsLeft = b - 1
	eh = Fn6413(m, aF, aG, bl, -1)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bo = aI
		bp = X
		bq = Y
		br = bl
		goto i
	}
	F = eh
	goto aO
aP:
	if W&2 != 0 {
		goto aU
	}
aV:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bm
	aJ = E + 8
	aK = bm
	goto aQ
aU:
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ek | 262144
	goto aV
aR:
	m.StepsLeft = b - 1
	em = Fn8784(m, 4743, aJ, F, aK)
	a = m.M
	b = m.StepsLeft
	bn = 1
	en = m.G1
	if en == bn {
		bo = aJ
		bp = F
		bq = aK
		br = bn
		goto i
	}
	goto aS
aT:
	m.G0 = E + 32
	goto h
M:
	eA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return eA
O:
	bv = 1
	m.StepsLeft = b - 1
	Fn8601(m, aL, 0, bv)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bv {
		o = aL
		p = bs
		q = bt
		r = bu
		s = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bp, bq, br, bs, bt, j, bu, bv, bw, bx, by, bz, bA, A, c int32
	var f, ai, aj, aR, ak, bB, bC, bD, bE, bF, bG, bH, g, bI, bJ, H int32
	var bK, aS, bL, bM, d, bN, bO, h, bP, al, bQ, bR, bS, bT, bU, t int32
	var bV, bW, bX, bY, bZ, b0, I, i, u, v, am, an, b1, b2, b3, b4 int32
	var b5, b6, b7, B, b8, aT, b9, ca, e, cb, aU, cc, cd, ao, w, C int32
	var ce, cf, aV, cg, ch, J, ci, cj, ck, cl, ap, cm, cn, co, cp, K int32
	var L, N, O, P, cq, cr, cs, ct, cu, cv, x, cw, cx, cy, aW, aX int32
	var cz, Q, cA, cB, cC, cD, cE, cF, aq, cG, cH, cI, R, ar, S, cJ int32
	var cK, cL, cM, cN, cO, cP, as, cQ, aY, cR, cS, cT, aZ, cU, cV, a0 int32
	var cW, cX, cY, cZ, c0, c1, at, c2, c3, c4, a1, c5, au, c6, a2, c7 int32
	var c8, c9, da, db, av, dc, dd, de, T, aw, U, df, dg, dh, di, dj int32
	var dk, dl, ax, dm, a3, dn, do, dp, a4, dq, dr, a5, ds, dt, du, dv int32
	var dw, dx, ay, dy, dz, dA, a6, dB, az, dC, aA, dD, dE, dF, dG, dH int32
	var D, dI, dJ, dK, dL, dM, y, k, V, a7, a8, dN, dO, dP, dQ, dR int32
	var dS, dT, E, dU, dV, aB, aC, dW, dX, F, aD, dY, a9, dZ, d0, ba int32
	var d1, W, d2, d3, X, d4, d5, bb, d6, bc, bd, be, d7, aE, d8, d9 int32
	var ea, eb, ec, Y, Z, ed, ee, ef, aF, eg, eh, ei, ej, aa, ab, ac int32
	var ek, el, em, en, eo, ep, G, eq, er, es, bf, et, z, eu, ev, ad int32
	var ew, ex, ey, ez, eA, eB, aG, eC, eD, eE, ae, aH, af, eF, eG, eH int32
	var eI, eJ, eK, eL, aI, eM, bg, eN, eO, eP, bh, eQ, eR, bi, eS, eT int32
	var eU, eV, eW, eX, aJ, eY, eZ, e0, bj, e1, bk, e2, bl, e3, aK, aL int32
	var e4, e5, e6, e7, e8, e9, aM, fa, fb, fc, ag, aN, aO, fd, fe, ff int32
	var fg, fh, fi, fj, aP, fk, bm, fl, fm, fn, bn, fo, fp, bo, fq, fr int32
	var fs, ft, fu, fv, aQ, fw, fx, fy, fz, fA, l, n, o, p, q, r int32
	var fB, fC, fD, fE, fF, fG, s, fH, fI, fJ int32
	_, _, _, _, _ = cT, dp, eh, eP, fn
	ah = 0
	bp = m.G1
	if bp == 2 {
		goto r
	}
	A = l0
	c = l1
	f = l2
	ai = l3
	aj = l4
	aR = ah
	ak = ah
s:
	bB = m.G1
	if bB == 2 {
		goto t
	}
	g = ah
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	H = aR
w:
	bK = m.G1
	aS = 0
	if base.B2i32(bK == aS)|base.B2i32(g == aS) != 0 {
		goto x
	}
	d = H
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	h = ak
A:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	Q = A
C:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	au = Q
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	az = au
G:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	z = f
I:
	eu = m.G1
	if eu == 0 {
		goto J
	}
	ad = az
K:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
	bk = ad
M:
	e2 = m.G1
	if e2 == 0 {
		goto N
	}
	aK = bk
	aL = c
O:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
Q:
	fA = m.G1
	if fA == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	by = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = bu
	c = bA
	f = bv
	ai = bw
	aj = bx
	aR = by
	ak = bz
	goto s
a:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = r
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 28
	m.StepsLeft = b
	return 0
t:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	g = bH
	goto u
v:
	bJ = *(*int32)(unsafe.Add(a, _consts[53]))
	H = bJ
	goto w
x:
	m.StepsLeft = b - 1
	bL = Fn6068(m, H)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		l = A
		n = c
		o = f
		p = H
		q = ak
		r = 0
		goto a
	}
	d = bL
	goto y
z:
	bO = *(*int32)(unsafe.Add(a, _consts[54]))
	h = bO
	goto A
B:
	al = 0
	bQ = m.G1
	if bQ == 2 {
		goto S
	}
	I = h
	i = A
	u = c
	v = f
	am = al
	an = al
T:
	b1 = m.G1
	if b1 == 2 {
		goto U
	}
	B = al
V:
	b8 = m.G1
	aT = 0
	if base.B2i32(b8 == aT)|base.B2i32(B == aT) != 0 {
		goto W
	}
	e = am
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	w = I
	C = an
Z:
	ce = m.G1
	if ce == 0 {
		goto aa
	}
ab:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(B == 1) != 0 {
		goto ac
	}
d:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
	J = i
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
ag:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(B == 2) != 0 {
		goto ah
	}
e:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	ap = w
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(B == 3) != 0 {
		goto am
	}
f:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = 1
	cz = m.G1
	if cz == aX {
		l = A
		n = c
		o = f
		p = d
		q = h
		r = aX
		goto a
	}
	Q = aW
	goto C
S:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 24
	bU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = bV
	i = b0
	u = bW
	v = bX
	am = bY
	an = bZ
	goto T
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = P
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	aW = 0
	goto h
U:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	B = b7
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn4473(m, I, 12, 17967376)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		K = I
		L = i
		N = am
		O = an
		P = 0
		goto b
	}
	e = b9
	goto X
Y:
	aU = e + 20
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cc&1 == 0 {
		goto ao
	}
	ao = aU
ap:
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	w = ao
	C = base.B2i32(i == 0)
	goto Z
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	ao = cd
	goto ap
aa:
	if C != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4467(m, e, i)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cg = m.G1
	if cg == aV {
		K = w
		L = i
		N = e
		O = C
		P = aV
		goto b
	}
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = u
	J = base.B2i32(u == 0)
	goto ae
af:
	if J != 0 {
		goto e
	}
	if u&3 != 0 {
		goto e
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4467(m, e, u)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		K = w
		L = J
		N = e
		O = C
		P = 2
		goto b
	}
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = v
	ap = base.B2i32(v == 0)
	goto aj
ak:
	if ap != 0 {
		goto f
	}
	if v&3 != 0 {
		goto f
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn4467(m, e, v)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		K = ap
		L = J
		N = e
		O = C
		P = 3
		goto b
	}
	goto f
an:
	aW = e
	goto h
D:
	cB = m.G1
	if cB == 2 {
		goto aq
	}
	R = d
	ar = 3601
	S = Q
ar:
	cJ = m.G1
	if cJ == 2 {
		goto as
	}
	as = 0
at:
	cQ = m.G1
	aY = 0
	if base.B2i32(cQ == aY)|base.B2i32(as == aY) != 0 {
		goto au
	}
av:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(as == 1) != 0 {
		goto aw
	}
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = m.G1
	if c5 == 1 {
		l = Q
		n = c
		o = f
		p = d
		q = h
		r = 2
		goto a
	}
	au = a1
	goto E
aq:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	cH = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	R = cG
	ar = cH
	S = cI
	goto ar
j:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = a0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(at))) = R
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = S
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	a1 = 0
	goto i
as:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	as = cP
	goto at
au:
	m.StepsLeft = b - 1
	Fn8498(m, R)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a0 = 0
		goto j
	}
	goto av
aw:
	m.StepsLeft = b - 1
	cT = Fn8501(m, R, ar, S)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cU = m.G1
	if cU == aZ {
		a0 = aZ
		goto j
	}
	goto ax
ay:
	a1 = S
	goto i
F:
	a2 = 2
	c7 = m.G1
	if c7 == a2 {
		goto az
	}
	T = d
	aw = 3537
	U = a2
aA:
	df = m.G1
	if df == 2 {
		goto aB
	}
	ax = 0
aC:
	dm = m.G1
	a3 = 0
	if base.B2i32(dm == a3)|base.B2i32(ax == a3) != 0 {
		goto aD
	}
aE:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(ax == 1) != 0 {
		goto aF
	}
aG:
	dr = m.G1
	if dr == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dB = m.G1
	if dB == 1 {
		l = au
		n = c
		o = f
		p = d
		q = h
		r = 3
		goto a
	}
	az = a6
	goto G
az:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	dd = *(*int32)(unsafe.Add(a, uint32(av)+4))
	de = *(*int32)(unsafe.Add(a, uint32(av)+8))
	T = dc
	aw = dd
	U = de
	goto aA
l:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = a5
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = T
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = U
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	a6 = 0
	goto k
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ax = dl
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn8498(m, T)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		a5 = 0
		goto l
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	dp = Fn8501(m, T, aw, U)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dq = m.G1
	if dq == a4 {
		a5 = a4
		goto l
	}
	goto aG
aH:
	a6 = U
	goto k
H:
	aA = 0
	dD = m.G1
	if dD == 2 {
		goto aI
	}
	y = d
	k = c
	V = f
	a7 = aA
	a8 = aA
aJ:
	dN = m.G1
	if dN == 2 {
		goto aK
	}
	E = aA
aL:
	dU = m.G1
	if dU == 0 {
		goto aM
	}
	F = a7
	aD = a8
aN:
	dY = m.G1
	a9 = 0
	if base.B2i32(dY == a9)|base.B2i32(E == a9) != 0 {
		goto aO
	}
	ba = V
aP:
	d1 = m.G1
	if d1 != 0 {
		goto aQ
	}
	W = base.B2i32(k == 10)
aR:
	d2 = m.G1
	if d2 == 0 {
		goto aS
	}
	X = W
aT:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(E == 1) != 0 {
		goto aU
	}
	bc = k
aV:
	bd = bc
	be = X
aW:
	d7 = m.G1
	if d7 != 0 {
		goto aX
	}
	aE = base.B2i32(F == 0)
aY:
	d8 = m.G1
	if d8 == 0 {
		goto aZ
	}
	Y = aE
	Z = be
a0:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(E == 2) != 0 {
		goto a1
	}
	aF = Z
a2:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(E == 3) != 0 {
		goto a3
	}
g:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	et = m.G1
	if et == 1 {
		l = az
		n = c
		o = f
		p = d
		q = h
		r = 4
		goto a
	}
	z = bf
	goto I
aI:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	y = dI
	k = dM
	V = dJ
	a7 = dK
	a8 = dL
	goto aJ
c:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ac
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(G))) = y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aD
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 20
	bf = 0
	goto m
aK:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	E = dT
	goto aL
aM:
	dV = m.G0
	aB = dV - 16
	m.G0 = aB
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aC
	dW = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	m.StepsLeft = b - 1
	dX = Fn8690(m, aC, dW+28)
	a = m.M
	b = m.StepsLeft
	F = dX
	aD = aB
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn8500(m, y, 3761, V)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		aa = k
		ab = V
		ac = 0
		goto c
	}
	ba = dZ
	goto aP
aQ:
	W = ba
	goto aR
aS:
	if W != 0 {
		bd = k
		be = W
		goto aW
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[55]))
	X = d3
	goto aT
aU:
	m.StepsLeft = b - 1
	d5 = Fn8500(m, y, X, k)
	a = m.M
	b = m.StepsLeft
	bb = 1
	d6 = m.G1
	if d6 == bb {
		aa = k
		ab = X
		ac = bb
		goto c
	}
	bc = d5
	goto aV
aX:
	aE = bd
	goto aY
aZ:
	if aE != 0 {
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea&2147418113 == 2040070145 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ec = *(*int32)(unsafe.Add(a, _consts[56]))
	Y = ec
	Z = eb
	goto a0
a1:
	m.StepsLeft = b - 1
	ee = Fn5672(m, Z)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		aa = Y
		ab = Z
		ac = 2
		goto c
	}
	aF = ee
	goto a2
a3:
	m.StepsLeft = b - 1
	eh = Fn8500(m, y, Y, aF)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aa = Y
		ab = aF
		ac = 3
		goto c
	}
	goto g
a4:
	m.G0 = aD + 16
	bf = y
	goto m
J:
	ev = *(*int32)(unsafe.Add(a, _consts[57]))
	ad = ev
	goto K
L:
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	ae = z
	aH = ad
	af = ai
a6:
	eF = m.G1
	if eF == 2 {
		goto a7
	}
	aI = 0
a8:
	eM = m.G1
	bg = 0
	if base.B2i32(eM == bg)|base.B2i32(aI == bg) != 0 {
		goto a9
	}
ba:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aI == 1) != 0 {
		goto bb
	}
bc:
	eR = m.G1
	if eR == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e1 = m.G1
	if e1 == 1 {
		l = ad
		n = c
		o = z
		p = d
		q = h
		r = 5
		goto a
	}
	bk = bj
	goto M
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aG)))
	eD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ae = eC
	aH = eD
	af = eE
	goto a6
o:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bi
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ae
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = af
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bj = 0
	goto n
a7:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aI = eL
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn8498(m, ae)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bi = 0
		goto o
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	eP = Fn8501(m, ae, aH, af)
	a = m.M
	b = m.StepsLeft
	bh = 1
	eQ = m.G1
	if eQ == bh {
		bi = bh
		goto o
	}
	goto bc
bd:
	bj = af
	goto n
N:
	if aj != 0 {
		goto be
	}
	bl = 0
bf:
	e3 = *(*int32)(unsafe.Add(a, _consts[58]))
	aK = e3
	aL = bl
	goto O
be:
	bl = 6
	goto bf
P:
	e5 = m.G1
	if e5 == 2 {
		goto bg
	}
	ag = z
	aN = aK
	aO = aL
bh:
	fd = m.G1
	if fd == 2 {
		goto bi
	}
	aP = 0
bj:
	fk = m.G1
	bm = 0
	if base.B2i32(fk == bm)|base.B2i32(aP == bm) != 0 {
		goto bk
	}
bl:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aP == 1) != 0 {
		goto bm
	}
bn:
	fp = m.G1
	if fp == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fz = m.G1
	if fz == 1 {
		l = aK
		n = aL
		o = z
		p = d
		q = h
		r = 6
		goto a
	}
	goto Q
bg:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 12
	e9 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(aM)))
	fb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ag = fa
	aN = fb
	aO = fc
	goto bh
q:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bo
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ag
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aO
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 12
	goto p
bi:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aP = fj
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn8498(m, ag)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bo = 0
		goto q
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	fn = Fn8501(m, ag, aN, aO)
	a = m.M
	b = m.StepsLeft
	bn = 1
	fo = m.G1
	if fo == bn {
		bo = bn
		goto q
	}
	goto bn
R:
	m.StepsLeft = b
	return z
}
func Fn4452(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aj, ak, al, am, an, A, ao, ap, aq, K, L, p, ar, as, at int32
	var au, av, aw, ax, d, ay, az, N, B, O, aA, C, q, r, aB, c int32
	var aC, e, s, P, Q, aD, aE, aF, R, aG, aH, aI, f, t, g, aJ int32
	var S, T, aK, aL, aM, aN, aO, U, aP, aQ, u, V, aR, aS, aT, aU int32
	var aV, aW, aX, D, aY, aZ, a0, v, a1, W, a2, a3, w, a4, X, a5 int32
	var a6, Y, Z, a7, a8, a9, ba, bb, bc, aa, bd, be, bf, ab, bg, x int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, E, bq, br, bs, bt, bu, bv int32
	var bw, ac, bx, ad, by, F, bz, ae, bA, bB, bC, bD, bE, bF, bG, af int32
	var bH, bI, bJ, bK, bL, ag, bM, bN, G, H, I, bO, bP, bQ, y, h int32
	var i, bR, bS, z, bT, ah, bU, bV, bW, ai, bX, bY, j, k, l, n int32
	var bZ, b0, b1, b2, b3, b4, J, b5, b6, b7 int32
	_ = bU
	o = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	K = o
	L = o
	p = o
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	d = o
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	q = K
	r = L
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	f = q
	t = r
	g = p
m:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(d == S) != 0 {
		goto n
	}
	x = t
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	G = f
	H = x
	I = g
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	y = G
	h = H
	i = I
b:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	z = y
z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
D:
	bY = m.G1
	if bY == 0 {
		goto E
	}
	m.StepsLeft = b
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	K = ao
	L = aq
	p = ap
	goto g
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = n
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	m.StepsLeft = b
	return
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = ax
	goto i
j:
	az = m.G0
	N = az - 16
	m.G0 = N
	B = 0
	O = *(*int32)(unsafe.Add(a, _consts[59]))
	if O == B {
		C = B
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O+168)))
	if aA != 0 {
		C = B
		goto c
	}
	C = 1
c:
	q = N
	r = base.B2i32(C == 0)
	goto k
l:
	if r != 0 {
		G = q
		H = r
		I = p
		goto u
	}
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	aC = *(*int32)(unsafe.Add(a, _consts[50]))
	e = *(*int32)(unsafe.Add(a, uint32(aC+208)))
	if e == 0 {
		y = c
		h = e
		i = p
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if s&4 != 0 {
		y = c
		h = e
		i = s
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	aE = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if aD == aE {
		goto F
	}
	R = 0
G:
	aG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	if R != aH {
		y = c
		h = e
		i = s
		goto b
	}
	aI = s | 4
	*(*uint8)(unsafe.Add(a, uint32(c+84))) = uint8(aI)
	f = c
	t = e
	g = c + 76
	goto m
F:
	aF = *(*int32)(unsafe.Add(a, uint32(Q+48)))
	R = aF
	goto G
n:
	T = 0
	aK = m.G1
	if aK == 2 {
		goto H
	}
	u = t
	V = T
I:
	aR = m.G1
	if aR == 2 {
		goto J
	}
	D = T
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	v = V
M:
	a1 = m.G1
	W = 0
	if base.B2i32(a1 == W)|base.B2i32(D == W) != 0 {
		goto N
	}
	w = v
O:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(D == 1) != 0 {
		goto P
	}
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G1
	if bg == 1 {
		j = f
		k = t
		l = g
		n = 0
		goto a
	}
	x = ab
	goto o
H:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	u = aP
	V = aQ
	goto I
e:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = u
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	ab = 0
	goto d
J:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	D = aX
	goto K
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	m.StepsLeft = b - 1
	a0 = Fn6056(m, aZ)
	a = m.M
	b = m.StepsLeft
	v = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn6068(m, v)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		Y = v
		Z = 0
		goto e
	}
	w = a2
	goto O
P:
	m.StepsLeft = b - 1
	Fn6058(m, w, u)
	a = m.M
	b = m.StepsLeft
	X = 1
	a5 = m.G1
	if a5 == X {
		Y = w
		Z = X
		goto e
	}
	goto Q
R:
	ab = w
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	goto q
r:
	bj = m.G1
	if bj == 2 {
		goto S
	}
	E = f
T:
	bq = m.G1
	if bq == 2 {
		goto U
	}
	ac = 0
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	F = E
X:
	bz = m.G1
	ae = 0
	if base.B2i32(bz == ae)|base.B2i32(ac == ae) != 0 {
		goto Y
	}
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
ab:
	ag = 1
	bM = m.G1
	if bM == ag {
		j = f
		k = x
		l = g
		n = ag
		goto a
	}
	goto s
S:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	E = bp
	goto T
ac:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + af
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = F
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + af
	goto ab
U:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ac = bw
	goto V
W:
	ad = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = 6
	by = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	F = by
	goto X
Y:
	m.StepsLeft = b - 1
	Fn9661(m, F)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ac
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn4017(m, 16908978, 6712, 16823980, 16974527)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		j = G
		k = H
		l = I
		n = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bS = *(*int32)(unsafe.Add(a, _consts[60]))
	z = bS
	goto z
A:
	ah = 1
	m.StepsLeft = b - 1
	bU = Fn9814(m, 16998418, 34, ah, z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ah {
		j = z
		k = h
		l = i
		n = 3
		goto a
	}
	goto B
C:
	ai = 1
	m.StepsLeft = b - 1
	Fn9754(m, ai)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == ai {
		j = z
		k = h
		l = i
		n = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4480(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var i, C, D, E, F, G, j, H, I, J, K, b, t, u, v, L int32
	var N, O, P, Q, R, S, w, T, U, x, y, k, g, d, V, f int32
	var W, X, z, Y, Z, aa, p, ab, ac, ad, ae, l, q, af, ag, ah int32
	var n, ai, r, aj, ak, A, s, al, am, h, an, B, c, ao, ap, aq int32
	var ar, as, at, au, o, av, aw, ax int32
	i = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	b = l0
	t = i
	u = i
	v = i
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	w = i
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	k = t
	g = u
	d = v
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	f = k
k:
	W = m.G1
	if W == 0 {
		goto l
	}
m:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(w == z) != 0 {
		goto n
	}
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
q:
	aa = m.G1
	if aa == 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	A = f
u:
	s = A
v:
	al = m.G1
	if al == 0 {
		goto w
	}
	h = s
b:
	an = m.G1
	if an != 0 {
		goto x
	}
	B = 1
y:
	c = B
a:
	ao = m.G1
	if ao == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = H
	t = I
	u = K
	v = J
	goto e
A:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = e
	return 0
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	w = S
	goto g
h:
	U = m.G0
	x = U - 16
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	k = base.B2i32(y == 0)
	g = y
	d = x
	goto i
j:
	if k != 0 {
		h = k
		goto b
	}
	f = g & 31
	goto k
l:
	switch f {
	case 0, 26, 28, 29, 30:
		h = f
		goto b
	case 1:
		goto s
	case 2:
		goto q
	default:
		s = f
		goto v
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = 27
	goto m
n:
	m.StepsLeft = e - 1
	Fn4013(m, 16781800, d)
	a = m.M
	e = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto A
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = 1
	ab = *(*int32)(unsafe.Add(a, _consts[61]))
	if ab == b {
		c = p
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ac == 0 {
		h = p
		goto b
	}
	if g&8223 != 8194 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+68)))
	ae = *(*int32)(unsafe.Add(a, _consts[62]))
	if ad == ae {
		c = p
		goto a
	}
	l = 0
	q = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if q == l {
		n = l
		goto c
	}
	if q&3 != 0 {
		n = l
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af&31 != 2 {
		n = l
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+68)))
	n = base.B2i32(ah != b)
c:
	c = n
	goto a
B:
	c = 0
	goto a
t:
	r = 1
	aj = *(*int32)(unsafe.Add(a, _consts[63]))
	if aj == b {
		c = r
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	if ak == b {
		c = r
		goto a
	}
	A = r
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am == 0 {
		h = s
		goto b
	}
	c = 0
	goto a
x:
	B = h
	goto y
z:
	m.G0 = d + 16
	m.StepsLeft = e
	return c
}
func Fn4515(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, Z, aa, ab, ac, ad, j, ae, af, ag, ah, ai, k, d, G, H int32
	var e, aj, ak, al, am, an, ao, ap, t, aq, I, ar, p, u, as, v int32
	var b, at, au, J, K, av, q, w, aw, x, ax, ay, az, f, aA, L int32
	var y, z, N, O, A, aB, P, g, h, i, r, B, C, D, aC, Q int32
	var aD, aE, R, l, s, S, aF, aG, aH, E, F, aI, T, aJ, aK, U int32
	var V, W, X, Y, aL, aM, aN, aO, aP, aQ, n, aR, aS, aT int32
	var aU int64
	o = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	k = l0
	d = l1
	G = o
	H = o
	e = o
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	t = o
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	p = G
	u = H
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	r = k
	B = p
	C = u
	D = e
k:
	aC = m.G1
	Q = 0
	if base.B2i32(aC == Q)|base.B2i32(t == Q) != 0 {
		goto l
	}
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	R = r
	l = B
	s = C
	S = D
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	E = R
	F = S
q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
b:
	m.StepsLeft = c
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = ae
	d = af
	G = ag
	H = ah
	e = ai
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
	n = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = X
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	m.StepsLeft = c
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	t = ap
	goto g
h:
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	p = ar
	u = I
	goto i
j:
	if p != 0 {
		R = k
		l = p
		s = u
		S = e
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(v+16))))
	at = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		g = b
		h = at
		i = e
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	J = 0
	K = base.B2i32(au == J)
	if K == J {
		goto u
	}
	ay = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = ay
		h = K
		i = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	f = az
v:
	aU = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	L = base.I32_wrap_i64(int64(uint64(aU*base.I64_extend_i32_u(d-aA)) >> 48))
	y = int32(1) << (uint(L) % 32)
	z = f + int32(uint32(L)>>3)&8188 + 1852
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if y&N != 0 {
		g = f
		h = z
		i = y
		goto a
	}
	O = int32(int64(y) | int64(N))
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	A = f + 24
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	P = aB + 1
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(P)
	g = A
	h = P
	i = O
a:
	r = v
	B = g
	C = h
	D = i
	goto k
u:
	av = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = b
		h = av
		i = e
		goto a
	}
	q = 0
	w = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aw = *(*int32)(unsafe.Add(a, uint32(w+36)))
	x = base.B2i32(aw != v)
	ax = base.B2i32(base.B2i32(b&128 == q)&x == q)
	if base.B2i32(b&128 == q)&x == q {
		f = w
		goto v
	}
	g = w
	h = ax
	i = x
	goto a
l:
	m.StepsLeft = c - 1
	Fn4512(m, r, d)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		U = r
		V = B
		W = C
		X = D
		Y = 0
		goto c
	}
	goto m
n:
	m.StepsLeft = c
	return
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	E = aH
	F = aG
	goto q
r:
	m.StepsLeft = c - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, d, E)
	a = m.M
	c = m.StepsLeft
	T = 1
	aJ = m.G1
	if aJ == T {
		U = E
		V = l
		W = s
		X = F
		Y = T
		goto c
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	goto b
}
func Fn4647(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, av, aw, ax, ay, az, f, aA, aB, aC, aD, L, N, O, P, aE int32
	var aF, aG, aH, aI, aJ, aK, g, aL, aM, y, z, Q, A, R, aN, h int32
	var aO, i, aP, aQ, S, aR, aS, aT, aU, T, aV, U, aW, B, V, j int32
	var k, l, c, aX, n, aY, W, aZ, a0, X, a1, Y, a2, C, o, a3 int32
	var p, a4, d, a5, a6, a7, a8, a9, q, ba, bb, bc, bd, r, Z, aa int32
	var ab, be, bf, bg, bh, bi, bj, bk, ac, bl, bm, D, ad, ae, af, ag int32
	var ah, bn, s, bo, ai, t, aj, u, bp, ak, bq, al, am, an, ao, ap int32
	var br, E, F, bs, aq, bt, bu, bv, bw, bx, by, bz, bA, v, bB, bC int32
	var bD, ar, bE, bF, bG, as, G, bH, bI, bJ, at, bK, bL, bM, w, bN int32
	var bO, H, bP, au, bQ, bR, I, J, K, bS, bT, bU, bV, bW, bX, x int32
	var bY, bZ, b0 int32
	e = 0
	av = m.G1
	if av == 2 {
		goto h
	}
	L = l0
	N = e
	O = e
	P = e
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	g = e
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	j = L
	k = N
	l = O
	c = P
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	n = k
o:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(g == W) != 0 {
		goto p
	}
q:
	a0 = m.G1
	if a0 == 0 {
		goto a
	}
	X = n
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	C = X
	o = l
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	p = C
v:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	as = p
z:
	G = as
A:
	bH = m.G1
	if bH == 0 {
		goto B
	}
C:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	bL = m.G1
	if bL == 0 {
		goto F
	}
a:
	bR = m.G1
	if bR == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = aA
	N = aB
	O = aD
	P = aC
	goto i
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = K
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	m.StepsLeft = b
	return 0
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g = aK
	goto k
l:
	aM = m.G0
	y = aM - 16
	m.G0 = y
	z = 0
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
	if Q == z {
		goto H
	}
	h = Q
I:
	if h != 0 {
		goto J
	}
K:
	i = h
c:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aP == 1 {
		goto L
	}
M:
	if i == 0 {
		goto N
	}
	T = i + 328
O:
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aV
P:
	B = U
Q:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(B+16))))
	j = B
	k = V
	l = base.B2i32(V&64 == 0)
	c = y
	goto m
R:
	aW = *(*int32)(unsafe.Add(a, uint32(h+328)))
	B = aW
	goto Q
H:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = A
	if A == 0 {
		i = z
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if R == 0 {
		i = z
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(R+12)))
	h = aN
	goto I
J:
	aO = *(*int32)(unsafe.Add(a, _consts[66]))
	if aO == 0 {
		goto R
	}
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, _consts[50]))
	S = aQ + 616
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	if aR != 0 {
		T = S
		goto O
	}
	goto M
N:
	aS = *(*int32)(unsafe.Add(a, _consts[50]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+328)))
	U = aU
	goto P
n:
	if l != 0 {
		X = k
		goto r
	}
	n = int32(uint32(k&128) >> 7)
	goto o
p:
	m.StepsLeft = b - 1
	Fn4714(m, j, n)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		I = n
		J = l
		K = 0
		goto b
	}
	goto q
s:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	a2 = *(*int32)(unsafe.Add(a, _consts[46]))
	C = Y
	o = a2
	goto t
u:
	if o != 0 {
		G = C
		goto A
	}
	p = c + 8
	goto v
w:
	d = 0
	a5 = m.G1
	if a5 == 2 {
		goto S
	}
	r = p
	Z = d
	aa = d
	ab = d
T:
	be = m.G1
	if be == 2 {
		goto U
	}
	ac = d
V:
	bl = m.G1
	if bl == 0 {
		goto W
	}
	ai = d
	t = Z
	aj = aa
	u = ab
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
	F = aj
Z:
	bs = m.G1
	aq = 0
	if base.B2i32(bs == aq)|base.B2i32(ac == aq) != 0 {
		goto aa
	}
d:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
e:
	ar = 1
	bE = m.G1
	if bE == ar {
		I = p
		J = o
		K = ar
		goto b
	}
	goto x
S:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = ba
	Z = bd
	aa = bb
	ab = bc
	goto T
ac:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	goto e
U:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ac = bk
	goto V
W:
	bm = m.G0
	D = bm - 16
	m.G0 = D
	ad = *(*int32)(unsafe.Add(a, _consts[50]))
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	if ae != 0 {
		s = ae
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = af
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if ah == ag {
		s = ag
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	s = bn
f:
	bo = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	ai = base.B2i32(s != bo)
	t = D
	aj = s
	u = ad
	goto X
Y:
	if ai == 0 {
		goto ad
	}
	am = *(*int32)(unsafe.Add(a, _consts[46]))
	if am != 0 {
		E = am
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if ap == ao {
		E = ao
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	E = br
g:
	F = E
	goto Z
ad:
	ak = u + 48
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bq + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	goto d
aa:
	m.StepsLeft = b - 1
	Fn9086(m, F, u, r)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ac
	}
	goto d
ab:
	m.G0 = t + 16
	goto e
y:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = bG
	goto z
B:
	bI = *(*int32)(unsafe.Add(a, _consts[46]))
	if bI == 0 {
	}
	goto C
D:
	at = 1
	m.StepsLeft = b - 1
	Fn4714(m, j, at)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == at {
		I = G
		J = o
		K = 2
		goto b
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	bM = *(*int32)(unsafe.Add(a, _consts[46]))
	if bM != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[50]))
	bN = *(*int32)(unsafe.Add(a, uint32(w+184)))
	bO = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if bN == bO {
	}
	H = w + 48
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	au = bP - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(c+12))) = au
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if bQ == 0 {
		goto ae
	}
af:
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(w+44))) = 0
	goto af
G:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
}
func Fn4725(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bQ, bR, bS, bT, bU, B, bV, bW, bX, c, C, X, bY, bZ, b0 int32
	var b1, b2, b3, b4, D, b5, b6, Y, d, Z, b7, b8, aa, b9, ca, cb int32
	var cc, ab, k, cd, ce, cf, cg, ch, l, ci, cj, ck, cl, cm, e, E int32
	var ac, ad, F, cn, co, cp, cq, cr, cs, ct, G, cu, ae, q, i, cv int32
	var af, cw, ag, cx, ah, r, s, H, cy, ai, aj, I, t, cz, ak, J int32
	var cA, al, cB, cC, K, cD, cE, am, cF, an, ao, ap, aq, L, cG, cH int32
	var u, ar, as, at, au, cI, cJ, av, cK, aw, cL, ax, ay, az, aA, aB int32
	var aC, cM, cN, cO, cP, cQ, cR, n, cS, cT, cU, N, cV, O, cW, j int32
	var cX, aD, cY, cZ, aE, aF, aG, v, c0, P, c1, aH, Q, aI, o, c2 int32
	var c3, aJ, c4, aK, f, c5, aL, aM, aN, aO, c6, c7, c8, c9, da, db int32
	var R, dc, dd, de int32
	var S, aP, p, aQ, aR, T, aS, aT, aU, aV, aW, df, dg, aX, aY, U int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, V, a8, a9, ba, bb, bc, bd int64
	var g, dh, be, di, bf, dj, bg, dk, bh, dl, bi, dm, bj, dn, W, bk int64
	var w, bl, bm, x, bn, h, bo, bp, y, bq, br, bs, bt, z, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM int64
	var bN, bO, bP float64
	A = 0
	bQ = m.G1
	if bQ == 2 {
		goto n
	}
	c = l0
	C = l1
	X = A
o:
	bY = m.G1
	if bY == 2 {
		goto p
	}
	D = A
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	d = X
	Z = A
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
u:
	cc = m.G1
	ab = 0
	if base.B2i32(cc == ab)|base.B2i32(D == ab) != 0 {
		goto v
	}
	O = c
w:
	cW = m.G1
	if cW == 0 {
		f = O
		goto a
	}
	j = O
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	P = j
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	o = P
c:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(D == 1) != 0 {
		goto B
	}
	aK = o
C:
	f = aK
a:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = bV
	C = bW
	X = bX
	goto o
d:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aO
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	m.StepsLeft = b
	return 0
p:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	D = b4
	goto q
r:
	b6 = m.G0
	Y = b6 - 32
	m.G0 = Y
	d = Y
	Z = base.B2i32(c == 0)
	goto s
t:
	if Z != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = b8 & 31
E:
	switch aa - 4 {
	case 0:
		P = c
		goto z
	case 1:
	default:
		o = c
		goto c
	case 6:
		j = c
		goto x
	case 13, 14, 15, 17:
		goto f
	case 16:
		goto F
	}
	goto u
f:
	cb = *(*int32)(unsafe.Add(a, _consts[67]))
	S = base.I64_extend_i32_u(cb+c) + 2198850233
	aP = 0
	p = 32
	aQ = 772520036
	aR = int64(uint64(S) >> (uint(p) % 64))
	T = 4294967295
	aS = 3924458997
	aT = S & T
	aU = aS * aT
	aV = int64(uint64(aU)>>(uint(p)%64)) + aS*aR
	aW = aT*aQ + aV&T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S*aP + aP + aQ*aR + int64(uint64(aV)>>(uint(p)%64)) + int64(uint64(aW)>>(uint(p)%64))
	*(*int64)(unsafe.Add(a, uint32(d))) = aU&T | aW<<(uint(p)%64)
	df = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(d)))
	f = base.I32_wrap_i64(df ^ dg)
	goto a
F:
	if c&255 == 14 {
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = int32(uint32(ca) >> 1)
	goto a
e:
	switch base.I32_rotl(c, int32(31)) {
	case 0, 1, 3:
		goto f
	default:
	case 5:
		o = c
		goto c
	}
	aa = c&1 | 20
	goto E
G:
	b9 = *(*int32)(unsafe.Add(a, _consts[67]))
	f = b9 + int32(uint32(c)>>12)
	goto a
v:
	k = 0
	cd = m.G1
	if cd == 2 {
		goto H
	}
	e = c
	E = k
	ac = k
	ad = k
	F = k
I:
	cn = m.G1
	if cn == 2 {
		goto J
	}
	G = k
K:
	cu = m.G1
	if cu == 0 {
		goto L
	}
	q = ac
	i = ad
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	ah = k
	r = E
	s = q
	H = F
O:
	cy = m.G1
	if cy == 0 {
		goto P
	}
	I = i
	t = H
Q:
	cz = m.G1
	if t != 0 {
		goto R
	}
	ak = 1
S:
	J = 0
	cA = m.G1
	if base.B2i32(cA == J)|base.B2i32(G == J) != 0 {
		goto T
	}
	al = J
U:
	if al != 0 {
		goto V
	}
	K = I
W:
	cD = m.G1
	if cD == 0 {
		goto X
	}
	an = e
	ao = t
Y:
	ap = an
	aq = K
	L = ao
Z:
	cG = m.G1
	if cG == 0 {
		goto aa
	}
	u = ap
	ar = r
	as = s
	at = aq
	au = L
ab:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(G == 1) != 0 {
		goto ac
	}
	aw = u
ad:
	cL = m.G1
	if cL == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cV = m.G1
	if cV == 1 {
		aN = c
		aO = 0
		goto d
	}
	O = N
	goto w
H:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = ci
	E = cm
	ac = cj
	ad = ck
	F = cl
	goto I
g:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aC
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ay
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	N = 0
	goto b
J:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	G = ct
	goto K
L:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	q = base.B2i32(ae&65536 == 0)
	i = ae
	goto M
N:
	if q != 0 {
		u = e
		ar = E
		as = q
		at = i
		au = F
		goto ab
	}
	af = e + 16
	if i&8192 != 0 {
		goto af
	}
	ag = af
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ah = base.B2i32(uint32(i&532676608) < 12582912)
	r = cx
	s = ag
	H = 1
	goto O
af:
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = cw
	goto ag
P:
	if ah != 0 {
		ap = e
		aq = i
		L = H
		goto Z
	}
	ai = 127
	aj = int32(uint32(i)>>22) & ai
	I = aj
	t = base.B2i32(aj != ai)
	goto Q
R:
	ak = cz
	goto S
T:
	al = ak
	goto U
V:
	m.StepsLeft = b - 1
	cB = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ax = e
		ay = r
		az = s
		aA = I
		aB = t
		aC = 0
		goto g
	}
	K = cB
	goto W
X:
	m.StepsLeft = b - 1
	cE = Fn3575(m, K)
	a = m.M
	b = m.StepsLeft
	am = cE + 12
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = cF
	goto Y
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(L+(r+s))))
	N = cH
	goto b
ac:
	m.StepsLeft = b - 1
	cJ = Fn7529(m, u)
	a = m.M
	b = m.StepsLeft
	av = 1
	cK = m.G1
	if cK == av {
		ax = u
		ay = ar
		az = as
		aA = at
		aB = au
		aC = av
		goto g
	}
	aw = cJ
	goto ad
ae:
	N = aw
	goto b
y:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if aD&16384 == 0 {
		goto ah
	}
	aE = j + 12
	aF = int32(uint32(aD)>>15) & 511
ai:
	m.StepsLeft = b - 1
	aG = Fn6781(m, aE, aF<<2)
	a = m.M
	b = m.StepsLeft
	v = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	f = ((int32(uint32(aG)>>(uint(v)%32))&1073741824|(int32(uint32(c0)>>13)&v^aG&1073741823))<<(uint(v)%32) | v) >> 1
	goto a
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aE = cY
	aF = cZ
	goto ai
A:
	bN = *(*float64)(unsafe.Add(a, uint32(P+12)))
	bO = float64(0)
	if base.F64_eq(bN, bO) != 0 {
		goto aj
	}
	bP = bN
ak:
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bP
	aX = *(*int64)(unsafe.Add(a, _consts[68]))
	aH = d + 32
	aY = *(*int64)(unsafe.Add(a, _consts[69]))
	Q = d + 24
	U = aY ^ 7237128888997146477
	aZ = aX ^ 7816392313619706465
	a0 = aX ^ 8317987319222330741
	a1 = aY ^ 8387220255154660723
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(Q)))
	a3 = a2 ^ a1
	a4 = a3 + aZ
	a5 = U + a0
	a6 = a5 ^ base.I64_rotl(U, int64(13))
	a7 = a4 + a6
	V = a7 ^ base.I64_rotl(a6, int64(17))
	a8 = base.I64_rotl(a3, int64(16)) ^ a4
	a9 = 32
	ba = a8 + base.I64_rotl(a5, a9)
	bb = base.I64_rotl(a8, int64(21)) ^ ba
	bc = base.I64_rotl(a7, a9)
	bd = a2 ^ ba
	aI = Q + 8
	if aI != aH {
		Q = aI
		U = V
		aZ = bc
		a0 = bd
		a1 = bb
		goto al
	}
	g = base.I64_extend_i32_u(int32(8)) << 56
	switch int32(-1) {
	case 0:
		bj = g
		goto h
	case 1:
		bi = g
		goto i
	case 2:
		bh = g
		goto j
	case 3:
		bg = g
		goto k
	case 4:
		bf = g
		goto l
	case 5:
		be = g
		goto m
	case 6:
		goto am
	default:
		W = g
	}
an:
	bk = W ^ bb
	w = 16
	bl = bc + bk
	bm = base.I64_rotl(bk, w) ^ bl
	x = 21
	bn = V + bd
	h = 32
	bo = bm + base.I64_rotl(bn, h)
	bp = base.I64_rotl(bm, x) ^ bo
	y = 13
	bq = bn ^ base.I64_rotl(V, y)
	br = bl + bq
	bs = base.I64_rotl(br, h) ^ 255 + bp
	bt = base.I64_rotl(bp, w) ^ bs
	z = 17
	bu = br ^ base.I64_rotl(bq, z)
	bv = bu + (W ^ bo)
	bw = base.I64_rotl(bv, h) + bt
	bx = base.I64_rotl(bt, x) ^ bw
	by = bv ^ base.I64_rotl(bu, y)
	bz = by + bs
	bA = base.I64_rotl(bz, h) + bx
	bB = base.I64_rotl(bx, w) ^ bA
	bC = base.I64_rotl(by, z) ^ bz
	bD = bC + bw
	bE = base.I64_rotl(bD, h) + bB
	bF = base.I64_rotl(bB, x) ^ bE
	bG = base.I64_rotl(bC, y) ^ bD
	bH = bG + bA
	bI = base.I64_rotl(bH, h) + bF
	bJ = base.I64_rotl(bG, z) ^ bH
	bK = base.I64_rotl(bJ, y) ^ (bJ + bE)
	bL = bK + bI
	bM = base.I64_rotl(base.I64_rotl(bF, w)^bI, x) ^ base.I64_rotl(bK, z) ^ base.I64_rotl(bL, h) ^ bL
	f = base.I32_wrap_i64(int64(uint64(bM)>>(uint(h)%64)) ^ bM)
	goto a
aj:
	bP = bO
	goto ak
h:
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(aH))))
	W = bj | dn
	goto an
i:
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(d+33))))
	bj = dm<<8 | bi
	goto h
j:
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(d+34))))
	bi = dl<<16 | bh
	goto i
k:
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(d+35))))
	bh = dk<<24 | bg
	goto j
l:
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(d+36))))
	bg = dj<<32 | bf
	goto k
m:
	di = int64(*(*uint8)(unsafe.Add(a, uint32(d+37))))
	bf = di<<40 | be
	goto l
am:
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(d+38))))
	be = dh<<48 | g
	goto m
B:
	m.StepsLeft = b - 1
	c3 = m.T0[C].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	c4 = m.G1
	if c4 == aJ {
		aN = o
		aO = aJ
		goto d
	}
	aK = c3
	goto C
D:
	m.G0 = d + 32
	aL = 0
	if f <= aL {
		goto ao
	}
	aM = aL
ap:
	m.StepsLeft = b
	return f&1073741823 | aM
ao:
	aM = -1073741824
	goto ap
}
func Fn4770(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aj, ak, al, am, an, A, ao, ap, aq, i, O, B, ar, as, at int32
	var au, av, aw, ax, d, ay, az, P, C, Q, aA, aB, p, aC, aD, D int32
	var R, aE, S, aF, aG, q, T, U, aH, V, r, E, aI, W, s, aJ int32
	var aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, t, F, G, H, I int32
	var X, aU, aV, aW, aX, aY, aZ, a0, Y, a1, a2, J, a3, Z, a4, a5 int32
	var aa, a6, a7, a8, a9, ba, bb, bc, f, bd, be, bf, ab, bg, K, bh int32
	var c, ac, g, bi, j, bj, bk, u, v, ad, ae, bl, af, bm, bn, bo int32
	var ag, w, bp, bq, ah, h, br, ai, bs, bt, bu, bv, x, bw, bx, L int32
	var by, y, bz, bA, bB, k, l, n, o, bC, bD, bE, bF, bG, bH, N int32
	var bI, bJ, bK int32
	z = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	i = l0
	O = z
	B = z
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	d = z
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	p = O
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	r = p
	E = B
l:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(d == W) != 0 {
		goto m
	}
	K = i
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	c = K
	ac = r
	g = E
p:
	bi = m.G1
	if bi != 0 {
		goto q
	}
	j = base.B2i32(c == 0)
r:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto s
	}
	if j != 0 {
		y = j
		goto b
	}
	if c&3 != 0 {
		y = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		y = u
		goto b
	}
	v = u
	ad = base.B2i32(u&16415 != 16389)
t:
	if ad != 0 {
		goto u
	}
	ae = 1
v:
	if ae != 0 {
		goto w
	}
	w = v
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	h = w
z:
	br = m.G1
	if h != 0 {
		goto A
	}
	ai = 1
B:
	if ai == 0 {
		L = h
		goto c
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
D:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	x = h
F:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	L = x
c:
	by = m.G1
	if by == 0 {
		goto I
	}
	y = L
b:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = ao
	O = aq
	B = ap
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = o
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = n
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 12
	m.StepsLeft = b
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = ax
	goto h
i:
	az = m.G0
	P = 16
	C = az - P
	m.G0 = C
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aA = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aB = Fn8588(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + P
	p = base.B2i32(aB != 0)
	goto j
k:
	if p != 0 {
		c = i
		ac = p
		g = B
		goto p
	}
	aD = m.G0
	D = aD - 16
	m.G0 = D
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	S = Fn8605(m, aE)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto M
	}
	q = 0
N:
	m.G0 = D + 16
	T = 0
	U = base.B2i32(q&1 == T)
	if U == T {
		goto O
	}
	m.StepsLeft = b - 1
	aH = Fn7945(m, q)
	a = m.M
	b = m.StepsLeft
	V = aH
P:
	r = V
	E = U
	goto l
M:
	aF = *(*int32)(unsafe.Add(a, uint32(S+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	q = aG
	goto N
O:
	V = q<<8 | 14
	goto P
m:
	s = 0
	aJ = m.G1
	if aJ == 2 {
		goto Q
	}
	t = i
	F = r
	G = s
	H = s
	I = 2622
	X = s
R:
	aU = m.G1
	if aU == 2 {
		goto S
	}
	Y = s
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
	J = X
V:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(Y == Z) != 0 {
		goto W
	}
	aa = t
X:
	a6 = m.G1
	if a6 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G1
	if bg == 1 {
		k = i
		l = r
		n = E
		o = 0
		goto a
	}
	K = ab
	goto n
Q:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = aO
	F = aP
	G = aQ
	H = aR
	I = aS
	X = aT
	goto R
Z:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	ab = 0
	goto d
S:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Y = a0
	goto T
U:
	m.StepsLeft = b - 1
	a2 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	J = a2
	goto V
W:
	m.StepsLeft = b - 1
	a4 = Fn3843(m, t, F, G, H, I, J)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto Z
	}
	aa = a4
	goto X
Y:
	ab = aa
	goto d
o:
	m.StepsLeft = b
	return K
q:
	j = ac
	goto r
s:
	v = j
	ad = g
	goto t
u:
	ae = bj
	goto v
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
ab:
	bn = m.G1
	if bn != 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = bo
ad:
	w = ag
	goto x
aa:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	bm = m.G1
	if bm == af {
		k = c
		l = v
		n = g
		o = af
		goto a
	}
	goto ab
ac:
	ag = v
	goto ad
y:
	if w&32768 != 0 {
		goto ae
	}
	ah = int32(uint32(w)>>16) & 15
af:
	h = base.B2i32(ah == 0)
	goto z
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = bq
	goto af
A:
	ai = br
	goto B
C:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2623, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		k = c
		l = h
		n = g
		o = 2
		goto a
	}
	goto D
E:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&-33521664 != 32768 {
		L = h
		goto c
	}
	x = c + 16
	goto F
G:
	m.StepsLeft = b - 1
	Fn7491(m, x)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		k = c
		l = x
		n = g
		o = 3
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return c
J:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = c
		l = y
		n = g
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4812(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, n, Y, L, N int32
	var O, aU, aV, aW, aX, aY, aZ, a0, o, a1, a2, Z, P, aa, a3, a4 int32
	var t, a5, ab, a6, ac, a7, a8, Q, a9, c, ba, ad, p, u, bb, ae int32
	var R, bc, af, ag, ah, S, v, bd, T, be, w, bf, ai, d, x, q int32
	var bg, y, bh, bi, bj, bk, bl, g, bm, bn, bo, bp, bq, br, h, z int32
	var A, aj, ak, al, bs, bt, bu, bv, bw, bx, by, U, bz, bA, B, am int32
	var an, bB, bC, bD, C, r, V, bE, ao, ap, bF, bG, e, bH, bI, aq int32
	var i, W, D, X, bJ, ar, as, at, au, bK, av, aw, ax, ay, az, bL int32
	var aA, bM, bN, aB, aC, aD, aE, aF, bO, bP, bQ, bR, bS, bT, j, bU int32
	var bV, bW, aG, aH, bX, f, bY, E, bZ, b0, b1, b2, b3, b4, b5, aI int32
	var aJ, b6, F, G, H, I, J, K, b7, b8, b9, ca, cb, cc, s, cd int32
	var ce, cf int32
	k = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	n = l0
	Y = k
	L = k
	N = k
	O = k
j:
	aU = m.G1
	if aU == 2 {
		goto k
	}
	o = k
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	t = Y
n:
	a5 = m.G1
	if t != 0 {
		goto o
	}
	ab = 1
p:
	if ab != 0 {
		goto q
	}
	c = n
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	S = t
	v = N
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	d = S
	x = L
	q = O
v:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	f = v
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	E = x
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
B:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
c:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
	aI = c
G:
	aJ = aI
H:
	b6 = m.G1
	if b6 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aP
	Y = aQ
	L = aR
	N = aT
	O = aS
	goto j
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = K
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = J
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	m.StepsLeft = b
	return 0
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	o = a0
	goto l
m:
	a2 = m.G0
	Z = 16
	P = a2 - Z
	m.G0 = P
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	a4 = Fn8588(m, a3)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + Z
	t = base.B2i32(base.B2i32(a4 != 0) == 0)
	goto n
o:
	ab = a5
	goto p
q:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(o == ac) != 0 {
		goto J
	}
	Q = n
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	c = Q
	goto r
J:
	m.StepsLeft = b - 1
	a7 = Fn4898(m, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		F = n
		G = t
		H = L
		I = N
		J = O
		K = 0
		goto a
	}
	Q = a7
	goto K
L:
	m.StepsLeft = b
	return Q
s:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	p = c + 4
b:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto M
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bb&8220 != 0 {
		goto N
	}
	af = u
O:
	ag = af
P:
	ah = *(*int32)(unsafe.Add(a, _consts[70]))
	S = base.B2i32(ag == ah)
	v = ah
	goto t
e:
	switch c {
	case 0:
		p = 18725124
		goto b
	default:
	case 2:
		goto Q
	case 6:
		goto R
	}
	if c&1 != 0 {
		goto S
	}
	ad = 18726620
T:
	p = ad
	goto b
R:
	p = 18725120
	goto b
Q:
	p = 18725116
	goto b
S:
	ad = 18725052
	goto T
M:
	ag = 0
	goto P
N:
	ae = u
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if bc&8220 != 0 {
		ae = R
		goto U
	}
	af = R
	goto O
u:
	if S != 0 {
		aJ = c
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&32768 != 0 {
		goto V
	}
	w = int32(uint32(T)>>16) & 15
W:
	bf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 4 < uint32(w) {
		goto f
	}
	if uint32(w) <= 2 {
		goto f
	}
	ai = w<<3 + 20
X:
	d = bf
	x = ai
	q = T&16384 | 8
	goto v
V:
	be = *(*int32)(unsafe.Add(a, uint32(c+28)))
	w = be
	goto W
f:
	ai = 40
	goto X
w:
	y = 0
	bh = m.G1
	if bh == 2 {
		goto Y
	}
	h = v
	z = q
	A = x
	aj = y
	ak = y
	al = y
Z:
	bs = m.G1
	if bs == 2 {
		goto aa
	}
	U = y
ab:
	bz = m.G1
	if bz == 0 {
		goto ac
	}
	C = aj
	r = ak
	V = al
ad:
	bE = m.G1
	ao = 0
	if base.B2i32(bE == ao)|base.B2i32(U == ao) != 0 {
		goto ae
	}
	e = A
af:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto ag
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if e&3 != 0 {
		W = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&31 != 26 {
		W = i
		goto d
	}
	if i&127002 == 53274 {
		W = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -131078
	as = i
	at = aq
	au = r
ah:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	av = as
	aw = at
	ax = au
	ay = base.B2i32(bK&64 == 0)
ai:
	if ay != 0 {
		goto aj
	}
	az = 1
ak:
	if az != 0 {
		goto al
	}
am:
	bN = m.G1
	if bN == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = 1
	bX = m.G1
	if bX == aH {
		F = c
		G = d
		H = x
		I = v
		J = q
		K = aH
		goto a
	}
	f = aG
	goto x
Y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bm
	z = br
	A = bn
	aj = bo
	ak = bp
	al = bq
	goto Z
h:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aF
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	aG = 0
	goto g
aa:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	U = by
	goto ab
ac:
	bA = m.G0
	B = bA - 16
	m.G0 = B
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = am
	an = 12
	bB = *(*int32)(unsafe.Add(a, uint32(am+28)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+an)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+328)))
	C = B
	r = bD
	V = B + an
	goto ad
ae:
	ap = 1
	m.StepsLeft = b - 1
	bF = Fn4460(m, r, h, z, ap, A, V)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == ap {
		aB = h
		aC = z
		aD = A
		aE = r
		aF = 0
		goto h
	}
	e = bF
	goto af
ag:
	av = h
	aw = z
	ax = r
	ay = h
	goto ai
d:
	D = int32(uint32(aq-12) >> 2)
	X = 127
	bJ = base.B2i32(uint32(D) < uint32(X))
	if uint32(D) < uint32(X) {
		goto ao
	}
	ar = X
ap:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ar<<19 | 1610612736
	as = W
	at = D
	au = bJ
	goto ah
ao:
	ar = D
	goto ap
aj:
	az = bH
	goto ak
al:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(U == 1) != 0 {
		goto aq
	}
ar:
	goto am
aq:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bM = m.G1
	if bM == aA {
		aB = av
		aC = aw
		aD = e
		aE = ax
		aF = aA
		goto h
	}
	goto ar
an:
	m.G0 = C + 16
	aG = e
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = d
	E = base.B2i32(d == 0)
	goto z
A:
	if E != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn4467(m, f, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		F = c
		G = d
		H = E
		I = f
		J = q
		K = 2
		goto a
	}
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 0
	goto E
F:
	m.StepsLeft = b - 1
	b4 = Fn4746(m, f, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		F = c
		G = d
		H = E
		I = f
		J = q
		K = 3
		goto a
	}
	aI = b4
	goto G
I:
	m.StepsLeft = b
	return aJ
}
func Fn4832(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, b, d, S, T int32
	var v, an, ao, ap, aq, ar, as, at, f, au, av, U, j, e, aw, I int32
	var J, w, K, ax, V, L, ay, W, az, aA, x, g, aB, aC, X, aD int32
	var N, aE, y, aF, z, Y, Z, k, A, B, aG, aH, aI, O, h, C int32
	var aJ, aK, aa, P, ab, aL, aM, Q, R, aN, aO, aP, ac, D, E, l int32
	var aQ, n, F, G, H, aR, aS, aT, o, p, q, r, s, aU, aV, aW int32
	var aX, aY, aZ, t, a0, a1, a2 int32
	u = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	b = l0
	d = l1
	S = u
	T = u
	v = u
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	f = u
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	j = S
	e = T
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	w = j
	K = v
l:
	ax = m.G1
	if w != 0 {
		goto m
	}
	V = 1
n:
	L = 0
	ay = m.G1
	if base.B2i32(ay == L)|base.B2i32(f == L) != 0 {
		goto o
	}
	W = L
p:
	if W != 0 {
		goto q
	}
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	x = w
	g = K
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	N = x
v:
	aE = m.G1
	if aE != 0 {
		goto w
	}
	y = base.B2i32(N == 0)
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	k = b
	A = d
	B = y
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	aI = m.G1
	if aI == 0 {
		D = k
		E = A
		l = B
		goto b
	}
	O = k
	h = A
	C = B
d:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	R = O
D:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	ac = C
F:
	D = R
	E = h
	l = ac
b:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	n = D
	F = E
	G = l
	H = g
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = ai
	d = am
	S = aj
	T = ak
	v = al
	goto f
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = s
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
	m.StepsLeft = c
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	f = at
	goto h
i:
	av = m.G0
	U = av - 16
	m.G0 = U
	j = base.B2i32(b == 0)
	e = U
	goto j
k:
	if j != 0 {
		n = b
		F = d
		G = j
		H = v
		goto c
	}
	if b&3 != 0 {
		n = b
		F = d
		G = j
		H = v
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = I & 2048
	if J != 0 {
		n = b
		F = d
		G = I
		H = J
		goto c
	}
	w = base.B2i32(I&16415 != 16389)
	K = J
	goto l
m:
	V = ax
	goto n
o:
	W = V
	goto p
q:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		o = b
		p = d
		q = w
		r = K
		s = 0
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	x = e + 12
	g = e + 8
	goto t
u:
	m.StepsLeft = c - 1
	aC = Fn4767(m, b, x, g)
	a = m.M
	c = m.StepsLeft
	X = 1
	aD = m.G1
	if aD == X {
		o = b
		p = d
		q = x
		r = g
		s = X
		goto a
	}
	N = aC
	goto v
w:
	y = N
	goto x
y:
	if y != 0 {
		O = b
		h = d
		C = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z == 10 {
		O = b
		h = d
		C = z
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = base.B2i32(Y&-33521664 != 32768)
	if Y&-33521664 != 32768 {
		D = b
		E = Z
		l = z
		goto b
	}
	k = b + 16
	A = Z
	B = z
	goto z
A:
	m.StepsLeft = c - 1
	Fn7491(m, k)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		o = k
		p = A
		q = B
		r = g
		s = 2
		goto a
	}
	goto B
C:
	aK = m.G0
	aa = 16
	P = aK - aa
	m.G0 = P
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ab
	aL = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = c - 1
	aM = Fn8588(m, aL)
	a = m.M
	c = m.StepsLeft
	m.G0 = P + aa
	Q = base.B2i32(aM != 0)
	if Q != 0 {
		R = Q
		goto D
	}
	D = Q
	E = h
	l = 2
	goto b
E:
	m.StepsLeft = c - 1
	aO = Fn8777(m, h)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = R
		p = h
		q = C
		r = g
		s = 3
		goto a
	}
	ac = aO
	goto F
G:
	m.G0 = e + 16
	m.StepsLeft = c
	return l
H:
	m.StepsLeft = c - 1
	Fn4103(m, n)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		o = n
		p = F
		q = G
		r = H
		s = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4840(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, aN, d, V, W, K int32
	var n, aO, aP, aQ, aR, aS, aT, aU, o, aV, X, s, L, aW, N, p int32
	var aX, Y, t, f, u, aY, Z, v, aZ, a0, a1, a2, a3, g, a4, a5 int32
	var a6, a7, a8, a9, h, w, x, aa, ab, ac, ba, bb, bc, bd, be, bf int32
	var bg, O, bh, bi, y, ad, ae, bj, bk, bl, z, q, P, bm, af, ag int32
	var bn, bo, e, bp, bq, ah, i, Q, A, R, br, ai, aj, ak, al, bs int32
	var am, an, ao, ap, aq, bt, ar, bu, bv, as, at, au, av, aw, bw, bx int32
	var by, bz, bA, bB, j, bC, bD, bE, ax, bF, c, bG, B, bH, bI, ay int32
	var C, D, bJ, bK, az, bL, bM, bN, S, T, bO, bP, bQ, aA, aB, aC int32
	var aD, bR, bS, U, bT, bU, bV, E, F, G, H, I, J, bW, bX, bY int32
	var bZ, b0, b1, r, b2, b3, b4 int32
	_ = bK
	k = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	V = k
	W = k
	K = k
	n = k
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	o = k
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	s = V
	L = W
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	t = s
	f = L
	u = K
m:
	aY = m.G1
	Z = 0
	if base.B2i32(aY == Z)|base.B2i32(o == Z) != 0 {
		goto n
	}
	c = t
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	B = u
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	C = B
	D = n
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
w:
	S = C
	T = D
x:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
	aA = c
	aB = f
	aC = S
	aD = T
B:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	U = d
D:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aJ
	V = aN
	W = aK
	K = aL
	n = aM
	goto g
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = J
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = I
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	o = aU
	goto i
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	s = X
	L = X & 32768
	goto k
l:
	if L == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if N < 0 {
		aA = s
		aB = N
		aC = K
		aD = n
		goto B
	}
	p = N
I:
	aX = *(*int32)(unsafe.Add(a, _consts[70]))
	if 4 < uint32(p) {
		goto c
	}
	if uint32(p) <= 2 {
		goto c
	}
	Y = p<<3 + 20
J:
	t = aX
	f = p
	u = Y
	goto m
H:
	p = int32(uint32(s)>>16) & 15
	goto I
c:
	Y = 40
	goto J
n:
	v = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	h = t
	w = 8
	x = u
	aa = v
	ab = v
	ac = v
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	O = v
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	z = aa
	q = ab
	P = ac
P:
	bm = m.G1
	af = 0
	if base.B2i32(bm == af)|base.B2i32(O == af) != 0 {
		goto Q
	}
	e = x
R:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto S
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if e&3 != 0 {
		Q = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&31 != 26 {
		Q = i
		goto b
	}
	if i&127002 == 53274 {
		Q = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -131078
	aj = i
	ak = ah
	al = q
T:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	am = aj
	an = ak
	ao = al
	ap = base.B2i32(bs&64 == 0)
U:
	if ap != 0 {
		goto V
	}
	aq = 1
W:
	if aq != 0 {
		goto X
	}
Y:
	bv = m.G1
	if bv == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		E = d
		F = t
		G = f
		H = u
		I = n
		J = 0
		goto a
	}
	c = ax
	goto o
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a4
	w = a9
	x = a5
	aa = a6
	ab = a7
	ac = a8
	goto L
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aw
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = P
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	ax = 0
	goto d
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	O = bg
	goto N
O:
	bi = m.G0
	y = bi - 16
	m.G0 = y
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ad
	ae = 12
	bj = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ae)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	z = y
	q = bl
	P = y + ae
	goto P
Q:
	ag = 1
	m.StepsLeft = b - 1
	bn = Fn4460(m, q, h, w, ag, x, P)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ag {
		as = h
		at = w
		au = x
		av = q
		aw = 0
		goto e
	}
	e = bn
	goto R
S:
	am = h
	an = w
	ao = q
	ap = h
	goto U
b:
	A = int32(uint32(ah-12) >> 2)
	R = 127
	br = base.B2i32(uint32(A) < uint32(R))
	if uint32(A) < uint32(R) {
		goto aa
	}
	ai = R
ab:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ai<<19 | 1610612736
	aj = Q
	ak = A
	al = br
	goto T
aa:
	ai = A
	goto ab
V:
	aq = bp
	goto W
X:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bu = m.G1
	if bu == ar {
		as = am
		at = an
		au = e
		av = ao
		aw = ar
		goto e
	}
	goto ad
Z:
	m.G0 = z + 16
	ax = e
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	B = base.B2i32(uint32(f) < 5)
	goto q
r:
	if B != 0 {
		S = B
		T = n
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&16777216 != 0 {
		goto ae
	}
	ay = 17968704
af:
	C = c + 16
	D = ay
	goto s
ae:
	ay = 17968592
	goto af
t:
	m.StepsLeft = b - 1
	bK = Fn7450(m, C, D, f)
	a = m.M
	b = m.StepsLeft
	az = 1
	bL = m.G1
	if bL == az {
		E = d
		F = c
		G = f
		H = C
		I = D
		J = az
		goto a
	}
	goto u
v:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bN | 32768
	goto w
y:
	m.StepsLeft = b - 1
	Fn4734(m, d, 2757, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		E = d
		F = c
		G = f
		H = S
		I = T
		J = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return c
C:
	bS = *(*int32)(unsafe.Add(a, _consts[15]))
	U = bS
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		E = U
		F = aA
		G = aB
		H = aC
		I = aD
		J = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4898(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, aN, d, V, W, K int32
	var n, aO, aP, aQ, aR, aS, aT, aU, o, aV, X, s, L, aW, N, p int32
	var aX, Y, t, f, u, aY, Z, v, aZ, a0, a1, a2, a3, g, a4, a5 int32
	var a6, a7, a8, a9, h, w, x, aa, ab, ac, ba, bb, bc, bd, be, bf int32
	var bg, O, bh, bi, y, ad, ae, bj, bk, bl, z, q, P, bm, af, ag int32
	var bn, bo, e, bp, bq, ah, i, Q, A, R, br, ai, aj, ak, al, bs int32
	var am, an, ao, ap, aq, bt, ar, bu, bv, as, at, au, av, aw, bw, bx int32
	var by, bz, bA, bB, j, bC, bD, bE, ax, bF, c, bG, B, bH, bI, ay int32
	var C, D, bJ, bK, az, bL, bM, bN, S, T, bO, bP, bQ, aA, aB, aC int32
	var aD, bR, bS, U, bT, bU, bV, E, F, G, H, I, J, bW, bX, bY int32
	var bZ, b0, b1, r, b2, b3, b4 int32
	_ = bK
	k = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	V = k
	W = k
	K = k
	n = k
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	o = k
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	s = V
	L = W
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	t = s
	f = L
	u = K
m:
	aY = m.G1
	Z = 0
	if base.B2i32(aY == Z)|base.B2i32(o == Z) != 0 {
		goto n
	}
	c = t
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	B = u
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	C = B
	D = n
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
w:
	S = C
	T = D
x:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
	aA = c
	aB = f
	aC = S
	aD = T
B:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	U = d
D:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aJ
	V = aN
	W = aK
	K = aL
	n = aM
	goto g
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = J
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = I
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	o = aU
	goto i
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	s = X
	L = X & 32768
	goto k
l:
	if L == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if N < 0 {
		aA = s
		aB = N
		aC = K
		aD = n
		goto B
	}
	p = N
I:
	aX = *(*int32)(unsafe.Add(a, _consts[70]))
	if 4 < uint32(p) {
		goto c
	}
	if uint32(p) <= 2 {
		goto c
	}
	Y = p<<3 + 20
J:
	t = aX
	f = p
	u = Y
	goto m
H:
	p = int32(uint32(s)>>16) & 15
	goto I
c:
	Y = 40
	goto J
n:
	v = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	h = t
	w = 8
	x = u
	aa = v
	ab = v
	ac = v
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	O = v
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	z = aa
	q = ab
	P = ac
P:
	bm = m.G1
	af = 0
	if base.B2i32(bm == af)|base.B2i32(O == af) != 0 {
		goto Q
	}
	e = x
R:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto S
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if e&3 != 0 {
		Q = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&31 != 26 {
		Q = i
		goto b
	}
	if i&127002 == 53274 {
		Q = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -131078
	aj = i
	ak = ah
	al = q
T:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	am = aj
	an = ak
	ao = al
	ap = base.B2i32(bs&64 == 0)
U:
	if ap != 0 {
		goto V
	}
	aq = 1
W:
	if aq != 0 {
		goto X
	}
Y:
	bv = m.G1
	if bv == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		E = d
		F = t
		G = f
		H = u
		I = n
		J = 0
		goto a
	}
	c = ax
	goto o
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a4
	w = a9
	x = a5
	aa = a6
	ab = a7
	ac = a8
	goto L
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aw
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = P
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	ax = 0
	goto d
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	O = bg
	goto N
O:
	bi = m.G0
	y = bi - 16
	m.G0 = y
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ad
	ae = 12
	bj = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ae)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	z = y
	q = bl
	P = y + ae
	goto P
Q:
	ag = 1
	m.StepsLeft = b - 1
	bn = Fn4460(m, q, h, w, ag, x, P)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ag {
		as = h
		at = w
		au = x
		av = q
		aw = 0
		goto e
	}
	e = bn
	goto R
S:
	am = h
	an = w
	ao = q
	ap = h
	goto U
b:
	A = int32(uint32(ah-12) >> 2)
	R = 127
	br = base.B2i32(uint32(A) < uint32(R))
	if uint32(A) < uint32(R) {
		goto aa
	}
	ai = R
ab:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ai<<19 | 1610612736
	aj = Q
	ak = A
	al = br
	goto T
aa:
	ai = A
	goto ab
V:
	aq = bp
	goto W
X:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bu = m.G1
	if bu == ar {
		as = am
		at = an
		au = e
		av = ao
		aw = ar
		goto e
	}
	goto ad
Z:
	m.G0 = z + 16
	ax = e
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	B = base.B2i32(uint32(f) < 5)
	goto q
r:
	if B != 0 {
		S = B
		T = n
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&16777216 != 0 {
		goto ae
	}
	ay = 17968704
af:
	C = c + 16
	D = ay
	goto s
ae:
	ay = 17968592
	goto af
t:
	m.StepsLeft = b - 1
	bK = Fn7450(m, C, D, f)
	a = m.M
	b = m.StepsLeft
	az = 1
	bL = m.G1
	if bL == az {
		E = d
		F = c
		G = f
		H = C
		I = D
		J = az
		goto a
	}
	goto u
v:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bN | 32768
	goto w
y:
	m.StepsLeft = b - 1
	Fn4734(m, d, 2774, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		E = d
		F = c
		G = f
		H = S
		I = T
		J = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return c
C:
	bS = *(*int32)(unsafe.Add(a, _consts[15]))
	U = bS
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		E = U
		F = aA
		G = aB
		H = aC
		I = aD
		J = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bq, br, bs, bt, bu, F, bv, bw, bx, by, n, G, aD, aE, bz int32
	var bA, bB, bC, bD, bE, bF, h, bG, bH, H, aF, i, e, I, bI, aG int32
	var bJ, aH, bK, bL, aI, bM, aJ, bN, J, bO, ai, bP, bQ, bR, bS, bT int32
	var aK, bU, bV, K, aL, bW, bX, bY, bZ, b0, b1, b2, aM, b3, aN, j int32
	var aO, b4, b5, b6, aP, b7, b8, aj, b9, aQ, ca, cb, cc, cd, ce, cf int32
	var cg, aR, ch, ci, cj, aS, aT, ck, aU, cl, L, cm, ak, cn, co, cp int32
	var cq, cr, aV, cs, ct, N, aW, cu, cv, cw, cx, cy, cz, cA, aX, cB int32
	var aY, k, aZ, cC, cD, cE, a0, cF, cG, al, cH, a1, cI, cJ, cK, cL int32
	var cM, cN, cO, a2, cP, cQ, cR, a3, cS, a4, cT, cU, O, cV, P, cW int32
	var cX, cY, cZ, c0, v, c1, c2, c3, c4, c5, c, o, am, a5, an, c6 int32
	var c7, c8, c9, da, db, dc, w, dd, de, a6, f, df, a7, dg, dh, p int32
	var di, dj, x, dk, dl, a8, dm, dn, a9, do, ao, ap, dp, dq, ba, dr int32
	var aq, ds, ar, y, dt, du, dv, Q, R, dw, dx, dy, bb, as, bc, dz int32
	var dA, at, dB, dC, dD, S, T, U, V, W, dE, dF, dG, dH, dI, dJ int32
	var z, dK, dL, dM, bd, dN, l, dO, dP, X, dQ, Y, dR, dS, dT, dU int32
	var dV, A, dW, dX, dY, dZ, d0, d, q, au, be, av, d1, d2, d3, d4 int32
	var d5, d6, d7, B, d8, d9, bf, g, ea, bg, eb, ec, r, ed, ee, C int32
	var ef, eg, bh, eh, ei, bi, ej, aw, ax, ek, el, bj, em, ay, en, az int32
	var D, eo, ep, eq, Z, aa, er, es, et, bk, aA, bl, eu, ev, aB, ew int32
	var ex, ey, ab, ac, ad, ae, af, ez, eA, eB, eC, eD, eE, E, eF, eG int32
	var eH, bm, eI, aC, eJ, eK, eL, eM, eN, eO, bn, eP, bo, bp, eQ, s int32
	var t, u, eR, eS, eT, eU, eV, eW, ag, eX, eY, eZ int32
	ah = 0
	bq = m.G1
	if bq == 2 {
		goto m
	}
	n = l0
	G = l1
	aD = ah
	aE = ah
n:
	bz = m.G1
	if bz == 2 {
		goto o
	}
	h = ah
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	i = G
	e = aD
	I = aE
r:
	bI = m.G1
	if i != 0 {
		goto s
	}
	aG = 1
t:
	if aG != 0 {
		goto u
	}
	aJ = n
v:
	bN = m.G1
	if bN != 0 {
		goto w
	}
	J = e + 12
x:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aU = J
z:
	cl = m.G1
	if cl != 0 {
		goto A
	}
	L = e + 8
B:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	a4 = L
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	O = a4
F:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	l = i
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	X = O
J:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	aC = X
L:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	bo = I
P:
	bp = bo
Q:
	eQ = m.G1
	if eQ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = bv
	G = by
	aD = bw
	aE = bx
	goto n
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = u
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = s
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = I
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	m.StepsLeft = b
	return 0
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	h = bF
	goto p
q:
	bH = m.G0
	H = bH - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	aF = 2
	i = base.B2i32(G != aF)
	e = H
	I = aF
	goto r
s:
	aG = bI
	goto t
u:
	bJ = m.G1
	aH = 0
	if base.B2i32(bJ == aH)|base.B2i32(h == aH) != 0 {
		goto S
	}
	aI = n
T:
	bM = m.G1
	if bM == 0 {
		bp = I
		goto Q
	}
	aJ = aI
	goto v
S:
	m.StepsLeft = b - 1
	bK = Fn4931(m, n)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		s = n
		t = i
		u = 0
		goto a
	}
	aI = bK
	goto T
w:
	J = aJ
	goto x
y:
	ai = 0
	bP = m.G1
	if bP == 2 {
		goto U
	}
	K = J
	aL = ai
V:
	bW = m.G1
	if bW == 2 {
		goto W
	}
	aM = ai
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	j = aL
	aO = ai
Z:
	b4 = m.G1
	if b4 == 0 {
		goto aa
	}
ab:
	b6 = m.G1
	aP = 0
	if base.B2i32(b6 == aP)|base.B2i32(aM == aP) != 0 {
		goto ac
	}
	aj = j
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
af:
	aQ = aj
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = 1
	ck = m.G1
	if ck == aT {
		s = J
		t = i
		u = aT
		goto a
	}
	aU = aS
	goto z
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aK)))
	bV = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	K = bU
	aL = bV
	goto V
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = j
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	aS = 0
	goto d
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aM = b2
	goto X
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aN
	aO = base.B2i32(aN == 0)
	goto Z
aa:
	if aO != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b5&31 == 5 {
		aQ = j
		goto ag
	}
e:
	goto ab
ac:
	m.StepsLeft = b - 1
	b7 = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ai
	}
	aj = b7
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	goto af
ah:
	aS = aQ
	goto d
A:
	L = aU
	goto B
C:
	ak = 0
	cn = m.G1
	if cn == 2 {
		goto aj
	}
	N = L
	aW = ak
ak:
	cu = m.G1
	if cu == 2 {
		goto al
	}
	aX = ak
am:
	cB = m.G1
	if cB == 0 {
		goto an
	}
	k = aW
	aZ = ak
ao:
	cC = m.G1
	if cC == 0 {
		goto ap
	}
aq:
	cE = m.G1
	a0 = 0
	if base.B2i32(cE == a0)|base.B2i32(aX == a0) != 0 {
		goto ar
	}
	al = k
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
au:
	a1 = al
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cS = m.G1
	if cS == 1 {
		s = L
		t = i
		u = 2
		goto a
	}
	a4 = a3
	goto D
aj:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(aV)))
	ct = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	N = cs
	aW = ct
	goto ak
ax:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = N
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = k
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	a3 = 0
	goto f
al:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aX = cA
	goto am
an:
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	k = aY
	aZ = base.B2i32(aY == 0)
	goto ao
ap:
	if aZ != 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if cD&31 == 5 {
		a1 = k
		goto av
	}
g:
	goto aq
ar:
	m.StepsLeft = b - 1
	cF = Fn6094(m, k, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ax
	}
	al = cF
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	goto au
aw:
	a3 = a1
	goto f
E:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = cU
	goto F
G:
	P = 0
	cW = m.G1
	if cW == 2 {
		goto ay
	}
	c = O
	o = 16878833
	am = P
	a5 = P
	an = P
az:
	c6 = m.G1
	if c6 == 2 {
		goto aA
	}
	w = P
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
	f = a5
aD:
	df = m.G1
	a7 = 0
	if base.B2i32(df == a7)|base.B2i32(w == a7) != 0 {
		goto aE
	}
	p = am
aF:
	di = m.G1
	if di == 0 {
		goto aG
	}
	x = an
aH:
	dk = m.G1
	if dk == 0 {
		goto aI
	}
	ap = p
aJ:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(w == 1) != 0 {
		goto aK
	}
	aq = c
aL:
	ds = m.G1
	if ds == 0 {
		goto aM
	}
	ar = aq
	y = ap
h:
	dt = m.G1
	if dt == 0 {
		goto aN
	}
	Q = ar
	R = o
aO:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(w == 2) != 0 {
		goto aP
	}
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
	bb = Q
	as = R
	bc = y
aS:
	dz = m.G1
	if dz == 0 {
		goto aT
	}
	at = bb
aU:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(w == 3) != 0 {
		goto aV
	}
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		s = O
		t = i
		u = 3
		goto a
	}
	l = bd
	goto H
ay:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 20
	c0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = c1
	o = c5
	am = c2
	a5 = c3
	an = c4
	goto az
b:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = W
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = V
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	bd = 0
	goto i
aA:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	w = dc
	goto aB
aC:
	de = m.G0
	a6 = de - 32
	m.G0 = a6
	f = a6
	goto aD
aE:
	m.StepsLeft = b - 1
	dg = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		S = c
		T = o
		U = am
		V = an
		W = 0
		goto b
	}
	p = dg
	goto aF
aG:
	dj = *(*int32)(unsafe.Add(a, uint32(p+12)))
	x = base.B2i32(dj != 1)
	goto aH
aI:
	if x != 0 {
		ar = c
		y = p
		goto h
	}
	m.StepsLeft = b - 1
	dl = Fn3565(m, p)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		ar = c
		y = p
		goto h
	}
	a8 = c + 16
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dm&32 != 0 {
		goto aY
	}
	a9 = a8
aZ:
	do = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	ao = Fn9830(m, a9, 0, do)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		bb = c
		as = o
		bc = ao
		goto aS
	}
	ap = ao
	goto aJ
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dn
	goto aZ
aK:
	m.StepsLeft = b - 1
	dq = Fn7617(m, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dr = m.G1
	if dr == ba {
		S = c
		T = o
		U = ap
		V = x
		W = ba
		goto b
	}
	aq = dq
	goto aL
aM:
	m.G0 = f + 32
	bd = aq
	goto i
aN:
	du = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = du
	dv = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = dv
	R = f + 16
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16816955, R)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		S = Q
		T = R
		U = y
		V = x
		W = 2
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	dA = *(*int32)(unsafe.Add(a, _consts[15]))
	at = dA
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16868106, f)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		S = at
		T = as
		U = bc
		V = x
		W = 3
		goto b
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = dP
	goto J
K:
	Y = 0
	dR = m.G1
	if dR == 2 {
		goto a0
	}
	d = X
	q = 16867738
	au = Y
	be = Y
	av = Y
a1:
	d1 = m.G1
	if d1 == 2 {
		goto a2
	}
	B = Y
a3:
	d8 = m.G1
	if d8 == 0 {
		goto a4
	}
	g = be
a5:
	ea = m.G1
	bg = 0
	if base.B2i32(ea == bg)|base.B2i32(B == bg) != 0 {
		goto a6
	}
	r = au
a7:
	ed = m.G1
	if ed == 0 {
		goto a8
	}
	C = av
a9:
	ef = m.G1
	if ef == 0 {
		goto ba
	}
	ax = r
bb:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(B == 1) != 0 {
		goto bc
	}
	ay = d
bd:
	en = m.G1
	if en == 0 {
		goto be
	}
	az = ay
	D = ax
j:
	eo = m.G1
	if eo == 0 {
		goto bf
	}
	Z = az
	aa = q
bg:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(B == 2) != 0 {
		goto bh
	}
bi:
	et = m.G1
	if et == 0 {
		goto bj
	}
	bk = Z
	aA = aa
	bl = D
bk:
	eu = m.G1
	if eu == 0 {
		goto bl
	}
	aB = bk
bm:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(B == 3) != 0 {
		goto bn
	}
bo:
	ey = m.G1
	if ey == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eI = m.G1
	if eI == 1 {
		s = X
		t = l
		u = 4
		goto a
	}
	aC = bm
	goto L
a0:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 20
	dV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	dX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = dW
	q = d0
	au = dX
	be = dY
	av = dZ
	goto a1
c:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = af
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ae
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	bm = 0
	goto k
a2:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	B = d7
	goto a3
a4:
	d9 = m.G0
	bf = d9 - 32
	m.G0 = bf
	g = bf
	goto a5
a6:
	m.StepsLeft = b - 1
	eb = Fn3570(m, d)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		ab = d
		ac = q
		ad = au
		ae = av
		af = 0
		goto c
	}
	r = eb
	goto a7
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(r+12)))
	C = base.B2i32(ee != 1)
	goto a9
ba:
	if C != 0 {
		az = d
		D = r
		goto j
	}
	m.StepsLeft = b - 1
	eg = Fn3565(m, r)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		az = d
		D = r
		goto j
	}
	bh = d + 16
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eh&32 != 0 {
		goto bq
	}
	bi = bh
br:
	ej = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	aw = Fn9830(m, bi, 0, ej)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		bk = d
		aA = q
		bl = aw
		goto bk
	}
	ax = aw
	goto bb
bq:
	ei = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = ei
	goto br
bc:
	m.StepsLeft = b - 1
	el = Fn7617(m, d)
	a = m.M
	b = m.StepsLeft
	bj = 1
	em = m.G1
	if em == bj {
		ab = d
		ac = q
		ad = ax
		ae = C
		af = bj
		goto c
	}
	ay = el
	goto bd
be:
	m.G0 = g + 32
	bm = ay
	goto k
bf:
	ep = *(*int32)(unsafe.Add(a, uint32(D+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ep
	eq = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = eq
	aa = g + 16
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16816955, aa)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ab = Z
		ac = aa
		ad = D
		ae = C
		af = 2
		goto c
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	ev = *(*int32)(unsafe.Add(a, _consts[15]))
	aB = ev
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16868106, g)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		ab = aB
		ac = aA
		ad = bl
		ae = C
		af = 3
		goto c
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4803(m, l, aC)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		s = aC
		t = l
		u = 5
		goto a
	}
	goto N
O:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eM != 84 {
		goto l
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if eN != 90 {
		goto l
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if eO == 0 {
		bn = 0
		*(*int32)(unsafe.Add(a, _consts[72])) = bn
		*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(bn)
	}
l:
	eP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = eP
	goto P
R:
	m.G0 = e + 16
	m.StepsLeft = b
	return bp
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, P, Q, R, S, T, e, U, V, W, X, Y, i, c, b, v int32
	var o, Z, aa, ab, ac, ad, ae, af, p, ag, ah, j, ai, aj, ak, w int32
	var q, r, k, l, al, x, y, am, an, s, ao, f, z, ap, g, A int32
	var B, C, t, aq, D, ar, E, F, G, H, as, u, I, at, J, au int32
	var av, K, L, N, O, aw, ax, ay, az, aA, aB, h, aC, aD, aE int32
	n = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	i = l0
	c = l1
	b = l2
	v = n
	o = n
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	p = n
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	j = v
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	k = j
	l = o
i:
	al = m.G1
	x = 0
	if base.B2i32(al == x)|base.B2i32(p == x) != 0 {
		goto j
	}
	s = k
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
m:
	f = s
	z = l
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	u = i
	I = z
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	m.StepsLeft = d
	return
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = U
	c = Y
	b = V
	v = W
	o = X
	goto c
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = O
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = d
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto e
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b+48)))
	j = ah
	goto g
h:
	if j != 0 {
		f = j
		z = o
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if aj == 0 {
		goto t
	}
	q = 131072
u:
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	if q < c {
		goto v
	}
	r = q
w:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = r
	k = r
	l = b + 48
	goto i
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if ak&16 != 0 {
		goto x
	}
	w = 8192
y:
	q = w
	goto u
x:
	w = 131072
	goto y
v:
	r = c
	goto w
j:
	y = 1
	m.StepsLeft = d - 1
	am = Fn4537(m, k, y)
	a = m.M
	d = m.StepsLeft
	an = m.G1
	if an == y {
		K = i
		L = k
		N = l
		O = 0
		goto a
	}
	s = am
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	goto m
o:
	g = *(*int32)(unsafe.Add(a, uint32(b+56)))
	A = g + c
	B = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if !(A <= B) {
		as = *(*int32)(unsafe.Add(a, _consts[74]))
		u = as
		I = g
		goto p
	}
	C = b + 52
	t = *(*int32)(unsafe.Add(a, uint32(C)))
	if t < c {
		goto z
	}
	E = f
	F = t
	G = A
A:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = G
	H = F - c
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	if c != 0 {
		goto B
	}
C:
	m.StepsLeft = d
	return
z:
	if g != 0 {
		goto D
	}
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b+60)))
	D = *(*int32)(unsafe.Add(a, uint32(b+56)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+48)))
	E = ar
	F = aq - D
	G = c + D
	goto A
D:
	base.MemoryCopy(m, f+B-g, f+t, g)
	goto E
B:
	base.MemoryCopy(m, H+E, i, c)
	goto C
q:
	m.StepsLeft = d - 1
	Fn3993(m, u, 16901187, 0)
	a = m.M
	d = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		K = u
		L = f
		N = I
		O = J
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aq, ar, as, at, au, k, av, aw, ax, c, Z, aa, ay, az, aA int32
	var aB, aC, aD, aE, i, aF, aG, ab, aH, v, j, aI, ac, aJ, aK, w int32
	var aL, ad, ae, J, aM, aN, af, aO, f, aP, aQ, x, aR, aS, aT, aU int32
	var aV, aW, aX, y, aY, aZ, a0, K, L, a1, z, A, a2, N, ag, a3 int32
	var O, a4, a5, a6, a7, a8, P, a9, ba, bb, h, ah, ai, bc, bd, be int32
	var bf, bg, bh, bi, B, bj, bk, bl, C, l, bm, aj, bn, bo, n, bp int32
	var D, bq, br, bs, E, bt, bu, ak, bv, Q, bw, bx, by, R, S, T int32
	var U, bz, bA, bB, bC, bD, bE, V, bF, bG, bH, bI, bJ, o, p, q int32
	var bK, bL, bM, bN, bO, bP, r, bQ, bR, bS int32
	var al, bT, bU, am, g, bV, d, bW, e, W, F, X, G, Y, an, s int64
	var H, ao, ap, t, u int64
	_ = bu
	I = 0
	al = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	c = l0
	Z = I
	aa = I
	am = al
	g = al
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	i = I
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	v = Z
	j = aa
	d = am
k:
	aI = m.G1
	ac = 0
	if base.B2i32(aI == ac)|base.B2i32(i == ac) != 0 {
		goto l
	}
	w = v
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	J = w
o:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	f = J
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	x = c
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	e = g
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	y = x
	X = d
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	K = y
	L = f
	G = X
	Y = e
d:
	a1 = m.G1
	if a1 != 0 {
		goto A
	}
	an = G + 1024
B:
	z = K
	A = L
	s = an
	H = Y
b:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	N = z
	ag = A
	ao = s
	ap = H
D:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 4) != 0 {
		goto E
	}
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 28
	au = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bU = *(*int64)(unsafe.Add(a, uint32(k)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = av
	Z = ax
	aa = aw
	am = bT
	g = bU
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = u
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 28
	m.StepsLeft = b
	return 0
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	i = aE
	goto i
j:
	aG = m.G0
	ab = aG - 144
	m.G0 = ab
	bV = int64(*(*int32)(unsafe.Add(a, uint32(c+56))))
	aH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = aH
	j = ab
	d = bV
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn9692(m, v, j)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		o = c
		p = v
		t = d
		u = g
		q = 0
		goto a
	}
	w = aJ
	goto m
n:
	if w != 0 {
		K = c
		L = w
		G = d
		Y = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ae = base.B2i32(ad&61440 != 32768)
	if ad&61440 != 32768 {
		K = c
		L = ae
		G = d
		Y = g
		goto d
	}
	J = ae
	goto o
p:
	m.StepsLeft = b - 1
	aN = Fn5017(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	aO = m.G1
	if aO == af {
		o = c
		p = J
		t = d
		u = g
		q = af
		goto a
	}
	f = aN
	goto q
r:
	if f < 0 {
		N = c
		ag = f
		ao = d
		ap = g
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = aQ
	goto s
t:
	m.StepsLeft = b - 1
	bW = Fn9718(m, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		o = x
		p = f
		t = d
		u = g
		q = 2
		goto a
	}
	e = bW
	goto u
v:
	aU = base.B2i32(e < 0)
	if e < 0 {
		z = aU
		A = f
		s = d
		H = e
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(j)+48))
	aV = base.B2i32(W < e)
	if W < e {
		z = aV
		A = f
		s = d
		H = e
		goto b
	}
	F = W - e + d
	aW = base.B2i32(F < 2147483648)
	if F < 2147483648 {
		z = aW
		A = f
		s = F
		H = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[74]))
	y = aX
	X = F
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16903983, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = y
		p = f
		t = X
		u = e
		q = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	an = G
	goto B
C:
	m.G0 = j + 144
	m.StepsLeft = b
	return base.I32_wrap_i64(s)
E:
	O = 0
	a4 = m.G1
	if a4 == 2 {
		goto H
	}
	h = N
	ah = O
	ai = O
I:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	B = O
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	C = ah
	l = ai
M:
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(B == aj) != 0 {
		goto N
	}
	n = C
O:
	bp = m.G1
	if bp != 0 {
		goto P
	}
	D = base.B2i32(l != 64)
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	E = h
S:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(B == 1) != 0 {
		goto T
	}
U:
	Q = E
e:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(B == 2) != 0 {
		goto V
	}
W:
	by = m.G1
	if by == 0 {
		goto X
	}
Y:
	bI = m.G1
	if bI == 1 {
		o = N
		p = ag
		t = ao
		u = ap
		q = 4
		goto a
	}
	goto F
H:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	h = a9
	ah = bb
	ai = ba
	goto I
c:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = U
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(V))) = R
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	goto Y
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	B = bi
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, _consts[75]))
	bl = *(*int32)(unsafe.Add(a, uint32(h+24)))
	C = bl
	l = bk
	goto M
N:
	m.StepsLeft = b - 1
	bn = Fn4099(m, 16868302, l, C)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		R = h
		S = C
		T = l
		U = 0
		goto c
	}
	n = bn
	goto O
P:
	D = l
	goto Q
R:
	if D != 0 {
		Q = h
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if br&131072 == 0 {
		Q = h
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, _consts[76]))
	E = bs
	goto S
T:
	m.StepsLeft = b - 1
	bu = Fn8500(m, n, E, 27)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bv = m.G1
	if bv == ak {
		R = E
		S = n
		T = D
		U = ak
		goto c
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4122(m, n)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		R = Q
		S = n
		T = D
		U = 2
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay, r, z, c int32
	var A, H, s, az, aA, aB, aC, aD, aE, aF, d, aG, aH, I, i, aI int32
	var J, aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, aV int32
	var aW, aX, aY, aZ, K, a0, L, a1, B, a2, N, O, a3, a4, a5, a6 int32
	var a7, a8, a9, P, ba, bb, bc, bd, be, C, Q, bf, g, bg, R, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, t, bq, br, bs, bt, bu, bv, bw int32
	var bx, S, T, by, bz, U, bA, bB, bC, bD, bE, bF, V, bG, bH, bI int32
	var bJ, bK, W, bL, X, D, bM, u, bN, bO, bP, Y, v, q, bQ, Z int32
	var aa, bR, ab, bS, bT, bU, bV, bW, ac, bX, bY, w, ad, bZ, b0, b1 int32
	var b2, b3, b4, b5, ae, b6, b7, x, b8, af, E, b9, ca, j, cb, ag int32
	var cc, ah, cd, ce, cf, cg, ch, ci, ai, cj, ck, cl, aj, cm, ak, al int32
	var F, cn, am, an, co, cp, G, cq, cr, cs, k, l, n, o, ct, cu int32
	var cv, cw, cx, cy, p, cz, cA, cB int32
	y = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	r = l0
	z = l1
	c = l2
	A = l3
	H = y
	s = y
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	d = y
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	i = H
k:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(d == J) != 0 {
		goto l
	}
	e = r
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	g = s
o:
	bg = m.G1
	if bg != 0 {
		goto p
	}
	if g != 0 {
		am = e
		an = c
		goto q
	}
	R = base.B2i32(c&1 == 0)
r:
	bh = m.G1
	if R|bh != 0 {
		goto s
	}
	D = c >> 1
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	u = D
v:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	v = e
	q = u
z:
	bQ = m.G1
	if bQ|v == 0 {
		goto A
	}
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
	ak = q
C:
	al = v
	F = ak
D:
	cn = m.G1
	if cn == 0 {
		goto E
	}
	am = al
	an = F
q:
	co = m.G1
	if co == 0 {
		goto F
	}
	G = am
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
I:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = at
	z = ay
	c = au
	A = av
	H = aw
	s = ax
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = o
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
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
	d = aF
	goto i
j:
	aH = m.G0
	I = aH - 16
	m.G0 = I
	i = I
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn5333(m, r)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		k = r
		l = c
		n = s
		o = 0
		goto a
	}
	e = aJ
	goto m
n:
	aM = m.G1
	if aM == 2 {
		goto K
	}
	f = c
L:
	aT = m.G1
	if aT == 2 {
		goto M
	}
	K = 0
N:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
	B = f
P:
	a2 = m.G1
	N = 0
	if base.B2i32(a2 == N)|base.B2i32(K == N) != 0 {
		goto Q
	}
R:
	a4 = m.G1
	if a4 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = 1
	bf = m.G1
	if bf == Q {
		k = e
		l = c
		n = s
		o = Q
		goto a
	}
	g = C
	goto o
K:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto L
T:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = O
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + P
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + P
	C = 0
	goto b
M:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	K = aZ
	goto N
O:
	if f&1 != 0 {
		goto U
	}
	if f == 0 {
		goto c
	}
	if f&2 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L&31 != 10 {
		goto c
	}
	C = base.B2i32(L&8192 == 0)
	goto b
U:
	C = int32(uint32(f) >> 31)
	goto b
c:
	a1 = *(*int32)(unsafe.Add(a, _consts[44]))
	B = a1
	goto P
Q:
	O = 0
	m.StepsLeft = b - 1
	Fn3993(m, B, 16829718, O)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto T
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = g
	goto r
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	X = c
W:
	D = X
	goto t
V:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	t = c
Y:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto Z
	}
	S = 0
aa:
	if base.B2i32(bq == 0)|base.B2i32(S == 0) != 0 {
		goto ab
	}
	U = t
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bL = m.G1
	if bL == 1 {
		k = e
		l = c
		n = g
		o = 2
		goto a
	}
	X = W
	goto W
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	t = bp
	goto Y
ae:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = T
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + V
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + V
	W = 0
	goto d
Z:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto aa
ab:
	T = 0
	m.StepsLeft = b - 1
	by = Fn5926(m, t, T)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto ae
	}
	U = by
	goto ac
ad:
	W = U
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	u = i + 12
	goto v
w:
	m.StepsLeft = b - 1
	Fn5402(m, e, z, u, A)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		k = e
		l = u
		n = g
		o = 3
		goto a
	}
	goto x
y:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = base.B2i32(1073741823 < uint32(Y))
	q = Y
	goto z
A:
	Z = 1
	aa = q << (uint(Z) % 32)
	al = aa
	F = aa | Z
	goto D
B:
	ab = 0
	bS = m.G1
	if bS == 2 {
		goto af
	}
	w = q
	ad = ab
ag:
	bZ = m.G1
	if bZ == 2 {
		goto ah
	}
	ae = ab
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	x = ad
ak:
	b8 = m.G1
	af = 0
	if base.B2i32(b8 == af)|base.B2i32(ae == af) != 0 {
		goto al
	}
	j = x
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		k = v
		l = q
		n = g
		o = 4
		goto a
	}
	ak = aj
	goto C
af:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	w = bX
	ad = bY
	goto ag
ao:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = w
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = x
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aj = 0
	goto e
ah:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ae = b5
	goto ai
aj:
	b7 = *(*int32)(unsafe.Add(a, _consts[17]))
	x = b7
	goto ak
al:
	E = 1
	m.StepsLeft = b - 1
	b9 = Fn3252(m, x, E, E)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == E {
		goto ao
	}
	j = b9
	goto am
an:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag&16384 != 0 {
		goto ap
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = w
	ah = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ah
	aj = j
	goto e
ap:
	*(*int32)(unsafe.Add(a, uint32(j))) = ag&-16744449 | 32768
	ah = w
	goto aq
E:
	m.G0 = i + 16
	m.StepsLeft = b
	return F
F:
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	G = cp
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16985885, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = G
		l = an
		n = g
		o = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, N, O, P, Q, R, b, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, f, h, j, k, l, n, o, p, v, w, x, ad, ae, af int32
	var ag, ah, ai, aj, q, ak, y, al, am, r, s, i, t, an, z, ao int32
	var ap, c, aq, ar, A, B, u, as, at, C, au, av, D, aw, E, ax int32
	var F, G, H, I, J, K, ay, az, aA, aB, aC, aD, d, aE, aF, aG int32
	var L int64
	g = 0
	N = m.G1
	if N == 2 {
		goto b
	}
	f = l0
	h = l1
	j = l2
	k = l3
	l = l4
	n = l5
	o = l6
	p = l7
	v = g
	w = g
	x = g
c:
	ad = m.G1
	if ad == 2 {
		goto d
	}
	q = g
e:
	ak = m.G1
	if ak == 0 {
		goto f
	}
	s = v
	i = w
	t = x
g:
	an = m.G1
	z = 0
	if base.B2i32(an == z)|base.B2i32(q == z) != 0 {
		goto h
	}
	c = s
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	C = i
k:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto l
	}
	E = f
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 44
	R = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = S
	h = ac
	j = T
	k = U
	l = V
	n = W
	o = X
	p = Y
	v = Z
	w = aa
	x = ab
	goto c
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = K
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 44
	m.StepsLeft = e
	return 0
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = aj
	goto e
f:
	y = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if al&16 != 0 {
		goto o
	}
	r = y
p:
	s = r
	i = r + 44
	t = y
	goto g
o:
	am = *(*int32)(unsafe.Add(a, uint32(f+8)))
	r = am
	goto p
h:
	m.StepsLeft = e - 1
	ao = Fn5418(m, i, 36)
	a = m.M
	e = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		I = s
		J = i
		K = 0
		goto a
	}
	c = ao
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	A = ar + 68
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	L = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = L
	*(*int64)(unsafe.Add(a, uint32(c+16))) = L
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	u = c + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	at = as & 192
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(at)
	C = u
	goto k
l:
	m.StepsLeft = e - 1
	av = Fn5527(m, f, h, j, c, k, l, n, o, p)
	a = m.M
	e = m.StepsLeft
	D = 1
	aw = m.G1
	if aw == D {
		I = c
		J = C
		K = D
		goto a
	}
	E = av
	goto m
n:
	if E != 0 {
		goto q
	}
	H = t
r:
	m.StepsLeft = e
	return H
q:
	F = h + 12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(G+4))) = c
	H = 1
	goto r
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ay, az, aA, aB, aC, v, aD, aE, aF, aG, c, d, s, ab, aH int32
	var aI, aJ, aK, aL, aM, aN, f, aO, aP, ac, I, k, aQ, aR, aS, ad int32
	var ae, aT, af, J, aU, ag, aV, aW, w, aX, ah, x, aY, aZ, ai, a0 int32
	var K, a1, t, l, a2, a3, a4, n, a5, a6, a7, y, a8, a9, ba, bb int32
	var o, bc, p, bd, be, bf, bg, bh, q, bi, bj, bk, bl, bm, bn, e int32
	var aj, ak, z, L, A, bo, bp, bq, br, bs, bt, bu, N, bv, O, bw int32
	var al, am, B, P, bx, Q, R, S, an, by, u, C, D, E, F, bz int32
	var ao, bA, bB, T, bC, U, V, W, X, Y, bD, bE, ap, bF, bG, aq int32
	var ar, as, at, au, av, bH, bI, bJ, bK, bL, bM, r, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, Z, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, aw, b7, b8, b9, ca, cb, cc, cd, ax, ce, cf, cg, ch, ci, cj int32
	var aa, ck, g, h, i, j, cl, cm, cn, co, cp, cq, G, cr, cs, ct int32
	_ = bE
	H = 0
	ay = m.G1
	if ay == 2 {
		goto j
	}
	c = l0
	d = l1
	s = l2
	ab = H
k:
	aH = m.G1
	if aH == 2 {
		goto l
	}
	f = H
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	I = H
	k = ab
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	ae = I
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	J = s
s:
	aU = m.G1
	ag = 0
	if base.B2i32(aU == ag)|base.B2i32(f == ag) != 0 {
		goto t
	}
	w = J
u:
	aX = m.G1
	if w != 0 {
		goto v
	}
	ah = 1
w:
	if ah == 0 {
		t = c
		l = w
		goto x
	}
	x = w
c:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	K = c
z:
	a1 = m.G1
	if a1 == 0 {
		aa = K
		goto d
	}
	t = K
	l = x
x:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	n = d
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	y = t
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
F:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	o = y
H:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 6) != 0 {
		goto K
	}
L:
	aa = o
d:
	ck = m.G1
	if ck == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = aD
	d = aE
	s = aF
	ab = aG
	goto k
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = j
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	m.StepsLeft = b
	return 0
l:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto m
n:
	aP = m.G0
	ac = aP - 16
	m.G0 = ac
	I = base.B2i32(c == 0)
	k = ac
	goto o
p:
	if I != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&31 == 7 {
		aS = 0
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aS)
		aa = c
		goto d
	}
e:
	ad = base.B2i32(d == 2)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ad)
	ae = ad
	goto q
r:
	if ae != 0 {
		x = s
		goto c
	}
	af = base.B2i32(c == d)
	if c == d {
		x = af
		goto c
	}
	J = af
	goto s
t:
	m.StepsLeft = b - 1
	aV = Fn7640(m, c, d)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = c
		h = d
		i = J
		j = 0
		goto a
	}
	w = aV
	goto u
v:
	ah = aX
	goto w
y:
	m.StepsLeft = b - 1
	aZ = Fn7526(m, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a0 = m.G1
	if a0 == ai {
		g = c
		h = d
		i = x
		j = ai
		goto a
	}
	K = aZ
	goto z
A:
	m.StepsLeft = b - 1
	a3 = Fn7526(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		g = t
		h = d
		i = l
		j = 2
		goto a
	}
	n = a3
	goto B
C:
	m.StepsLeft = b - 1
	a6 = Fn7526(m, t)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		g = t
		h = n
		i = l
		j = 3
		goto a
	}
	y = a6
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	goto F
G:
	m.StepsLeft = b - 1
	ba = Fn3065(m, 2, k)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = y
		h = n
		i = l
		j = 4
		goto a
	}
	o = ba
	goto H
I:
	p = 0
	bd = m.G1
	if bd == 2 {
		goto N
	}
	e = o
	aj = p
	ak = p
	z = p
	L = p
	A = p
O:
	bo = m.G1
	if bo == 2 {
		goto P
	}
	N = p
Q:
	bv = m.G1
	if bv != 0 {
		goto R
	}
	O = base.B2i32(e == 0)
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
	B = O
	P = ak
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	u = B
	C = P
	D = z
	E = L
	F = A
W:
	bz = m.G1
	ao = 0
	if base.B2i32(bz == ao)|base.B2i32(N == ao) != 0 {
		goto X
	}
	T = C
Y:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
aa:
	U = u
	V = T
	W = D
	X = E
	Y = F
f:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(N == 1) != 0 {
		goto ab
	}
b:
	bG = m.G1
	if bG == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bQ = m.G1
	if bQ == 1 {
		g = o
		h = n
		i = l
		j = 5
		goto a
	}
	goto J
N:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e = bi
	aj = bj
	ak = bn
	z = bk
	L = bl
	A = bm
	goto O
h:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = av
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = au
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	goto g
P:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	N = bu
	goto Q
R:
	O = aj
	goto S
T:
	if O != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = al & 2048
	if am != 0 {
		goto b
	}
	B = al & 16789504
	P = am
	goto U
V:
	if B != 0 {
		U = B
		V = P
		W = z
		X = L
		Y = A
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	R = e + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S <= Q {
		U = Q
		V = S
		W = z
		X = R
		Y = A
		goto f
	}
	an = e + 20
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	u = Q
	C = S
	D = by
	E = R
	F = an
	goto W
X:
	m.StepsLeft = b - 1
	bA = Fn4613(m, D, u, 4, C)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aq = u
		ar = C
		as = D
		at = E
		au = F
		av = 0
		goto h
	}
	T = bA
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	*(*int32)(unsafe.Add(a, uint32(F))) = T
	goto aa
ab:
	m.StepsLeft = b - 1
	bE = Fn6077(m, e)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bF = m.G1
	if bF == ap {
		aq = U
		ar = V
		as = W
		at = X
		au = Y
		av = ap
		goto h
	}
	goto b
K:
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	Z = o
ad:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto ae
	}
	aw = 0
af:
	if base.B2i32(bZ == 0)|base.B2i32(aw == 0) != 0 {
		goto ag
	}
ah:
	b8 = m.G1
	if b8 == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cj = m.G1
	if cj == 1 {
		g = o
		h = n
		i = l
		j = 6
		goto a
	}
	goto L
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Z = bY
	goto ad
ai:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + ax
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = Z
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ax
	goto i
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aw = b6
	goto af
ag:
	m.StepsLeft = b - 1
	Fn6630(m, Z)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ai
	}
	goto ah
M:
	m.G0 = k + 16
	m.StepsLeft = b
	return aa
}
func Fn5829(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aY, aZ, a0, a1, a2, p, a3, a4, a5, a6, c, ac, am, an, a7 int32
	var a8, a9, ba, bb, bc, bd, h, be, ao, q, r, bf, ap, aq, ad, I int32
	var bg, ar, as, at, bh, bi, s, bj, au, J, i, av, bk, bl, aw, bm int32
	var bn, bo, bp, bq, ax, br, bs, K, ay, bt, bu, bv, bw, bx, by, bz int32
	var az, bA, bB, L, bC, aA, ae, bD, bE, j, bF, aB, bG, aC, bH, bI int32
	var bJ, bK, bL, bM, aD, bN, bO, bP, aE, aF, bQ, aG, N, bR, af, bS int32
	var bT, bU, bV, bW, O, bX, bY, bZ, b0, ag, P, aH, t, b1, b2, b3 int32
	var b4, b5, b6, b7, k, b8, aI, b9, Q, aJ, e, d, aK, ca, R, cb int32
	var aL, aM, aN, S, cc, aO, aP, cd, ce, T, cf, cg, aQ, ch, ah, ci int32
	var l, u, cj, ck, cl, v, cm, aR, aS, U, w, aT, cn, ai, aU, aV int32
	var V, W, X, co, cp, cq, Y, cr, cs, ct, aW, cu, x, y, z, A int32
	var B, cv, cw, cx, cy, cz, cA, Z, cB, cC, cD, aj, cE, aX, f, n int32
	var g, cF, cG, cH, cI, ak, cJ, cK, al, cL, cM, cN, cO, C, D, E int32
	var F, cP, cQ, cR, cS, cT, cU, G, cV, cW, cX int32
	var cY, o, cZ, aa, H float64
	ab = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	c = l0
	ac = l1
	am = ab
	an = ab
	o = float64(0)
h:
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	h = ab
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	q = am
	r = an
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	ad = q
	I = r
n:
	bg = m.G1
	ar = 0
	if base.B2i32(bg == ar)|base.B2i32(h == ar) != 0 {
		goto o
	}
	s = ad
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	J = s
	i = I
r:
	av = 1
	bk = m.G1
	if bk|J == 0 {
		N = i<<(uint(av)%32) | av
		goto s
	}
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	aG = J
u:
	N = aG
s:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	aX = c
w:
	f = aX
	n = N
	g = i
c:
	cF = m.G1
	if cF == 0 {
		goto x
	}
y:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	aa = o
A:
	cI = m.G1
	if cI != 0 {
		goto B
	}
	ak = base.B2i32(base.F64_lt(aa, float64(0)) == 0)
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	al = ak
E:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cY = *(*float64)(unsafe.Add(a, uint32(p)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = a3
	ac = a6
	am = a4
	an = a5
	o = cY
	goto h
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = F
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = H
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	m.StepsLeft = b
	return float64(0)
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	h = bd
	goto j
k:
	ao = 0
	q = base.B2i32(c == ao)
	r = ao
	goto l
m:
	if q != 0 {
		f = c
		n = q
		g = r
		goto c
	}
	if c&3 != 0 {
		f = c
		n = q
		g = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&8223 != 8202)
	if ap&8223 != 8202 {
		f = c
		n = aq
		g = r
		goto c
	}
	ad = aq
	I = 0
	goto n
o:
	as = 1
	at = 0
	m.StepsLeft = b - 1
	bh = Fn3278(m, c, as, at)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == as {
		C = c
		D = ad
		E = I
		H = o
		F = at
		goto a
	}
	s = bh
	goto p
q:
	if uint32(s) < 1024 {
		f = c
		n = s
		g = I
		goto c
	}
	au = s - 53
	J = base.B2i32(1073741823 < uint32(au))
	i = au
	goto r
t:
	aw = 0
	bm = m.G1
	if bm == 2 {
		goto K
	}
	K = i
	ay = aw
L:
	bt = m.G1
	if bt == 2 {
		goto M
	}
	az = aw
N:
	bA = m.G1
	if bA == 0 {
		goto O
	}
	L = ay
P:
	bC = m.G1
	aA = 0
	if base.B2i32(bC == aA)|base.B2i32(az == aA) != 0 {
		goto Q
	}
	j = L
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	bQ = m.G1
	if bQ == aF {
		C = c
		D = J
		E = i
		H = o
		F = aF
		goto a
	}
	aG = aE
	goto u
K:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(ax)))
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	K = br
	ay = bs
	goto L
T:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = L
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	aE = 0
	goto f
M:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	az = bz
	goto N
O:
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	L = bB
	goto P
Q:
	ae = 1
	m.StepsLeft = b - 1
	bD = Fn3252(m, L, ae, ae)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == ae {
		goto T
	}
	j = bD
	goto R
S:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if aB&16384 != 0 {
		goto U
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = K
	aC = 1
V:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aC
	aE = j
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = aB&-16744449 | 32768
	aC = K
	goto V
v:
	af = 0
	bS = m.G1
	if bS == 2 {
		goto W
	}
	ag = c
	P = N
	aH = af
	t = af
X:
	b1 = m.G1
	if b1 == 2 {
		goto Y
	}
	k = af
Z:
	b8 = m.G1
	aI = 1
	b9 = m.G1
	if b9 != 0 {
		goto aa
	}
	Q = P & aI
ab:
	if Q != 0 {
		goto ac
	}
	aJ = aI
ad:
	if aJ != 0 {
		goto ae
	}
	U = ag
	w = P
	aT = Q
af:
	cn = m.G1
	if cn == 0 {
		goto ag
	}
	V = w
	W = aT
	X = t
ah:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 3) != 0 {
		goto ai
	}
	Y = U
aj:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(k == 4) != 0 {
		goto ak
	}
	aW = Y
al:
	cu = m.G1
	if cu == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		C = c
		D = N
		E = i
		H = o
		F = 2
		goto a
	}
	aX = aj
	goto w
W:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ag = bX
	P = b0
	aH = bY
	t = bZ
	goto X
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = B
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = A
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	aj = 0
	goto d
Y:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	k = b7
	goto Z
aa:
	Q = aH
	goto ab
ac:
	aJ = b8
	goto ad
ae:
	e = ag
	d = P
	aK = Q
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca != 0 {
		goto ao
	}
	R = base.B2i32(d == 0)
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	S = R
ar:
	cc = m.G1
	aO = 0
	if base.B2i32(cc == aO)|base.B2i32(k == aO) != 0 {
		goto as
	}
	T = e
at:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 1) != 0 {
		goto au
	}
	ah = T
av:
	ci = m.G1
	if ci == 0 {
		goto aw
	}
	l = ah
	u = S
e:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(k == 2) != 0 {
		goto ax
	}
	v = d
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	aS = u
aA:
	U = l
	w = v
	aT = aS
	goto af
ao:
	R = aK
	goto ap
aq:
	if R != 0 {
		l = e
		u = R
		goto e
	}
	aL = d & 2
	if aL != 0 {
		l = e
		u = aL
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = base.B2i32(aM&31 != 10)
	if aM&31 != 10 {
		l = e
		u = aN
		goto e
	}
	S = aN
	goto ar
as:
	aP = 0
	m.StepsLeft = b - 1
	cd = Fn3335(m, e, aP, d)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		x = e
		y = d
		z = S
		A = t
		B = aP
		goto b
	}
	T = cd
	goto at
au:
	m.StepsLeft = b - 1
	cg = Fn3267(m, T)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ch = m.G1
	if ch == aQ {
		x = T
		y = d
		z = S
		A = t
		B = aQ
		goto b
	}
	ah = cg
	goto av
aw:
	aj = ah
	goto d
ax:
	m.StepsLeft = b - 1
	ck = Fn6098(m, d)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		x = l
		y = d
		z = u
		A = t
		B = 2
		goto b
	}
	v = ck
	goto ay
az:
	aR = base.B2i32(v&1 == 0)
	if v&1 == 0 {
		e = l
		d = v
		aK = aR
		goto an
	}
	aS = aR
	goto aA
ag:
	ai = 31
	aU = w >> (uint(ai) % 32)
	aV = w>>1 ^ aU - aU
	V = aV & ai
	W = int32(uint32(w) >> (uint(ai) % 32))
	X = int32(uint32(aV) >> 5)
	goto ah
ai:
	m.StepsLeft = b - 1
	cp = Fn3328(m, U, W, X, V)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		x = U
		y = V
		z = W
		A = X
		B = 3
		goto b
	}
	Y = cp
	goto aj
ak:
	m.StepsLeft = b - 1
	cs = Fn3267(m, Y)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		x = Y
		y = V
		z = W
		A = X
		B = 4
		goto b
	}
	aW = cs
	goto al
am:
	aj = aW
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(ac))) = g
	goto y
z:
	m.StepsLeft = b - 1
	cZ = Fn6117(m, f)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		C = f
		D = n
		E = g
		H = o
		F = 3
		goto a
	}
	aa = cZ
	goto A
B:
	ak = f
	goto C
D:
	if ak != 0 {
		goto I
	}
	cK = *(*int32)(unsafe.Add(a, _consts[77]))
	al = cK
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16858744, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		C = al
		D = n
		E = g
		H = aa
		F = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b
	return aa
}
func Fn5883(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aE, aF, aG, aH, aI, p, aJ, aK, aL, aM, aN, g, h, ae, j int32
	var af, aO, aP, aQ, aR, aS, aT, aU, s, aV, aW, aX, t, u, aY, ag int32
	var aZ, a0, a1, a2, a3, v, a4, a5, a6, a7, w, H, I, J, a8, a9 int32
	var ba, bb, bc, bd, be, bf, ah, ai, bg, bh, aj, bi, bj, bk, bl, bm int32
	var bn, bo, x, bp, bq, br, ak, bs, c, bt, y, bu, al, bv, bw, z int32
	var A, K, bx, L, by, bz, bA, bB, bC, B, bD, bE, bF, bG, N, d int32
	var am, an, bH, bI, bJ, bK, bL, bM, bN, O, bO, bP, ao, C, q, bQ int32
	var bR, ap, bS, P, D, E, bT, aq, bU, bV, Q, bW, R, ar, bX, bY int32
	var as, S, at, bZ, b0, b1, T, b2, au, b3, b4, av, aw, ax, b5, b6 int32
	var b7, b8, b9, ca, F, cb, cc, cd, ay, ce, cf, e, f, k, cg, i int32
	var ch, ci, az, cj, ck, cl, aA, aB, aC, aD, U, V, W, cm, l, n int32
	var o, cn, co, X, cp, cq, cr, Y, Z, aa, ab, ac, ad, cs, ct, cu int32
	var cv, cw, cx, r, cy, cz, cA int32
	G = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	g = l0
	h = l1
	ae = G
	j = 1
	af = G
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	s = G
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	t = ae
	u = af
l:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(s == ag) != 0 {
		goto m
	}
	c = t
n:
	bt = m.G1
	if bt != 0 {
		goto o
	}
	y = base.B2i32(c != 10)
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	z = g
	A = h
	K = j
r:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	e = z
	f = A
	k = K
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	aC = e
	aD = k
x:
	U = aC
	V = f
	W = aD
d:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	l = U
	n = V
	o = W
a:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	X = l
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = aJ
	h = aN
	ae = aL
	j = aK
	af = aM
	goto h
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ad
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ac
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	s = aU
	goto j
k:
	aW = *(*int32)(unsafe.Add(a, _consts[78]))
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	t = aX
	u = aW
	goto l
m:
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	w = t
	H = u
	I = 1
	J = g
F:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	ah = 0
H:
	if base.B2i32(a8 == 0)|base.B2i32(ah == 0) != 0 {
		goto I
	}
	aj = w
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		Y = g
		Z = h
		aa = t
		ab = j
		ac = u
		ad = 0
		goto b
	}
	c = ak
	goto n
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = a4
	H = a5
	I = a6
	J = a7
	goto F
L:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ai
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	ak = 0
	goto e
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ah = bf
	goto H
I:
	ai = 0
	m.StepsLeft = b - 1
	bg = Fn8637(m, w, H, I, J, 10, ai)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto L
	}
	aj = bg
	goto J
K:
	ak = aj
	goto e
o:
	y = u
	goto p
q:
	if y != 0 {
		e = g
		f = h
		k = j
		goto v
	}
	al = base.B2i32(j == 0)
	if j == 0 {
		U = g
		V = h
		W = al
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	z = bw
	A = bv
	K = al
	goto r
s:
	L = 0
	by = m.G1
	if by == 2 {
		goto M
	}
	N = z
	d = A
	am = L
	an = L
N:
	bH = m.G1
	if bH == 2 {
		goto O
	}
	O = L
P:
	bO = m.G1
	if bO == 0 {
		goto Q
	}
	C = am
	q = an
R:
	bQ = m.G1
	if bQ == 0 {
		goto S
	}
	E = C
T:
	bT = m.G1
	aq = 0
	if base.B2i32(bT == aq)|base.B2i32(O == aq) != 0 {
		goto U
	}
	Q = d
V:
	bW = m.G1
	if bW == 0 {
		S = Q
		at = E
		goto W
	}
	R = Q
	ar = E
X:
	bX = m.G1
	if bX == 0 {
		goto Y
	}
	as = R
Z:
	S = as
	at = ar
W:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	T = at
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
af:
	ay = 1
	ce = m.G1
	if ce == ay {
		Y = z
		Z = A
		aa = c
		ab = K
		ac = y
		ad = ay
		goto b
	}
	goto t
M:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	bE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	N = bD
	d = bG
	am = bE
	an = bF
	goto N
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ax
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(F))) = N
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	goto af
O:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	O = bN
	goto P
Q:
	bP = m.G0
	ao = bP - 16
	m.G0 = ao
	C = base.B2i32(d&255 == 14)
	q = ao
	goto R
S:
	if C != 0 {
		D = C
		goto c
	}
	bR = base.B2i32(d == 0)
	if d == 0 {
		D = bR
		goto c
	}
	ap = d & 3
	if ap != 0 {
		D = ap
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bS&31 - 4
	switch P {
	case 0, 16:
		D = P
	default:
		R = d
		ar = P
		goto X
	}
c:
	E = D
	goto T
U:
	m.StepsLeft = b - 1
	bU = Fn6073(m, d)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		av = d
		aw = E
		ax = 0
		goto f
	}
	Q = bU
	goto V
Y:
	m.StepsLeft = b - 1
	bY = Fn6057(m, R)
	a = m.M
	b = m.StepsLeft
	as = bY
	goto Z
aa:
	b0 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	b1 = Fn6057(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	T = b0
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16995685, q)
	a = m.M
	b = m.StepsLeft
	au = 1
	b3 = m.G1
	if b3 == au {
		av = S
		aw = T
		ax = au
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if base.B2i32(k == 0)&base.B2i32(c == 2) != 0 {
		U = e
		V = f
		W = k
		goto d
	}
	if c == 0 {
		l = e
		n = f
		o = k
		goto a
	}
	if c&3 != 0 {
		l = e
		n = f
		o = k
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i&31 != 7 {
		l = e
		n = f
		o = i
		goto a
	}
	if i&8192 == 0 {
		goto ag
	}
	if i&4161536 != 65536 {
		l = e
		n = f
		o = i
		goto a
	}
	az = c + 12
ah:
	cj = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ck&32 != 0 {
		goto ai
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = cl
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = aB
	aD = i
	goto x
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ch != 2 {
		l = e
		n = f
		o = i
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+20)))
	az = ci
	goto ah
ai:
	aA = c + 12
	goto aj
y:
	m.StepsLeft = b
	return
z:
	co = *(*int32)(unsafe.Add(a, _consts[44]))
	X = co
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16913013, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		Y = X
		Z = n
		aa = c
		ab = o
		ac = y
		ad = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aF, aG, aH, aI, aJ, p, aK, aL, aM, aN, q, r, U, V, aO int32
	var aP, aQ, aR, aS, aT, aU, i, aV, aW, W, s, C, aX, X, aY, Y int32
	var aZ, a0, d, a1, j, a2, a3, Z, a4, D, e, a5, N, a6, a7, a8 int32
	var a9, ba, k, bb, bc, bd, be, bf, bg, O, E, F, G, aa, ab, bh int32
	var bi, bj, bk, bl, bm, bn, P, bo, bp, Q, ac, bq, br, bs, H, I int32
	var R, bt, ad, ae, bu, bv, g, bw, bx, af, J, K, S, by, ag, ah int32
	var ai, bz, aj, ak, al, am, bA, an, bB, bC, ao, ap, aq, ar, bD, bE int32
	var bF, bG, bH, bI, l, bJ, bK, bL, as, at, bM, c, bN, bO, bP, bQ int32
	var bR, n, t, bS, au, bT, bU, av, o, u, bV, aw, ax, bW, ay, bX int32
	var bY, bZ, b0, b1, b2, b3, az, b4, b5, b6, b7, b8, b9, ca, aA, cb int32
	var cc, T, cd, aB, aC, ce, cf, cg, ch, ci, cj, ck, aD, cl, cm, cn int32
	var co, cp, cq, cr, v, w, x, cs, ct, cu, cv, cw, cx, y, cy, cz int32
	var cA int32
	var cB, h, cC, f, cD, z, A, aE, B float64
	L = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	q = l0
	r = l1
	U = L
	V = L
	h = float64(0)
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	i = L
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	s = U
	C = V
l:
	aX = m.G1
	if s != 0 {
		goto m
	}
	X = 1
n:
	if X != 0 {
		goto o
	}
	aw = r
	ax = s
	aE = h
p:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 4) != 0 {
		goto q
	}
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cB = *(*float64)(unsafe.Add(a, uint32(p)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aK
	r = aN
	U = aL
	V = aM
	h = cB
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = x
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = B
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	m.StepsLeft = b
	return 0
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto j
k:
	aW = m.G0
	W = aW - 16
	m.G0 = W
	s = base.B2i32(q == 1)
	C = W
	goto l
m:
	X = aX
	goto n
o:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(i == Y) != 0 {
		goto t
	}
	d = r
u:
	a1 = m.G1
	if a1 != 0 {
		goto v
	}
	j = base.B2i32(d == 0)
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	D = d
	e = j
	f = h
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	c = D
A:
	bN = m.G1
	if bN == 0 {
		goto B
	}
C:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	bR = m.G1
	if bR == 0 {
		o = c
		u = e
		A = f
		goto b
	}
	n = c
	t = e
	z = f
c:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	av = n
G:
	o = av
	u = t
	A = z
b:
	bV = m.G1
	if bV == 0 {
		goto H
	}
	aw = o
	ax = u
	aE = A
	goto p
t:
	m.StepsLeft = b - 1
	aZ = Fn5950(m, q, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		v = r
		w = s
		B = h
		x = 0
		goto a
	}
	d = aZ
	goto u
v:
	j = s
	goto w
x:
	if j != 0 {
		n = d
		t = j
		z = h
		goto c
	}
	if d&3 != 0 {
		n = d
		t = j
		z = h
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3&31 != 4 {
		n = d
		t = j
		z = h
		goto c
	}
	cC = *(*float64)(unsafe.Add(a, uint32(d+12)))
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	a4 = *(*int32)(unsafe.Add(a, _consts[79]))
	D = Z
	e = a4
	f = cC
	goto y
z:
	N = 0
	a6 = m.G1
	if a6 == 2 {
		goto I
	}
	O = D
	E = e
	F = 4
	G = 20
	aa = N
	ab = N
J:
	bh = m.G1
	if bh == 2 {
		goto K
	}
	P = N
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	H = O
	I = aa
	R = ab
N:
	bt = m.G1
	ad = 0
	if base.B2i32(bt == ad)|base.B2i32(P == ad) != 0 {
		goto O
	}
	g = H
P:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if g&3 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J&31 != 26 {
		goto d
	}
	if J&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J & -131078
	ah = J
	ai = af
R:
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	aj = ah
	ak = ai
	al = base.B2i32(bz&64 == 0)
S:
	if al != 0 {
		goto T
	}
	am = 1
U:
	if am != 0 {
		goto V
	}
W:
	bC = m.G1
	if bC == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	bM = m.G1
	if bM == at {
		v = D
		w = e
		B = f
		x = at
		goto a
	}
	c = as
	goto A
I:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = bb
	E = bg
	F = bc
	G = bd
	aa = be
	ab = bf
	goto J
f:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	as = 0
	goto e
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	P = bn
	goto L
M:
	bp = m.G0
	Q = bp - 16
	m.G0 = Q
	ac = 12
	bq = *(*int32)(unsafe.Add(a, uint32(O+28)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+ac)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+328)))
	H = bs
	I = Q
	R = Q + ac
	goto N
O:
	ae = 1
	m.StepsLeft = b - 1
	bu = Fn4460(m, H, E, F, ae, G, R)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == ae {
		ao = H
		ap = F
		aq = G
		ar = 0
		goto f
	}
	g = bu
	goto P
Q:
	aj = F
	ak = G
	al = E
	goto S
d:
	K = int32(uint32(af-12) >> 2)
	S = 127
	by = base.B2i32(uint32(K) < uint32(S))
	if uint32(K) < uint32(S) {
		goto Y
	}
	ag = S
Z:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ag<<19 | 1610612736
	ah = by
	ai = K
	goto R
Y:
	ag = K
	goto Z
T:
	am = bw
	goto U
V:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(P == 1) != 0 {
		goto aa
	}
ab:
	goto W
aa:
	m.StepsLeft = b - 1
	Fn4461(m, g)
	a = m.M
	b = m.StepsLeft
	an = 1
	bB = m.G1
	if bB == an {
		ao = g
		ap = aj
		aq = ak
		ar = an
		goto f
	}
	goto ab
X:
	m.G0 = I + 16
	as = g
	goto e
B:
	m.StepsLeft = b - 1
	cD = Fn9790(m, base.F64_convert_i32_s(q>>1), f)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(c+12))) = base.F64_div(float64(1), cD)
	if c == 0 {
		o = c
		u = e
		A = f
		goto b
	}
	if c&3 != 0 {
		o = c
		u = e
		A = f
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bO&8 != 0 {
		o = c
		u = e
		A = f
		goto b
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		v = c
		w = e
		B = f
		x = 2
		goto a
	}
	goto E
F:
	au = 3
	m.StepsLeft = b - 1
	bT = Fn6902(m, au, n)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		v = n
		w = t
		B = z
		x = au
		goto a
	}
	av = bT
	goto G
H:
	m.G0 = C + 16
	m.StepsLeft = b
	return o
q:
	ay = 0
	bX = m.G1
	if bX == 2 {
		goto ac
	}
	az = ay
ad:
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	aA = ay
af:
	cb = m.G1
	if cb == 0 {
		goto ag
	}
	T = az
ah:
	cd = m.G1
	aB = 0
	if base.B2i32(cd == aB)|base.B2i32(aA == aB) != 0 {
		goto ai
	}
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
al:
	cq = m.G1
	if cq == 1 {
		v = aw
		w = ax
		B = aE
		x = 4
		goto a
	}
	goto r
ac:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	az = b3
	goto ad
am:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aC
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aD
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aD
	goto al
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aA = ca
	goto af
ag:
	cc = *(*int32)(unsafe.Add(a, _consts[80]))
	T = cc
	goto ah
ai:
	aC = 0
	m.StepsLeft = b - 1
	Fn3993(m, T, 16951680, aC)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5953(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, d, c, ac, ad, aO int32
	var aP, aQ, aR, aS, aT, aU, i, aV, aW, ae, s, f, aX, t, aY, af int32
	var aZ, g, a0, a1, ag, a2, a3, I, a4, J, a5, K, a6, a7, a8, a9 int32
	var ba, j, bb, bc, bd, be, k, L, ah, ai, bf, bg, bh, bi, bj, bk int32
	var bl, u, bm, bn, aj, N, l, n, bo, ak, al, am, O, bp, an, bq int32
	var br, v, bs, bt, ao, bu, P, bv, bw, bx, ap, w, by, Q, R, bz int32
	var bA, bB, bC, bD, bE, o, bF, bG, bH, aq, ar, bI, S, bJ, x, bK int32
	var y, bL, as, bM, bN, bO, bP, bQ, p, bR, bS, bT, bU, bV, z, T int32
	var A, U, V, bW, bX, bY, bZ, b0, b1, b2, W, b3, at, b4, b5, X int32
	var b6, b7, Y, b8, b9, au, ca, av, cb, aw, ax, ay, cc, cd, ce, cf int32
	var cg, ch, q, ci, cj, ck, az, cl, Z, cm, aA, h, aB, cn, B, co int32
	var aa, cp, cq, cr, aC, e, cs, C, D, E, ct, cu, cv, cw, cx, cy int32
	var F, cz, cA, cB int32
	var cC, aD, aE, G, cD, cE, ab float64
	H = 0
	aF = m.G1
	if aF == 2 {
		goto i
	}
	d = l0
	c = l1
	ac = H
	ad = H
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	i = H
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	s = ac
	f = ad
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	t = s
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	g = t
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
t:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(i == ag) != 0 {
		goto u
	}
	I = g
v:
	a4 = m.G1
	if a4 == 0 {
		e = I
		goto a
	}
	J = I
w:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	S = J
y:
	bJ = m.G1
	if bJ == 0 {
		e = S
		goto a
	}
	x = S
c:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	y = x
A:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	Z = d
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	h = Z
	aB = y
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	aa = aB
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
	aC = aa
I:
	e = aC
a:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aK
	c = aN
	ac = aL
	ad = aM
	goto j
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = E
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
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
	i = aU
	goto l
m:
	aW = m.G0
	ae = aW - 16
	m.G0 = ae
	s = base.B2i32(d&1 == 0)
	f = ae
	goto n
o:
	if s != 0 {
		h = d
		aB = s
		goto E
	}
	if d == c {
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	t = base.B2i32(c == 0)
	goto p
K:
	e = 6
	goto a
L:
	e = 0
	goto a
q:
	if t != 0 {
		x = t
		goto c
	}
	af = c & 2
	if af != 0 {
		x = af
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	g = aZ&31 - 4
	goto r
s:
	switch g {
	case 0:
		J = g
		goto w
	default:
		x = g
		goto c
	case 6:
	}
	goto t
u:
	m.StepsLeft = b - 1
	a2 = Fn3305(m, c, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		C = d
		D = g
		E = 0
		goto b
	}
	I = a2
	goto v
x:
	K = 0
	a6 = m.G1
	if a6 == 2 {
		goto M
	}
	k = d
	L = c
	ah = K
	ai = K
	aD = float64(0)
N:
	bf = m.G1
	if bf == 2 {
		goto O
	}
	u = K
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	N = L
	l = ah
	n = ai
	G = aD
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	O = N
	ab = G
T:
	bp = m.G1
	an = 0
	if base.B2i32(bp == an)|base.B2i32(u == an) != 0 {
		goto U
	}
	v = O
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(u == 1) != 0 {
		goto W
	}
	P = v
X:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(u == 2) != 0 {
		goto Y
	}
	ap = l
Z:
	w = ap
d:
	by = m.G1
	if by == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = 1
	bI = m.G1
	if bI == ar {
		C = d
		D = J
		E = ar
		goto b
	}
	S = aq
	goto y
M:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	cC = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = bb
	L = be
	ah = bd
	ai = bc
	aD = cC
	goto N
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = R
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Q
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	aq = 0
	goto f
O:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	u = bl
	goto P
Q:
	bn = m.G0
	aj = bn - 16
	m.G0 = aj
	aE = *(*float64)(unsafe.Add(a, uint32(L+12)))
	N = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(aE)&9223372036854775807))
	l = 0
	n = aj
	G = aE
	goto R
S:
	if N != 0 {
		w = l
		goto d
	}
	m.StepsLeft = b - 1
	cD = Fn9788(m, G, n+8)
	a = m.M
	b = m.StepsLeft
	if base.F64_ne(cD, float64(0)) != 0 {
		w = l
		goto d
	}
	ak = 0
	al = base.B2i32(k&1 == ak)
	if al != ak {
		cE = *(*float64)(unsafe.Add(a, uint32(n)+8))
		O = al
		ab = cE
		goto T
	}
	if base.F64_eq(base.F64_convert_i32_s(k>>1), G) != 0 {
		goto ab
	}
	am = 0
ac:
	w = am
	goto d
ab:
	am = 6
	goto ac
U:
	m.StepsLeft = b - 1
	bq = Fn3299(m, ab)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		Q = O
		R = 0
		goto e
	}
	v = bq
	goto V
W:
	m.StepsLeft = b - 1
	bt = Fn3267(m, v)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bu = m.G1
	if bu == ao {
		Q = v
		R = ao
		goto e
	}
	P = bt
	goto X
Y:
	m.StepsLeft = b - 1
	bw = Fn3305(m, k, P)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		Q = P
		R = 2
		goto e
	}
	ap = bw
	goto Z
aa:
	m.G0 = n + 16
	aq = w
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 140
	y = f + 8
	goto A
B:
	as = 0
	bM = m.G1
	if bM == 2 {
		goto ad
	}
	z = 3284
	T = d
	A = c
	U = y
	V = as
ae:
	bW = m.G1
	if bW == 2 {
		goto af
	}
	W = as
ag:
	b3 = m.G1
	at = 0
	if base.B2i32(b3 == at)|base.B2i32(W == at) != 0 {
		goto ah
	}
	X = A
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	Y = V
ak:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(W == 1) != 0 {
		goto al
	}
	av = z
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G1
	if cl == 1 {
		C = d
		D = y
		E = 2
		goto b
	}
	Z = az
	goto C
ad:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = bR
	T = bV
	A = bS
	U = bT
	V = bU
	goto ae
h:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ay
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ax
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	az = 0
	goto g
af:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	W = b2
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn4500(m, A)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aw = A
		ax = V
		ay = 0
		goto h
	}
	X = b4
	goto ai
aj:
	m.StepsLeft = b - 1
	b7 = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	Y = b7
	goto ak
al:
	m.StepsLeft = b - 1
	b9 = Fn8127(m, z, T, X, U, 0, Y)
	a = m.M
	b = m.StepsLeft
	au = 1
	ca = m.G1
	if ca == au {
		aw = X
		ax = Y
		ay = au
		goto h
	}
	av = b9
	goto am
an:
	az = av
	goto g
D:
	if Z&-3 != 0 {
		goto ao
	}
	aA = 0
ap:
	e = aA
	goto a
ao:
	aA = 6
	goto ap
F:
	B = 2
	if h == 0 {
		e = B
		goto a
	}
	if h&2 != 0 {
		e = B
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 10 {
		e = B
		goto a
	}
	aa = B
	goto G
H:
	m.StepsLeft = b - 1
	cq = Fn3305(m, h, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		C = h
		D = aa
		E = 3
		goto b
	}
	aC = cq
	goto I
J:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn5984(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aT, aU, aV, aW, aX, t, aY, aZ, a0, a1, b, ai, aj, e, a2 int32
	var a3, a4, a5, a6, a7, a8, i, a9, ba, ak, u, d, bb, bc, v, bd int32
	var al, am, be, bf, bg, bh, bi, Q, bj, bk, bl, j, R, an, bm, bn int32
	var bo, bp, bq, br, bs, ao, bt, k, bu, ap, aq, bv, bw, w, bx, ar int32
	var by, bz, x, bA, bB, bC, bD, bE, bF, S, bG, bH, bI, T, bJ, y int32
	var bK, bL, bM, as, at, bN, bO, au, av, bP, bQ, l, z, bR, aw, bS int32
	var bT, bU, bV, bW, U, bX, bY, bZ, n, V, ax, b0, b1, b2, b3, b4 int32
	var b5, b6, ay, b7, o, b8, az, aA, b9, ca, A, cb, aB, cc, cd, B int32
	var ce, cf, cg, ch, ci, cj, W, ck, cl, cm, X, aC, cn, g, co, cp int32
	var aD, Y, Z, aE, cq, aa, aF, aG, cr, aH, aI, aJ, ab, ac, aK, cs int32
	var aL, p, q, aM, h, f, ct, C, cu, cv, cw, cx, cy, cz, D, cA int32
	var cB, cC, cD, E, ad, ae, af, cE, cF, cG, cH, cI, cJ, cK, cL, aN int32
	var aO, cM, cN, aP, cO, cP, cQ, cR, cS, cT, cU, F, cV, cW, cX, aQ int32
	var cY, G, cZ, H, r, I, c0, ag, aR, aS, c1, c2, ah, c3, c4, c5 int32
	var J, K, L, N, O, c6, c7, c8, c9, da, db, P, dc, dd, de int32
	s = 0
	aT = m.G1
	if aT == 2 {
		goto m
	}
	b = l0
	ai = s
	aj = s
	e = s
n:
	a2 = m.G1
	if a2 == 2 {
		goto o
	}
	i = s
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	u = ai
	d = aj
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	v = u
t:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(i == al) != 0 {
		goto u
	}
	y = v
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	at = y
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	l = at
	z = e
z:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	g = z
B:
	co = m.G1
	if co == 0 {
		goto C
	}
	h = l
	f = g
a:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	C = h
E:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	G = C
G:
	cZ = m.G1
	if base.B2i32(cZ == 0)&base.B2i32(G == 10) != 0 {
		ag = b
		aR = G
		aS = f
		goto H
	}
	H = b
	r = G
	I = f
d:
	c0 = m.G1
	if c0 == 0 {
		goto I
	}
	ag = H
	aR = r
	aS = I
H:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	ah = d
K:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = aY
	ai = a1
	aj = aZ
	e = a0
	goto n
c:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = O
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(P))) = J
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	m.StepsLeft = c
	return 0
o:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto p
q:
	ba = m.G0
	ak = ba - 16
	m.G0 = ak
	u = base.B2i32(b&1 == 0)
	d = ak
	goto r
s:
	if u != 0 {
		at = u
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	v = bc
	goto t
u:
	am = 0
	be = m.G1
	if be == 2 {
		goto O
	}
	j = v
	R = 62
	an = am
P:
	bm = m.G1
	if bm == 2 {
		goto Q
	}
	ao = am
R:
	bt = m.G1
	if bt == 0 {
		goto S
	}
	k = an
T:
	bu = m.G1
	ap = 0
	if base.B2i32(bu == ap)|base.B2i32(ao == ap) != 0 {
		goto U
	}
	w = j
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bJ = m.G1
	if bJ == 1 {
		J = b
		K = v
		L = d
		N = e
		O = 0
		goto c
	}
	y = T
	goto v
O:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j = bj
	R = bk
	an = bl
	goto P
X:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aq
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	T = 0
	goto e
Q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ao = bs
	goto R
S:
	if j != 0 {
		k = 0
		goto T
	}
	T = 1
	goto e
U:
	aq = 0
	m.StepsLeft = c - 1
	bv = Fn8618(m, j, R, aq)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto X
	}
	w = bv
	goto V
W:
	if w == 0 {
		x = k
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ar == 0 {
		x = k
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if by&15 == 7 {
		x = k
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	x = int32(uint32(bz)>>20) & 1
f:
	T = x
	goto e
w:
	bL = base.B2i32(y == 0)
	if y == 0 {
		h = bL
		f = e
		goto a
	}
	bM = base.B2i32(1 < b)
	if 1 < b {
		goto Y
	}
	as = 0
Z:
	H = bM
	r = as
	I = e
	goto d
Y:
	as = 6
	goto Z
y:
	bO = base.B2i32(b == 0)
	if b == 0 {
		h = bO
		f = e
		goto a
	}
	au = b & 2
	if au != 0 {
		h = au
		f = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = base.B2i32(av&31 != 10)
	if av&31 != 10 {
		h = bP
		f = e
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[17]))
	l = 0
	z = bQ
	goto z
A:
	aw = 0
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	n = z
	V = 62
	ax = aw
ab:
	b0 = m.G1
	if b0 == 2 {
		goto ac
	}
	ay = aw
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
	o = ax
af:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(ay == az) != 0 {
		goto ag
	}
	A = n
ah:
	cb = m.G1
	if cb == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = 1
	cn = m.G1
	if cn == aC {
		J = b
		K = l
		L = d
		N = z
		O = aC
		goto c
	}
	g = X
	goto B
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	n = bX
	V = bY
	ax = bZ
	goto ab
aj:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(W))) = n
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = o
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	X = 0
	goto g
ac:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ay = b6
	goto ad
ae:
	if n != 0 {
		o = 0
		goto af
	}
	X = 1
	goto g
ag:
	aA = 0
	m.StepsLeft = c - 1
	b9 = Fn8618(m, n, V, aA)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto aj
	}
	A = b9
	goto ah
ai:
	if A == 0 {
		B = o
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aB == 0 {
		B = o
		goto h
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cc&15 == 7 {
		B = o
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	B = int32(uint32(cd)>>20) & 1
h:
	X = B
	goto g
C:
	if g == 0 {
		h = l
		f = g
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cp&32 == 0 {
		H = b
		r = l
		I = g
		goto d
	}
	aD = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y&16384 == aD {
		goto ak
	}
	aa = 1
	aF = Y & 16744448
	if aF == 0 {
		p = aa
		goto b
	}
	aG = b + 12
	cr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cr == 0 {
		goto al
	}
	q = 0
i:
	if q != 0 {
		goto am
	}
	aM = 6
an:
	H = q
	r = aM
	I = g
	goto d
b:
	q = p
	goto i
j:
	p = 1
	goto b
k:
	ac = ab<<2 + aJ - 4
	aK = ab
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cs != 0 {
		goto ap
	}
	aL = aK - 1
	if aL != 0 {
		ac = ac - 4
		aK = aL
		goto ao
	}
	goto j
al:
	if aF == 32768 {
		p = aa
		goto b
	}
	aI = int32(uint32(Y)>>15) & 511
	if aI == 0 {
		p = aa
		goto b
	}
	aJ = aG
	ab = aI
	goto k
aq:
	aH = 1
	if Z != aH {
		aJ = aE
		ab = Z
		goto k
	}
	p = aH
	goto b
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if Z == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cq == 0 {
		goto aq
	}
	q = 0
	goto i
ap:
	q = 0
	goto i
am:
	aM = aD
	goto an
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	C = d + 12
	goto E
F:
	cv = m.G1
	if cv == 2 {
		goto ar
	}
	E = b
	ad = 62
	ae = 1
	af = C
as:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto at
	}
	aN = 0
au:
	if base.B2i32(cE == 0)|base.B2i32(aN == 0) != 0 {
		goto av
	}
	aP = E
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cY = m.G1
	if cY == 1 {
		J = b
		K = C
		L = d
		N = f
		O = 2
		goto c
	}
	G = aQ
	goto G
ar:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = cA
	ad = cB
	ae = cC
	af = cD
	goto as
ay:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aO
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = af
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aQ = 0
	goto l
at:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aN = cL
	goto au
av:
	aO = 0
	m.StepsLeft = c - 1
	cM = Fn8637(m, E, ad, ae, af, 10, aO)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ay
	}
	aP = cM
	goto aw
ax:
	aQ = aP
	goto l
I:
	m.G0 = d + 16
	m.StepsLeft = c
	return r
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = c2
	goto K
L:
	m.StepsLeft = c - 1
	Fn3479(m, ag, ah, 16836454)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		J = ag
		K = aR
		L = ah
		N = aS
		O = 3
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6028(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aF, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO, y, c, Z, k int32
	var aa, aP, aQ, aR, aS, aT, aU, aV, f, aW, aX, ab, d, e, aY, z int32
	var aZ, l, a0, ac, ad, a1, a2, K, a3, n, L, a4, g, a5, a6, a7 int32
	var a8, a9, o, ba, bb, bc, bd, be, ae, af, ag, N, A, bf, bg, bh int32
	var bi, bj, bk, bl, B, bm, bn, ah, bo, bp, p, C, D, bq, ai, br int32
	var aj, bs, bt, O, bu, E, bv, ak, F, bw, bx, al, by, q, bz, am int32
	var an, P, Q, bA, bB, bC, ao, bD, ap, bE, R, S, T, U, bF, bG int32
	var bH, bI, bJ, bK, r, bL, bM, bN, aq, ar, bO, h, bP, bQ, G, as int32
	var H, at, bR, au, av, i, I, bS, bT, bU, bV, aw, ax, V, W, ay int32
	var bW, J, bX, bY, bZ, az, aA, aB, X, b0, aC, aD, aE, b1, b2, Y int32
	var b3, b4, b5, s, t, u, v, b6, b7, b8, b9, ca, cb, w, cc, cd int32
	var ce int32
	_ = bT
	x = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	y = l0
	c = l1
	Z = x
	k = x
	aa = x
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	f = x
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	d = Z
	e = aa
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	z = y
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	l = z
m:
	a0 = m.G1
	ac = 0
	if base.B2i32(a0 == ac)|base.B2i32(f == ac) != 0 {
		goto n
	}
	K = k
o:
	a3 = m.G1
	if a3 == 0 {
		aA = l
		aB = d
		X = K
		goto p
	}
	n = l
	L = K
q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	h = L
s:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto t
	}
	G = base.B2i32(n < c)
u:
	if G != 0 {
		goto v
	}
	as = 1
w:
	if as != 0 {
		goto x
	}
	V = n
	W = G
y:
	ay = 1
	bW = m.G1
	if bW != 0 {
		goto z
	}
	J = V<<(uint(ay)%32) | ay
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	az = J
C:
	aA = az
	aB = W
	X = h
p:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	aC = aA
	aD = aB
	aE = X
E:
	b1 = m.G1
	if b1 == 0 {
		goto F
	}
	Y = aC
G:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = aK
	c = aO
	Z = aL
	k = aN
	aa = aM
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = v
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	m.StepsLeft = b
	return 0
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto g
h:
	aX = m.G0
	ab = aX - 32
	m.G0 = ab
	d = base.B2i32(c <= 1)
	e = ab
	goto i
j:
	if d != 0 {
		aC = y
		aD = d
		aE = k
		goto E
	}
	z = y >> 1
	goto k
l:
	if z != 0 {
		n = z
		L = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	l = e + 16
	goto m
n:
	ad = 1
	m.StepsLeft = b - 1
	a1 = Fn3065(m, ad, l)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == ad {
		s = l
		t = d
		u = k
		v = 0
		goto a
	}
	K = a1
	goto o
r:
	g = 0
	a5 = m.G1
	if a5 == 2 {
		goto K
	}
	ae = g
	af = g
	ag = g
	N = g
	A = g
L:
	bf = m.G1
	if bf == 2 {
		goto M
	}
	B = g
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	p = ae
	C = af
	D = ag
P:
	bq = m.G1
	if C != 0 {
		goto Q
	}
	ai = 1
R:
	if ai != 0 {
		goto S
	}
	E = p
T:
	bv = m.G1
	if bv == 0 {
		goto U
	}
	F = C
V:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(B == 1) != 0 {
		goto W
	}
	q = E
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	P = F
	Q = A
Z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(B == 2) != 0 {
		goto aa
	}
	ao = N
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
ad:
	ap = q
ae:
	bE = m.G1
	if bE == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	bO = m.G1
	if bO == ar {
		s = n
		t = d
		u = L
		v = ar
		goto a
	}
	h = aq
	goto s
K:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	be = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ae = ba
	af = bb
	ag = bc
	N = be
	A = bd
	goto L
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = U
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = N
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	aq = 0
	goto c
M:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = bl
	goto N
O:
	bn = m.G0
	ah = bn - 16
	m.G0 = ah
	bo = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	bp = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	p = bo
	C = base.B2i32(bp == 0)
	D = ah
	goto P
Q:
	ai = bq
	goto R
S:
	br = m.G1
	aj = 0
	if base.B2i32(br == aj)|base.B2i32(B == aj) != 0 {
		goto ag
	}
	O = p
ah:
	bu = m.G1
	if bu == 0 {
		ap = O
		goto ae
	}
	E = O
	goto T
ag:
	m.StepsLeft = b - 1
	bs = Fn4463(m, p, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		R = p
		S = C
		T = A
		U = 0
		goto b
	}
	O = bs
	goto ah
U:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ak
	F = ak
	goto V
W:
	m.StepsLeft = b - 1
	bx = Fn4462(m, F, E, 7, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	by = m.G1
	if by == al {
		R = E
		S = F
		T = A
		U = al
		goto b
	}
	q = bx
	goto X
Y:
	am = q + 20
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = q + 12
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	P = am
	Q = an
	goto Z
aa:
	m.StepsLeft = b - 1
	bB = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		R = q
		S = P
		T = Q
		U = 2
		goto b
	}
	ao = bB
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	goto ad
af:
	m.G0 = D + 16
	aq = ap
	goto c
t:
	G = d
	goto u
v:
	as = bP
	goto w
x:
	H = n
	at = G
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = m.G1
	if bR == 0 {
		goto aj
	}
	i = H
	I = at
ak:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 2) != 0 {
		goto al
	}
am:
	bV = m.G1
	if bV == 0 {
		goto an
	}
	ax = I
ao:
	V = i
	W = ax
	goto y
aj:
	au = base.I32_div_u_s(H, c)
	av = 1
	i = au
	I = (H-c*au)<<(uint(av)%32) | av
	goto ak
al:
	m.StepsLeft = b - 1
	bT = Fn3077(m, h, I)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		s = i
		t = I
		u = h
		v = 2
		goto a
	}
	goto am
an:
	aw = base.B2i32(uint32(c) <= uint32(i))
	if uint32(c) <= uint32(i) {
		H = i
		at = aw
		goto ai
	}
	ax = aw
	goto ao
z:
	J = V
	goto A
B:
	m.StepsLeft = b - 1
	bY = Fn3077(m, h, J)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		s = J
		t = W
		u = h
		v = 3
		goto a
	}
	az = bY
	goto C
D:
	m.G0 = e + 32
	m.StepsLeft = b
	return X
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	b2 = *(*int32)(unsafe.Add(a, _consts[15]))
	Y = b2
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16894088, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		s = Y
		t = aD
		u = aE
		v = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6115(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aq, ar, as, at, au, l, av, aw, n, G, ax, ay, az, aA, aB int32
	var aC, aD, j, aE, H, aF, d, c, y, aG, I, J, aH, aI, aJ, K int32
	var aK, aL, aM, aN, aO, L, aP, o, aQ, aR, aS, aT, aU, aV, aW, z int32
	var aX, N, aY, aZ, a0, O, P, a1, Q, a2, a3, a4, R, a5, a6, a7 int32
	var a8, a9, ba, S, bb, bc, bd, be, bf, bg, T, bh, bi, bj, U, V int32
	var A, bk, p, bl, bm, bn, bo, bp, bq, br, bs, W, bt, q, bu, bv int32
	var bw, bx, by, bz, bA, B, bB, X, bC, bD, bE, Y, Z, bF, aa, bG int32
	var bH, bI, ab, bJ, bK, bL, bM, bN, bO, ac, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, r, s, bY, bZ, b0, b1, b2, b3, t, b4, b5, b6 int32
	var ad, b7, b8, f, e, b9, C, ca, h, ae, af, ag, ah, ai, D, k float64
	var aj, cb, ak, g, cc, E, cd, i, al, am, an, ao, ap, F, u, ce float64
	var v, w float64
	x = 0
	ad = float64(0)
	aq = m.G1
	if aq == 2 {
		goto i
	}
	n = l0
	G = x
	f = ad
	e = ad
j:
	ax = m.G1
	if ax == 2 {
		goto k
	}
	j = x
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	d = n
	c = G
	y = x
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	J = y
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
r:
	aJ = m.G1
	K = 0
	if base.B2i32(aJ == K)|base.B2i32(j == K) != 0 {
		goto s
	}
	D = f
t:
	bf = m.G1
	if bf == 0 {
		A = c
		g = D
		goto d
	}
	k = D
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	aj = k
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	V = c
	ak = aj
z:
	A = V
	g = ak
d:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	p = A
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
D:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	F = e
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	u = F
c:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
K:
	bX = m.G1
	if bX == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*float64)(unsafe.Add(a, uint32(l)+16))
	b8 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	n = av
	G = aw
	f = b8
	e = b7
	goto j
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = s
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = w
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return float64(0)
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(n+16)))
	d = aF
	c = H
	y = base.B2i32(H&1 == 0)
	goto n
o:
	if y != 0 {
		J = base.B2i32(c == 0)
		goto p
	}
	I = c >> 1
	A = I
	g = base.F64_convert_i32_s(I)
	goto d
q:
	if J != 0 {
		k = f
		goto b
	}
	if c&2 != 0 {
		k = f
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aI&31 - 4 {
	case 0:
		aj = f
		goto x
	default:
		k = f
		goto b
	case 6:
	}
	goto r
s:
	aK = m.G1
	if aK == 2 {
		goto M
	}
	o = c
	C = float64(0)
N:
	aQ = m.G1
	if aQ == 2 {
		goto O
	}
	z = 0
P:
	aX = m.G1
	N = 0
	if base.B2i32(aX == N)|base.B2i32(z == N) != 0 {
		goto Q
	}
	h = C
R:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto S
	}
	O = base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000)))
T:
	if O != 0 {
		goto U
	}
	P = 1
V:
	if P != 0 {
		goto W
	}
	ag = h
X:
	a4 = m.G1
	if a4 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G1
	if be == 1 {
		r = c
		v = f
		w = e
		s = 0
		goto a
	}
	D = ai
	goto t
M:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	b9 = *(*float64)(unsafe.Add(a, uint32(L)+4))
	o = aP
	C = b9
	goto N
f:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = R
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	*(*float64)(unsafe.Add(a, uint32(S)+4)) = ah
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	ai = float64(0)
	goto e
O:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto P
Q:
	m.StepsLeft = b - 1
	ca = Fn3301(m, o)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ah = C
		R = 0
		goto f
	}
	h = ca
	goto R
S:
	O = o
	goto T
U:
	P = aZ
	goto V
W:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(z == 1) != 0 {
		goto Z
	}
aa:
	a3 = m.G1
	if a3 != 0 {
		goto ab
	}
	if base.F64_lt(h, float64(0)) != 0 {
		goto ac
	}
	ae = math.Float64frombits(uint64(0x7ff0000000000000))
ad:
	af = ae
ae:
	ag = af
	goto X
Z:
	m.StepsLeft = b - 1
	Fn4006(m, 16883574, 0)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a2 = m.G1
	if a2 == Q {
		ah = h
		R = Q
		goto f
	}
	goto aa
ab:
	af = h
	goto ae
ac:
	ae = math.Float64frombits(uint64(0xfff0000000000000))
	goto ad
Y:
	ai = ag
	goto e
u:
	m.StepsLeft = b - 1
	Fn3996(m, c, 4)
	a = m.M
	b = m.StepsLeft
	T = 1
	bh = m.G1
	if bh == T {
		r = c
		v = k
		w = e
		s = T
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	U = c + 12
	cb = *(*float64)(unsafe.Add(a, uint32(U)))
	V = U
	ak = cb
	goto z
A:
	if d&1 == 0 {
		p = base.B2i32(d == 0)
		goto B
	}
	m.StepsLeft = b
	return base.F64_div(g, base.F64_convert_i32_s(d>>1))
C:
	if p != 0 {
		u = e
		goto c
	}
	if d&2 != 0 {
		u = e
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bm&31 - 4 {
	case 0:
		goto K
	default:
		u = e
		goto c
	case 6:
	}
	goto D
E:
	bo = m.G1
	if bo == 2 {
		goto af
	}
	q = d
	E = float64(0)
ag:
	bu = m.G1
	if bu == 2 {
		goto ah
	}
	B = 0
ai:
	bB = m.G1
	X = 0
	if base.B2i32(bB == X)|base.B2i32(B == X) != 0 {
		goto aj
	}
	i = E
ak:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto al
	}
	Y = base.F64_ne(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000)))
am:
	if Y != 0 {
		goto an
	}
	Z = 1
ao:
	if Z != 0 {
		goto ap
	}
	an = i
aq:
	bI = m.G1
	if bI == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bS = m.G1
	if bS == 1 {
		r = p
		v = g
		w = e
		s = 2
		goto a
	}
	F = ap
	goto F
af:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	cc = *(*float64)(unsafe.Add(a, uint32(W)+4))
	q = bt
	E = cc
	goto ag
h:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*float64)(unsafe.Add(a, uint32(ac)+4)) = ao
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	ap = float64(0)
	goto g
ah:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	goto ai
aj:
	m.StepsLeft = b - 1
	cd = Fn3301(m, q)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ao = E
		ab = 0
		goto h
	}
	i = cd
	goto ak
al:
	Y = q
	goto am
an:
	Z = bD
	goto ao
ap:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(B == 1) != 0 {
		goto as
	}
at:
	bH = m.G1
	if bH != 0 {
		goto au
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto av
	}
	al = math.Float64frombits(uint64(0x7ff0000000000000))
aw:
	am = al
ax:
	an = am
	goto aq
as:
	m.StepsLeft = b - 1
	Fn4006(m, 16883574, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bG = m.G1
	if bG == aa {
		ao = i
		ab = aa
		goto h
	}
	goto at
au:
	am = i
	goto ax
av:
	al = math.Float64frombits(uint64(0xfff0000000000000))
	goto aw
ar:
	ap = an
	goto g
G:
	m.StepsLeft = b
	return base.F64_div(g, F)
H:
	m.StepsLeft = b - 1
	Fn3996(m, d, 4)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		r = p
		v = g
		w = u
		s = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ce = *(*float64)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b
	return base.F64_div(g, ce)
}
func Fn6146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj, ak, r, B, t int32
	var I, C, D, al, u, am, an, ao, ap, aq, ar, as, f, at, J, K int32
	var au, av, aw, ax, ay, L, az, aA, v, N, aB, aC, aD, aE, aF, aG int32
	var aH, O, aI, aJ, E, aK, P, aL, aM, Q, aN, aO, aP, aQ, aR, aS int32
	var aT, R, aU, aV, aW, S, aX, d, aY, aZ, F, T, g, e, U, w int32
	var a0, a1, x, a2, a3, V, a4, c, a5, y, a6, a7, a8, W, z, a9 int32
	var ba, bb, G, bc, bd, be, i, bf, bg, bh, X, A, H, bi, bj, bk int32
	var Y, bl, Z, bm, j, k, l, n, o, p, bn, bo, bp, bq, br, bs int32
	var q, bt, bu, bv int32
	s = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	r = l0
	B = l1
	t = l2
	I = s
	C = s
	D = s
d:
	al = m.G1
	if al != 0 {
		goto e
	}
	u = r << 1
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	f = s
h:
	at = m.G1
	J = 0
	if base.B2i32(at == J)|base.B2i32(f == J) != 0 {
		goto i
	}
	d = D
j:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto k
	}
	F = base.B2i32(r <= 0)
l:
	if F != 0 {
		goto m
	}
	T = 1
n:
	if T != 0 {
		goto o
	}
p:
	bm = m.G1
	if bm == 0 {
		goto q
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
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = af
	B = ak
	t = ag
	I = ah
	C = ai
	D = aj
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = p
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	m.StepsLeft = b
	return 0
e:
	u = I
	goto f
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	f = as
	goto h
i:
	K = 0
	au = m.G1
	if au == 2 {
		goto r
	}
	v = u
	N = K
s:
	aB = m.G1
	if aB == 2 {
		goto t
	}
	O = K
u:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	E = N
w:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(O == P) != 0 {
		goto x
	}
	Q = v
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	if aX == 1 {
		j = r
		k = B
		l = u
		n = C
		o = D
		p = 0
		goto a
	}
	d = S
	goto j
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	v = az
	N = aA
	goto s
A:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = E
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	S = 0
	goto b
t:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto u
v:
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	E = aJ
	goto w
x:
	m.StepsLeft = b - 1
	aL = Fn3063(m, E, v)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto A
	}
	Q = aL
	goto y
z:
	S = Q
	goto b
k:
	F = u
	goto l
m:
	T = aY
	goto n
o:
	g = r
	e = B
	U = F
	w = C
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
	x = U
D:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	c = x
F:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	z = w
J:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	G = z
L:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	i = c
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	A = i
	H = G
P:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	Y = A
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
T:
	goto p
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	x = a1
	goto D
E:
	m.StepsLeft = b - 1
	a3 = Fn6090(m, t, x)
	a = m.M
	b = m.StepsLeft
	V = 1
	a4 = m.G1
	if a4 == V {
		j = g
		k = e
		l = x
		n = w
		o = d
		p = V
		goto a
	}
	c = a3
	goto F
G:
	y = 1
	m.StepsLeft = b - 1
	Fn8722(m, t, c, y, y, y)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == y {
		j = g
		k = e
		l = c
		n = w
		o = d
		p = 2
		goto a
	}
	goto H
I:
	if c&1 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	a8 = Fn7945(m, c)
	a = m.M
	b = m.StepsLeft
	W = a8
V:
	z = W
	goto J
U:
	W = c<<8 | 14
	goto V
K:
	m.StepsLeft = b - 1
	ba = Fn3077(m, d, z)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = g
		k = e
		l = c
		n = z
		o = d
		p = 3
		goto a
	}
	G = ba
	goto L
M:
	m.StepsLeft = b - 1
	bd = Fn7929(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		j = g
		k = e
		l = c
		n = G
		o = d
		p = 4
		goto a
	}
	i = bd
	goto N
O:
	bg = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		goto W
	}
	X = i<<8 | 14
X:
	A = X
	H = bg
	goto P
W:
	m.StepsLeft = b - 1
	bh = Fn7945(m, i)
	a = m.M
	b = m.StepsLeft
	X = bh
	goto X
Q:
	m.StepsLeft = b - 1
	bj = Fn3077(m, d, A)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		j = g
		k = e
		l = A
		n = H
		o = d
		p = 5
		goto a
	}
	Y = bj
	goto R
S:
	Z = g - 1
	if Z != 0 {
		g = Z
		e = e + 4
		U = Y
		w = H
		goto B
	}
	goto T
q:
	m.StepsLeft = b
	return d
}
func Fn6202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, ag, C, d, D int32
	var j, E, w, ah, ai, aj, ak, al, am, an, k, ao, ap, F, x, G int32
	var aq, ar, H, as, f, c, p, at, I, J, au, av, aw, ax, ay, K int32
	var az, aA, q, L, aB, y, aC, aD, aE, aF, aG, aH, aI, aJ, N, aK int32
	var aL, z, aM, O, aN, aO, A, aP, aQ, aR, aS, aT, aU, P, aV, aW int32
	var aX, Q, aY, l, aZ, a0, n, R, a1, B, a2, a3, e, a4, r, a5 int32
	var S, a6, a7, o, a8, T, U, V, a9, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, h, bj, bk, bl int32
	i = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	C = l0
	d = l1
	D = i
	j = i
	E = i
	w = i
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	k = i
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	f = C
	c = D
	p = E
j:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(k == I) != 0 {
		goto k
	}
	l = w
l:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto m
	}
	n = base.B2i32(c < 0)
n:
	if n != 0 {
		goto o
	}
	R = 1
p:
	if R != 0 {
		goto q
	}
	U = n
	V = j
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 3) != 0 {
		goto u
	}
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = ab
	d = ag
	D = ac
	j = ad
	E = ae
	w = af
	goto f
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	m.StepsLeft = b
	return 0
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	goto h
i:
	ap = m.G0
	F = 16
	x = ap - F
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	G = d + F
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aq&32 != 0 {
		goto x
	}
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	f = x
	c = as
	p = H
	goto j
x:
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ar
	goto y
k:
	J = 0
	au = m.G1
	if au == 2 {
		goto z
	}
	q = d
	L = J
A:
	aB = m.G1
	if aB != 0 {
		goto B
	}
	y = 0
C:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto D
	}
	N = J
E:
	if base.B2i32(aC == 0)|base.B2i32(N == 0) != 0 {
		goto F
	}
	z = q
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = m.G1
	if aY == 1 {
		s = d
		t = j
		u = w
		v = 0
		goto a
	}
	l = Q
	goto l
I:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = y
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	Q = 0
	goto c
z:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	q = az
	L = aA
	goto A
B:
	y = L
	goto C
D:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto E
F:
	m.StepsLeft = b - 1
	aK = Fn3568(m, q)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto I
	}
	z = aK
	goto G
H:
	if z < 0 {
		A = y
		goto d
	}
	O = z & 16777215
	aN = *(*int32)(unsafe.Add(a, _consts[81]))
	if aN <= O {
		A = 0
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[48])))
	A = aO
d:
	Q = A
	goto c
m:
	n = d
	goto n
o:
	R = aZ
	goto p
q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	e = n
K:
	a4 = m.G1
	if a4 != 0 {
		goto L
	}
	r = c + 1
M:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
	o = r
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	U = e
	V = o
	goto r
J:
	B = 1
	m.StepsLeft = b - 1
	a2 = Fn4475(m, B, 16)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == B {
		s = n
		t = j
		u = l
		v = B
		goto a
	}
	e = a2
	goto K
L:
	r = j
	goto M
N:
	S = 1
	m.StepsLeft = b - 1
	a6 = Fn4475(m, r, S)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == S {
		s = e
		t = r
		u = l
		v = 2
		goto a
	}
	o = a6
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	if p == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, o, p, c)
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return e
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto t
u:
	m.StepsLeft = b - 1
	Fn4013(m, 16894700, f)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = U
		t = V
		u = l
		v = 3
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, c, r, k int32
	var s, D, E, al, am, an, ao, ap, aq, ar, t, as, at, F, au, l int32
	var d, av, G, H, aw, ax, I, J, u, v, ay, K, az, L, N, aA int32
	var O, n, e, aB, aC, w, aD, P, Q, R, aE, S, aF, aG, aH, o int32
	var aI, x, aJ, T, y, z, U, aK, h, aL, aM, p, aN, aO, A, aP int32
	var V, B, C, W, aQ, i, aR, aS, q, aT, aU, aV, X, Y, Z, aW int32
	var aX, aY, aZ, a0, a1, g, a2, a3, a4 int32
	var a5, a6 int64
	j = 0
	aa = m.G1
	if aa == 2 {
		goto h
	}
	c = l0
	r = l1
	k = l2
	s = j
	D = j
	E = j
i:
	al = m.G1
	if al == 2 {
		goto j
	}
	t = j
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	l = D
	d = E
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	u = s
	v = l
o:
	ay = m.G1
	K = 0
	if base.B2i32(ay == K)|base.B2i32(t == K) != 0 {
		goto p
	}
q:
	L = u
	N = v
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	n = L
	e = N
t:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto u
	}
	if n != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a5 = *(*int64)(unsafe.Add(a, uint32(c+188)))
	*(*int64)(unsafe.Add(a, uint32(w))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c+196)))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = a6
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	P = w
	Q = base.B2i32(aD&32 == 0)
v:
	if Q != 0 {
		goto w
	}
	R = 1
x:
	if R != 0 {
		goto y
	}
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
f:
	aU = m.G1
	if aU == 0 {
		goto B
	}
e:
	aV = m.G1
	if aV == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = af
	r = ag
	k = ah
	s = ak
	D = ai
	E = aj
	goto i
g:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Z
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	t = ar
	goto k
l:
	at = m.G0
	F = at - 32
	m.G0 = F
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+241))))
	l = base.B2i32(au&1 == 0)
	d = F
	goto m
n:
	if l != 0 {
		L = s
		N = l
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+36)))
	H = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+144)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+44)))
	I = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ax - I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I - H
	J = H - G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	u = G
	v = J
	goto o
p:
	m.StepsLeft = b - 1
	Fn6204(m, c, 17011710, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		X = u
		Y = v
		Z = 0
		goto g
	}
	goto q
s:
	O = *(*int32)(unsafe.Add(a, uint32(c+184)))
	n = base.B2i32(O == 0)
	e = O
	goto t
u:
	P = n
	Q = n
	goto v
w:
	R = aB
	goto x
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(t == 1) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto f
	}
	goto z
E:
	m.StepsLeft = b - 1
	Fn6369(m, c, e, r, k)
	a = m.M
	b = m.StepsLeft
	S = 1
	aF = m.G1
	if aF == S {
		X = P
		Y = e
		Z = S
		goto g
	}
	goto F
A:
	o = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aI = m.G0
	x = aI - 16
	m.G0 = x
	if o == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[50]))
	if aJ != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn9849(m, o)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = x + 16
	aO = m.G0
	A = aO - 16
	m.G0 = A
	if e == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[50]))
	if aP != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn9849(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = A + 16
	goto f
G:
	T = *(*int32)(unsafe.Add(a, _consts[46]))
	if T == 0 {
		goto I
	}
	h = T
J:
	if h == 0 {
		p = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[66]))
	if aL != 0 {
		p = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aM, o)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	aN = Fn4448(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, aN, o)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	z = 0
	if y == z {
		p = z
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if U == 0 {
		p = z
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(U+12)))
	h = aK
	goto J
H:
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	if V == 0 {
		goto K
	}
	i = V
L:
	if i == 0 {
		q = i
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[66]))
	if aR != 0 {
		q = i
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aS, e)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	aT = Fn4448(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, aT, e)
	a = m.M
	b = m.StepsLeft
	goto d
K:
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	C = 0
	if B == C {
		q = C
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if W == 0 {
		q = C
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	i = aQ
	goto L
B:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	goto e
C:
	m.G0 = d + 32
	goto D
}
func Fn6383(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, L, N, O, P, Q, l, R, S, T, U, b, x, y, z, V int32
	var W, X, Y, Z, aa, ab, n, ac, ad, j, A, B, ae, C, af, D int32
	var o, s, p, ag, E, ah, ai, F, aj, f, d, ak, al, am, G, an int32
	var ao, ap, t, aq, ar, q, as, at, H, e, au, g, av, aw, ax, I int32
	var h, i, ay, J, az, aA, K, aB, u, v, w, aC, aD, aE, aF, aG int32
	var aH, r, aI, aJ, aK int32
	k = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	b = l0
	x = k
	y = k
	z = k
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = k
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	o = x
	s = y
	p = z
h:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(n == E) != 0 {
		goto i
	}
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	f = o
	d = s
l:
	ak = m.G1
	if ak != 0 {
		goto m
	}
	if d != 0 {
		h = f
		i = d
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if al != 95 {
		h = f
		i = d
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	G = am & 64
n:
	an = m.G1
	if G|an == 0 {
		goto o
	}
p:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	q = f
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	H = q
t:
	e = H
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	I = d
w:
	h = e
	i = I
a:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	K = b
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = R
	x = U
	y = S
	z = T
	goto d
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = w
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	m.StepsLeft = c
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto f
g:
	ad = m.G0
	j = ad - 16
	m.G0 = j
	A = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	B = b + 40
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae - C
	af = *(*int32)(unsafe.Add(a, uint32(b+48)))
	D = af - C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	o = B
	s = D
	p = j
	goto h
i:
	m.StepsLeft = c - 1
	Fn6219(m, b, p, 16801885)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		u = o
		v = s
		w = 0
		goto b
	}
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+44)))
	f = F
	d = base.B2i32(uint32(aj) <= uint32(F))
	goto l
m:
	G = d
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if uint32(ao) < 2 {
		e = f
		goto u
	}
	goto p
q:
	t = 1
	m.StepsLeft = c - 1
	aq = Fn6365(m, b, t)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == t {
		u = f
		v = d
		w = t
		goto b
	}
	q = aq
	goto r
s:
	if q != 0 {
		h = q
		i = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+40)))
	H = at
	goto t
v:
	g = e + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = g
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av != 13 {
		h = e
		i = g
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if uint32(aw) <= uint32(g) {
		h = e
		i = g
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ax != 10 {
		h = e
		i = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = e + 2
	I = g
	goto w
x:
	J = 0
	m.StepsLeft = c - 1
	az = Fn6385(m, b, 314, J, 10, J)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		u = h
		v = i
		w = 2
		goto b
	}
	K = az
	goto y
z:
	m.G0 = p + 16
	m.StepsLeft = c
	return K
}
func Fn6391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ba, bb, bc, bd, be, d, bf, bg, bh, bi, bj, bk, e, x, H int32
	var j, am, an, bl, bm, bn, bo, bp, bq, br, I, bs, bt, ao, ap, J int32
	var c, aq, bu, bv, bw, y, z, A, bx, ar, K, by, bz, bA, bB, bC int32
	var k, bD, bE, bF, bG, bH, B, C, D, l, as, bI, bJ, bK, bL, bM int32
	var bN, bO, L, bP, bQ, at, bR, bS, f, au, bT, bU, av, aw, bV, bW int32
	var N, bX, bY, bZ, O, P, Q, b0, R, b1, b2, b3, ax, ay, az, aA int32
	var aB, b4, b5, b6, b7, b8, b9, n, ca, cb, cc, cd, ce, o, S, g int32
	var cf, aC, T, U, aD, p, q, aE, aF, aG, V, W, X, aH, aI, aJ int32
	var aK, Y, Z, aL, r, s, aM, aN, aO, aa, ab, ac, aP, aQ, aR, aS int32
	var aT, cg, ch, ci, ad, ae, cj, af, ck, cl, cm, cn, co, t, cp, cq int32
	var cr, cs, ct, E, F, G, u, aU, cu, cv, cw, cx, cy, cz, cA, ag int32
	var cB, cC, aV, cD, cE, h, aW, cF, cG, aX, aY, cH, cI, ah, cJ, cK int32
	var cL, ai, aj, ak, cM, al, cN, cO, cP, aZ, a0, a1, a2, a3, cQ, cR int32
	var cS, cT, cU, cV, v, cW, cX, cY, a4, cZ, c0, a5, a6, a7, a8, a9 int32
	var c1, c2, c3, c4, c5, c6, i, c7, c8, c9 int32
	_, _ = b1, cN
	w = 0
	ba = m.G1
	if ba == 2 {
		goto m
	}
	e = l0
	x = l1
	H = l2
	j = l3
	am = w
	an = w
n:
	bl = m.G1
	if bl == 2 {
		goto o
	}
	I = w
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	J = am
	c = an
	aq = w
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	y = e
	z = x
	A = H
t:
	bx = m.G1
	ar = 0
	if base.B2i32(bx == ar)|base.B2i32(I == ar) != 0 {
		goto u
	}
v:
	ce = m.G1
	if ce == 0 {
		goto b
	}
	o = y
	S = z
	g = A
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	ad = o
	ae = j
y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(I == 1) != 0 {
		goto z
	}
b:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
m:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = bf
	x = bg
	H = bh
	j = bi
	am = bk
	an = bj
	goto n
c:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = a9
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = J
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	m.StepsLeft = b
	return
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	I = br
	goto p
q:
	bt = m.G0
	ao = bt - 32
	m.G0 = ao
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e+240))))
	J = ap
	c = ao
	aq = base.B2i32(ap&1024 == 0)
	goto r
s:
	if aq != 0 {
		o = e
		S = x
		g = H
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e+144)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+148)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	y = bw
	z = c + 16
	A = bv
	goto t
u:
	K = 0
	by = m.G1
	if by == 2 {
		goto C
	}
	B = y
	C = A
	D = 16806847
	l = z
	as = K
D:
	bI = m.G1
	if bI == 2 {
		goto E
	}
	L = K
F:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	f = as
	au = K
H:
	bT = m.G1
	if bT == 0 {
		goto I
	}
J:
	bU = m.G1
	av = 0
	if base.B2i32(bU == av)|base.B2i32(L == av) != 0 {
		goto K
	}
	N = l
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	O = B
	P = C
	Q = D
N:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(L == 1) != 0 {
		goto O
	}
d:
	b3 = m.G1
	if b3 == 0 {
		goto P
	}
e:
	cd = m.G1
	if cd == 1 {
		a5 = y
		a6 = z
		a7 = A
		a8 = j
		a9 = 0
		goto c
	}
	goto v
C:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	B = bD
	C = bE
	D = bF
	l = bG
	as = bH
	goto D
f:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aB
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	goto e
E:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	L = bO
	goto F
G:
	bQ = m.G0
	at = bQ - 16
	m.G0 = at
	m.StepsLeft = b - 1
	bR = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	f = at
	au = base.B2i32(bS&-3 == 0)
	goto H
I:
	if au != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	goto J
K:
	aw = 0
	m.StepsLeft = b - 1
	bV = Fn4000(m, aw, B, C, D, l)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		ax = B
		ay = C
		az = D
		aA = l
		aB = aw
		goto f
	}
	N = bV
	goto L
M:
	bY = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	bZ = *(*int32)(unsafe.Add(a, _consts[52]))
	O = bZ
	P = f + 12
	Q = bY
	goto N
O:
	R = 1
	m.StepsLeft = b - 1
	b1 = Fn8712(m, Q, O, R, P)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == R {
		ax = O
		ay = P
		az = Q
		aA = N
		aB = R
		goto f
	}
	goto d
P:
	m.G0 = f + 16
	goto e
x:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aC - 70 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	case 14:
		goto h
	default:
	}
	switch aC - 102 {
	case 0:
		goto g
	default:
	case 14:
		goto h
	}
a:
	ch = *(*int32)(unsafe.Add(a, uint32(o+144)))
	ci = *(*int32)(unsafe.Add(a, uint32(o+148)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ad = ci
	ae = ch
	goto y
i:
	cg = aT | J&64508
	*(*uint16)(unsafe.Add(a, uint32(o+240))) = uint16(cg)
	goto b
g:
	if j != 5 {
		goto a
	}
	Y = g
	Z = 16872869
	aL = 5
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if s != 0 {
		goto R
	}
	aM = 0
S:
	if aM == 0 {
		goto T
	}
	if uint32((r-65)&255) < 26 {
		goto U
	}
	aa = r
V:
	if uint32((s-65)&255) < 26 {
		goto W
	}
	ab = s
X:
	if aa == ab&255 {
		goto Y
	}
	if base.I32_extend8_s(ab) < base.I32_extend8_s(aa) {
		goto Z
	}
	aQ = -1
aa:
	aR = aQ
ab:
	aS = aR
ac:
	if aS != 0 {
		goto a
	}
	aT = 0
	goto i
h:
	if j != 4 {
		goto a
	}
	T = g
	U = 16866700
	aD = 4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if q != 0 {
		goto ae
	}
	aE = 0
af:
	if aE == 0 {
		goto ag
	}
	if uint32((p-65)&255) < 26 {
		goto ah
	}
	V = p
ai:
	if uint32((q-65)&255) < 26 {
		goto aj
	}
	W = q
ak:
	if V == W&255 {
		goto al
	}
	if base.I32_extend8_s(W) < base.I32_extend8_s(V) {
		goto am
	}
	aI = -1
an:
	aJ = aI
ao:
	aK = aJ
ap:
	if aK != 0 {
		goto a
	}
	aT = 1
	goto i
ae:
	aE = p
	goto af
ag:
	if q&255 != 0 {
		goto aq
	}
	aF = 0
ar:
	if p != 0 {
		goto as
	}
	aG = aF
at:
	aK = aG
	goto ap
aq:
	aF = -1
	goto ar
as:
	aG = 1
	goto at
ah:
	V = p | 32
	goto ai
aj:
	W = q | 32
	goto ak
al:
	X = 1
	aH = aD - X
	if aH == 0 {
		aJ = 0
		goto ao
	}
	T = T + X
	U = U + X
	aD = aH
	goto ad
am:
	aI = 1
	goto an
R:
	aM = r
	goto S
T:
	if s&255 != 0 {
		goto au
	}
	aN = 0
av:
	if r != 0 {
		goto aw
	}
	aO = aN
ax:
	aS = aO
	goto ac
au:
	aN = -1
	goto av
aw:
	aO = 1
	goto ax
U:
	aa = r | 32
	goto V
W:
	ab = s | 32
	goto X
Y:
	ac = 1
	aP = aL - ac
	if aP == 0 {
		aR = 0
		goto ab
	}
	Y = Y + ac
	Z = Z + ac
	aL = aP
	goto Q
Z:
	aQ = 1
	goto aa
z:
	af = 0
	ck = m.G1
	if ck == 2 {
		goto ay
	}
	E = ad
	F = ae
	G = 16815997
	u = c
	aU = af
az:
	cu = m.G1
	if cu == 2 {
		goto aA
	}
	ag = af
aB:
	cB = m.G1
	if cB == 0 {
		goto aC
	}
	h = aU
	aW = af
aD:
	cF = m.G1
	if cF == 0 {
		goto aE
	}
aF:
	cG = m.G1
	aX = 0
	if base.B2i32(cG == aX)|base.B2i32(ag == aX) != 0 {
		goto aG
	}
	ah = u
aH:
	cJ = m.G1
	if cJ == 0 {
		goto aI
	}
	ai = E
	aj = F
	ak = G
aJ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ag == 1) != 0 {
		goto aK
	}
j:
	cP = m.G1
	if cP == 0 {
		goto aL
	}
k:
	a4 = 1
	cZ = m.G1
	if cZ == a4 {
		a5 = ad
		a6 = S
		a7 = g
		a8 = ae
		a9 = a4
		goto c
	}
	goto b
ay:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+16))
	E = cp
	F = cq
	G = cr
	u = cs
	aU = ct
	goto az
l:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = a3
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	goto k
aA:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ag = cA
	goto aB
aC:
	cC = m.G0
	aV = cC - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	cD = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	h = aV
	aW = base.B2i32(cE&-3 == 0)
	goto aD
aE:
	if aW != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	goto aF
aG:
	aY = 0
	m.StepsLeft = b - 1
	cH = Fn4000(m, aY, E, F, G, u)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aZ = E
		a0 = F
		a1 = G
		a2 = u
		a3 = aY
		goto l
	}
	ah = cH
	goto aH
aI:
	cK = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	cL = *(*int32)(unsafe.Add(a, _consts[52]))
	ai = cL
	aj = h + 12
	ak = cK
	goto aJ
aK:
	al = 1
	m.StepsLeft = b - 1
	cN = Fn8712(m, ak, ai, al, aj)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == al {
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = ah
		a3 = al
		goto l
	}
	goto j
aL:
	m.G0 = h + 16
	goto k
A:
	m.G0 = c + 32
	goto B
}
func Fn6583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, v, f int32
	var O, w, Y, x, P, aP, y, aQ, aR, aS, aT, aU, aV, aW, k, aX int32
	var Z, z, aY, aZ, a0, a1, a2, A, a3, a4, a5, a6, c, l, o, aa int32
	var a7, a8, a9, ba, bb, bc, bd, Q, be, n, bf, bg, ab, ac, ad, B int32
	var C, bh, R, ae, bi, af, bj, bk, bl, ag, bm, ah, D, E, bn, bo int32
	var S, bp, ai, bq, br, aj, ak, al, am, bs, bt, bu, bv, bw, bx, F int32
	var by, bz, bA, an, bB, g, bC, bD, G, bE, bF, bG, bH, bI, bJ, ao int32
	var bK, bL, H, T, bM, bN, bO, bP, bQ, bR, bS, bT, ap, bU, bV, aq int32
	var bW, bX, bY, bZ, b0, b1, b2, ar, b3, b4, b5, as, at, b6, d, b7 int32
	var b8, I, J, b9, ca, cb, cc, cd, ce, au, cf, cg, K, U, ch, ci int32
	var cj, ck, cl, cm, cn, co, av, cp, cq, aw, cr, cs, ct, cu, cv, cw int32
	var cx, ax, cy, cz, cA, ay, cB, h, cC, L, cD, az, aA, V, cE, cF int32
	var cG, aB, N, cH, W, cI, cJ, cK, cL, aC, X, cM, p, q, r, s int32
	var t, u, cN, cO, cP, cQ, cR, cS, i, cT, cU, cV int32
	j = 0
	aD = m.G1
	if aD == 2 {
		goto i
	}
	v = l0
	f = l1
	O = j
	w = j
	Y = j
	x = j
	P = j
j:
	aP = m.G1
	if aP != 0 {
		goto k
	}
	y = 0
l:
	aQ = m.G1
	if aQ == 2 {
		goto m
	}
	k = j
n:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(k == Z) != 0 {
		goto o
	}
	g = P
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	G = O
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	d = G
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	I = w
	J = x
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	h = f
x:
	cC = m.G1
	if cC != 0 {
		goto y
	}
	L = base.B2i32(h == 2)
z:
	cD = m.G1
	if cD == 0 {
		goto A
	}
	V = I
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
	aB = V
D:
	N = aB
c:
	cH = m.G1
	if cH == 0 {
		goto E
	}
	W = h
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
H:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
	aC = y
J:
	X = aC
d:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = aI
	f = aO
	O = aJ
	w = aK
	Y = aL
	x = aM
	P = aN
	goto j
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = u
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	m.StepsLeft = b
	return 0
k:
	y = Y
	goto l
m:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	k = aW
	goto n
o:
	z = 0
	aY = m.G1
	if aY == 2 {
		goto L
	}
	c = v
	l = 18074828
	o = z
	aa = z
M:
	a7 = m.G1
	if a7 == 2 {
		goto N
	}
	Q = z
O:
	be = m.G1
	if be != 0 {
		goto P
	}
	n = base.B2i32(c == 0)
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	ad = z
	B = o
	C = n
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
U:
	bi = m.G1
	af = 0
	if base.B2i32(bi == af)|base.B2i32(Q == af) != 0 {
		goto V
	}
W:
	bk = m.G1
	if bk == 0 {
		goto X
	}
Y:
	bl = m.G1
	if bl == 0 {
		goto Z
	}
	D = B
	E = C
b:
	bn = m.G1
	if bn == 0 {
		goto aa
	}
	S = l
ab:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(Q == 1) != 0 {
		goto ac
	}
ad:
	br = m.G1
	if br == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = m.G1
	if bB == 1 {
		p = f
		q = O
		r = w
		s = x
		t = P
		u = 0
		goto a
	}
	g = an
	goto p
L:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = a3
	l = a4
	o = a6
	aa = a5
	goto M
f:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = am
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ak
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	an = 0
	goto e
N:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Q = bd
	goto O
P:
	n = aa
	goto Q
R:
	if n != 0 {
		D = o
		E = n
		goto b
	}
	if c&3 != 0 {
		D = o
		E = n
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&31 != 12 {
		D = o
		E = n
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ab & -2
	ad = ac
	B = ab
	C = ac
	goto S
T:
	R = ad
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == R {
		goto Y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if ae != 0 {
		R = ae
		goto af
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4019(m, C, l)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		aj = l
		ak = B
		al = C
		am = 0
		goto f
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ag = c + 20
	if B&1 != 0 {
		goto ag
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bm
ah:
	an = ah
	goto e
ag:
	ah = ag
	goto ah
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	S = bo
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4020(m, c, S)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bq = m.G1
	if bq == ai {
		aj = S
		ak = D
		al = E
		am = ai
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bD = *(*int32)(unsafe.Add(a, _consts[82]))
	G = bD
	goto r
s:
	bF = m.G1
	if bF == 2 {
		goto ai
	}
	H = f
	T = G
aj:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto ak
	}
	ap = 0
al:
	if base.B2i32(bM == 0)|base.B2i32(ap == 0) != 0 {
		goto am
	}
	aq = H
an:
	bW = m.G1
	if bW == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = 1
	b6 = m.G1
	if b6 == at {
		p = f
		q = G
		r = w
		s = x
		t = g
		u = at
		goto a
	}
	d = as
	goto t
ai:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	bL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	H = bK
	T = bL
	goto aj
ap:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = H
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	as = 0
	goto g
ak:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ap = bT
	goto al
am:
	m.StepsLeft = b - 1
	bU = Fn8485(m, H, T, 2)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ap
	}
	aq = bU
	goto an
ao:
	as = aq
	goto g
u:
	b8 = *(*int32)(unsafe.Add(a, _consts[83]))
	I = 0
	J = b8
	goto v
w:
	ca = m.G1
	if ca == 2 {
		goto aq
	}
	K = f
	U = J
ar:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto as
	}
	av = 0
at:
	if base.B2i32(ch == 0)|base.B2i32(av == 0) != 0 {
		goto au
	}
	aw = K
av:
	cr = m.G1
	if cr == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cB = m.G1
	if cB == 1 {
		p = f
		q = d
		r = I
		s = J
		t = g
		u = 2
		goto a
	}
	h = ay
	goto x
aq:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(au)))
	cg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	K = cf
	U = cg
	goto ar
ax:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = K
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = U
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	ay = 0
	goto h
as:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	av = co
	goto at
au:
	m.StepsLeft = b - 1
	cp = Fn8485(m, K, U, 2)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ax
	}
	aw = cp
	goto av
aw:
	ay = aw
	goto h
y:
	L = J
	goto z
A:
	if L != 0 {
		N = I
		goto c
	}
	az = 0
	aA = base.B2i32(h&1 == az)
	if aA != az {
		V = aA
		goto B
	}
	N = h >> 1
	goto c
C:
	m.StepsLeft = b - 1
	cF = Fn5901(m, h)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = h
		q = d
		r = V
		s = L
		t = g
		u = 3
		goto a
	}
	aB = cF
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	W = base.B2i32(d == 2)
	goto F
G:
	if W != 0 {
		X = y
		goto d
	}
	if d&1 == 0 {
		goto H
	}
	X = d >> 1
	goto d
I:
	m.StepsLeft = b - 1
	cK = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		p = W
		q = d
		r = N
		s = L
		t = g
		u = 4
		goto a
	}
	aC = cK
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = X
	m.StepsLeft = b
	return v
}
func Fn6615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, F, G, H, I, p, J, K, L, N, u, c, x, y, O int32
	var P, Q, R, S, T, U, d, V, W, z, X, j, k, Y, Z, q int32
	var aa, A, B, ab, ac, ad, ae, l, n, af, C, ag, ah, ai, aj, e int32
	var D, ak, al, r, am, an, ao, ap, o, aq, ar, as, at, au, av, aw int32
	var v, w, ax, ay, az, f, g, h, i, aA, aB, aC, aD, aE, aF, s int32
	var aG, aH, aI int32
	t = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	u = l0
	c = l1
	x = t
	y = t
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	d = t
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	j = x
	k = y
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	q = u
j:
	aa = m.G1
	A = 0
	if base.B2i32(aa == A)|base.B2i32(d == A) != 0 {
		goto k
	}
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	l = q
	n = j
n:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	aj = m.G1
	if aj == 0 {
		goto b
	}
	e = l
	D = n
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	r = D
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
	}
	o = r
y:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 4) != 0 {
		goto z
	}
A:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(d == 5) != 0 {
		goto B
	}
C:
	au = m.G1
	if au == 0 {
		goto D
	}
	v = e
	w = c
E:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 6) != 0 {
		goto F
	}
b:
	az = m.G1
	if az == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	u = J
	c = K
	x = L
	y = N
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 16
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = U
	goto f
g:
	W = m.G0
	z = W - 16
	m.G0 = z
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+277))))
	j = base.B2i32(X != 1)
	k = z
	goto h
i:
	if j != 0 {
		e = u
		D = j
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	q = k + 12
	goto j
k:
	B = 1
	m.StepsLeft = b - 1
	Fn4524(m, B, q)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == B {
		f = q
		g = c
		h = j
		i = 0
		goto a
	}
	goto l
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c+128)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+132)))
	l = ae
	n = ad
	goto n
o:
	m.StepsLeft = b - 1
	Fn4524(m, l, n)
	a = m.M
	b = m.StepsLeft
	C = 1
	ag = m.G1
	if ag == C {
		f = l
		g = c
		h = n
		i = C
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		f = l
		g = c
		h = n
		i = 2
		goto a
	}
	goto r
t:
	al = *(*int32)(unsafe.Add(a, uint32(c+260)))
	r = al
	goto u
v:
	m.StepsLeft = b - 1
	Fn4515(m, e, r)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		f = e
		g = c
		h = r
		i = 3
		goto a
	}
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c+256)))
	o = ap
	goto y
z:
	m.StepsLeft = b - 1
	Fn4515(m, e, o)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		f = e
		g = c
		h = o
		i = 4
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn6616(m, e, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		f = e
		g = c
		h = o
		i = 5
		goto a
	}
	goto C
D:
	av = *(*int32)(unsafe.Add(a, uint32(c+132)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+128)))
	v = av
	w = aw
	goto E
F:
	m.StepsLeft = b - 1
	Fn4524(m, v, w)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		f = v
		g = w
		h = o
		i = 6
		goto a
	}
	goto b
G:
	m.G0 = k + 16
	goto H
}
func Fn6626(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, as, at, au, av, aw, e, ax, ay, az, aA, aB, aC, f, Y, Z int32
	var y, z, A, aD, aE, aF, aG, aH, aI, aJ, n, aK, B, aL, o, C int32
	var aM, aa, D, aN, aO, aP, aQ, aR, p, aS, aT, aU, aV, E, F, q int32
	var ab, aW, aX, aY, aZ, a0, a1, a2, ac, a3, a4, i, G, H, a5, ad int32
	var I, a6, a7, ae, a8, a9, ba, bb, bc, bd, be, r, bf, bg, bh, af int32
	var bi, ag, bj, j, J, bk, ah, ai, k, s, aj, c, ak, al, bl, bm int32
	var bn, bo, g, t, l, bp, bq, am, br, u, bs, an, ao, K, ap, bt int32
	var v, L, bu, N, O, w, x, bv, bw, bx, P, Q, by, aq, ar, bz int32
	var bA, R, S, T, U, V, W, X, bB, bC, bD, bE, bF, bG, h, bH int32
	var bI, bJ int32
	d = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	f = l0
	Y = d
	Z = d
	y = d
	z = d
	A = d
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	n = d
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	o = Y
	C = Z
j:
	aM = m.G1
	aa = 0
	if base.B2i32(aM == aa)|base.B2i32(n == aa) != 0 {
		goto k
	}
	ag = o
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	ah = ag
	ai = C
	k = z
	s = A
n:
	aj = f
	c = ah
	ak = ai
	al = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = m.G1
	if bl == 0 {
		goto p
	}
	g = aj
	t = ak
	l = al
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	u = t
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	v = u
	L = l
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	w = v
	x = L
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
A:
	P = w
	Q = x
c:
	by = m.G1
	if by == 0 {
		goto B
	}
C:
	aq = P
	ar = Q
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
a:
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ax
	Y = aC
	Z = ay
	y = az
	z = aA
	A = aB
	goto f
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = X
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	m.StepsLeft = b
	return
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	n = aJ
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(f+84)))
	aL = base.B2i32(B == 0)
	if B == 0 {
		goto a
	}
	o = B
	C = aL
	goto j
k:
	D = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	E = o
	F = 3708
	q = D
	ab = D
G:
	aW = m.G1
	if aW == 2 {
		goto H
	}
	ac = D
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	G = F
	H = ab
K:
	a5 = m.G1
	ad = 0
	if base.B2i32(a5 == ad)|base.B2i32(ac == ad) != 0 {
		goto L
	}
	ae = q
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		R = f
		S = o
		T = C
		U = y
		V = z
		W = A
		X = 0
		goto b
	}
	ag = af
	goto l
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	E = aS
	F = aT
	q = aU
	ab = aV
	goto G
O:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = I
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	af = 0
	goto d
H:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ac = a2
	goto I
J:
	a4 = m.G0
	i = a4 - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	G = i + 8
	H = i
	goto K
L:
	I = 0
	m.StepsLeft = b - 1
	a6 = Fn7479(m, E, 4158, I, G, I)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto O
	}
	ae = a6
	goto M
N:
	m.G0 = H + 16
	af = ae
	goto d
m:
	j = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if j == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	bk = base.B2i32(j == J)
	if j == J {
		goto a
	}
	ah = J
	ai = bk
	k = j
	s = f + 84
	goto n
p:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(c-8)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bo
	t = bm
	l = bn
	goto q
r:
	m.StepsLeft = b - 1
	bq = Fn7464(m, t, l, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		R = g
		S = c
		T = t
		U = l
		V = k
		W = s
		X = am
		goto b
	}
	u = bq
	goto s
t:
	if u != 0 {
		aq = u
		ar = l
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = 4
	K = c + ao
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(an+ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	v = base.B2i32(bt != 1)
	L = K
	goto u
v:
	if v != 0 {
		P = v
		Q = L
		goto c
	}
	N = c - 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		P = N
		Q = O
		goto c
	}
	w = N
	x = O
	goto w
x:
	m.StepsLeft = b - 1
	Fn6628(m, x)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		R = g
		S = c
		T = w
		U = x
		V = k
		W = s
		X = 2
		goto b
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	goto A
B:
	m.StepsLeft = b - 1
	Fn4615(m, c-12)
	a = m.M
	b = m.StepsLeft
	goto C
E:
	bA = base.B2i32(k != g)
	if k != g {
		aj = bA
		c = g
		ak = aq
		al = ar
		goto o
	}
	goto a
	goto a
}
func Fn6664(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, as, at, au, av, aw, s, ax, ay, az, b, t, K, aA, aB, aC int32
	var aD, aE, aF, aG, u, aH, aI, aJ, f, aK, v, L, w, N, aL, k int32
	var aM, x, aN, aO, O, P, aP, aQ, aR, l, n, aS, y, Q, aT, o int32
	var z, A, d, aU, R, g, aV, aW, aX, aY, aZ, h, a0, a1, a2, a3 int32
	var a4, e, S, T, U, V, a5, a6, a7, a8, a9, ba, bb, W, bc, bd int32
	var X, Y, Z, be, aa, bf, ab, B, i, p, bg, bh, C, D, bi, ac int32
	var ad, bj, bk, q, bl, ae, af, bm, ag, bn, bo, bp, ah, ai, bq, br int32
	var bs, bt, bu, bv, bw, j, bx, by, bz, aj, bA, E, bB, bC, ak, bD int32
	var F, G, al, am, an, H, I, bE, bF, ao, bG, ap, aq, ar, bH, bI int32
	var bJ, bK, bL, bM, J, bN, bO, bP int32
	_ = bF
	r = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	b = l0
	t = r
	K = r
i:
	aA = m.G1
	if aA == 2 {
		goto j
	}
	u = r
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	n = K
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	A = t
	d = n
o:
	aU = m.G1
	R = 0
	if base.B2i32(aU == R)|base.B2i32(u == R) != 0 {
		goto p
	}
	E = A
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	am = E
	an = d
s:
	H = am
	I = an
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
a:
	m.StepsLeft = c
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b = ax
	t = az
	K = ay
	goto i
e:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ar
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	m.StepsLeft = c
	return
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto k
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI&31 != 1 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aJ != 0 {
		goto a
	}
	f = 0
	aK = m.G0
	v = aK - 16
	m.G0 = v
	if b == f {
		l = f
		goto c
	}
	if b&3 != 0 {
		l = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[46]))
	if L == 0 {
		goto u
	}
	k = L
v:
	if k != 0 {
		goto w
	}
x:
	x = k
f:
	m.StepsLeft = c - 1
	aN = Fn4448(m, x)
	a = m.M
	c = m.StepsLeft
	O = aN
y:
	P = 0
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if aP == P {
		l = P
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+36)))
	l = base.B2i32(O != aR)
c:
	m.G0 = v + 16
	n = base.B2i32(l == 0)
	goto m
z:
	aO = *(*int32)(unsafe.Add(a, uint32(k+328)))
	O = aO
	goto y
u:
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	if w == 0 {
		x = f
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if N == 0 {
		x = f
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N+12)))
	k = aL
	goto v
w:
	aM = *(*int32)(unsafe.Add(a, _consts[66]))
	if aM == 0 {
		goto z
	}
	goto x
n:
	if n != 0 {
		H = t
		I = n
		goto d
	}
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y&31 != 26 {
		goto b
	}
	if y&127002 == 53274 {
		goto b
	}
	if y&131072 != 0 {
		goto A
	}
	Q = 1610612736
B:
	o = Q
C:
	z = o & 335544320
	if z != 0 {
		H = z
		I = o
		goto d
	}
	A = z
	d = o
	goto o
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	o = aT
	goto C
A:
	Q = 1879048193
	goto B
p:
	g = 0
	aV = m.G1
	if aV == 2 {
		goto D
	}
	e = d
	S = g
	T = g
	U = g
	V = g
E:
	a5 = m.G1
	if a5 == 2 {
		goto F
	}
	W = g
G:
	bc = m.G1
	if bc == 0 {
		goto H
	}
	ab = S
	B = T
	i = U
	p = V
I:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	C = ab
	D = B
K:
	bi = m.G1
	ac = 0
	if base.B2i32(bi == ac)|base.B2i32(W == ac) != 0 {
		goto L
	}
	q = i
M:
	bl = m.G1
	if q != 0 {
		goto N
	}
	ae = 1
O:
	if ae == 0 {
		ag = q
		goto P
	}
	af = q
Q:
	bm = m.G1
	if bm == 0 {
		ai = e&1811415040 | 335544321
		goto R
	}
	ag = af
P:
	bn = m.G1
	if bn != 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, _consts[84]))
	bp = base.I32_div_s(ag-bo, int32(20))
	ah = bp | e&1878523904 | 268435456
T:
	ai = ah
R:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G1
	if bA == 1 {
		ap = A
		aq = d
		ar = 0
		goto e
	}
	E = aj
	goto q
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = a0
	S = a4
	T = a1
	U = a2
	V = a3
	goto E
V:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	aj = 0
	goto g
F:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	W = bb
	goto G
H:
	bd = m.G0
	X = 16
	Y = bd - X
	m.G0 = Y
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	be = *(*int32)(unsafe.Add(a, _consts[84]))
	aa = be + e&524287*20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aa+X))))
	ab = Z
	B = base.B2i32(uint32(Z) <= uint32(bf))
	i = aa
	p = Y
	goto I
J:
	if B != 0 {
		af = i
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, _consts[86]))
	C = p + 15
	D = bh
	goto K
L:
	ad = 1
	m.StepsLeft = c - 1
	bj = Fn7401(m, i, D, 2, C, ad)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == ad {
		goto V
	}
	q = bj
	goto M
N:
	ae = bl
	goto O
S:
	ah = e
	goto T
U:
	m.G0 = p + 16
	aj = ai
	goto g
r:
	if E&67108864 != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[84]))
	ak = bC + d&524287*20
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	F = int32(uint32(d)>>19) & 255
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ak+17))))
	if uint32(G) < uint32(F) {
		goto W
	}
	al = G
X:
	if uint32(al) <= uint32(bD) {
		goto a
	}
	am = G
	an = F
	goto s
W:
	al = F
	goto X
t:
	m.StepsLeft = c - 1
	bF = Fn4481(m, b)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bG = m.G1
	if bG == ao {
		ap = H
		aq = I
		ar = ao
		goto e
	}
	goto a
	goto a
}
func Fn6678(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, a2, a3, a4, a5, a6, J, a7, a8, a9, c, al, am, ba, bb, bc int32
	var bd, be, bf, bg, i, bh, bi, v, w, bj, an, K, bk, bl, bm, bn int32
	var bo, j, bp, bq, br, bs, bt, L, N, x, ao, ap, bu, bv, bw, bx int32
	var by, bz, bA, aq, bB, bC, O, ar, P, Q, bD, as, bE, bF, at, bG int32
	var bH, bI, bJ, bK, bL, bM, k, bN, bO, bP, au, bQ, l, bR, bS, y int32
	var bT, R, bU, bV, bW, bX, bY, n, bZ, b0, b1, b2, b3, S, T, z int32
	var av, aw, b4, b5, b6, b7, b8, b9, ca, ax, cb, cc, U, ay, V, W int32
	var cd, az, ce, cf, aA, cg, ch, ci, cj, ck, cl, cm, o, cn, co, cp int32
	var aB, aC, cq, X, cr, aD, p, cs, A, ct, d, cu, cv, cw, cx, cy int32
	var e, cz, cA, cB, cC, cD, cE, cF, Y, B, C, aE, aF, aG, aH, cG int32
	var cH, cI, cJ, cK, cL, cM, aI, cN, cO, aJ, aK, cP, aL, q, r, cQ int32
	var cR, g, Z, aa, cS, aM, cT, cU, aN, cV, ab, aO, cW, aP, cX, aQ int32
	var h, cY, cZ, c0, c1, c2, c3, c4, f, c5, c6, c7, aR, c8, ac, c9 int32
	var da, D, db, dc, s, dd, ad, de, df, dg, dh, di, t, dj, dk, dl int32
	var dm, dn, ae, af, E, aS, aT, do, dp, dq, dr, ds, dt, du, aU, dv int32
	var dw, ag, aV, ah, ai, dx, aW, dy, dz, aX, dA, dB, dC, dD, dE, dF int32
	var dG, u, dH, dI, dJ, aY, dK, aZ, dL, aj, dM, a0, a1, dN, F, G int32
	var H, dO, dP, dQ, dR, dS, dT, ak, dU, dV, dW int32
	I = 0
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	c = l0
	al = I
	am = I
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	i = I
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	v = al
	w = am
o:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(i == an) != 0 {
		goto p
	}
	l = w
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	y = v
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	X = y
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	A = X
w:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ac = A
y:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	D = ac
A:
	db = m.G1
	if db == 0 {
		goto B
	}
	s = D
C:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	aZ = c
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	aj = s
d:
	dM = m.G1
	if dM != 0 {
		goto G
	}
	a0 = 0
H:
	a1 = a0
I:
	dN = m.G1
	if dN == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = a7
	al = a9
	am = a8
	goto k
b:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = H
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = c
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = G
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	m.StepsLeft = b
	return 0
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto m
n:
	bi = *(*int32)(unsafe.Add(a, _consts[87]))
	v = 1
	w = bi
	goto o
p:
	K = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	L = c
	N = w
	x = 1
	ao = K
	ap = K
L:
	bu = m.G1
	if bu == 2 {
		goto M
	}
	aq = K
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	P = ao
	Q = ap
P:
	bD = m.G1
	as = 0
	if base.B2i32(bD == as)|base.B2i32(aq == as) != 0 {
		goto Q
	}
	at = x
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		F = v
		G = w
		H = 0
		goto b
	}
	l = au
	goto q
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	br = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	L = bp
	N = bq
	x = br
	ao = bt
	ap = bs
	goto L
T:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	au = 0
	goto e
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aq = bA
	goto N
O:
	bC = m.G0
	O = bC - 16
	m.G0 = O
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ar
	P = ar
	Q = O
	goto P
Q:
	m.StepsLeft = b - 1
	bE = Fn8635(m, P, L, N, x)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto T
	}
	at = bE
	goto R
S:
	m.G0 = Q + 16
	au = at
	goto e
r:
	if l != 0 {
		a1 = v
		goto I
	}
	bS = *(*int32)(unsafe.Add(a, _consts[88]))
	y = bS
	goto s
t:
	R = 0
	bU = m.G1
	if bU == 2 {
		goto U
	}
	S = c
	T = y
	z = 1
	av = R
	aw = R
V:
	b4 = m.G1
	if b4 == 2 {
		goto W
	}
	ax = R
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	V = av
	W = aw
Z:
	cd = m.G1
	az = 0
	if base.B2i32(cd == az)|base.B2i32(ax == az) != 0 {
		goto aa
	}
	aA = z
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	cq = m.G1
	if cq == aC {
		F = y
		G = l
		H = aC
		goto b
	}
	X = aB
	goto u
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	S = bZ
	T = b0
	z = b1
	av = b3
	aw = b2
	goto V
ad:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = V
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	aB = 0
	goto f
W:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ax = ca
	goto X
Y:
	cc = m.G0
	U = cc - 16
	m.G0 = U
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ay
	V = ay
	W = U
	goto Z
aa:
	m.StepsLeft = b - 1
	ce = Fn8635(m, V, S, T, z)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto ad
	}
	aA = ce
	goto ab
ac:
	m.G0 = W + 16
	aB = aA
	goto f
v:
	if X != 0 {
		goto ae
	}
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	p = c + 4
c:
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	A = cs
	goto w
ae:
	m.StepsLeft = b
	return 2
g:
	switch c {
	case 0:
		p = 18725124
		goto c
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if c&1 != 0 {
		goto ah
	}
	aD = 18726620
ai:
	p = aD
	goto c
ag:
	p = 18725120
	goto c
af:
	p = 18725116
	goto c
ah:
	aD = 18725052
	goto ai
x:
	d = 0
	cu = m.G1
	if cu == 2 {
		goto aj
	}
	Y = A
	B = d
	C = d
	aE = d
	aF = d
	aG = d
	aH = d
ak:
	cG = m.G1
	if cG == 2 {
		goto al
	}
	aI = d
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	aL = Y
	q = aF
	r = aG
ao:
	cQ = m.G1
	if cQ == 0 {
		goto ap
	}
	g = aL
	Z = aE
	aa = aH
aq:
	cS = m.G1
	aM = 0
	if base.B2i32(cS == aM)|base.B2i32(aI == aM) != 0 {
		goto ar
	}
	aN = q
as:
	cV = m.G1
	if cV == 0 {
		goto at
	}
	aQ = g
au:
	h = aQ
a:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c8 = m.G1
	if c8 == 1 {
		F = A
		G = l
		H = 2
		goto b
	}
	ac = aR
	goto y
aj:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 28
	cy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Y = cz
	B = cA
	C = cB
	aE = cF
	aF = cC
	aG = cD
	aH = cE
	goto ak
aw:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 28
	aR = 0
	goto h
al:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aI = cM
	goto am
an:
	cO = m.G0
	aJ = cO - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	aK = Fn6056(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn8710(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = aK
	q = cP
	r = aJ
	goto ao
ap:
	if q != 0 {
		cR = *(*int32)(unsafe.Add(a, _consts[89]))
		g = 0
		Z = r + 12
		aa = cR
		goto aq
	}
	h = 0
	goto a
ar:
	m.StepsLeft = b - 1
	cT = Fn7464(m, aa, q, Z)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aw
	}
	aN = cT
	goto as
at:
	if aN == 0 {
		h = g
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if aO == 0 {
		h = g
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if cW == 0 {
		h = g
		goto a
	}
	if B != 0 {
		goto ax
	}
ay:
	aP = 1
	if C == 0 {
		h = aP
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	aQ = aP
	goto au
ax:
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	goto ay
av:
	m.G0 = r + 16
	aR = h
	goto h
z:
	if ac == 0 {
		da = *(*int32)(unsafe.Add(a, uint32(c)))
		D = base.B2i32(da&31 != 12)
		goto A
	}
	m.StepsLeft = b
	return 3
B:
	if D != 0 {
		aj = D
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, _consts[90]))
	s = dc
	goto C
D:
	ad = 0
	de = m.G1
	if de == 2 {
		goto az
	}
	ae = c
	af = s
	E = 1
	aS = ad
	aT = ad
aA:
	do = m.G1
	if do == 2 {
		goto aB
	}
	aU = ad
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	ah = aS
	ai = aT
aE:
	dx = m.G1
	aW = 0
	if base.B2i32(dx == aW)|base.B2i32(aU == aW) != 0 {
		goto aF
	}
	aX = E
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dK = m.G1
	if dK == 1 {
		F = s
		G = l
		H = 3
		goto b
	}
	aZ = aY
	goto E
az:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 20
	di = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	dk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ae = dj
	af = dk
	E = dl
	aS = dn
	aT = dm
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
	u = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ah
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 20
	aY = 0
	goto i
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aU = du
	goto aC
aD:
	dw = m.G0
	ag = dw - 16
	m.G0 = ag
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aV
	ah = aV
	ai = ag
	goto aE
aF:
	m.StepsLeft = b - 1
	dy = Fn8635(m, ah, ae, af, E)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aI
	}
	aX = dy
	goto aG
aH:
	m.G0 = ai + 16
	aY = aX
	goto i
F:
	if aZ == 0 {
		aj = s
		goto d
	}
	m.StepsLeft = b
	return 4
G:
	a0 = aj
	goto H
J:
	m.StepsLeft = b
	return a1
}
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, R, S, T, U, l, V, W, X, Y, Z, d, g, A, v int32
	var w, aa, ab, ac, ad, ae, af, ag, f, ah, ai, B, e, aj, C, ak int32
	var al, c, am, an, D, E, ao, F, ap, aq, G, ar, H, as, I, at int32
	var J, o, p, au, av, aw, x, ax, K, q, ay, az, r, aA, aB, aC int32
	var L, s, N, aD, aE, t, aF, aG, aH, y, aI, z, O, aJ, P, aK int32
	var aL, h, i, j, k, aM, aN, aO, aP, aQ, aR, n, aS, aT, aU int32
	u = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	d = l0
	g = l1
	A = l2
	v = u
	w = u
c:
	aa = m.G1
	if aa == 2 {
		goto d
	}
	f = u
e:
	ah = m.G1
	if ah == 0 {
		goto f
	}
	e = A
g:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(f == C) != 0 {
		goto h
	}
	c = v
i:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto j
	}
	D = base.B2i32(2 <= uint32(d))
k:
	if D != 0 {
		goto l
	}
	E = 1
m:
	if E != 0 {
		goto n
	}
	z = d
	O = g
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 5) != 0 {
		goto p
	}
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = V
	g = Z
	A = W
	v = X
	w = Y
	goto c
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = k
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	m.StepsLeft = b
	return 0
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
	goto e
f:
	ai = m.G0
	B = ai - 32
	m.G0 = B
	e = B
	goto g
h:
	m.StepsLeft = b - 1
	ak = Fn6773(m)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = d
		i = g
		j = v
		k = 0
		goto a
	}
	c = ak
	goto i
j:
	D = w
	goto k
l:
	E = am
	goto m
n:
	ao = m.G1
	if d != 0 {
		goto s
	}
	F = 1
t:
	if F != 0 {
		goto u
	}
	K = d
	q = g
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	r = K
x:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	L = r
z:
	s = L
	N = q
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	t = N
C:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	y = s
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	z = y
	O = t
	goto o
s:
	F = ao
	goto t
u:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	H = d
H:
	as = m.G1
	if as == 0 {
		goto I
	}
	o = H
	p = g
J:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	x = o
L:
	ax = m.G1
	if ax == 0 {
		goto M
	}
	K = x
	q = p
	goto v
G:
	m.StepsLeft = b - 1
	aq = Fn6775(m, e, 16, c)
	a = m.M
	b = m.StepsLeft
	G = 1
	ar = m.G1
	if ar == G {
		h = d
		i = g
		j = c
		k = G
		goto a
	}
	H = aq
	goto H
I:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = base.B2i32(1 < uint32(I))
	if 1 < uint32(I) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	J = 5
O:
	o = J
	p = at
	goto J
N:
	J = 4
	goto O
K:
	m.StepsLeft = b - 1
	av = Fn3274(m, e, o, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		h = o
		i = p
		j = c
		k = 2
		goto a
	}
	x = av
	goto L
M:
	base.MemoryFill(m, e, int32(0), int32(16))
	s = x
	N = p
	goto A
w:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	r = az
	goto x
y:
	m.StepsLeft = b - 1
	aB = Fn6098(m, r)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		h = r
		i = q
		j = c
		k = 3
		goto a
	}
	L = aB
	goto z
B:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aE
	goto C
D:
	m.StepsLeft = b - 1
	aG = Fn6776(m, 18076100, c, s)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		h = s
		i = t
		j = c
		k = 4
		goto a
	}
	y = aG
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.G0 = e + 32
	m.StepsLeft = b
	return t
p:
	P = 1
	m.StepsLeft = b - 1
	Fn8601(m, z, 0, P)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == P {
		h = z
		i = O
		j = c
		k = 5
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aK, aL, aM, aN, aO, E, aP, aQ, aR, c, d, Z, aS, aT, aU int32
	var aV, aW, aX, aY, e, aZ, a0, aa, a1, ab, a2, o, ac, a3, a4, a5 int32
	var a6, ad, ae, p, t, af, a7, a8, ag, a9, ba, ah, g, bb, ai, bc int32
	var bd, be, bf, bg, aj, bh, bi, u, ak, bj, bk, bl, bm, bn, bo, bp int32
	var al, bq, br, F, bs, am, bt, bu, an, bv, bw, bx, by, bz, bA, bB int32
	var ao, bC, bD, bE, ap, aq, bF, h, bG, ar, as, bH, bI, bJ, bK, bL int32
	var v, bM, bN, bO, bP, G, H, I, J, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, at, au, bY, bZ, q, b0, b1, b2, b3, b4, b5, b6, w, b7, b8 int32
	var b9, av, ca, x, cb, y, cc, cd, ce, cf, cg, i, ch, ci, cj, ck int32
	var cl, cm, K, z, L, r, N, aw, cn, co, cp, cq, cr, cs, ct, O int32
	var cu, cv, f, P, A, Q, s, cw, ax, R, cx, ay, az, cy, cz, S int32
	var cA, aA, T, U, cB, cC, aB, cD, aC, cE, aD, aE, aF, aG, cF, cG int32
	var cH, cI, cJ, cK, j, cL, cM, cN, aH, cO, aI, cP, aJ, V, cQ, cR int32
	var B, cS, cT, cU, C, W, cV, X, cW, cX, k, l, n, cY, cZ, c0 int32
	var c1, c2, c3, Y, c4, c5, c6 int32
	D = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	c = l0
	d = l2
	Z = D
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	e = D
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	o = Z
	ac = D
l:
	a3 = m.G1
	if a3 != 0 {
		goto m
	}
	if o != 0 {
		aJ = c
		V = o
		goto n
	}
	if c == 0 {
		goto o
	}
	if c <= 0 {
		C = c
		W = o
		goto b
	}
	ad = base.B2i32(c != 1)
	if c != 1 {
		C = c
		W = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = ae
	t = ad
	af = base.B2i32(ae&1 == 0)
p:
	a7 = m.G1
	if af|a7 == 0 {
		goto q
	}
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(e == ag) != 0 {
		goto r
	}
	ah = p
s:
	g = ah
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	h = t
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	x = g
x:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	aI = x
z:
	cP = m.G1
	if cP == 0 {
		goto A
	}
	aJ = aI
	V = h
n:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	B = aJ
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	C = B
	W = V
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	cX = m.G1
	if cX == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = aP
	d = aQ
	Z = aR
	goto h
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = n
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	m.StepsLeft = b
	return 0
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e = aY
	goto j
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = a0 & 1040384
	if aa != 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ab = a1
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = base.B2i32(a2 == 2)
	ac = aa
	goto l
J:
	ab = d + 16
	goto K
m:
	p = c
	t = o
	af = l1
	goto p
o:
	if ac == 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
		m.StepsLeft = b
		return a6
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b
	return a4
q:
	g = p >> 1
	goto t
r:
	m.StepsLeft = b - 1
	a9 = Fn5901(m, p)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = p
		l = t
		n = 0
		goto a
	}
	ah = a9
	goto s
u:
	ai = 0
	bc = m.G1
	if bc == 2 {
		goto L
	}
	u = g
	ak = ai
M:
	bj = m.G1
	if bj == 2 {
		goto N
	}
	al = ai
O:
	bq = m.G1
	if bq == 0 {
		goto P
	}
	F = ak
Q:
	bs = m.G1
	am = 0
	if base.B2i32(bs == am)|base.B2i32(al == am) != 0 {
		goto R
	}
	an = u
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	bF = m.G1
	if bF == aq {
		k = g
		l = t
		n = aq
		goto a
	}
	h = ap
	goto v
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	u = bh
	ak = bi
	goto M
U:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = u
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = F
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ap = 0
	goto c
N:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	al = bp
	goto O
P:
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	F = br
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn3063(m, F, u)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto U
	}
	an = bt
	goto S
T:
	ap = an
	goto c
w:
	ar = 2
	as = 0
	bH = m.G1
	if bH == ar {
		goto V
	}
	G = h
	H = ar
	I = g
	J = as
W:
	bQ = m.G1
	bR = m.G1
	if bR == 2 {
		goto X
	}
	at = as
Y:
	if base.B2i32(bQ == 0)|base.B2i32(at == 0) != 0 {
		goto Z
	}
	q = J
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		k = g
		l = h
		n = 2
		goto a
	}
	x = av
	goto x
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	G = bM
	H = bN
	I = bO
	J = bP
	goto W
ac:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = au
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	av = 0
	goto d
X:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	at = bX
	goto Y
Z:
	au = 0
	m.StepsLeft = b - 1
	bY = Fn4463(m, au, 20506, 16)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ac
	}
	q = bY
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = I
	*(*int32)(unsafe.Add(a, uint32(q+8))) = H
	*(*int32)(unsafe.Add(a, uint32(q+4))) = G
	av = q
	goto d
y:
	y = 0
	cc = m.G1
	if cc == 2 {
		goto ad
	}
	K = d
	z = 3169
	L = y
	r = 3864
	N = x
	aw = y
ae:
	cn = m.G1
	if cn == 2 {
		goto af
	}
	O = y
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	A = K
	Q = L
	s = aw
ai:
	cw = m.G1
	if A != 0 {
		goto aj
	}
	ax = 1
ak:
	R = 0
	cx = m.G1
	if base.B2i32(cx == R)|base.B2i32(O == R) != 0 {
		goto al
	}
	ay = R
am:
	if ay != 0 {
		goto an
	}
	S = Q
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	T = A
	U = z
aq:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(O == 1) != 0 {
		goto ar
	}
	aC = r
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		k = x
		l = h
		n = 3
		goto a
	}
	aI = aH
	goto z
ad:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	K = ch
	z = ci
	L = cj
	r = ck
	N = cl
	aw = cm
	goto ae
f:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aG
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	aH = 0
	goto e
af:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	O = ct
	goto ag
ah:
	cv = m.G0
	f = cv - 32
	m.G0 = f
	P = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	A = base.B2i32(r == P)
	Q = P
	s = f
	goto ai
aj:
	ax = cw
	goto ak
al:
	ay = ax
	goto am
an:
	az = 0
	m.StepsLeft = b - 1
	cy = Fn6413(m, r, N, az, -1)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aD = A
		aE = z
		aF = Q
		aG = az
		goto f
	}
	S = cy
	goto ao
ap:
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	T = s + 8
	U = aA
	goto aq
ar:
	m.StepsLeft = b - 1
	cC = Fn8784(m, 4743, T, S, U)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cD = m.G1
	if cD == aB {
		aD = T
		aE = U
		aF = S
		aG = aB
		goto f
	}
	aC = cC
	goto as
at:
	m.G0 = s + 32
	aH = aC
	goto e
A:
	m.StepsLeft = b
	return h
B:
	cR = *(*int32)(unsafe.Add(a, _consts[91]))
	B = cR
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16883677, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		k = B
		l = V
		n = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	X = 1
	m.StepsLeft = b - 1
	Fn8601(m, C, X, X)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == X {
		k = C
		l = W
		n = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, P, Q, R, S, T, e, U, V, W, X, Y, Z, c, d, E int32
	var v, F, G, aa, ab, ac, ad, ae, af, ag, h, ah, ai, aj, w, ak int32
	var al, k, l, am, H, an, ao, I, ap, n, x, aq, J, ar, as, K int32
	var L, i, at, au, f, o, av, aw, N, ax, y, ay, z, az, aA, p int32
	var aB, aC, aD, A, aE, B, aF, C, q, aG, aH, aI, O, D, aJ, r int32
	var s, t, u, aK, aL, aM, aN, aO, aP, g, aQ, aR, aS int32
	j = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	c = l0
	d = l1
	E = l2
	v = j
	F = j
	G = j
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	h = j
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	k = E
	l = G
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	n = d
	x = F
k:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(h == J) != 0 {
		goto l
	}
	K = x
m:
	L = n
	i = K
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	f = L
	o = v
p:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	y = o
r:
	ay = m.G1
	if ay != 0 {
		goto s
	}
	z = base.B2i32(y == 0)
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	p = z
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	A = p
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	q = f
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	O = q
B:
	D = O
b:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = U
	d = Z
	E = V
	v = W
	F = X
	G = Y
	goto e
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = u
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	m.StepsLeft = b
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	h = ag
	goto g
h:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if ai&4064 != 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	w = aj
E:
	ak = *(*int32)(unsafe.Add(a, uint32(w+4)))
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	k = al
	l = ak
	goto i
D:
	w = c + 16
	goto E
j:
	if d == 0 {
		L = d
		i = 3
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	an = base.B2i32(H&32 == 0)
	if H&32 == 0 {
		goto F
	}
	I = d + 12
G:
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	n = ap
	x = an
	goto k
F:
	ao = *(*int32)(unsafe.Add(a, uint32(d+20)))
	I = ao
	goto G
l:
	m.StepsLeft = b - 1
	ar = Fn6859(m, n)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		r = n
		s = v
		t = x
		u = 0
		goto a
	}
	K = ar
	goto m
o:
	au = *(*int32)(unsafe.Add(a, _consts[92]))
	f = 2
	o = au
	goto p
q:
	m.StepsLeft = b - 1
	aw = Fn6075(m, k, o)
	a = m.M
	b = m.StepsLeft
	N = 1
	ax = m.G1
	if ax == N {
		r = f
		s = o
		t = i
		u = N
		goto a
	}
	y = aw
	goto r
s:
	z = y
	goto t
u:
	if z != 0 {
		D = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[92]))
	p = aA
	goto v
w:
	m.StepsLeft = b - 1
	aC = Fn6075(m, l, p)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = f
		s = p
		t = i
		u = 2
		goto a
	}
	A = aC
	goto x
y:
	if A == 0 {
		D = f
		goto b
	}
	B = 0
	if c == B {
		C = B
		goto c
	}
	if c&3 != 0 {
		C = B
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	C = int32(uint32(aF) >> 31)
c:
	q = C
	goto z
A:
	m.StepsLeft = b - 1
	aH = Fn5923(m, k, l, i, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		r = q
		s = A
		t = i
		u = 3
		goto a
	}
	O = aH
	goto B
C:
	m.StepsLeft = b
	return D
}
func Fn6948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, c, j int32
	var Q, R, S, T, U, aP, aQ, aR, aS, aT, aU, aV, V, aW, aX, W int32
	var B, p, aY, X, aZ, k, a0, a1, a2, a3, l, a4, C, a5, Y, D int32
	var E, Z, a6, n, a7, a8, q, a9, ba, aa, ab, o, bb, ac, ad, ae int32
	var r, F, G, s, H, bc, af, I, bd, be, bf, bg, bh, h, bi, bj int32
	var bk, bl, bm, bn, J, t, u, v, ag, ah, bo, bp, bq, br, bs, bt int32
	var bu, K, bv, bw, L, ai, bx, by, bz, w, x, N, bA, aj, ak, bB int32
	var bC, d, bD, bE, al, y, z, O, bF, am, an, ao, bG, ap, aq, ar int32
	var as, bH, at, bI, bJ, au, av, aw, ax, bK, bL, bM, bN, bO, bP, i int32
	var bQ, bR, bS, ay, bT, A, bU, az, aA, P, bV, bW, bX, bY, bZ, b0 int32
	var b1, f, b2, b3, b4 int32
	var aB, aC int64
	g = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	j = l1
	Q = g
	R = g
	S = g
	T = g
	U = g
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	V = g
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	B = Q
	p = T
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	r = c
	F = B
	G = R
	s = S
	H = U
o:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(V == af) != 0 {
		goto p
	}
	A = r
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
s:
	P = A
e:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = aI
	j = aJ
	Q = aK
	R = aO
	S = aL
	T = aM
	U = aN
	goto i
u:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 28
	m.StepsLeft = b
	return 0
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	V = aV
	goto k
l:
	aX = m.G0
	W = aX - 16
	m.G0 = W
	B = base.B2i32(c == 2)
	p = W
	goto m
n:
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&4127 != 13 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aZ < j<<1 {
		goto a
	}
	if X&8192 != 0 {
		goto v
	}
w:
	l = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if l == 0 {
		P = c
		goto e
	}
	a4 = m.G0
	C = a4 - 16
	m.G0 = C
	if l == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[50]))
	if a5 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9849(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = C + 16
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	P = c
	goto e
a:
	ba = *(*int32)(unsafe.Add(a, _consts[93]))
	aa = j<<3 + 36
	ab = 52
	if uint32(ab) < uint32(aa) {
		goto y
	}
	o = ab
z:
	bb = base.B2i32(uint32(o) < 513)
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	if uint32(o) < 513 {
		goto A
	}
	ad = 52
B:
	if uint32(o) < 513 {
		goto C
	}
	ae = 8205
D:
	r = ba
	F = bb
	G = ae
	s = ad
	H = ac
	goto o
v:
	k = c + 36
	if k != 0 {
		goto E
	}
F:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c+44))) = aC
	*(*int64)(unsafe.Add(a, uint32(k))) = aC
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 & -8193
	goto w
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < a0 {
		goto G
	}
H:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(k))) = aB
	goto F
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	m.StepsLeft = b - 1
	Fn9849(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn9849(m, a2)
	a = m.M
	b = m.StepsLeft
	goto H
x:
	Y = *(*int32)(unsafe.Add(a, _consts[46]))
	if Y == 0 {
		goto I
	}
	n = Y
J:
	if n == 0 {
		q = n
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[66]))
	if a7 != 0 {
		q = n
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn4538(m, a8, l)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	a9 = Fn4448(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, a9, l)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	E = 0
	if D == E {
		q = E
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if Z == 0 {
		q = E
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	n = a6
	goto J
y:
	o = aa
	goto z
A:
	ad = o
	goto B
C:
	ae = 13
	goto D
p:
	I = 0
	bd = m.G1
	if bd == 2 {
		goto K
	}
	J = H
	t = r
	u = G
	v = s
	ag = I
	ah = I
L:
	bo = m.G1
	if bo == 2 {
		goto M
	}
	K = I
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	w = J
	x = ag
	N = ah
P:
	bA = m.G1
	aj = 0
	if base.B2i32(bA == aj)|base.B2i32(K == aj) != 0 {
		goto Q
	}
	d = w
R:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto S
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if d&3 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&31 != 26 {
		goto d
	}
	if y&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y & -131078
	an = y
	ao = al
T:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	ap = an
	aq = ao
	ar = base.B2i32(bG&64 == 0)
U:
	if ar != 0 {
		goto V
	}
	as = 1
W:
	if as != 0 {
		goto X
	}
Y:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		goto u
	}
	A = ay
	goto q
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = bi
	t = bn
	u = bj
	v = bk
	ag = bl
	ah = bm
	goto L
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ax
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	ay = 0
	goto f
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	K = bu
	goto N
O:
	bw = m.G0
	L = bw - 16
	m.G0 = L
	ai = 12
	bx = *(*int32)(unsafe.Add(a, uint32(J+28)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+ai)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+328)))
	w = bz
	x = L
	N = L + ai
	goto P
Q:
	ak = 1
	m.StepsLeft = b - 1
	bB = Fn4460(m, w, t, u, ak, v, N)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ak {
		au = w
		av = u
		aw = v
		ax = 0
		goto g
	}
	d = bB
	goto R
S:
	ap = u
	aq = v
	ar = t
	goto U
d:
	z = int32(uint32(al-12) >> 2)
	O = 127
	bF = base.B2i32(uint32(z) < uint32(O))
	if uint32(z) < uint32(O) {
		goto aa
	}
	am = O
ab:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = am<<19 | 1610612736
	an = bF
	ao = z
	goto T
aa:
	am = z
	goto ab
V:
	as = bD
	goto W
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(K == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn4461(m, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	bI = m.G1
	if bI == at {
		au = d
		av = ap
		aw = aq
		ax = at
		goto g
	}
	goto ad
Z:
	m.G0 = x + 16
	ay = d
	goto f
r:
	az = s - 12
	if az != 0 {
		goto ae
	}
af:
	if F != 0 {
		goto ag
	}
	aA = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(A+32))) = aA
	goto s
ae:
	base.MemoryFill(m, A+12, int32(0), az)
	goto af
ag:
	aA = j << 1
	goto ah
t:
	m.G0 = p + 16
	m.StepsLeft = b
	return P
}
func Fn7371(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aW, aX, aY, aZ, a0, k, a1, a2, a3, a4, a5, a6, F, l, G int32
	var H, ao, Y, a7, a8, a9, ba, bb, bc, bd, f, be, bf, I, bg, ap int32
	var bh, bi, d, bj, Z, bk, bl, bm, bn, bo, t, bp, bq, br, bs, bt int32
	var aa, J, ab, aq, ar, bu, bv, bw, bx, by, bz, bA, as, bB, bC, ac int32
	var ad, K, bD, at, bE, bF, au, bG, bH, av, bI, bJ, bK, bL, bM, bN int32
	var u, bO, bP, bQ, aw, ax, bR, L, bS, v, bT, bU, N, bV, ae, bW int32
	var bX, bY, bZ, b0, w, b1, b2, b3, b4, b5, af, ag, O, ay, az, b6 int32
	var b7, b8, b9, ca, cb, cc, aA, cd, ce, ah, aB, cf, cg, ch, ai, aj int32
	var ci, aC, cj, ck, aD, cl, cm, cn, co, cp, cq, cr, x, cs, ct, cu int32
	var aE, cv, e, cw, aF, cx, cy, aG, n, cz, cA, cB, cC, cD, cE, aH int32
	var aI, cF, y, cG, cH, cI, cJ, cK, P, cL, cM, cN, cO, c, aJ, z int32
	var Q, cP, cQ, cR, cS, cT, cU, cV, A, cW, o, cX, ak, aK, aL, aM int32
	var R, p, q, cY, al, aN, cZ, aO, c0, c1, c2, aP, c3, aQ, c4, B int32
	var c5, c6, c7, aR, c8, c9, C, D, E, da, db, dc, aS, aT, aU, dd int32
	var de, am, df, dg, dh, S, T, U, V, W, di, dj, dk, dl, dm, dn int32
	var X, do, dp, dq, dr, ds, dt, du, an, aV, dv, dw, dx, dy, g, h int32
	var i, j, dz, dA, dB, dC, dD, dE, r, dF, dG, dH int32
	_, _, _, _ = cA, c7, dt, dw
	s = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	F = l0
	l = l1
	G = s
	H = s
	ao = s
	Y = s
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	f = s
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	I = ao
m:
	bg = m.G1
	ap = 0
	if base.B2i32(bg == ap)|base.B2i32(f == ap) != 0 {
		goto n
	}
	d = Y
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	L = G
q:
	bS = m.G1
	if bS != 0 {
		goto r
	}
	v = base.B2i32(L != 10)
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	N = L
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	e = N
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	n = v
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aH = base.B2i32(cE&-3 == 0)
C:
	if aH != 0 {
		goto D
	}
	aI = 1
E:
	if aI != 0 {
		goto F
	}
G:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	an = e
	aV = n
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 6) != 0 {
		goto K
	}
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = a1
	l = a6
	G = a2
	H = a3
	ao = a4
	Y = a5
	goto i
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	f = bd
	goto k
l:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	I = bf
	goto m
n:
	m.StepsLeft = b - 1
	bh = Fn8777(m, F)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = G
		h = H
		i = Y
		j = 0
		goto a
	}
	d = bh
	goto o
p:
	Z = 0
	bk = m.G1
	if bk == 2 {
		goto N
	}
	aa = I
	J = d
	ab = 10
	aq = Z
	ar = Z
O:
	bu = m.G1
	if bu == 2 {
		goto P
	}
	as = Z
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	ad = aq
	K = ar
S:
	bD = m.G1
	at = 0
	if base.B2i32(bD == at)|base.B2i32(as == at) != 0 {
		goto T
	}
	au = J
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = 1
	bR = m.G1
	if bR == ax {
		g = G
		h = H
		i = d
		j = ax
		goto a
	}
	L = aw
	goto q
N:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aa = bp
	J = bq
	ab = br
	aq = bt
	ar = bs
	goto O
W:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aw = 0
	goto d
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	as = bA
	goto Q
R:
	bC = m.G0
	ac = bC - 16
	m.G0 = ac
	ad = ac + 12
	K = ac
	goto S
T:
	m.StepsLeft = b - 1
	bE = Fn4759(m, aa, J, ad)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto W
	}
	au = bE
	goto U
V:
	bH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.G0 = K + 16
	if au != 0 {
		goto X
	}
	av = ab
Y:
	aw = av
	goto d
X:
	av = bH
	goto Y
r:
	v = H
	goto s
t:
	if v != 0 {
		an = L
		aV = v
		goto J
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = bU
	goto u
v:
	ae = 0
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	af = N
	ag = 24
	O = 18081180
	ay = ae
	az = ae
aa:
	b6 = m.G1
	if b6 == 2 {
		goto ab
	}
	aA = ae
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	ai = ay
	aj = az
ae:
	ci = m.G1
	aC = 0
	if base.B2i32(ci == aC)|base.B2i32(aA == aC) != 0 {
		goto af
	}
	aD = O
ag:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		g = N
		h = v
		i = d
		j = 2
		goto a
	}
	e = aE
	goto w
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	af = b1
	ag = b2
	O = b3
	ay = b5
	az = b4
	goto aa
ai:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ai
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aE = 0
	goto e
ab:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aA = cc
	goto ac
ad:
	ce = m.G0
	ah = ce - 16
	m.G0 = ah
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aB
	cf = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	ai = ch
	aj = ah
	goto ae
af:
	m.StepsLeft = b - 1
	cj = Fn4474(m, ai, af, ag, O)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ai
	}
	aD = cj
	goto ag
ah:
	m.G0 = aj + 16
	aE = aD
	goto e
x:
	aF = e + 20
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cx&1 != 0 {
		goto aj
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cy
ak:
	n = aG
	goto y
aj:
	aG = aF
	goto ak
z:
	m.StepsLeft = b - 1
	cA = Fn7492(m, n, 18081252, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = e
		h = n
		i = d
		j = 3
		goto a
	}
	goto A
B:
	aH = l
	goto C
D:
	aI = cC
	goto E
F:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 4) != 0 {
		goto al
	}
am:
	goto G
al:
	y = 0
	cG = m.G1
	if cG == 2 {
		goto an
	}
	c = e
	aJ = y
	z = y
	Q = y
ao:
	cP = m.G1
	if cP == 2 {
		goto ap
	}
	A = y
aq:
	cW = m.G1
	if cW != 0 {
		goto ar
	}
	o = base.B2i32(c == 0)
as:
	cX = m.G1
	if cX == 0 {
		goto at
	}
	aM = y
	R = o
	p = z
	q = Q
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
aw:
	cZ = m.G1
	aO = 0
	if base.B2i32(cZ == aO)|base.B2i32(A == aO) != 0 {
		goto ax
	}
ay:
	c1 = m.G1
	if c1 == 0 {
		goto az
	}
aA:
	c2 = m.G1
	if c2 == 0 {
		goto aB
	}
	B = R
aC:
	c5 = m.G1
	if c5 == 0 {
		goto aD
	}
aE:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(A == 1) != 0 {
		goto aF
	}
f:
	c9 = m.G1
	if c9 == 0 {
		goto g
	}
	C = B
	D = p
	E = q
c:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(A == 2) != 0 {
		goto aG
	}
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	aS = C
	aT = D
	aU = E
aJ:
	dd = m.G1
	if dd == 0 {
		goto aK
	}
	am = c
aL:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(A == 3) != 0 {
		goto aM
	}
aN:
	dh = m.G1
	if dh == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = m.G1
	if dr == 1 {
		g = e
		h = n
		i = d
		j = 4
		goto a
	}
	goto am
an:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	cM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c = cL
	aJ = cM
	z = cO
	Q = cN
	goto ao
b:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = W
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = U
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	goto g
ap:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	A = cV
	goto aq
ar:
	o = aJ
	goto as
at:
	if o != 0 {
		C = o
		D = z
		E = Q
		goto c
	}
	if c&3 != 0 {
		C = o
		D = z
		E = Q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		C = o
		D = z
		E = ak
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aM = aL
	R = aL
	p = aK
	q = ak
	goto au
av:
	al = aM
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 18081180 {
		goto aA
	}
	aN = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aN != 0 {
		al = aN
		goto aP
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4019(m, R, 18081180)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		S = c
		T = R
		U = p
		V = q
		W = 0
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aP = c + 20
	if p&1 != 0 {
		goto aQ
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = c3
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	B = base.B2i32(c4 == 18081244)
	goto aC
aQ:
	aQ = aP
	goto aR
aD:
	if B != 0 {
		goto f
	}
	if 33554432 <= uint32(q) {
		aS = B
		aT = p
		aU = q
		goto aJ
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	c7 = Fn7373(m, c, 18081244)
	a = m.M
	b = m.StepsLeft
	aR = 1
	c8 = m.G1
	if c8 == aR {
		S = c
		T = B
		U = p
		V = q
		W = aR
		goto b
	}
	goto f
aG:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		S = c
		T = C
		U = D
		V = E
		W = 2
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	de = *(*int32)(unsafe.Add(a, _consts[3]))
	am = de
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16841481, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		S = am
		T = aS
		U = aT
		V = aU
		W = 3
		goto b
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	dt = Fn4775(m, I, d, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = e
		h = n
		i = d
		j = 5
		goto a
	}
	goto I
K:
	m.StepsLeft = b - 1
	dw = Fn7327(m, an, F)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = an
		h = aV
		i = d
		j = 6
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return 0
}
func Fn7450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, b, h, d int32
	var w, q, r, ak, al, am, an, ao, ap, aq, s, ar, i, as, x, y int32
	var z, A, B, C, j, D, at, E, au, av, F, G, H, k, t, l int32
	var n, o, aw, I, ax, ay, p, az, u, J, aA, K, aB, L, N, O int32
	var P, Q, aC, aD, v, aE, R, aF, aG, S, T, U, V, W, X, Y int32
	var aH, aI, aJ, aK, aL, aM, f, aN, aO, aP int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	b = l0
	h = l1
	d = l2
	w = g
	q = g
	r = g
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	s = g
f:
	ar = m.G1
	if ar != 0 {
		goto g
	}
	i = base.B2i32(134217728 <= uint32(d))
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	k = h
	t = d
	l = i
	n = q
	o = r
j:
	aw = m.G1
	I = 0
	if base.B2i32(aw == I)|base.B2i32(s == I) != 0 {
		goto k
	}
	p = t
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	L = k
	N = p
	O = l
	P = n
	Q = o
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	v = b
p:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(s == 1) != 0 {
		goto q
	}
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ae
	h = aj
	d = af
	w = ag
	q = ah
	r = ai
	goto d
b:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Y
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = X
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 24
	m.StepsLeft = c
	return 0
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	s = aq
	goto f
g:
	i = w
	goto h
i:
	if i != 0 {
		L = h
		N = d
		O = i
		P = q
		Q = r
		goto n
	}
	x = b + 20
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	*(*int32)(unsafe.Add(a, uint32(b+8))) = h
	z = b + 12
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	A = b + 4
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	B = 32 - base.I32_clz(d)
	C = 2
	if uint32(C) < uint32(B) {
		goto t
	}
	j = C
u:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	D = j << 3
	at = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[94]))))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(at)
	E = int32(12) << (uint(j) % 32)
	au = base.B2i32(uint32(d) < 16)
	if uint32(d) < 16 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	F = av << 2
	G = F
	H = int32(int64(F) + int64(E))
w:
	k = H
	t = G
	l = x
	n = z
	o = A
	goto j
t:
	j = B
	goto u
v:
	G = au
	H = E
	goto w
k:
	m.StepsLeft = c - 1
	ax = Fn4592(m, k)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		S = b
		T = k
		U = t
		V = l
		W = n
		X = o
		Y = 0
		goto b
	}
	p = ax
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(u) < 5 {
		goto a
	}
	J = int32(int64(int32(12)<<(uint(u)%32)) + int64(p))
	if J == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[95])))
	K = aA << 2
	if K == 0 {
		goto a
	}
	base.MemoryFill(m, J, int32(0), K)
a:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(aB)
	m.StepsLeft = c
	return b
o:
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	v = aD
	goto p
q:
	m.StepsLeft = c - 1
	Fn3993(m, v, 16862684, 0)
	a = m.M
	c = m.StepsLeft
	R = 1
	aF = m.G1
	if aF == R {
		S = v
		T = L
		U = N
		V = O
		W = P
		X = Q
		Y = R
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, F, G, H, I, J, g, K, L, N, O, P, h, d, e, s int32
	var x, Q, R, S, T, U, V, W, i, X, Y, y, b, z, Z, aa int32
	var ab, ac, A, ad, ae, af, ag, B, f, ah, C, t, ai, D, aj, ak int32
	var k, al, am, an, l, ao, ap, aq, u, ar, v, w, as, at, au, E int32
	var av, n, o, p, q, aw, ax, ay, az, aA, aB, j, aC, aD, aE int32
	_ = ad
	r = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	h = l0
	d = l1
	e = l2
	s = l3
	x = r
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	i = r
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	b = x
	z = r
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
k:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(i == A) != 0 {
		goto l
	}
b:
	af = m.G1
	if af == 0 {
		goto m
	}
	f = e
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	t = h
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
r:
	ak = m.G1
	if ak == 0 {
		goto s
	}
	k = t
c:
	al = m.G1
	if al == 0 {
		goto t
	}
	l = k
u:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	u = l
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	v = u
	w = d
y:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	E = f
A:
	av = m.G1
	if av == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 20
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = K
	d = L
	e = N
	s = O
	x = P
	goto e
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = q
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = c
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	i = W
	goto g
h:
	Y = m.G0
	y = Y - 32
	m.G0 = y
	b = y
	z = base.B2i32(e == 0)
	goto i
j:
	if z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+68)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa&16777215<<4)+uint32(_consts[96])))
	if base.B2i32(ab == 0) == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = c - 1
	ad = Fn3567(m, e)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		n = h
		o = d
		p = e
		q = 0
		goto a
	}
	goto b
m:
	if e == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+68)))
	B = ag & 16777215
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1610612736
	f = B
	goto n
C:
	B = 0
	goto D
o:
	if h != 0 {
		k = h
		goto c
	}
	C = 17013876
	if d == 0 {
		k = C
		goto c
	}
	t = C
	goto p
q:
	m.StepsLeft = c - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	c = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		n = t
		o = d
		p = f
		q = D
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s | f<<22 | -1073733627
	an = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(an)
	l = b + 4
	goto u
v:
	m.StepsLeft = c - 1
	ap = Fn7529(m, l)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		n = l
		o = d
		p = f
		q = 2
		goto a
	}
	u = ap
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = b + 4
	w = b + 30
	goto y
z:
	m.StepsLeft = c - 1
	at = Fn7513(m, 18726576, v, w)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		n = v
		o = w
		p = f
		q = 3
		goto a
	}
	E = at
	goto A
B:
	m.G0 = b + 32
	m.StepsLeft = c
	return E
}
func Fn7802(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, av, aw, ax, ay, az, aA, aB, u, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, G, aK, aL, aM, aN, aO, v, aP, aQ, aR, H, I, f, aS, aT int32
	var aU, aV, aW, aX, aY, g, aZ, a0, J, a1, h, c, a2, i, a3, K int32
	var d, a4, a5, a6, a7, a8, j, a9, ba, bb, bc, k, L, N, O, bd int32
	var be, bf, bg, bh, bi, bj, P, bk, bl, w, Q, R, S, T, U, bm int32
	var l, bn, V, n, W, o, bo, X, bp, Y, Z, aa, ab, ac, bq, x int32
	var y, br, ad, bs, bt, bu, bv, bw, bx, by, bz, p, bA, bB, bC, bD int32
	var ae, bE, bF, af, ag, bG, bH, ah, bI, q, bJ, ai, bK, bL, bM, bN int32
	var bO, aj, bP, bQ, r, ak, bR, bS, bT, bU, bV, bW, bX, al, bY, bZ int32
	var z, b0, am, b1, b2, an, b3, b4, b5, b6, b7, b8, b9, ao, ca, cb int32
	var cc, ap, aq, cd, s, ce, cf, A, cg, ch, ci, cj, t, ck, cl, B int32
	var cm, ar, cn, C, D, E, co, cp, cq, cr, cs, ct, F, cu, cv, cw int32
	var as, cx, at, cy, cz, cA, cB, cC, cD, au, cE, cF, cG, cH, cI int32
	e = 0
	av = m.G1
	if av == 2 {
		goto h
	}
	u = l0
i:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto j
	}
	G = 0
k:
	if base.B2i32(aC == 0)|base.B2i32(G == 0) != 0 {
		goto l
	}
	at = u
m:
	cy = m.G1
	if cy == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	u = aB
	goto i
o:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + au
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = u
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + au
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = aJ
	goto k
l:
	aK = m.G1
	if aK == 2 {
		goto p
	}
	H = e
	I = e
	f = e
q:
	aS = m.G1
	if aS == 2 {
		goto r
	}
	g = e
s:
	aZ = m.G1
	if aZ == 0 {
		goto t
	}
	h = H
	c = I
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	i = h
w:
	a3 = m.G1
	K = 0
	if base.B2i32(a3 == K)|base.B2i32(g == K) != 0 {
		goto x
	}
y:
	ae = i
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	q = ae
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	s = q
D:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	A = f
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	ci = m.G1
	if ci == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cx = m.G1
	if cx == 1 {
		goto o
	}
	at = as
	goto m
p:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	H = aP
	I = aR
	f = aQ
	goto q
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = E
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	as = 0
	goto b
r:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	g = aY
	goto s
t:
	a0 = m.G0
	J = a0 - 16
	m.G0 = J
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	h = a1
	c = J
	goto u
v:
	if h != 0 {
		ae = h
		goto z
	}
	i = c + 12
	goto w
x:
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto J
	}
	k = i
	L = d
	N = d
	O = d
K:
	bd = m.G1
	if bd == 2 {
		goto L
	}
	P = d
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	V = d
	n = L
	W = N
	o = O
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	y = W
Q:
	br = m.G1
	ad = 0
	if base.B2i32(br == ad)|base.B2i32(P == ad) != 0 {
		goto R
	}
c:
	bt = m.G1
	if bt == 0 {
		goto S
	}
d:
	bD = m.G1
	if bD == 1 {
		C = i
		D = f
		E = 0
		goto a
	}
	goto y
J:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = a9
	L = bc
	N = ba
	O = bb
	goto K
T:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	goto d
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	P = bj
	goto M
N:
	bl = m.G0
	w = bl - 16
	m.G0 = w
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	R = *(*int32)(unsafe.Add(a, _consts[46]))
	if R != 0 {
		l = R
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if U == T {
		l = T
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(U+12)))
	l = bm
e:
	bn = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	V = base.B2i32(l != bn)
	n = w
	W = l
	o = Q
	goto O
P:
	if V == 0 {
		goto U
	}
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
	if Z != 0 {
		x = Z
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if ac == ab {
		x = ab
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	x = bq
f:
	y = x
	goto Q
U:
	X = o + 48
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bp + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	goto c
R:
	m.StepsLeft = b - 1
	Fn9086(m, y, o, k)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto T
	}
	goto c
S:
	m.G0 = n + 16
	goto d
A:
	bF = *(*int32)(unsafe.Add(a, _consts[46]))
	if bF == 0 {
	}
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	ag = af + 20
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if bG&1 != 0 {
		goto V
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bH
W:
	bI = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = bI
	goto B
V:
	ah = ag
	goto W
C:
	ai = 0
	bK = m.G1
	if bK == 2 {
		goto X
	}
	r = q
	ak = ai
Y:
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	al = ai
aa:
	bY = m.G1
	if bY == 0 {
		goto ab
	}
	z = ak
ac:
	b0 = m.G1
	am = 0
	if base.B2i32(b0 == am)|base.B2i32(al == am) != 0 {
		goto ad
	}
	an = r
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = 1
	cd = m.G1
	if cd == aq {
		C = q
		D = f
		E = aq
		goto a
	}
	s = ap
	goto D
X:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aj)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	r = bP
	ak = bQ
	goto Y
ag:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = r
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = z
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	ap = 0
	goto g
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	al = bX
	goto aa
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[18]))
	z = bZ
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn3063(m, z, r)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ag
	}
	an = b1
	goto ae
af:
	ap = an
	goto g
E:
	cf = *(*int32)(unsafe.Add(a, _consts[97]))
	A = cf
	goto F
G:
	m.StepsLeft = b - 1
	Fn7515(m, A, 4381, s)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		C = s
		D = A
		E = 2
		goto a
	}
	goto H
I:
	cj = *(*int32)(unsafe.Add(a, _consts[46]))
	if cj == 0 {
		goto ah
	}
ai:
	m.G0 = c + 16
	as = s
	goto b
ah:
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	ck = *(*int32)(unsafe.Add(a, uint32(t+184)))
	cl = *(*int32)(unsafe.Add(a, uint32(t+44)))
	if ck == cl {
	}
	B = t + 48
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = cm - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ar
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if cn == 0 {
		goto aj
	}
ak:
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(t+44))) = 0
	goto ak
n:
	m.StepsLeft = b
	return at
}
func Fn7843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, t, af, ag, ah, g, h, E, ai, aj, ak int32
	var al, am, an, ao, k, ap, aq, F, G, d, ar, l, as, u, H, e int32
	var at, I, J, K, v, n, o, au, L, av, aw, p, ax, N, O, ay int32
	var P, q, r, c, az, Q, w, aA, R, aB, S, aC, T, U, V, i int32
	var x, aD, y, aE, W, aF, X, f, j, aG, z, Y, aH, Z, aI, aJ int32
	var A, B, C, aK, aL, aM, aN, aO, aP, D, aQ, aR, aS int32
	s = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	g = l0
	h = l1
	E = s
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	k = s
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	G = s
	d = E
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	l = g
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	n = l
	o = h
n:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(k == L) != 0 {
		goto o
	}
	p = n
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	N = p
	O = o
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	r = N
	c = O
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	x = r
v:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
x:
	W = x
y:
	aF = m.G1
	if aF != 0 {
		goto z
	}
	X = c
A:
	f = X
	j = c
a:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	z = f
	Y = j
C:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g = af
	h = ag
	E = ah
	goto f
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = C
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = d
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	m.StepsLeft = b
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	k = ao
	goto h
i:
	aq = m.G0
	F = aq - 16
	m.G0 = F
	G = base.B2i32(2 <= uint32(g))
	d = F
	goto j
k:
	if G != 0 {
		z = g
		Y = h
		goto C
	}
	l = base.B2i32(g != 1)
	goto l
m:
	if l != 0 {
		N = l
		O = h
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	H = 2
	if u == H {
		f = H
		j = u
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = base.B2i32(e == 0)
	if e == 0 {
		v = at
		goto d
	}
	I = e & 3
	if I != 0 {
		v = I
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = base.B2i32(J&31 == 5)
	if J&31 == 5 {
		f = e
		j = K
		goto a
	}
	v = K
d:
	n = e
	o = v
	goto n
o:
	m.StepsLeft = b - 1
	av = Fn6094(m, n, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		A = n
		B = o
		C = 0
		goto c
	}
	p = av
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	f = p
	j = o
	goto a
s:
	P = 2
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	if q == P {
		f = P
		j = q
		goto a
	}
	r = base.B2i32(q == 0)
	c = q
	goto t
u:
	if r != 0 {
		i = r
		goto b
	}
	Q = c & 3
	if Q != 0 {
		i = Q
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = base.B2i32(w&31 != 5)
	if w&31 != 5 {
		i = aA
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aB = base.B2i32(R != 1)
	if R != 1 {
		i = aB
		goto b
	}
	S = c + 16
	if w&8192 != 0 {
		goto G
	}
	T = S
H:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = base.B2i32(U == 10)
	if U == 10 {
		W = V
		goto y
	}
	i = V
b:
	x = i
	goto v
G:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aC
	goto H
w:
	y = 1
	m.StepsLeft = b - 1
	Fn4004(m, y, 16867271, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == y {
		A = x
		B = c
		C = y
		goto c
	}
	goto x
z:
	X = W
	goto A
B:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
D:
	Z = 1
	m.StepsLeft = b - 1
	Fn8601(m, z, 0, Z)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == Z {
		A = z
		B = Y
		C = 2
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7864(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, N, O, P, Q, R, e, S, T, U, V, W, X, Y, h, y int32
	var z, A, B, C, D, Z, aa, ab, ac, ad, ae, af, j, ag, ah, f int32
	var ai, E, aj, ak, al, F, G, H, am, an, p, I, b, k, l, q int32
	var r, s, ao, J, K, ap, aq, i, ar, t, as, n, o, at, au, L int32
	var av, aw, ax, ay, az, aA, aB, u, v, w, x, aC, aD, aE, aF, aG int32
	var aH, g, aI, aJ, aK int32
	_ = au
	d = 0
	N = m.G1
	if N == 2 {
		goto b
	}
	h = l0
	y = d
	z = d
	A = d
	B = d
	C = d
	D = d
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	j = d
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	b = y
	k = z
	l = A
	q = B
	r = C
	s = D
g:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(j == J) != 0 {
		goto h
	}
	i = h
i:
	ar = m.G1
	if ar != 0 {
		goto j
	}
	t = base.B2i32(i == 0)
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	n = t
	o = l
m:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
s:
	az = m.G1
	if az == 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 28
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = S
	y = Y
	z = T
	A = U
	B = V
	C = W
	D = X
	goto c
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = x
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 28
	m.StepsLeft = c
	return 0
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	j = af
	goto e
f:
	ah = m.G0
	f = ah - 144
	m.G0 = f
	if h == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+68)))
	E = ai & 16777215
x:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(f)+142)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(f)+140)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, _consts[101]))
	F = 3
	G = E - F
	if uint32(F) < uint32(G) {
		goto y
	}
	H = G << 2
	am = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[102])))
	an = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[103])))
	p = am
	I = an
z:
	b = f
	k = p
	l = I + p
	q = f + 136
	r = al
	s = f + 124
	goto g
w:
	E = 0
	goto x
y:
	p = f + 140
	I = 2
	goto z
h:
	K = 0
	m.StepsLeft = c - 1
	ap = Fn7096(m, q, k, l, K, h, r, s)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		u = h
		v = k
		w = l
		x = K
		goto a
	}
	i = ap
	goto i
j:
	t = k
	goto k
l:
	if t != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 124
	n = b + 32
	o = b + 16
	goto m
n:
	m.StepsLeft = c - 1
	au = Fn7129(m, n, i, o)
	a = m.M
	c = m.StepsLeft
	L = 1
	av = m.G1
	if av == L {
		u = i
		v = n
		w = o
		x = L
		goto a
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	goto q
r:
	m.StepsLeft = c - 1
	Fn4091(m, 16816211, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		u = i
		v = n
		w = o
		x = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.G0 = b + 144
	m.StepsLeft = c
	return aB
}
func Fn7893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ac, ad, ae, af, ag, h, ah, ai, aj, ak, al, e, c, K, L int32
	var o, am, an, ao, ap, aq, ar, as, i, at, au, N, p, d, av, q int32
	var aw, O, P, Q, r, ax, R, ay, az, B, aA, f, j, aB, aC, aD int32
	var aE, aF, aG, C, aH, aI, aJ, s, D, E, aK, aL, aM, aN, aO, aP int32
	var aQ, F, aR, S, aS, aT, G, aU, T, aV, aW, U, V, aX, aY, aZ int32
	var a0, a1, a2, H, a3, a4, a5, W, a6, a7, I, X, a8, Y, g, Z int32
	var a9, aa, ba, ab, bb, t, k, u, bc, v, bd, be, bf, J, bg, bh int32
	var bi, bj, w, x, y, z, A, bk, bl, bm, bn, bo, bp, l, bq, br int32
	var bs int32
	n = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	e = l0
	c = l1
	K = n
	L = n
	o = n
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	i = n
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	p = K
	d = L
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	q = p
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	r = q
m:
	ax = m.G1
	R = 0
	if base.B2i32(ax == R)|base.B2i32(i == R) != 0 {
		goto n
	}
	B = c
o:
	aA = m.G1
	if aA == 0 {
		g = B
		Z = r
		goto p
	}
	f = B
	j = r
b:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	I = f
	X = j
t:
	a8 = m.G1
	if a8 != 0 {
		goto u
	}
	Y = I >> 1
v:
	g = Y
	Z = X
p:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	t = e
	k = Z
	u = o
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	v = t
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	J = v
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
F:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	m.StepsLeft = b
	return
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = ah
	c = al
	K = ai
	L = aj
	o = ak
	goto e
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = A
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	m.StepsLeft = b
	return
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	i = as
	goto g
h:
	au = m.G0
	N = au - 32
	m.G0 = N
	p = c & 1
	d = N
	goto i
j:
	if p != 0 {
		I = c
		X = p
		goto t
	}
	q = base.B2i32(c == 0)
	goto k
l:
	if q != 0 {
		f = c
		j = q
		goto b
	}
	O = c & 2
	if O != 0 {
		f = c
		j = O
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = base.B2i32(P&31 != 10)
	if P&31 != 10 {
		f = c
		j = Q
		goto b
	}
	r = Q
	goto m
n:
	m.StepsLeft = b - 1
	ay = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		w = e
		x = c
		y = r
		z = o
		A = 0
		goto a
	}
	B = ay
	goto o
q:
	aC = m.G1
	if aC == 2 {
		goto J
	}
	s = 16797028
	D = e
	E = f
K:
	aK = m.G1
	if aK == 2 {
		goto L
	}
	F = 0
M:
	aR = m.G1
	S = 0
	if base.B2i32(aR == S)|base.B2i32(F == S) != 0 {
		goto N
	}
	G = s
O:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(F == 1) != 0 {
		goto P
	}
Q:
	aW = m.G1
	if aW == 0 {
		goto R
	}
S:
	W = 1
	a6 = m.G1
	if a6 == W {
		w = e
		x = f
		y = j
		z = o
		A = W
		goto a
	}
	goto r
J:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	s = aH
	D = aI
	E = aJ
	goto K
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = V
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(H))) = U
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = E
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	goto S
L:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	F = aQ
	goto M
N:
	m.StepsLeft = b - 1
	aS = Fn7538(m, s)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		U = s
		V = 0
		goto c
	}
	G = aS
	goto O
P:
	m.StepsLeft = b - 1
	Fn4121(m, G, D, E)
	a = m.M
	b = m.StepsLeft
	T = 1
	aV = m.G1
	if aV == T {
		U = G
		V = T
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Y = I
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa&1040384 != 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ab = ba
U:
	bb = *(*int32)(unsafe.Add(a, _consts[104]))
	t = ab
	k = bb
	u = base.B2i32(g < 0)
	goto x
T:
	ab = int32(uint32(aa)>>13) & 127
	goto U
y:
	if u != 0 {
		J = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	v = d + 16
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16968510, v)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = v
		x = g
		y = k
		z = u
		A = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16968468, d)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		w = J
		x = g
		y = k
		z = u
		A = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7998(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, l int32
	var q, r, s, E, t, u, v, am, an, ao, ap, aq, ar, as, w, at int32
	var au, F, g, av, G, aw, ax, f, ay, H, az, aA, x, I, J, y int32
	var h, aB, K, L, N, z, i, n, O, j, aC, o, aD, aE, A, P int32
	var aF, p, aG, B, C, D, aH, Q, aI, k, aJ, aK, aL, R, S, T int32
	var U, V, W, X, Y, aM, aN, aO, aP, aQ, aR, e, aS, aT, aU int32
	c = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	l = l0
	q = c
	r = c
	s = c
	E = c
	t = c
	u = c
	v = c
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	w = c
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	g = E
i:
	av = m.G1
	G = 0
	if base.B2i32(av == G)|base.B2i32(w == G) != 0 {
		goto j
	}
	f = r
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	J = l
	y = q
	h = s
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	L = y
	N = u
	z = v
o:
	i = J
	n = L
	O = t
	j = N
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = m.G1
	if aC != 0 {
		goto q
	}
	o = base.B2i32(i == 0)
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	C = i
	D = o
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
v:
	k = D
a:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
b:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = ae
	q = af
	r = al
	s = ag
	E = ah
	t = ai
	u = aj
	v = ak
	goto e
c:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Y
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 32
	m.StepsLeft = b
	return 0
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	w = as
	goto g
h:
	au = m.G0
	F = au - 16
	m.G0 = F
	g = F
	goto i
j:
	m.StepsLeft = b - 1
	aw = Fn7984(m, l)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		R = l
		S = q
		T = r
		U = s
		V = t
		W = u
		X = v
		Y = 0
		goto c
	}
	f = aw
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	H = f + 20
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if az&1 == 0 {
		goto y
	}
	x = H
z:
	I = *(*int32)(unsafe.Add(a, uint32(x+12)))
	J = I
	y = base.B2i32(I == 0)
	h = x
	goto m
y:
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	x = aA
	goto z
n:
	if y != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K <= 0 {
		goto b
	}
	L = K - 1
	N = 0
	z = h + 12
	goto o
q:
	o = O
	goto r
s:
	if o != 0 {
		k = o
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	A = 2
	P = *(*int32)(unsafe.Add(a, uint32(j+aE<<(uint(A)%32)+i)))
	aF = base.B2i32(uint32(P) < uint32(A))
	if uint32(P) < uint32(A) {
		k = aF
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+j)))
	aG = base.B2i32(p == 0)
	if p == 0 {
		k = aG
		goto a
	}
	B = p & 3
	if B != 0 {
		k = B
		goto a
	}
	C = p
	D = B
	goto t
u:
	m.StepsLeft = b - 1
	Fn4467(m, f, C)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aI = m.G1
	if aI == Q {
		R = C
		S = n
		T = f
		U = h
		V = D
		W = j
		X = z
		Y = Q
		goto c
	}
	goto v
w:
	if n == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	i = aK
	n = n - 1
	O = k
	j = j + 4
	goto p
x:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.G0 = g + 16
	m.StepsLeft = b
	return f
}
func Fn8033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, O, P, Q, R, S, e, T, U, V, W, X, Y, c, v, w int32
	var E, j, k, Z, aa, ab, ac, ad, ae, af, l, ag, ah, x, y, d int32
	var ai, aj, F, G, H, f, g, ak, z, I, al, J, am, an, ao, K int32
	var ap, L, A, B, aq, C, ar, as, N, at, au, o, av, aw, ax, D int32
	var ay, n, p, q, az, aA, aB, r, s, t, u, aC, aD, aE, aF, aG int32
	var aH, h, aI, aJ, aK int32
	i = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	v = l1
	w = l2
	E = i
	j = i
	k = i
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	l = i
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	y = i
	d = E
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	H = y
	f = j
	g = k
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	al = m.G1
	J = 0
	if base.B2i32(al == J)|base.B2i32(l == J) != 0 {
		goto m
	}
n:
	an = m.G1
	if an == 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	B = c
r:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	N = B
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	o = N
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	D = o
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	n = D
	p = f
	q = g
b:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = T
	v = U
	w = V
	E = W
	j = Y
	k = X
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 24
	m.StepsLeft = b
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = af
	goto f
g:
	ah = m.G0
	x = ah - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	y = base.B2i32(c == 0)
	d = x
	goto h
i:
	if y != 0 {
		n = c
		p = j
		q = k
		goto b
	}
	if c&3 != 0 {
		n = c
		p = j
		q = k
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		n = c
		p = j
		q = k
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	f = G
	g = F
	goto j
k:
	z = H
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 18084512 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if I != 0 {
		z = I
		goto C
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, f, 18084512)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	K = c + 20
	if g&1 != 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ap
E:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	B = A
	goto r
D:
	L = K
	goto E
s:
	C = 1
	m.StepsLeft = b - 1
	ar = Fn8019(m, d, C)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == C {
		r = B
		s = f
		t = g
		u = C
		goto a
	}
	N = ar
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = au
	goto v
w:
	m.StepsLeft = b - 1
	aw = Fn4149(m, o, v, w, 4407, d)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = o
		s = f
		t = g
		u = 2
		goto a
	}
	D = aw
	goto x
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return D
z:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16782526)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		r = n
		s = p
		t = q
		u = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, U, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, p, c, J int32
	var K, k, l, af, ag, ah, ai, aj, ak, al, n, am, an, C, f, d int32
	var ao, ap, L, N, D, g, h, aq, q, E, F, ar, O, as, at, P int32
	var au, Q, R, av, S, r, G, aw, H, ax, ay, T, az, aA, s, t int32
	var aB, aC, aD, I, aE, o, u, v, w, aF, aG, aH, x, y, z, A int32
	var B, aI, aJ, aK, aL, aM, aN, i, aO, aP, aQ int32
	j = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	p = l0
	c = l1
	J = j
	K = j
	k = j
	l = j
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	n = j
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	f = J
	d = K
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	D = f
	g = k
	h = l
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	F = D
l:
	ar = m.G1
	O = 0
	if base.B2i32(ar == O)|base.B2i32(n == O) != 0 {
		goto m
	}
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	P = F
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	r = c
	G = P
r:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	T = r
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	s = T
	t = G
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	I = s
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	o = I
	u = t
	v = g
	w = h
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 3) != 0 {
		goto z
	}
A:
	aH = m.G1
	if aH == 0 {
		goto B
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
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = Z
	c = ae
	J = aa
	K = ab
	k = ac
	l = ad
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = B
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 24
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
	n = al
	goto f
g:
	an = m.G0
	C = an - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	f = base.B2i32(c == 0)
	d = C
	goto h
i:
	if f != 0 {
		o = c
		u = f
		v = k
		w = l
		goto b
	}
	if c&3 != 0 {
		o = c
		u = f
		v = k
		w = l
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 12 {
		o = c
		u = f
		v = k
		w = l
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	D = N
	g = L
	h = N
	goto j
k:
	q = D
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18084512 {
		P = q
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if E != 0 {
		q = E
		goto C
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 18084512)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		x = c
		y = F
		z = g
		A = h
		B = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = c + 20
	R = g & 1
	if R == 0 {
		goto D
	}
	S = Q
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	r = d + 4
	G = R
	goto r
D:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = av
	goto E
s:
	H = 1
	m.StepsLeft = b - 1
	ax = Fn8019(m, r, H)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == H {
		x = r
		y = G
		z = g
		A = h
		B = H
		goto a
	}
	T = ax
	goto t
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = aA
	t = d + 4
	goto v
w:
	m.StepsLeft = b - 1
	aC = Fn4149(m, s, 4408, p, 4407, t)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		x = s
		y = t
		z = g
		A = h
		B = 2
		goto a
	}
	I = aC
	goto x
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return I
z:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16782526)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		x = o
		y = u
		z = v
		A = w
		B = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, az, aA, aB, aC, aD, h, aE, aF, aG, aH, aI, n, i, v, j int32
	var T, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, U, b, aS, V, W int32
	var aT, aU, aV, aW, aX, aY, aZ, e, a0, a1, a2, a3, a4, a5, a6, w int32
	var a7, x, a8, a9, X, Y, Z, y, ba, aa, bb, bc, bd, ab, be, bf int32
	var ac, bg, bh, bi, bj, bk, ad, bl, bm, bn, bo, bp, ae, bq, z, br int32
	var bs, d, bt, af, bu, bv, bw, bx, by, bz, bA, p, bB, bC, bD, bE int32
	var bF, bG, bH, q, bI, ag, bJ, ah, bK, bL, r, bM, ai, aj, bN, bO int32
	var A, bP, ak, bQ, bR, bS, B, bT, bU, bV, C, D, bW, bX, bY, bZ int32
	var b0, al, b1, b2, b3, b4, b5, am, b6, b7, an, k, b8, ao, b9, E int32
	var s, t, F, ap, ca, G, cb, cc, cd, ce, cf, f, cg, ch, ci, cj int32
	var ck, cl, H, I, J, u, aq, ar, cm, cn, co, cp, cq, cr, cs, as int32
	var ct, cu, K, at, L, N, cv, au, cw, cx, av, cy, cz, cA, cB, cC int32
	var cD, cE, g, cF, cG, cH, aw, cI, ax, cJ, O, P, Q, R, cK, cL int32
	var cM, cN, cO, cP, l, cQ, cR, cS int32
	var ay, cT int64
	S = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	n = l0
	i = l1
	v = l2
	j = l3
	T = S
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	o = S
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	b = T
m:
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(o == V) != 0 {
		goto n
	}
	z = n
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	d = z
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	t = d
	F = i
	ap = j
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	ax = t
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = aE
	i = aI
	v = aF
	j = aG
	T = aH
	goto i
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = R
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	m.StepsLeft = c
	return 0
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto k
l:
	aR = m.G0
	U = aR - 48
	m.G0 = U
	b = U
	goto m
n:
	W = 0
	aT = m.G1
	if aT == 2 {
		goto y
	}
	e = n
z:
	a0 = m.G1
	if a0 == 2 {
		goto A
	}
	w = W
B:
	a7 = m.G1
	if a7 != 0 {
		goto C
	}
	x = base.B2i32(e == 0)
D:
	a8 = m.G1
	a9 = m.G1
	if a9 != 0 {
		goto E
	}
	if x != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X&2048 != 0 {
		goto b
	}
	Y = base.B2i32(X&16415 != 16389)
F:
	if Y != 0 {
		goto G
	}
	Z = 1
H:
	y = 0
	ba = m.G1
	if base.B2i32(ba == y)|base.B2i32(w == y) != 0 {
		goto I
	}
	aa = y
J:
	if aa != 0 {
		goto K
	}
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
b:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(w == 1) != 0 {
		goto N
	}
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = m.G1
	if bq == 1 {
		O = n
		P = i
		Q = j
		R = 0
		goto a
	}
	z = ae
	goto o
y:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	e = aZ
	goto z
e:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ad
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = e
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + ad
	ae = 0
	goto d
A:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	w = a6
	goto B
C:
	x = W
	goto D
E:
	Y = x
	goto F
G:
	Z = a8
	goto H
I:
	aa = Z
	goto J
K:
	m.StepsLeft = c - 1
	Fn7564(m, e)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		ac = 0
		goto e
	}
	goto L
M:
	ae = e
	goto d
N:
	m.StepsLeft = c - 1
	Fn4103(m, e)
	a = m.M
	c = m.StepsLeft
	ab = 1
	be = m.G1
	if be == ab {
		ac = ab
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bs = *(*int32)(unsafe.Add(a, uint32(z+12)))
	d = bs
	goto q
r:
	af = 0
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	p = d
R:
	bB = m.G1
	if bB == 2 {
		goto S
	}
	q = af
T:
	bI = m.G1
	if bI != 0 {
		goto U
	}
	ag = base.B2i32(p == 0)
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	r = p
X:
	bM = m.G1
	ai = 0
	if base.B2i32(bM == ai)|base.B2i32(q == ai) != 0 {
		goto Y
	}
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	A = r
ab:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(q == 1) != 0 {
		goto ac
	}
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	B = A
af:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(q == 2) != 0 {
		goto ag
	}
ah:
	bV = m.G1
	if bV == 0 {
		goto ai
	}
f:
	am = 1
	b6 = m.G1
	if b6 == am {
		O = d
		P = i
		Q = j
		R = am
		goto a
	}
	goto s
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	p = bA
	goto R
c:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = D
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + al
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = C
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + al
	goto f
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	q = bH
	goto T
U:
	ag = af
	goto V
W:
	if ag != 0 {
		bL = *(*int32)(unsafe.Add(a, _consts[74]))
		r = bL
		goto X
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bK = base.B2i32(ah < 0)
	if ah < 0 {
		A = bK
		goto ab
	}
	goto f
Y:
	aj = 0
	m.StepsLeft = c - 1
	Fn3993(m, r, 16848498, aj)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		C = r
		D = aj
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = c - 1
	Fn8088(m)
	a = m.M
	c = m.StepsLeft
	ak = 1
	bQ = m.G1
	if bQ == ak {
		C = A
		D = ak
		goto c
	}
	goto ad
ae:
	bS = *(*int32)(unsafe.Add(a, _consts[74]))
	B = bS
	goto af
ag:
	m.StepsLeft = c - 1
	Fn3993(m, B, 17969328, 0)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		C = B
		D = 2
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	k = d + 132
	b8 = *(*int32)(unsafe.Add(a, _consts[50]))
	ay = *(*int64)(unsafe.Add(a, uint32(b8+192)))
	ao = d + 152
	cT = *(*int64)(unsafe.Add(a, uint32(ao)))
	if ay == cT {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(ao))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+136))) = k
	E = k
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	s = b + 28
	*(*int32)(unsafe.Add(a, uint32(d+132))) = s
	*(*int32)(unsafe.Add(a, uint32(E+4))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	t = b + 8
	F = b + 20
	ap = k
	goto u
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	E = b9
	goto ak
v:
	G = 0
	cb = m.G1
	if cb == 2 {
		goto al
	}
	H = 4417
	I = t
	J = 4418
	u = F
	aq = G
	ar = G
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	as = G
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	L = aq
	N = ar
aq:
	cv = m.G1
	au = 0
	if base.B2i32(cv == au)|base.B2i32(as == au) != 0 {
		goto ar
	}
	av = u
as:
	cy = m.G1
	if cy == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cI = m.G1
	if cI == 1 {
		O = t
		P = F
		Q = ap
		R = 2
		goto a
	}
	ax = aw
	goto w
al:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	H = cg
	I = ch
	J = ci
	u = cj
	aq = cl
	ar = ck
	goto am
au:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = L
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	aw = 0
	goto g
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	as = cs
	goto ao
ap:
	cu = m.G0
	K = cu - 16
	m.G0 = K
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = at
	L = at
	N = K
	goto aq
ar:
	m.StepsLeft = c - 1
	cw = Fn4149(m, L, H, I, J, u)
	a = m.M
	c = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto au
	}
	av = cw
	goto as
at:
	m.G0 = N + 16
	aw = av
	goto g
x:
	m.G0 = b + 48
	m.StepsLeft = c
	return ax
}
func Fn8375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, aZ, a0, a1, a2, a3, J, a4, a5, a6, af, l, K, a7, a8, a9 int32
	var ba, bb, bc, bd, c, be, bf, L, d, bg, ag, bh, bi, n, bj, e int32
	var bk, ah, ai, bl, bm, u, v, bn, N, bo, bp, bq, br, bs, aj, bt int32
	var bu, w, ak, bv, bw, bx, by, bz, bA, bB, al, bC, am, f, an, bD int32
	var bE, bF, ao, bG, bH, O, bI, ap, bJ, bK, bL, bM, bN, bO, bP, aq int32
	var bQ, bR, bS, ar, as, bT, x, bU, at, bV, bW, bX, bY, bZ, au, b0 int32
	var b1, g, av, b2, b3, b4, b5, b6, b7, b8, aw, b9, ca, P, cb, cc int32
	var Q, cd, ax, ay, ce, cf, az, aA, cg, ch, ci, cj, ck, cl, cm, aB int32
	var cn, co, cp, aC, cq, R, cr, y, cs, z, ct, cu, cv, cw, cx, S int32
	var cy, cz, cA, o, aD, aE, cB, cC, cD, cE, cF, cG, cH, p, cI, cJ int32
	var aF, aG, h, aH, q, cK, cL, cM, aI, cN, cO, T, cP, A, cQ, r int32
	var cR, cS, aJ, cT, B, cU, aK, cV, C, cW, cX, cY, U, cZ, V, c0 int32
	var c1, c2, D, E, F, c3, c4, c5, c6, c7, c8, W, c9, da, db, aL int32
	var dc, X, dd, Y, de, df, aM, G, dg, dh, di, s, dj, dk, dl, dm int32
	var dn, H, do, aN, dp, dq, dr, ds, dt, aO, du, dv, I, aP, dw, dx int32
	var dy, dz, dA, dB, dC, aQ, dD, dE, aR, t, dF, dG, Z, aS, dH, aa int32
	var aT, ab, dI, aU, dJ, dK, ac, dL, dM, dN, dO, dP, dQ, dR, aV, dS int32
	var dT, dU, aW, dV, aX, aY, dW, i, j, k, dX, dY, dZ, d0, d1, d2 int32
	var ad, d3, d4, d5 int32
	ae = 0
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	af = l0
	l = l1
	K = ae
l:
	a7 = m.G1
	if a7 == 2 {
		goto m
	}
	c = ae
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	d = af
p:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(c == ag) != 0 {
		goto q
	}
	n = l
r:
	bj = m.G1
	if bj != 0 {
		goto s
	}
	e = base.B2i32(n < 0)
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	v = n
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(c == 1) != 0 {
		goto w
	}
	x = v
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(c == 2) != 0 {
		goto y
	}
	R = x
z:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	y = R
B:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(c == 3) != 0 {
		goto C
	}
	X = y
D:
	dd = m.G1
	if dd == 0 {
		G = X
		goto E
	}
	Y = X
F:
	de = m.G1
	if de == 0 {
		goto G
	}
	aM = Y
H:
	G = aM
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(c == 4) != 0 {
		goto I
	}
	s = G
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
L:
	dk = m.G1
	if dk|s != 0 {
		goto M
	}
	aY = 2
N:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	af = a4
	l = a6
	K = a5
	goto l
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = k
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	m.StepsLeft = b
	return 0
m:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	c = bd
	goto n
o:
	bf = m.G0
	L = bf - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	d = L
	goto p
q:
	m.StepsLeft = b - 1
	bh = Fn3566(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		i = l
		j = K
		k = 0
		goto a
	}
	n = bh
	goto r
s:
	e = K
	goto t
u:
	if e == 0 {
		goto P
	}
Q:
	v = d + 12
	goto v
P:
	ah = 0
	if n < ah {
		u = ah
		goto c
	}
	ai = n & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[81]))
	if bl <= ai {
		u = 0
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[48])))
	u = bm
c:
	if u != 0 {
		Y = u
		goto F
	}
	goto Q
w:
	N = 0
	bo = m.G1
	if bo == 2 {
		goto R
	}
	w = v
	ak = N
S:
	bv = m.G1
	if bv == 2 {
		goto T
	}
	al = N
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	f = ak
	an = N
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
Y:
	bF = m.G1
	ao = 0
	if base.B2i32(bF == ao)|base.B2i32(al == ao) != 0 {
		goto Z
	}
	O = f
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
ac:
	ap = O
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	bT = m.G1
	if bT == as {
		i = v
		j = e
		k = as
		goto a
	}
	x = ar
	goto x
R:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	bu = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	w = bt
	ak = bu
	goto S
af:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = f
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	ar = 0
	goto d
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	al = bB
	goto U
V:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	f = am
	an = base.B2i32(am == 0)
	goto W
X:
	if an != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if bE&31 == 5 {
		ap = f
		goto ad
	}
e:
	goto Y
Z:
	m.StepsLeft = b - 1
	bG = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto af
	}
	O = bG
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	goto ac
ae:
	ar = ap
	goto d
y:
	at = 0
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	g = x
	av = at
ah:
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	aw = at
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	P = av
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	Q = P
an:
	cd = m.G1
	ax = 0
	if base.B2i32(cd == ax)|base.B2i32(aw == ax) != 0 {
		goto ao
	}
	az = g
ap:
	aA = az
aq:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cq = m.G1
	if cq == 1 {
		i = x
		j = e
		k = 2
		goto a
	}
	R = aC
	goto z
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	b1 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g = b0
	av = b1
	goto ah
as:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = Q
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aC = 0
	goto f
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aw = b8
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	P = base.B2i32(ca&18432 == 2048)
	goto al
am:
	if P != 0 {
		aA = g
		goto aq
	}
	m.StepsLeft = b - 1
	cc = Fn6057(m, g)
	a = m.M
	b = m.StepsLeft
	Q = cc
	goto an
ao:
	ay = 1
	m.StepsLeft = b - 1
	ce = Fn7532(m, Q, g, ay)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == ay {
		goto as
	}
	az = ce
	goto ap
ar:
	aC = aA
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	y = d + 12
	goto B
C:
	z = 0
	ct = m.G1
	if ct == 2 {
		goto at
	}
	o = y
	aD = z
	aE = z
au:
	cB = m.G1
	if cB == 2 {
		goto av
	}
	p = z
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	h = aD
	aH = z
	q = aE
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
aA:
	cM = m.G1
	aI = 0
	if base.B2i32(cM == aI)|base.B2i32(p == aI) != 0 {
		goto aB
	}
	T = h
aC:
	cP = m.G1
	if cP == 0 {
		goto aD
	}
aE:
	A = T
aF:
	cQ = m.G1
	if cQ != 0 {
		goto aG
	}
	r = q + 12
aH:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(p == 1) != 0 {
		goto aI
	}
	B = A
aJ:
	cU = m.G1
	if cU == 0 {
		goto aK
	}
	C = B
aL:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(p == 2) != 0 {
		goto aM
	}
aN:
	cY = m.G1
	if cY == 0 {
		goto aO
	}
	U = C
aP:
	cZ = m.G1
	if cZ == 0 {
		goto aQ
	}
	V = U
aR:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(p == 3) != 0 {
		goto aS
	}
aT:
	c2 = m.G1
	if c2 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dc = m.G1
	if dc == 1 {
		i = y
		j = e
		k = 3
		goto a
	}
	X = aL
	goto D
at:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	cz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	o = cy
	aD = cz
	aE = cA
	goto au
b:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = F
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = D
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = q
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	aL = 0
	goto g
av:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	p = cH
	goto aw
ax:
	cJ = m.G0
	aF = cJ - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	h = aG
	aH = base.B2i32(aG == 0)
	q = aF
	goto ay
az:
	if aH != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if cL&31 == 5 {
		A = h
		goto aF
	}
h:
	goto aA
aB:
	m.StepsLeft = b - 1
	cN = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		D = o
		E = h
		F = 0
		goto b
	}
	T = cN
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	goto aE
aG:
	r = o
	goto aH
aI:
	m.StepsLeft = b - 1
	cS = Fn7614(m, A, r)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cT = m.G1
	if cT == aJ {
		D = r
		E = A
		F = aJ
		goto b
	}
	B = cS
	goto aJ
aK:
	if B != 0 {
		U = B
		goto aP
	}
	aK = *(*int32)(unsafe.Add(a, _consts[15]))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cV != 0 {
		V = aK
		goto aR
	}
	C = aK
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		D = r
		E = C
		F = 2
		goto b
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = q + 16
	aL = U
	goto g
aS:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		D = r
		E = V
		F = 3
		goto b
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	df = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	aM = df
	goto H
I:
	m.StepsLeft = b - 1
	dh = Fn8349(m, G)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = G
		j = e
		k = 4
		goto a
	}
	s = dh
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	goto L
M:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 5) != 0 {
		goto aV
	}
	H = s
aW:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(c == 6) != 0 {
		goto aX
	}
	aX = H
aY:
	aY = aX
	goto N
aV:
	m.StepsLeft = b - 1
	dm = Fn8370(m, s)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = s
		j = e
		k = 5
		goto a
	}
	H = dm
	goto aW
aX:
	aN = 0
	dp = m.G1
	if dp == 2 {
		goto aZ
	}
	I = H
	aP = aN
a0:
	dw = m.G1
	if dw == 2 {
		goto a1
	}
	aQ = aN
a2:
	dD = m.G1
	if dD == 0 {
		goto a3
	}
	t = aP
a4:
	dF = m.G1
	if dF == 0 {
		goto a5
	}
	ab = I
a6:
	dI = m.G1
	aU = 0
	if base.B2i32(dI == aU)|base.B2i32(aQ == aU) != 0 {
		goto a7
	}
a8:
	dK = m.G1
	if dK == 0 {
		goto a9
	}
	ac = ab
i:
	dL = m.G1
	if dL == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dV = m.G1
	if dV == 1 {
		i = H
		j = e
		k = 6
		goto a
	}
	aX = aW
	goto aY
aZ:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(aO)))
	dv = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	I = du
	aP = dv
	goto a0
bb:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ab
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = t
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	aW = 0
	goto j
a1:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aQ = dC
	goto a2
a3:
	dE = m.G0
	aR = dE - 16
	m.G0 = aR
	t = aR
	goto a4
a5:
	if I == 0 {
		goto bc
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I+68)))
	Z = dG & 16777215
	aS = base.B2i32(255 < uint32(Z))
	if aS == 0 {
		goto bd
	}
	aT = aS
be:
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	ab = aT
	goto a6
bc:
	ac = 2
	goto i
bd:
	dH = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	aa = Fn3087(m, dH, Z)
	a = m.M
	b = m.StepsLeft
	if aa != 2 {
		ac = aa
		goto i
	}
	aT = aa
	goto be
a7:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto bb
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.G0 = t + 16
	aW = ac
	goto j
O:
	m.G0 = d + 16
	m.StepsLeft = b
	return aY
}
func Fn8495(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, av, aw, ax, ay, az, k, aA, aB, aC, aD, g, d, O, P, aE int32
	var aF, aG, aH, aI, aJ, aK, l, aL, aM, s, aN, aO, aP, Q, aQ, R int32
	var e, n, S, aR, T, U, aS, aT, V, t, aU, W, X, aV, aW, Y int32
	var aX, Z, aa, ab, ac, ad, u, aY, aZ, a0, ae, a1, a2, a3, o, h int32
	var p, a4, v, a5, a6, a7, a8, a9, w, ba, bb, bc, b, af, ag, bd int32
	var be, bf, bg, bh, bi, bj, ah, bk, bl, ai, x, f, bm, bn, y, bo int32
	var z, aj, bp, bq, A, ak, al, br, bs, B, am, bt, bu, an, q, ao int32
	var C, bv, ap, bw, bx, D, by, i, bz, aq, E, bA, bB, bC, bD, bE int32
	var bF, bG, F, bH, bI, bJ, ar, as, bK, G, bL, bM, H, bN, bO, bP int32
	var at, au, bQ, I, J, K, L, N, bR, bS, bT, bU, bV, bW, r, bX int32
	var bY, bZ int32
	j = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	g = l0
	d = l1
	O = j
	P = j
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	l = j
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	s = O
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	e = s
	n = P
	S = j
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	t = n
o:
	aU = m.G1
	W = 0
	if base.B2i32(aU == W)|base.B2i32(l == W) != 0 {
		goto p
	}
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	Y = t
s:
	aX = m.G1
	if aX != 0 {
		goto t
	}
	Z = e + 12
	if e != 0 {
		goto u
	}
	aa = 0
v:
	ab = Z
	ac = aa
w:
	ad = ab
	u = ac
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	o = g
	h = u
	p = ad
z:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
	G = o
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	H = d
D:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	at = h
F:
	au = at
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = aA
	d = aB
	O = aC
	P = aD
	goto g
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = N
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	m.StepsLeft = c
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = aK
	goto i
j:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	s = base.B2i32(aM != 1)
	goto k
l:
	if s == 0 {
		goto I
	}
J:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aQ & 31
	e = Q
	n = R
	S = base.B2i32(R == 26)
	goto m
I:
	aO = *(*int32)(unsafe.Add(a, _consts[84]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+g&524287*20+18))))
	if aP != 1 {
		au = 0
		goto G
	}
	goto J
n:
	if S != 0 {
		Y = n
		goto s
	}
	T = base.B2i32(n != 1)
	if T != 0 {
		t = T
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	aS = base.B2i32(U&96 == 0)
	if U&96 == 0 {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	V = aT
L:
	ad = aS
	u = V + 12
	goto x
K:
	V = e
	goto L
p:
	X = 0
	m.StepsLeft = c - 1
	Fn4013(m, 16882726, X)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		I = g
		J = d
		K = e
		L = t
		N = X
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ab = Y
	ac = e
	goto w
u:
	aa = Z
	goto v
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a0 = *(*int32)(unsafe.Add(a, _consts[84]))
	ae = a0 + g&524287*20
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	a2 = *(*int32)(unsafe.Add(a, uint32((a1-1)&255<<2+u)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	o = a3
	h = a2
	p = aZ
	goto z
A:
	v = 0
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	b = o
	af = v
	ag = v
N:
	bd = m.G1
	if bd == 2 {
		goto O
	}
	ah = v
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	x = af
	f = ag
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	y = x
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	C = y
V:
	bv = m.G1
	ap = 0
	if base.B2i32(bv == ap)|base.B2i32(ah == ap) != 0 {
		goto W
	}
	D = b
X:
	by = m.G1
	if by == 0 {
		E = D
		goto c
	}
	i = D
b:
	bz = m.G1
	if bz != 0 {
		goto Y
	}
	aq = i<<4 | 15
Z:
	E = aq
c:
	bA = m.G1
	if bA == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	bK = m.G1
	if bK == as {
		I = o
		J = d
		K = h
		L = p
		N = as
		goto a
	}
	G = ar
	goto B
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = ba
	af = bc
	ag = bb
	goto N
ab:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	ar = 0
	goto d
O:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto P
Q:
	bl = m.G0
	ai = bl - 16
	m.G0 = ai
	x = base.B2i32(uint32(b) < 175)
	f = ai
	goto R
S:
	if x != 0 {
		E = b
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, _consts[106]))
	y = base.B2i32(uint32(bn) <= uint32(b))
	goto T
U:
	if y != 0 {
		i = b
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	aj = z + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if bp&1 == 0 {
		goto ac
	}
	A = aj
ad:
	ak = 0
	al = int32(uint32(b) >> 9)
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(br) <= uint32(al) {
		q = ak
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = *(*int32)(unsafe.Add(a, uint32(bs+al<<2)))
	if B == 0 {
		q = ak
		goto e
	}
	am = B + 20
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if bt&1 != 0 {
		goto ae
	}
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bu
af:
	q = an + b&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	if q == 0 {
		i = b
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao == 0 {
		i = b
		goto b
	}
	C = ao
	goto V
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	A = bq
	goto ad
ae:
	an = am
	goto af
W:
	m.StepsLeft = c - 1
	bw = Fn7932(m, C)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ab
	}
	D = bw
	goto X
Y:
	aq = i
	goto Z
aa:
	m.G0 = f + 16
	ar = E
	goto d
C:
	bM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = bM
	goto D
E:
	m.StepsLeft = c - 1
	bO = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, G, h, H)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		I = G
		J = H
		K = h
		L = p
		N = 2
		goto a
	}
	at = bO
	goto F
H:
	m.StepsLeft = c
	return au
}
func Fn8510(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, E, F, G, H, I, i, J, K, L, c, r, s, N, O, P int32
	var Q, R, S, T, t, U, u, j, f, V, v, k, W, w, X, Y int32
	var b, Z, aa, x, d, y, ab, ac, ad, l, z, ae, A, af, g, n int32
	var o, B, ag, C, D, p, ah, ai, aj, ak, al, am, an, q, ao, ap int32
	var aq int32
	h = 0
	E = m.G1
	if E == 2 {
		goto g
	}
	c = l0
	r = h
	s = h
h:
	N = m.G1
	if N == 2 {
		goto i
	}
	t = h
j:
	U = m.G1
	if U == 0 {
		goto k
	}
	j = r
	f = s
l:
	V = m.G1
	if V == 0 {
		goto m
	}
	k = j
n:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(t == w) != 0 {
		goto o
	}
	b = k
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	D = f
r:
	p = D
e:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = J
	r = L
	s = K
	goto h
t:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	m.StepsLeft = e
	return 0
i:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	t = T
	goto j
k:
	u = 0
	j = base.B2i32(c == u)
	f = u
	goto l
m:
	if j != 0 {
		p = f
		goto e
	}
	v = c & 3
	if v != 0 {
		p = f
		goto e
	}
	k = v
	goto n
o:
	m.StepsLeft = e - 1
	X = Fn8478(m, c)
	a = m.M
	e = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto t
	}
	b = X
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aa & 31
	if x != 2 {
		goto u
	}
	if b != 0 {
		d = b
		goto a
	}
v:
	g = c
	n = 0
f:
	if g&3 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o&31 != 26 {
		goto b
	}
	if o&127002 == 53274 {
		goto b
	}
	if o&131072 != 0 {
		goto w
	}
	B = 1610612736
x:
	C = B
y:
	D = n + C<<3>>31
	goto r
a:
	if b&3 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(y&31 == 26)&base.B2i32(y&127002 != 53274) != 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if ab&4 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+24)))
	g = d
	n = ac
	goto f
u:
	if x == 3 {
		goto z
	}
A:
	if b == 0 {
		goto v
	}
	d = c
	goto a
z:
	if b != 0 {
		d = b
		goto a
	}
	goto A
c:
	ad = *(*int32)(unsafe.Add(a, _consts[84]))
	if d&3 != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l&31 != 26 {
		goto d
	}
	if l&127002 == 53274 {
		goto d
	}
	if l&131072 != 0 {
		goto B
	}
	z = 1610612736
C:
	A = z
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad+A&524287*20+16))))
	g = d
	n = af
	goto f
d:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = ae
	goto D
B:
	z = 1879048193
	goto C
b:
	ag = *(*int32)(unsafe.Add(a, uint32(g+8)))
	C = ag
	goto y
w:
	B = 1879048193
	goto x
s:
	m.StepsLeft = e
	return p
}
func Fn8593(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aq, ar, as, at, au, j, av, aw, ax, ay, k, O, P, Q, az int32
	var aA, aB, aC, aD, aE, aF, l, aG, aH, R, c, S, T, n, aI, U int32
	var aJ, A, aK, aL, g, aM, V, o, W, X, Y, Z, aN, aO, aa, B int32
	var aP, ab, ac, ad, ae, e, p, aQ, af, aR, C, D, aS, ag, aT, q int32
	var aU, ah, d, E, aV, ai, r, s, aW, t, aX, F, G, aY, aj, aZ int32
	var u, a0, a1, a2, a3, a4, a5, a6, a7, H, a8, a9, ba, bb, bc, bd int32
	var be, bf, ak, bg, bh, bi, bj, bk, bl, bm, al, bn, bo, bp, bq, br int32
	var bs, v, bt, bu, bv, f, am, an, h, w, ao, ap, x, y, bw, I int32
	var bx, J, K, L, N, by, bz, bA, bB, bC, bD, z, bE, bF, bG int32
	var bH int64
	i = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	k = l0
	O = i
	P = i
	Q = i
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	l = i
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	R = P
m:
	c = k
	S = O
	T = R
	n = Q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = m.G1
	if aI == 0 {
		goto o
	}
	e = S
	p = T
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	D = p
r:
	aS = m.G1
	ag = 0
	if base.B2i32(aS == ag)|base.B2i32(l == ag) != 0 {
		goto s
	}
t:
	q = D
b:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	d = e
	E = q
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	r = E
	s = n
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	t = s
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	G = t
B:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
D:
	u = G
f:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	v = u
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	ao = d
	ap = v
I:
	x = ao
	y = ap
c:
	bw = m.G1
	if bw == 0 {
		goto J
	}
a:
	m.StepsLeft = b
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = av
	O = aw
	P = ay
	Q = ax
	goto i
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = N
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = L
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	m.StepsLeft = b
	return
j:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	l = aF
	goto k
l:
	aH = base.B2i32(uint32(k) < 2)
	if uint32(k) < 2 {
		goto a
	}
	R = aH
	goto m
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&256 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U | 256
	aJ = m.G0
	A = aJ - 16
	m.G0 = A
	aK = *(*int32)(unsafe.Add(a, _consts[46]))
	if aK == 0 {
		goto K
	}
L:
	g = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bH = *(*int64)(unsafe.Add(a, uint32(g+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	V = base.I32_wrap_i64(int64(uint64(bH*base.I64_extend_i32_u(c-aM)) >> 48))
	o = int32(1) << (uint(V) % 32)
	W = g + int32(uint32(V)>>5)<<2
	X = W + 1340
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if o&Y != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(int64(o) | int64(Y))
	Z = g + 28
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aO = aN | 16
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aO)
	aa = *(*int32)(unsafe.Add(a, uint32(g+36)))
	B = aa + 512
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aP + 1
	ab = W + 1596
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac&o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac & int32(int64(o)^int64(int32(-1)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aa+512))) = ad - 1
e:
	m.G0 = A + 16
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = ae
	p = base.B2i32(ae == 0)
	goto p
K:
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aL
	goto L
q:
	if p != 0 {
		q = p
		goto b
	}
	af = e & 3
	if af != 0 {
		q = af
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	C = aR & 1
	if C != 0 {
		q = C
		goto b
	}
	D = C
	goto r
s:
	m.StepsLeft = b - 1
	Fn4467(m, c, e)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		J = e
		K = D
		L = n
		N = 0
		goto d
	}
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = ah
	E = base.B2i32(ah == 2)
	goto v
w:
	if E != 0 {
		x = d
		y = n
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	r = ai
	s = ai & 256
	goto x
y:
	if s != 0 {
		v = s
		goto G
	}
	t = base.B2i32(d == 0)
	goto z
A:
	if t != 0 {
		u = t
		goto f
	}
	F = r & 2048
	if F|d&3 != 0 {
		u = F
		goto f
	}
	G = F
	goto B
C:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aZ = m.G1
	if aZ == aj {
		J = d
		K = r
		L = G
		N = aj
		goto d
	}
	goto D
E:
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	H = d
N:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	ak = 0
P:
	if base.B2i32(a8 == 0)|base.B2i32(ak == 0) != 0 {
		goto Q
	}
R:
	bh = m.G1
	if bh == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G1
	if bs == 1 {
		J = d
		K = r
		L = u
		N = 2
		goto d
	}
	goto F
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	H = a7
	goto N
S:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + al
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = H
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + al
	goto g
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ak = bf
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6630(m, H)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto S
	}
	goto R
H:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bu&16 != 0 {
		x = d
		y = v
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	f = bv
	am = v
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = f | 1048576
	if an == f {
		x = f
		y = am
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == h {
		goto U
	}
	w = h
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if f != h {
		f = h
		am = w
		goto T
	}
	ao = h
	ap = w
	goto I
U:
	w = an
	goto V
J:
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bx = base.B2i32(1 < uint32(I))
	if 1 < uint32(I) {
		c = I
		S = x
		T = bx
		n = y
		goto n
	}
	goto a
	goto a
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, af, ag, ah, ai, aj, e, ak, al, am, an, ao, ap, f, h, c int32
	var G, H, s, aq, ar, as, at, au, av, aw, j, ax, ay, k, az, I int32
	var J, l, t, n, K, aA, L, u, N, O, P, i, Q, aB, aC, R int32
	var S, T, o, p, aD, U, aE, aF, v, aG, V, w, x, aH, aI, q int32
	var aJ, W, aK, aL, X, y, Y, aM, Z, aN, aO, aP, aQ, aR, aa, aS int32
	var aT, z, ab, aU, aV, aW, aX, aY, aZ, a0, ac, a1, a2, r, a3, A int32
	var B, a4, ad, a5, a6, a7, a8, a9, ba, bb, bc, ae, bd, be, bf, bg int32
	var bh, C, D, E, F, bi, bj, bk, bl, bm, bn, g, bo, bp, bq int32
	d = 0
	af = m.G1
	if af == 2 {
		goto b
	}
	f = l0
	h = l1
	c = l2
	G = d
	H = d
	s = d
c:
	aq = m.G1
	if aq == 2 {
		goto d
	}
	j = d
e:
	ax = m.G1
	if ax == 0 {
		goto f
	}
	l = G
	t = H
	n = d
	K = d
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	o = l
	p = s
i:
	aD = m.G1
	U = 0
	if base.B2i32(aD == U)|base.B2i32(j == U) != 0 {
		goto j
	}
	v = f
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	V = v
	w = o
	x = p
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	q = V
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	X = q
	y = w
	Y = x
s:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ak
	h = ap
	c = al
	G = am
	H = an
	s = ao
	goto c
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = F
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
	m.StepsLeft = b
	return 0
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	j = aw
	goto e
f:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	if k&1 != 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(k+12)))
	I = az
x:
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	l = base.B2i32(J == 0)
	t = k
	n = J
	K = I
	goto g
w:
	I = int32(uint32(k)>>4) & 8191
	goto x
h:
	if l != 0 {
		V = f
		w = l
		x = s
		goto m
	}
	L = h + 4
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 0
	O = u + (N-n)<<2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = n - 1
	if N < i {
		goto y
	}
	R = i
	S = u
z:
	T = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = S - T
	*(*int32)(unsafe.Add(a, uint32(c+16))) = R
	o = K | T
	p = P
	goto i
y:
	if 1073741824 <= uint32(i) {
		X = f
		y = i
		Y = P
		goto s
	}
	Q = i << 2
	if Q != 0 {
		goto A
	}
B:
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	R = aB - 1
	S = aC
	goto z
A:
	base.MemoryCopy(m, O, u+(0-n)<<2+4, Q)
	goto B
j:
	m.StepsLeft = b - 1
	aE = Fn8972(m, f, h, c, t, p, o)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		C = f
		D = o
		E = p
		F = 0
		goto a
	}
	v = aE
	goto k
l:
	m.StepsLeft = b
	return v
n:
	aI = *(*int32)(unsafe.Add(a, _consts[15]))
	q = aI
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16845667, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	aK = m.G1
	if aK == W {
		C = q
		D = w
		E = x
		F = W
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = 0
	aN = m.G1
	if aN == 2 {
		goto C
	}
	z = 4
	ab = Z
D:
	aU = m.G1
	if aU == 2 {
		goto E
	}
	ac = Z
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	A = z
	B = ab
H:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(ac == ad) != 0 {
		goto I
	}
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
L:
	bg = m.G1
	if bg == 1 {
		C = X
		D = y
		E = Y
		F = 2
		goto a
	}
	goto u
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = aS
	ab = aT
	goto D
M:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = B
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	goto L
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ac = a0
	goto F
G:
	a2 = m.G0
	r = a2 - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	A = a3
	B = r
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16959708, B)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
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
func Fn8990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, N, O, P, Q, R, b, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, g, h, d, i, x, y, z, A, B int32
	var C, D, E, F, G, H, I, ai, aj, ak, al, am, an, ao, J, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, aD, K, aE, aF, L, aG int32
	var aH, aI, aJ, aK, aL, aM, c, aN, aO, aP int32
	e = 0
	N = m.G1
	if N == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	x = e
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
b:
	ai = m.G1
	if ai == 2 {
		goto c
	}
	J = e
d:
	ap = m.G1
	if ap == 0 {
		goto e
	}
	j = d
	k = x
	l = y
	n = z
	o = A
	p = B
	q = C
	r = D
	s = E
	t = F
	u = G
	v = H
	w = I
f:
	aD = m.G1
	K = 0
	if base.B2i32(aD == K)|base.B2i32(J == K) != 0 {
		goto g
	}
	L = g
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + -64
	R = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = S
	h = T
	d = U
	i = V
	x = ah
	y = W
	z = X
	A = Y
	B = Z
	C = aa
	D = ab
	E = ac
	F = ad
	G = ae
	H = af
	I = ag
	goto b
j:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - -64
	m.StepsLeft = f
	return 0
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	J = ao
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	au = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+32)))
	az = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+40)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+48)))
	j = aC
	k = aB
	l = aq
	n = ar
	o = as
	p = at
	q = au
	r = av
	s = aw
	t = ax
	u = ay
	v = az
	w = aA
	goto f
g:
	m.StepsLeft = f - 1
	aE = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, v, w, k, j)
	a = m.M
	f = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto j
	}
	L = aE
	goto h
i:
	m.StepsLeft = f
	return L
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, O, P, Q, R, S, b, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, g, x, c, h, y, z, A, B, C int32
	var D, E, F, G, H, I, J, aj, ak, al, am, an, ao, ap, K, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, aF, L, aG, aH int32
	var N, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, aR int32
	e = 0
	O = m.G1
	if O == 2 {
		goto a
	}
	g = l0
	x = l1
	c = l2
	h = l3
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
b:
	aj = m.G1
	if aj == 2 {
		goto c
	}
	K = e
d:
	aq = m.G1
	if aq == 0 {
		goto e
	}
	i = x
	j = c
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
f:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(K == L) != 0 {
		goto g
	}
	N = g
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + -64
	S = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = T
	x = U
	c = V
	h = W
	y = ai
	z = X
	A = Y
	B = Z
	C = aa
	D = ab
	E = ac
	F = ad
	G = ae
	H = af
	I = ag
	J = ah
	goto b
j:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = k
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - -64
	m.StepsLeft = f
	return 0
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	K = ap
	goto d
e:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+28)))
	az = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aE = *(*int32)(unsafe.Add(a, uint32(c+52)))
	i = ar
	j = aE
	k = aD
	l = as
	n = at
	o = au
	p = av
	q = aw
	r = ax
	s = ay
	t = az
	u = aA
	v = aB
	w = aC
	goto f
g:
	m.StepsLeft = f - 1
	aG = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, v, w, k, j)
	a = m.M
	f = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto j
	}
	N = aG
	goto h
i:
	m.StepsLeft = f
	return N
}
func Fn9047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aT, aU, aV, aW, aX, q, aY, aZ, a0, a1, f, c, af, ag, a2 int32
	var a3, a4, a5, a6, a7, a8, k, a9, ba, ah, K, d, bb, ai, r, bc int32
	var s, bd, t, u, be, aj, bf, bg, bh, bi, bj, ak, bk, bl, v, L int32
	var bm, bn, bo, bp, bq, br, bs, bt, al, bu, bv, am, bw, bx, by, bz int32
	var bA, bB, bC, an, bD, bE, bF, ao, bG, h, bH, bI, bJ, N, bK, w int32
	var bL, bM, bN, bO, bP, l, bQ, bR, bS, bT, bU, O, x, ap, P, aq int32
	var bV, bW, bX, bY, bZ, b0, b1, Q, b2, ar, R, S, T, b3, as, b4 int32
	var b5, i, b6, at, b7, b8, au, U, b9, av, ca, cb, aw, ax, ay, cc int32
	var cd, ce, cf, cg, ch, n, ci, cj, ck, az, aA, cl, V, cm, y, g int32
	var aB, cn, z, co, cp, cq, cr, cs, ct, aC, cu, cv, A, W, cw, cx int32
	var cy, cz, cA, cB, cC, cD, aD, cE, cF, aE, cG, cH, cI, cJ, cK, cL int32
	var cM, aF, cN, cO, cP, aG, cQ, B, cR, cS, X, cT, C, cU, cV, cW int32
	var cX, cY, o, cZ, c0, c1, c2, c3, Y, D, aH, Z, aI, c4, c5, c6 int32
	var c7, c8, c9, da, aa, db, aJ, ab, ac, ad, dc, aK, dd, de, j, df int32
	var aL, dg, dh, aM, ae, di, aN, dj, dk, aO, aP, aQ, dl, dm, dn, do int32
	var dp, dq, p, dr, ds, dt, aR, du, aS, e, dv, E, F, G, H, dw int32
	var dx, dy, dz, dA, dB, I, dC, dD, dE int32
	J = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	f = l0
	c = l1
	af = J
	ag = J
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	k = J
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	K = af
	d = ag
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	r = K
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	t = f
	u = r
r:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(k == aj) != 0 {
		goto s
	}
	h = t
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	N = u
v:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	V = c
x:
	cm = m.G1
	if cm == 0 {
		e = V
		goto a
	}
	y = h
	g = V
	aB = N
y:
	cn = m.G1
	if cn != 0 {
		goto z
	}
	z = d + 31
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	B = y
C:
	cR = m.G1
	if cR == 0 {
		goto D
	}
	X = B
E:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	aS = g
G:
	e = aS
a:
	dv = m.G1
	if dv == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aY
	c = a1
	af = aZ
	ag = a0
	goto j
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = H
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = d
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	m.StepsLeft = b
	return 0
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k = a8
	goto l
m:
	ba = m.G0
	ah = ba - 32
	m.G0 = ah
	K = base.B2i32(f == 0)
	d = ah
	goto n
o:
	if K != 0 {
		e = c
		goto a
	}
	if f&3 != 0 {
		e = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai&30 != 2 {
		e = c
		goto a
	}
	r = base.B2i32(ai&8195 != 8194)
	goto p
q:
	if r != 0 {
		y = f
		g = c
		aB = r
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if s == 0 {
		e = c
		goto a
	}
	if s&3 != 0 {
		e = c
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if bd&30 != 2 {
		e = c
		goto a
	}
	t = s
	u = d + 31
	goto r
s:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	v = t
	L = u
J:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto K
	}
	al = 0
L:
	if base.B2i32(bm == 0)|base.B2i32(al == 0) != 0 {
		goto M
	}
	am = v
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		E = t
		F = c
		G = u
		H = 0
		goto b
	}
	h = ao
	goto t
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(ak)))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = bk
	L = bl
	goto J
P:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	ao = 0
	goto c
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	al = bt
	goto L
M:
	m.StepsLeft = b - 1
	bu = Fn8424(m, v, L)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto P
	}
	am = bu
	goto N
O:
	ao = am
	goto c
u:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	if bI != 1 {
		e = c
		goto a
	}
	bJ = base.B2i32(h == 2)
	if h == 2 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	N = bJ
	goto v
w:
	w = 0
	bL = m.G1
	if bL == 2 {
		goto Q
	}
	O = 16994879
	x = d
	ap = w
	P = w
	aq = w
R:
	bV = m.G1
	if bV == 2 {
		goto S
	}
	Q = w
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	S = ap
	T = aq
V:
	b3 = m.G1
	as = 0
	if base.B2i32(b3 == as)|base.B2i32(Q == as) != 0 {
		goto W
	}
	i = S
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	U = P
Z:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Q == 1) != 0 {
		goto aa
	}
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	cl = m.G1
	if cl == aA {
		E = h
		F = c
		G = N
		H = aA
		goto b
	}
	V = az
	goto x
Q:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = bQ
	x = bU
	ap = bR
	P = bS
	aq = bT
	goto R
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ay
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = T
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	az = 0
	goto d
S:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Q = b1
	goto T
U:
	ar = m.G0
	R = ar - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = x
	S = ar
	T = R
	goto V
W:
	m.StepsLeft = b - 1
	b4 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aw = S
		ax = P
		ay = 0
		goto e
	}
	i = b4
	goto X
Y:
	at = i + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if b7&32 != 0 {
		goto ad
	}
	au = at
ae:
	U = au
	goto Z
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(at)))
	au = b8
	goto ae
aa:
	m.StepsLeft = b - 1
	Fn7445(m, i, U, O, x)
	a = m.M
	b = m.StepsLeft
	av = 1
	ca = m.G1
	if ca == av {
		aw = i
		ax = U
		ay = av
		goto e
	}
	goto ab
ac:
	m.G0 = T + 16
	az = i
	goto d
z:
	z = aB
	goto A
B:
	cp = m.G1
	if cp == 2 {
		goto af
	}
	A = y
	W = z
ag:
	cw = m.G1
	cx = m.G1
	if cx == 2 {
		goto ah
	}
	aD = 0
ai:
	if base.B2i32(cw == 0)|base.B2i32(aD == 0) != 0 {
		goto aj
	}
	aE = A
ak:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G1
	if cQ == 1 {
		E = y
		F = g
		G = z
		H = 2
		goto b
	}
	B = aG
	goto C
af:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aC)))
	cv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	A = cu
	W = cv
	goto ag
am:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = A
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = W
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	aG = 0
	goto f
ah:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aD = cD
	goto ai
aj:
	m.StepsLeft = b - 1
	cE = Fn8424(m, A, W)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto am
	}
	aE = cE
	goto ak
al:
	aG = aE
	goto f
D:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	if cS != 1 {
		e = g
		goto a
	}
	if B == 2 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	X = d + 16
	goto E
F:
	C = 0
	cU = m.G1
	if cU == 2 {
		goto an
	}
	Y = 16994946
	D = X
	aH = C
	Z = C
	aI = C
ao:
	c4 = m.G1
	if c4 == 2 {
		goto ap
	}
	aa = C
aq:
	db = m.G1
	if db == 0 {
		goto ar
	}
	ac = aH
	ad = aI
as:
	dc = m.G1
	aK = 0
	if base.B2i32(dc == aK)|base.B2i32(aa == aK) != 0 {
		goto at
	}
	j = ac
au:
	df = m.G1
	if df == 0 {
		goto av
	}
	ae = Z
aw:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		E = X
		F = g
		G = z
		H = 3
		goto b
	}
	aS = aR
	goto G
an:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = cZ
	D = c3
	aH = c0
	Z = c1
	aI = c2
	goto ao
h:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aQ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	aR = 0
	goto g
ap:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aa = da
	goto aq
ar:
	aJ = m.G0
	ab = aJ - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = D
	ac = aJ
	ad = ab
	goto as
at:
	m.StepsLeft = b - 1
	dd = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		aO = ac
		aP = Z
		aQ = 0
		goto h
	}
	j = dd
	goto au
av:
	aL = j + 16
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dg&32 != 0 {
		goto aA
	}
	aM = aL
aB:
	ae = aM
	goto aw
aA:
	dh = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = dh
	goto aB
ax:
	m.StepsLeft = b - 1
	Fn7445(m, j, ae, Y, D)
	a = m.M
	b = m.StepsLeft
	aN = 1
	dj = m.G1
	if dj == aN {
		aO = j
		aP = ae
		aQ = aN
		goto h
	}
	goto ay
az:
	m.G0 = ad + 16
	aR = j
	goto g
H:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
}
func Fn9123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, ac, ad, ae, D, a5 int32
	var a6, a7, a8, a9, ba, bb, p, bc, bd, E, af, ag, q, c, F, be int32
	var ah, G, r, bf, bg, ai, aj, ak, bh, bi, al, s, bj, bk, am, H int32
	var e, I, t, bl, an, bm, f, ao, bn, ap, bo, aq, ar, d, bp, as int32
	var bq, at, br, bs, bt, bu, bv, bw, bx, J, by, bz, bA, bB, bC, bD int32
	var bE, au, bF, bG, K, av, u, bH, aw, bI, bJ, ax, bK, bL, bM, bN int32
	var bO, bP, ay, bQ, bR, bS, bT, bU, L, bV, N, bW, v, bX, w, bY int32
	var bZ, b0, b1, b2, O, b3, b4, b5, i, az, aA, b6, b7, b8, b9, ca int32
	var cb, cc, P, cd, ce, cf, x, Q, cg, y, ch, ci, cj, g, h, j int32
	var aB, ck, cl, cm, aC, k, aD, cn, z, co, aE, cp, cq, R, cr, aF int32
	var S, cs, ct, aG, cu, aH, l, cv, cw, aI, T, cx, cy, aJ, A, cz int32
	var aK, aL, aM, cA, cB, cC, cD, cE, cF, U, cG, cH, cI, aN, aO, cJ int32
	var V, cK, aP, aQ, cL, aR, B, W, cM, cN, aS, X, aT, cO, aU, aV int32
	var cP, cQ, Y, cR, cS, cT, Z, aa, ab, cU, cV, cW, cX, cY, cZ, C int32
	var c0, c1, c2 int32
	n = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	ac = l0
	ad = l1
	ae = n
	D = n
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	p = n
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	q = ac
	c = ad
	F = ae
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	G = q
	r = D
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	e = G
	I = n
	t = r
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	ar = I
	d = t
t:
	bp = m.G1
	if ar != 0 {
		goto u
	}
	as = 1
v:
	if as != 0 {
		goto w
	}
	v = e
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
	V = v
z:
	cK = m.G1
	if cK == 0 {
		B = V
		W = d
		goto d
	}
	aP = V
	aQ = d
A:
	cL = m.G1
	if cL == 0 {
		goto B
	}
	aR = aP
C:
	B = aR
	W = aQ
d:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	aS = B
E:
	X = aS
	aT = W
F:
	cO = m.G1
	if cO == 0 {
		goto G
	}
	aU = X
	aV = aT
H:
	cP = m.G1
	if cP == 0 {
		goto I
	}
	Y = aU
J:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
L:
	cT = m.G1
	if cT == 0 {
		goto M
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
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = a1
	ad = a2
	ae = a4
	D = a3
	goto j
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ab
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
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
	p = bb
	goto l
m:
	bd = m.G0
	E = bd - 16
	m.G0 = E
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af+72)))
	q = base.B2i32(ag == 0)
	c = ag
	F = E
	goto n
o:
	if q != 0 {
		aU = q
		aV = D
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+40)))
	G = ah
	r = base.B2i32(ah != 10)
	goto p
q:
	if r != 0 {
		X = G
		aT = r
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = 4
	aj = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj+ai)))
	al = bh + bi<<2
	if uint32(ak) < uint32(al) {
		goto N
	}
O:
	H = 0
P:
	e = H
	I = bg
	t = base.B2i32(H == 0)
	goto r
N:
	s = ak
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk&128 == 0 {
		goto R
	}
	am = s + 28
	if uint32(am) < uint32(al) {
		s = am
		goto Q
	}
	goto O
R:
	H = s
	goto P
s:
	if t != 0 {
		aP = e
		aQ = t
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bm = *(*int32)(unsafe.Add(a, uint32(an+4)))
	f = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if f == 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	if ao&31 == 5 {
		aq = f
		goto S
	}
e:
	if ao&8192 != 0 {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ap = bn
U:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bo
S:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aq
	ar = base.B2i32(I&266 == 0)
	d = an
	goto t
T:
	ap = f + 12
	goto U
u:
	as = bp
	goto v
w:
	bq = m.G1
	at = 0
	if base.B2i32(bq == at)|base.B2i32(p == at) != 0 {
		goto V
	}
	N = e
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	v = N
	goto x
V:
	br = m.G1
	if br == 2 {
		goto Y
	}
	J = d
Z:
	by = m.G1
	if by == 2 {
		goto aa
	}
	au = 0
ab:
	bF = m.G1
	if bF == 0 {
		goto ac
	}
	u = J
ad:
	bH = m.G1
	aw = 0
	if base.B2i32(bH == aw)|base.B2i32(au == aw) != 0 {
		goto ae
	}
	ax = u
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bV = m.G1
	if bV == 1 {
		Z = e
		aa = d
		ab = 0
		goto a
	}
	N = L
	goto W
Y:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	J = bx
	goto Z
ah:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + ay
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = u
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ay
	L = 0
	goto b
aa:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	au = bE
	goto ab
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = *(*int32)(unsafe.Add(a, uint32(bG+36)))
	if !(0 <= K+1073741824) {
		u = K
		goto ad
	}
	av = 1
	L = K<<(uint(av)%32) | av
	goto b
ae:
	m.StepsLeft = b - 1
	bI = Fn3269(m, u)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ah
	}
	ax = bI
	goto af
ag:
	L = ax
	goto b
X:
	B = N >> 1
	W = d
	goto d
y:
	w = 0
	bY = m.G1
	if bY == 2 {
		goto ai
	}
	i = v
	az = w
	aA = w
aj:
	b6 = m.G1
	if b6 == 2 {
		goto ak
	}
	P = w
al:
	cd = m.G1
	if cd == 0 {
		goto am
	}
	x = az
	Q = aA
an:
	cg = m.G1
	if cg == 0 {
		goto ao
	}
	g = i
	h = x
	j = Q
	aB = w
ap:
	ck = m.G1
	if ck == 0 {
		goto aq
	}
	k = h
	aD = aB
ar:
	cn = m.G1
	if cn == 0 {
		goto as
	}
	z = g
at:
	co = m.G1
	aE = 0
	if base.B2i32(co == aE)|base.B2i32(P == aE) != 0 {
		goto au
	}
	R = k
av:
	cr = m.G1
	if cr == 0 {
		l = R
		goto f
	}
	aF = z
	S = R
aw:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(P == 1) != 0 {
		goto ax
	}
	aH = S
ay:
	l = aH
f:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	aI = l
aA:
	T = aI
aB:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
	aJ = T
aD:
	A = aJ
c:
	cz = m.G1
	if cz == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = 1
	cJ = m.G1
	if cJ == aO {
		Z = v
		aa = d
		ab = aO
		goto a
	}
	V = aN
	goto z
ai:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	i = b3
	az = b4
	aA = b5
	goto aj
h:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aM
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aK
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = j
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aN = 0
	goto g
ak:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	P = cc
	goto al
am:
	ce = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	x = 0
	Q = cf & 128
	goto an
ao:
	if Q != 0 {
		A = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ch = base.B2i32(y == 0)
	if y == 0 {
		A = x
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(y+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	g = cj
	h = ci
	j = y
	aB = ch
	goto ap
aq:
	if g != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(h)))
		k = aC
		aD = base.B2i32(aC == g)
		goto ar
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if cl&31 == 0 {
		T = h
		goto aB
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h+36)))
	l = cm
	goto f
as:
	if aD != 0 {
		aF = g
		S = k
		goto aw
	}
	z = (g - k) >> 2
	goto at
au:
	m.StepsLeft = b - 1
	cp = Fn5675(m, j, z)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aK = z
		aL = k
		aM = 0
		goto h
	}
	R = cp
	goto av
ax:
	m.StepsLeft = b - 1
	ct = Fn5674(m, j, 0)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cu = m.G1
	if cu == aG {
		aK = aF
		aL = S
		aM = aG
		goto h
	}
	aH = ct
	goto ay
az:
	if l != 0 {
		A = l
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aI = cw
	goto aA
aC:
	cy = *(*int32)(unsafe.Add(a, uint32(T+36)))
	aJ = cy
	goto aD
aE:
	aN = A
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 2
	aR = 0
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = B
	cN = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aS = cN
	goto E
G:
	m.G0 = F + 16
	m.StepsLeft = b
	return X
I:
	cQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = cQ
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16888673, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		Z = Y
		aa = aV
		ab = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, af, ag, ah, ai, aj, j, ak, al, am, an, c, k, G, H, ao int32
	var ap, aq, ar, as, at, au, l, av, aw, I, ax, J, K, L, e, ay int32
	var az, d, aA, aB, aC, f, n, aD, aE, aF, N, O, aG, aH, aI, aJ int32
	var aK, aL, aM, P, aN, aO, aP, aQ, aR, aS, aT, Q, aU, aV, g, v int32
	var aW, R, aX, aY, aZ, a0, a1, a2, a3, a4, S, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, w, o, bd, p, be, bf, bg, bh, bi, bj, x, bk, bl int32
	var bm, y, h, z, bn, bo, bp, bq, br, bs, bt, bu, T, U, bv, bw int32
	var V, bx, by, bz, bA, bB, bC, bD, A, bE, bF, bG, W, bH, q, r int32
	var s, bI, X, Y, Z, bJ, aa, bK, bL, bM, bN, bO, bP, bQ, ab, bR int32
	var bS, bT, bU, bV, bW, bX, ac, bY, bZ, i, B, b0, ad, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, ae, b9, ca, cb, cc, cd, ce, cf, C, D, E int32
	var F, cg, ch, ci, cj, ck, cl, t, cm, cn, co int32
	_, _ = aX, b1
	u = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
	k = l1
	G = u
	H = u
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	l = u
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	J = G
	K = H
j:
	L = J
	e = K
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto l
	}
	d = L
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
o:
	aF = m.G1
	N = 0
	if base.B2i32(aF == N)|base.B2i32(l == N) != 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	w = d
	o = e
u:
	bd = m.G1
	if bd != 0 {
		goto v
	}
	p = c + 16
w:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
y:
	q = p
	r = w
	s = o
a:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	X = q
	Y = r
	Z = s
A:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	m.StepsLeft = b
	return
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = ak
	k = al
	G = an
	H = am
	goto f
b:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = F
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = D
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	m.StepsLeft = b
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	l = au
	goto h
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c+320)))
	I = aw << 3
	ax = *(*int32)(unsafe.Add(a, uint32(c+316)))
	J = I
	K = I + ax
	goto j
l:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	d = az
	goto m
n:
	switch d {
	case 0, 2, 3, 4, 10, 15, 16, 18, 19, 20, 21, 37, 38:
		q = c
		r = d
		s = e
		goto a
	default:
		goto s
	case 8, 9, 22, 28, 34:
		goto c
	case 26:
		goto E
	case 39:
	}
	goto o
c:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+329))))
	if aC&4 != 0 {
		q = c
		r = d
		s = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+460)))
	if f == 0 {
		X = c
		Y = d
		Z = f
		goto A
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(aD) <= uint32(n) {
		w = n
		o = f
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(aE+n<<2))) = k
	m.StepsLeft = b
	return
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c+472)))
	if uint32(aB) < 4 {
		q = c
		r = d
		s = e
		goto a
	}
	goto c
p:
	O = 0
	aG = m.G1
	if aG == 2 {
		goto F
	}
	P = O
G:
	aN = m.G1
	if aN == 2 {
		goto H
	}
	Q = O
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	v = P
K:
	aW = m.G1
	R = 0
	if base.B2i32(aW == R)|base.B2i32(Q == R) != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
O:
	ba = m.G1
	if ba == 1 {
		C = c
		D = d
		E = e
		F = 0
		goto b
	}
	goto q
F:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto G
P:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + S
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = v
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + S
	goto O
H:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = aT
	goto I
J:
	aV = m.G0
	g = aV - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 16237
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16833346
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(g))) = 16983047
	v = g
	goto K
L:
	m.StepsLeft = b - 1
	aX = Fn9809(m, 18694048, 17011899, v)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	L = d
	e = e - 8
	goto k
v:
	p = c
	goto w
x:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	y = p
	h = o
	z = k
R:
	bn = m.G1
	bo = m.G1
	if bo == 2 {
		goto S
	}
	T = 0
T:
	if base.B2i32(bn == 0)|base.B2i32(T == 0) != 0 {
		goto U
	}
V:
	bw = m.G1
	if bw == 0 {
		goto W
	}
d:
	W = 1
	bH = m.G1
	if bH == W {
		C = p
		D = w
		E = o
		F = W
		goto b
	}
	goto y
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = bk
	h = bl
	z = bm
	goto R
X:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto d
S:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	T = bu
	goto T
U:
	U = 1
	m.StepsLeft = b - 1
	Fn9252(m, y, h, U)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == U {
		goto X
	}
	goto V
W:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	bx = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(bx+V<<2))) = z
	goto d
z:
	m.StepsLeft = b
	return
B:
	aa = 0
	bK = m.G1
	if bK == 2 {
		goto Y
	}
	ab = aa
Z:
	bR = m.G1
	if bR == 2 {
		goto aa
	}
	ac = aa
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	B = ab
ad:
	b0 = m.G1
	ad = 0
	if base.B2i32(b0 == ad)|base.B2i32(ac == ad) != 0 {
		goto ae
	}
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
ah:
	ce = m.G1
	if ce == 1 {
		C = X
		D = Y
		E = Z
		F = 2
		goto b
	}
	goto C
Y:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ab = bQ
	goto Z
ai:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + ae
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = B
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + ae
	goto ah
aa:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ac = bX
	goto ab
ac:
	bZ = m.G0
	i = bZ - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 16208
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16833346
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(i))) = 16972335
	B = i
	goto ad
ae:
	m.StepsLeft = b - 1
	b1 = Fn9809(m, 18694048, 17011899, B)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, h, L, N, O, e, d, c, P, Q, R int32
	var S, T, U, V, i, W, j, X, p, q, k, Y, Z, aa, ab, r int32
	var s, t, ac, u, l, f, ad, v, ae, af, w, ag, x, ah, ai, aj int32
	var ak, al, am, an, y, ao, ap, aq, ar, as, at, au, z, av, aw, n int32
	var ax, A, B, ay, az, aA, aB, aC, aD, aE, aF, C, aG, aH, aI, aJ int32
	var aK, D, aL, aM, E, F, aN, aO, aP, aQ, aR, aS, o, aT, aU, aV int32
	_ = ay
	g = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	e = l0
	d = l1
	c = l2
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	i = g
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	s = g
	t = g
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	f = e
l:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(i == v) != 0 {
		goto m
	}
n:
	af = m.G1
	if af == 0 {
		goto o
	}
	w = f
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = L
	d = N
	c = O
	goto f
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	m.StepsLeft = b
	return
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	i = V
	goto h
i:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch j - 54 {
	case 0, 12, 30, 46, 69:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		goto t
	case 31:
		goto u
	case 32:
		goto v
	case 33:
		goto w
	default:
	}
	switch j - 6 {
	case 0, 2:
		goto a
	default:
	}
t:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	k = X
c:
	if k&2 == 0 {
		goto a
	}
x:
	if j != 140 {
		goto d
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(d+9))) = uint8(ab)
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = base.B2i32(r == -1)
	t = r
	goto j
a:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(d+8))) = uint8(aa)
	goto x
v:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if Y&16 == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+477))))
	if Z == 1 {
		goto d
	}
	goto a
u:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if q&8192 != 0 {
		goto a
	}
	k = q
	goto c
w:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if p&4 == 0 {
		k = p
		goto c
	}
	goto a
k:
	if s != 0 {
		w = e
		goto p
	}
	u = d + 4
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	if l&31 == 0 {
		f = e + 156
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(u))) = l + 4
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn9256(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		E = f
		F = 0
		goto b
	}
	goto n
o:
	m.StepsLeft = b
	return
q:
	x = 0
	ah = m.G1
	if ah == 2 {
		goto y
	}
	y = x
z:
	ao = m.G1
	if ao == 2 {
		goto A
	}
	z = x
B:
	av = m.G1
	if av == 0 {
		goto C
	}
	n = y
D:
	ax = m.G1
	A = 0
	if base.B2i32(ax == A)|base.B2i32(z == A) != 0 {
		goto E
	}
F:
	aA = m.G1
	if aA == 0 {
		goto G
	}
H:
	D = 1
	aL = m.G1
	if aL == D {
		E = w
		F = D
		goto b
	}
	goto r
y:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	y = an
	goto z
I:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + C
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = n
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + C
	goto H
A:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto B
C:
	aw = *(*int32)(unsafe.Add(a, _consts[60]))
	n = aw
	goto D
E:
	B = 1
	m.StepsLeft = b - 1
	ay = Fn9814(m, 17003065, 33, B, n)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == B {
		goto I
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bc, bd, be, bf, bg, g, bh, bi, bj, bk, bl, bm, bn, c, r int32
	var L, aC, aD, aE, aF, bo, bp, bq, br, bs, bt, bu, N, bv, bw, aG int32
	var aH, d, O, P, bx, by, Q, bz, bA, h, R, S, T, U, v, V int32
	var aI, W, X, bB, p, Y, aJ, bC, bD, w, s, aK, aL, e, bE, t int32
	var Z, x, aa, aM, ab, ac, bF, f, ad, aN, y, bG, ae, aO, bH, af int32
	var z, aP, aQ, ag, bI, ah, bJ, bK, bL, i, ai, aj, ak, al, A, am int32
	var aR, an, ao, bM, q, ap, aS, bN, bO, B, u, aT, aU, j, bP, C int32
	var aq, D, ar, aV, as, at, bQ, k, au, bR, bS, av, E, aW, aX, aY int32
	var aZ, a0, a1, l, F, aw, a2, ax, bT, a3, G, H, I, bU, a4, bV int32
	var bW, ay, az, aA, bX, bY, bZ, aB, J, b0, a5, b1, b2, K, a6, b3 int32
	var a7, b4, a8, a9, ba, bb, b5, b6, b7, b8, b9, ca, n, cb, cc, cd int32
	var ce int64
	_, _, _, _ = bB, bF, bM, bQ
	o = 0
	bc = m.G1
	if bc == 2 {
		goto j
	}
	c = l0
	r = l1
	L = l2
	aC = o
	aD = o
	aE = o
	aF = o
k:
	bo = m.G1
	if bo == 2 {
		goto l
	}
	N = o
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	d = aD
	O = aE
	P = aF
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	l = r
	F = L
	aw = aC
	a2 = o
	ax = O
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	G = c
	H = F
	I = ax
s:
	bU = m.G1
	a4 = 0
	if base.B2i32(bU == a4)|base.B2i32(N == a4) != 0 {
		goto t
	}
u:
	bW = m.G1
	if bW == 0 {
		goto a
	}
	ay = G
	az = H
	aA = I
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	aB = ay
	J = az
x:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(N == 1) != 0 {
		goto y
	}
z:
	b2 = m.G1
	if b2 == 0 {
		goto a
	}
	K = l
	a6 = J
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
a:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 28
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c = bh
	r = bi
	L = bj
	aC = bn
	aD = bk
	aE = bl
	aF = bm
	goto k
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = bb
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aw
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 28
	m.StepsLeft = b
	return 0
l:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	N = bu
	goto m
n:
	bw = m.G0
	aG = bw - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	d = aG
	O = base.B2i32(aH != 2)
	P = aH
	goto o
p:
	if O != 0 {
		K = r
		a6 = L
		goto A
	}
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Q == 0 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = by - bA
	R = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if R == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if U == T {
		w = T
		s = h
		goto d
	}
	v = T
	V = U
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 1
	W = int32(uint32(V-v)>>(uint(aI)%32)) + v
	X = *(*int32)(unsafe.Add(a, uint32(S+W<<3)))
	bB = base.B2i32(uint32(h) < uint32(X))
	if uint32(h) < uint32(X) {
		goto F
	}
	p = W + aI
G:
	if uint32(h) < uint32(X) {
		goto H
	}
	Y = V
I:
	if uint32(p) < uint32(Y) {
		v = p
		V = Y
		goto E
	}
	if p == 0 {
		goto J
	}
	aJ = S + p<<3
	bC = *(*int32)(unsafe.Add(a, uint32(aJ-8)))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	w = p
	s = h - bC + bD
d:
	if uint32(U) <= uint32(w) {
		e = s
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S+w<<3+4)))
	if uint32(s) < uint32(aK) {
		goto K
	}
	aL = aK
L:
	e = aL
c:
	bE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	Z = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if Z == 0 {
		goto e
	}
	x = 0
	aa = Z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	ab = int32(uint32(aa-x)>>(uint(aM)%32)) + x
	ac = *(*int32)(unsafe.Add(a, uint32(t+ab<<3)))
	bF = base.B2i32(uint32(e) < uint32(ac))
	if uint32(e) < uint32(ac) {
		goto N
	}
	f = ab + aM
O:
	if uint32(e) < uint32(ac) {
		goto P
	}
	ad = aa
Q:
	if uint32(f) < uint32(ad) {
		x = f
		aa = ad
		goto M
	}
	if f == 0 {
		y = f
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t+f<<3-8)))
	if aN != e {
		ae = f
		aO = aN
		goto S
	}
	y = f - 1
R:
	if y == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t+y<<3-8)))
	ae = y
	aO = bG
S:
	bH = *(*int32)(unsafe.Add(a, uint32(t+ae<<3-4)))
	af = ae
	z = bH + (e - aO)
T:
	if uint32(Z) <= uint32(af) {
		ag = z
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t+af<<3+4)))
	if uint32(z) < uint32(aP) {
		goto U
	}
	aQ = aP
V:
	ag = aQ
f:
	bI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ah == 0 {
		goto W
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = bI - bL
	ai = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ai == 0 {
		j = i
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if al == ak {
		B = ak
		u = i
		goto h
	}
	A = ak
	am = al
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	an = int32(uint32(am-A)>>(uint(aR)%32)) + A
	ao = *(*int32)(unsafe.Add(a, uint32(aj+an<<3)))
	bM = base.B2i32(uint32(i) < uint32(ao))
	if uint32(i) < uint32(ao) {
		goto Y
	}
	q = an + aR
Z:
	if uint32(i) < uint32(ao) {
		goto aa
	}
	ap = am
ab:
	if uint32(q) < uint32(ap) {
		A = q
		am = ap
		goto X
	}
	if q == 0 {
		goto ac
	}
	aS = aj + q<<3
	bN = *(*int32)(unsafe.Add(a, uint32(aS-8)))
	bO = *(*int32)(unsafe.Add(a, uint32(aS-4)))
	B = q
	u = i - bN + bO
h:
	if uint32(al) <= uint32(B) {
		j = u
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aj+B<<3+4)))
	if uint32(u) < uint32(aT) {
		goto ad
	}
	aU = aT
ae:
	j = aU
g:
	bP = *(*int32)(unsafe.Add(a, uint32(c+28)))
	C = *(*int32)(unsafe.Add(a, uint32(ah)))
	aq = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if aq == 0 {
		goto i
	}
	D = 0
	ar = aq
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	as = int32(uint32(ar-D)>>(uint(aV)%32)) + D
	at = *(*int32)(unsafe.Add(a, uint32(C+as<<3)))
	bQ = base.B2i32(uint32(j) < uint32(at))
	if uint32(j) < uint32(at) {
		goto ag
	}
	k = as + aV
ah:
	if uint32(j) < uint32(at) {
		goto ai
	}
	au = ar
aj:
	if uint32(k) < uint32(au) {
		D = k
		ar = au
		goto af
	}
	if k == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C+k<<3-8)))
	bS = *(*int32)(unsafe.Add(a, uint32(C+k<<3-4)))
	av = k
	E = bS + (j - bR)
ak:
	if uint32(aq) <= uint32(av) {
		aY = E
		goto al
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C+av<<3+4)))
	if uint32(E) < uint32(aW) {
		goto am
	}
	aX = aW
an:
	aY = aX
al:
	aZ = aY
ao:
	a0 = c + 62
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	l = ag
	F = aZ
	aw = a1
	a2 = base.B2i32(a1 != 8)
	ax = a0
	goto q
D:
	bz = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ag = bz
	goto f
F:
	p = v
	goto G
H:
	Y = W
	goto I
J:
	w = 0
	s = h
	goto d
K:
	aL = s
	goto L
e:
	af = 0
	z = e + bE
	goto T
N:
	f = x
	goto O
P:
	ad = ab
	goto Q
U:
	aQ = z
	goto V
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aZ = bK + bJ
	goto ao
Y:
	q = A
	goto Z
aa:
	ap = an
	goto ab
ac:
	B = 0
	u = i
	goto h
ad:
	aU = u
	goto ae
i:
	av = 0
	E = j + bP
	goto ak
ag:
	k = D
	goto ah
ai:
	au = as
	goto aj
am:
	aX = E
	goto an
r:
	if a2 != 0 {
		ay = c
		az = F
		aA = ax
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16884334
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ce
	G = a3 + 276
	H = F - l
	I = a3 + 4
	goto s
t:
	m.StepsLeft = b - 1
	Fn9231(m, I, G, l, H, 253, d)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		a8 = G
		a9 = H
		ba = I
		bb = 0
		goto b
	}
	goto u
w:
	bY = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	aB = bZ
	J = az - l
	goto x
y:
	m.StepsLeft = b - 1
	Fn9548(m, aB, l, J, 16884334, 32)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	b1 = m.G1
	if b1 == a5 {
		a8 = aB
		a9 = J
		ba = aA
		bb = a5
		goto b
	}
	goto z
B:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	*(*int32)(unsafe.Add(a, uint32(K+12))) = a6
	*(*uint8)(unsafe.Add(a, uint32(K+4))) = uint8(a7)
	goto a
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(P != 2)
}
func Fn9570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, c, W, X, Y, Z, aa, ab, ac, ad, h int32
	var r, i, j, z, A, B, C, ae, af, ag, ah, ai, aj, ak, s, al int32
	var t, am, l, u, d, D, E, an, ao, ap, v, n, aq, ar, as, o int32
	var p, at, F, au, av, k, aw, ax, q, ay, az, G, aA, f, aB, aC int32
	var aD, w, H, aE, aF, I, J, K, x, aG, L, aH, N, y, aI, aJ int32
	var O, P, Q, aK, aL, aM, aN, aO, aP, e, aQ, aR, aS int32
	g = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	h = l0
	r = l1
	i = l2
	j = l3
	z = g
	A = g
	B = g
	C = g
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	s = g
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	t = z
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	l = B
	u = C
j:
	d = r
	D = t
	E = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an == 0 {
		goto l
	}
	v = D
	n = E
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	o = v
	p = n
o:
	at = m.G1
	F = 0
	if base.B2i32(at == F)|base.B2i32(s == F) != 0 {
		goto p
	}
	k = o
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	q = p
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	f = q
u:
	aB = m.G1
	if aB == 0 {
		goto v
	}
w:
	K = k
	x = f
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
a:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = W
	r = ad
	i = X
	j = Y
	z = Z
	A = aa
	B = ab
	C = ac
	goto d
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 32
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
	s = ak
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	t = base.B2i32(uint32(i) <= uint32(r))
	goto h
i:
	if t != 0 {
		goto a
	}
	l = h + 40
	u = h + 16
	goto j
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = base.B2i32(base.B2i32(uint32((ao-48)&255) < 10) == 0)
	n = ap
	goto m
n:
	if v == 0 {
		goto A
	}
	if 0 <= base.I32_extend8_s(n) {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	o = as
	p = ar - d
	goto o
A:
	K = 1
	x = n
	goto x
p:
	m.StepsLeft = b - 1
	au = Fn9237(m, o, d, p)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		O = o
		P = p
		Q = 0
		goto b
	}
	k = au
	goto q
r:
	if k == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	q = ax
	goto s
t:
	m.StepsLeft = b - 1
	az = Fn9236(m, q, d, k)
	a = m.M
	b = m.StepsLeft
	G = 1
	aA = m.G1
	if aA == G {
		O = k
		P = q
		Q = G
		goto b
	}
	f = az
	goto u
v:
	if f < 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+472)))
	if uint32(f) <= 130047 {
		goto B
	}
	J = 0
C:
	if J == 0 {
		goto a
	}
	goto w
B:
	w = 3
	H = 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(H)%32)))+uint32(_consts[108]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(w)%32))&31|aE<<5)+uint32(_consts[109]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f&7|aF<<(uint(w)%32))+uint32(_consts[110]))))
	J = base.B2i32(uint32(int32(uint32(I&240)>>4)) <= uint32(aD)) & int32(uint32(I&H)>>(uint(w)%32))
	goto C
y:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = base.I32_div_u_s(-2147483601-x, int32(10))
	if uint32(aH) < uint32(L) {
		goto D
	}
	N = L*10 + x - 48
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	y = d + K
	aI = base.B2i32(uint32(y) < uint32(i))
	if uint32(y) < uint32(i) {
		d = y
		D = aI
		E = N
		goto k
	}
	goto a
D:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b
	return 1
}
func Fn9696(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aq, ar, as, at, au, f, av, aw, ax, ay, az, j, A, B, k int32
	var r, aA, aB, aC, aD, aE, aF, aG, C, aH, aI, D, b, s, E, aJ int32
	var aK, F, G, H, I, aL, d, aM, J, l, aN, K, t, L, aO, u int32
	var v, w, n, aP, N, O, aQ, aR, P, aS, aT, Q, R, x, aU, aV int32
	var aW, aX, aY, aZ, a0, g, a1, a2, a3 int32
	var e, h, S, o, T, U, y, V, W, X, p, Y, Z, aa, ab, ac int64
	var ad, a4, a5, ae, a6, a7, af, ag, ah, z, ai, aj, ak, al, am, an int64
	var ao, ap, q int64
	i = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	j = l0
	A = l1
	B = i
	k = i
	r = 18664804
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	C = i
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	b = A
	s = B
	E = i
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	u = j
	v = s
	w = k
	n = r
l:
	aP = m.G1
	N = 0
	if base.B2i32(aP == N)|base.B2i32(C == N) != 0 {
		goto m
	}
	P = n
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	R = v
p:
	x = R
b:
	aU = m.G1
	if aU == 0 {
		goto q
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
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j = ax
	A = ay
	B = az
	k = aw
	r = av
	goto f
r:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 20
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
	C = aG
	goto h
i:
	aI = m.G0
	D = aI - 112
	m.G0 = D
	b = D
	s = 28
	E = base.B2i32(1 < uint32(k))
	goto j
k:
	if E != 0 {
		x = s
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(k)
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	F = 28
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 999999999 < uint32(G) {
		x = F
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(j)))
	if h < 0 {
		q = 0
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = b + 20
	aL = m.G0
	d = aL - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if h|int64(-9223372036854775807-1) == 0 {
		goto c
	}
	if uint64(h) < 2 {
		goto d
	}
	aM = m.G0
	J = 16
	l = aM - J
	m.G0 = l
	aN = m.G0
	K = aN - J
	m.G0 = K
	S = 3087900671
	o = 3671234140
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(o) {
		goto t
	}
	y = o
u:
	V = -4 - y*-1266874889709551616
	W = 4000000000
	X = base.I64_div_u_s(V, W)
	p = X
	Y = V - X*W
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(p) {
		goto w
	}
	ab = p
x:
	ac = ab + y<<32
	*(*int64)(unsafe.Add(a, uint32(l))) = ac
	ad = 9223372036
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ad
	t = 16
	m.G0 = K + t
	L = d + t
	*(*int64)(unsafe.Add(a, uint32(L))) = ac
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = ad
	m.G0 = l + t
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(a4 == 0)&base.B2i32(uint64(a5) < uint64(h)) != 0 {
		goto c
	}
d:
	ae = 0
	m.StepsLeft = c - 1
	Fn9861(m, d, 1000000000, ae, h, ae)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	m.G0 = d + 48
	af = -1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = 0
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	z = ag - ah&1
	if aO|base.B2i32(z^ah != ag) != 0 {
		q = af
		goto a
	}
	if z < 0 {
		q = af
		goto a
	}
	ai = -1
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	ak = aj + base.I64_extend_i32_u(G)
	al = 0
	am = z + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj)))
	an = al - am&1
	if an < al {
		goto y
	}
	ao = ak
z:
	if an^am != 0 {
		goto A
	}
	ap = ao
B:
	q = ap
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	u = b + 60
	v = F
	w = b + 24
	n = b - -64
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto d
t:
	T = o - 1
	U = S + 4000000000
	if uint64(U) < 4294967296 {
		S = U
		o = T
		goto s
	}
	y = T
	goto u
w:
	Z = p - 1
	aa = Y + 4000000000
	if uint64(aa) < 4294967296 {
		p = Z
		Y = aa
		goto v
	}
	ab = Z
	goto x
y:
	ao = ai
	goto z
A:
	ap = ai
	goto B
m:
	O = 1
	m.StepsLeft = c - 1
	aQ = Fn9717(m, n, w, O, u)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == O {
		goto r
	}
	P = aQ
	goto n
o:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (aT|P)&65535 != 0 {
		goto C
	}
	Q = 0
D:
	R = Q
	goto p
C:
	Q = 58
	goto D
q:
	m.G0 = b + 112
	m.StepsLeft = c
	return x
}
